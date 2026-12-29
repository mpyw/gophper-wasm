//go:build !arm64 && !amd64

package p115

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p114"
	"unsafe"
)

func Fn1055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, g, b, ab, F, ac, q, d, ad, ae, k, af, G, ag, r, s int32
	var H, I, J, l, K, n, L, ah, t, N, u, ai, O, P, aj, ak int32
	var al, f, v, e, o, am, Q, R, S, T, w, x, y, z, A, an int32
	var c, ao, h, ap, U, aq, ar, as, at, au, B, V, av, aw, ax, ay int32
	var az, aA, aB, i, aC, W, aD, aE, aF, p, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, X, aO, Y, C, aP, D, aQ, aR, aS, aT, aU, aV, aW, E int32
	var Z, aX int32
	var aa int64
	j = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 3 {
		goto o
	}
	q = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto p
	}
	t = d
q:
	N = 1
	if t != 0 {
		goto r
	}
	w = 9
	x = q
	y = N
	z = j
	A = 18
g:
	Fn9530(m, w, y, z, A, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	Fn9538(m, 2, 8646593, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-4))) = 6
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = E
	if E != 0 {
		goto t
	}
	Z = 3
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto c
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	aG = Fn9632(m, v, p, p, p, c, g+-4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN == 25639048 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if C != 0 {
		goto y
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if D != 0 {
		goto A
	}
B:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 691
	aS = Fn21721(m, aR, 20014, g+-32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	aV = Fn21721(m, aU, 10015, g+-48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = aV
	goto i
b:
	Fn9628(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if i == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	W = aC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W == 0 {
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE&-1008 != 0 {
		goto d
	}
	Fn11215(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	goto j
D:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if az&-1008 != 0 {
		goto b
	}
	Fn11215(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ar == 4 {
		goto E
	}
	at = Fn11642(m, v, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = at
F:
	if f != 3 {
		goto l
	}
	if B&1 == 0 {
		goto l
	}
	V = 0
	Fn8929(m, V, 2, 8903495, V)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ax = Fn21721(m, aw, f, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = ax
	goto i
m:
	if uint32(f-30009) < 2 {
		goto k
	}
	if f != 20014 {
		goto s
	}
	c = e - 24
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if h == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	U = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto D
	}
	Fn11600(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	F = 3
	Fn9529(m, F, F)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		w = 1
		x = j
		y = j
		z = j
		A = 0
		goto g
	}
a:
	return
n:
	w = T
	x = Q
	y = R
	z = S
	A = 0
	goto g
r:
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Q = q
	R = N
	S = am + 16
	T = 3
	goto n
e:
	u = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 4 {
		goto G
	}
	P = 2
	aj = Fn9553(m, u, g+-8, P)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = al
I:
	v = l0 + 80
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = e - 56
	if 16 < uint32(f) {
		goto m
	}
	if int32(1)<<(uint(f)%32)&74184 == 0 {
		goto m
	}
	goto k
p:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if k == d {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if af&1 != 0 {
		goto J
	}
	J = k
K:
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == d)
	if l == d {
		n = K
		goto f
	}
	if l != 0 {
		J = l
		goto K
	}
	n = K
f:
	L = n
L:
	if L != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ah
	goto q
J:
	G = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if G == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = ag
	s = G - 1
N:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = base.B2i32(H == d)
	if H == d {
		n = I
		goto f
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto N
	}
	n = I
	goto f
M:
	L = 0
	goto L
G:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	f = O
	goto I
H:
	Q = u
	R = P
	S = j
	T = 9
	goto n
E:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	B = as
	goto F
C:
	Fn11600(m, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
v:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI == 0 {
		goto O
	}
P:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto h
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn9537(m, 2, 8579857, g+-16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
w:
	X = Fn9474(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, X, Y, int32(156))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto x
y:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ + 1
	goto B
t:
	Z = 2
	goto u
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ac, e, j, ad, ae, f, B, C, af, D, E, F, G, H, ag int32
	var k, l, n, I, J, ah, ai, aj, K, ak, o, L, N, O, P, al int32
	var p, Q, am, q, an, ao, ap, R, r, s, S, T, U, t, aq, ar int32
	var as, c, g, h, at, u, au, av, aw, V, W, i, X, ax, v, ay int32
	var az, aA, Y, w, x, d, Z, y, aa, ab, z, aB, aC, aD, b int32
	A = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l2 == A {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn11258(m, ae, 8588032, 9)
	a = m.M
	if f == 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 10 {
		goto l
	}
	D = B
	E = f
m:
	F = 0
	if D != 6 {
		r = F
		s = F
		goto c
	}
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ag == G {
		goto n
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == k {
		p = k
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I == 1 {
		P = n
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if ah&252 == 204 {
		goto o
	}
	o = n
	L = I
p:
	switch L - 1 {
	case 0:
		P = o
		goto g
	case 1:
		goto q
	default:
		p = k
	}
f:
	Q = p
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	Fn11882(m, 8750571, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	q = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an != 0 {
		b = q
		goto a
	}
	if l1&268435456 != 0 {
		goto s
	}
	Fn11805(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = q
a:
	m.G0 = e + 16
	return b
c:
	switch ad - 14 {
	case 0:
		c = 4
		g = 46
		h = 3
		goto d
	default:
	case 3:
		goto u
	}
v:
	t = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		b = t
		goto a
	}
	if l1&268435456 != 0 {
		goto w
	}
	Fn11805(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = t
	goto a
e:
	R = 0
	r = R
	s = R
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = af
	E = C + 8
	goto m
n:
	r = G
	s = H + 16
	goto c
g:
	al = *(*int32)(unsafe.Add(a, uint32(P)+8))
	p = al + 16
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N != 0 {
		goto y
	}
	O = 8676233
z:
	Q = O
	goto r
o:
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	o = K
	L = ak
	goto p
y:
	O = N + 16
	goto z
b:
	return 0
s:
	Fn11805(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = q
	goto a
d:
	if r == 0 {
		goto h
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if g == at {
		goto h
	}
	u = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if au != 0 {
		b = u
		goto a
	}
	if l1&268435456 != 0 {
		goto A
	}
	Fn11805(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = u
	goto a
C:
	c = T
	g = 58
	h = S
	goto d
u:
	S = 6
	T = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	switch U - 45 {
	case 0:
		c = T
		g = U
		h = S
		goto d
	default:
		goto v
	case 13:
		goto C
	}
w:
	Fn11805(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = t
	goto a
h:
	V = j + 16
	W = 1
	i = A
D:
	X = i * (c | W)
	if uint32(h-W) <= uint32(i) {
		goto i
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(X+(V+c)))))
	if g == ax {
		goto i
	}
	v = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		b = v
		goto a
	}
	if l1&268435456 != 0 {
		goto E
	}
	Fn11805(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = v
	goto a
A:
	Fn11805(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = u
	goto a
G:
	z = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB != 0 {
		b = z
		goto a
	}
	if l1&268435456 != 0 {
		goto H
	}
	Fn11805(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = z
	goto a
i:
	Y = X + V
	w = Y
	x = 0
J:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = d - 48
	if uint32(Z&255) < 10 {
		y = Z
		goto j
	}
	if uint32((d-97)&255) <= 5 {
		goto K
	}
	if 5 < uint32((d-65)&255) {
		goto k
	}
	y = d - 55
j:
	if 268435455 < uint32(x) {
		goto k
	}
	aa = w + 1
	if uint32(aa) < uint32(Y+c) {
		w = aa
		x = y&255 + x<<4
		goto J
	}
	ab = i + 1
	if ab != h {
		i = ab
		goto D
	}
	b = 0
	goto a
E:
	Fn11805(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = v
	goto a
k:
	goto G
K:
	y = d - 87
	goto j
H:
	Fn11805(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = z
	goto a
}
func Fn1919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, G, ad, l, ae, n, c, af, ag, o, ah, H, ai, u, v, I int32
	var J, K, p, L, q, N, aj, w, ak, al, am, x, an, ao, ap, y int32
	var aq, ar, as, at, au, av, aw, ax, b, ay, O, az, P, z, d, e int32
	var r, aA, aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, aK, j, k, A int32
	var R, S, T, U, aL, B, V, W, X, f, Y, aM, Z, aN, aa, aO int32
	var ab int32
	var aP, C, s, aQ, D, t, g, h, aR, E, aS, aT, i, aU, F, aV float64
	var aW float64
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 3 {
		goto h
	}
	n = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 8 {
		goto i
	}
	w = c
j:
	if w == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn9530(m, 3, 1, al+16, 0, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
h:
	G = 3
	Fn9529(m, G, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
a:
	return
c:
	x = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 5 {
		goto l
	}
	C = Fn9556(m, x, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_eq(C, C) != 0 {
		s = C
		goto e
	}
	Fn9530(m, 9, 2, 0, 20, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
i:
	if c == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if o == c {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&1 != 0 {
		goto m
	}
	K = o
n:
	p = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(p == c)
	if p == c {
		q = L
		goto d
	}
	if p != 0 {
		K = p
		goto n
	}
	q = L
d:
	N = q
o:
	if N != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	w = aj
	goto j
m:
	H = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if H == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+288))
	u = ai
	v = H - 1
q:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(I == c)
	if I == c {
		q = J
		goto d
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto q
	}
	q = J
	goto d
p:
	N = 0
	goto o
k:
	Fn9530(m, 9, 1, 0, 18, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
e:
	y = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 5 {
		goto r
	}
	D = Fn9556(m, y, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if base.F64_eq(D, D) != 0 {
		t = D
		goto f
	}
	Fn9530(m, 9, 3, 0, 20, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
l:
	aP = *(*float64)(unsafe.Add(a, uint32(x)))
	s = aP
	goto e
f:
	if base.F64_le(s, float64(0)) != 0 {
		goto s
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(s)<<1) {
		goto t
	}
	if base.F64_le(t, float64(0)) != 0 {
		goto u
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(t)<<1) {
		goto v
	}
	g = base.F64_div(s, t)
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ay != 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < X {
		goto x
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
r:
	aQ = *(*float64)(unsafe.Add(a, uint32(y)))
	t = aQ
	goto f
s:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
t:
	Fn9538(m, 2, 8788102, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
u:
	Fn9538(m, 3, 9213396, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
v:
	Fn9538(m, 3, 8788102, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < O {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = O
	z = az
	d = 0
A:
	if 0 < z {
		goto B
	}
	B = P
	V = z
C:
	W = d + 1
	if W < B {
		P = B
		z = V
		d = W
		goto A
	}
	goto z
B:
	e = 0
D:
	r = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if d < aA {
		j = r
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if aB < d {
		j = r
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if e < aC {
		j = r
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if aD < e {
		j = r
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if aE != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+d<<2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+e))))
	j = aK
b:
	k = j
F:
	A = 255
	h = float64(255)
	aR = Fn27915(m, base.F64_div(base.F64_convert_i32_u(k&A), h), g)
	a = m.M
	E = float64(0.5)
	R = 16
	aS = Fn27915(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(R)%32))&A), h), g)
	a = m.M
	S = 8
	aT = Fn27915(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(S)%32))&A), h), g)
	a = m.M
	Fn2120(m, b, e, d, k&2130706432+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aR, h), E))+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aS, h), E))<<(uint(R)%32)+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aT, h), E))<<(uint(S)%32))
	a = m.M
	T = e + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T < U {
		e = T
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aL
	V = U
	goto C
E:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	Q = 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF+d<<(uint(Q)%32))))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+e<<(uint(Q)%32))))
	k = aH
	goto F
x:
	f = b + 2064
	Y = 0
G:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	i = float64(255)
	aU = Fn27915(m, base.F64_div(base.F64_convert_i32_s(aM), i), g)
	a = m.M
	F = float64(0.5)
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aU, i), F))
	Z = f - 2048
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aV = Fn27915(m, base.F64_div(base.F64_convert_i32_s(aN), i), g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aV, i), F))
	aa = f - 1024
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = Fn27915(m, base.F64_div(base.F64_convert_i32_s(aO), i), g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW, i), F))
	ab = Y + 1
	if ab < X {
		f = f + 4
		Y = ab
		goto G
	}
	goto g
	goto g
}
func Fn2186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, q, r, c, s, d, t, u, v, N, w, O, P, Q, h int32
	var x, R, S, i, T, U, y, z, l, A, j, B, n, V, k, o int32
	var W, X, p, C, D, Y, e, E, f, F, Z, G, H, aa, I, ab int32
	var J, ac, ad, K, ae, g, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	var aH int64
	L = m.G0
	b = L - 16
	m.G0 = b
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	q = 118
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = int32(uint32(r)>>3) & 127
	if uint32(c) < uint32(q) {
		goto b
	}
	s = 246
c:
	d = s - c
	t = 3
	u = d << (uint(t) % 32)
	v = u + r
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N + int32(uint32(d)>>29) + base.B2i32(uint32(v) < uint32(u))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	O = int32(uint32(w) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	Q = P<<(uint(t)%32)&56 | w<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Q)
	h = 128 - c
	if uint32(h) <= uint32(d) {
		goto d
	}
	l = 0
	A = c
e:
	j = l1 + 40
	B = d - l
	if B != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n + 80
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = V + base.B2i32(4294967215 < uint32(n))
	k = int32(uint32(n)>>3) & 127
	if 118 <= uint32(k) {
		goto h
	}
	p = 0
	C = k
i:
	D = 10 - p
	if D != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = 31
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = 992
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y + (e&E | f&F)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = 65011712
	H = -67108864
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z + int32(uint32(e&G|f&H)>>21)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 2031616
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + int32(uint32(e&I|f&G)>>16)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = 64512
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ab + int32(uint32(e&J|f&I)>>10)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac + int32(uint32(e&F|f&J)>>5)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ad + base.I32_rotl(e&H|f&E, int32(6))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 8
	af = int32(uint32(ae) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = int32(uint32(aj) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(uint32(ao) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = int32(uint32(at) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = int32(uint32(ay) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = int32(uint32(aD) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aG)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	s = q
	goto c
d:
	x = l1 + 40
	if h != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[R].(func(*base.Module, int32, int32))(m, l1, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(c^255) < uint32(d) {
		goto n
	}
	z = h
o:
	l = z
	A = 0
	goto e
l:
	base.MemoryCopy(m, x+c, int32(20766160), h)
	goto m
a:
	return
n:
	i = h
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, i+20766160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = i + 128
	if uint32(i+255) < uint32(d) {
		i = y
		goto p
	}
	z = y
	goto o
f:
	base.MemoryCopy(m, A+j, l+20766160, B)
	goto g
h:
	o = 128 - k
	if o != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[W].(func(*base.Module, int32, int32))(m, l1, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = o
	C = 0
	goto i
q:
	base.MemoryCopy(m, k+j, b+6, o)
	goto r
j:
	base.MemoryCopy(m, C+j, b+6+p, D)
	goto k
}
func Fn2188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, r, s, e, t, f, u, v, w, H, x, I, J, K, g int32
	var y, L, N, h, O, P, z, A, k, B, i, C, l, Q, j, n int32
	var R, S, o, D, E, T, c, p, U, F, V, q, W, X, Y, Z int32
	var aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var aI int64
	G = m.G0
	b = G - 16
	m.G0 = b
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	r = 118
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = int32(uint32(s)>>3) & 127
	if uint32(e) < uint32(r) {
		goto b
	}
	t = 246
c:
	f = t - e
	u = 3
	v = f << (uint(u) % 32)
	w = v + s
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = H + int32(uint32(f)>>29) + base.B2i32(uint32(w) < uint32(v))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	I = int32(uint32(x) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	K = J<<(uint(u)%32)&56 | x<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(K)
	g = 128 - e
	if uint32(g) <= uint32(f) {
		goto d
	}
	k = 0
	B = e
e:
	i = l1 + 40
	C = f - k
	if C != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l + 80
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = Q + base.B2i32(4294967215 < uint32(l))
	j = int32(uint32(l)>>3) & 127
	if 118 <= uint32(j) {
		goto h
	}
	o = 0
	D = j
i:
	E = 10 - o
	if E != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = 15
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = T + c&p
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = U + int32(uint32(c)>>27)
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = 31
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = V + int32(uint32(c)>>4)&q
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = W + int32(uint32(c)>>9)&p
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = X + int32(uint32(c)>>13)&q
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y + int32(uint32(c)>>18)&p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z + int32(uint32(c)>>22)&q
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 8
	ab = int32(uint32(aa) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = int32(uint32(af) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(uint32(ak) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = int32(uint32(ap) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = int32(uint32(au) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = int32(uint32(az) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = int32(uint32(aE) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aH)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	t = r
	goto c
d:
	y = l1 + 40
	if g != 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[L].(func(*base.Module, int32, int32))(m, l1, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(e^255) < uint32(f) {
		goto n
	}
	A = g
o:
	k = A
	B = 0
	goto e
l:
	base.MemoryCopy(m, y+e, int32(20766160), g)
	goto m
a:
	return
n:
	h = g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[O].(func(*base.Module, int32, int32))(m, l1, h+20766160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = h + 128
	if uint32(h+255) < uint32(f) {
		h = z
		goto p
	}
	A = z
	goto o
f:
	base.MemoryCopy(m, B+i, k+20766160, C)
	goto g
h:
	n = 128 - j
	if n != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[R].(func(*base.Module, int32, int32))(m, l1, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = n
	D = 0
	goto i
q:
	base.MemoryCopy(m, j+i, b+6, n)
	goto r
j:
	base.MemoryCopy(m, D+i, b+6+o, E)
	goto k
}
func Fn2293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, e, F, G, h, r, H, s, I, J, K, t, u, i int32
	var L, N, f, O, P, v, Q, R, g, S, T, w, U, c, j, x int32
	var V, y, W, X, z, Y, k, A, B, Z, C, aa, D int32
	var b, l, ab, p, n, o int64
	q = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	base.MemoryFill(m, l0, q, int32(576))
	if l1 == q {
		goto c
	}
	e = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if e != 0 {
		goto g
	}
	u = Fn11258(m, l1, 8483677, 6)
	a = m.M
	if u == 0 {
		goto c
	}
	i = u
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 10 {
		goto i
	}
	f = i
j:
	if e != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P != 6 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		c = g
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	c = g
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto n
	}
	if 257 <= uint32(j) {
		goto o
	}
	k = j
p:
	A = l0 + 576
	if k != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto s
	}
	Fn9443(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	D = k + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(D) >> 3)
b:
	m.G0 = d + 48
	return
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 20811392
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 10 {
		goto t
	}
	h = e
u:
	r = Fn11258(m, l1, 8483677, 6)
	a = m.M
	if r != 0 {
		i = r
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H != 4 {
		goto v
	}
w:
	b = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if l0 != 0 {
		goto x
	}
y:
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G + 8
	goto u
v:
	s = 0
	Fn8929(m, s, 8192, 8917433, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 4 {
		goto c
	}
	goto w
a:
	return
x:
	if b == 0 {
		goto z
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if ab == b {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = b + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b - 4734510112055689544
C:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	t = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto y
z:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	t = 20811392
	goto D
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if K == 0 {
		goto C
	}
	goto B
i:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	f = N + 8
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 9187178
	Fn11878(m, 0, 8656718, d+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
E:
	w = Fn11650(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	c = w
	goto f
l:
	v = 0
	Fn8929(m, v, 8192, 8535376, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R != 6 {
		goto E
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	if x&128 != 0 {
		goto F
	}
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = 9187178
	Fn11878(m, 0, 8915409, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
F:
	Fn28045(m, c)
	a = m.M
	goto e
o:
	z = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9187178
	Fn8929(m, 0, 2, 8934696, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = z
	goto p
q:
	base.MemoryCopy(m, A, c+16, k)
	goto r
s:
	Fn28045(m, c)
	a = m.M
	goto d
}
func Fn2299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, e, F, G, h, r, H, s, I, J, K, t, u, i int32
	var L, N, f, O, P, v, Q, R, g, S, T, w, U, c, j, x int32
	var V, y, W, X, z, Y, k, A, B, Z, C, aa, D int32
	var b, l, ab, p, n, o int64
	q = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	base.MemoryFill(m, l0, q, int32(576))
	if l1 == q {
		goto c
	}
	e = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if e != 0 {
		goto g
	}
	u = Fn11258(m, l1, 8483677, 6)
	a = m.M
	if u == 0 {
		goto c
	}
	i = u
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 10 {
		goto i
	}
	f = i
j:
	if e != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P != 6 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		c = g
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	c = g
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto n
	}
	if 257 <= uint32(j) {
		goto o
	}
	k = j
p:
	A = l0 + 576
	if k != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto s
	}
	Fn9443(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	D = k + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(D) >> 3)
b:
	m.G0 = d + 48
	return
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 20811392
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 10 {
		goto t
	}
	h = e
u:
	r = Fn11258(m, l1, 8483677, 6)
	a = m.M
	if r != 0 {
		i = r
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H != 4 {
		goto v
	}
w:
	b = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if l0 != 0 {
		goto x
	}
y:
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G + 8
	goto u
v:
	s = 0
	Fn8929(m, s, 8192, 8917433, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 4 {
		goto c
	}
	goto w
a:
	return
x:
	if b == 0 {
		goto z
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if ab == b {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = b + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b - 4734510112055689544
C:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	t = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto y
z:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	t = 20811392
	goto D
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if K == 0 {
		goto C
	}
	goto B
i:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	f = N + 8
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 9164059
	Fn11878(m, 0, 8656718, d+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
E:
	w = Fn11650(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	c = w
	goto f
l:
	v = 0
	Fn8929(m, v, 8192, 8535376, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R != 6 {
		goto E
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	if x&128 != 0 {
		goto F
	}
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = 9164059
	Fn11878(m, 0, 8915409, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
F:
	Fn28045(m, c)
	a = m.M
	goto e
o:
	z = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9164059
	Fn8929(m, 0, 2, 8934696, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = z
	goto p
q:
	base.MemoryCopy(m, A, c+16, k)
	goto r
s:
	Fn28045(m, c)
	a = m.M
	goto d
}
func Fn2596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, an, b, D, E, F, G, ao, s, ap, aq, H, I, ar, t, u int32
	var J, K, L, as, N, O, P, Q, R, S, T, at, au, h, av, aw int32
	var ax, ay, az, U, i, v, aA, c, j, V, W, e, aB, d, aC, aD int32
	var aE, aF, k, aG, X, l, Y, w, Z, aH, n, aI, x, o, y, aa int32
	var ab, ac, p, aJ, ad, aK, q, ae, aL, aM, aN, aO, af, f, aP, aQ int32
	var ag, ah, ai, aj, z, ak, al, A, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, r, B, a3, am, a4, C, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd int32
	_, _, _, _ = aD, aM, ba, bc
	g = 0
	an = m.G0
	b = an - 144
	m.G0 = b
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(D)
	E = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto h
	}
	s = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 6 {
		goto i
	}
	H = 1
	I = Fn9547(m, s, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I != 0 {
		t = I
		goto e
	}
	N = s
	O = H
	P = 4
j:
	Q = 9
	R = N
	S = P
	T = O
k:
	Fn9530(m, Q, T, 0, S, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	ba = Fn26714(m, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn26714(m, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.G0 = b + 144
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aw = Fn2395(m, b+80, t+16, av, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto l
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	i = b + 80
	if h != 0 {
		goto m
	}
	v = U
n:
	aA = m.G0
	c = aA - 160
	m.G0 = c
	j = b + 16
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if V&1 != 0 {
		goto o
	}
	W = V & 30
p:
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(W)
	e = b + 12
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB <= 0 {
		goto q
	}
r:
	m.G0 = c + 160
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[11])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if r < 0 {
		goto t
	}
	B = r >> 5
u:
	if B == 0 {
		goto v
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	if r&17 != 0 {
		C = am
		goto f
	}
	if r&2 != 0 {
		C = b + 22
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = a4
f:
	a5 = Fn2370(m, C, B, b+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[11])) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a8 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	goto c
x:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	h = au
	goto d
h:
	G = 1
	Fn9529(m, G, 2)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		Q = G
		R = g
		S = g
		T = g
		goto k
	}
a:
	return
e:
	if F == 1 {
		h = g
		goto d
	}
	u = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto x
	}
	if J == 1 {
		h = g
		goto d
	}
	K = 2
	L = Fn9547(m, u, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L != 0 {
		h = L
		goto d
	}
	N = u
	O = K
	P = 5
	goto j
i:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aq
	goto e
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2381(m, ay, 9174817)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	v = h + 16
	goto n
o:
	W = 2
	goto p
q:
	d = Fn26872(m, 0, 8545321, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26859(m, d, 8545308, d, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < aF {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if X < k {
		goto y
	}
	l = X >> 5
z:
	Y = 16
	w = c + Y
	Z = 127
	aH = m.G0
	n = aH - Y
	m.G0 = n
	if w == 0 {
		q = 0
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if x < 0 {
		goto B
	}
	o = x >> 5
C:
	if k < o {
		goto D
	}
	y = o
E:
	aa = o - y
	if l < aa {
		goto F
	}
	ab = aa
G:
	ac = 0
	if ac <= l {
		goto H
	}
	p = ac
I:
	if p <= Z {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aK = Fn26974(m, w, Z, p, n+12)
	a = m.M
	q = aK
A:
	m.G0 = n + 16
	if q == 0 {
		goto b
	}
	if 128 <= q {
		goto b
	}
	ae = c + 16
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+q))) = uint8(aL)
	aM = Fn26859(m, d, ae, d, c+156)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if 0 < aO {
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if v == af {
		goto g
	}
	f = Fn26861(m, d, v, c+12, c+156)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if 0 < aQ {
		goto g
	}
	ag = 32
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ah == ag {
		al = f
		goto L
	}
	ai = f
	aj = ah
M:
	if aj == 0 {
		goto N
	}
	z = ai + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ak != ag {
		ai = z
		aj = ak
		goto M
	}
	al = z
L:
	A = al
O:
	if A == 0 {
		goto P
	}
	Fn23999(m, j, f, (A-f)>>1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	Fn26834(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
y:
	l = aG
	goto z
B:
	o = aI
	goto C
D:
	y = k
	goto E
F:
	ab = l
	goto G
H:
	p = ab
	goto I
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if x&2 != 0 {
		goto Q
	}
	ad = aJ
R:
	Fn26466(m, y<<1+ad, w, p)
	a = m.M
	goto K
Q:
	ad = b + 86
	goto R
g:
	aT = Fn26861(m, d, 9205710, c+12, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < aV {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn23999(m, j, aT, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
N:
	A = 0
	goto O
P:
	Fn23999(m, j, f, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
s:
	Fn2377(m, 0, 8817577)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	B = a2
	goto u
v:
	Fn2381(m, 1, 8817552)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	Fn2377(m, 0, 9165595)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, f, u, U, j, V, k, v, W, w, X, Y, Z, l int32
	var x, aa, y, ab, ac, ad, z, A, ae, af, o, B, C, ag, ah, p int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, q, D int32
	var g, e, n, aw, E, d, ax, ay, r, az, F, G, c, h, H, s int32
	var I, aA, aB, aC, aD, aE, i, J, K, aF, aG, aH, aI, aJ, t, aK int32
	var L, aL, N, O, aM, aN, aO, aP, P, aQ, Q, R, aR int32
	_, _, _ = aA, aF, aM
	S = m.G0
	b = S - 112
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if uint32(u-5) <= 4294967293 {
		goto h
	}
	k = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 6 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
e:
	l = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 6 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
f:
	z = l0 + 80
	A = b - -64
	ae = Fn9633(m, z, b+16, A, b+108)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto k
	}
	Fn9628(m, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u == 3 {
		goto d
	}
	p = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto l
	}
	ak = Fn9553(m, p, b+12, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9530(m, 9, 4, am, 0, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
h:
	Fn9529(m, 3, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
g:
	Fn9530(m, 9, R, 0, 28, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
i:
	if v == 4 {
		goto m
	}
	w = 1
	X = Fn9560(m, k, b+100, b+92, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	Q = k
	R = w
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto e
j:
	if x == 4 {
		goto n
	}
	y = 2
	ab = Fn9560(m, l, b+96, b+88, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		Q = l
		R = y
		goto g
	}
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		goto o
	}
	B = 9
p:
	if o != 0 {
		goto q
	}
	C = 12
r:
	Fn9530(m, B, 3, o, C, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
o:
	B = 2
	goto p
q:
	C = 0
	goto r
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = Fn2855(m, b+108, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	goto d
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = b + 8
	if n == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < aw {
		goto b
	}
	if 4 <= e {
		goto v
	}
	E = 1114112
	if uint32(E) <= uint32(D) {
		goto w
	}
	d = D
x:
	if uint32(d) <= uint32(q) {
		goto b
	}
	ax = Fn26566(m, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = r + az
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto y
	}
	N = q
	O = r
z:
	aM = Fn26575(m, O, N, d, 2015, g, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[11])) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aP {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = Fn2855(m, b+104, as, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto u
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto b
w:
	d = E
	goto x
y:
	c = F + 4
	h = q
	H = G
B:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < uint32(s) {
		goto C
	}
	i = h
D:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(i) <= uint32(J) {
		goto E
	}
	t = i
F:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	L = H - 1
	if L != 0 {
		c = c + aK
		h = t
		H = L
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	N = t
	O = aL
	goto z
C:
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(d) <= uint32(s) {
		goto G
	}
	aC = Fn26575(m, I, h, s, 2015, g, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aE
	goto D
G:
	aA = Fn26575(m, I, h, d, 2015, g, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
E:
	K = J + 1
	if uint32(d) <= uint32(K) {
		goto H
	}
	aH = Fn26577(m, c, i, K, g, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aJ + 1
	goto F
H:
	aF = Fn26577(m, c, i, d, g, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
A:
	P = 0
	Fn2377(m, P, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, H, v, w, n, o, x, g, I, h, J, K, L, N, y, O int32
	var P, Q, p, R, S, T, z, U, V, c, W, X, Y, A, q, r int32
	var B, i, Z, j, aa, ab, ac, ad, ae, af, C, ag, ah, ai, s, aj int32
	var ak, al, D, am, an, d, ao, ap, aq, E, t, u, F, k, ar, l int32
	var as, at, b, au int32
	var av, e, aw, f int64
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch v - 45 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto e
	case 17:
		goto f
	default:
	}
	if v == 0 {
		goto g
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(q+3) {
		goto h
	}
	j = q
i:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	b = l1
b:
	au = m.G0
	m.G0 = au + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ac == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(E) < uint32(t+3) {
		goto l
	}
	l = t
m:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(as)
	at = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + 3
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, L, l1, 17)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto p
	}
	p = y
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+44)))
	if R&1 != 0 {
		goto r
	}
	z = p
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto t
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	b = l1 + 1
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(w) < uint32(n+3) {
		goto u
	}
	h = n
v:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(J)
	K = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2520
	b = l1 + 1
	goto b
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = w - o + 4099
	g = Fn3535(m, o, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + x
	h = g + (n - o)
	goto v
a:
	return 0
p:
	Fn3370(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = Q
	goto q
r:
	Fn3371(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = T
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - r + 4099
	i = Fn3535(m, r, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + B
	j = i + (q - r)
	goto i
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, ad, ae, 13)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aw
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag&16 == 0 {
		goto w
	}
	s = C
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+44)))
	if aj&1 != 0 {
		goto y
	}
	D = s
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, D, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto A
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	b = l2
	goto b
w:
	Fn3370(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = ai
	goto x
y:
	Fn3371(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = al
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ap == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = E - u + 4099
	k = Fn3535(m, u, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	if k == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = k + F
	l = k + (t - u)
	goto m
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, y, z, k, l, A, f, X, B, Y, C, n, D, E, o int32
	var p, F, g, Z, G, aa, H, q, I, J, r, s, K, h, ab, L int32
	var ac, N, t, O, ad, ae, af, ag, d, P, Q, ah, ai, aj, ak, u int32
	var al, am, an, R, ao, ap, v, aq, ar, c, as, S, w, x, T, i int32
	var at, j, au, av, aw, ax, U, b, ay int32
	var e int64
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch y - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16:
		goto f
	case 15:
		goto g
	case 17:
		goto h
	default:
	}
	if y == 0 {
		goto i
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	U = l1
j:
	b = U
a:
	ay = m.G0
	m.G0 = ay + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ad == 1 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(S) < uint32(w+3) {
		goto m
	}
	j = w
n:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aw, l1, 45)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	b = l1 + 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(J) < uint32(r+1) {
		goto r
	}
	N = 62
	t = r
s:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t + O
	b = l1 + O
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(E) < uint32(o+1) {
		goto t
	}
	H = 60
	q = o
u:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2569
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q + I
	b = l1 + I
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(z) < uint32(k+1) {
		goto v
	}
	C = 45
	n = k
w:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(C)
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n + D
	b = l1 + D
	goto a
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = z - l + 4097
	f = Fn3535(m, l, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + A
	B = f + (k - l)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	C = Y
	n = B
	goto w
b:
	return 0
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = E - p + 4097
	g = Fn3535(m, p, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + F
	G = g + (o - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	H = aa
	q = G
	goto u
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = J - s + 4097
	h = Fn3535(m, s, K)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + K
	L = h + (r - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = ac
	t = L
	goto s
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, ae, af, 15)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	if Q == P {
		c = d
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai&16 == 0 {
		goto x
	}
	u = d
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+44)))
	if al&1 != 0 {
		goto z
	}
	R = u
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, R, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	if v != 0 {
		c = v
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ar != 0 {
		U = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = as
	b = l2
	goto a
x:
	Fn3370(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = ak
	goto y
z:
	Fn3371(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = an
	goto A
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = S - x + 4099
	i = Fn3535(m, x, T)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + T
	j = i + (w - x)
	goto n
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, i, v, q, w, r, f, x, y, c, g, z, A, B, C, b int32
	var D, E, F, G, d, H, I, J, K, j, s, k, e, L, N, t int32
	var u, O, P, Q, l, n, R, S, T, U, h, o, V, W, X, Y int32
	var Z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = i + v
	if uint32(p) < uint32(q+4) {
		goto h
	}
	c = q
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		goto j
	}
	if 1114111 < uint32(g) {
		goto k
	}
	if g&2095104 == 55296 {
		goto l
	}
	if uint32(g-64976) <= 31 {
		goto m
	}
	b = g
n:
	if b <= 589821 {
		goto o
	}
	if b <= 851965 {
		goto p
	}
	if b <= 983037 {
		goto q
	}
	if uint32(b-983038) < 2 {
		goto a
	}
	if uint32(b-1114110) < 2 {
		goto a
	}
	if 1 < uint32(b-1048574) {
		d = b
		goto b
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3119(m, D, E, 35)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = G
b:
	if uint32(d) <= 31 {
		goto r
	}
	if 32 < uint32(d-127) {
		j = d
		goto s
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3119(m, H, I, 7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = K
s:
	if 159 < uint32(j) {
		e = j
		goto g
	}
	s = j
t:
	k = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = k
	if 127 < uint32(k) {
		e = k
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	h = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + c
	return l1
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = p - i + 4100
	f = Fn3535(m, i, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + r
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + (w - i)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	c = f + y
	goto i
c:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3119(m, V, W, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 3
	return l1
j:
	o = 38
	goto e
k:
	o = 5
	goto e
l:
	o = 39
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3119(m, z, A, 35)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = C
	goto n
o:
	if b <= 327677 {
		goto v
	}
	if b <= 458749 {
		goto w
	}
	if uint32(b-458750) < 2 {
		goto a
	}
	if uint32(b-524286) < 2 {
		goto a
	}
	d = b
	goto b
v:
	if b <= 196605 {
		goto x
	}
	if uint32(b-196606) < 2 {
		goto a
	}
	if uint32(b-262142) < 2 {
		goto a
	}
	d = b
	goto b
x:
	if uint32(b-65534) < 2 {
		goto a
	}
	if uint32(b-131070) < 2 {
		goto a
	}
	d = b
	goto b
w:
	if uint32(b-327678) < 2 {
		goto a
	}
	if uint32(b-393214) < 2 {
		goto a
	}
	d = b
	goto b
p:
	if b <= 720893 {
		goto y
	}
	if uint32(b-720894) < 2 {
		goto a
	}
	if uint32(b-786430) < 2 {
		goto a
	}
	d = b
	goto b
y:
	if uint32(b-589822) < 2 {
		goto a
	}
	if uint32(b-655358) < 2 {
		goto a
	}
	d = b
	goto b
q:
	if uint32(b-851966) < 2 {
		goto a
	}
	if uint32(b-917502) < 2 {
		goto a
	}
	d = b
	goto b
g:
	if uint32(e) <= 2047 {
		goto z
	}
	if uint32(e) <= 65535 {
		goto A
	}
	if 2097151 < uint32(e) {
		h = 0
		goto d
	}
	l = 63
	n = 128
	R = e&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(R)
	S = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
	T = int32(uint32(e)>>6)&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(T)
	U = int32(uint32(e)>>12)&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(U)
	h = 4
	goto d
r:
	if 12 < uint32(d) {
		goto f
	}
	if int32(1)<<(uint(d)%32)&5632 == 0 {
		goto f
	}
	s = d
	goto t
z:
	L = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	h = 2
	goto d
A:
	t = 63
	u = 128
	O = e&t | u
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	P = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	Q = int32(uint32(e)>>6)&t | u
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(Q)
	h = 3
	goto d
}
func Fn3515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, h, P, l, Q, R, u, S, T, U, v, w, V, n, W int32
	var X, x, Y, Z, aa, y, ab, ac, e, i, j, o, ad, z, A, B int32
	var d, p, ae, C, af, s, ag, ah, ai, aj, ak, D, al, am, an, ao int32
	var E, ap, aq, q, ar, as, F, at, au, av, G, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, H, I, k, aG, t, J, aH, aI, r, aJ, aK int32
	var K, aL, aM, aN, L, N, aO, aP, aQ, c int32
	var f, aR, aS, aT, aU, aV, aW, g int64
	O = m.G0
	b = O - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if P&1 != 0 {
		goto j
	}
	switch h - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 3:
		goto m
	case 39:
		goto n
	default:
	}
	if h == 101 {
		goto o
	}
	if h != 181 {
		goto f
	}
	ab = Fn3518(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = ab
a:
	m.G0 = b + 48
	return c
p:
	aP = Fn3518(m, l0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	c = aP
	goto a
c:
	Fn3472(m, l0, l1, 11)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	c = k
	goto a
g:
	N = t - 168
	if 28 < uint32(N) {
		goto c
	}
	if int32(1)<<(uint(N)%32)&272629761 != 0 {
		c = k
		goto a
	}
	goto c
d:
	c = 0
	goto a
j:
	switch h - 40 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if h == 181 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(W+X<<2-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Y == 41 {
		goto s
	}
t:
	Fn3472(m, l0, l1, 23)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = 1
	goto a
q:
	w = 1
	Fn3472(m, l0, l1, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = w
	goto a
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(Q+R<<2-4)))
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if S == 41 {
		goto u
	}
v:
	Fn3472(m, l0, l1, 23)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = 1
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v - 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	c = 1
	goto a
u:
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if T == 2 {
		goto w
	}
	goto v
b:
	return 0
y:
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y - 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto d
s:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if Z == 2 {
		goto y
	}
	goto t
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	K = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aL == 41 {
		goto A
	}
B:
	Fn3472(m, l0, l1, 23)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = 1
	goto a
k:
	aH = Fn3510(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	goto a
n:
	aC = Fn3475(m, l0, l1, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I - 1
D:
	k = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aG&2 == 0 {
		c = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch t - 18 {
	case 0, 5, 14, 22, 37:
		c = k
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto c
	default:
	}
	J = t - 100
	if 24 < uint32(J) {
		goto g
	}
	if int32(1)<<(uint(J)%32)&16810081 == 0 {
		goto g
	}
	c = k
	goto a
o:
	aA = Fn3510(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = aA
	goto a
m:
	aw = Fn3481(m, l0, l1, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+144)) = 3
	c = 1
	goto a
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(e) {
		d = e
		p = e
		goto e
	}
	j = e
	o = e
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = ad - 9
	if 23 < uint32(z) {
		d = j
		p = o
		goto e
	}
	if int32(1)<<(uint(z)%32)&8388627 == 0 {
		d = j
		p = o
		goto e
	}
	A = 1
	B = j + A
	if B != i {
		j = B
		o = o + A
		goto E
	}
	d = i
	p = i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ae + (p - e)
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if d != i {
		goto F
	}
G:
	s = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s
	if s != 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == ak {
		goto h
	}
	D = Fn3479(m, l0, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D
	if D == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if am == 0 {
		goto J
	}
K:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+144)) = 3
	c = 1
	goto a
F:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af != d {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
		goto G
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	s = 0
	goto H
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ag == 0 {
		goto L
	}
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = 3
	c = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto M
h:
	E = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ap == aq {
		c = E
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ar+as<<2-4)))
	at = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if at == 41 {
		goto N
	}
O:
	Fn3472(m, l0, l1, 23)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = E
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto K
P:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = G - 1
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto d
N:
	au = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if au == 2 {
		goto P
	}
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+144)) = 3
	c = 1
	goto a
R:
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if L == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L - 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto d
A:
	aM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aM == 2 {
		goto R
	}
	goto B
	goto i
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, r, ah, s, ai, aj, C, D, ak, k, t, al, am, E, F, an int32
	var u, G, H, I, J, K, ao, h, L, v, N, O, P, ap, aq, l int32
	var n, b, ar, Q, R, as, at, S, au, av, d, o, c, aw, ax, T int32
	var ay, w, e, p, az, U, aA, aB, aC, aD, aE, aF, f, aG, V, aH int32
	var aI, x, y, aJ, W, X, Y, g, q, aK, Z, aL, aM, aN, aO, aP int32
	var i, aQ, aa, ab, ac, z, A, B, ad, ae, af, ag, aR int32
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967292 {
		goto k
	}
	s = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 6 {
		goto l
	}
	C = 1
	D = Fn9547(m, s, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D == 0 {
		ab = s
		ac = C
		goto f
	}
	k = D
m:
	t = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 6 {
		goto n
	}
	E = 2
	F = Fn9547(m, t, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if F == 0 {
		ab = t
		ac = E
		goto f
	}
	u = F
o:
	if r == 2 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 3 {
		h = 1
		goto g
	}
	H = 2
	if G != H {
		goto q
	}
	h = 0
g:
	L = 0
	if r != 4 {
		l = L
		n = h
		goto c
	}
	v = l0 + 96
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if N != 6 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	l = aq
	n = h
c:
	b = Fn3621(m, l, 4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if b != 0 {
		goto s
	}
t:
	return
h:
	Fn9530(m, ag, af, 0, ae, ad)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return
k:
	Fn9529(m, 2, 4)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		ad = j
		ae = j
		af = j
		ag = 1
		goto h
	}
a:
	return
e:
	ad = z
	ae = A
	af = B
	ag = 9
	goto h
f:
	z = ab
	A = 4
	B = ac
	goto e
l:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	k = aj
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	u = am
	goto o
p:
	l = j
	n = j
	goto c
q:
	I = 3
	J = l0 + 80
	K = Fn9550(m, J, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if K == 2 {
		z = J
		A = H
		B = I
		goto e
	}
	h = base.B2i32(K != 0)
	goto g
r:
	if N == 1 {
		l = L
		n = h
		goto c
	}
	O = 4
	P = Fn9547(m, v, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if P != 0 {
		l = P
		n = h
		goto c
	}
	z = v
	A = 5
	B = O
	goto e
s:
	Q = (l2 - 2) & -3
	if uint32(l2-3) <= 1 {
		goto u
	}
	S = 0
	au = Fn3624(m, k, u, b, S, base.B2i32(Q == S))
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
v:
	if uint32(d) <= 4294967279 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto t
u:
	R = 0
	as = Fn3627(m, base.B2i32(Q == R), k, u, R, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto v
w:
	o = k + 16
	c = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if n != 0 {
		goto x
	}
	if b == 22405776 {
		goto i
	}
	if uint32(d) < uint32(c) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	i = aH
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aQ&64 != 0 {
		goto y
	}
	aa = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	return
x:
	if d != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	f = aw
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aG&64 != 0 {
		goto C
	}
	V = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	return
j:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = ax & 7
	if T != 0 {
		goto E
	}
	aE = Fn3631(m, o, c, 0, d, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
	goto b
A:
	if b == 22405776 {
		goto j
	}
	if c != 0 {
		goto j
	}
	goto B
E:
	if c == 0 {
		goto F
	}
	w = T * d
	if uint32(w) < uint32(c) {
		goto G
	}
	e = c
H:
	if 2 <= uint32(e) {
		goto I
	}
	if w == 0 {
		goto J
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[19])))
	f = aD
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	f = ay
	goto b
G:
	e = w
	goto H
I:
	p = Fn9493(m, e, 1, 24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	U = p + 16
	if e != 0 {
		goto K
	}
L:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(e+U))) = uint8(aA)
	f = p
	goto b
K:
	base.MemoryCopy(m, U, o, e)
	goto L
J:
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	f = aB
	goto b
C:
	V = 6
	goto D
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = aI & 7
	if x != 0 {
		goto M
	}
	aO = Fn3631(m, o, c, d, -1, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = aO
	goto d
M:
	y = x * d
	if uint32(c) <= uint32(y) {
		goto N
	}
	W = y + o
	X = 0 - x
	Y = c - y
	if uint32(X) < uint32(Y) {
		goto O
	}
	g = Y
P:
	if 2 <= uint32(g) {
		goto Q
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[19])))
	i = aN
	goto d
N:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	i = aJ
	goto d
O:
	g = X
	goto P
Q:
	q = Fn9493(m, g, 1, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	Z = q + 16
	if g != 0 {
		goto R
	}
S:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(g+Z))) = uint8(aL)
	i = q
	goto d
R:
	base.MemoryCopy(m, Z, W, g)
	goto S
y:
	aa = 6
	goto z
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var u, B, f, v, d, h, w, p, e, C, D, x, i, E, F, g int32
	var j, y, z, n, G, H, q, k, l, N, O, P, Q, I, J, r int32
	var R, o, K, L, b, a, s, A, t int32
	u = *(*int32)(unsafe.Add(c, uint32(l0)))
	B = *(*int32)(unsafe.Add(c, uint32(l1)))
	f = u + B
	if B == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	v = l2
	d = u
i:
	h = d + 1
	w = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	p = base.I32_extend8_s(w)
	if 0 <= p {
		b = w
		a = h
		goto a
	}
	if 93 < uint32((p+95)&255) {
		goto d
	}
	if uint32(f) <= uint32(h) {
		goto d
	}
	e = d + 2
	C = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if 93 < uint32((C+95)&255) {
		goto j
	}
	D = w*94 + C
	x = D - 15295
	i = D - 15134
	if uint32(i) <= 298 {
		goto k
	}
	if uint32(i-1289) <= 93 {
		goto l
	}
	if 7968 < uint32(i) {
		goto m
	}
e:
	K = x<<1 + 22056768
n:
	L = int32(*(*uint16)(unsafe.Add(c, uint32(K))))
	if L != 0 {
		b = L
		a = e
		goto a
	}
o:
	b = -1
	a = e
a:
	*(*int32)(unsafe.Add(c, uint32(v))) = b
	s = v + 4
	if uint32(f) <= uint32(a) {
		A = s
		t = a
		goto f
	}
	if uint32(s) < uint32(l2+l3<<2) {
		v = s
		d = a
		goto i
	}
	A = s
	t = a
f:
	*(*int32)(unsafe.Add(c, uint32(l0))) = t
	*(*int32)(unsafe.Add(c, uint32(l1))) = f - t
	return (A - l2) >> 2
c:
	A = l2
	t = u
	goto f
d:
	if p != -114 {
		goto g
	}
	if uint32(f) <= uint32(h) {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if 63 <= uint32((E+95)&255) {
		goto p
	}
	F = E + 65216
q:
	b = F
	a = d + 2
	goto a
j:
	b = -1
	a = e
	goto a
m:
	if uint32(i) <= 8056 {
		goto o
	}
	b = i + 49287
	a = e
	goto a
k:
	switch x - 31 {
	case 0:
		b = 65340
		a = e
		goto a
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto e
	case 29:
		goto t
	case 49:
		goto u
	case 50:
		goto v
	default:
	}
	if x != 137 {
		goto e
	}
	b = 65506
	a = e
	goto a
v:
	b = 65505
	a = e
	goto a
u:
	b = 65504
	a = e
	goto a
t:
	b = 65293
	a = e
	goto a
s:
	b = 8741
	a = e
	goto a
r:
	b = 65374
	a = e
	goto a
l:
	K = i<<1 + 22137630
	goto n
g:
	g = -1
	if p != -113 {
		b = g
		a = h
		goto a
	}
	if uint32(f) <= uint32(h) {
		b = g
		a = h
		goto a
	}
	if f == d+2 {
		goto w
	}
	j = d + 3
	y = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if 93 < uint32((y+95)&255) {
		b = g
		a = j
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(d)+2)))
	if 93 < uint32((z+95)&255) {
		b = g
		a = j
		goto a
	}
	n = y*94 + z - 15134
	if uint32(n) <= 7371 {
		goto x
	}
	if uint32(n-7869) <= 187 {
		goto y
	}
	if 8056 < uint32(n) {
		goto z
	}
	J = 0
A:
	o = J
h:
	if o == 166 {
		goto B
	}
	if o == 0 {
		b = g
		a = j
		goto a
	}
	b = o
	a = j
	goto a
p:
	F = -1
	goto q
w:
	b = g
	a = f
	goto a
x:
	G = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[20]))))
	if G == 126 {
		goto C
	}
	H = G
D:
	o = H & 65535
	goto h
C:
	H = -162
	goto D
b:
	R = int32(*(*uint16)(unsafe.Add(c, uint32(r<<1)+uint32(_consts[21]))))
	o = R
	goto h
E:
	r = l - 2
	goto b
F:
	r = l - 1
	goto b
y:
	q = y<<8 | z
	k = 22490912
	l = 3
G:
	N = int32(*(*uint16)(unsafe.Add(c, uint32(k))))
	if N == q {
		goto H
	}
	O = int32(*(*uint16)(unsafe.Add(c, uint32(k+2))))
	if q == O {
		goto E
	}
	P = int32(*(*uint16)(unsafe.Add(c, uint32(k+4))))
	if q == P {
		goto F
	}
	Q = int32(*(*uint16)(unsafe.Add(c, uint32(k+6))))
	if q == Q {
		r = l
		goto b
	}
	I = l + 4
	if I != 391 {
		k = k + 8
		l = I
		goto G
	}
	b = g
	a = j
	goto a
H:
	r = l - 3
	goto b
z:
	J = n + 50227
	goto A
B:
	b = 65508
	a = j
	goto a
}
func Fn4351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, c, y, j, b, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, p, h, O, q, P, Q, R, r, s, S, T, U int32
	var V, W, t, X, f, g, Y, Z, aa, ab, l, ac, n, ad, ae, d int32
	var af, ag, ah, ai, i, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, k, u, ax, ay, az, aA, aB, aC, aD, v, aE, aF, aG int32
	var aH, aI, w, x, aJ, aK, aL, aM, aN, aO, aP int32
	o = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + -9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + -16
	A = Fn9565(m, z, 9227874, e+-48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if S == s {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if T != 0 {
		goto d
	}
	t = 8503687
m:
	Fn11878(m, s, t, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn9543(m, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q == p {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q&-1008 != 0 {
		goto e
	}
	Fn11215(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto l
n:
	Fn11600(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
o:
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f-12))) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = g
	l = f - 24
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*int32)(unsafe.Add(a, uint32(f-52))) = ac
	n = f - 20
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = f - 88
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, ae, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto t
	}
	aN = Fn28015(m, b+32, 9211274)
	a = m.M
	if aN != 0 {
		goto u
	}
f:
	Fn11805(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	U = Fn9574(m, l1, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if W != 0 {
		goto b
	}
	t = 8513064
	goto m
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	goto s
t:
	i = f - 80
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if al == 0 {
		goto v
	}
w:
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	k = f - 74
	u = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if u&1 != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if ay&8 == 0 {
		goto x
	}
	aA = Fn4362(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aD = aC | 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aD)
	if aA == 0 {
		goto c
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aE == 7 {
		goto y
	}
	Fn4338(m, d, l1, v, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ - 1
	aK = Fn28015(m, i, 9211274)
	a = m.M
	if aK == x {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn4332(m, aL, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = Fn4389(m, d, am, 2, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	goto w
x:
	az = u | 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(az)
	goto h
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4338(m, d, l1, v, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	Fn4332(m, b, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, b, u, T, v, U, V, W, f, g, X, w, Y, x, h, i int32
	var Z, y, aa, z, j, k, ab, A, ac, B, l, n, ad, C, ae, D int32
	var E, af, o, ag, ah, p, ai, aj, q, ak, al, F, am, an, d, ao int32
	var r, G, H, ap, I, J, aq, ar, as, K, c, at, L, au, N, av int32
	var O, e, aw, P, ax, Q, ay, R, az, s, aA, aB, aC, aD, aE, t int32
	S = m.G0
	b = S - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[24]))
	if u == 0 {
		goto d
	}
	if l1 != 24 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T == 0 {
		goto d
	}
	v = Fn4525(m, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	Fn9443(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if l2 != 0 {
		goto j
	}
	x = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	if l3 != 0 {
		goto l
	}
	z = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if l4 != 0 {
		goto n
	}
	B = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if l5 != 0 {
		goto p
	}
	D = 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	if af&4 == 0 {
		q = E
		goto e
	}
	o = Fn9474(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, o, ah, int32(156))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ai&64 != 0 {
		q = o
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	q = o
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = 0
	Fn10039(m, q, ak, al, b+112, 5, b+32, F, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	switch an {
	case 0:
		s = 1
		goto f
	default:
	case 4:
		goto r
	}
	d = Fn10026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = b + 112
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G == 10 {
		goto s
	}
	I = r
	J = G
t:
	switch J&255 - 2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8, 9, 13, 15:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 12:
		goto F
	case 14:
		goto G
	case 16:
		goto H
	case 17:
		goto I
	default:
		K = 8710982
	}
J:
	c = K
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 16
	Fn11880(m, 8921183, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	N = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto c
	}
	if L&128 != 0 {
		goto K
	}
	Fn9443(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	s = 1
f:
	Fn11805(m, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn11805(m, b+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = s
g:
	m.G0 = b + 128
	return t
a:
	return 0
h:
	t = 1
	goto g
i:
	t = 0
	goto g
j:
	f = Fn28022(m, l2)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = g + 16
	if f != 0 {
		goto L
	}
M:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+w))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	x = 262
	goto k
L:
	base.MemoryCopy(m, w, l2, f)
	goto M
l:
	h = Fn28022(m, l3)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	if h != 0 {
		goto N
	}
O:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	z = 262
	goto m
N:
	base.MemoryCopy(m, y, l3, h)
	goto O
n:
	j = Fn28022(m, l4)
	a = m.M
	k = Fn9490(m, j&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	A = k + 16
	if j != 0 {
		goto P
	}
Q:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(j+A))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	B = 262
	goto o
P:
	base.MemoryCopy(m, A, l4, j)
	goto Q
p:
	l = Fn28022(m, l5)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	C = n + 16
	if l != 0 {
		goto R
	}
S:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l+C))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	D = 262
	goto q
R:
	base.MemoryCopy(m, C, l5, l)
	goto S
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(O) < 3 {
		s = O
		goto f
	}
	e = Fn10026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + P
	Fn11882(m, 9108307, b+P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q&64 != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	R = ay - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto c
	}
	if Q&128 != 0 {
		goto T
	}
	Fn9443(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
H:
	K = 8705109
	goto J
v:
	c = 8780740
	goto b
u:
	c = 8800673
	goto b
C:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c = 8493992
	goto b
G:
	c = 8896023
	goto b
F:
	c = 8891287
	goto b
z:
	c = 8414685
	goto b
E:
	c = 8839066
	goto b
D:
	c = 8839331
	goto b
B:
	c = 8869551
	goto b
y:
	c = 8758555
	goto b
x:
	c = 8494133
	goto b
w:
	c = 8459864
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c = as + 16
	goto b
s:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = ap
	goto t
K:
	Fn28045(m, d)
	a = m.M
	goto c
T:
	Fn28045(m, e)
	a = m.M
	goto c
}
func Fn4727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, ai, G, s, H, t, u, aj, I, ak, e, h, i int32
	var al, am, J, f, an, ao, v, ap, aq, ar, as, at, au, av, K, aw int32
	var j, k, ax, L, ay, N, az, aA, O, aB, P, aC, c, aD, Q, aE int32
	var aF, w, x, aG, R, y, S, l, n, aH, T, aI, aJ, U, z, V int32
	var A, o, aK, aL, aM, W, aN, aO, B, C, aP, X, D, Y, p, q int32
	var aQ, Z, aR, aS, aa, E, ab, F, r, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, ac, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, d, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, g, bn, bo, bp, ad, bq, br int32
	var bs, ae, bt int32
	_, _, _, _, _, _, _, _, _ = as, aD, aE, aM, aN, aX, a5, a9, bl
	af = m.G0
	b = af - 112
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 108
	ah = Fn9565(m, ag, 8626544, b - -64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	if G != 0 {
		e = G
		goto f
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if H == s {
		e = s
		goto f
	}
	t = H
p:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto q
	}
r:
	I = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if I != 0 {
		t = I
		goto p
	}
	e = s
f:
	if e == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i = e + 16
	if uint32(h) < 8 {
		j = h
		k = i
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(e+19)))
	if al^1918986352|(am^791624306) != 0 {
		j = h
		k = i
		goto c
	}
	J = 0
	f = Fn4841(m, i, h, J, 2, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		j = h
		k = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(ao) < 8 {
		c = f
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(v+3)))
	if ap^1918986352|(aq^791624306) != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	ar = *(*int32)(unsafe.Add(a, _consts[26]))
	as = Fn10008(m, ar, 0, 9280629, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	K = av - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
d:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = Fn4880(m, bb, bc, bd, be, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto t
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn != g+16 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bo&64 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bp - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto e
	}
	Fn9443(m, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	if d == 0 {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = bs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = Fn4885(m, b+92)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = 0
	goto d
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	d = 0
	goto d
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[26]))
	a5 = Fn10008(m, a4, 0, 8924924, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	aD = 25547364
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto x
	}
	w = Q
y:
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aG|w)<<2)))
	if R == -1 {
		goto z
	}
	y = R + x
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == c {
		A = y
		goto k
	}
	l = y
	n = S
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aH != w {
		goto h
	}
	if n == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aI {
		goto h
	}
	aJ = Fn28009(m, n+16, c+16, T)
	a = m.M
	if aJ == 0 {
		A = l
		goto k
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto B
	}
	z = U + x
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != c {
		l = z
		n = V
		goto A
	}
	A = z
k:
	o = A
l:
	if o != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aL != 1 {
		goto m
	}
	aM = 25547688
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto D
	}
	B = W
E:
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	X = *(*int32)(unsafe.Add(a, uint32(C+(aP|B)<<2)))
	if X == -1 {
		goto F
	}
	D = X + C
	Y = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Y == c {
		F = D
		goto n
	}
	p = D
	q = Y
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aQ != B {
		goto i
	}
	if q == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != aR {
		goto i
	}
	aS = Fn28009(m, q+16, c+16, Z)
	a = m.M
	if aS == 0 {
		F = p
		goto n
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa == -1 {
		goto H
	}
	E = aa + C
	ab = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ab != c {
		p = E
		q = ab
		goto G
	}
	F = E
n:
	r = F
o:
	if r == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	aU = Fn4885(m, b+92)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		d = c
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	aW = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = Fn10008(m, aW, 0, 8455661, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
c:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if ax&8 == 0 {
		goto J
	}
K:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ay == 1 {
		goto L
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = Fn4841(m, az, aA, b+88, 2, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 16
	aC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	c = O
	goto g
N:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+104))
	e = ak
	goto f
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 1 {
		goto N
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = 0
	k = 9357320
	goto c
J:
	L = Fn11258(m, 25547364, k, j)
	a = m.M
	if L != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto K
L:
	N = Fn11258(m, 25547688, k, j)
	a = m.M
	if N != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto M
x:
	aE = Fn11774(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aF
	goto y
z:
	o = 0
	goto l
B:
	o = 0
	goto l
C:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	d = c
	goto d
D:
	aN = Fn11774(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aO
	goto E
F:
	r = 0
	goto o
H:
	r = 0
	goto o
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto m
t:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	bk = *(*int32)(unsafe.Add(a, _consts[26]))
	bl = Fn10008(m, bk, 0, 8927773, b+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, J, b, d, K, w, x, L, N, O, y, P, Q, R, S, T int32
	var U, V, W, X, Y, g, h, Z, aa, z, ab, A, ac, ad, ae, o int32
	var B, p, af, C, i, j, q, ag, ah, e, D, ai, k, r, E, F int32
	var aj, ak, al, s, t, am, an, f, G, ao, l, u, H, I, ap, aq int32
	var ar, v, as, at, c int32
	_, _, _, _, _, _ = S, U, Z, ad, ak, aq
	n = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	d = l0 + 16
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 1
	x = l2 ^ w
	L = Fn4831(m, d, K, b+76, b+68, x, n, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = 1
	P = Fn4831(m, d, O, b+76, b+68, x, y, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == -2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	U = Fn11852(m, l5, 0, 8439625, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 80
	return c
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = Fn4832(m, d, W, l1, l2, l3, b - -64, b+72)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C != 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(i) < 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = Fn28008(m, j, 122, i)
	a = m.M
	if q == 0 {
		goto d
	}
	if i+j-q < 2 {
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q)+1)))
	if ag != 28777 {
		goto d
	}
	ah = m.G0
	e = ah - 16
	m.G0 = e
	D = Fn4833(m, l0, l1, l2, l3, e+12, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != -1 {
		goto n
	}
o:
	s = -1
h:
	m.G0 = e + 16
	c = s
	goto b
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	S = Fn11852(m, l5, 0, 8547944, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = -1
	goto b
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	if h&224 == 128 {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if h&96 == 0 {
		goto e
	}
	if h&128 != 0 {
		goto e
	}
	if z&1 == 0 {
		goto e
	}
	ab = Fn11258(m, g+36, 8629929, 14)
	a = m.M
	if ab != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ad = Fn11852(m, l5, 0, 8779440, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = -1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Z = Fn11852(m, l5, 0, 8538588, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = -1
	goto b
f:
	af = p | 4
	*(*uint16)(unsafe.Add(a, uint32(g)+228)) = uint16(af)
	c = 0
	goto b
i:
	B = 0
	if o&128 == B {
		c = B
		goto b
	}
	p = o
	goto f
e:
	if z&1 == 0 {
		p = h
		goto f
	}
	o = h
	goto i
q:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ac != 0 {
		o = A
		goto i
	}
	p = A
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	c = -1
	goto b
c:
	as = Fn4833(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto b
d:
	t = Fn28008(m, j, 116, i)
	a = m.M
	if t == 0 {
		goto c
	}
	if i+j-t < 2 {
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(t)+1)))
	if am != 29281 {
		goto c
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	G = Fn4833(m, l0, l1, l2, l3, f+12, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G != -1 {
		goto r
	}
s:
	v = -1
j:
	m.G0 = f + 16
	c = v
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	r = int32(*(*uint16)(unsafe.Add(a, uint32(k)+228)))
	if l2 != 0 {
		goto t
	}
	E = 0
u:
	F = r&65407 | E
	*(*uint16)(unsafe.Add(a, uint32(k)+228)) = uint16(F)
	if r&32 != 0 {
		s = D
		goto h
	}
	if r&8 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 16
	ak = Fn11852(m, l5, 4096, 8621320, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
t:
	E = 128
	goto u
v:
	aj = F&65439 | 32
	*(*uint16)(unsafe.Add(a, uint32(k)+228)) = uint16(aj)
	s = 0
	goto h
r:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l)+228)))
	if l2 != 0 {
		goto w
	}
	H = 0
x:
	I = u&65407 | H
	*(*uint16)(unsafe.Add(a, uint32(l)+228)) = uint16(I)
	if u&64 != 0 {
		v = G
		goto j
	}
	if u&8 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 16
	aq = Fn11852(m, l5, 4096, 8621198, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
w:
	H = 128
	goto x
y:
	ap = I&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(l)+228)) = uint16(ap)
	v = 0
	goto j
}
func Fn6210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ao, k, A, B, ap, C, D, E, F, G, H, I, aq, e, s int32
	var d, J, ar, as, K, at, l, au, av, aw, g, ax, L, N, O, ay int32
	var t, P, az, n, aA, aB, Q, h, R, S, f, aC, T, aD, u, v int32
	var U, V, W, o, X, p, Y, Z, aE, aa, ab, aF, ac, i, aG, ad int32
	var ae, af, aH, w, ag, aI, q, aJ, aK, aL, aM, ah, aN, aO, aP, b int32
	var aQ, ai, aj, ak, aR, x, al, aS, aT, j, am, aU, aV, y, z, aW int32
	var an, aX, c, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5 int64
	_, _ = aK, a0
	r = 0
	ao = m.G0
	k = ao - 16
	m.G0 = k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(A) {
		goto j
	}
	if A == 0 {
		e = r
		goto d
	}
	D = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto k
	}
	if E == 1 {
		e = r
		goto d
	}
	F = 9
	G = 19
	H = D
	I = 1
l:
	Fn9530(m, F, I, 0, G, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
a:
	m.G0 = k + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if au&16 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(s-12)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = Fn9661(m, av, aw, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L&65280 == 0 {
		n = g
		goto h
	}
	if L&255 == 10 {
		goto n
	}
	t = g
o:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
	n = t
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l1))) = a2
	goto a
j:
	B = 1
	Fn9529(m, 0, B)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		C = 0
		F = B
		G = r
		H = C
		I = C
		goto l
	}
b:
	return
k:
	e = D
	goto d
m:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if J != 0 {
		goto p
	}
q:
	K = 0
	Fn11878(m, K, 8491231, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	if ar == as {
		goto a
	}
	goto q
g:
	if e == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = s - 12
	if l != 0 {
		goto s
	}
	S = R
t:
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	if h != f {
		goto u
	}
	aa = Q
	ab = h
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab != aF {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac < 16 {
		goto e
	}
	i = ac + aa
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aG == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ad&65280 == 0 {
		q = i
		goto i
	}
	if ad&255 == 10 {
		goto w
	}
	w = i
x:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
	q = w
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l1))) = a3
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = N + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if ay == 0 {
		n = O
		goto h
	}
	t = O
	goto o
r:
	Fn9537(m, 1, 8549339, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[34]))
	a0 = Fn9987(m, aZ, 8676830, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
e:
	aK = 25638380
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[35])) = aM
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	b = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ah, aN, 0, d+8, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = aL
	if b != k {
		goto z
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aT != 10 {
		c = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	an = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if an&65280 == 0 {
		c = b
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	c = b
c:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	goto a
s:
	S = l + 20
	goto t
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aC&1 != 0 {
		goto B
	}
	W = h
C:
	o = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(o == f)
	if o == f {
		p = X
		goto f
	}
	if o != 0 {
		W = o
		goto C
	}
	p = X
f:
	Y = p
D:
	if Y == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aa = Z
	ab = aE
	goto v
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if T == 0 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+288))
	u = aD
	v = T - 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = base.B2i32(U == f)
	if U == f {
		p = V
		goto f
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto F
	}
	p = V
	goto f
E:
	Y = 0
	goto D
w:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = ae + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aH == 0 {
		q = af
		goto i
	}
	w = af
	goto x
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai&65280 == 0 {
		c = b
		goto c
	}
	if ai&255 == 10 {
		goto G
	}
	x = b
H:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aS + 1
	c = x
	goto c
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = aj + 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if aR == 0 {
		c = ak
		goto c
	}
	x = ak
	goto H
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn9486(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	c = b
	goto c
}
func Fn6534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, c, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, p, bG, bH int32
	var bI, e, bJ, w, D, bK, q, f, E, bL, b, W, bM, X, bN, Y int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, Z, F, aa, ab, ac, ad int32
	var ae, G, H, I, af, ag, ah, ai, aj, ak, al, am, g, an, ao, h int32
	var ap, aq, i, ar, as, j, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, J, K, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, L, N, aY, aZ, a0, a1, a2, a3, a4 int32
	var O, P, a5, a6, a7, a8, a9, ba, Q, R, bb, bc, bd, bY, bZ, b0 int32
	var r, k, b1, x, b2, b3, b4, be, b5, b6, b7, b8, b9, ca, cb, cc int32
	var s, l, cd, y, ce, cf, cg, bf, bg, ch, d, z, ci, cj, bh, ck int32
	var cl, bi, cm, cn, co, bj, cp, cq, cr, bk, cs, ct, bl, cu, cv, cw int32
	var cx, cy, bm, cz, t, n, cA, A, cB, cC, cD, bn, bo, cE, S, bp int32
	var cF, u, o, cG, B, cH, cI, cJ, bq, T, br, cK, cL, cM, cN, cO int32
	var bs, cP int32
	var U, C, v, cQ, bt, V int64
	_, _ = bH, cN
	bu = m.G0
	c = bu - 80
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 72
	bw = Fn9565(m, bv, 8509700, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == -1 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bA != 24 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bD != 32 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(p) <= 15 {
		goto g
	}
	if 4294967287 <= uint32(p) {
		goto h
	}
	e = Fn9490(m, p&-8+24)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	if 16 <= uint64(C) {
		goto i
	}
	T = -1
j:
	br = c + 56
	if br != 0 {
		goto k
	}
l:
	if T != 0 {
		goto m
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(uint64(V) <= 4294967270)&base.B2i32(uint64(V) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bs = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(bs+w))) = uint8(cP)
b:
	m.G0 = c + 80
	return
a:
	return
d:
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
e:
	bB = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9541(m, bB, 3, 8750329, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
f:
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9541(m, bE, 4, 8747892, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	bG = *(*int32)(unsafe.Add(a, _consts[36]))
	bH = Fn9987(m, bG, 8424513, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
i:
	v = C - 16
	E = 16
	bL = m.G0
	b = bL - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	W = 12
	bM = *(*int32)(unsafe.Add(a, uint32(q+W)))
	X = 8
	bN = *(*int32)(unsafe.Add(a, uint32(q+X)))
	Y = 4
	bO = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bR = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bS = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bT = *(*int32)(unsafe.Add(a, uint32(f+W)))
	bU = *(*int32)(unsafe.Add(a, uint32(f+X)))
	bV = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = bW
	F = bX
	aa = 857760878
	ab = 1634760805
	ac = 2036477234
	ad = bM
	ae = bO
	G = bT
	H = bU
	I = bV
	af = bP
	ag = bQ
	ah = bS
	ai = 1797285236
	aj = bN
	ak = bR
	al = 10
o:
	am = F + ab
	g = 16
	an = base.I32_rotl(Z^am, g)
	ao = an + ah
	h = 12
	ap = base.I32_rotl(ao^F, h)
	aq = ap + am
	i = 8
	ar = base.I32_rotl(aq^an, i)
	as = ar + ao
	j = 7
	at = base.I32_rotl(as^ap, j)
	au = G + ai
	av = base.I32_rotl(ad^au, g)
	aw = av + af
	ax = base.I32_rotl(aw^G, h)
	ay = ax + au
	az = at + ay
	aA = ac + H
	aB = base.I32_rotl(aj^aA, g)
	aC = aB + ag
	aD = base.I32_rotl(aC^H, h)
	aE = aD + aA
	aF = base.I32_rotl(aE^aB, i)
	aG = base.I32_rotl(az^aF, g)
	aH = aa + I
	aI = base.I32_rotl(ae^aH, g)
	aJ = aI + ak
	aK = base.I32_rotl(aJ^I, h)
	aL = aK + aH
	aM = base.I32_rotl(aL^aI, i)
	aN = aM + aJ
	aO = aG + aN
	aP = base.I32_rotl(aO^at, h)
	J = aP + az
	K = base.I32_rotl(J^aG, i)
	aQ = K + aO
	aR = base.I32_rotl(av^ay, i)
	aS = aR + aw
	aT = base.I32_rotl(aS^ax, j)
	aU = aT + aE
	aV = base.I32_rotl(aU^aM, g)
	aW = aV + as
	aX = base.I32_rotl(aW^aT, h)
	L = aX + aU
	N = base.I32_rotl(L^aV, i)
	aY = N + aW
	aZ = aC + aF
	a0 = base.I32_rotl(aZ^aD, j)
	a1 = a0 + aL
	a2 = base.I32_rotl(a1^ar, g)
	a3 = a2 + aS
	a4 = base.I32_rotl(a3^a0, h)
	O = a4 + a1
	P = base.I32_rotl(O^a2, i)
	a5 = P + a3
	a6 = base.I32_rotl(aK^aN, j)
	a7 = a6 + aq
	a8 = base.I32_rotl(a7^aR, g)
	a9 = a8 + aZ
	ba = base.I32_rotl(a9^a6, h)
	Q = ba + a7
	R = base.I32_rotl(Q^a8, i)
	bb = R + a9
	bc = al - 1
	if bc != 0 {
		Z = P
		F = base.I32_rotl(aQ^aP, j)
		aa = O
		ab = Q
		ac = L
		ad = R
		ae = N
		G = base.I32_rotl(aY^aX, j)
		H = base.I32_rotl(a5^a4, j)
		I = base.I32_rotl(bb^ba, j)
		af = a5
		ag = bb
		ah = aY
		ai = J
		aj = K
		ak = aQ
		al = bc
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+E))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+44))) = R
	*(*int32)(unsafe.Add(a, uint32(b+40))) = K
	*(*int32)(unsafe.Add(a, uint32(b+36))) = N
	*(*int32)(unsafe.Add(a, uint32(b+32))) = P
	*(*int32)(unsafe.Add(a, uint32(b+28))) = J
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	bd = 16
	cQ = *(*int64)(unsafe.Add(a, uint32(q+bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	Fn27517(m, b+80, b+4, b+bd)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn27454(m, b+144, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = m.G0
	r = b0 - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 80
	k = 0
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+k))) = uint8(x)
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b2+k+1))) = uint8(x)
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b3+k+2))) = uint8(x)
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b4+k+3))) = uint8(x)
	be = k + 4
	if 64 != be {
		k = be
		goto p
	}
	Fn27455(m, b+144, bK, U)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn27455(m, b+144, 24419120, (0-U)&15)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn27455(m, b+144, D, v)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn27455(m, b+144, 24419120, (0-v)&15)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn27455(m, b+144, b+72, 8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn27455(m, b+144, b+72, 8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn27456(m, b+144, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = m.G0
	s = cc - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 144
	l = 0
q:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(cd+l))) = uint8(y)
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(ce+l+1))) = uint8(y)
	cf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cf+l+2))) = uint8(y)
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cg+l+3))) = uint8(y)
	bf = l + 4
	if 256 != bf {
		l = bf
		goto q
	}
	bg = 0
	ch = m.G0
	d = ch - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D + base.I32_wrap_i64(C) - E
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bg)
	z = bg
r:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = cj + z
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cl + z
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cn = ci | (ck ^ cm)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bj = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bj))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	cr = co | (cp ^ cq)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cr)
	bk = z + 2
	if bk != 16 {
		z = bk
		goto r
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cs)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bl = 1
	cu = ct - bl
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cu)
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	cx = int32(uint32(cv)>>2) ^ int32(uint32(cw)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bm = cy - bl
	cz = m.G0
	t = cz - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 48
	n = 0
s:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+n))) = uint8(A)
	cB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cB+n+1))) = uint8(A)
	cC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cC+n+2))) = uint8(A)
	cD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cD+n+3))) = uint8(A)
	bn = n + 4
	if 16 != bn {
		n = bn
		goto s
	}
	if w == 0 {
		S = bm
		goto c
	}
	if bm != 0 {
		goto t
	}
	Fn27518(m, w, D, v, b+4, b+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	S = 0
c:
	bp = 16
	cF = m.G0
	u = cF - bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b + bp
	o = 0
u:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+o))) = uint8(B)
	cH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cH+o+1))) = uint8(B)
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cI+o+2))) = uint8(B)
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cJ+o+3))) = uint8(B)
	bq = o + 4
	if 32 != bq {
		o = bq
		goto u
	}
	m.G0 = b + 400
	T = S
	goto j
t:
	bo = base.I32_wrap_i64(v)
	if bo != 0 {
		goto v
	}
w:
	S = -1
	goto c
v:
	base.MemoryFill(m, w, int32(0), bo)
	goto w
k:
	if T != 0 {
		goto x
	}
	bt = C - 16
y:
	*(*int64)(unsafe.Add(a, uint32(br))) = bt
	goto l
x:
	bt = 0
	goto y
m:
	Fn9443(m, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9443(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	cN = Fn9987(m, cM, 8424513, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, G, b, H, I, J, f, K, g, h, i, j, s, L, k, t int32
	var N, O, c, P, u, Q, R, l, v, w, x, n, o, p, q, r int32
	var S, T, y, U, e, V, W, X, Y, Z, aa int32
	var z, A, B, ab, ac, ad, ae, af, ag, C, ah, ai, aj, ak, al, am int64
	var D, an, ao, ap, aq, ar, as, E, at, F, au, av, aw, ax, ay, az int64
	_, _, _ = H, I, J
	d = 0
	z = 0
	G = m.G0
	b = G + -64
	m.G0 = b
	H = 25554304
	A = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = z
	I = 25554312
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = z
	J = 25554320
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = d
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(d)
	ab = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = 32
	g = base.I32_wrap_i64(int64(uint64(B) >> (uint(C) % 64)))
	h = base.I32_wrap_i64(int64(uint64(A) >> (uint(C) % 64)))
	i = base.I32_wrap_i64(B)
	j = base.I32_wrap_i64(A)
	if K != 2 {
		goto e
	}
	t = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 10 {
		goto f
	}
	c = t
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P != 7 {
		goto h
	}
	u = l0 - -64
	Q = Fn9633(m, u, 25554256, 25554304, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto j
	}
	v = 12
k:
	w = 2
	if l != 0 {
		goto l
	}
	x = 9
m:
	n = v
	o = w
	p = u
	q = l
	r = x
b:
	Fn9530(m, r, o, q, n, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[42])) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[43])) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[44])) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[45])) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[46])) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[47])) = am
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	D = 32
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(D)%64)
	*(*int64)(unsafe.Add(a, _consts[39])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(D)%64)
c:
	m.G0 = b - -64
	return
i:
	Fn9628(m, 25554304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if U == 0 {
		goto n
	}
	e = Fn11286(m, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(W) <= 1 {
		goto o
	}
	Fn11347(m, e, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn11805(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	F = 32
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(F)%64)
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[42])) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[43])) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[44])) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[45])) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[46])) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[47])) = az
	*(*int64)(unsafe.Add(a, _consts[39])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(F)%64)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
e:
	s = 2
	Fn9529(m, s, s)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		k = 0
		n = k
		o = k
		p = k
		q = d
		r = 1
		goto b
	}
a:
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	c = O + 8
	goto g
h:
	n = 6
	o = 1
	p = c
	q = d
	r = 9
	goto b
j:
	v = 0
	goto k
l:
	x = w
	goto m
n:
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[42])) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[43])) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[44])) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[45])) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[46])) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[47])) = as
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	E = 32
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(E)%64)
	*(*int64)(unsafe.Add(a, _consts[39])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(E)%64)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
o:
	Fn11346(m, e, 309, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, Y, b, Z, x, aa, k, ab, ac, y, ad, ae, l, af, z, A int32
	var ag, ah, ai, e, n, B, aj, i, g, ak, C, al, am, an, o, D int32
	var E, ao, ap, aq, F, ar, as, f, at, p, G, q, H, I, J, r int32
	var K, c, L, d, N, O, P, s, Q, j, au, R, h, av, aw, ax int32
	var ay, az, S, aA, aB, aC, T, aD, aE, aF, aG, U, aH, aI, aJ, aK int32
	var V, aL, W, aM, t, u, v, X, aN int32
	var aO int64
	_, _ = aE, aI
	w = 0
	Y = m.G0
	b = Y - 16
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 3 {
		goto f
	}
	k = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 4 {
		goto g
	}
	y = 1
	ad = Fn9553(m, k, b+12, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto c
	}
	t = 9
	u = k
	v = y
d:
	X = 0
	Fn9530(m, t, v, X, X, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	x = 3
	Fn9529(m, x, x)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		t = 1
		u = w
		v = w
		goto d
	}
a:
	return
c:
	l = l0 - -64
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af == 4 {
		goto h
	}
	A = 2
	ag = Fn9553(m, l, b+8, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = ai
j:
	if 0 < e {
		goto k
	}
	if e == 0 {
		goto l
	}
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	e = z
	goto j
i:
	t = 9
	u = l
	v = A
	goto d
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -2147483648-e < n {
		goto m
	}
	i = l0 + 80
	if uint32(n) < uint32(e) {
		goto n
	}
	h = Fn11265(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	aw = Fn11269(m, h, 0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if az != 0 {
		goto q
	}
	T = h
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn11307(m, T, aD, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if U == 0 {
		goto b
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = Fn11309(m, aH, i)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + V
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = aL - V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if W != 0 {
		goto s
	}
	goto b
m:
	B = 0
	Fn11878(m, B, 8930920, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	g = Fn11265(m, e+n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	C = 1
	al = Fn11269(m, g, C, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = o + D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = o
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = E
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aq != 0 {
		goto v
	}
	f = D
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if f == 0 {
		s = p
		goto e
	}
	G = f & 7
	if G == 0 {
		goto x
	}
	q = p
	H = G
y:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	I = q + 16
	J = H - 1
	if J != 0 {
		q = I
		H = J
		goto y
	}
	r = I
	K = f & -8
z:
	if uint32(f) < 8 {
		s = r
		goto e
	}
	c = r
	L = K
A:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	N = 8
	*(*int32)(unsafe.Add(a, uint32(c+N))) = d
	O = c + 128
	P = L - N
	if P != 0 {
		c = O
		L = P
		goto A
	}
	s = O
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q - 1
	if Q == 0 {
		goto b
	}
	j = s
B:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = au
	*(*int64)(unsafe.Add(a, uint32(j))) = aO
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R - 1
	if R != 0 {
		j = j + 16
		goto B
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	Fn9443(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + o
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = as
	goto w
x:
	r = p
	K = f
	goto z
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	Fn9443(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
q:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aC
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var b, ai, e, v, c, k, w, p, d, x, q, f, aj, ak, i, al int32
	var am, g, an, ao, y, z, ap, aq, l, A, B, j, C, D, E, F int32
	var r, s, G, H, I, J, t, ar, K, L, N, O, P, n, as, Q int32
	var at, R, au, S, av, T, U, h, u, V, aw, ax, ay, W, X, Y int32
	var Z, az, aa, ab, ac, ad, o, aA, ae, aB, af, aC, ag, aD, ah, aE int32
	var aF int32
	b = l5
	ai = m.G0
	e = ai - 32
	m.G0 = e
	if uint32(l4) < uint32(l7) {
		goto g
	}
	v = l7
h:
	if l9 != 0 {
		goto i
	}
	c = l7
j:
	if uint32(c) < uint32(l3) {
		goto k
	}
	k = c
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(k) <= uint32(2147483646-w) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	Fn11874(m, 1, 8751114, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	Fn11874(m, 1, 8751114, e+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = l4
	goto h
i:
	c = v
	goto j
k:
	k = l3
	goto l
m:
	p = w + k + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) <= uint32(x) {
		goto o
	}
	q = x
p:
	if q < 0 {
		goto n
	}
	f = q << 1
	if uint32(f) < uint32(p) {
		q = f
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != 1 {
		goto c
	}
	i = Fn9495(m, d, 1, f, 24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am & -513
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	A = l
q:
	B = l3 - c
	if uint32(B) <= uint32(l3) {
		goto r
	}
	j = 0
s:
	if l6 != 0 {
		goto t
	}
	U = l2
	h = j
	u = c
u:
	V = u + 1
	if V != 0 {
		goto v
	}
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay + u
	if l6 != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	W = h & 3
	if W != 0 {
		goto x
	}
	ab = h
y:
	if uint32(h-1) < 3 {
		goto b
	}
	ac = ab
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + o
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ad+aA)+16)) = uint8(b)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + o
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ae+aB)+16)) = uint8(b)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + o
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(af+aC)+16)) = uint8(b)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + o
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ag+aD)+16)) = uint8(b)
	ah = ac - 4
	if ah != 0 {
		ac = ah
		goto z
	}
b:
	m.G0 = e + 32
	return
o:
	A = d
	goto q
c:
	g = Fn9490(m, f&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ao + 1
	if y != 0 {
		goto A
	}
B:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		l = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	l = g
	goto d
a:
	return
A:
	z = 16
	base.MemoryCopy(m, g+z, d+z, y)
	goto B
r:
	j = B
	goto s
t:
	if b != 48 {
		r = l2
		s = c
		goto e
	}
	C = 0
	if l8|base.B2i32(l10 != C) == C {
		r = l2
		s = c
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + 1
	if l8 != 0 {
		goto C
	}
	E = 43
D:
	*(*uint8)(unsafe.Add(a, uint32(A+D)+16)) = uint8(E)
	F = 1
	r = l2 + F
	s = c - F
e:
	if uint32(l3) <= uint32(c) {
		goto f
	}
	G = j & 3
	if G != 0 {
		goto E
	}
	N = j
F:
	if 4294967292 < uint32(c-l3) {
		goto f
	}
	O = N
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + n
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(P+as)+16)) = uint8(b)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + n
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(Q+at)+16)) = uint8(b)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + n
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(R+au)+16)) = uint8(b)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + n
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(S+av)+16)) = uint8(b)
	T = O - 4
	if T != 0 {
		O = T
		goto G
	}
f:
	U = r
	h = -1
	u = s
	goto u
C:
	E = 45
	goto D
E:
	H = G
	I = j
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + t
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(J+ar)+16)) = uint8(b)
	K = I - t
	L = H - t
	if L != 0 {
		H = L
		I = K
		goto H
	}
	N = K
	goto F
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aw+ax+16, U, V)
	goto w
x:
	X = W
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + Z
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(Y+az)+16)) = uint8(b)
	aa = X - Z
	if aa != 0 {
		X = aa
		goto I
	}
	ab = h & -4
	goto y
}
func Fn7783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ac, b, i, F, ad, u, ae, af, G, H, ag, v, ah, j, p int32
	var w, I, ai, aj, ak, al, J, K, L, N, O, P, Q, x, y, z int32
	var A, am, an, ao, ap, aq, f, g, ar, as, R, S, at, q, B, r int32
	var C, k, au, T, av, aw, U, D, s, E, h, V, l, ax, ay, az int32
	var aA, aB, W, t, aC, aD, d, X, aE, n, aF, aG, aH, aI, aJ, e int32
	var o, aK, aL, aM, Y, aN, Z, aO, aP, aa, aQ, aR, aS, ab, aT, aU int32
	var aV, aW int32
	c = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967290 {
		goto o
	}
	u = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto p
	}
	G = 1
	H = Fn9547(m, u, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if H != 0 {
		v = H
		goto f
	}
	J = u
	K = G
	L = 4
q:
	x = J
	y = 9
	z = K
	A = L
g:
	Fn9530(m, y, z, 0, A, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	return
d:
	V = v + 16
	if h == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ax != 0 {
		goto r
	}
	Fn11806(m, l+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 6
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = 0
	t = Fn9281(m, V, ah, 8, aB|1, W, W, s, b+20, b+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9214(m, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto s
	}
	if d == 0 {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aR&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	Fn9443(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(t)+64)))
	aW = aV | 16
	*(*uint16)(unsafe.Add(a, uint32(t)+64)) = uint16(aW)
	goto h
j:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if au != 0 {
		goto t
	}
	Fn11806(m, k+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 4
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	D = U
	s = B
	E = r
	h = C
	goto d
b:
	Fn9213(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if as&16 != 0 {
		q = c
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[48]))
	if R != 0 {
		q = R
		goto k
	}
	S = Fn9271(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = S
	q = S
k:
	if f != 0 {
		B = q
		r = f
		C = g
		goto j
	}
	D = 1
	s = q
	E = 0
	h = g
	goto d
u:
	Fn9213(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	ap = Fn11511(m, O, 8435396, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = ap
	r = j
	C = p
	goto j
o:
	F = 1
	Fn9529(m, F, 5)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		x = c
		y = F
		z = c
		A = c
		goto g
	}
a:
	return
l:
	N = 5
	if i != N {
		f = j
		g = p
		goto b
	}
	O = l0 + 112
	P = 9
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Q == P {
		goto u
	}
	if Q == 1 {
		f = j
		g = p
		goto b
	}
	x = O
	y = P
	z = N
	A = 15
	goto g
f:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if i == 1 {
		f = c
		g = c
		goto b
	}
	j = l0 - -64
	if uint32(i) < 3 {
		f = j
		g = c
		goto b
	}
	p = l0 + 80
	if i == 3 {
		f = j
		g = p
		goto b
	}
	w = l0 + 96
	I = 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == I {
		goto v
	}
	ak = Fn9553(m, w, b+24, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto l
	}
	J = w
	K = I
	L = 0
	goto q
p:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	v = af
	goto f
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	goto l
t:
	T = 0
	Fn9640(m, k, T)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = T
	s = B
	E = r
	h = C
	goto d
r:
	Fn9642(m, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if d != 0 {
		goto w
	}
	X = 8590163
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Fn8929(m, 0, 2, 9234137, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if D != 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aF != 0 {
		goto y
	}
	Fn11806(m, n+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		goto n
	}
	if e == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aK != 0 {
		goto z
	}
	Fn11806(m, o+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aN&64 != 0 {
		goto A
	}
	Z = 262
B:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
w:
	X = d + 16
	goto x
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9640(m, n, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
n:
	if e == 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = aP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
z:
	Fn9643(m, o, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
A:
	Z = 6
	goto B
}
func Fn7815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, aO, h, X, aP, Y, aQ, aR, C, aS, aT, aU, aV, Z, aa, ab int32
	var ac, D, b, aW, aX, ad, aY, aZ, ae, E, a0, a1, af, ag, a2, ah int32
	var ai, aj, F, G, H, I, a3, J, a4, e, c, ak, a5, a6, al, d int32
	var f, a7, am, an, n, a8, ao, v, a9, ba, ap, aq, K, L, bb, ar int32
	var bc, N, o, bd, be, as, bf, k, O, w, bg, bh, at, i, au, av int32
	var aw, bi, bj, bk, ax, ay, x, az, p, q, bl, aA, aB, r, bm, aC int32
	var y, bn, bo, aD, aE, P, Q, bp, aF, bq, R, s, br, bs, aG, bt int32
	var l, z, t, aH, aI, S, bu, bv, T, U, V, A, bw, bx, aJ, by int32
	var bz, u, W, j, bA, aK, aL, bB, bC, bD, bE, g, bF, aM, aN, bG int32
	B = 0
	aO = m.G0
	h = aO - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X&-2 != 2 {
		goto v
	}
	Y = l0 + 48
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ == 9 {
		goto w
	}
x:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aa != 0 {
		goto y
	}
	ab = 9
z:
	if aa != 0 {
		goto A
	}
	ac = 14
B:
	F = ab
	G = ac
	H = Z
	I = Y
h:
	Fn9530(m, F, H, 0, G, I)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	m.G0 = h + 16
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ak < 0 {
		goto C
	}
	if ak == 0 {
		goto D
	}
E:
	Fn9213(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = 0
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == al {
		g = al
		goto b
	}
	if c != 0 {
		goto F
	}
	w = 0
G:
	if w != 0 {
		t = w
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = bg - bh
	if uint32(d) <= uint32(at) {
		t = w
		goto e
	}
	i = at
H:
	au = d - i
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(au) < uint32(av) {
		goto I
	}
	aw = av
J:
	bi = Fn9238(m, b, aw+i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != -1 {
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if bk&2 == 0 {
		goto k
	}
	g = 0
b:
	if g != 0 {
		goto K
	}
	aN = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	Fn9216(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto i
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e = J + 16
	c = a4
	goto j
v:
	Fn9529(m, 2, 3)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		F = 1
		G = B
		H = B
		I = B
		goto h
	}
a:
	return
m:
	D = l0 - -64
	b = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW == 4 {
		goto M
	}
	ad = 2
	aY = Fn9553(m, D, h+12, ad)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto n
	}
	ah = ad
	ai = D
	aj = 0
N:
	F = 9
	G = aj
	H = ah
	I = ai
	goto h
w:
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR == aS {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aT == aU {
		goto m
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto x
y:
	ab = Z
	goto z
A:
	ac = 0
	goto B
n:
	if X == 2 {
		goto O
	}
	E = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a0 == 6 {
		goto P
	}
	af = 3
	ag = Fn9547(m, E, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ag != 0 {
		J = ag
		goto l
	}
	ah = af
	ai = E
	aj = 4
	goto N
M:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aX
	goto n
O:
	ae = 0
	e = ae
	c = ae
	goto j
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	J = a1
	goto l
C:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8192
	goto E
f:
	j = Fn9502(m, u&-8+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if j == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aK = j + 16
	aL = Fn9240(m, b, aK, u)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	if W != 0 {
		goto Q
	}
R:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+aK))) = uint8(bE)
	g = j
	goto b
S:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = t - (by + bz)
	W = 1
	goto f
o:
	A = U - V
	if base.B2i32(c == 0)&base.B2i32(uint32(d) <= uint32(A)) != 0 {
		u = d
		W = T
		goto f
	}
	if uint32(d) <= uint32(A) {
		goto p
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bw&8 != 0 {
		goto p
	}
	g = 0
	goto b
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	T = S
	U = bv
	V = bu
	goto o
e:
	aH = 0
	aI = base.B2i32(t != aH)
	if c == aH {
		S = aI
		goto g
	}
	if t != 0 {
		goto S
	}
	S = aI
	goto g
F:
	f = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	an = a7 - am
	if uint32(an) < uint32(d) {
		goto T
	}
	n = d
U:
	if uint32(n) <= uint32(f) {
		k = f
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = a8 + am
	v = ao + f
	if c == 1 {
		goto V
	}
	ap = n - f
	if uint32(ap) < uint32(c) {
		k = f
		goto c
	}
	aq = n + ao
	if base.B2i32(1023 < uint32(ap))&base.B2i32(9 <= uint32(c)) == 0 {
		goto W
	}
	bf = Fn11721(m, v, e, c, aq)
	a = m.M
	k = bf
c:
	O = k
q:
	w = O
	goto G
T:
	n = an
	goto U
V:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ba = Fn28008(m, v, a9, n-f)
	a = m.M
	O = ba
	goto q
W:
	K = aq - c
	if uint32(K) < uint32(v) {
		k = f
		goto c
	}
	L = 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ar = c - L
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+ar))))
	N = v
X:
	o = Fn28008(m, N, bb, K+L-N)
	a = m.M
	if o == 0 {
		k = f
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o+ar))))
	if bc != bd {
		goto r
	}
	be = Fn28009(m, e+L, o+1, c-2)
	a = m.M
	if be != 0 {
		goto r
	}
	O = o
	goto q
Y:
	k = f
	goto c
r:
	as = o + 1
	if uint32(as) <= uint32(K) {
		N = as
		goto X
	}
	goto Y
Z:
	S = 0
	goto g
k:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	x = ax - ay
	if c == 0 {
		goto s
	}
	if i == x {
		goto s
	}
	az = i - (c - 1)
	if uint32(az) <= uint32(i) {
		goto aa
	}
	p = 0
ab:
	q = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = bl - aA
	if uint32(aB) < uint32(d) {
		goto ac
	}
	r = d
ad:
	if uint32(r) <= uint32(p) {
		l = q
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = bm + aA
	y = aC + p
	if c == 1 {
		goto ae
	}
	aD = r - p
	if uint32(aD) < uint32(c) {
		l = q
		goto d
	}
	aE = r + aC
	if base.B2i32(1023 < uint32(aD))&base.B2i32(9 <= uint32(c)) == 0 {
		goto af
	}
	bt = Fn11721(m, y, e, c, aE)
	a = m.M
	l = bt
d:
	z = l
t:
	if z != 0 {
		t = z
		goto e
	}
ag:
	if uint32(x) < uint32(d) {
		i = x
		goto H
	}
	goto Z
I:
	aw = au
	goto J
s:
	if i != x {
		goto ag
	}
	T = 0
	U = ax
	V = ay
	goto o
aa:
	p = az
	goto ab
ac:
	r = aB
	goto ad
ae:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bo = Fn28008(m, y, bn, r-p)
	a = m.M
	z = bo
	goto t
af:
	P = aE - c
	if uint32(P) < uint32(y) {
		l = q
		goto d
	}
	Q = 1
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aF = c - Q
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+aF))))
	R = y
ah:
	s = Fn28008(m, R, bp, P+Q-R)
	a = m.M
	if s == 0 {
		l = q
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+aF))))
	if bq != br {
		goto u
	}
	bs = Fn28009(m, e+Q, s+1, c-2)
	a = m.M
	if bs != 0 {
		goto u
	}
	z = s
	goto t
ai:
	l = q
	goto d
u:
	aG = s + 1
	if uint32(aG) <= uint32(P) {
		R = aG
		goto ah
	}
	goto ai
p:
	if U != V {
		goto aj
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bx&8 != 0 {
		g = 0
		goto b
	}
aj:
	if uint32(A) < uint32(d) {
		goto ak
	}
	aJ = d
al:
	u = aJ
	W = T
	goto f
ak:
	aJ = A
	goto al
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC + c
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD + c
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bF&64 != 0 {
		goto am
	}
	aM = 262
an:
	aN = aM
	goto L
am:
	aM = 6
	goto an
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, d, aj, ak, b, f, g, c, v, w, p, al, h, am, q, B int32
	var C, r, D, E, F, n, x, G, H, i, j, I, J, K, L, N int32
	var O, P, Q, R, y, S, T, z, an, U, V, s, t, W, X, ao int32
	var ap, Y, Z, aq, ar, A, aa, ab, ac, ad, as, at, u, ae, k, au int32
	var av, e, aw, ax, o, af, ay, az, ag, aA, ah, aB, aC, l int32
	ai = m.G0
	d = ai - 256
	m.G0 = d
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	s = l1
	t = l2
	W = l3 & -2
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = ao - X
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ap)
	Y = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s+Y))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t+Y))))
	ar = aq - Z
	*(*uint8)(unsafe.Add(a, uint32(d+Z))) = uint8(ar)
	A = 2
	aa = s + A
	ab = t + A
	ac = W - A
	if ac != 0 {
		s = aa
		t = ab
		W = ac
		goto g
	}
	if l3&1 != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto b
	}
	ae = l0 + 16
	k = 0
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+ae))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if av != 0 {
		goto k
	}
	ah = k + 1
	if u != ah {
		k = ah
		goto j
	}
b:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aB&64 != 0 {
		l = l0
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
	l = l0
a:
	m.G0 = d + 256
	return l
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = 0
	v = b - 1
	w = b + 3
l:
	p = l0 + c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if g == al {
		goto m
	}
	U = 1
	V = c + U
	if b != V {
		c = V
		v = v - U
		w = w + 3
		goto l
	}
	goto b
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&64 != 0 {
		l = l0
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
	l = l0
	goto a
m:
	h = Fn9490(m, b&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	if c != 0 {
		goto n
	}
o:
	q = h + c
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(f)
	B = q + 17
	if b-1 == c {
		z = B
		goto d
	}
	C = c ^ -1 + b
	if C&3 != 0 {
		goto p
	}
	x = B
	G = C
	H = p + 16
q:
	if uint32(b-c-2) < 3 {
		z = x
		goto d
	}
	i = x
	j = H + 2
	I = G
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == g {
		goto s
	}
	K = J
t:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if L == g {
		goto u
	}
	N = L
v:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if O == g {
		goto w
	}
	P = O
x:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if Q == g {
		goto y
	}
	R = Q
z:
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(R)
	y = 4
	S = i + y
	T = I - y
	if T != 0 {
		i = S
		j = j + y
		I = T
		goto r
	}
	z = S
d:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(an)
	l = h
	goto a
c:
	return 0
n:
	base.MemoryCopy(m, h+16, l0+16, c)
	goto o
p:
	r = 0
A:
	D = 17
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+p+D))))
	if E == g {
		goto B
	}
	F = E
C:
	*(*uint8)(unsafe.Add(a, uint32(r+q+D))) = uint8(F)
	n = r + 1
	if w&3 != n {
		r = n
		goto A
	}
	x = n + q + 17
	G = v - n
	H = n + p + 16
	goto q
B:
	F = f
	goto C
s:
	K = f
	goto t
u:
	N = f
	goto v
w:
	P = f
	goto x
y:
	R = f
	goto z
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	at = as - ad
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(at)
	goto i
k:
	e = Fn9490(m, u&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if k != 0 {
		goto D
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = k + 16
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+af))))
	az = ay + af
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(az)
	ag = o + 1
	if uint32(o-15) < uint32(ax) {
		o = ag
		goto F
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ag))) = uint8(aA)
	l = e
	goto a
D:
	base.MemoryCopy(m, e+16, ae, k)
	goto E
}
func Fn7910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, ai, J, aj, K, x, ak, al, L, N, am, O, P, Q, R, an int32
	var y, n, f, ao, S, T, ap, d, r, z, s, e, b, o, U, c int32
	var aq, ar, as, at, au, av, aw, ax, ay, A, B, C, D, az, aA, V int32
	var W, aB, aC, X, Y, E, t, k, Z, p, F, u, aa, G, ab, ac int32
	var g, i, j, v, q, ad, ae, aD, aE, aF, h, w, l, af, ag, ah int32
	var aG, H int32
	I = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != I {
		goto k
	}
	x = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto l
	}
	L = 1
	N = Fn9547(m, x, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if N != 0 {
		y = N
		goto f
	}
	O = L
	P = 9
	Q = x
	R = 4
m:
	Fn9530(m, P, O, 0, R, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = Fn9490(m, n&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	S = f + 16
	if n != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(n+S))) = uint8(T)
	ap = m.G0
	d = ap - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r == T {
		goto p
	}
	z = f + 16
	s = z + r
	e = z
	b = z
	o = r
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U != 92 {
		goto g
	}
	c = e + 1
	if uint32(s) <= uint32(c) {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aq - 92 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	case 6:
		goto t
	case 10:
		goto u
	case 18:
		goto v
	case 22:
		goto w
	case 24:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	}
h:
	X = 0
	Y = 1
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if E < 48 {
		g = c
		i = X
		j = Y
		goto b
	}
	if 55 < uint32(E) {
		g = c
		i = X
		j = Y
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(E)
	t = e + 2
	k = r + f + 15 - e
	if k == 1 {
		v = t
		q = k
		goto d
	}
	Z = 1
	p = 0
	F = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if F < 48 {
		g = t
		i = Z
		j = p
		goto b
	}
	if 55 < uint32(F) {
		g = t
		i = Z
		j = p
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(F)
	u = e + 3
	if k == 2 {
		v = u
		q = k
		goto d
	}
	aa = 2
	G = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if G < 48 {
		g = u
		i = aa
		j = p
		goto b
	}
	if 55 < uint32(G) {
		g = u
		i = aa
		j = p
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(G)
	ab = e + 4
	ac = 3
	if k == ac {
		v = ab
		q = k
		goto d
	}
	g = ab
	i = ac
	j = p
b:
	if j != 0 {
		goto A
	}
	v = g
	q = i
d:
	ad = d + 12
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+q))) = uint8(ae)
	aD = Fn28007(m, ad, ae, 8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	w = v - 1
	l = o - q
e:
	af = 1
	ag = b + af
	ah = w + af
	if uint32(ah) < uint32(s) {
		e = ah
		b = ag
		o = l
		goto q
	}
	if l == 0 {
		goto B
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aG)
	H = l
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	m.G0 = d + 16
	return
k:
	J = 1
	Fn9529(m, J, J)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		K = 0
		O = K
		P = I
		Q = 0
		R = K
		goto m
	}
c:
	return
l:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	y = al
	goto f
n:
	base.MemoryCopy(m, S, y+16, n)
	goto o
p:
	H = 0
	goto i
a:
	w = h
	l = o - 1
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	w = e
	l = o
	goto e
z:
	A = e + 2
	if uint32(s) <= uint32(A) {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(uint32(B-48) < 10)|base.B2i32(uint32(B|32-97) < 6) == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(B)
	C = e + 3
	if uint32(s) <= uint32(C) {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(uint32(D-48) < 10)|base.B2i32(uint32(D|32-97) < 6) == 0 {
		goto j
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(D)
	V = C
	W = -3
C:
	aB = Fn28007(m, d+12, 0, 16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	w = V
	l = W + o
	goto e
r:
	ay = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ay)
	h = c
	goto a
u:
	ax = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	h = c
	goto a
t:
	aw = 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	h = c
	goto a
y:
	av = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	h = c
	goto a
x:
	au = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	h = c
	goto a
s:
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	h = c
	goto a
w:
	as = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	h = c
	goto a
v:
	ar = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
	h = c
	goto a
j:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aA)
	V = A
	W = -2
	goto C
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	h = g
	goto a
B:
	H = 0
	goto i
}
func Fn8067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, p, O, P, Q, c, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, q, e, af, ag, ah, ai, aj, ak int32
	var al, i, r, am, an, ao, s, ap, t, aq, ar, as, at, u, d, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, v, j, aH, k int32
	var aI, w, aJ, l, f, g, aK, aL, aM, aN, aO, aP, x, aQ, y, aR int32
	var aS, z, A, B, n, C, aT, aU, D, o, E, aV, aW, F, G, H int32
	var aX, aY, I, aZ, J, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	_, _, _, _ = O, W, az, aT
	K = m.G0
	b = K - 224
	m.G0 = b
	if l2&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if as&64 != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
	u = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	d = b + 72
	bi = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bl
	au = 25642756
	bm = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bm
	Fn11754(m, au, 4)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bn
	av = 25642792
	bo = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bo
	Fn11754(m, av, 8)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aw
	bp = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bq
	Fn11742(m)
	a = m.M
	br = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bt
	ax = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	az = 25637636
	bu = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	aA = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(bu, int64(32))
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn11486(m, b+208, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = 8
	*(*int32)(unsafe.Add(a, _consts[66])) = v
	j = 0
	Fn11260(m, b+v, j, j, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = Fn11261(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	w = Fn11489(m, b+56, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	l = 1
	f = w
	g = -1
j:
	aK = *(*int32)(unsafe.Add(a, _consts[53]))
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = Fn8069(m, k, f, aK, aL, l, l3, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aO != 0 {
		goto k
	}
l:
	if g != -1 {
		goto m
	}
	if f == 335 {
		goto n
	}
	D = -1
o:
	o = D
d:
	E = *(*int32)(unsafe.Add(a, _consts[73]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aV == 1 {
		goto p
	}
	G = E
q:
	H = Fn11489(m, b+56, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if H != 0 {
		l = G
		f = H
		g = o
		goto j
	}
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	if aY == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9443(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	Fn11476(m, b+72)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn11320(m, b+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9985(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	m.G0 = b + 224
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&64 == 0 {
		goto r
	}
	p = 6
s:
	O = 25637661
	P = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	c = b + 72
	a5 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = a8
	R = 25642756
	a9 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = a9
	Fn11754(m, R, 4)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ba
	S = 25642792
	bb = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bb
	Fn11754(m, S, 8)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	bc = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bd
	Fn11742(m)
	a = m.M
	be = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bg
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	W = 25637636
	bh = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bh, int64(32))
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn11486(m, b+8, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = Fn11261(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn9482(m, 32768)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	*(*int32)(unsafe.Add(a, _consts[69])) = 6355
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 16
	*(*int32)(unsafe.Add(a, _consts[70])) = b + 56
	ag = Fn11471(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto t
	}
	Fn11805(m, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9690(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	i = al
v:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9443(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto v
	}
	Fn11476(m, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(P)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ao == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ap - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
	p = 262
	goto s
a:
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto u
h:
	u = 6
	goto i
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if aP == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto l
m:
	z = f - 392
	if int32(1)<<(uint(z)%32)&39 != 0 {
		goto w
	}
	A = 0
x:
	if A != 0 {
		o = g
		goto d
	}
	B = g - 1
	if B != 0 {
		o = B
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(C) <= uint32(n) {
		goto b
	}
	aT = Fn8069(m, k, 267, n, C-n, l, l3, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
w:
	A = base.B2i32(uint32(z) <= 5)
	goto x
n:
	D = 3
	goto o
p:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(aW)
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[73])) = F
	G = F
	goto q
}
func Fn8087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, at, b, n, au, p, av, B, aw, ax, O, ay, az, f, i, aA int32
	var aB, C, aC, aD, aE, aF, P, aG, k, Q, j, aH, q, aI, R, aJ int32
	var D, E, S, T, U, r, V, s, W, aK, X, Y, aL, Z, aM, aN int32
	var g, h, c, aO, aP, aQ, aR, aS, aT, e, F, aU, aV, G, t, aW int32
	var aa, ab, H, u, I, aX, ac, ad, ae, J, aY, o, af, v, aZ, a0 int32
	var a1, ag, ah, ai, w, K, aj, ak, a2, al, x, a3, a4, y, l, a5 int32
	var am, a6, L, N, an, ao, ap, z, aq, A, ar, as, a7, a8, a9, ba int32
	var bb, bc int32
	d = 0
	at = m.G0
	b = at - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 5 <= uint32(n) {
		goto l
	}
	if n == 0 {
		goto m
	}
	B = l0 + 48
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 6 {
		goto n
	}
	O = Fn9547(m, B, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if O != 0 {
		f = O
		goto i
	}
	Fn9530(m, 9, 1, 0, 4, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	Fn9529(m, 0, 4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	Fn9530(m, 1, p, p, p, p)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = Fn9989(m, l0, h, aO, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto b
	}
	if c == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G&4 != 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = aY + 16
	af = J * 24
	v = 0
r:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o-8))))
	if aZ != 0 {
		goto s
	}
	ag = v
t:
	ah = 24
	ai = af - ah
	if ai != 0 {
		o = o + ah
		af = ai
		v = ag
		goto r
	}
	w = J
	K = G
j:
	if w == 0 {
		goto d
	}
	aj = w
	ak = K<<1&8 ^ 24
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = aj
	x = a2
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	switch a3 {
	case 0:
		goto f
	default:
	case 8:
		goto w
	}
e:
	ba = *(*int32)(unsafe.Add(a, _consts[78]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	Fn9538(m, 2, 9036176, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
m:
	g = d
	h = d
	c = d
	goto c
i:
	if n == 1 {
		goto x
	}
	i = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA != 7 {
		goto y
	}
	if uint32(n) < 3 {
		g = d
		h = f
		c = i
		goto c
	}
	C = l0 + 80
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aC == 4 {
		goto z
	}
	aE = Fn9553(m, C, b+28, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto k
	}
	P = 0
	Fn9530(m, 9, 3, P, P, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	f = ax
	goto i
x:
	g = d
	h = f
	c = d
	goto c
y:
	Fn9530(m, 9, 2, 0, 6, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
k:
	if n != 4 {
		g = d
		h = f
		c = i
		goto c
	}
	k = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 8 {
		goto A
	}
	X = Q
B:
	if X&255 == 1 {
		g = d
		h = f
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[79]))
	if Y == 0 {
		goto C
	}
	Z = 4
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn9530(m, Z, Z, aM+16, 0, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	goto k
A:
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	if j == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if j == q {
		goto E
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aI&1 != 0 {
		goto F
	}
	U = q
G:
	r = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(r == j)
	if r == j {
		s = V
		goto g
	}
	if r != 0 {
		U = r
		goto G
	}
	s = V
g:
	W = s
H:
	if W != 0 {
		goto I
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	X = aK
	goto B
D:
	g = k
	h = f
	c = i
	goto c
E:
	g = k
	h = f
	c = i
	goto c
F:
	R = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if R == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+288))
	D = aJ
	E = R - 1
K:
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	T = base.B2i32(S == j)
	if S == j {
		s = T
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto K
	}
	s = T
	goto g
J:
	W = 0
	goto H
I:
	g = k
	h = f
	c = i
	goto c
C:
	Fn9530(m, 9, 4, 0, 19, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9651(m, aR, aS, 8515749, 6, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9651(m, a7, a8, 8515749, 6, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
p:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = aV
	K = aU
	goto j
q:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == F {
		aj = F
		ak = 16
		goto u
	}
	if t == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = 0
	ab = t << 4
	H = aW + 8
	u = aa
	I = aa
L:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aX != 0 {
		goto M
	}
	ac = u
N:
	ad = 16
	ae = ab - ad
	if ae != 0 {
		ab = ae
		H = H + ad
		u = ac
		I = I + 1
		goto L
	}
	w = t
	K = G
	goto j
M:
	if u != I {
		goto e
	}
	ac = u + 1
	goto N
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a0 != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a1 != v {
		goto e
	}
	ag = v + 1
	goto t
f:
	as = al - 1
	if as != 0 {
		al = as
		x = x + ak
		goto v
	}
	goto d
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	if y == l {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if a5&1 != 0 {
		goto O
	}
	ap = y
P:
	z = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(z == l)
	if z == l {
		A = aq
		goto h
	}
	if z != 0 {
		ap = z
		goto P
	}
	A = aq
h:
	ar = A
Q:
	if ar == 0 {
		goto e
	}
	goto f
O:
	am = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if am == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+288))
	L = a6
	N = am - 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	ao = base.B2i32(an == l)
	if an == l {
		A = ao
		goto h
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto S
	}
	A = ao
	goto h
R:
	ar = 0
	goto Q
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aS, aT, w, aU, b, aV, x, L, ae, af, aW, N, aX, ag, ah, aY int32
	var c, O, ai, aj, P, ak, y, al, am, Q, an, z, ao, R, S, ap int32
	var A, aq, ar, e, d, f, n, aZ, B, C, T, U, as, V, at, au int32
	var W, o, p, q, i, j, k, D, E, av, aw, X, ax, ay, az, F int32
	var G, a0, a1, a2, a3, Y, a4, a5, a6, a7, a8, r, s, a9, aA, ba int32
	var bb, bc, bd, H, be, Z, aB, bf, bg, bh, bi, t, bj, bk, bl, bm int32
	var aa, bn, ab, bo, bp, aC, u, v, bq, aD, br, aE, bs, aF, g, aG int32
	var l, bt, bu, bv, aH, I, aI, bw, aJ, aK, bx, by, aL, ac, aM, bz int32
	var J, bA, bB, aN, bC, bD, bE, bF, aO, bG, K, aP, bH, bI, ad, aQ int32
	var bJ, h, aR int32
	_, _, _, _ = a1, a4, bE, bI
	if l3&1024 == 0 {
		goto n
	}
o:
	w = 0
	aU = m.G0
	b = aU - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch aV - 97 {
	case 0:
		goto p
	default:
		ah = -1
	case 2:
		goto q
	case 17:
		L = w
		ae = 1
		goto i
	case 22:
		goto r
	case 23:
		goto s
	}
t:
	if ah == -1 {
		goto u
	}
	if l3&16384 != 0 {
		goto v
	}
	a2 = Fn8910(m, l1, b - -64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto j
	}
	h = w
b:
	m.G0 = b + 4160
	aR = h
w:
	return aR
n:
	aS = Fn8912(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		aR = 0
		goto w
	}
	goto o
a:
	return 0
i:
	if ae != 0 {
		goto x
	}
	af = L | 268435456
y:
	aW = Fn28013(m, l2, 43)
	a = m.M
	if aW != 0 {
		goto z
	}
	N = af
A:
	aX = Fn28013(m, l2, 110)
	a = m.M
	if aX != 0 {
		goto B
	}
	ag = N
C:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = ag
	ah = 0
	goto t
d:
	L = x
	ae = 0
	goto i
q:
	x = 4096
	goto d
s:
	x = 20480
	goto d
p:
	x = 4097
	goto d
r:
	x = 36864
	goto d
x:
	af = 67108864
	goto y
z:
	N = L | 335544320
	goto A
B:
	ag = N | 4
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9222(m, 25493460, 0, l3, 34, 8685412, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = w
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l3&2048 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b - -64
	a4 = Fn11852(m, b+52, 0, 8559918, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = Fn9231(m, a6, b+56)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	switch a7 {
	case 0:
		goto E
	case 1:
		goto f
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 438
	H = Fn12042(m, b - -64, Y, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if H != -1 {
		goto F
	}
G:
	ad = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ == ad {
		h = ad
		goto b
	}
	Fn9443(m, aQ)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	h = ad
	goto b
v:
	c = b - -64
	O = 4095
	if (c^l1)&3 != 0 {
		goto H
	}
	if l1&3 == 0 {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ai)
	if ai == 0 {
		goto J
	}
	aj = 1
	P = c + aj
	ak = 4094
	y = l1 + aj
	if y&3 == 0 {
		e = P
		d = y
		f = ak
		n = 1
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(al)
	if al == 0 {
		i = P
		j = y
		k = ak
		goto c
	}
	am = 2
	Q = c + am
	an = 4093
	z = l1 + am
	if z&3 == 0 {
		e = Q
		d = z
		f = an
		n = 1
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ao)
	if ao == 0 {
		i = Q
		j = z
		k = an
		goto c
	}
	R = 3
	S = c + R
	ap = 4092
	A = l1 + R
	if A&R == 0 {
		e = S
		d = A
		f = ap
		n = 1
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aq)
	if aq == 0 {
		i = S
		j = A
		k = ap
		goto c
	}
	ar = 4
	e = c + ar
	d = l1 + ar
	f = 4091
	n = 1
e:
	if n == 0 {
		F = e
		G = d
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aZ == 0 {
		o = e
		p = d
		q = f
		goto h
	}
	if uint32(f) < 4 {
		o = e
		p = d
		q = f
		goto h
	}
	B = e
	C = d
	T = f
K:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	as = -2139062144
	if (16843008-U|U)&as != as {
		i = B
		j = C
		k = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	V = 4
	at = B + V
	au = C + V
	W = T - V
	if 3 < uint32(W) {
		B = at
		C = au
		T = W
		goto K
	}
	o = at
	p = au
	q = W
h:
	if q == 0 {
		F = o
		G = p
		goto g
	}
	i = o
	j = p
	k = q
c:
	D = i
	E = j
	av = k
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aw)
	if aw == 0 {
		F = D
		G = E
		goto g
	}
	X = 1
	ax = D + X
	ay = E + X
	az = av - X
	if az != 0 {
		D = ax
		E = ay
		av = az
		goto L
	}
	F = ax
	G = ay
g:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a0)
	a1 = Fn28022(m, G)
	a = m.M
	goto j
H:
	o = c
	p = l1
	q = O
	goto h
I:
	e = c
	d = l1
	f = O
	n = 1
	goto e
J:
	i = c
	j = l1
	k = O
	goto c
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = bd
	goto b
E:
	if l4 == 0 {
		goto f
	}
	r = Fn28022(m, b - -64)
	a = m.M
	s = Fn9490(m, r&-8+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aA = s + 16
	if r != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aA))) = uint8(ba)
	goto f
M:
	base.MemoryCopy(m, aA, b - -64, r)
	goto N
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = l3 & 128
	if aB != 0 {
		goto O
	}
	bl = Fn9189(m, H, l2, Z, base.B2i32(Y&1 == 0))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aa = bl
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bn == 1 {
		goto Q
	}
	aC = aa
R:
	if aC != 0 {
		goto S
	}
	bI = Fn12030(m, H)
	a = m.M
	goto G
O:
	if Z != 0 {
		goto T
	}
	bh = Fn9475(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = bh
U:
	base.MemoryFill(m, t, int32(0), int32(168))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 34359738400
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	bj = Fn9233(m, 25493472, t, Z, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = bj
	goto P
T:
	bf = Fn9441(m, 168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = bf
	goto U
Q:
	ab = 0
	Fn7456(m, ab, ab, ab)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = bp
	goto R
S:
	if l4 != 0 {
		goto V
	}
W:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE != 0 {
		goto X
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aB != 0 {
		goto Z
	}
	K = aF
aa:
	if l3&32768 == 0 {
		h = K
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bH | 8
	h = K
	goto b
V:
	u = Fn28022(m, b - -64)
	a = m.M
	v = Fn9490(m, u&-8+24)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aD = v + 16
	if u != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+u))) = uint8(br)
	goto W
ab:
	base.MemoryCopy(m, aD, b - -64, u)
	goto ac
X:
	Fn9443(m, aE)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto Y
Z:
	g = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG&4 == 0 {
		goto ad
	}
	aM = aG
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if bz&61440 == 32768 {
		aO = aM
		goto k
	}
	if l4 != 0 {
		goto af
	}
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = Fn9235(m, bD, 3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO | 16
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = bG
	goto aa
ad:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = bw
ai:
	aK = Fn12044(m, aJ, g+24)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK != 0 {
		goto aj
	}
	aL = 4
ak:
	ac = by&-5 | aL
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	if aK != 0 {
		aO = ac
		goto k
	}
	aM = ac
	goto ae
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if bt < 0 {
		goto al
	}
	bv = Fn27949(m, l)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if bv == 0 {
		I = aH
		goto l
	}
	Fn27950(m, l)
	a = m.M
	I = aH
l:
	if I < 0 {
		goto am
	}
	aI = I
an:
	aJ = aI
	goto ai
al:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+56))
	I = bu
	goto l
am:
	*(*int32)(unsafe.Add(a, _consts[82])) = 8
	aI = -1
	goto an
aj:
	aL = 0
	goto ak
af:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if bA&64 != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	aN = bB - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	if aN != 0 {
		goto m
	}
	Fn9443(m, J)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ag
}
func Fn9620(m *base.Module) {
	a := m.M
	var c, ad, b, j, G, k, l, n, o, p, q, r, y, z, ae, A int32
	var af, H, I, ag, J, K, f, L, e, B, g, N, O, P, ah, ai int32
	var aj, ak, al, Q, R, S, T, C, s, d, h, i, t, U, u, v int32
	var am, w, an, ao, ap, V, W, aq, ar, as, at, au, D, x, X, Y int32
	var av, Z, aa, E, ab, ac, aw, F, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	var aG int64
	_, _, _ = ak, ao, at
	c = 0
	ad = m.G0
	b = ad - 400
	m.G0 = b
	j = c
	G = -1
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	y = c
	z = c
h:
	switch G - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ae == 1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	J = I
	K = H
	f = ag
	L = 0
l:
	e = J
	B = L
	g = K
	N = y
b:
	if B == 0 {
		goto m
	}
	if N == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = k
	Fn27787(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 400
	return
a:
	goto o
c:
	av = int32(m.ExcTag)
	aG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
d:
	C = R
	s = S
	d = n
	h = p
	i = q
	t = r
	U = y
	u = T
e:
	if C == 0 {
		goto r
	}
	if U != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+84))
	at = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		Y = u
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = h
	D = d
	x = i
f:
	X = s - 1
	if X != 0 {
		goto t
	}
	goto a
i:
	J = j
	K = l
	f = o
	L = 1
	goto l
j:
	R = 1
	S = k
	T = z
	goto d
k:
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	if A == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[87]))
	R = 0
	S = A
	T = af + A*24
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[85])) = b + 16
	O = b + 16
	P = b + 12
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		B = 1
		N = 0
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e = Q
	B = 0
	g = g + 4
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, ah, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		Y = z
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q != 0 {
		goto u
	}
	goto a
t:
	C = 0
	s = X
	d = D
	i = x
	u = x
	goto e
s:
	*(*int32)(unsafe.Add(a, _consts[85])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = s
	Fn27787(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = u - 24
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u-16))))
	if am == 0 {
		D = d
		x = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if an == 0 {
		D = w
		x = v
		goto f
	}
	ao = 25638312
	ap = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = b + 192
	V = b + 192
	W = b + 12
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = 2
		*(*int32)(unsafe.Add(a, uint32(V))) = W
		C = 1
		d = w
		h = ap
		i = v
		t = w + 40
		U = 0
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = int32(aG)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 12
	ac = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ac == 0 {
		goto g
	}
	if ab == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if aw == ab {
		goto v
	}
	F = 0
w:
	if F != 0 {
		goto x
	}
	Fn12165(m, E, aa)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	F = ac
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+392))
	az = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	j = aD
	G = F
	k = ax
	l = aE
	n = az
	o = aC
	p = aB
	q = ay
	r = aA
	y = aa
	z = Y
	goto h
}
func Fn10318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, N, k, n, w, x, y, b, o, O, P, Q, g, R, S int32
	var z, T, U, A, V, W, X, B, Y, C, Z, aa, ab, D, ac, ad int32
	var ae, af, h, ag, ah, ai, aj, ak, E, al, am, F, an, ao, c, i int32
	var ap, G, aq, ar, as, at, q, au, d, av, p, aw, ax, r, ay, az int32
	var aA, aB, aC, H, aD, s, aE, e, t, aF, I, aG, l, aH, u, aI int32
	var aJ, v, J, aK, j, aL, K, aM, aN, aO, aP, aQ, aR int32
	L = m.G0
	f = L - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + N
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto j
	}
	if n == 10 {
		goto k
	}
	b = k
	o = n
l:
	if o != 8 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if T != 0 {
		goto n
	}
	Fn10101(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 25638056
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, A, V, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	B = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aR + 56
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ap) < 2 {
		goto p
	}
	G = Fn11286(m, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ar&64 != 0 {
		q = G
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	q = at
f:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, q, l0+au, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aw == 0 {
		e = d
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax == 10 {
		goto q
	}
	s = d
r:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	e = s
g:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if I&65280 == 0 {
		l = e
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
	l = e
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + aJ
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if J&65280 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	K = aL - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aN&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
j:
	c = k
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		c = x
		goto d
	}
	b = x
	o = y
	goto l
t:
	if uint32(o) <= 2 {
		goto u
	}
	Fn10294(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F)+8)))
	if an != 0 {
		goto c
	}
	Fn10105(m, F, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
m:
	if o != 6 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+O, P, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return 0
n:
	A = z
	goto o
u:
	if n != 10 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if Z == 0 {
		goto e
	}
	aa = Fn10102(m, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D)+8)))
	if ac == 0 {
		goto v
	}
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ah != 2 {
		c = b
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = b
		goto d
	}
	Fn11322(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
v:
	Fn10105(m, D, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto w
p:
	q = i
	goto f
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ay != 0 {
		goto x
	}
	H = r + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aD == 0 {
		e = H
		goto g
	}
	s = H
	goto r
x:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aB = Fn10107(m, d, p, 1, int32(uint32(aA)>>31), f+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
	goto h
s:
	Fn11804(m, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, V, n, w, x, W, h, o, y, z, A, B, f, c, X int32
	var C, Y, Z, aa, ab, d, D, E, ac, ad, ae, b, af, ag, ah, ai int32
	var aj, F, ak, al, am, g, an, i, ao, j, G, H, ap, aq, e, ar int32
	var p, I, as, at, k, au, av, aw, ax, l, ay, q, az, aA, r, J int32
	var aB, aC, aD, s, aE, K, aF, L, aG, aH, aI, aJ, t, aK, N, aL int32
	var O, aM, aN, aO, aP, aQ, u, aR, P, aS, Q, aT, aU, aV, v, aW int32
	var R, aX, S, aY, aZ, a0, a1 int32
	_ = aw
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + V
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w == 12 {
		goto m
	}
	h = n
	o = w
n:
	y = o & 255
	if y != 7 {
		goto o
	}
	f = h
p:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(X) < 2 {
		goto q
	}
	C = Fn11286(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		g = C
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ab
c:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10365(m, g, l0+an, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if G&6 != 0 {
		goto r
	}
	switch G - 1 {
	case 0:
		goto s
	default:
		e = 0
	case 7:
		goto t
	}
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ar != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	I = p + 8
	as = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if as == 0 {
		k = I
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = I
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aA
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if J&65280 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aC&6 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aF - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aR == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aS - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
i:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aW == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = m.G0
	m.G0 = a1 + 32
	return a0 + 56
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	h = x
	o = W
	goto n
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aI&6 == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aK == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aL - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+8)) = 1
	goto b
k:
	E = D & 255
	if E == 8 {
		goto v
	}
	if uint32(E) <= 2 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10362(m, d, l0+al, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
o:
	if y != 10 {
		d = h
		D = o
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = z + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if B != 7 {
		d = A
		D = B
		goto k
	}
	f = A
	goto p
q:
	g = c
	goto c
a:
	return 0
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10361(m, ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	b = Fn11261(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ag != 2 {
		g = b
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
r:
	e = l0 + j
	goto d
t:
	H = l0 + j
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ap != 0 {
		e = H
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = 25638056
	goto d
s:
	e = j
	goto d
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[88])))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = k
	goto u
}
func Fn10459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, G, c, h, H, I, J, K, n, L, N, O, e, P, Q int32
	var R, S, g, T, o, p, U, V, f, W, X, Y, q, Z, aa, ab int32
	var ac, ad, i, d, ae, r, af, ag, ah, ai, j, aj, ak, al, am, s int32
	var an, ao, ap, aq, ar, as, k, at, au, av, aw, t, ax, ay, u, az int32
	var aA, aB, aC, v, aD, aE, w, aF, x, aG, y, aH, aI, z, aJ, aK int32
	var l, aL, A, aM, B, aN, aO, aP int32
	var aQ, aR, C, D, E float64
	var aS int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = l0 + F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch h - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == h {
		goto l
	}
	if h == 7 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	ap = Fn11606(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ar - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
f:
	u = Fn11261(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = u
	aB = *(*int32)(unsafe.Add(a, _consts[90]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	v = Fn11292(m, u, aC, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aE == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aL == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aM - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aP + 28
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 6 {
		goto p
	}
	R = Fn11655(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&64 != 0 {
		goto q
	}
	o = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	goto b
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 5 {
		goto s
	}
	aR = Fn11654(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = aR
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = C
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H == 4 {
		goto u
	}
	J = Fn11642(m, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = J
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I
	goto v
a:
	return 0
s:
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	C = aQ
	goto t
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		g = e
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	g = e
	goto g
q:
	o = 6
	goto r
l:
	aS = *(*int64)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	goto e
c:
	x = Fn11261(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = Fn11307(m, x, 0, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aI == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	goto b
m:
	switch p - 1 {
	case 0:
		goto w
	default:
		goto c
	case 4:
		goto x
	case 7:
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	if W == X {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if Y != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if Z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if aa != 2075 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ab&-1073741824 == 1073741824 {
		goto d
	}
	ac = Fn11543(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
	goto b
x:
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(D, D) != 0 {
		goto c
	}
	Fn11645(m, 7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
d:
	i = 1
	d = Fn11596(m, c, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if ag != 0 {
		j = i
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ah != 23223184 {
		j = i
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = int32(uint32(ai&32) >> 5)
h:
	aj = Fn11351(m, d, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	s = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	Fn11322(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(E, E) != 0 {
		goto f
	}
	Fn11645(m, 8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	k = Fn11350(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if au&64 != 0 {
		goto y
	}
	t = k
z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = t
	goto b
y:
	av = Fn11286(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = av
	goto z
}
func Fn10472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, h, R, i, S, T, d, e, t, U, n, V, W, u, X, o int32
	var Y, Z, aa, ab, v, f, ac, w, p, ad, x, ae, y, q, z, af int32
	var ag, ah, j, ai, aj, b, A, ak, al, am, k, an, ao, c, B, ap int32
	var C, aq, D, ar, as, E, F, at, G, au, H, av, aw, I, J, g int32
	var ax, K, r, ay, L, az, aA, aB, N, aC, aD, O, aE, aF, aG, P int32
	var s, aH, aI, l int32
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S != 6 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = t + u
	f = Fn9490(m, v&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	w = f + 16
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = ad + 1
	if x != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa&ab&512 | 22
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	q = y
e:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 262
	l = l1
c:
	return l + 28
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 6 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ai&64 != 0 {
		b = j
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	b = j
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if A != 6 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if an&64 != 0 {
		c = k
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
	c = k
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto s
	}
	J = B + F
	g = Fn9490(m, J&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	K = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto t
	}
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = ay + 1
	if L != 0 {
		goto v
	}
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az&aA&512 | 22
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&64 != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto b
	}
	s = c
i:
	Fn9443(m, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aI
	goto c
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + U
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
		q = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 6
	l = l1
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + X
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 6
	l = l1
	goto c
a:
	return 0
l:
	base.MemoryCopy(m, w, e+16, p)
	goto m
n:
	base.MemoryCopy(m, w+p, d+16, x)
	goto o
p:
	if z == 0 {
		goto x
	}
y:
	ag = Fn11655(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto f
x:
	Fn10099(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto y
q:
	if A == 0 {
		goto z
	}
A:
	al = Fn11655(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto g
z:
	Fn10101(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto A
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ap
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq&64 != 0 {
		goto B
	}
	D = 262
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		s = b
		goto i
	}
	goto b
B:
	D = 6
	goto C
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + at
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if au&64 != 0 {
		goto D
	}
	H = 262
E:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		s = c
		goto i
	}
	goto b
D:
	H = 6
	goto E
t:
	base.MemoryCopy(m, K, b+16, r)
	goto u
v:
	base.MemoryCopy(m, K+r, c+16, L)
	goto w
}
func Fn10773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, g, Y, w, Z, aa, j, ab, x, ac, y, ad, ae, af int32
	var k, ag, z, ah, A, ai, aj, ak, al, l, am, b, B, an, ao, ap int32
	var c, aq, ar, as, at, au, av, n, aw, C, ax, D, ay, az, aA, E int32
	var aB, aC, aD, aE, o, aF, F, aG, G, aH, aI, aJ, p, aK, H, aL int32
	var I, aM, aN, aO, q, aP, J, aQ, K, aR, aS, r, aT, aU, L, aV int32
	var aW, s, aX, N, aY, O, aZ, a0, h, a1, a2, P, a3, a4, a5, t int32
	var Q, i, a6, R, a7, a8, S, T, U, u, a9, v, ba, bb, e, V int32
	var bc, f int32
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y != 6 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am == 8 {
		goto n
	}
	Fn10769(m, l, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aF == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aG - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aK == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aL - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aO
b:
	m.G0 = d + 16
	return f
m:
	w = 0
	Fn11878(m, w, 8758102, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ab == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ak
	goto b
a:
	return 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == b {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + J
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	K = aQ - J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto g
	}
	Fn11600(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS != 2 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 != 0 {
		goto p
	}
	L = r
q:
	if L != 0 {
		goto h
	}
	Fn10117(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aX == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aY - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a1&16 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	P = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	Fn11600(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a4 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a5
	goto b
n:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	c = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d+12, an, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if ar == 0 {
		goto s
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aw == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		goto u
	}
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aC
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10091(m, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
u:
	Fn11600(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
p:
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+r)))
	L = aU
	goto q
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = i + a6 + 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a7 != 1 {
		goto w
	}
	U = R
x:
	u = U << 4
	a9 = *(*int32)(unsafe.Add(a, _consts[93]))
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(a9-v) < uint32(u) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = v + u
	e = v
	V = t
z:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bc
	f = l1 + 28
	goto b
r:
	t = 2097928
	Q = h
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	t = 0
	Q = B
	goto l
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(i) {
		goto A
	}
	T = i
B:
	U = a8 + R - T
	goto x
A:
	T = S
	goto B
y:
	ba = Fn10060(m, u)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	V = t | 262144
	goto z
}
func Fn10989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, d, aa, ab, w, x, y, z, ac, ad, p, ae, af, ag, ah, ai int32
	var c, A, B, aj, ak, al, e, am, C, an, D, E, ao, ap, h, q int32
	var F, aq, G, r, H, i, j, ar, I, as, at, J, s, K, t, k int32
	var b, au, L, N, O, av, aw, ax, P, Q, R, S, T, ay, az, aA int32
	var aB, u, aC, aD, aE, aF, v, U, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var l, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, V int32
	var g, n, a2, a3, o, W, X, Y, a4, a5, a6, a7, a8, a9, ba, bb int32
	var f int32
	Z = m.G0
	d = Z - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = aa + ab
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x != 0 {
		g = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto l
	}
	c = y
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B != 6 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if am&1 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if C == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	D = *(*int32)(unsafe.Add(a, uint32(an+C)))
	if D != 0 {
		goto o
	}
p:
	ao = Fn9568(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = ao
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(q+(F|aq)<<2)))
	if G == -1 {
		goto q
	}
	r = G + q
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H == e {
		t = r
		goto h
	}
	i = r
	j = H
r:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != F {
		goto e
	}
	if j == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != as {
		goto e
	}
	at = Fn28009(m, j+16, e+16, I)
	a = m.M
	if at == 0 {
		t = i
		goto h
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J == -1 {
		goto s
	}
	s = J + q
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if K != e {
		i = s
		j = K
		goto r
	}
	t = s
h:
	k = t
i:
	if k == 0 {
		goto t
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O&N != 0 {
		goto u
	}
	if O&4 != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = Fn11575(m, aw, L)
	a = m.M
	P = ax
w:
	Q = P
x:
	if Q == 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u&2 != 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = v & 2048
	if U == 0 {
		l = u
		goto j
	}
	if v&16 != 0 {
		l = u
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH == 2 {
		goto A
	}
B:
	Fn10085(m, b, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK == 2 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM != 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = aN
j:
	if l&268435456 == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if aO == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 2 {
		goto c
	}
	aQ = Fn9570(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aT
b:
	m.G0 = d + 48
	return f
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	Fn11878(m, 0, 9032113, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ba)+8)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bb
	goto b
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a6)+8)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a7
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + a3
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if W&65280 == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if X&15 != 8 {
		goto F
	}
	Y = 0
G:
	if Y == 0 {
		goto H
	}
	Fn11809(m, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	f = l1 + 28
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+16))
	p = Fn10055(m, ac, ad, 512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if p == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ah+ai))) = p
	c = p
	goto m
a:
	return 0
I:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ag
	goto b
n:
	Fn10070(m, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = al
	goto b
f:
	h = c + 132
	goto g
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		h = E
		goto g
	}
	goto p
q:
	k = 0
	goto i
s:
	k = 0
	goto i
u:
	P = N
	goto w
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = base.B2i32(av == L)
	goto x
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R&4 != 0 {
		goto J
	}
	S = 8907126
K:
	if R&1 != 0 {
		goto L
	}
	T = S
M:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T
	Fn11878(m, 0, 9031979, d+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aB
	goto b
J:
	S = 8789122
	goto K
L:
	T = 8970458
	goto M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	Fn11878(m, 0, 8401122, d+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aF
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v | 16
	goto B
C:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL & -17
	goto D
c:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aU != 11 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = Fn9569(m, b, e, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 0
		aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = aZ
		goto b
	}
N:
	if U != 0 {
		g = b
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	g = b
	goto d
F:
	Y = X & 128
	goto G
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
	goto k
}
func Fn11401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ah, d, G, H, ai, aj, g, I, J, t, u, K, L, p, h int32
	var v, ak, e, N, f, b, c, al, O, P, w, Q, R, am, x, an int32
	var k, y, S, ao, T, U, V, W, X, q, ap, Y, Z, aq, i, r int32
	var j, z, aa, ar, ab, as, A, at, l, n, B, au, ac, av, s, ad int32
	var ae, af, ag, C, D, E, o int32
	F = 0
	ah = m.G0
	d = ah - 32
	m.G0 = d
	G = 8588996
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H == -2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))))
	if g == -46 {
		goto c
	}
	I = 45
	J = 144 - g
	if uint32(I) <= uint32(J) {
		goto m
	}
	t = J
n:
	u = 0 - g
	if t <= u&(g>>31) {
		goto c
	}
	K = 0
	if K < g {
		goto o
	}
	L = K
p:
	p = L
	h = F
q:
	v = p + u
	if v == 1 {
		e = h
		goto g
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))))
	if v != ak {
		e = h
		goto g
	}
	if h == 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d|4+h<<2))) = v
	e = h + 1
g:
	N = p + 1
	if u+N < t {
		p = N
		h = e
		goto q
	}
	switch e + 2 {
	case 0:
		o = e
		goto b
	default:
	case 2:
		goto c
	}
	f = e + 1
	switch e + 3 {
	case 0:
		o = f
		goto b
	default:
		b = f
		c = G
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
	}
a:
	al = Fn28022(m, c)
	a = m.M
	O = 1
	P = al - b<<(uint(O)%32) + O
	if 0 < b {
		goto w
	}
	q = P
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap < q {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	r = c
	j = aq
z:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
	if z != 37 {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ar != 115 {
		goto i
	}
	if b <= i {
		goto i
	}
	ab = 2
	as = *(*int32)(unsafe.Add(a, uint32(d+i<<(uint(ab)%32))))
	A = *(*int32)(unsafe.Add(a, uint32(as<<(uint(ab)%32))+uint32(_consts[97])))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if at != 34 {
		goto d
	}
	l = 0
	n = A
B:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if B != 92 {
		goto C
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if au != 92 {
		goto d
	}
	ac = n + 2
D:
	*(*uint8)(unsafe.Add(a, uint32(l+j))) = uint8(B)
	l = l + 1
	n = ac
	goto B
b:
	m.G0 = d + 32
	return o
l:
	b = F
	c = G
	goto a
h:
	b = 1
	c = 8568746
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -2
	goto h
m:
	t = I
	goto n
o:
	L = g
	goto p
v:
	b = f
	c = 8565202
	goto a
u:
	b = f
	c = 8565262
	goto a
t:
	b = f
	c = 8565316
	goto a
s:
	b = f
	c = 8567263
	goto a
r:
	b = f
	c = 8568746
	goto a
w:
	w = 0
	Q = P
E:
	R = 2
	am = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(R)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(am<<(uint(R)%32))+uint32(_consts[97])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if an != 34 {
		goto e
	}
	k = x
	y = 0
F:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if S != 92 {
		goto G
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ao != 92 {
		goto e
	}
	T = k + 2
H:
	k = T
	y = y + 1
	goto F
I:
	q = W
	goto x
j:
	W = V + Q
	X = w + 1
	if X != b {
		w = X
		Q = W
		goto E
	}
	goto I
e:
	U = Fn28022(m, x)
	a = m.M
	if 0 <= U {
		V = U
		goto j
	}
	o = -2
	goto b
G:
	switch S - 34 {
	case 0:
		V = y
		goto j
	default:
		T = k + 1
		goto H
	case 5, 10:
		goto e
	}
y:
	Y = q << 1
	if Y < q {
		goto J
	}
	Z = Y
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	o = -1
	goto b
J:
	Z = 2147483647
	goto K
f:
	i = D
	r = E + r
	j = C + j
	goto z
A:
	aa = 1
	if z != 0 {
		C = aa
		D = i
		E = aa
		goto f
	}
	o = 0
	goto b
i:
	ag = 1
	C = ag
	D = i
	E = ag
	goto f
k:
	C = af
	D = i + 1
	E = 2
	goto f
d:
	s = 0
L:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s+A))))
	*(*uint8)(unsafe.Add(a, uint32(s+j))) = uint8(ad)
	ae = s + 1
	if ad != 0 {
		s = ae
		goto L
	}
	af = ae - 1
	goto k
M:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l+j))) = uint8(av)
	af = l
	goto k
C:
	switch B - 34 {
	case 0:
		goto M
	default:
		ac = n + 1
		goto D
	case 5, 10:
		goto d
	}
}
func Fn11638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, ao, e, ap, b, A, t, I, J, l, B, u, aq, K, L, N int32
	var ar, O, P, Q, R, S, C, i, p, T, q, v, r, as, at, U int32
	var V, au, W, c, d, h, s, X, Y, Z, aa, av, ab, D, j, n int32
	var k, ac, aw, ad, o, E, F, G, ae, af, ag, ax, ah, ay, az, ai int32
	var aA, aj, ak, al, am, w, x, y, z, f int32
	var an, aB, H, aC float64
	g = 0
	an = float64(0)
	ao = m.G0
	e = ao - 16
	m.G0 = e
	if l1 == g {
		f = g
		goto a
	}
	if l5 != 0 {
		goto j
	}
k:
	if l6 != 0 {
		goto l
	}
m:
	b = l0
	A = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(5 <= uint32(t-9))&base.B2i32(t != 32) == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	switch t - 43 {
	case 0, 2:
		goto p
	default:
	}
	l = b
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((B-48)&255) <= 9 {
		goto r
	}
	if B&255 != 46 {
		f = g
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((ar-48)&255) {
		f = g
		goto a
	}
	O = l
	P = l4
	Q = g
	R = g
	S = 1
s:
	C = S
	i = O
	p = g
	T = P
	q = Q
	v = g
	r = R
g:
	if C == 0 {
		goto t
	}
	if l3 != 0 {
		goto u
	}
	if T&1 != 0 {
		goto v
	}
	U = 1
	V = i + U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if au == 46 {
		goto w
	}
	W = 2
x:
	c = V
	d = W
	h = 5
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((s-48)&255) <= 9 {
		goto y
	}
	if s != 46 {
		goto i
	}
	if d != 0 {
		goto i
	}
	w = c
	x = l4
	y = d
	z = h
c:
	C = 1
	i = w
	T = x
	q = y
	r = z
	goto g
a:
	m.G0 = e + 16
	return f
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto k
l:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(ap)
	goto m
o:
	I = 1
	b = b + I
	A = A - I
	goto n
p:
	J = b + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	l = J
	goto q
r:
	if B&255 == 48 {
		goto z
	}
	L = l
A:
	N = 0
	O = L
	P = g
	Q = N
	R = 4
	S = N
	goto s
z:
	u = l + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = u + 1
	if aq == 48 {
		u = K
		goto B
	}
	L = K - 1
	goto A
C:
	C = 0
	i = Y
	p = p + X
	q = d
	v = v*10 + s - 48
	r = h
	goto g
d:
	if o == b+A {
		goto e
	}
	F = l0 + l1
	G = o
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(5 <= uint32(ae-9))&base.B2i32(ae != 32) == 0 {
		goto E
	}
	if F == o {
		goto e
	}
	ag = 0
	if l4 == ag {
		f = ag
		goto a
	}
	if l6 == 0 {
		goto e
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(ax)
e:
	if E == 4 {
		goto F
	}
	am = 5
	if l3 == 0 {
		f = am
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = H
	f = am
	goto a
b:
	if p < 11 {
		goto G
	}
	ac = 1
	if l5 == 0 {
		w = j
		x = ac
		y = n
		z = k
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 45 {
		goto H
	}
	ad = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	w = j
	x = ac
	y = n
	z = k
	goto c
t:
	if base.B2i32(l3 == 0)&(l4^1) != 0 {
		c = i
		d = q
		h = r
		goto h
	}
	if 10 < p {
		j = i
		n = q
		k = r
		goto b
	}
	c = i
	d = q
	h = r
	goto h
u:
	aB = Fn11789(m, b, e+12)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(e)+12))
		o = at
		E = 5
		H = aB
		goto d
	}
J:
	return 0
v:
	o = i
	E = 5
	H = an
	goto d
w:
	W = U
	goto x
y:
	X = 1
	Y = c + X
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	goto C
i:
	if s != 101 {
		goto K
	}
	if 1 < uint32(d) {
		j = c
		n = d
		k = h
		goto b
	}
L:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Z - 43 {
	case 0, 2:
		goto M
	default:
		ab = Z
		D = c
	}
N:
	if uint32((ab-48)&255) < 10 {
		w = D
		x = l4
		y = d
		z = h
		goto c
	}
	j = D
	n = d
	k = h
	goto b
K:
	if s != 69 {
		j = c
		n = d
		k = h
		goto b
	}
	if uint32(d) < 2 {
		goto L
	}
	j = c
	n = d
	k = h
	goto b
M:
	aa = c + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ab = av
	D = aa
	goto N
G:
	o = j
	E = k
	H = an
	goto d
H:
	ad = -1
	goto I
E:
	af = 1
	F = F - af
	G = G + af
	goto D
F:
	if p != 10 {
		goto f
	}
	ah = Fn28015(m, o-10, 23224592)
	a = m.M
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto O
	}
P:
	if l3 != 0 {
		goto Q
	}
R:
	ai = 5
	if l5 == 0 {
		f = ai
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 45 {
		goto S
	}
	aj = 1
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj
	f = ai
	goto a
f:
	ak = 4
	if l2 == 0 {
		f = ak
		goto a
	}
	if t == 45 {
		goto U
	}
	al = v
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	f = ak
	goto a
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ay == 45 {
		goto f
	}
	goto P
Q:
	aC = Fn11789(m, b, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = aC
	goto R
S:
	aj = -1
	goto T
U:
	al = 0 - v
	goto V
}
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, Y, Z, e, aa, ab, ac, ad, ae, af, B, g, ag, ah, q, ai int32
	var aj, ak, al, r, C, c, D, h, i, s, j, E, am, an, ao, ap int32
	var aq, ar, F, k, as, at, au, G, H, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, I, b, J, l, n, t, o, K, aE, aF, aG, aH, aI, aJ int32
	var f, L, d, u, aK, aL, p, aM, v, N, O, P, Q, aN, R, aO int32
	var w, S, aP, aQ, aR, aS, aT, aU, T, x, U, y, aV, aW, aX, aY int32
	var V, z, W, A, aZ, a0, a1 int32
	_, _, _, _, _ = ap, aH, aR, aW, a0
	Fn12352(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn12408(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 60 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ab != 63 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ac != 120 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ad != 109 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae != 108 {
		goto b
	}
	Fn12321(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto n
	}
	q = B
o:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if ai != 0 {
		goto i
	}
	aj = Fn12479(m, q, 0, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto i
	}
	Fn12391(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = 0
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = C
	i = D
	s = D
q:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == 32 {
		goto d
	}
	if 2 <= uint32((j-9)&255) {
		goto r
	}
	if j != 10 {
		goto d
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am + E
s:
	V = h + 1
	if V < h {
		goto t
	}
	z = V
u:
	W = 1
	A = i + W
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aZ != 0 {
		h = z
		i = A
		s = s + W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	a0 = Fn12398(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		C = z
		goto p
	}
a:
	return
n:
	g = Fn12483(m, 9212236)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+92)) = 64
		q = g
		goto o
	}
	Fn12391(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
d:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if h < 5 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if an&64 != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < ao-s {
		goto e
	}
	ap = Fn12398(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < ar {
		goto c
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(F)+16))
	as = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(as) <= uint32(k) {
		goto x
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 37 {
		goto y
	}
	Fn12318(m, l0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	I = 0
z:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = I
	n = J
	t = J
A:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o == 32 {
		goto g
	}
	if 2 <= uint32((o-9)&255) {
		goto B
	}
	if o != 10 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE + K
C:
	T = l + 1
	if T < l {
		goto D
	}
	x = T
E:
	U = 1
	y = n + U
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aV != 0 {
		l = x
		n = y
		t = t + U
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	aW = Fn12398(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	I = x
	goto z
r:
	if j != 13 {
		goto v
	}
	goto d
c:
	return
F:
	Fn12343(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
x:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r < at {
		goto F
	}
	Fn12399(m, l0, 60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
j:
	Fn12396(m, l0, 60, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA <= r {
		goto c
	}
G:
	Fn12343(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r < aC {
		goto G
	}
	goto c
y:
	if G != 60 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if H == 63 {
		goto k
	}
	if H != 33 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if av != 91 {
		goto k
	}
	Fn12353(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
k:
	Fn12346(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 1
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if l < 5 {
		f = b
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if aF&64 != 0 {
		f = b
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < aG-t {
		f = b
		goto h
	}
	aH = Fn12398(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = aJ
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if L&64 != 0 {
		goto I
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = aK - aL
	if uint32(p) < 81 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = Fn12203(m, aM, p-80)
	a = m.M
	if v != 0 {
		goto J
	}
	Q = p
K:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Fn12215(m, aN, d, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(R)+52))
	w = R
	S = aO
L:
	if S&64 != 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if 249 < aP-aQ {
		goto m
	}
	aR = Fn12398(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
m:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aT < 2 {
		goto w
	}
	goto c
B:
	if o != 13 {
		goto H
	}
	goto g
I:
	w = f
	S = L
	goto L
J:
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = N + v
	if uint32(O) < uint32(N) {
		goto M
	}
	P = O
N:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
	Q = p - v
	goto K
M:
	P = -1
	goto N
D:
	x = 2147483647
	goto E
t:
	z = 2147483647
	goto u
}
func Fn12422(m *base.Module, l0 int32) {
	a := m.M
	var c, d, n, o, p, ag, q, r, ah, e, b, s, ai, aj, t, ak int32
	var al, u, v, am, w, an, ao, ap, f, g, x, y, z, aq, A, B int32
	var ar, h, C, as, at, D, au, av, E, aw, ax, F, ay, az, G, aA int32
	var aB, H, aC, aD, I, aE, aF, J, aG, aH, K, aI, aJ, j, aK, aL int32
	var L, aM, aN, N, aO, aP, O, aQ, aR, P, aS, Q, aT, aU, i, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, S, a5, a6, T, a7, a8 int32
	var U, a9, V, ba, W, k, X, bb, bc, Y, l, Z, bd, be, aa, bf int32
	var bg, ab, bh, bi, ac, bj, bk, ad, bl, bm, ae, bn, bo, af, bp, bq int32
	var br int32
	if l0 != 0 {
		goto g
	}
h:
	return
g:
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		e = c
		goto b
	}
	n = 1
	o = d - n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != n {
		goto i
	}
	q = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	r = p + o<<2
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	e = ah
b:
	if e != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if C != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if D != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if F != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if G != 0 {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H != 0 {
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if J != 0 {
		goto A
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if K != 0 {
		goto C
	}
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto c
	}
	if j == 23247688 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aK].(func(*base.Module, int32))(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if L != 0 {
		goto E
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if N != 0 {
		goto G
	}
H:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if O != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if P != 0 {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if Q != 0 {
		goto M
	}
N:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if i != 0 {
		goto O
	}
P:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	if R != 0 {
		goto Q
	}
R:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if S != 0 {
		goto S
	}
T:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if T != 0 {
		goto U
	}
V:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if U != 0 {
		goto W
	}
X:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if V != 0 {
		goto Y
	}
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if W != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if Y != 0 {
		goto ac
	}
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if aa != 0 {
		goto ae
	}
af:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if ab != 0 {
		goto ag
	}
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if ac != 0 {
		goto ai
	}
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if ad != 0 {
		goto ak
	}
al:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if ae != 0 {
		goto am
	}
an:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if af != 0 {
		goto ao
	}
d:
	bq = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bq].(func(*base.Module, int32))(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p+d<<2-8)))
	q = ag
	goto j
k:
	b = e
ap:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto aq
	}
ar:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t != 0 {
		goto as
	}
at:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto e
	}
	m.T0[u].(func(*base.Module, int32))(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto au
	}
av:
	ao = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ao].(func(*base.Module, int32))(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	if l0 == f {
		h = f
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g <= 0 {
		h = f
		goto f
	}
	x = 1
	y = g - x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != x {
		goto aw
	}
	A = f
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	B = z + y<<2
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	h = ar
f:
	if h != 0 {
		b = h
		goto ap
	}
	goto l
aq:
	ai = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ai].(func(*base.Module, int32))(m, s)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto ar
	}
a:
	return
as:
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ak].(func(*base.Module, int32))(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto at
au:
	Fn12661(m, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto av
aw:
	aq = *(*int32)(unsafe.Add(a, uint32(z+g<<2-8)))
	A = aq
	goto ax
m:
	as = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[as].(func(*base.Module, int32))(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto n
o:
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[au].(func(*base.Module, int32))(m, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
q:
	aw = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aw].(func(*base.Module, int32))(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ay].(func(*base.Module, int32))(m, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aA].(func(*base.Module, int32))(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aC].(func(*base.Module, int32))(m, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
y:
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aE].(func(*base.Module, int32))(m, I)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aG].(func(*base.Module, int32))(m, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
C:
	aI = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aI].(func(*base.Module, int32))(m, K)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aM].(func(*base.Module, int32))(m, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aO].(func(*base.Module, int32))(m, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto H
I:
	aQ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aQ].(func(*base.Module, int32))(m, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
K:
	Fn12220(m, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aT].(func(*base.Module, int32))(m, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto N
O:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aW].(func(*base.Module, int32))(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aZ].(func(*base.Module, int32))(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[a1].(func(*base.Module, int32))(m, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto P
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[a3].(func(*base.Module, int32))(m, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[a5].(func(*base.Module, int32))(m, S)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[a7].(func(*base.Module, int32))(m, T)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto V
W:
	Fn12287(m, U, 8833)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto X
Y:
	Fn12287(m, V, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Z
aa:
	k = W
ay:
	X = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bb = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bb].(func(*base.Module, int32))(m, k)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if X != 0 {
		k = X
		goto ay
	}
	goto ab
ac:
	l = Y
az:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bd = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bd].(func(*base.Module, int32))(m, l)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Z != 0 {
		l = Z
		goto az
	}
	goto ad
ae:
	bf = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bf].(func(*base.Module, int32))(m, aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto af
ag:
	bh = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bh].(func(*base.Module, int32))(m, ab)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ah
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bj].(func(*base.Module, int32))(m, ac)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aj
ak:
	bl = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bl].(func(*base.Module, int32))(m, ad)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[bn].(func(*base.Module, int32))(m, ae)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto an
ao:
	Fn12735(m, af)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12862(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, al, W, am, a6, an, X, Y, a7, j, ao, I, k, a8, f, a9 int32
	var ba, ap, Z, bb, J, aq, ar, l, bc, n, as, bd, K, L, aa, ab int32
	var at, be, au, o, bf, bg, bh, bi, bj, bk, av, bl, p, aw, bm, q int32
	var ax, N, r, bn, s, ay, az, O, t, u, v, bo, b, bp, bq, ac int32
	var d, P, aA, br, Q, ad, aB, aC, aD, bs, bt, bu, bv, bw, bx, w int32
	var x, aE, by, R, S, ae, af, aF, bz, aG, y, bA, bB, z, aH, bC int32
	var A, aI, e, bD, bE, T, bF, aJ, bG, aK, c, ag, aL, bH, ah, aM int32
	var ai, aN, aO, aP, bI, bJ, bK, aQ, bL, bM, B, aR, bN, aS, aT, bO int32
	var bP, bQ, C, g, aU, U, bR, bS, bT, D, bU, bV, bW, aV, aW, aj int32
	var aX, bX, aY, bY, aZ, bZ, b0, a0, b1, a1, E, F, a2, b2, G, h int32
	var i, a3, H, a4, b3, V, a5 int32
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if al == -1 {
		goto s
	}
	a5 = al
t:
	return a5
s:
	W = 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if am <= 0 {
		V = W
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	an = a6 & 1
	X = am
	Y = ak
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = *(*int32)(unsafe.Add(a, uint32(a7+Y<<2)))
	if j == 0 {
		q = X
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ao < 2 {
		q = X
		goto q
	}
	I = ao
	k = 0
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	f = a8 + k*20
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 == 0 {
		p = I
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ba < 0 {
		p = I
		goto j
	}
	if k == 0 {
		p = I
		goto j
	}
	ap = k
	Z = 12
w:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	J = bb + Z
	aq = J - 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(J-12)))
	if l == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bc != ar {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == l {
		goto d
	}
	if n == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if as != bd {
		goto a
	}
	switch as - 2 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	}
a:
	av = ap - 1
	if av != 0 {
		ap = av
		Z = Z + 20
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	p = bl
j:
	aw = k + 1
	if aw < p {
		I = p
		k = aw
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = bm
q:
	ax = Y + 1
	if ax < q {
		X = q
		Y = ax
		goto u
	}
	if q <= 0 {
		V = W
		goto p
	}
	N = W
	r = ak
z:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(bn+r<<2)))
	if s == 0 {
		H = N
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ay < 2 {
		H = N
		goto k
	}
	az = 0
	O = ay
	t = N
	u = az
	v = az
A:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b = bo + v*20
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp == 0 {
		G = O
		h = t
		i = u
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bq < 0 {
		G = O
		h = t
		i = u
		goto l
	}
	if v == 0 {
		G = O
		h = t
		i = u
		goto l
	}
	ac = 16
	d = t
	P = u
	aA = v
B:
	br = *(*int32)(unsafe.Add(a, uint32(s)+28))
	Q = br + ac
	ad = Q - 12
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aB < 0 {
		E = d
		F = P
		goto m
	}
	aC = Q - 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(bC+aB<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = m.G0
	m.G0 = bD - 32
	bE = m.G0
	if bE < 0 {
		goto D
	}
	T = 1
	if A == 0 {
		U = T
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bF == 2 {
		U = T
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if aJ <= 0 {
		U = T
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aK = bG & 1
	c = T
	ag = 16
	aL = aJ
E:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ah = bH + ag
	aM = ah - 12
	ai = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ai < 0 {
		g = c
		goto e
	}
	if r == ai {
		g = c
		goto e
	}
	aN = ah - 16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto F
	}
	bL = Fn12864(m, aO, e, base.B2i32(aK == 0))
	a = m.M
	if bL == 0 {
		g = c
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bM != aI {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	if B == e {
		C = c
		goto f
	}
	if e == 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != bN {
		goto c
	}
	switch aR - 2 {
	case 0:
		goto G
	default:
	case 3:
		goto H
	}
c:
	C = 0
f:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	g = C
e:
	aU = aL - 1
	if aU != 0 {
		c = g
		ag = ag + 20
		aL = aU
		goto E
	}
	U = g
n:
	bR = m.G0
	m.G0 = bR + 32
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = *(*int32)(unsafe.Add(a, uint32(bS+bT<<2)))
	bU = m.G0
	m.G0 = bU - 32
	bV = m.G0
	if bV < 0 {
		goto I
	}
	if D == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bW != 2 {
		goto o
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if aW <= aV {
		goto o
	}
	aj = 4
	aX = aW
J:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aY = bX + aj
	bY = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	if bY != 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ < 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aZ<<2)))
	Fn12866(m, l0, b0)
	a = m.M
r:
	a0 = aX - 1
	if a0 != 0 {
		aj = aj + 20
		aX = a0
		goto J
	}
o:
	b1 = m.G0
	m.G0 = b1 + 32
	if U != 0 {
		E = d
		F = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	a1 = 0
K:
	E = a1
	F = b
m:
	a2 = aA - 1
	if a2 != 0 {
		ac = ac + 20
		d = E
		P = F
		aA = a2
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	G = b2
	h = E
	i = F
l:
	a3 = v + 1
	if a3 < G {
		O = G
		t = h
		u = i
		v = a3
		goto A
	}
	if i == 0 {
		H = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2
	H = h
k:
	a4 = r + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if a4 < b3 {
		N = H
		r = a4
		goto z
	}
	V = H
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = V
	a5 = V
	goto t
d:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(J-4)))
	if bh != bi {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj != bk {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = -1
	goto a
x:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bf != bg {
		goto a
	}
	goto d
y:
	K = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if an != 0 {
		goto L
	}
	if L == K {
		goto M
	}
	if L == 0 {
		goto N
	}
	if K == 0 {
		goto O
	}
	aa = L
	ab = K
P:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if at != be {
		goto Q
	}
	au = 1
	if at != 0 {
		aa = aa + au
		ab = ab + au
		goto P
	}
	o = 1
g:
	if o != 0 {
		goto d
	}
	goto a
L:
	if L == K {
		goto d
	}
	goto a
M:
	o = 1
	goto g
N:
	o = 0
	goto g
O:
	o = 0
	goto g
Q:
	o = 0
	goto g
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = Fn12864(m, bs, aD, 1)
	a = m.M
	if bt == 0 {
		E = d
		F = P
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bu != bv {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	if bw == bx {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	if w == x {
		z = d
		goto h
	}
	if w == 0 {
		goto b
	}
	if x == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aE != by {
		goto b
	}
	switch aE - 2 {
	case 0:
		goto R
	default:
	case 3:
		goto S
	}
b:
	z = 0
h:
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH
	a1 = z
	goto K
R:
	bA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if bA == bB {
		z = d
		goto h
	}
	goto b
S:
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if an != 0 {
		goto T
	}
	if S == R {
		goto U
	}
	if S == 0 {
		goto V
	}
	if R == 0 {
		goto W
	}
	ae = S
	af = R
X:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aF != bz {
		goto Y
	}
	aG = 1
	if aF != 0 {
		ae = ae + aG
		af = af + aG
		goto X
	}
	y = 1
i:
	if y == 0 {
		goto b
	}
	z = d
	goto h
T:
	if S != R {
		goto b
	}
	z = d
	goto h
U:
	y = 1
	goto i
V:
	y = 0
	goto i
W:
	y = 0
	goto i
Y:
	y = 0
	goto i
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aP = 2
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aP
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+ai<<(uint(aP)%32))))
	bK = Fn12865(m, l0, bJ, r, aI, e)
	a = m.M
	if bK != 0 {
		goto Z
	}
	aQ = 0
aa:
	g = aQ
	goto e
Z:
	aQ = c
	goto aa
G:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bP == bQ {
		C = c
		goto f
	}
	goto c
H:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aK != 0 {
		goto ab
	}
	bO = Fn12692(m, aT, aS)
	a = m.M
	if bO == 0 {
		goto c
	}
	C = c
	goto f
ab:
	if aT != aS {
		goto c
	}
	C = c
	goto f
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var B, aj, C, D, ak, al, am, b, E, q, F, an, r, ao, ap, aq int32
	var c, G, j, s, ar, H, k, as, at, t, au, u, av, aw, ax, ay int32
	var I, J, K, az, v, aA, aB, aC, aD, L, N, O, aE, aF, P, Q int32
	var w, R, aG, S, T, aH, U, V, W, x, X, g, aI, aJ, l, aK int32
	var n, aL, y, aM, aN, aO, aP, Y, Z, aa, aQ, ab, z, o, aR, h int32
	var A, i, p, aS, aT, aU, aV, ac, d, e, ad, ae, af, ag, aW, aX int32
	var aY, aZ, a0, a1, ah, a2, a3, a4, f, a5, ai int32
	B = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	C = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(D != -1)&base.B2i32(D <= C) != 0 {
		goto d
	}
	ak = Fn13059(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = 0
	if E == q {
		r = q
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if F == 0 {
		r = q
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+28))
	r = an
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao | 32
	if 0 < l4 {
		goto i
	}
j:
	if 0 < l6 {
		goto k
	}
l:
	a2 = Fn13061(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto d
	}
	Fn12994(m, l0, 8556859, 9255622)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if a5 != 0 {
		goto d
	}
	ai = 111
	*(*int32)(unsafe.Add(a, uint32(f)+388)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
d:
	return
a:
	return
h:
	Fn12994(m, l0, 8556859, 9255585)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = aq
	G = l4
	j = l5
	s = ap
m:
	if s < c {
		goto n
	}
	if c <= 0 {
		goto o
	}
	if 268435455 < uint32(c) {
		goto p
	}
	H = 1
	k = int32(uint32(c+H)>>(uint(H)%32)) + c
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, _consts[99]))
	t = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, k<<3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	u = 0
	if l0 != 0 {
		goto s
	}
	I = u
	J = u
	K = u
t:
	Fn12269(m, J, K, I, 17, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	R = Q + w<<3
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(j+S)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if aH != 0 {
		goto u
	}
	V = 0
v:
	*(*int32)(unsafe.Add(a, uint32(R+S))) = V
	W = G - 1
	if W != 0 {
		c = P
		G = W
		j = j + 8
		s = U
		goto m
	}
	goto j
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = c
	Q = ar
	w = s
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = k
	Q = t
	w = aF
	goto f
p:
	v = 0
	if l0 != 0 {
		goto w
	}
	L = v
	N = v
	O = v
x:
	Fn12269(m, N, O, L, 17, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	k = 5
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = ay
	J = aw
	K = ax
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = aD
	N = aB
	O = aC
	goto x
u:
	V = T
	goto v
k:
	x = B
	X = B
y:
	g = l8 + x<<2
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = aI - aJ
	aK = *(*int32)(unsafe.Add(a, _consts[100]))
	n = m.T0[aK].(func(*base.Module, int32) int32)(m, l+1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
	y = 0
	if l0 != 0 {
		goto A
	}
	Y = y
	Z = y
	aa = y
B:
	Fn12269(m, Z, aa, Y, 17, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+n))) = uint8(ag)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = Fn13060(m, l0, ag, aW, aX, aY, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto C
	}
	ah = X + 1
	if ah != l6 {
		x = x + 5
		X = ah
		goto y
	}
	goto l
D:
	ab = 0
	z = ab
	o = ab
E:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aR + o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = 1
	if l-4 <= o {
		d = i
		e = A
		goto c
	}
	if A&255 != 38 {
		d = i
		e = A
		goto c
	}
	p = 38
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if aS != 35 {
		d = i
		e = p
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if aT != 51 {
		d = i
		e = p
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if aU != 56 {
		d = i
		e = p
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aV == 59 {
		goto F
	}
	ac = 1
G:
	d = ac
	e = p
c:
	*(*uint8)(unsafe.Add(a, uint32(z+n))) = uint8(e)
	ad = z + 1
	ae = d + o
	if ae < l {
		z = ad
		o = ae
		goto E
	}
	af = ad
	goto g
z:
	if 0 < l {
		goto D
	}
	af = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = aP
	Z = aN
	aa = aO
	goto B
F:
	ac = 5
	goto G
C:
	Fn12994(m, l0, 8556859, 9256637)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14567(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, bL, g, b, bM, I, av, bN, bO, aw, ax, bP, ay, az, W, X int32
	var aA, aB, aC, Y, J, Z, u, K, aa, ab, aD, aE, v, ac, aF, bQ int32
	var bR, bS, p, ad, aG, aH, aI, A, aJ, bT, aK, aL, ae, aM, aN, bU int32
	var L, aO, aP, aQ, aR, aS, aT, aU, h, c, af, N, d, e, f, o int32
	var aV, aW, w, ag, aX, bV, bW, bX, q, ah, aY, aZ, a0, B, a1, bY int32
	var a2, a3, ai, a4, a5, bZ, O, a6, P, b0, b1, b2, a7, a8, x, aj int32
	var a9, b3, b4, b5, r, ak, ba, bb, bc, C, bd, b6, be, bf, al, bg int32
	var bh, b7, Q, bi, b8, bj, bk, bl, y, am, bm, b9, ca, cb, s, an int32
	var bn, bo, bp, D, bq, cc, br, bs, ao, bt, bu, cd, R, bv, S, ce int32
	var cf, cg, E, ch, ci, cj, ck, T, cl, cm, cn, z, ap, bw, co, cp int32
	var cq, t, aq, bx, by, bz, F, bA, cr, bB, bC, ar, bD, bE, cs, U int32
	var bF, ct, as, i, j, k, l, n, bG, cu, cv, bH, G, V, cw, cx int32
	var cy, H, bI, cz, bJ, cA, bK, at int32
	au = 0
	bL = m.G0
	g = bL - 1024
	m.G0 = g
	b = Fn16514(m, 9562)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if b != 0 {
		goto y
	}
z:
	if b != 0 {
		goto A
	}
B:
	if b == 0 {
		goto p
	}
	I = au
	av = au
C:
	bN = Fn14313(m, l0, g, 1024)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN <= 0 {
		goto c
	}
	aw = 0
	if I != 0 {
		goto D
	}
	az = aw
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(W) <= 13 {
		goto F
	}
G:
	aA = W
	aB = az
	aC = 0
H:
	Y = aC
	J = aA
	Z = aB
	u = g
	K = g
	aa = aw
	ab = av
q:
	if Y == 0 {
		goto I
	}
	if J != 61 {
		aQ = 3
		goto r
	}
	aD = 4
J:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aE)
	v = K
K:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac == 0 {
		goto d
	}
	if ac == 34 {
		goto L
	}
	bR = Fn15865(m, base.I32_extend8_s(ac), 8)
	a = m.M
	if bR != 0 {
		goto M
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bS == 0 {
		goto d
	}
	p = v
N:
	ad = Fn28022(m, p)
	a = m.M
	if ad <= 0 {
		L = aE
		goto e
	}
	aG = p + ad
	aH = aG - 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI != 34 {
		goto O
	}
	aM = aG
	aN = aH
P:
	if aM-2 == p {
		L = 0
		goto e
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bU)
Q:
	L = p
e:
	aO = L
R:
	aP = u + 1
	aR = aD
	aS = aP
	aT = aO
	aU = aP
S:
	h = aU
	c = Z
	af = u
	N = aR
	d = aS
	e = aT
	f = ab
T:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if int32(1)<<(uint(o)%32)&9217 != 0 {
		goto U
	}
	aV = 0
V:
	if aV == 0 {
		goto W
	}
	switch N - 2 {
	case 0:
		goto X
	default:
		as = c
	case 2:
		goto Y
	}
s:
	if h != g {
		I = as
		av = f
		goto C
	}
c:
	Fn16531(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if b == 0 {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = cv
aa:
	if bH <= 0 {
		at = b
		goto t
	}
	G = 0
ab:
	V = 0
	if b == V {
		H = V
		goto f
	}
	if G < 0 {
		H = V
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	if cw <= G {
		H = V
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+G<<2)))
	H = cy
f:
	if H == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bI == 0 {
		goto u
	}
	Fn16531(m, bI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
u:
	bJ = G + 1
	if b == 0 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = cA
ad:
	if bJ < bK {
		G = bJ
		goto ab
	}
	at = b
t:
	m.G0 = g + 1024
	return at
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9563
	goto z
p:
	at = 0
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9558
	goto B
v:
	aA = X
	aB = I
	aC = 1
	goto H
F:
	if int32(1)<<(uint(W)%32)&9217 != 0 {
		goto c
	}
	goto G
ae:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 13 < uint32(X) {
		goto v
	}
	if int32(1)<<(uint(X)%32)&9217 == 0 {
		goto v
	}
	goto c
D:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if uint32(ax) <= 127 {
		goto af
	}
	ay = 0
ag:
	if ay != 0 {
		goto ae
	}
	az = I
	goto E
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[101]))))
	ay = base.B2i32(8&bP != 0)
	goto ag
r:
	aR = aQ
	aS = K
	aT = aa
	aU = u + 1
	goto S
I:
	if J&255 != 58 {
		aQ = 1
		goto r
	}
	aD = 2
	goto J
d:
	aO = 0
	goto R
L:
	aF = v + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bQ != 0 {
		p = aF
		goto N
	}
	goto d
M:
	v = v + 1
	goto K
O:
	A = p + ad - 2
	aJ = aI
ah:
	bT = Fn15865(m, base.I32_extend8_s(aJ), 8)
	a = m.M
	if bT == 0 {
		goto Q
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(aK)
	if uint32(A) < uint32(p) {
		L = aK
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = A - 1
	if aL != 34 {
		A = ae
		aJ = aL
		goto ah
	}
	aM = ae + 2
	aN = ae + 1
	goto P
b:
	bG = 1
	h = h + bG
	c = i
	af = af + bG
	N = j
	d = k
	e = l
	f = n
	goto T
ai:
	i = c
	j = 4
	k = d
	l = e
	n = f
	goto b
Y:
	z = d
aj:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap == 0 {
		goto g
	}
	if ap == 34 {
		goto ak
	}
	cp = Fn15865(m, base.I32_extend8_s(ap), 8)
	a = m.M
	if cp != 0 {
		goto al
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cq == 0 {
		goto g
	}
	t = z
am:
	aq = Fn28022(m, t)
	a = m.M
	if aq <= 0 {
		U = 0
		goto h
	}
	bx = t + aq
	by = bx - 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bz != 34 {
		goto an
	}
	bD = bx
	bE = by
ao:
	if bD-2 == t {
		U = 0
		goto h
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cs)
ap:
	U = t
h:
	bF = U
aq:
	Fn14573(m, c, e, bF)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	as = c
	goto s
i:
	if b != 0 {
		goto ar
	}
as:
	Fn16527(m, b, 9559)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto p
w:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn15908(m, ch, 8986562, 1000)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn15908(m, cj, 8986562, 1001)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if T != 0 {
		goto at
	}
au:
	Fn15908(m, E, 8986562, 1004)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto i
U:
	aV = base.B2i32(uint32(o) <= 13)
	goto V
W:
	switch N - 1 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
	case 5:
		goto az
	default:
		i = c
		j = N
		k = d
		l = e
		n = f
		goto b
	}
	if o == 34 {
		goto aA
	}
	bl = 5
aB:
	i = c
	j = bl
	k = d
	l = e
	n = f
	goto b
aC:
	i = c
	j = 6
	k = d
	l = e
	n = 4
	goto b
x:
	i = bj
	j = 3
	k = bk
	l = 0
	n = f
	goto b
ay:
	switch o - 34 {
	case 0:
		i = c
		j = 5
		k = d
		l = e
		n = f
		goto b
	default:
		goto ai
	case 6:
		goto aC
	case 25:
		goto aD
	}
ax:
	Y = 1
	J = o
	Z = c
	u = h
	K = d
	aa = e
	ab = f
	goto q
az:
	if o != 41 {
		goto aE
	}
	a7 = f
aF:
	i = c
	j = a7
	k = d
	l = e
	n = f
	goto b
aw:
	switch o - 40 {
	case 0:
		goto aG
	default:
		i = c
		j = 2
		k = d
		l = e
		n = f
		goto b
	case 19:
		goto aH
	}
av:
	Y = 0
	J = o
	Z = c
	u = h
	K = d
	aa = e
	ab = f
	goto q
aG:
	i = c
	j = 6
	k = d
	l = e
	n = 2
	goto b
aH:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aW)
	w = d
aI:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag == 0 {
		goto j
	}
	if ag == 34 {
		goto aJ
	}
	bW = Fn15865(m, base.I32_extend8_s(ag), 8)
	a = m.M
	if bW != 0 {
		goto aK
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bX == 0 {
		goto j
	}
	q = w
aL:
	ah = Fn28022(m, q)
	a = m.M
	if ah <= 0 {
		O = aW
		goto k
	}
	aY = q + ah
	aZ = aY - 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 != 34 {
		goto aM
	}
	a4 = aY
	a5 = aZ
aN:
	if a4-2 == q {
		O = 0
		goto k
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(bZ)
aO:
	O = q
k:
	a6 = O
aP:
	P = Fn14572(m, e, a6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	b1 = Fn16524(m, b, P)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		E = P
		goto w
	}
	bj = P
	bk = h + 1
	goto x
j:
	a6 = 0
	goto aP
aJ:
	aX = w + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bV != 0 {
		q = aX
		goto aL
	}
	goto j
aK:
	w = w + 1
	goto aI
aM:
	B = q + ah - 2
	a1 = a0
aQ:
	bY = Fn15865(m, base.I32_extend8_s(a1), 8)
	a = m.M
	if bY == 0 {
		goto aO
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(a2)
	if uint32(B) < uint32(q) {
		O = a2
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = B - 1
	if a3 != 34 {
		B = ai
		a1 = a3
		goto aQ
	}
	a4 = ai + 2
	a5 = ai + 1
	goto aN
aE:
	a7 = 6
	goto aF
aD:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a8)
	x = d
aR:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aj == 0 {
		goto l
	}
	if aj == 34 {
		goto aS
	}
	b4 = Fn15865(m, base.I32_extend8_s(aj), 8)
	a = m.M
	if b4 != 0 {
		goto aT
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b5 == 0 {
		goto l
	}
	r = x
aU:
	ak = Fn28022(m, r)
	a = m.M
	if ak <= 0 {
		Q = a8
		goto m
	}
	ba = r + ak
	bb = ba - 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc != 34 {
		goto aV
	}
	bg = ba
	bh = bb
aW:
	if bg-2 == r {
		Q = 0
		goto m
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(b7)
aX:
	Q = r
m:
	bi = Q
aY:
	Fn14573(m, c, e, bi)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bj = c
	bk = af + 2
	goto x
l:
	bi = 0
	goto aY
aS:
	a9 = x + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if b3 != 0 {
		r = a9
		goto aU
	}
	goto l
aT:
	x = x + 1
	goto aR
aV:
	C = r + ak - 2
	bd = bc
aZ:
	b6 = Fn15865(m, base.I32_extend8_s(bd), 8)
	a = m.M
	if b6 == 0 {
		goto aX
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(be)
	if uint32(C) < uint32(r) {
		Q = be
		goto m
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = C - 1
	if bf != 34 {
		C = al
		bd = bf
		goto aZ
	}
	bg = al + 2
	bh = al + 1
	goto aW
aA:
	bl = 4
	goto aB
X:
	y = d
a0:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if am == 0 {
		goto n
	}
	if am == 34 {
		goto a1
	}
	ca = Fn15865(m, base.I32_extend8_s(am), 8)
	a = m.M
	if ca != 0 {
		goto a2
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cb == 0 {
		goto n
	}
	s = y
a3:
	an = Fn28022(m, s)
	a = m.M
	if an <= 0 {
		R = 0
		goto o
	}
	bn = s + an
	bo = bn - 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp != 34 {
		goto a4
	}
	bt = bn
	bu = bo
a5:
	if bt-2 == s {
		R = 0
		goto o
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(cd)
a6:
	R = s
o:
	bv = R
a7:
	S = Fn14572(m, e, bv)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	cf = Fn16524(m, b, S)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		as = S
		goto s
	}
	E = S
	goto w
n:
	bv = 0
	goto a7
a1:
	bm = y + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if b9 != 0 {
		s = bm
		goto a3
	}
	goto n
a2:
	y = y + 1
	goto a0
a4:
	D = s + an - 2
	bq = bp
a8:
	cc = Fn15865(m, base.I32_extend8_s(bq), 8)
	a = m.M
	if cc == 0 {
		goto a6
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(br)
	if uint32(D) < uint32(s) {
		R = br
		goto o
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ao = D - 1
	if bs != 34 {
		D = ao
		bq = bs
		goto a8
	}
	bt = ao + 2
	bu = ao + 1
	goto a5
at:
	if T != 0 {
		goto a9
	}
ba:
	Fn16527(m, T, 9565)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto au
a9:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 9564
	goto ba
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9558
	goto as
g:
	bF = 0
	goto aq
ak:
	bw = z + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if co != 0 {
		t = bw
		goto am
	}
	goto g
al:
	z = z + 1
	goto aj
an:
	F = t + aq - 2
	bA = bz
bb:
	cr = Fn15865(m, base.I32_extend8_s(bA), 8)
	a = m.M
	if cr == 0 {
		goto ap
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(bB)
	if uint32(F) < uint32(t) {
		U = bB
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ar = F - 1
	if bC != 34 {
		F = ar
		bA = bC
		goto bb
	}
	bD = ar + 2
	bE = ar + 1
	goto ao
Z:
	bH = -1
	goto aa
ac:
	bK = -1
	goto ad
}
func Fn15055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, af, d, b, ag, h, ah, ai, y, z, aj, ak, A, al, am, B int32
	var an, C, ao, ap, D, aq, ar, as, E, at, F, au, av, aw, G, ax int32
	var ay, az, aA, H, aB, aC, I, J, K, aD, L, aE, aF, N, aG, aH int32
	var O, aI, aJ, P, aK, aL, Q, aM, R, aN, S, aO, k, aP, aQ, T int32
	var aR, q, aS, aT, r, aU, aV, aW, U, aX, l, f, e, V, aY, g int32
	var n, i, aZ, W, s, X, Y, t, u, v, Z, o, j, aa, ab, ac int32
	var ad, ae, w, a0, a1, a2, a3, c int32
	var x int64
	_ = a2
	p = 0
	af = m.G0
	d = af - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == p {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = ag
g:
	if b == 0 {
		c = p
		goto b
	}
	if h == 0 {
		c = p
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah & -16
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 1 {
		goto c
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(z)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj&-1&256 == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1502 <= A {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1503 <= C {
		goto i
	}
	if C < A {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	au = *(*int32)(unsafe.Add(a, uint32(b)+2572))
	if uint32(F) < uint32(au) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+2564))
	if uint32(ay) < uint32(F) {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+2560))
	I = b + 2568
	J = b + 2572
	K = Fn15056(m, l0, h, aC, I, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if K <= 0 {
		c = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	O = Fn15056(m, l0, h, b+32, d+12, d+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if O <= 0 {
		c = O
		goto b
	}
	if 1503 <= P {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	R = 0
	if l2 <= R {
		c = R
		goto b
	}
	aN = base.I32_div_u_s(l2, int32(48))
	S = 2
	aO = base.I32_div_u_s(l2+S, int32(3))
	k = aN<<1 + aO<<(uint(S)%32) + 82
	if k < 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+2560))
	if q != 0 {
		goto q
	}
r:
	Fn15908(m, q, 8989805, 472)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	r = Fn15905(m, k, 8989805, 475)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2560)) = r
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2564)) = k
	l = r
t:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = d + 4
	aY = m.G0
	g = aY - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	if l2 <= f {
		w = f
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	i = 48 - n
	if l2 < i {
		goto u
	}
	if n == 0 {
		goto v
	}
	W = e + 4
	if i != 0 {
		goto w
	}
x:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	X = Fn15113(m, e, l, W, 48, g+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	Y = l + X
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(s)
	t = Y
	u = l1 + i
	v = l2 - i
	Z = X
y:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	j = base.I32_rem_s(v, int32(48))
	aa = v - j
	ab = Fn15113(m, e, t, u, aa, g+8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t+ab))) = uint8(o)
	ac = ab + Z
	if o <= ac {
		goto z
	}
	ad = o
	ae = f
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = ae
	w = ad
d:
	m.G0 = g + 16
	if w == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2572)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+2568)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+2560))
	a2 = Fn15056(m, l0, h, a1, I, J)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = l2
b:
	m.G0 = d + 16
	return c
f:
	h = 0
	goto g
h:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8989805, 429, 8787948)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 32, 786691, B, B)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		c = -1
		goto b
	}
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8989805, 433, 8787948)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 32, 786691, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = -1
	goto b
j:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8989805, 437, 8787948)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 32, 786691, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = -1
	goto b
k:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8989805, 441, 8787948)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 32, 786691, G, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = -1
	goto b
l:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8989805, 445, 8787948)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 32, 786691, H, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = -1
	goto b
m:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8989805, 163, 8459045)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 32, 786691, N, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = -1
	goto b
n:
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8989805, 457, 8787948)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 32, 786691, Q, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = -1
	goto b
o:
	c = 0
	goto b
p:
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8989805, 467, 8787948)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 32, 102, T, T)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = -1
	goto b
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+2564))
	if uint32(k) <= uint32(aS) {
		l = q
		goto t
	}
	goto r
s:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8989805, 477, 8787948)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 32, 786688, U, U)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = -1
	goto b
u:
	if l2 != 0 {
		goto C
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + l2
	w = 1
	goto d
C:
	base.MemoryCopy(m, e+n+4, l1, l2)
	goto D
v:
	t = l
	u = l1
	v = l2
	Z = f
	goto y
w:
	base.MemoryCopy(m, n+W, l1, i)
	goto x
z:
	if j == 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, e+4, u+aa, j)
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ad = 1
	ae = ac
	goto A
B:
	c = -1
	goto b
}
func Fn16935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ad, ae, i, af, ag, ah, j, ai, E, h, k, aj, ak, al, b int32
	var F, am, an, ao, ap, aq, ar, as, at, au, N, av, O, aw, ax, ay int32
	var az, l, P, n, aA, aB, Q, R, G, S, T, o, H, U, I, V int32
	var J, W, p int32
	var c, q, r, s, t, u, v, w, X, d, Y, e, x, y, z, A int64
	var B, C, D, Z, f, aa, ab, ac, K, L int64
	g = Fn16522(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if g < 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(ae-1) {
		goto j
	}
	if l0 == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ai
l:
	if E <= g {
		goto a
	}
	h = g
m:
	k = 0
	if l0 == k {
		b = k
		goto c
	}
	if h < 0 {
		b = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj <= h {
		b = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	b = al
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F != am {
		goto a
	}
	switch F - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		O = F
	}
p:
	switch O - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		p = b
	}
d:
	return p
a:
	p = 0
	goto d
b:
	return 0
j:
	i = 0
	if l0 == i {
		j = i
		goto e
	}
	if g < 0 {
		j = i
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af <= g {
		j = i
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+g<<2)))
	j = ah
e:
	return j
k:
	E = -1
	goto l
f:
	if N != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = av
	goto p
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn16892(m, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	N = at
	goto f
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn16891(m, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	N = ap
	goto f
g:
	W = h + 1
	if E != W {
		h = W
		goto m
	}
	goto a
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = -2
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+74)))
	if aA&16 != 0 {
		J = P
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+74)))
	if aB&16 != 0 {
		J = P
		goto h
	}
	c = *(*int64)(unsafe.Add(a, uint32(n)+104))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	X = c<<(uint(q)%64) | c&r<<(uint(s)%64) | (c&t<<(uint(u)%64) | c&v<<(uint(w)%64)) | (int64(uint64(c)>>(uint(w)%64))&v | int64(uint64(c)>>(uint(u)%64))&t | (int64(uint64(c)>>(uint(s)%64))&r | int64(uint64(c)>>(uint(q)%64))))
	d = *(*int64)(unsafe.Add(a, uint32(l)+104))
	Y = d<<(uint(q)%64) | d&r<<(uint(s)%64) | (d&t<<(uint(u)%64) | d&v<<(uint(w)%64)) | (int64(uint64(d)>>(uint(w)%64))&v | int64(uint64(d)>>(uint(u)%64))&t | (int64(uint64(d)>>(uint(s)%64))&r | int64(uint64(d)>>(uint(q)%64))))
	if X != Y {
		K = Y
		L = X
		goto i
	}
	Q = 112
	e = *(*int64)(unsafe.Add(a, uint32(n+Q)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	Z = e<<(uint(x)%64) | e&y<<(uint(z)%64) | (e&A<<(uint(B)%64) | e&C<<(uint(D)%64)) | (int64(uint64(e)>>(uint(D)%64))&C | int64(uint64(e)>>(uint(B)%64))&A | (int64(uint64(e)>>(uint(z)%64))&y | int64(uint64(e)>>(uint(x)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l+Q)))
	aa = f<<(uint(x)%64) | f&y<<(uint(z)%64) | (f&A<<(uint(B)%64) | f&C<<(uint(D)%64)) | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))&A | (int64(uint64(f)>>(uint(z)%64))&y | int64(uint64(f)>>(uint(x)%64))))
	if Z != aa {
		K = aa
		L = Z
		goto i
	}
	R = 120
	G = *(*int32)(unsafe.Add(a, uint32(n+R)))
	S = 16
	T = -16711936
	o = 8
	ab = base.I64_extend_i32_u(int32(uint32((G^base.I32_rotr(G, S))&T)>>(uint(o)%32)) ^ base.I32_rotr(G, o))
	H = *(*int32)(unsafe.Add(a, uint32(l+R)))
	ac = base.I64_extend_i32_u(int32(uint32((H^base.I32_rotr(H, S))&T)>>(uint(o)%32)) ^ base.I32_rotr(H, o))
	if ab == ac {
		I = 0
		goto s
	}
	K = ac
	L = ab
i:
	if uint64(L) < uint64(K) {
		goto t
	}
	U = 1
u:
	I = U
s:
	V = 0
	J = base.B2i32(V < I) - base.B2i32(I < V)
h:
	if J == 0 {
		p = b
		goto d
	}
	goto g
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = Fn16895(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto g
	}
	p = b
	goto d
t:
	U = -1
	goto u
}
func Fn16999(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, am, f, G, H, I, an, J, ao, v, w, g, x, q, ap int32
	var aq, ar, o, as, y, h, r, at, au, av, p, aw, ax, K, ay, z int32
	var s, A, t, az, aA, aB, i, b, aC, aD, aE, B, aF, aG, aH, L int32
	var aI, aJ, aK, aL, C, N, aM, aN, O, j, aO, P, aP, aQ, aR, aS int32
	var aT, aU, Q, R, aV, aW, d, aX, aY, aZ, S, T, U, V, W, X int32
	var a0, u, a1, Y, a2, a3, Z, a4, a5, a6, a7, k, l, a8, a9, ba int32
	var bb, aa, ab, ac, bc, bd, be, bf, bg, D, bh, bi, ad, bj, bk, bl int32
	var n, ae, af, bm, ag, bn, E, ah, ai, aj, F, bo, bp, ak, e int32
	al = m.G0
	c = al - 32
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if f&4194308 == 0 {
		goto n
	}
	G = f & 4
	if f&4194304 == 0 {
		goto f
	}
	H = f & 12
	if f&8388608 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if J == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	v = ao
q:
	if v <= 0 {
		goto f
	}
	w = v
k:
	g = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = 0
	if x == q {
		o = q
		goto g
	}
	if g < 0 {
		o = q
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if ap <= g {
		o = q
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+g<<2)))
	o = ar
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+133)))
	if as&32 != 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = g + 1
	r = 0
	if y == r {
		p = r
		goto h
	}
	if h < 0 {
		p = r
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at <= h {
		p = r
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+h<<2)))
	p = av
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	if p == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	z = ay
v:
	if z < 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if z <= s {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	if A == t {
		i = t
		goto i
	}
	if s < 0 {
		i = t
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if az <= s {
		i = t
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+s<<2)))
	i = aB
i:
	if i == 0 {
		goto c
	}
	b = Fn16179(m, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = Fn16528(m, aD)
	a = m.M
	B = aE
x:
	if B <= 0 {
		goto y
	}
	aF = Fn16178(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = Fn16969(m, b, aI, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		k = b
		l = 0
		goto d
	}
	C = 0
A:
	N = c + 8
	if b == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = Fn16529(m, aM, C)
	a = m.M
	O = aN
C:
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 0 {
		goto l
	}
	if N != 0 {
		goto D
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto E
	}
	Q = 0
F:
	R = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = Fn16184(m, Q, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		k = b
		l = R
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	S = Fn16152(m, aY, aZ)
	a = m.M
	if S != 0 {
		u = S
		goto j
	}
	T = 8
	U = Fn14155(m, d+T, j+T)
	a = m.M
	if U != 0 {
		u = U
		goto j
	}
	V = 24
	W = Fn14155(m, d+V, j+V)
	a = m.M
	if W != 0 {
		u = W
		goto j
	}
	X = 40
	a0 = Fn14094(m, d+X, j+X)
	a = m.M
	u = a0
j:
	if u != 0 {
		goto G
	}
	a2 = Fn16182(m, b, d, c+28, c+24, c+20, c+16, c+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		goto H
	}
I:
	k = b
	l = d
d:
	Fn16162(m, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn16175(m, k)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	if base.B2i32(H == 12) == 0 {
		goto J
	}
K:
	bh = Fn17001(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		n = h
		goto e
	}
L:
	e = 0
b:
	m.G0 = c + 32
	return e
n:
	e = 1
	goto b
f:
	if G == 0 {
		goto M
	}
	ae = 12582912
	if f&ae == ae {
		goto N
	}
	if f&8 != 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bn != 0 {
		goto P
	}
	E = 0
Q:
	ah = 1
	ai = 4194312
	aj = base.B2i32(f&ai == ai)
	if E < aj {
		e = ah
		goto b
	}
	F = aj
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = F
	bo = Fn17001(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto L
	}
	ak = F + 1
	if ak != E+1 {
		F = ak
		goto R
	}
	e = ah
	goto b
o:
	I = 1
	if H == 12 {
		w = I
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if an == 0 {
		w = I
		goto k
	}
	e = 1
	goto b
p:
	v = -1
	goto q
e:
	if n != w {
		g = n
		goto r
	}
	goto f
s:
	n = g + 1
	goto e
S:
	Fn16162(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn16175(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = h
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ac
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
	goto b
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+22)))
	if ax&8 != 0 {
		n = h
		goto e
	}
	ac = 74
	goto m
u:
	z = -1
	goto v
a:
	return 0
T:
	Fn16162(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn16175(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if Z != 1 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aa != 0 {
		goto U
	}
	ab = 74
V:
	ac = ab
	goto m
w:
	B = -1
	goto x
y:
	k = b
	l = 0
	goto d
z:
	Fn16175(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = 0
	k = L
	l = L
	goto d
B:
	O = 0
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aO
	goto l
E:
	aP = Fn16144(m, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn16136(m, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn15572(m, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = aT
	goto F
G:
	Fn16162(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Y = C + 1
	if B != Y {
		C = Y
		goto A
	}
	k = b
	l = R
	goto d
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Z != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = Fn16183(m, a4, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto S
	}
	goto I
U:
	ab = aa
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 74
	ad = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ad, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		e = ad
		goto b
	}
	n = h
	goto e
J:
	D = 0
	if base.B2i32(g == D)&base.B2i32(G != D) == D {
		goto W
	}
	goto K
M:
	e = 1
	goto b
N:
	e = 1
	goto b
O:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == 0 {
		goto X
	}
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bm
Y:
	E = ag - 1
	goto Q
X:
	ag = -1
	goto Y
P:
	e = 1
	goto b
}
func Fn17271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ad, b, I, ae, g, d, af, c, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, J, aw, u, h, K, L, N int32
	var v, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, O, ba, bb, bc, i, w, x, y int32
	var P, Q, bd, be, bf, bg, R, z, A, j, S, T, bh, U, bi, bj int32
	var B, bk, bl, bm, C, D, V, bn, bo, bp, k, W, X, Y, E, bq int32
	var Z, br, aa int32
	var ab, ac, bs, e, l, n, o, p, q, r, s, f, bt, bu, F, G int64
	var H, bv, bw int64
	t = 0
	ad = m.G0
	b = ad - 112
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	ae = I & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(ae)
	if I&40 != 8 {
		goto b
	}
	aa = t
c:
	m.G0 = b + 112
	return aa
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = 3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(l3) << (uint(ac) % 64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs << (uint(ac) % 64)
	g = l0 + 152
	d = l0 + 92
	af = m.G0
	c = af - 16
	m.G0 = c
	if d&7 != 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(d)))
	F = bt
	G = bu
e:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F<<63 | int64(uint64(G)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = (0-G&H)&-2233785415175766016 ^ int64(uint64(F)>>(uint(H)%64))
	Fn17243(m, g, c)
	a = m.M
	m.G0 = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto f
	}
g:
	u = l3 & -16
	if u != 0 {
		goto h
	}
i:
	h = l3 & 15
	if h != 0 {
		goto j
	}
k:
	N = b + 32
	v = 16
	Fn17276(m, g, N, b+48, v)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	az = ax ^ ay
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+141)))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+142)))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	aI = aG ^ aH
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	aO = aM ^ aN
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+146)))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+147)))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+149)))
	a0 = aY ^ aZ
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	a6 = a4 ^ a5
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	a8 = a7 & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = Fn15132(m, a9, l0+108, b+12, N, v)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+115))
	*(*int64)(unsafe.Add(a, uint32(b)+71)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bc = bb | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bc)
	if l3 != 0 {
		goto l
	}
	E = base.B2i32(O == 0)
m:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if E != 0 {
		goto n
	}
	Z = 12
o:
	br = bq&243 | Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(br)
	aa = E ^ 1
	goto c
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(av)
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = e<<(uint(l)%64) | e&n<<(uint(o)%64) | (e&p<<(uint(q)%64) | e&r<<(uint(s)%64)) | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))&p | (int64(uint64(e)>>(uint(o)%64))&n | int64(uint64(e)>>(uint(l)%64))))
	G = f<<(uint(l)%64) | f&n<<(uint(o)%64) | (f&p<<(uint(q)%64) | f&r<<(uint(s)%64)) | (int64(uint64(f)>>(uint(s)%64))&r | int64(uint64(f)>>(uint(q)%64))&p | (int64(uint64(f)>>(uint(o)%64))&n | int64(uint64(f)>>(uint(l)%64))))
	goto e
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn17276(m, g, b+32, J, (aw+15)&-16)
	a = m.M
	goto g
h:
	Fn17276(m, g, b+32, l1, u)
	a = m.M
	goto i
j:
	K = 16 - h
	if K != 0 {
		goto p
	}
q:
	if h != 0 {
		goto r
	}
s:
	L = 16
	Fn17276(m, g, b+32, b+L, L)
	a = m.M
	goto k
p:
	base.MemoryFill(m, b+16|h, int32(0), K)
	goto q
r:
	base.MemoryCopy(m, b+16, l1+u, h)
	goto s
a:
	return 0
l:
	i = l3
	w = t
	x = l1
	y = l2
	P = t
t:
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = Fn15132(m, bd, b+96, b+92, b - -64, Q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg + 1
	if 2 <= uint32(i) {
		goto u
	}
	D = 0
v:
	V = D + w
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+96+D))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	bp = bn ^ bo
	*(*uint8)(unsafe.Add(a, uint32(l2+V))) = uint8(bp)
w:
	k = 16
	W = P | base.B2i32(be == 0)
	X = w + k
	if uint32(X) < uint32(l3) {
		i = i - k
		w = X
		x = x + k
		y = y + k
		P = W
		goto t
	}
	Y = 0
	E = base.B2i32(O == Y) | base.B2i32(W != Y)
	goto m
u:
	R = 1
	if uint32(i) <= uint32(R) {
		goto x
	}
	z = i
y:
	if 16 <= uint32(z) {
		goto z
	}
	A = z
A:
	j = 0
B:
	S = j + y
	T = b + 96 + j
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = j + x
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bj)
	B = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T+B))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(U+B))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(S+B))) = uint8(bm)
	C = j + 2
	if A&30 != C {
		j = C
		goto B
	}
	if A&1 == 0 {
		goto w
	}
	D = C
	goto v
x:
	z = R
	goto y
z:
	A = 16
	goto A
n:
	Z = 8
	goto o
}
func Fn18657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ab, f, ac, ad, ae, af, ag, C, ah, ai, aj, ak, D, al, E int32
	var am, F, an, G, ao, j, ap, aq, ar, H, as, s, I, k, l, at int32
	var au, J, av, n, aw, ax, ay, b, az, o, p, q, K, i, aA, aB int32
	var aC, aD, aE, aF, aG, aH, g, L, x, N, aI, aJ, aK, aL, aM, aN int32
	var O, t, r, aO, u, aP, aQ, P, Q, aR, aS, aT, R, S, aU, aV int32
	var aW, T, U, aX, aY, aZ, y, z, v, A, V, a0, a1, a2, B, W int32
	var X, Y, c, d, a3, a4, h int32
	var w, Z, aa int64
	e = 0
	ab = m.G0
	f = ab - 80
	m.G0 = f
	ac = Fn18658(m, l0, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		h = e
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn15178(m, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j <= 0 {
		h = e
		goto c
	}
	if l2 != -1 {
		goto e
	}
	if j != 1 {
		goto e
	}
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8990090, 469, 8779020)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 105, H, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = e
c:
	m.G0 = f + 80
	return h
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8990090, 316, 8779016)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 130, C, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = e
	goto c
i:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8990090, 321, 8779016)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 131, D, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = e
	goto c
e:
	if am != 0 {
		goto j
	}
	if w != 0 {
		goto f
	}
	k = 123
	l = 298
d:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8990090, l, 8915373)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, k, J, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = e
	goto c
f:
	n = Fn15782(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		h = e
		goto c
	}
	ax = Fn15778(m, n, ao, G, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = e
		d = e
		goto b
	}
	b = Fn15782(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	o = l1
	p = l2
	q = 1
m:
	K = 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(K)%32)) ^ base.I32_rotr(q, K)
	i = 0
	aA = Fn15784(m, b, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = b
		d = i
		goto b
	}
	aC = Fn15779(m, b, an, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = b
		d = i
		goto b
	}
	aE = Fn15779(m, b, f+12, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = b
		d = i
		goto b
	}
	aG = Fn15780(m, b, f+16, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = b
		d = i
		goto b
	}
	if p < j {
		goto n
	}
	g = j
o:
	if g != 0 {
		goto p
	}
q:
	if 2 <= uint64(w) {
		goto r
	}
s:
	X = 1
	Y = p - g
	if Y != 0 {
		o = o + g
		p = Y
		q = q + X
		goto m
	}
	c = b
	d = X
b:
	Fn15783(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15783(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = d
	goto c
j:
	s = 294
	if G == 0 {
		goto t
	}
	I = 112
	if uint32(l2<<3) < uint32(I) {
		goto u
	}
	if F < 16 {
		k = I
		l = s
		goto d
	}
	if 1000 <= uint64(w) {
		goto f
	}
	k = 123
	l = s
	goto d
t:
	k = 254
	l = s
	goto d
u:
	k = 171
	l = s
	goto d
k:
	c = 0
	d = e
	goto b
l:
	c = b
	d = 1
	goto b
n:
	g = p
	goto o
p:
	base.MemoryCopy(m, o, f+16, g)
	goto q
r:
	L = 1
	if g <= L {
		goto v
	}
	x = g
w:
	N = x & 3
	Z = 1
x:
	aI = Fn15784(m, b, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = b
		d = i
		goto b
	}
	aK = Fn15779(m, b, f+16, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		c = b
		d = i
		goto b
	}
	aM = Fn15780(m, b, f+16, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		d = i
		goto b
	}
	if p <= 0 {
		goto g
	}
	O = 0
	if 4 <= g {
		goto y
	}
	z = O
z:
	v = o + z
	A = f + 16 + z
	V = N
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a2)
	B = 1
	W = V - B
	if W != 0 {
		v = v + B
		A = A + B
		V = W
		goto A
	}
g:
	aa = Z + 1
	if aa != w {
		Z = aa
		goto x
	}
	goto s
v:
	x = L
	goto w
y:
	t = O
B:
	r = o + t
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	u = f + 16 + t
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aQ)
	P = 1
	Q = r + P
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u+P))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aT)
	R = 2
	S = r + R
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+R))))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aW)
	T = 3
	U = r + T
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+T))))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aZ)
	y = t + 4
	if x&2147483644 != y {
		t = y
		goto B
	}
	if N == 0 {
		goto g
	}
	z = y
	goto z
}
func Fn18853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, dC, b, L, bv, x, dD, dE, c, l, dF, dG, dH, y, bw, n int32
	var dI, d, dJ, dK, z, N, O, dL, bx, dM, P, A, by, bz, bA, Q int32
	var bB, bC, R, S, bD, bE, T, U, bF, V, W, bG, X, Y, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, dN, Z, bP, bQ, aa, bR, ab, ac, bS, ad int32
	var ae, bT, af, ag, bU, bV, ah, o, ai, aj, ak, dO, bW, dP, al, B int32
	var bX, bY, bZ, am, b0, b1, an, ao, b2, b3, ap, aq, b4, ar, as, b5 int32
	var at, au, b6, b7, b8, b9, ca, cb, cc, cd, dQ, av, ce, cf, aw, cg int32
	var ax, ay, ch, az, aA, ci, aB, aC, cj, ck, aD, dR, dS, dT, p, aE int32
	var aF, dU, cl, dV, aG, C, cm, cn, co, aH, cp, cq, aI, aJ, cr, cs int32
	var aK, aL, ct, aM, aN, cu, aO, aP, cv, cw, cx, cy, cz, cA, cB, cC int32
	var dW, aQ, cD, cE, aR, cF, aS, aT, cG, aU, aV, cH, aW, aX, cI, cJ int32
	var aY, q, aZ, a0, a1, dX, cK, dY, a2, D, cL, cM, cN, a3, cO, cP int32
	var a4, a5, cQ, cR, a6, a7, cS, a8, a9, cT, ba, bb, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, dZ, bc, c2, c3, bd, c4, be, bf, c5, bg, bh, c6 int32
	var bi, bj, c7, c8, bk, d0, d1, d2, d3, E, d4, d5, d6, d7, d8, d9 int32
	var ea, c9, da, eb, ec, db, ed, dc, ee, e, F, dd, de, r, df, ef int32
	var dg, bl, eg, eh, ei, ej, ek, bm, s, dh, bn, di, el, G, t, em int32
	var en, dj, dk, dl, eo, ep, dm, eq, bo, dn, do, H, dp, dq, h, er int32
	var j, es, et, eu, ev, ew, ex, bp, ey, g, ez, bq, i, eA, eB, eC int32
	var eD, eE, eF, eG, eH, dr, u, ds, dt, br, I, eI, v, du, dv, dw int32
	var eJ, eK, bs, bt, dx, dy, dz, dA, dB, J, K, bu, eL, eM, eN, w int32
	var k int32
	var eO, eP int64
	f = 0
	dC = m.G0
	b = dC - 16
	m.G0 = b
	if l1&7 == f {
		goto s
	}
	if l1&4 != 0 {
		goto t
	}
	if l1&2 == 0 {
		goto u
	}
v:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	df = b + 8
	if df != 0 {
		goto w
	}
x:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dg == 0 {
		s = r
		goto f
	}
	bl = b + 12
	eg = Fn18838(m, l0, bl)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		bm = r
		goto i
	}
	ei = Fn15754(m, l0+8, dg, bl)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		bm = r
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = base.B2i32(ek == 0)
i:
	s = bm
f:
	if l1&1 == 0 {
		H = s
		goto g
	}
	if s != 0 {
		goto j
	}
	k = f
c:
	m.G0 = b + 16
	return k
s:
	k = 1
	goto c
g:
	dp = 3
	if l1&dp != dp {
		goto y
	}
	dq = 0
	if H == dq {
		k = dq
		goto c
	}
	h = 0
	er = m.G0
	j = er - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	es = Fn18838(m, l0, j+12)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		w = h
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eu == 0 {
		w = h
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ev == 0 {
		w = h
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ew == 0 {
		w = h
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bp = Fn14379(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if bp == 0 {
		bu = h
		goto k
	}
	g = Fn14407(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if g == 0 {
		bu = h
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = Fn14407(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if i == 0 {
		dr = 0
		goto z
	}
	eO = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(i))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eP
	eB = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eB&-4 | (eC&1 | 4) | 2
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eF = Fn14397(m, g, eD, i, eE, bp)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14404(m, i)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	dr = eF
z:
	if dr != 0 {
		goto A
	}
B:
	bu = g
k:
	Fn14406(m, bu)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14383(m, bp)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = eN
d:
	m.G0 = j + 16
	k = base.B2i32(w != 0)
	goto c
j:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	di = b + 8
	if di != 0 {
		goto C
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == 0 {
		H = bn
		goto g
	}
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	em = Fn18838(m, l0, t)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto E
	}
	do = 0
F:
	H = base.B2i32(do != 0)
	goto g
u:
	dh = 1
	if l1&dh == 0 {
		k = dh
		goto c
	}
	goto j
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	bv = l1 & 2
	x = b + 12
	dD = Fn18838(m, l0, x)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		F = L
		goto l
	}
	c = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l2 == 1 {
		goto G
	}
	dH = m.G0
	y = dH - 16
	m.G0 = y
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bw
	if c == bw {
		e = f
		goto b
	}
	if x != 0 {
		goto H
	}
	n = y + 12
I:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dI != 0 {
		goto J
	}
	d2 = Fn15777(m, l, c, 0, n)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		e = f
		goto b
	}
	E = Fn14379(m, l)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if E == 0 {
		e = f
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = Fn15228(m, d5, E, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 1 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	d9 = Fn15228(m, d8, E, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 1 {
		dc = 1
		goto L
	}
	c9 = 178
	da = 115
M:
	Fn15026(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn15027(m, 8986069, c9, 8793565)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	db = 0
	Fn15028(m, 10, da, db, db)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	dc = 0
L:
	Fn14383(m, E)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	e = dc
b:
	m.G0 = y + 16
	F = e
l:
	dd = 0
	de = base.B2i32(bv == L) & base.B2i32(F != dd)
	if bv == dd {
		s = de
		goto f
	}
	if F != 0 {
		goto v
	}
	s = de
	goto f
a:
	return 0
G:
	dF = Fn15777(m, l, c, 0, x)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	F = dF
	goto l
H:
	n = x
	goto I
J:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if dJ&4 != 0 {
		goto N
	}
	if d == 0 {
		e = f
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dT == 0 {
		e = f
		goto b
	}
	p = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = aE - 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dU&4 != 0 {
		goto O
	}
	if aE == 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dW+aF<<2)))
	cD = 0
	cE = 16
	aR = int32(uint32(aQ) >> (uint(cE) % 32))
	if aR != 0 {
		goto Q
	}
	cF = cD
R:
	if aR != 0 {
		goto S
	}
	aS = aQ
T:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto U
	}
	cG = 0
V:
	if aT != 0 {
		goto W
	}
	aU = aS
X:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto Y
	}
	cH = 0
Z:
	if aV != 0 {
		goto aa
	}
	aW = aU
ab:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto ac
	}
	cI = 0
ad:
	if aX != 0 {
		goto ae
	}
	cJ = aW
af:
	aY = aF<<5 | base.B2i32(aQ != cD) | cF | cG | cH | cI + base.B2i32(1 < uint32(cJ))
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = a0 - 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if dX&4 != 0 {
		goto ag
	}
	if a0 == 0 {
		goto ah
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(dZ+a1<<2)))
	c2 = 0
	c3 = 16
	bd = int32(uint32(bc) >> (uint(c3) % 32))
	if bd != 0 {
		goto ai
	}
	c4 = c2
aj:
	if bd != 0 {
		goto ak
	}
	be = bc
al:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto am
	}
	c5 = 0
an:
	if bf != 0 {
		goto ao
	}
	bg = be
ap:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aq
	}
	c6 = 0
ar:
	if bh != 0 {
		goto as
	}
	bi = bg
at:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto au
	}
	c7 = 0
av:
	if bj != 0 {
		goto aw
	}
	c8 = bi
ax:
	bk = a1<<5 | base.B2i32(bc != c2) | c4 | c5 | c6 | c7 + base.B2i32(1 < uint32(c8))
n:
	d0 = Fn15770(m, l, c, p, p, aY, bk, n, 0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = d0
	goto b
N:
	if d != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2048
	e = f
	goto b
aA:
	z = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = N - 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dL&4 != 0 {
		goto aB
	}
	if N == 0 {
		goto aC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(dN+O<<2)))
	bP = 0
	bQ = 16
	aa = int32(uint32(Z) >> (uint(bQ) % 32))
	if aa != 0 {
		goto aD
	}
	bR = bP
aE:
	if aa != 0 {
		goto aF
	}
	ab = Z
aG:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto aH
	}
	bS = 0
aI:
	if ac != 0 {
		goto aJ
	}
	ad = ab
aK:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto aL
	}
	bT = 0
aM:
	if ae != 0 {
		goto aN
	}
	af = ad
aO:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto aP
	}
	bU = 0
aQ:
	if ag != 0 {
		goto aR
	}
	bV = af
aS:
	ah = O<<5 | base.B2i32(Z != bP) | bR | bS | bT | bU + base.B2i32(1 < uint32(bV))
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = aj - 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dO&4 != 0 {
		goto aT
	}
	if aj == 0 {
		goto aU
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(dQ+ak<<2)))
	ce = 0
	cf = 16
	aw = int32(uint32(av) >> (uint(cf) % 32))
	if aw != 0 {
		goto aV
	}
	cg = ce
aW:
	if aw != 0 {
		goto aX
	}
	ax = av
aY:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto aZ
	}
	ch = 0
a0:
	if ay != 0 {
		goto a1
	}
	az = ax
a2:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto a3
	}
	ci = 0
a4:
	if aA != 0 {
		goto a5
	}
	aB = az
a6:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto a7
	}
	cj = 0
a8:
	if aC != 0 {
		goto a9
	}
	ck = aB
ba:
	aD = ak<<5 | base.B2i32(av != ce) | cg | ch | ci | cj + base.B2i32(1 < uint32(ck))
p:
	dR = Fn15773(m, l, c, z, ah, aD, n, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = dR
	goto b
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dK != 0 {
		goto aA
	}
	goto az
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bx {
		goto bb
	}
	bN = z
bc:
	if N != 0 {
		goto bd
	}
	bO = 0
be:
	ah = bO
	goto o
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	P = dM
	A = O
	by = z
	bz = bx
	bA = z
bf:
	if A != 0 {
		goto bg
	}
	Q = -1
bh:
	bB = 0
	bC = 16
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = int32(uint32(R) >> (uint(bC) % 32))
	if S != 0 {
		goto bi
	}
	bD = bB
bj:
	bE = 0
	if S != 0 {
		goto bk
	}
	T = R
bl:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto bm
	}
	bF = bE
bn:
	if U != 0 {
		goto bo
	}
	V = T
bp:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto bq
	}
	bG = 0
br:
	if W != 0 {
		goto bs
	}
	X = V
bt:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto bu
	}
	bH = 0
bv:
	if Y != 0 {
		goto bw
	}
	bI = X
bx:
	if A != 0 {
		goto by
	}
	bJ = bD | base.B2i32(R != bE) | bF | bG | bH + base.B2i32(1 < uint32(bI))
bz:
	bK = (Q^-1)&32 + by + bJ
	bL = 1
	bM = bz - bL
	if bM != 0 {
		P = P + 4
		A = A - bL
		by = bK
		bz = bM
		bA = Q
		goto bf
	}
	bN = bK
	goto bc
bg:
	Q = bA
	goto bh
bi:
	bD = bC
	goto bj
bk:
	T = S
	goto bl
bm:
	bF = 8
	goto bn
bo:
	V = U
	goto bp
bq:
	bG = 4
	goto br
bs:
	X = W
	goto bt
bu:
	bH = 2
	goto bv
bw:
	bI = Y
	goto bx
by:
	bJ = bB
	goto bz
bd:
	bO = bN
	goto be
aC:
	ah = 0
	goto o
aD:
	bR = bQ
	goto aE
aF:
	ab = aa
	goto aG
aH:
	bS = 8
	goto aI
aJ:
	ad = ac
	goto aK
aL:
	bT = 4
	goto aM
aN:
	af = ae
	goto aO
aP:
	bU = 2
	goto aQ
aR:
	bV = ag
	goto aS
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < bW {
		goto bA
	}
	cc = ai
bB:
	if aj != 0 {
		goto bC
	}
	cd = 0
bD:
	aD = cd
	goto p
bA:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	al = dP
	B = ak
	bX = ai
	bY = bW
	bZ = ai
bE:
	if B != 0 {
		goto bF
	}
	am = -1
bG:
	b0 = 0
	b1 = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(b1) % 32))
	if ao != 0 {
		goto bH
	}
	b2 = b0
bI:
	b3 = 0
	if ao != 0 {
		goto bJ
	}
	ap = an
bK:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto bL
	}
	b4 = b3
bM:
	if aq != 0 {
		goto bN
	}
	ar = ap
bO:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto bP
	}
	b5 = 0
bQ:
	if as != 0 {
		goto bR
	}
	at = ar
bS:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto bT
	}
	b6 = 0
bU:
	if au != 0 {
		goto bV
	}
	b7 = at
bW:
	if B != 0 {
		goto bX
	}
	b8 = b2 | base.B2i32(an != b3) | b4 | b5 | b6 + base.B2i32(1 < uint32(b7))
bY:
	b9 = (am^-1)&32 + bX + b8
	ca = 1
	cb = bY - ca
	if cb != 0 {
		al = al + 4
		B = B - ca
		bX = b9
		bY = cb
		bZ = am
		goto bE
	}
	cc = b9
	goto bB
bF:
	am = bZ
	goto bG
bH:
	b2 = b1
	goto bI
bJ:
	ap = ao
	goto bK
bL:
	b4 = 8
	goto bM
bN:
	ar = aq
	goto bO
bP:
	b5 = 4
	goto bQ
bR:
	at = as
	goto bS
bT:
	b6 = 2
	goto bU
bV:
	b7 = au
	goto bW
bX:
	b8 = b0
	goto bY
bC:
	cd = cc
	goto bD
aU:
	aD = 0
	goto p
aV:
	cg = cf
	goto aW
aX:
	ax = aw
	goto aY
aZ:
	ch = 8
	goto a0
a1:
	az = ay
	goto a2
a3:
	ci = 4
	goto a4
a5:
	aB = aA
	goto a6
a7:
	cj = 2
	goto a8
a9:
	ck = aC
	goto ba
O:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cl {
		goto bZ
	}
	cB = p
b0:
	if aE != 0 {
		goto b1
	}
	cC = 0
b2:
	aY = cC
	goto m
bZ:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = dV
	C = aF
	cm = p
	cn = cl
	co = p
b3:
	if C != 0 {
		goto b4
	}
	aH = -1
b5:
	cp = 0
	cq = 16
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = int32(uint32(aI) >> (uint(cq) % 32))
	if aJ != 0 {
		goto b6
	}
	cr = cp
b7:
	cs = 0
	if aJ != 0 {
		goto b8
	}
	aK = aI
b9:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto ca
	}
	ct = cs
cb:
	if aL != 0 {
		goto cc
	}
	aM = aK
cd:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto ce
	}
	cu = 0
cf:
	if aN != 0 {
		goto cg
	}
	aO = aM
ch:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto ci
	}
	cv = 0
cj:
	if aP != 0 {
		goto ck
	}
	cw = aO
cl:
	if C != 0 {
		goto cm
	}
	cx = cr | base.B2i32(aI != cs) | ct | cu | cv + base.B2i32(1 < uint32(cw))
cn:
	cy = (aH^-1)&32 + cm + cx
	cz = 1
	cA = cn - cz
	if cA != 0 {
		aG = aG + 4
		C = C - cz
		cm = cy
		cn = cA
		co = aH
		goto b3
	}
	cB = cy
	goto b0
b4:
	aH = co
	goto b5
b6:
	cr = cq
	goto b7
b8:
	aK = aJ
	goto b9
ca:
	ct = 8
	goto cb
cc:
	aM = aL
	goto cd
ce:
	cu = 4
	goto cf
cg:
	aO = aN
	goto ch
ci:
	cv = 2
	goto cj
ck:
	cw = aP
	goto cl
cm:
	cx = cp
	goto cn
b1:
	cC = cB
	goto b2
P:
	aY = 0
	goto m
Q:
	cF = cE
	goto R
S:
	aS = aR
	goto T
U:
	cG = 8
	goto V
W:
	aU = aT
	goto X
Y:
	cH = 4
	goto Z
aa:
	aW = aV
	goto ab
ac:
	cI = 2
	goto ad
ae:
	cJ = aX
	goto af
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < cK {
		goto co
	}
	c0 = aZ
cp:
	if a0 != 0 {
		goto cq
	}
	c1 = 0
cr:
	bk = c1
	goto n
co:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = dY
	D = a1
	cL = aZ
	cM = cK
	cN = aZ
cs:
	if D != 0 {
		goto ct
	}
	a3 = -1
cu:
	cO = 0
	cP = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(cP) % 32))
	if a5 != 0 {
		goto cv
	}
	cQ = cO
cw:
	cR = 0
	if a5 != 0 {
		goto cx
	}
	a6 = a4
cy:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto cz
	}
	cS = cR
cA:
	if a7 != 0 {
		goto cB
	}
	a8 = a6
cC:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto cD
	}
	cT = 0
cE:
	if a9 != 0 {
		goto cF
	}
	ba = a8
cG:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto cH
	}
	cU = 0
cI:
	if bb != 0 {
		goto cJ
	}
	cV = ba
cK:
	if D != 0 {
		goto cL
	}
	cW = cQ | base.B2i32(a4 != cR) | cS | cT | cU + base.B2i32(1 < uint32(cV))
cM:
	cX = (a3^-1)&32 + cL + cW
	cY = 1
	cZ = cM - cY
	if cZ != 0 {
		a2 = a2 + 4
		D = D - cY
		cL = cX
		cM = cZ
		cN = a3
		goto cs
	}
	c0 = cX
	goto cp
ct:
	a3 = cN
	goto cu
cv:
	cQ = cP
	goto cw
cx:
	a6 = a5
	goto cy
cz:
	cS = 8
	goto cA
cB:
	a8 = a7
	goto cC
cD:
	cT = 4
	goto cE
cF:
	ba = a9
	goto cG
cH:
	cU = 2
	goto cI
cJ:
	cV = bb
	goto cK
cL:
	cW = cO
	goto cM
cq:
	c1 = c0
	goto cr
ah:
	bk = 0
	goto n
ai:
	c4 = c3
	goto aj
ak:
	be = bd
	goto al
am:
	c5 = 8
	goto an
ao:
	bg = bf
	goto ap
aq:
	c6 = 4
	goto ar
as:
	bi = bh
	goto at
au:
	c7 = 2
	goto av
aw:
	c8 = bj
	goto ax
K:
	c9 = 172
	da = 113
	goto M
w:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(df))) = ef
	goto x
C:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(di))) = el
	goto D
E:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	dl = 64
	if dj == dk {
		bo = dl
		goto q
	}
	if G == 0 {
		bo = dl
		goto q
	}
	eo = Fn14425(m, G, 23346280)
	a = m.M
	if eo < 0 {
		goto cN
	}
	ep = Fn14425(m, G, dj)
	a = m.M
	if ep < 0 {
		goto cO
	}
	dm = 32
cP:
	eq = *(*int32)(unsafe.Add(a, uint32(t)))
	bo = dm | eq
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	dn = 0
cQ:
	do = dn
	goto F
cN:
	dm = 16
	goto cP
cO:
	dn = 1
	goto cQ
y:
	k = H
	goto c
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u != 0 {
		goto cR
	}
	ds = 0
cS:
	if ds == 0 {
		goto cT
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if br != 0 {
		goto cU
	}
	I = 1
cV:
	eI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if br != eI {
		J = I
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if du < v {
		J = I
		goto e
	}
	if br != 0 {
		goto cW
	}
	dv = -1
cX:
	if v < du {
		goto r
	}
	if v <= 0 {
		goto cY
	}
	dw = v<<2 - 4
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = dw + eJ
	bt = eK + dw
	dx = v + 1
cZ:
	dy = *(*int32)(unsafe.Add(a, uint32(bs)))
	dz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(dz) < uint32(dy) {
		J = I
		goto e
	}
	if uint32(dy) < uint32(dz) {
		goto r
	}
	dA = 4
	dB = dx - 1
	if 2 <= dB {
		bs = bs - dA
		bt = bt - dA
		dx = dB
		goto cZ
	}
	K = 0
h:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = base.B2i32(K == 0)
	goto B
cR:
	ds = g
	goto cS
cT:
	if g != 0 {
		goto c0
	}
	dt = base.B2i32(u != 0)
c1:
	K = dt
	goto h
c0:
	dt = -1
	goto c1
cU:
	I = -1
	goto cV
e:
	K = J
	goto h
cW:
	dv = 1
	goto cX
r:
	J = dv
	goto e
cY:
	K = 0
	goto h
}
func Fn18871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, aR, d, e, aS, aT, R, aU, aV, c, aW, aX, S, q, T, aY int32
	var U, V, r, aZ, a0, a1, a2, W, s, X, a3, Y, Z, t, a4, a5 int32
	var a6, a7, aa, u, ab, a8, ac, ad, v, a9, ba, bb, bc, ae, w, af int32
	var bd, ag, ah, x, be, bf, bg, bh, ai, y, aj, bi, ak, al, z, am int32
	var bj, bk, an, A, ao, bl, ap, aq, B, C, ar, as, bm, k, bn, bo int32
	var at, D, au, bp, av, aw, h, bq, br, bs, bt, ax, E, ay, bu, az int32
	var aA, F, bv, bw, bx, aB, G, aC, by, aD, aE, i, aF, bz, bA, H int32
	var bB, bC, bD, aG, bE, f, bF, bG, l, bH, bI, bJ, bK, bL, bM, bN int32
	var aH, j, n, aI, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var b, cg, ch, ci, cj, aJ, ck, aK, I, cl, o, aL, p, J, K, aM int32
	var aN, cm, cn, L, N, O, aO, co, cp, P, cq, cr, aP, aQ, cs, Q int32
	g = 0
	aR = m.G0
	d = aR - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == g {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = Fn14379(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c == 0 {
		Q = g
		goto e
	}
	Fn14384(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		goto f
	}
	q = l1
	T = S
A:
	aY = Fn28015(m, 8773900, T)
	a = m.M
	if aY == 0 {
		goto B
	}
	U = q + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		q = U
		T = V
		goto A
	}
f:
	r = 0
C:
	if r == 0 {
		goto g
	}
	aZ = Fn14808(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn15976(m, r, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto g
	}
	b = 0
b:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn15908(m, cg, 8977466, 757)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn15908(m, ci, 8977466, 758)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if c != 0 {
		goto D
	}
h:
	Fn14383(m, c)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Q = b
e:
	m.G0 = d + 32
	return Q
z:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8977466, 675, 8531223)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 57, 177, R, R)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		Q = g
		goto e
	}
a:
	return 0
g:
	if l1 == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto i
	}
	s = l1
	X = W
E:
	a3 = Fn28015(m, 8507953, X)
	a = m.M
	if a3 == 0 {
		goto F
	}
	Y = s + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		s = Y
		X = Z
		goto E
	}
i:
	t = 0
G:
	if t == 0 {
		goto j
	}
	a4 = Fn14861(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn15976(m, t, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto j
	}
	b = 0
	goto b
B:
	r = q
	goto C
j:
	if l1 == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 0 {
		goto k
	}
	u = l1
	ab = aa
H:
	a8 = Fn28015(m, 8851327, ab)
	a = m.M
	if a8 == 0 {
		goto I
	}
	ac = u + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		u = ac
		ab = ad
		goto H
	}
k:
	v = 0
J:
	if v == 0 {
		goto l
	}
	a9 = Fn14868(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn15976(m, v, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto l
	}
	b = 0
	goto b
F:
	t = s
	goto G
l:
	if l1 == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto m
	}
	w = l1
	af = ae
K:
	bd = Fn28015(m, 8507853, af)
	a = m.M
	if bd == 0 {
		goto L
	}
	ag = w + 20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		w = ag
		af = ah
		goto K
	}
m:
	x = 0
M:
	if x == 0 {
		goto n
	}
	be = Fn14862(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn15976(m, x, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto n
	}
	b = 0
	goto b
I:
	v = u
	goto J
n:
	if l1 == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai == 0 {
		goto o
	}
	y = l1
	aj = ai
N:
	bi = Fn28015(m, 8397636, aj)
	a = m.M
	if bi == 0 {
		goto O
	}
	ak = y + 20
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		y = ak
		aj = al
		goto N
	}
o:
	z = 0
P:
	if z != 0 {
		goto Q
	}
R:
	if l1 == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an == 0 {
		goto p
	}
	A = l1
	ao = an
S:
	bl = Fn28015(m, 8476381, ao)
	a = m.M
	if bl == 0 {
		goto T
	}
	ap = A + 20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 0 {
		A = ap
		ao = aq
		goto S
	}
p:
	B = 0
U:
	if B != 0 {
		goto V
	}
W:
	if l1 == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at == 0 {
		goto q
	}
	D = l1
	au = at
X:
	bp = Fn28015(m, 8445334, au)
	a = m.M
	if bp == 0 {
		goto Y
	}
	av = D + 20
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		D = av
		au = aw
		goto X
	}
q:
	h = 0
Z:
	if l2 == 0 {
		goto aa
	}
	if h == 0 {
		goto c
	}
	bs = Fn15994(m, h, 9187637)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto c
	}
	b = 0
	goto b
L:
	x = w
	goto M
O:
	z = y
	goto P
Q:
	am = 0
	bj = Fn15976(m, z, am)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		b = am
		goto b
	}
	goto R
T:
	B = A
	goto U
V:
	C = 0
	ar = -1
	if l0 == C {
		k = ar
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		k = ar
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(as)+24))
	k = bm
r:
	if k < 0 {
		b = C
		goto b
	}
	bn = Fn15976(m, B, k)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		b = C
		goto b
	}
	goto W
Y:
	h = D
	goto Z
c:
	if l1 == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == 0 {
		goto s
	}
	G = l1
	aC = aB
ab:
	by = Fn28015(m, 8407724, aC)
	a = m.M
	if by == 0 {
		goto ac
	}
	aD = G + 20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		G = aD
		aC = aE
		goto ab
	}
s:
	i = 0
ad:
	if i == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aF == 0 {
		goto ae
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = Fn14891(m, e, aF, 4, bC, bD, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aG
	if aG != 0 {
		goto t
	}
	b = 0
	goto b
u:
	if l1 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto v
	}
	E = l1
	ay = ax
af:
	bu = Fn28015(m, 8767751, ay)
	a = m.M
	if bu == 0 {
		goto ag
	}
	az = E + 20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		E = az
		ay = aA
		goto af
	}
v:
	F = 0
ah:
	if F == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bw = Fn15976(m, F, int32(uint32(bv)>>12)&1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	b = 0
	goto b
aa:
	if h == 0 {
		goto u
	}
	bq = Fn15994(m, h, 9172866)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto u
	}
	b = 0
	goto b
ag:
	F = E
	goto ah
t:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG != 407 {
		goto w
	}
	l = 0
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI != 407 {
		j = l
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bJ == 0 {
		j = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bK == 0 {
		j = l
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bL == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bM == 0 {
		j = l
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bN != 0 {
		goto aj
	}
	aH = 683
ak:
	j = aH
d:
	n = j
al:
	if n == 682 {
		goto am
	}
	if n != 683 {
		b = f
		goto b
	}
	aI = 8534602
an:
	bO = Fn14868(m, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn15967(m, 0, l1, 8702489, bO)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		b = f
		goto b
	}
	bS = Fn15968(m, 0, l1, 8809586, aI)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		b = f
		goto b
	}
	if n == 682 {
		goto ao
	}
	bZ = Fn14884(m, e, d+28, d+24, d+20)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		b = f
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = Fn15967(m, 0, l1, 9201925, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		b = f
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = Fn15967(m, 0, l1, 9190830, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		b = f
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b8 = Fn15967(m, 0, l1, 9187175, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		b = f
		goto b
	}
w:
	ca = Fn14815(m, e, 0, l1, c, d+12)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		b = f
		goto b
	}
	cc = Fn18882(m, l0, 0, l1, 1, d+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		b = f
		goto b
	}
	ce = Fn18883(m, l0, 0, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	b = base.B2i32(ce != 0)
	goto b
ac:
	i = G
	goto ad
ae:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8977466, 741, 8531223)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 220, H, H)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = H
	goto b
ai:
	n = 682
	goto al
aj:
	aH = 0
	goto ak
am:
	aI = 8534592
	goto an
ao:
	bU = Fn14883(m, e, d+28)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		b = f
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bX = Fn15967(m, 0, l1, 8625886, bW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto w
	}
	b = f
	goto b
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aJ != 0 {
		goto ap
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = ck - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(cl+aK<<2)))
	if uint32(I) <= uint32(o) {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = I - o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL - p
	J = 1
	K = (aL - J) & 15
	if p&J == 0 {
		L = p
		N = K
		goto y
	}
	aM = 1
	aN = p - aM
	if K != 0 {
		L = aN
		N = K - aM
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cn
	L = aN
	N = 15
y:
	if I == o+J {
		goto x
	}
	O = N
	aO = L
aq:
	if O == 0 {
		goto ar
	}
	P = O - 1
as:
	if P != 0 {
		goto at
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cr
	aP = 15
au:
	aQ = aO - 2
	if aQ != 0 {
		O = aP
		aO = aQ
		goto aq
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	goto h
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ - 1
	goto h
ar:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cp
	P = 15
	goto as
at:
	aP = P - 1
	goto au
}
func Fn19998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, p, g, q, e, h, r, i, j, k, s, t, y, z, A int32
	var B, C, D, E, F, c, G, H, I, J, K, u, f, l, v, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, n, o, ax, w int32
	_, _, _, _ = W, Y, ao, aq
	x = m.G0
	b = x - 304
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = p - 1
	e = q
	h = g + q<<4
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto f
	}
	i = r
	j = l2
o:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == s {
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[102]))))
	if J != K {
		goto f
	}
q:
	u = 1
	i = i + u
	j = j + u
	goto o
g:
	m.G0 = b + 304
	return w
e:
	ax = *(*int32)(unsafe.Add(a, uint32(o+n<<4)+4))
	w = ax
	goto g
h:
	w = 0
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn19997(m, l0, 1, 8567645, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto h
r:
	if 0 <= e {
		n = e
		o = g
		goto e
	}
	goto c
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto d
	}
	if l0 == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ad) <= uint32(d) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ae) <= uint32(d) {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(ag) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
d:
	Fn20003(m, b+20)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 1
	o = av
	goto e
b:
	Fn20003(m, b+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
k:
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	if S != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Q == 0 {
		goto k
	}
	Fn19923(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(O) {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	if e != 0 {
		goto m
	}
	f = 0
x:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	if l == v {
		goto y
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[102]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[102]))))
	if L != N {
		goto m
	}
z:
	f = f + 1
	goto x
p:
	if k != 0 {
		goto q
	}
	if e != 1 {
		goto r
	}
	t = 0
	base.MemoryFill(m, b+24, t, int32(132))
	base.MemoryFill(m, b+228, t, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = b + 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if z != 0 {
		goto A
	}
B:
	B = Fn20002(m, b+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn19997(m, l0, E, 8580673, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(G) <= uint32(c) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(c) < uint32(H) {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
A:
	Fn19984(m, b+20, 8397351, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto B
	}
a:
	return 0
m:
	if 0 < e {
		e = e - 1
		h = h - 16
		goto n
	}
	goto c
y:
	if l != 0 {
		goto z
	}
	n = 0
	o = g
	goto e
u:
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = Z - 1
	goto v
i:
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	if ak != 0 {
		goto C
	}
D:
	as = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai == 0 {
		goto i
	}
	Fn19923(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto d
C:
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ar - 1
	goto D
}
func Fn20177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, r, L, N, O, i, P, Q, R, S, T, l int32
	var U, V, W, n, X, Y, Z, s, aa, ab, ac, j, ad, ae, af, ag int32
	var ah, o, ai, aj, ak, p, al, am, t, an, k, ao, u, ap, f, b int32
	var aq, ar, g, as, at, au, av, v, aw, w, ax, x, y, h, ay, z int32
	var d int32
	var A, B, C, D, E, F, G, H, c int64
	_, _ = V, aj
	if l1 != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
	if Y != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, _consts[109]))
	t = m.T0[am].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = t
h:
	base.MemoryFill(m, k, int32(0), int32(84))
	b = k
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aq != 0 {
		d = b
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(ar)
	d = b
b:
	return d
c:
	g = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if as != 0 {
		d = g
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at != 0 {
		d = g
		goto b
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < av {
		goto l
	}
m:
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(v)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = aw + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if w == v {
		d = g
		goto b
	}
	Fn19984(m, w, 8397351, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 7
	y = *(*int32)(unsafe.Add(a, uint32(x)+168))
	if y == 0 {
		d = g
		goto b
	}
	h = y
n:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	ay = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay + 1
	z = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if z != 0 {
		h = z
		goto n
	}
	d = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 14074
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	goto c
e:
	base.MemoryFill(m, f, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 14074
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	b = f
	goto i
o:
	ao = *(*int32)(unsafe.Add(a, _consts[109]))
	u = m.T0[ao].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	f = u
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if q != 0 {
		b = q
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	r = m.T0[K].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(N) <= 83 {
		goto p
	}
q:
	A = *(*int64)(unsafe.Add(a, _consts[112]))
	if A <= 0 {
		goto f
	}
	B = base.I64_extend_i32_s(r)
	C = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	if A-B <= C {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
f:
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	i = m.T0[O].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[106]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	l = R + T
	*(*int32)(unsafe.Add(a, _consts[107])) = l
	U = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(U) < uint32(l) {
		goto s
	}
t:
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[108]))
	n = W + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	X = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(n) <= uint32(X) {
		f = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = n
	f = i
	goto e
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[111])) = 84
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	D = *(*int64)(unsafe.Add(a, _consts[116]))
	if D == 0 {
		goto f
	}
	if C < D-B {
		goto f
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, _consts[114])) = l
	goto t
k:
	Z = *(*int32)(unsafe.Add(a, _consts[110]))
	s = m.T0[Z].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(ab) <= 83 {
		goto u
	}
v:
	E = *(*int64)(unsafe.Add(a, _consts[112]))
	if E <= 0 {
		goto g
	}
	F = base.I64_extend_i32_s(s)
	G = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	if E-F <= G {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
g:
	ac = *(*int32)(unsafe.Add(a, _consts[109]))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[106]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[107]))
	o = af + ah
	*(*int32)(unsafe.Add(a, _consts[107])) = o
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(ai) < uint32(o) {
		goto x
	}
y:
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[108]))
	p = ak + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = p
	al = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(p) <= uint32(al) {
		k = j
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = p
	k = j
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[111])) = 84
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	H = *(*int64)(unsafe.Add(a, _consts[116]))
	if H == 0 {
		goto g
	}
	if H-F <= G {
		goto c
	}
	goto g
x:
	*(*int32)(unsafe.Add(a, _consts[114])) = o
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto m
}
func Fn20328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aG, e, b, aH, K, L, aI, aJ, aK, f, r, N, aL, aM, O int32
	var P, s, t, Q, R, S, T, aN, aO, aP, aQ, aR, g, aS, aT, aU int32
	var h, aV, aW, aX, aY, aZ, a0, a1, a2, a3, U, V, j, a4, u, W int32
	var X, a5, i, Y, Z, k, a6, v, w, x, aa, a7, a8, ab, l, y int32
	var ac, a9, ba, ad, ae, z, af, ag, ah, A, ai, bb, bc, aj, ak, al int32
	var am, an, ao, ap, n, bd, be, B, C, D, aq, bf, bg, ar, as, E int32
	var at, au, d, bh, av, aw, F, G, ax, ay, o, bi, p, bj, az, q int32
	var bk, aA, bl, aB, bm, bn, aC, bo, c int32
	var aD, aE, H, aF, I int64
	_, _ = aT, a2
	J = 0
	aD = 0
	aG = m.G0
	e = aG - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH | 64
	if l2 == J {
		c = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + L
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aJ != 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if r != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V == 0 {
		goto d
	}
	j = V
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(a4+K<<4)))
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W < X {
		goto v
	}
w:
	d = 0
x:
	if d == 0 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((av-48)&255) {
		goto j
	}
	aw = av
	F = f + 1
	aF = aD
z:
	I = aF*10 + base.I64_extend_i32_u(aw)&255 - 48
	if 4294967296 < uint64(I) {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 246 <= uint32((G-58)&255) {
		aw = G
		F = F + 1
		aF = I
		goto z
	}
	ax = base.I32_wrap_i64(I)
	ay = G & 255
	if ay != 0 {
		goto A
	}
	o = ax
B:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	if ay != 0 {
		goto e
	}
	if uint32(o) < 2 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bi) < uint32(ax) {
		goto e
	}
	p = 0
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if az == p {
		c = p
		goto b
	}
	q = az
C:
	if q != d {
		goto D
	}
k:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aA != 0 {
		q = aA
		goto C
	}
	c = p
b:
	m.G0 = e + 16
	return c
s:
	Fn20375(m, l0, l2, 0)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		c = L
		goto b
	}
a:
	return 0
d:
	aC = 0
	Fn20375(m, l0, l2, aC)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = aC
	goto b
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if N&223 != 67 {
		goto l
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aL&223 != 82 {
		goto l
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(K)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((O-48)&255) {
		goto m
	}
	P = O
	s = f + 1
	aE = aD
E:
	H = aE*10 + base.I64_extend_i32_u(P)&255 - 48
	if 4294967296 < uint64(H) {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 246 <= uint32((t-58)&255) {
		P = t
		s = s + 1
		aE = H
		goto E
	}
	Q = base.I32_wrap_i64(H)
	R = t & 255
	if R != 0 {
		goto F
	}
	S = Q
G:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	if R != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Q) <= uint32(T) {
		goto f
	}
	if T == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aN != 0 {
		goto o
	}
f:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	aR = aQ & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+182)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = Fn20145(m, b, aS, -1, g, g, e+12, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(aM)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == 0 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if aV&1 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aW < h {
		goto H
	}
I:
	switch h - 7 {
	case 0:
		goto J
	default:
	case 2:
		goto c
	}
	if h&255 == 6 {
		goto c
	}
	aY = Fn19995(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn20375(m, l0, l2, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 25512912
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = Fn19978(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = g
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U == 0 {
		goto d
	}
	if N != 0 {
		goto d
	}
	j = U
	goto u
o:
	Fn20375(m, l0, l2, 8849872)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
n:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aO == 0 {
		goto f
	}
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto n
F:
	S = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	goto I
J:
	Fn20074(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
p:
	c = 0
	goto b
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = W
K:
	Y = base.B2i32(uint32(i) < 2)
	Z = a5 + (i^Y)<<4
	k = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if u == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = a6
	w = u
L:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == aa {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[102]))))
	if a7 != a8 {
		goto N
	}
O:
	ab = 1
	v = v + ab
	w = w + ab
	goto L
h:
	au = i + 1
	if au != X {
		i = au
		goto K
	}
	goto w
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		goto P
	}
	ae = ad
	z = j + 1
	af = 0
Q:
	ag = (af + ae&223) * -1640531535
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah != 0 {
		ae = ah
		z = z + 1
		af = ag
		goto Q
	}
	A = ag
R:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ai != 0 {
		goto S
	}
	ak = k + 28
	al = k + 32
T:
	am = 25704900
	an = *(*int32)(unsafe.Add(a, uint32(ak)))
	if an == 0 {
		E = am
		goto i
	}
	ao = al
	ap = an
U:
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if A != bd {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = be
	C = j
V:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == aq {
		goto W
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[102]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[102]))))
	if bf != bg {
		goto q
	}
X:
	ar = 1
	B = B + ar
	C = C + ar
	goto V
N:
	if Y != i {
		goto h
	}
	l = 0
Y:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[105]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	if y == ac {
		goto Z
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[102]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[102]))))
	if a9 != ba {
		goto h
	}
aa:
	l = l + 1
	goto Y
M:
	if x != 0 {
		goto O
	}
	goto g
Z:
	if y != 0 {
		goto aa
	}
	goto g
P:
	A = 0
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bc = base.I32_rem_u_s(A, bb)
	aj = ai + bc<<3
	ak = aj
	al = aj + 4
	goto T
i:
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if at != 0 {
		d = at
		goto x
	}
	goto h
ab:
	E = am
	goto i
q:
	as = ap - 1
	if as != 0 {
		ao = n
		ap = as
		goto U
	}
	goto ab
W:
	if D != 0 {
		goto X
	}
	E = n
	goto i
y:
	Fn20375(m, l0, l2, 8418629)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto p
r:
	Fn20375(m, l0, l2, 8849872)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto p
e:
	aB = 0
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if bm == aB {
		c = aB
		goto b
	}
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto e
A:
	o = 0
	goto B
ac:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if bl != 0 {
		goto r
	}
	c = p
	goto b
D:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if bk == o {
		goto ac
	}
	goto k
	goto k
}
func Fn20428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, c, G, H, I, i, J, K, L, N, O, P, Q, R, S int32
	var T, j, U, V, W, X, Y, Z, aa, ab, ac, ad, p, ae, af, q int32
	var k, l, d, r, s, ag, ah, ai, aj, n, t, ak, u, v, o, al int32
	var am, an, w, ao, ap, g, x, aq, e, y, ar, as, at, au, z, av int32
	var A, aw, B, ax, C, ay, az, aA, aB, aC, f, aD, D, E, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var h int32
	_, _, _, _, _, _, _ = H, O, Q, Y, aa, aJ, aL
	F = m.G0
	b = F - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = Fn19978(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p < l3 {
		goto k
	}
l:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	Fn19934(m, b+56, 9296594, 7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g != 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(at) < uint32(au) {
		goto b
	}
	z = 0
p:
	Fn19934(m, b+56, g, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(B+ax))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay == C {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if az&4 != 0 {
		goto c
	}
	aA = Fn19946(m, b+56)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
s:
	if f == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 0
	E = Fn19971(m, aD, f, -1, 128, D, l0+4, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[103]))
	if aF != 0 {
		goto u
	}
v:
	aN = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[aN].(func(*base.Module, int32))(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if E != 0 {
		goto w
	}
	aU = Fn20429(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = aU
d:
	m.G0 = b + 80
	return h
a:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	if J != 0 {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[S].(func(*base.Module, int32))(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
x:
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = P - L
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = R - 1
	goto y
i:
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	if U != 0 {
		goto z
	}
A:
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[ac].(func(*base.Module, int32))(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto j
z:
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ab - 1
	goto A
k:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	q = l3
	k = l4
	l = base.B2i32(af&32 == 0)<<2 + l0 + 16
B:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto e
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	s = 514
	if r&s != s {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if ag != 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ah
C:
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	t = Fn19948(m, 8580673, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if t == 0 {
		h = 7
		goto d
	}
e:
	u = 4
	v = q - 1
	if v != 0 {
		q = v
		k = k + u
		l = l + u
		goto B
	}
	goto l
f:
	if r&1 != 0 {
		goto e
	}
	ai = Fn19937(m, d, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = ai
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19939(m, b+56, 9225690, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = Fn28022(m, g)
	a = m.M
	e = aq & 1073741823
	y = x + e
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(ar) <= uint32(y) {
		z = e
		goto p
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryCopy(m, as+x, g, e)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn19939(m, b+56, 9064210, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = aC
	goto s
t:
	h = 7
	goto d
u:
	aG = *(*int32)(unsafe.Add(a, _consts[106]))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 25704416
	aK = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aK - aH
	aL = 25704452
	aM = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aM - 1
	goto v
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = Fn19995(m, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aS = Fn19948(m, 8580673, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	h = E
	goto d
}
func Fn20585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, v, j, d, k, w, H, e, I, J, K, L, h, l, f int32
	var p, i, N, O, P, Q, R, S, T, q, x, y, z, U, V, r int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var s, n, am, o, an, ao, ap, aq, ar, A, c, B, C, t, D, g int32
	var as, u, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, E, aV int32
	var F int64
	_, _, _, _, _, _, _, _ = R, ac, ah, aq, az, aG, aN, aT
	G = m.G0
	b = G - 80
	m.G0 = b
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	if v&32 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = l1
i:
	w = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if w != 0 {
		k = w
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+24))
	e = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = v | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(I)
	F = *(*int64)(unsafe.Add(a, uint32(j)+32))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn20673(m, d, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L <= 0 {
		goto d
	}
	h = e + 17
	l = 1
	f = 0
j:
	p = *(*int32)(unsafe.Add(a, uint32(h-9)))
	i = *(*int32)(unsafe.Add(a, uint32(h-5)))
	if i == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N&3 != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+116))
	R = Fn20063(m, Q+f, i, -1, -1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < A {
		h = h + 16
		l = l + 1
		f = f + 40
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if A <= B {
		goto d
	}
	C = 0
	t = e + 8
	D = C
	g = C
k:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	at = Fn20764(m, b+44, as, b+40, b+36, b+32)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = Fn20063(m, aw+ax*80+g, ay, -1, -1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if aC != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aG = Fn20063(m, aD+aE*120+g, aF, -1, -1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aN = Fn20063(m, aK+aL*160+g, aM, -1, -1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if aQ != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	aT = Fn20063(m, aR+aS*40+g, at, -1, -1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	E = D + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if E < aV {
		t = t + 16
		D = E
		g = g + 40
		goto k
	}
d:
	m.G0 = b + 80
	return
a:
	return
f:
	if F&68 == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T != 168 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	x = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	if 0 <= x {
		z = x
		goto h
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(q)+32)))
	if 0 <= y {
		z = y
		goto h
	}
	r = 8890828
l:
	if F&4 != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+116))
	ah = Fn20063(m, ag+f, r, -1, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
g:
	if i == 0 {
		goto n
	}
	al = Fn28022(m, i)
	a = m.M
	s = al + 1
	n = Fn19943(m, j, base.I64_extend_i32_u(s))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	if s == 0 {
		o = n
		goto e
	}
	base.MemoryCopy(m, n, i, s)
	o = n
e:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aq = Fn20063(m, ap+f, o, -1, 14054)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U+z*12)))
	r = V
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	X = Fn20114(m, j, 8562526, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+116))
	ac = Fn20063(m, ab+f, X, -1, 14054)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aj = Fn20114(m, j, 8951049, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = aj
	goto e
o:
	o = 0
	goto e
}
func Fn21471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, S, f, T, s, t, u, g, U, V, c, v, W, w, X, Y int32
	var Z, aa, x, y, z, ab, A, ac, i, ad, ae, af, B, ag, ah, ai int32
	var aj, ak, j, C, D, E, F, b, al, G, am, an, ao, h, H, d int32
	var o, ap, aq, I, ar, as, at, au, p, av, aw, ax, ay, az, J, aA int32
	var k, aB, aC, aD, aE, l, K, L, aF, N, aG, aH, aI, aJ, aK, e int32
	var O, n, q, P, aL, Q, aM, aN, R, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0 int64
	r = 0
	S = m.G0
	f = S - 32
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(r)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T == r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != 0 {
		u = s
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t != 0 {
		u = t
		goto j
	}
	c = l1
k:
	if l3 != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if v == 0 {
		goto l
	}
	if c == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if W&8 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if w != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
	if Z <= 0 {
		goto b
	}
r:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = aY
	Fn21522(m, c, 8520380, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	return
p:
	c = l1
	goto k
j:
	g = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if l1 != g {
		goto s
	}
t:
	c = g
	goto k
s:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(g)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(g)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(g)+968)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(g)+920)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(g)+944)) = aX
	U = *(*int32)(unsafe.Add(a, uint32(g)+1029))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(g)+1029)) = U&-1073741825 | V&1073741824
	goto t
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	y = (l3 | x) & 1
	if y != 0 {
		goto u
	}
	z = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = z | x&-524289
	if y != 0 {
		goto w
	}
	A = f + 31
	ac = m.G0
	i = ac - 16
	m.G0 = i
	Fn21711(m, c, l2, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn21460(m, c, l2, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if af&8 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if B != 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, _consts[118]))
	if ai <= 0 {
		goto d
	}
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	Fn21522(m, c, 8952329, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+444))
	if C == 0 {
		goto g
	}
	D = C - 1
	*(*int32)(unsafe.Add(a, uint32(j)+444)) = D
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.G0 = i + 16
z:
	if l1 == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 0 {
		goto B
	}
	F = 0
C:
	b = F
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	if b != 0 {
		goto E
	}
	G = 1
F:
	if G != 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = m.G0
	h = ao - 48
	m.G0 = h
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(H)+144))
	o = *(*int32)(unsafe.Add(a, uint32(H)+452))
	if o == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(an+ap) < uint32(o) {
		goto h
	}
	if d == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aq&8 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if I != 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	if at <= 0 {
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = o
	Fn21522(m, d, 8427962, h+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn21636(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+144))
	Fn21461(m, ay, av, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if aA == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(J)+144))
	Fn21711(m, k, l2, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = Fn21733(m, aC, k, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if K == 0 {
		goto i
	}
	L = K - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = L
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	if aD == 0 {
		goto m
	}
	if d == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aF&8 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if N != 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, _consts[118]))
	if aI <= 0 {
		goto f
	}
K:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ
	Fn21522(m, d, 8886838, h+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	Fn21461(m, d, l2, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = h + 48
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if X <= 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < Y {
		goto r
	}
	goto b
a:
	return
u:
	z = 524288
	goto v
w:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(ab)
	goto z
x:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ag <= 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < ah {
		goto y
	}
	goto d
A:
	b = 0
	goto D
B:
	F = E + 340
	goto C
E:
	G = al
	goto F
G:
	Fn21461(m, c, l2, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
H:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ar <= 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < as {
		goto I
	}
	goto e
m:
	e = l2 + 84
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = n + 12
	if n != 0 {
		goto M
	}
	P = b
N:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	if n != 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	if d == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aN&8 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if R != 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[118]))
	if aQ <= 0 {
		goto c
	}
Q:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(h))) = a0
	Fn21522(m, d, 8641598, h)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
J:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aG <= 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < aH {
		goto K
	}
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto n
M:
	P = q
	goto N
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto o
O:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	goto o
P:
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aO <= 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < aP {
		goto Q
	}
	goto c
	goto c
}
func Fn21642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, p, O, P, Q, R, S, T, q, U, V, W, X, r, s int32
	var Y, Z, e, aa, ab, b, ac, ad, ae, af, ag, i, ah, ai, t, j int32
	var aj, c, ak, u, v, k, al, w, d, x, g, am, l, y, an, ao int32
	var z, A, ap, B, aq, ar, as, at, C, au, D, av, aw, ax, ay, E int32
	var az, F, G, aA, aB, aC, H, aD, I, aE, aF, f, aG, n, aH int32
	var aI, h, o, J, K int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto h
	}
	p = 43
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch O {
	case 0:
		goto d
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
		f = p
	}
e:
	Fn21638(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = f
f:
	aH = m.G0
	m.G0 = aH + 32
	return n
h:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn21936(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = 43
	goto e
b:
	f = 27
	goto e
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if x != 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ap
	B = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ar = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	if B != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aw = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[aw].(func(*base.Module, int32))(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	if D != 0 {
		goto r
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	G = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aB = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[aB].(func(*base.Module, int32))(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = H
	if F == H {
		n = G
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[120]))
	I = m.T0[aD].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = I
	if I != 0 {
		n = G
		goto f
	}
	goto b
c:
	if d != 0 {
		f = d
		goto e
	}
	goto d
l:
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[ab].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	o = 3255307777713450285
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	ad = Fn21835(m, l0, b+36, 23)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto s
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	i = Fn21645(m, l1, b, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if t == 0 {
		d = i
		goto c
	}
	j = t
t:
	aj = *(*int32)(unsafe.Add(a, _consts[121]))
	c = m.T0[aj].(func(*base.Module, int32) int32)(m, 368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(368))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto u
	}
	v = b
v:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	k = Fn21642(m, l0, c, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w != 0 {
		j = w
		goto t
	}
	d = k
	goto c
k:
	if l1 == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if s != 0 {
		goto x
	}
y:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+92)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa & -5
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l1
	if r == e {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
j:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	q = Fn21644(m, l1, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if q != 26 {
		d = q
		goto c
	}
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	R = Fn21643(m, l1, P, Q)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		d = R
		goto c
	}
a:
	return 0
w:
	f = p
	goto e
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.T0[s].(func(*base.Module, int32))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto y
s:
	af = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	v = u
	goto v
n:
	g = Fn21935(m, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if l1 == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l&1 != 0 {
		goto z
	}
	A = l
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A | 1
	goto o
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g != y {
		goto B
	}
	z = l
C:
	A = z & -2
	goto A
B:
	Fn21936(m, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = ao
	goto C
p:
	at = *(*int32)(unsafe.Add(a, _consts[120]))
	C = m.T0[at].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = C
	if C == 0 {
		goto b
	}
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, _consts[120]))
	E = m.T0[ay].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = E
	if E == 0 {
		goto b
	}
	goto g
	goto g
}
func Fn22045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, b, U, r, V, s, W, X, Y, t, Z, u, l, aa, ab int32
	var ac, v, ad, w, ae, af, x, ag, ah, y, n, ai, z, A, B, k int32
	var f, C, aj, ak, al, g, D, am, E, F, an, G, H, I, o, J int32
	var ao, d, ap, K, p, L, h, aq, ar, N, as, O, at, P, au, av int32
	var aw, ax, e, ay, az, aA, aB, aC, aD, aE, Q, R, aF, i int32
	var q, S, aG, aH, aI, T int64
	j = m.G0
	c = j + -64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = Fn21760(m, l1)
	a = m.M
	q = Fn21448(m, l1, U)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	if l1 == r {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if V&8 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if s != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y <= 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if uint32(t) <= 7 {
		goto k
	}
	u = 9139163
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	if aa&1 != 0 {
		goto m
	}
	v = 8439155
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	Fn21519(m, l1, l0, 8430787, j+-16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+22)))
	if ae&1 != 0 {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if x&3 == 0 {
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = m.G0
	y = 16
	n = ah - y
	m.G0 = n
	ai = Fn22176(m, 1, ag, n+12)
	a = m.M
	m.G0 = n + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if 0 < ai {
		goto r
	}
	B = z
s:
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = B & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	al = m.G0
	g = al - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	D = b + 24
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	if q < 0 {
		goto t
	}
	if C&3 == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if am&1 == 0 {
		goto f
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	G = 1
	H = int32(uint32(an&2) >> (uint(G) % 32))
	I = g + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	o = Fn28022(m, F)
	a = m.M
	J = o + G
	if 108 < uint32(J) {
		h = 100
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[122]))
	d = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, 1, 144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if d == 0 {
		h = 27
		goto g
	}
	K = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 25769803779
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o + K
	if H != 0 {
		goto u
	}
	p = J
v:
	if p != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	h = 0
g:
	if h != 0 {
		goto y
	}
	N = Fn22054(m, l1, 0, g+12, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	if N != 0 {
		goto z
	}
	O = 27
A:
	e = O
c:
	m.G0 = g + 16
	if e == 0 {
		i = k
		goto d
	}
	if e == 28 {
		goto B
	}
	if e == 81 {
		i = k
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ay&3 != 0 {
		goto C
	}
D:
	i = e
d:
	m.G0 = c - -64
	return i
i:
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if W <= 0 {
		goto b
	}
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[123])))
	u = Z
	goto l
m:
	v = 8484183
	goto n
a:
	return 0
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Q = l1 + 1056
	Fn22200(m, Q)
	a = m.M
	switch int32(1) {
	case 0:
		R = 1320
		goto h
	case 1:
		goto E
	default:
		T = 0
	}
F:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	Fn21514(m, l1, 8532070, j+-32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = 28
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn21514(m, l1, 8422303, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = 2
	goto d
o:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(af)
	goto q
r:
	A = z | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(A)
	B = A
	goto s
t:
	e = 28
	goto c
f:
	if q == 0 {
		goto G
	}
	S = q
H:
	if l1 == 0 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if P != 0 {
		goto I
	}
J:
	Fn21517(m, l1, 8900899, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = Fn22075(m, l1, C, f, aj, int32(uint32(ak&4)>>2), S, 1, D, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto c
u:
	p = o
	goto v
w:
	if H != 0 {
		goto K
	}
	L = 34
L:
	base.MemoryCopy(m, d+L, F, p)
	goto x
K:
	L = 35
	goto L
y:
	if h != 100 {
		e = h
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	Fn21514(m, l1, 9266475, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 6
	goto c
z:
	O = 0
	goto A
G:
	S = 300000
	goto H
I:
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if au <= 0 {
		goto e
	}
	goto J
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	Fn21514(m, l1, 8573807, j+-48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
h:
	aG = Fn22202(m, Q, l1+1072)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l1+R)))
	aI = base.I64_div_s(aG-aH, int64(1000))
	T = aI
	goto F
E:
	R = 1328
	goto h
}
func Fn22664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, N, aL, O, aM, P, aN, w, Q, R, S, T, U, V, W, X int32
	var Y, d, g, Z, aa, ab, ac, ad, ae, h, i, j, k, l, n, x int32
	var y, af, o, z, aO, e, ag, aP, p, A, aQ, aR, ah, aS, aT, B int32
	var q, b, aU, aV, r, aW, C, f, D, aX, c, s, aY, t, aZ, a0 int32
	var a1, E, F, a2, a3, a4, G, H, a5, a6, a7, a8, a9, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, ba int32
	var aA, aB, bb, bc, aC, bd, aD, I, aE, J, aF, be, u, aG, bf, aH int32
	var bg, aI, aJ, bh, aK, bi, bj, K, L, bk, bl, bm, bn int32
	v = 2
	N = l2 << (uint(v) % 32)
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N+aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aM+N)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 3
	Q = aN + l2<<(uint(w)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	U = *(*int32)(unsafe.Add(a, uint32(T&w<<(uint(v)%32))+uint32(_consts[124])))
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32((T+V)&w<<(uint(v)%32))+uint32(_consts[124])))
	X = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = int32(uint32(ad) >> (uint(V) % 32))
	if ae != 0 {
		h = R
		i = S
		j = Y
		k = U
		l = W
		n = X
		x = O
		y = P
		af = ae
		for {
			o = 255
			z = k & o
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
			e = 2
			ag = aO << (uint(e) % 32)
			aP = *(*int32)(unsafe.Add(a, uint32(ab+ag)))
			p = d + aP
			A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+(p+A)))))
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
			ah = aR << (uint(e) % 32)
			aS = *(*int32)(unsafe.Add(a, uint32(aa+ah)))
			aT = *(*int32)(unsafe.Add(a, uint32(ag+Z)))
			B = 16
			q = d + (aS+aT)>>(uint(B)%32)
			b = 1
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+A+int32(uint32(z)>>(uint(b)%32))))))
			aV = *(*int32)(unsafe.Add(a, uint32(ah+ac)))
			r = d + aV
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(r+A+z))))
			C = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
			f = 8
			D = int32(uint32(k)>>(uint(f)%32)) & o
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(q+C+int32(uint32(D)>>(uint(b)%32))))))
			c = 3
			s = 2016
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(C+r+D))))
			t = 63488
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+C+D))))
			a0 = aX<<(uint(c)%32)&s | aY<<(uint(f)%32)&t | int32(uint32(aZ)>>(uint(c)%32))
			*(*uint16)(unsafe.Add(a, uint32(j+e))) = uint16(a0)
			a1 = aU<<(uint(c)%32)&s | aW<<(uint(f)%32)&t | int32(uint32(aQ)>>(uint(c)%32))
			*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a1)
			E = l & o
			F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+(p+F)))))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+F+int32(uint32(E)>>(uint(b)%32))))))
			a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+r+E))))
			G = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
			H = int32(uint32(l)>>(uint(f)%32)) & o
			a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+G+int32(uint32(H)>>(uint(b)%32))))))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G+r+H))))
			a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+G+H))))
			a8 = a5<<(uint(c)%32)&s | a6<<(uint(f)%32)&t | int32(uint32(a7)>>(uint(c)%32))
			*(*uint16)(unsafe.Add(a, uint32(n+e))) = uint16(a8)
			a9 = a3<<(uint(c)%32)&s | a4<<(uint(f)%32)&t | int32(uint32(a2)>>(uint(c)%32))
			*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a9)
			ai = h + e
			aj = 4
			ak = j + aj
			al = i + e
			am = n + aj
			an = base.I32_rotl(l, B)
			ao = base.I32_rotl(k, B)
			ap = x + b
			aq = y + b
			ar = af - b
			if ar != 0 {
				h = ai
				i = al
				j = ak
				k = ao
				l = an
				n = am
				x = ap
				y = aq
				af = ar
				continue
			}
			break
			break
		}
		as = ai
		at = al
		au = ak
		av = ao
		aw = an
		ax = am
		ay = ap
		az = aq
	} else {
		as = R
		at = S
		au = Y
		av = U
		aw = W
		ax = X
		ay = O
		az = P
	}
	if ad&1 != 0 {
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
		aA = 2
		aB = ba << (uint(aA) % 32)
		bb = *(*int32)(unsafe.Add(a, uint32(aa+aB)))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
		aC = bc << (uint(aA) % 32)
		bd = *(*int32)(unsafe.Add(a, uint32(Z+aC)))
		aD = d + (bb+bd)>>16
		I = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
		aE = 255
		J = av & aE
		aF = 1
		be = int32(*(*uint8)(unsafe.Add(a, uint32(aD+I+int32(uint32(J)>>(uint(aF)%32))))))
		u = 3
		aG = 2016
		bf = *(*int32)(unsafe.Add(a, uint32(aB+ac)))
		aH = d + bf
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(aH+I+J))))
		aI = 8
		aJ = 63488
		bh = *(*int32)(unsafe.Add(a, uint32(aC+ab)))
		aK = d + bh
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(aK+I+J))))
		bj = be<<(uint(u)%32)&aG | bg<<(uint(aI)%32)&aJ | int32(uint32(bi)>>(uint(u)%32))
		*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(bj)
		K = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		L = aw & aE
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(aD+K+int32(uint32(L)>>(uint(aF)%32))))))
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(aH+K+L))))
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(K+aK+L))))
		bn = bk<<(uint(u)%32)&aG | bl<<(uint(aI)%32)&aJ | int32(uint32(bm)>>(uint(u)%32))
		*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bn)
	} else {
	}
	return
}
func Fn23220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, d, aj, a4, b, A, ak, al, B, am, C, an, ao, D, ap, E int32
	var aq, F, G, ar, H, as, at, f, g, i, o, a5, I, r, s, J int32
	var au, K, av, aw, L, t, u, N, ax, ay, az, O, v, P, aA, Q int32
	var aB, aC, R, h, j, S, aD, aE, a6, p, a7, a8, aF, a9, ba, bb int32
	var bc, aG, bd, aH, be, bf, bg, aI, bh, bi, bj, bk, aJ, bl, bm, bn int32
	var bo, bp, bq, aK, c, br, bs, bt, bu, l, aL, aM, aN, aO, w, aP int32
	var T, U, aQ, V, bv, bw, aR, W, aS, X, Y, aT, bx, Z, aa, ab int32
	var x, ac, by, bz, aU, aV, ad, ae, af, ag, aW, ah, aX, bA, aY, bB int32
	var bC, aZ, q, bD, bE, bF, bG, e, k, bH, y, bI, bJ, bK, bL, bM int32
	var n, z, a0, bN, bO, bP, a1, ai, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var a2, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	_, _, _, _, _ = bS, bV, bY, b0, b2
	a3 = m.G0
	d = a3 - 176
	m.G0 = d
	aj = d + 168
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	A = 24
	if (b^l1)&3 != 0 {
		goto n
	}
	if l1&3 == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ak)
	if ak == 0 {
		goto p
	}
	al = 1
	B = b + al
	am = 23
	C = l1 + al
	if C&3 == 0 {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(an)
	if an == 0 {
		h = am
		j = B
		goto c
	}
	ao = 2
	D = b + ao
	ap = 22
	E = l1 + ao
	if E&3 == 0 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aq)
	if aq == 0 {
		h = ap
		j = D
		goto c
	}
	F = 3
	G = b + F
	ar = 21
	H = l1 + F
	if H&F == 0 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(as)
	if as == 0 {
		h = ar
		j = G
		goto c
	}
	at = 4
	f = 20
	g = b + at
	i = l1 + at
	o = 1
d:
	if o == 0 {
		R = g
		goto i
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a5 == 0 {
		goto t
	}
	if uint32(f) < 4 {
		t = f
		u = g
		N = i
		goto j
	}
	I = f
	r = g
	s = i
u:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	au = -2139062144
	if (16843008-J|J)&au != au {
		ax = I
		ay = r
		az = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	K = 4
	av = r + K
	aw = s + K
	L = I - K
	if 3 < uint32(L) {
		I = L
		r = av
		s = aw
		goto u
	}
	t = L
	u = av
	N = aw
j:
	if t == 0 {
		R = u
		goto i
	}
	ax = t
	ay = u
	az = N
v:
	O = ax
	v = ay
	P = az
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aA)
	if aA == 0 {
		goto x
	}
	Q = 1
	aB = v + Q
	aC = O - Q
	if aC != 0 {
		O = aC
		v = aB
		P = P + Q
		goto w
	}
	R = aB
i:
	h = 0
	j = R
c:
	if h != 0 {
		goto y
	}
z:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	aD = 45
	aE = Fn28014(m, b, aD)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if a6 == aD {
		goto A
	}
	p = S
B:
	if p != 0 {
		goto C
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 6386277 {
		c = 0
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb|(bc^1918985593) == 0 {
		goto E
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	if b4 == 32199698154616177 {
		goto F
	}
	aG = 4
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = b + aG
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if bd^1953394541|(be^104) == 0 {
		goto G
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf|(bg^1801807223) == 0 {
		c = aG
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if b5^8020179002706978167|(b6^6845550) == 0 {
		goto H
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	if b7 == 34165556108420471 {
		goto I
	}
	aI = 8
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	b9 = int64(*(*uint16)(unsafe.Add(a, uint32(b+aI))))
	if b8^7018113890281677156|(b9^114) == 0 {
		goto J
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)))
	cb = *(*int64)(unsafe.Add(a, uint32(b+7)))
	if ca^5726715485104727415|(cb^29401415240476239) == 0 {
		c = aI
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh == 7954788 {
		goto K
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	cd = int64(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if cc^8028073590768886116|(cd^100) == 0 {
		goto L
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if bi|(bj^1920298856) == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = b + 3
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bk^1970170221|(bl^6648949) == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bm^1868785011|(bn^6581871) == 0 {
		goto O
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if bo == 42 {
		goto P
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp|(bq^1701736314) != 0 {
		goto Q
	}
	aK = 15
R:
	c = aK
a:
	m.G0 = b + 32
	if c == 16 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+44))
	m.T0[bs].(func(*base.Module, int32, int32, int32))(m, d+144, l2, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bu {
		goto g
	}
	l = d + 144
	aL = 8688425
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aT <= 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = aT
	ab = aM
U:
	x = int32(uint32(aa+ab) >> 1)
	ac = *(*int32)(unsafe.Add(a, uint32(bx+x<<2)))
	if 0 <= ac {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aU = bz + ac&2147483647
W:
	aV = Fn28015(m, aL, aU)
	a = m.M
	if aV < 0 {
		goto X
	}
	if aV == 0 {
		af = x
		ag = Z
		goto k
	}
	ad = aa
	ae = x + 1
Y:
	if ae < ad {
		aa = ad
		ab = ae
		goto U
	}
	q = 0
e:
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+16, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bF
	e = d + 80
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	y = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if y == 0 {
		goto Z
	}
	if k < -1 {
		goto h
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto h
	}
	if k == -1 {
		goto aa
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(y+k<<1))))
	if bJ != 0 {
		goto h
	}
	n = k
	z = 8
l:
	if n <= 1023 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	a0 = z | -32
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 1
m:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bO {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	ai = Fn26707(m, d+16, bP+c*192+a1<<6+1080)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if 32 <= uint32(bR) {
		goto ad
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bV = Fn26714(m, ai)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if uint32(bU) < 32 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = bX + c*192 + a1<<6 + 1080
	bY = Fn26720(m, a2, e)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = Fn26747(m, a2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
f:
	b2 = Fn26714(m, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
g:
	m.G0 = d + 176
	return
n:
	t = A
	u = b
	N = l1
	goto j
o:
	f = A
	g = b
	i = l1
	o = 1
	goto d
p:
	h = A
	j = b
	goto c
q:
	f = am
	g = B
	i = C
	o = 1
	goto d
r:
	f = ap
	g = D
	i = E
	o = 1
	goto d
s:
	f = ar
	g = G
	i = H
	o = 1
	goto d
t:
	h = f
	j = g
	goto c
x:
	h = O
	j = v
	goto c
y:
	base.MemoryFill(m, j, int32(0), h)
	goto z
A:
	p = aE
	goto B
C:
	a7 = Fn28015(m, 8423043, p)
	a = m.M
	if a7 != 0 {
		goto ae
	}
	aF = 2
af:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF
ag:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a9)
	goto D
ae:
	a8 = Fn28015(m, 8448439, p)
	a = m.M
	if a8 != 0 {
		goto ag
	}
	aF = 1
	goto af
E:
	c = 1
	goto a
F:
	c = 2
	goto a
G:
	c = 3
	goto a
H:
	c = 5
	goto a
I:
	c = 6
	goto a
J:
	c = 7
	goto a
K:
	c = 9
	goto a
L:
	c = 10
	goto a
M:
	c = 11
	goto a
N:
	c = 12
	goto a
O:
	c = 13
	goto a
P:
	c = 14
	goto a
Q:
	aK = 16
	goto R
b:
	return
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aW != 0 {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+af<<2)))
	aZ = bC
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aZ
	q = 1
	goto e
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aO <= 0 {
		goto aj
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	T = aO
	U = aM
ak:
	aQ = T + U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aN+aQ&-2))))
	if V < aP {
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = bw + V + (0 - aP)
am:
	W = int32(uint32(aQ) >> 1)
	aS = Fn28015(m, aL, aR)
	a = m.M
	if aS < 0 {
		goto an
	}
	if aS == 0 {
		af = W
		ag = w
		goto k
	}
	X = T
	Y = W + 1
ao:
	if Y < X {
		T = X
		U = Y
		goto ak
	}
	q = 0
	goto e
aj:
	q = 0
	goto e
al:
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = bv + V
	goto am
an:
	X = W
	Y = U
	goto ao
T:
	q = 0
	goto e
V:
	by = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aU = by + ac
	goto W
X:
	ad = x
	ae = ab
	goto Y
ah:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aW+af<<1))))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if aX <= ah {
		goto ap
	}
	aY = ah
aq:
	aZ = aY | 1610612736
	goto ai
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	aY = bA + (ah - aX)
	goto aq
Z:
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bI)
	goto m
aa:
	if k != -1 {
		n = k
		z = 8
		goto l
	}
	bL = Fn26959(m, y)
	a = m.M
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = bL
	z = bM
	goto l
h:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
ab:
	a0 = z&31 | n<<5
	goto ac
ad:
	bS = Fn26714(m, ai)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn23471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, d, b, L, e, c, N, r, s, t, O, h, u, P, Q, R int32
	var S, T, g, U, v, V, W, X, i, Y, w, Z, x, y, aa, ab int32
	var ac, ad, ae, j, af, z, A, B, k, ag, ah, ai, f, aj, C, ak int32
	var al, l, n, am, an, D, ao, E, F, G, ap, aq, ar, as, at, o int32
	var au, H, I, J, p, av, aw, ax, ay, q, az, aA, aB, aC, aD, aE int32
	var aF int32
	_, _, _ = O, aC, aE
	K = m.G0
	d = K - 32
	m.G0 = d
	b = d + 20
	L = m.G0
	e = L - 16
	m.G0 = e
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	f = Fn23472(m, e+4, l1, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == I {
		goto b
	}
	p = J
h:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.T0[aw].(func(*base.Module, int32))(m, p)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 24309368
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ay {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, q, d+12, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aE = Fn23457(m, d+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = d + 32
	return
f:
	i = Fn23472(m, e+8, l1, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == A {
		goto b
	}
	k = B
k:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.T0[ah].(func(*base.Module, int32))(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	S = Fn23472(m, e+12, l1, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn23285(m, g+4, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	c = Fn25472(m, 284)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897712
	O = Fn23272(m, c+4)
	a = m.M
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23904620
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
m:
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= 0 {
		goto o
	}
	t = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	goto b
o:
	s = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	t = s
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(Z)+140))
	y = l1 - -64
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, x, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn23473(m, i, ac, y, 1, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn23285(m, j+4, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if !(0 < z) {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	k = j
	goto k
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn23473(m, f, ak+4, l1 - -64, 1, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 4 <= l2 {
		goto q
	}
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+140))
	F = l2 - 1
	G = l1 + F<<6
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, E, G)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn23473(m, f, ar, G, F, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn23285(m, o+4, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904484
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto b
q:
	l = l1 + 128
	n = 3
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn23473(m, f, am+72, l, n-1, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = n + 1
	if l2 != D {
		l = l - -64
		n = D
		goto t
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	p = o
	goto h
i:
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	goto c
}
func Fn23583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, aF, l, aG, aH, Y, x, Z, aI, y, aJ, cm, aK, aa, ab int32
	var d, aL, z, aM, cn, aN, co, A, cp, cq, aO, aP, aQ, aR, aS, cr int32
	var ac, aT, aU, aV, aW, aX, aY, aZ, a0, n, a1, a2, cs, ct, a3, ad int32
	var a4, B, a5, ae, a6, cu, a7, a8, a9, ba, bb, bc, af, o, ag, C int32
	var bd, cv, be, bf, D, cw, bg, bh, cx, bi, E, cy, bj, cz, bk, F int32
	var ah, ai, bl, G, aj, H, bm, ak, I, cA, bn, bo, cB, h, bp, bq int32
	var cC, cD, br, al, bs, J, bt, am, bu, cE, bv, bw, bx, by, bz, bA int32
	var an, p, ao, K, bB, cF, bC, bD, L, cG, bE, bF, cH, bG, N, O int32
	var P, bH, i, q, cI, ap, aq, ar, j, as, at, bI, au, cJ, r, cK int32
	var s, bJ, t, bK, bL, Q, k, u, av, c, bM, aw, bN, R, bO, cL int32
	var bP, ax, ay, e, bQ, S, bR, cM, bS, cN, T, cO, cP, bT, bU, bV int32
	var cQ, bW, bX, v, az, aA, U, bY, bZ, w, V, b0, b1, b2, b3, cR int32
	var cS, b4, b5, cT, cU, b6, aB, b7, b8, aC, b9, ca, cb, cc, cd, ce int32
	var cV, cW, cf, cg, aD, W, cX, ch, aE, X, cY, ci, cj, cZ, f int32
	var c0, ck, c1, cl int64
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	aF = g + b
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	aH = l + aG
	if aF < aH {
		f = 0
		goto a
	}
	if g <= l {
		goto l
	}
	Y = g - l
	x = Y + b
	if 128 < x {
		goto m
	}
	if b <= 0 {
		goto e
	}
	if b&3 != 0 {
		goto n
	}
	aa = b
o:
	if uint32(b) < 4 {
		goto e
	}
	ab = 2
	d = aa<<(uint(ab)%32) + l0 - 12
	aL = aa + 4
p:
	z = d + (g<<(uint(ab)%32) - l<<(uint(ab)%32))
	aM = 12
	cn = *(*int32)(unsafe.Add(a, uint32(d+aM)))
	*(*int32)(unsafe.Add(a, uint32(z+aM))) = cn
	aN = 8
	co = *(*int32)(unsafe.Add(a, uint32(d+aN)))
	*(*int32)(unsafe.Add(a, uint32(z+aN))) = co
	A = 4
	cp = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	aO = aL - A
	if A < aO {
		d = d - 16
		aL = aO
		goto p
	}
e:
	aP = Y << 2
	if aP != 0 {
		goto q
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	aQ = g - Y
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aQ)
	aR = base.I32_extend16_s(x)
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	ac = aR
	aT = x
	aU = aS
	aV = base.I32_extend16_s(aQ) + aR
	aW = aS + cr
s:
	aX = 0
	if aW < aV {
		goto t
	}
	bk = ac
	F = aT
	ah = aX
	ai = aU
u:
	bl = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1+ai<<(uint(bl)%32))))
	aj = l0 + bk<<(uint(bl)%32)
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai == 1 {
		goto v
	}
	h = base.I32_div_u_s(H, G+1)
	if h <= 2 {
		goto w
	}
	cC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	br = cC - cD
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if al <= 0 {
		goto x
	}
	bs = 4
	J = l0 + br<<2 + bs
	bt = 0
	am = l1 + bs
	bu = al
y:
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	cl = base.I64_extend_i32_u(bt) + c1*base.I64_extend_i32_u(h)
	bv = 268435455
	bw = cE - base.I32_wrap_i64(cl)&bv
	*(*int32)(unsafe.Add(a, uint32(J))) = bw & bv
	bx = base.I32_wrap_i64(int64(uint64(cl)>>28)) + int32(uint32(bw)>>31)
	by = 4
	bz = bu - 1
	if bz != 0 {
		J = J + by
		bt = bx
		am = am + by
		bu = bz
		goto y
	}
	bA = bx
z:
	an = br + al
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if an < p {
		goto A
	}
B:
	if 0 < p {
		goto C
	}
	if p != 0 {
		goto b
	}
D:
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cH)
b:
	bG = h + ah
	if uint32(H) < uint32((h+1)*G) {
		f = bG
		goto a
	}
	N = aj
	O = bG
E:
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	i = P + bH
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	ap = q + cI
	if i < ap {
		Q = N
		goto d
	}
	if ap < i {
		f = O
		goto a
	}
	if q < P {
		goto F
	}
	aq = P
G:
	if i <= aq {
		Q = N
		goto d
	}
	ar = 2
	j = i
	as = l0 + (i<<(uint(ar)%32) - q<<(uint(ar)%32))
	at = l1 + bH<<(uint(ar)%32)
	bI = N
H:
	au = 0
	if j <= P {
		r = au
		goto f
	}
	if i < j {
		r = 0
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	r = cJ
f:
	if j <= q {
		s = au
		goto g
	}
	if ap < j {
		s = au
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(as)))
	s = cK
g:
	if uint32(s) < uint32(r) {
		goto I
	}
	bJ = bI
J:
	if uint32(r) < uint32(s) {
		goto K
	}
	t = bJ
L:
	if s == r {
		goto M
	}
	if 0 < t {
		f = O
		goto a
	}
	Q = t
d:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if u < k {
		goto N
	}
	bW = u
	bX = k
O:
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if v <= 0 {
		goto h
	}
	az = base.I32_extend16_s(bX)
	aA = base.I32_extend16_s(bW)
	U = 0
	if v != 1 {
		goto P
	}
	b9 = U
	ca = U
Q:
	cb = 2
	cc = ca << (uint(cb) % 32)
	cd = 4
	ce = cc + (l0 + (aA-az)<<(uint(cb)%32) + cd)
	cV = *(*int32)(unsafe.Add(a, uint32(ce)))
	cW = *(*int32)(unsafe.Add(a, uint32(l1+cd+cc)))
	cf = cV - (b9 + cW)
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf & 268435455
	cg = cf
R:
	if 0 <= cg {
		goto h
	}
	aD = 2
	W = aA<<(uint(aD)%32) + v<<(uint(aD)%32) - az<<(uint(aD)%32) + l0 + 4
S:
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	ch = cX - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch & 268435455
	if ch < 0 {
		W = W + 4
		goto S
	}
h:
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < aE {
		goto T
	}
	if aE != 0 {
		goto i
	}
j:
	cZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cZ)
i:
	N = Q
	O = O + 1
	goto E
a:
	return f & 65535
m:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = b
	aT = b
	aU = aG
	aV = aF
	aW = aH
	goto s
n:
	Z = 2
	aI = b & 3
	y = l0 + b<<(uint(Z)%32)
	aJ = aI
U:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y+(g<<(uint(Z)%32)-l<<(uint(Z)%32))))) = cm
	aK = aJ - 1
	if aK != 0 {
		y = y - 4
		aJ = aK
		goto U
	}
	aa = b - aI
	goto o
q:
	base.MemoryFill(m, l0+4, int32(0), aP)
	goto r
t:
	aY = ac
	aZ = aX
V:
	a0 = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0+aY<<(uint(a0)%32))))
	if n <= a0 {
		goto W
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	ct = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	a3 = cs - ct
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if ad <= 0 {
		goto X
	}
	a4 = 4
	B = l0 + a3<<2 + a4
	a5 = 0
	ae = l1 + a4
	a6 = ad
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	ck = base.I64_extend_i32_u(a5) + c0*base.I64_extend_i32_u(n)
	a7 = 268435455
	a8 = cu - base.I32_wrap_i64(ck)&a7
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 & a7
	a9 = base.I32_wrap_i64(int64(uint64(ck)>>28)) + int32(uint32(a8)>>31)
	ba = 4
	bb = a6 - 1
	if bb != 0 {
		B = B + ba
		a5 = a9
		ae = ae + ba
		a6 = bb
		goto Y
	}
	bc = a9
Z:
	af = a3 + ad
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if af < o {
		goto aa
	}
ab:
	if 0 < o {
		goto ac
	}
	if o != 0 {
		goto c
	}
ad:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cx)
c:
	bi = n + aZ
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if bj+cz < E+cy {
		aY = E
		aZ = bi
		goto V
	}
	bk = E
	F = E
	ah = bi
	ai = bj
	goto u
W:
	if n <= 0 {
		goto c
	}
	a1 = n
ae:
	Fn23579(m, l0, l1)
	a = m.M
	a2 = a1 - 1
	if a2 != 0 {
		a1 = a2
		goto ae
	}
	goto c
X:
	bc = 0
	goto Z
aa:
	ag = bc
	C = af<<2 + l0 + 4
	bd = af
af:
	if ag == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	be = cv - ag
	*(*int32)(unsafe.Add(a, uint32(C))) = be & 268435455
	bf = bd + 1
	if bf < o {
		ag = int32(uint32(be) >> 31)
		C = C + 4
		bd = bf
		goto af
	}
	goto ab
ac:
	D = o
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+D&65535<<2)))
	if cw != 0 {
		goto c
	}
	bg = 1
	bh = D - bg
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bh)
	if bg < base.I32_extend16_s(D) {
		D = bh
		goto ag
	}
	goto ad
v:
	bm = base.I32_div_u_s(H, G)
	*(*int32)(unsafe.Add(a, uint32(aj))) = H - bm*G
	ak = ah + bm
	if 0 < base.I32_extend16_s(F) {
		goto ah
	}
	if F&65535 != 0 {
		f = ak
		goto a
	}
ai:
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cB)
	f = ak
	goto a
ah:
	I = F
aj:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+I&65535<<2)))
	if cA != 0 {
		f = ak
		goto a
	}
	bn = 1
	bo = I - bn
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bo)
	if bn < base.I32_extend16_s(I) {
		I = bo
		goto aj
	}
	goto ai
w:
	if h <= 0 {
		goto b
	}
	bp = h
ak:
	Fn23579(m, l0, l1)
	a = m.M
	bq = bp - 1
	if bq != 0 {
		bp = bq
		goto ak
	}
	goto b
x:
	bA = 0
	goto z
A:
	ao = bA
	K = an<<2 + l0 + 4
	bB = an
al:
	if ao == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = cF - ao
	*(*int32)(unsafe.Add(a, uint32(K))) = bC & 268435455
	bD = bB + 1
	if bD < p {
		ao = int32(uint32(bC) >> 31)
		K = K + 4
		bB = bD
		goto al
	}
	goto B
C:
	L = p
am:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+L&65535<<2)))
	if cG != 0 {
		goto b
	}
	bE = 1
	bF = L - bE
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bF)
	if bE < base.I32_extend16_s(L) {
		L = bF
		goto am
	}
	goto D
F:
	aq = q
	goto G
I:
	bJ = 1
	goto J
K:
	t = -1
	goto L
M:
	bK = 4
	bL = j - 1
	if bL <= aq {
		Q = t
		goto d
	}
	j = bL
	as = as - bK
	at = at - bK
	bI = t
	goto H
an:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	av = k - u
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	bM = av + c
	if 128 < bM {
		goto an
	}
	if c <= 0 {
		goto k
	}
	if c&3 == 0 {
		goto ao
	}
	aw = 2
	bN = c & 3
	R = l0 + c<<(uint(aw)%32)
	bO = bN
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R+(k<<(uint(aw)%32)-u<<(uint(aw)%32))))) = cL
	bP = bO - 1
	if bP != 0 {
		R = R - 4
		bO = bP
		goto ap
	}
	ax = c - bN
aq:
	if uint32(c) < 4 {
		goto k
	}
	ay = 2
	e = ax<<(uint(ay)%32) + l0 - 12
	bQ = ax + 4
ar:
	S = e + (k<<(uint(ay)%32) - u<<(uint(ay)%32))
	bR = 12
	cM = *(*int32)(unsafe.Add(a, uint32(e+bR)))
	*(*int32)(unsafe.Add(a, uint32(S+bR))) = cM
	bS = 8
	cN = *(*int32)(unsafe.Add(a, uint32(e+bS)))
	*(*int32)(unsafe.Add(a, uint32(S+bS))) = cN
	T = 4
	cO = *(*int32)(unsafe.Add(a, uint32(e+T)))
	*(*int32)(unsafe.Add(a, uint32(S+T))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cP
	bT = bQ - T
	if T < bT {
		e = e - 16
		bQ = bT
		goto ar
	}
k:
	bU = av << 2
	if bU != 0 {
		goto as
	}
at:
	bV = k - av
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bV)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bM)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	bW = cQ
	bX = bV
	goto O
ao:
	ax = c
	goto aq
as:
	base.MemoryFill(m, l0+4, int32(0), bU)
	goto at
P:
	bY = 2
	bZ = 8
	w = aA<<(uint(bY)%32) - az<<(uint(bY)%32) + l0 + bZ
	V = l1 + bZ
	b0 = U
	b1 = U
au:
	b2 = 4
	b3 = w - b2
	cR = *(*int32)(unsafe.Add(a, uint32(b3)))
	cS = *(*int32)(unsafe.Add(a, uint32(V-b2)))
	b4 = cR - (b0 + cS)
	b5 = 268435455
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 & b5
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	cU = *(*int32)(unsafe.Add(a, uint32(V)))
	b6 = 31
	aB = cT - (cU + int32(uint32(b4)>>(uint(b6)%32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB & b5
	b7 = int32(uint32(aB) >> (uint(b6) % 32))
	b8 = 8
	aC = b1 + 2
	if v&32766 != aC {
		w = w + b8
		V = V + b8
		b0 = b7
		b1 = aC
		goto au
	}
	if v&1 == 0 {
		cg = aB
		goto R
	}
	b9 = b7
	ca = aC
	goto Q
T:
	X = aE
av:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+X&65535<<2)))
	if cY != 0 {
		goto i
	}
	ci = 1
	cj = X - ci
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cj)
	if ci < base.I32_extend16_s(X) {
		X = cj
		goto av
	}
	goto j
	goto j
}
func Fn24296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	a := m.M
	var C, ce, b, cf, cg, ch, D, ci, cj, ck, cl, cm, aP, cn, aQ, c int32
	var co, aR, cp, cq, cr, i, O, cs, E, P, e, Q, o, ct, d, F int32
	var cu, aS, cv, cw, cx, cy, aT, aU, cz, R, S, cA, T, U, cB, p int32
	var aV, V, aW, cC, W, G, aX, aY, X, aZ, a0, a1, j, cD, a2, Y int32
	var cE, q, cF, Z, aa, a3, a4, ab, a5, ac, a6, a7, a8, a9, ba, r int32
	var bb, bc, ad, bd, ae, af, cG, H, cH, ag, ah, cI, s, be, ai, bf int32
	var cJ, aj, I, ak, bg, bh, bi, k, cK, bj, al, cL, t, cM, am, an int32
	var bk, bl, ao, bm, ap, bn, bo, bp, bq, br, u, bs, bt, cN, cO, cP int32
	var cQ, cR, cS, cT, J, bu, aq, ar, cU, K, cV, as, at, cW, v, bv int32
	var au, bw, cX, av, L, aw, bx, by, bz, l, cY, bA, ax, cZ, w, c0 int32
	var ay, az, bB, bC, aA, bD, aB, bE, bF, bG, bH, bI, x, bJ, bK, c1 int32
	var y, c2, aC, aD, c3, aE, c4, bL, z, bM, aF, bN, c5, aG, N, bO int32
	var bP, aH, bQ, bR, bS, n, c6, bT, aI, c7, A, c8, aJ, aK, bU, bV int32
	var aL, bW, aM, bX, bY, bZ, b0, b1, B, b2, aN, b3, f, g, h, b4 int32
	var b5, b6, b7, aO, c9, da, db, dc, b8 int32
	var dd, b9, ca, cb, de, cc, cd float64
	_, _, _, _ = cQ, cS, c9, db
	C = 0
	ce = m.G0
	b = ce - 208
	m.G0 = b
	cf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cf <= C {
		goto i
	}
	b8 = C
j:
	m.G0 = b + 208
	return b8
i:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = ch + l1<<4
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if ci&-2 == 12 {
		goto k
	}
	aP = l1
	cb = float64(0)
l:
	cn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cn)
	aQ = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23929440
	c = b + 80
	co = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if aR == 0 {
		goto m
	}
	cq = 168
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
n:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	i = l0 + 8
	O = b + 86
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = aP
	P = cs
	e = C
	Q = C
o:
	o = P + E<<4
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if ct == 6 {
		goto p
	}
	d = E + 1
	F = P + d<<4
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if cu&-2 == 12 {
		goto q
	}
	aT = 1
	if Q != 0 {
		f = d
		g = e
		h = aT
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aU&1 != 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = base.I32_extend16_s(aU)
	if T&2 != 0 {
		goto s
	}
	U = cA
t:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T < 0 {
		goto u
	}
	p = T >> 5
v:
	aV = 0
	if aV < p {
		goto w
	}
	V = aV
x:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aW&1 != 0 {
		r = 255
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = base.I32_extend16_s(aW)
	if W < 0 {
		goto y
	}
	G = W >> 5
z:
	if R < G {
		goto A
	}
	aX = G
B:
	aY = 0
	if aY <= R {
		goto C
	}
	X = aY
D:
	aZ = G - X
	if S < aZ {
		goto E
	}
	a0 = aZ
F:
	a1 = 0
	if a1 <= S {
		goto G
	}
	j = a1
H:
	if U == 0 {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = p & (p >> 31) << 1
	Y = U + a2
	if V < 0 {
		goto J
	}
	q = V
K:
	cF = base.B2i32(j < q)
	Z = base.B2i32(q < j) - cF
	if j < q {
		goto L
	}
	aa = q
M:
	if aa <= 0 {
		r = Z
		goto c
	}
	if W&2 != 0 {
		goto N
	}
	a3 = cD
O:
	a4 = X<<1 + a3
	if a4 == Y {
		r = Z
		goto c
	}
	ab = a4
	a5 = aa + 1
	ac = Y
P:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if a6 == a7 {
		goto Q
	}
	r = int32(uint32(a6-a7)>>15) | 1
c:
	bb = base.I32_extend8_s(r)
R:
	bc = bb
S:
	if bc == 0 {
		goto T
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	if 31 < uint32(bt) {
		y = bt
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	m.T0[cO].(func(*base.Module, int32, int32, int32, float64, int32))(m, b+12, l2, l3, base.F64_sub(l4, cb), l5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = Fn26722(m, b+144, b+12)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = Fn26714(m, b+12)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+148)))
	if e == 0 {
		y = J
		goto g
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bu&1 != 0 {
		goto U
	}
	aq = b + 144
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if J < ar {
		goto V
	}
	K = J >> 5
W:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = base.I32_extend16_s(bu)
	if as&2 != 0 {
		goto X
	}
	at = cV
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if as < 0 {
		goto Z
	}
	v = as >> 5
aa:
	bv = 0
	if bv < v {
		goto ab
	}
	au = bv
ac:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bw&1 != 0 {
		x = 255
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = base.I32_extend16_s(bw)
	if av < 0 {
		goto ad
	}
	L = av >> 5
ae:
	if ar < L {
		goto af
	}
	aw = L
ag:
	bx = L - aw
	if K < bx {
		goto ah
	}
	by = bx
ai:
	bz = 0
	if bz <= K {
		goto aj
	}
	l = bz
ak:
	if at == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bA = v & (v >> 31) << 1
	ax = at + bA
	if au < 0 {
		goto am
	}
	w = au
an:
	c0 = base.B2i32(l < w)
	ay = base.B2i32(w < l) - c0
	if l < w {
		goto ao
	}
	az = w
ap:
	if az <= 0 {
		x = ay
		goto d
	}
	if av&2 != 0 {
		goto aq
	}
	bB = cY
ar:
	bC = aw<<1 + bB
	if bC == ax {
		x = ay
		goto d
	}
	aA = bC
	bD = az + 1
	aB = ax
as:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bE == bF {
		goto at
	}
	x = int32(uint32(bE-bF)>>15) | 1
d:
	bJ = base.I32_extend8_s(x)
au:
	bK = bJ
av:
	if bK == 0 {
		f = d
		g = e
		h = aT
		goto a
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	y = c1
g:
	if y&1 != 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if y&2 != 0 {
		goto ax
	}
	aE = c3
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bL = base.I32_extend16_s(y)
	if bL < 0 {
		goto az
	}
	z = bL >> 5
aA:
	bM = 0
	if bM < z {
		goto aB
	}
	aF = bM
aC:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bN&1 != 0 {
		B = 255
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = base.I32_extend16_s(bN)
	if aG < 0 {
		goto aD
	}
	N = aG >> 5
aE:
	if aC < N {
		goto aF
	}
	bO = N
aG:
	bP = 0
	if bP <= aC {
		goto aH
	}
	aH = bP
aI:
	bQ = N - aH
	if aD < bQ {
		goto aJ
	}
	bR = bQ
aK:
	bS = 0
	if bS <= aD {
		goto aL
	}
	n = bS
aM:
	if aE == 0 {
		goto aN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = z & (z >> 31) << 1
	aI = aE + bT
	if aF < 0 {
		goto aO
	}
	A = aF
aP:
	c8 = base.B2i32(n < A)
	aJ = base.B2i32(A < n) - c8
	if n < A {
		goto aQ
	}
	aK = A
aR:
	if aK <= 0 {
		B = aJ
		goto e
	}
	if aG&2 != 0 {
		goto aS
	}
	bU = c6
aT:
	bV = aH<<1 + bU
	if bV == aI {
		B = aJ
		goto e
	}
	aL = bV
	bW = aK + 1
	aM = aI
aU:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bX == bY {
		goto aV
	}
	B = int32(uint32(bX-bY)>>15) | 1
e:
	b2 = base.I32_extend8_s(B)
aW:
	aN = b2
aX:
	if aN != 0 {
		goto aY
	}
	b3 = d
aZ:
	f = d
	g = b3
	h = base.B2i32(aN == 0)
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+f<<4)+12))
	if f < b5 {
		goto a0
	}
	b6 = f
a1:
	b7 = b6 + 1
	if b7 < cg {
		E = b7
		P = b4
		e = g
		Q = h
		goto o
	}
	aO = g
h:
	c9 = Fn26714(m, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	db = Fn26714(m, b+144)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	b8 = aO
	goto j
k:
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	switch cj - 12 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
		b9 = float64(-1.23456789e+08)
	}
a4:
	ca = b9
a5:
	aP = l1 + 1
	cb = ca
	goto l
a3:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	dd = *(*float64)(unsafe.Add(a, uint32(cl+cm<<3)))
	b9 = dd
	goto a4
a2:
	ck = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	ca = base.F64_convert_i32_s(ck)
	goto a5
m:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cp)
	goto n
p:
	aO = e
	goto h
q:
	aS = E + 2
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	switch cv - 12 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		cc = float64(-1.23456789e+08)
	}
a8:
	cd = cc
a9:
	if base.F64_ne(cd, l4) != 0 {
		f = aS
		g = e
		h = Q
		goto a
	}
	aO = aS
	goto h
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(F)+10)))
	de = *(*float64)(unsafe.Add(a, uint32(cx+cy<<3)))
	cc = de
	goto a8
a6:
	cw = int32(*(*int16)(unsafe.Add(a, uint32(F)+10)))
	cd = base.F64_convert_i32_s(cw)
	goto a9
r:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	bc = (cz ^ -1) & 1
	goto S
s:
	U = O
	goto t
u:
	p = cB
	goto v
w:
	V = p
	goto x
y:
	G = cC
	goto z
A:
	aX = R
	goto B
C:
	X = aX
	goto D
E:
	a0 = S
	goto F
G:
	j = a0
	goto H
I:
	bb = base.I32_extend8_s(base.B2i32(j != 0))
	goto R
J:
	cE = Fn26959(m, Y+a2)
	a = m.M
	q = cE
	goto K
L:
	aa = j
	goto M
N:
	a3 = l0 + 14
	goto O
Q:
	a8 = 2
	a9 = 1
	ba = a5 - a9
	if a9 < ba {
		ab = ab + a8
		a5 = ba
		ac = ac + a8
		goto P
	}
	r = Z
	goto c
T:
	if e != 0 {
		f = d
		g = e
		h = 0
		goto a
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+148)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bd&1 != 0 {
		goto ba
	}
	ae = b + 144
	af = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad < af {
		goto bb
	}
	H = ad >> 5
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = base.I32_extend16_s(bd)
	if ag&2 != 0 {
		goto bd
	}
	ah = cH
be:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < 0 {
		goto bf
	}
	s = ag >> 5
bg:
	be = 0
	if be < s {
		goto bh
	}
	ai = be
bi:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	if bf&1 != 0 {
		u = 255
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = base.I32_extend16_s(bf)
	if aj < 0 {
		goto bj
	}
	I = aj >> 5
bk:
	if af < I {
		goto bl
	}
	ak = I
bm:
	bg = I - ak
	if H < bg {
		goto bn
	}
	bh = bg
bo:
	bi = 0
	if bi <= H {
		goto bp
	}
	k = bi
bq:
	if ah == 0 {
		goto br
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bj = s & (s >> 31) << 1
	al = ah + bj
	if ai < 0 {
		goto bs
	}
	t = ai
bt:
	cM = base.B2i32(k < t)
	am = base.B2i32(t < k) - cM
	if k < t {
		goto bu
	}
	an = t
bv:
	if an <= 0 {
		u = am
		goto f
	}
	if aj&2 != 0 {
		goto bw
	}
	bk = cK
bx:
	bl = ak<<1 + bk
	if bl == al {
		u = am
		goto f
	}
	ao = bl
	bm = an + 1
	ap = al
by:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if bn == bo {
		goto bz
	}
	u = int32(uint32(bn-bo)>>15) | 1
f:
	bs = base.I32_extend8_s(u)
bA:
	f = d
	g = d
	h = base.B2i32(bs == 0)
	goto a
ba:
	f = d
	g = d
	h = base.B2i32((ad^-1)&1 == 0)
	goto a
bb:
	H = cG
	goto bc
bd:
	ah = O
	goto be
bf:
	s = cI
	goto bg
bh:
	ai = s
	goto bi
bj:
	I = cJ
	goto bk
bl:
	ak = af
	goto bm
bn:
	bh = H
	goto bo
bp:
	k = bh
	goto bq
br:
	bs = base.I32_extend8_s(base.B2i32(k != 0))
	goto bA
bs:
	cL = Fn26959(m, al+bj)
	a = m.M
	t = cL
	goto bt
bu:
	an = k
	goto bv
bw:
	bk = b + 150
	goto bx
bz:
	bp = 2
	bq = 1
	br = bm - bq
	if bq < br {
		ao = ao + bp
		bm = br
		ap = ap + bp
		goto by
	}
	u = am
	goto f
b:
	return 0
U:
	bK = (J ^ -1) & 1
	goto av
V:
	K = cU
	goto W
X:
	at = O
	goto Y
Z:
	v = cW
	goto aa
ab:
	au = v
	goto ac
ad:
	L = cX
	goto ae
af:
	aw = ar
	goto ag
ah:
	by = K
	goto ai
aj:
	l = by
	goto ak
al:
	bJ = base.I32_extend8_s(base.B2i32(l != 0))
	goto au
am:
	cZ = Fn26959(m, ax+bA)
	a = m.M
	w = cZ
	goto an
ao:
	az = l
	goto ap
aq:
	bB = b + 150
	goto ar
at:
	bG = 2
	bH = 1
	bI = bD - bH
	if bH < bI {
		aA = aA + bG
		bD = bI
		aB = aB + bG
		goto as
	}
	x = ay
	goto d
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aN = (c2 ^ -1) & 1
	goto aX
ax:
	aE = b + 150
	goto ay
az:
	z = c4
	goto aA
aB:
	aF = z
	goto aC
aD:
	N = c5
	goto aE
aF:
	bO = aC
	goto aG
aH:
	aH = bO
	goto aI
aJ:
	bR = aD
	goto aK
aL:
	n = bR
	goto aM
aN:
	b2 = base.I32_extend8_s(base.B2i32(n != 0))
	goto aW
aO:
	c7 = Fn26959(m, aI+bT)
	a = m.M
	A = c7
	goto aP
aQ:
	aK = n
	goto aR
aS:
	bU = l0 + 14
	goto aT
aV:
	bZ = 2
	b0 = 1
	b1 = bW - b0
	if b0 < b1 {
		aL = aL + bZ
		bW = b1
		aM = aM + bZ
		goto aU
	}
	B = aJ
	goto e
aY:
	b3 = e
	goto aZ
a0:
	b6 = b5
	goto a1
}
func Fn24565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ar, d, r, i, as, at, au, av, A, B, C, e, s, b, j int32
	var D, k, l, E, t, F, G, c, aw, H, I, ax, ay, J, u, K int32
	var az, aA, aB, L, aC, aD, N, aE, O, aF, aG, aH, aI, P, Q, R int32
	var S, T, U, V, W, X, aJ, Y, Z, aa, ab, v, w, n, ac, ad int32
	var ae, af, ag, ah, ai, aK, aj, ak, al, x, am, an, ao, ap, f, aL int32
	var g, h, o, p, y, q, aM, aN, aO, aq int32
	z = 0
	ar = m.G0
	d = ar - 80
	m.G0 = d
	if z < l2 {
		goto e
	}
	aq = l0
f:
	m.G0 = d + 80
	return aq
e:
	r = l0
	i = z
g:
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l3, 1, l2<<1, d+16, 64, d+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 15 {
		goto h
	}
	C = A
	e = au
i:
	if l2 <= i {
		goto j
	}
	s = r
	b = e
	j = i
k:
	D = 1
	k = j + D
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1+j<<(uint(D)%32)))))
	if l&64512 != 55296 {
		goto b
	}
	if l2 == k {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1+k<<1))))
	if E&64512 != 56320 {
		goto b
	}
	t = l<<10 + E - 56613888
	F = j + 2
l:
	if 4294946304 <= uint32(s-40960) {
		goto m
	}
	G = s&-128 | 80
n:
	c = t - G
	if -80 <= c {
		goto o
	}
	if 4294956628 <= uint32(c) {
		goto p
	}
	Y = 0
	Z = Y - c
	aa = 253
	ab = base.I32_div_u_s(Z, aa)
	v = Z - ab*aa
	if v != 0 {
		goto q
	}
	w = 3
r:
	n = ab + base.B2i32(v != 0)
	if 4294774510 <= uint32(c) {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	aj = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
	ak = 253
	al = base.I32_div_u_s(n, ak)
	x = n - al*ak
	if x != 0 {
		goto t
	}
	am = aj
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(am)
	an = 0
	ao = base.I32_rem_u_s((al+base.B2i32(x != an))&65535, int32(253))
	if ao != 0 {
		goto v
	}
	ap = 3
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ap)
x:
	f = b + 4
a:
	g = f
	h = F
	o = t
y:
	if l2 <= h {
		p = o
		y = g
		q = h
		goto d
	}
	if uint32(g) <= uint32(C+e-4) {
		s = o
		b = g
		j = h
		goto k
	}
	p = o
	y = g
	q = h
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	m.T0[aN].(func(*base.Module, int32, int32, int32))(m, l3, e, y-e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if q < l2 {
		r = p
		i = q
		goto g
	}
	aq = p
	goto f
c:
	return 0
h:
	B = 64
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	C = B
	e = d + 16
	goto i
j:
	p = r
	y = e
	q = i
	goto d
z:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	g = b + 1
	h = k
	o = 0
	goto y
b:
	if l == 65534 {
		goto z
	}
	t = l
	F = k
	goto l
m:
	G = 30292
	goto n
o:
	if c <= 80 {
		goto A
	}
	if uint32(c) <= 10667 {
		goto B
	}
	J = 253
	u = base.I32_div_u_s(c, J)
	K = c - u*J + 3
	if uint32(c) <= 192785 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(K)
	aD = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	N = 253
	aE = base.I32_rem_u_s(u, N)
	O = 3
	aF = aE + O
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aF)
	aG = base.I32_div_u_s(c, int32(64009))
	aH = base.I32_rem_u_s(aG&65535, N)
	aI = aH + O
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aI)
	goto x
A:
	aw = c - 127
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	f = b + 1
	goto a
B:
	H = 253
	I = base.I32_div_u_s(c&65535, H)
	ax = I - 46
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	ay = c - I*H + 3
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ay)
	f = b + 2
	goto a
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(K)
	az = base.I32_div_u_s(c, int32(64009))
	aA = az - 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aA)
	aB = base.I32_rem_u_s(u&65535, int32(253))
	L = 3
	aC = aB + L
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aC)
	f = b + L
	goto a
p:
	P = 0
	Q = P - c
	R = 65535
	S = 253
	T = base.I32_div_u_s(Q&R, S)
	U = Q - T*S
	V = U & R
	if V != 0 {
		goto D
	}
	W = 3
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(W)
	if V != 0 {
		goto F
	}
	X = 0
G:
	aJ = X - T + 49
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aJ)
	f = b + 2
	goto a
D:
	W = P - U
	goto E
F:
	X = -1
	goto G
q:
	w = Y - v
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
	ac = 65535
	ad = 253
	ae = base.I32_div_u_s(n&ac, ad)
	af = n - ae*ad
	ag = af & ac
	if ag != 0 {
		goto H
	}
	ah = 3
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ah)
	if ag != 0 {
		goto J
	}
	ai = 0
K:
	aK = ai - ae + 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	f = b + 3
	goto a
H:
	ah = 0 - af
	goto I
J:
	ai = -1
	goto K
t:
	am = 0 - x
	goto u
v:
	ap = an - ao
	goto w
}
func Fn25000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, aP, b, aQ, aR, c, h, aS, U, aT, V, i, W, X, B, j int32
	var C, o, Y, D, Z, aa, p, q, ab, ac, aU, aV, k, aW, ad, ae int32
	var E, af, ag, F, ah, ai, G, aj, g, l, r, ak, al, am, H, an int32
	var ao, I, s, ap, J, t, u, K, aq, ar, as, at, aX, L, au, aY int32
	var v, aZ, av, a0, aw, a1, a2, a3, a4, a5, a6, a7, ax, a8, a9, ba int32
	var bb, bc, d, bd, w, be, ay, az, aA, aB, N, bf, aC, O, aD, P int32
	var x, bg, Q, y, bh, aE, bi, bj, aF, aG, R, bk, bl, aH, aI, S int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, aJ, bz, bA int32
	var bB, bC, aK, aL, T, aM, bD, bE, bF, bG, bH, bI, z, e, aN, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, aO, bU, bV, bW, bX, A int32
	var bY, f int32
	var bZ, b0, b1 int64
	_, _, _, _, _, _ = a6, bn, bp, bE, bG, bO
	n = 0
	aP = m.G0
	b = aP - 112
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < aQ {
		f = n
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c = l0 + 80
	h = Fn26853(m, aR, c, 0, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 2 {
		goto p
	}
	if 0 < U {
		A = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = h
	ax = 0
	if l1 == ax {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 <= 0 {
		goto r
	}
s:
	d = 0
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		f = n
		goto b
	}
	w = l0 + 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch be {
	case 0:
		O = 9357320
		goto g
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return f
a:
	return 0
f:
	if h == 0 {
		f = A
		goto b
	}
	Fn26834(m, h)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = A
	goto b
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = Fn25004(m, l0+8, bV, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	A = bW
	goto f
p:
	aT = Fn28022(m, c)
	a = m.M
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i&V != 0 {
		goto h
	}
	if aT < 7 {
		goto h
	}
	W = 8743670
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto w
	}
	B = l0 + 81
	j = W
	C = 5
	o = X
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != Y {
		p = j
		q = o
		goto i
	}
	if Y == 0 {
		p = j
		q = o
		goto i
	}
	if C == 0 {
		p = j
		q = o
		goto i
	}
	D = 1
	Z = j + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aa != 0 {
		B = B + D
		j = Z
		C = C - D
		o = aa
		goto x
	}
	p = Z
	q = 0
i:
	ab = p
	ac = q
y:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac-aU != 0 {
		goto h
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+86)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 1
l:
	L = b - -64
	au = 8662724
	*(*int32)(unsafe.Add(a, uint32(L))) = au
	aY = Fn28022(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aY
	v = b + 28
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	if c == 0 {
		goto z
	}
	aZ = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aZ
A:
	b0 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	av = l0 + 44
	Fn25615(m, av, b+16, b+8, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23943436
	a1 = Fn25595(m, b+76, av)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn22875(m, a3, b - -64, l0, b+28, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23943436
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = Fn25590(m, a1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = a5
	goto f
h:
	if i&2 == 0 {
		goto B
	}
	if i&4 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 4
	bZ = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aX)
	goto l
w:
	ab = W
	ac = 0
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 2
	k = l0 + 96
	if (k^c)&3 != 0 {
		goto C
	}
	if k&3 == 0 {
		g = k
		l = c
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	if ad == 0 {
		goto c
	}
	ae = l0 + 81
	E = l0 + 97
	if E&3 == 0 {
		goto D
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto c
	}
	ag = l0 + 82
	F = l0 + 98
	if F&3 == 0 {
		goto E
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if ah == 0 {
		goto c
	}
	ai = l0 + 83
	G = l0 + 99
	if G&3 == 0 {
		goto F
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if aj == 0 {
		goto c
	}
	g = l0 + 100
	l = l0 + 84
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = -2139062144
	if (16843008-r|r)&ak != ak {
		J = g
		t = r
		u = l
		goto m
	}
	al = g
	am = r
	H = l
G:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	an = 4
	ao = H + an
	I = al + an
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = -2139062144
	if (16843008-s|s)&ap == ap {
		al = I
		am = s
		H = ao
		goto G
	}
	J = I
	t = s
	u = ao
m:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto c
	}
	K = J + 1
	aq = u
H:
	ar = 1
	as = aq + ar
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if at != 0 {
		K = K + ar
		aq = as
		goto H
	}
c:
	goto l
C:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = k
	t = aW
	u = c
	goto m
D:
	g = E
	l = ae
	goto e
E:
	g = F
	l = ag
	goto e
F:
	g = G
	l = ai
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto A
q:
	d = 0
	goto d
r:
	if h == 0 {
		goto I
	}
	switch ax {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 0
	goto d
K:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	d = bc
	goto d
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto d
n:
	P = 0
	x = Fn25594(m, b - -64, d, P, P, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = 0
	y = Fn25594(m, b+28, aD, Q, Q, Q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aE = 9357320
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	switch bi {
	case 0:
		R = aE
		goto j
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = O
	goto n
t:
	O = l0 + 27
	goto g
u:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+28))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az != 0 {
		O = az
		goto g
	}
	aA = 9357320
	aB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if aB != 0 {
		goto O
	}
	N = aA
P:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf == 64 {
		goto Q
	}
	aC = N
R:
	aD = aC
	goto n
O:
	N = aB
	goto P
Q:
	aC = aA
	goto R
S:
	bn = Fn25590(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn25590(m, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn28015(m, c, l0+96)
	a = m.M
	if br != 0 {
		goto T
	}
U:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 0 {
		goto V
	}
W:
	bw = Fn28015(m, c, 8879073)
	a = m.M
	if bw != 0 {
		goto o
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if bx != 0 {
		goto X
	}
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by <= 0 {
		goto Z
	}
	aK = 0
aa:
	f = aK
	goto b
k:
	bm = Fn28015(m, R, S)
	a = m.M
	goto S
ab:
	S = x + 19
	goto k
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	switch bk {
	case 0:
		S = aE
		goto k
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		goto N
	}
L:
	R = y + 19
	goto j
M:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aF != 0 {
		goto ad
	}
	aG = 9357320
ae:
	R = aG
	goto j
ad:
	aG = aF
	goto ae
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if aH != 0 {
		goto af
	}
	aI = 9357320
ag:
	S = aI
	goto k
af:
	aI = aH
	goto ag
T:
	Fn25003(m, w, 8662724, c, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bt {
		f = n
		goto b
	}
	goto U
o:
	aL = l0 + 44
	T = 0
	aM = Fn25594(m, b - -64, d, T, T, T)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn25598(m, aL, aM)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn25590(m, aM)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if base.B2i32(bm == 0) == 0 {
		goto ah
	}
	bS = Fn25001(m, l0, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = bS
	goto b
V:
	bv = Fn28015(m, d, 8454427)
	a = m.M
	if bv != 0 {
		goto o
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	goto Y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = Fn25004(m, l0+8, bA, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aK = bB
	goto aa
ah:
	Fn25003(m, aL, 8662724, c, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = m.G0
	e = z + -64
	m.G0 = e
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23943436
	bJ = Fn25595(m, z+-36, l0+44)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn22875(m, bL, z+-48, l0, z+-52, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23943436
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = Fn25590(m, bJ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.G0 = e - -64
	bQ = Fn25004(m, w, bN, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = bQ
	goto b
}
func Fn26213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, t, O, b, P, k, u, v, w, x, Q, y, d, z, l, A int32
	var n, c, B, o, p, f, C, g, e, D, R, E, S, T, F, U int32
	var h, V, G, W, X, H, Y, Z, aa, ab, ac, I, ad, J, ae, q int32
	var i, r, K, L, N, s, af, ag int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(t) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = t
	u = P
j:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	Q = x + v
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(x+(l0+37)))) = uint8(w)
	y = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[127]))))
	if y == 0 {
		goto k
	}
	d = u<<5 + y
	z = 0
	l = 74
	A = z
	n = z
l:
	c = (l + n) >> 1
	if c == A {
		g = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[128])))
	if B <= d {
		goto m
	}
	o = c
	p = n
n:
	if o != p {
		l = o
		A = c
		n = p
		goto l
	}
	g = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
o:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	if q < 2 {
		goto c
	}
	i = base.I32_extend8_s(q - O)
	r = base.I32_extend8_s(q - 1)
	if r <= i {
		goto p
	}
	K = i - r
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(K)
	L = 0
	N = L - base.I32_extend8_s(K)
	if N == L {
		s = i
		goto f
	}
	base.MemoryCopy(m, l0+222, l0+38, N)
	s = i
f:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag - s
c:
	return
g:
	switch l3 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
	D = base.I32_extend8_s(e)
	switch e - 1 {
	case 0, 1:
		goto s
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto t
	case 15:
		goto u
	default:
	}
	if e == 255 {
		goto b
	}
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(I)%32))+uint32(_consts[130]))))
	if int32(uint32(ad)>>(uint(D)%32))&I == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(e)
a:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J <= 0 {
		goto v
	}
	switch J - 18 {
	case 0:
		goto o
	case 1:
		goto h
	default:
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if f == 0 {
		goto c
	}
	if f == 255 {
		goto d
	}
	goto g
y:
	g = d
	goto e
k:
	g = j
	goto e
z:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))))
	if uint32(f-1) < 2 {
		goto w
	}
	if f != 255 {
		goto A
	}
	goto y
m:
	if d <= B {
		goto z
	}
	o = l
	p = c
	goto n
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(C) {
		goto x
	}
	k = C
	u = d
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 19
	goto h
q:
	if c != 48 {
		goto b
	}
	goto a
r:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	switch h - 1 {
	case 0, 32:
		goto i
	case 1:
		goto B
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 33:
		goto F
	default:
	}
	if h == 255 {
		goto b
	}
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(h)
	goto a
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(F)%32))+uint32(_consts[130]))))
	if int32(uint32(U)>>(uint(D)%32))&F == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(e)
	goto a
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if R == 0 {
		goto d
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if E <= 1 {
		goto G
	}
H:
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(S)
	goto a
G:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(E)
	goto H
F:
	aa = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(aa)
	goto a
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(h)
	goto a
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto b
	}
	goto i
E:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if X == 0 {
		goto d
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if H <= 1 {
		goto I
	}
J:
	Y = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(Y)
	goto a
D:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if V == 0 {
		goto d
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if G <= 1 {
		goto K
	}
L:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(W)
	goto a
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(G)
	goto L
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(H)
	goto J
v:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	return
p:
	s = r
	goto f
}
func Fn26347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, P, C, Q, R, h, S, j, T, u, D, b, g, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v, w, E, aj int32
	var F, x, ak, c, d, al, am, an, G, ao, ap, aq, k, i, l, n int32
	var o, p, y, z, ar, H, I, as, at, au, q, r, av, aw, ax, ay int32
	var az, s, J, A, aA, K, L, aB, aC, aD, aE, aF, aG, N, aH, e int32
	var f, aI, aJ, O, aK, aL, B int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = P - C
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = (R - h) >> 1
	if Q < S {
		goto d
	}
	j = S
e:
	if j < 8 {
		goto f
	}
	T = int32(uint32(j) >> 3)
	u = T
	D = 0
	b = C
g:
	g = D + h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	V = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+V))) = uint16(W)
	X = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+V))))
	*(*uint16)(unsafe.Add(a, uint32(g+X))) = uint16(Y)
	Z = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+Z))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	*(*uint16)(unsafe.Add(a, uint32(g+8))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ae)
	if base.I32_extend8_s(ae|(ad|(ac|(ab|(aa|(Y|(U|W))))))) < 0 {
		ai = u
		v = g
		w = b
		goto h
	}
	af = D + 16
	ag = b + 8
	ah = 1
	if ah < u {
		u = u - ah
		D = af
		b = ag
		goto g
	}
	ai = 0
	v = af + h
	w = ag
h:
	E = T - ai
	aj = E << 3
	F = j - aj
	x = 0
	if t == x {
		goto i
	}
	ak = h + aj<<1
	if E <= 0 {
		k = x
		i = t
		l = v
		n = w
		o = ak
		p = F
		goto a
	}
	c = x
	d = t
	al = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	am = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + am
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	an = 8
	*(*int32)(unsafe.Add(a, uint32(d+an))) = c + 2
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d+am))) = c + G
	ao = c + an
	ap = d + 32
	aq = al - G
	if uint32(G) < uint32(aq) {
		c = ao
		d = ap
		al = aq
		goto j
	}
	k = ao
	i = ap
	l = v
	n = w
	o = ak
	p = F
a:
	if 0 < p {
		goto k
	}
	q = l
	r = n
l:
	if uint32(P) <= uint32(r) {
		s = q
		J = r
		goto c
	}
	if uint32(q) < uint32(R) {
		s = q
		J = r
		goto c
	}
	ax = 15
	ay = q
	az = r
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	s = ay
	J = az
c:
	if i == 0 {
		goto n
	}
	if s == o {
		B = i
		goto b
	}
	A = (s - o) >> 1
	aA = A & 7
	if aA == 0 {
		goto o
	}
	K = k
	L = i
	aB = aA
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aC = L + 4
	aD = 1
	aE = K + aD
	aF = aB - aD
	if aF != 0 {
		K = aE
		L = aC
		aB = aF
		goto p
	}
	aG = aE
	N = aC
	aH = A & -8
q:
	if uint32(A) < 8 {
		B = N
		goto b
	}
	e = aG
	f = N
	aI = aH
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e + 5
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e + aJ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + 3
	O = 8
	*(*int32)(unsafe.Add(a, uint32(f+O))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(f+aJ))) = e + 1
	aK = f + 32
	aL = aI - O
	if aL != 0 {
		e = e + O
		f = aK
		aI = aL
		goto r
	}
	B = aK
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	return
d:
	j = Q
	goto e
f:
	k = 0
	i = t
	l = h
	n = C
	o = h
	p = j
	goto a
i:
	k = x
	i = 0
	l = v
	n = w
	o = h
	p = F
	goto a
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+36)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(av)+37)) = uint8(H)
	ax = 12
	ay = y
	az = z + aw
	goto m
k:
	y = l
	z = n
	ar = p + 1
t:
	H = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if H < 0 {
		goto s
	}
	I = 1
	as = z + I
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(H)
	at = y + 2
	au = ar - I
	if I < au {
		y = at
		z = as
		ar = au
		goto t
	}
	q = at
	r = as
	goto l
n:
	B = 0
	goto b
o:
	aG = k
	N = i
	aH = A
	goto q
}
func Fn26490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aj, g, ak, al, am, b, d, h, L, c, l, o, p, an, y int32
	var N, O, n, q, P, z, Q, e, R, S, T, i, A, r, U, s int32
	var V, t, W, X, ao, Y, u, ap, Z, aa, f, aq, v, B, ab, w int32
	var ar, ac, ad, ae, C, D, E, af, as, ag, F, G, H, j, I, at int32
	var k, J, au, av, aw, ax, ay, ah, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, ai, x int32
	_ = aq
	K = 0
	aj = m.G0
	g = aj - 1008
	m.G0 = g
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K < ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = al
	d = K
	h = am
i:
	if h == 0 {
		H = b
		j = d
		goto f
	}
	L = 0
	c = L
	l = L - b
	o = b
j:
	p = c + b
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an == 32 {
		goto k
	}
	O = 5
	if d == 25 {
		x = O
		goto b
	}
	n = h - c
	q = Fn28008(m, p, 61, n)
	a = m.M
	P = Fn28008(m, p, 59, n)
	a = m.M
	if q == 0 {
		goto c
	}
	z = q - b
	if z+1 == c {
		goto c
	}
	Q = P - b - c
	if P != 0 {
		goto l
	}
	e = -1
m:
	R = c ^ -1
	if uint32(e) <= uint32(R+z) {
		goto c
	}
	S = z - c
	if 24 < uint32(S) {
		x = O
		goto b
	}
	T = 0
	i = g + d*40
	A = o
	r = T
	U = l + q
n:
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if s != 32 {
		goto o
	}
	t = r
p:
	W = 1
	X = U - W
	if X != 0 {
		A = A + W
		r = t
		U = X
		goto n
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	Y = S + 1
	if uint32(n) <= uint32(Y) {
		f = Y
		goto g
	}
	u = q + 1
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u+(b+(T-b))))))
	if ap == 32 {
		goto r
	}
	f = u + l
g:
	if h-f == c {
		goto c
	}
	if f == e {
		x = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = f + b + c
	aq = base.B2i32(e == -1)
	if e == -1 {
		goto s
	}
	v = Q
t:
	B = v - f
	if v == f {
		C = B
		goto h
	}
	ab = 0 - f
	w = v
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w+o-1))))
	if ar == 32 {
		goto v
	}
	ad = w + ab
	if ad != 0 {
		goto w
	}
	ae = B
x:
	C = ae
h:
	if e == -1 {
		goto y
	}
	D = R + (h - e)
z:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = C
	if 0 < d {
		goto A
	}
B:
	F = d + 1
C:
	if e == -1 {
		goto D
	}
	G = b + e + c + 1
E:
	if D != 0 {
		b = G
		d = F
		h = D
		goto i
	}
	H = G
	j = F
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = 0
	Fn26061(m, g, j, 40, 18056, I, I, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if j <= 0 {
		goto d
	}
	k = g
	J = I
F:
	au = *(*int32)(unsafe.Add(a, uint32(k+28)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, l1, k, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if l2 != 0 {
		goto G
	}
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l1, 24300017, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	ai = J + 1
	if j != ai {
		k = k + 40
		J = ai
		goto F
	}
d:
	m.G0 = g + 1008
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto d
c:
	x = 3
	goto b
k:
	y = 1
	N = c + y
	if h != N {
		c = N
		l = l - y
		o = o + y
		goto j
	}
	H = b
	j = d
	goto f
l:
	e = Q
	goto m
o:
	if uint32((s-65)&255) < 26 {
		goto H
	}
	V = s
I:
	*(*uint8)(unsafe.Add(a, uint32(r+i))) = uint8(V)
	t = r + 1
	goto p
H:
	V = s | 32
	goto I
r:
	Z = u + 1
	aa = l + Z
	if uint32(aa) < uint32(n) {
		u = Z
		goto q
	}
	f = aa
	goto g
s:
	v = n
	goto t
v:
	ac = w - 1
	if ab+ac != 0 {
		w = ac
		goto u
	}
	C = B
	goto h
w:
	ae = ad
	goto x
y:
	D = 0
	goto z
A:
	E = g
	af = d
J:
	as = Fn28015(m, E, i)
	a = m.M
	if as == 0 {
		F = d
		goto C
	}
	ag = af - 1
	if ag != 0 {
		E = E + 40
		af = ag
		goto J
	}
	goto B
D:
	G = 0
	goto E
a:
	return
G:
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l1, 9156951, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(k+36)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, l1, aA, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if j-1 <= J {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	m.T0[aG].(func(*base.Module, int32, int32, int32))(m, l1, 9158226, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aK, aj, aL, ak, I, al, J, A, aM, s, t, am, K, an, L, B int32
	var aN, u, v, ao, N, ap, O, C, aO, n, g, D, aq, ar, w, P int32
	var b, c, h, as, at, au, o, av, aP, aQ, aw, E, x, Q, p, aR int32
	var y, R, ax, ay, az, q, aA, aS, aT, aB, F, z, S, T, U, aC int32
	var V, W, X, Y, Z, aa, aD, G, ab, ac, aE, aF, aG, ad, ae, aH int32
	var aI, aJ, af, ag, ah, H, ai, r, i, j, k, l, d, e, f, aU int32
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l3&-3 == 0 {
		n = l1
		g = l2
		goto b
	}
	if uint32(aj&65535) < 60 {
		goto d
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if aL == 65535 {
		goto d
	}
	d = l4
	e = l5
	f = 0
a:
	if e&65535 != 0 {
		goto j
	}
k:
	return f & 65535
b:
	if g&65535 == 0 {
		goto l
	}
	D = l0 + 18
	aq = l0 + aK
	ar = aj & 65535
	w = n
	P = g
	b = l4
	c = l5
	h = 0
m:
	as = 1
	at = w + as
	au = P - as
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(ar) <= uint32(o) {
		goto n
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(D+o<<1))))
	if av == 65534 {
		goto o
	}
	E = at
	x = au
	Q = av
p:
	if Q != 65535 {
		goto q
	}
	if o != 59 {
		goto r
	}
	if l3 != 2 {
		d = b
		e = c
		f = h
		goto a
	}
	if h&65535 != 0 {
		d = b
		e = c
		f = h
		goto a
	}
	p = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if aR != 65535 {
		d = b
		e = c
		f = p
		goto a
	}
	if x&65535 == 0 {
		d = b
		e = c
		f = p
		goto a
	}
	y = E
	R = x
s:
	ax = 1
	ay = y + ax
	az = R - ax
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(ar) <= uint32(q) {
		goto t
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(D+q<<1))))
	if aA == 65534 {
		goto u
	}
	F = ay
	z = az
	S = aA
v:
	if S != 65535 {
		goto w
	}
	if q != 59 {
		goto x
	}
	if z&65535 != 0 {
		y = F
		R = z
		goto s
	}
	d = b
	e = c
	f = p
	goto a
d:
	if l2 == 0 {
		goto y
	}
	ak = l2
	I = l1
z:
	al = 1
	J = I + al
	A = ak - al
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aM == 59 {
		s = J
		t = A
		goto e
	}
	if A&65535 != 0 {
		ak = A
		I = J
		goto z
	}
	s = J
	t = A
e:
	if l3 < 2 {
		n = s
		g = t
		goto b
	}
	if t&65535 == 0 {
		goto A
	}
	am = t
	K = s
B:
	an = 1
	L = K + an
	B = am - an
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aN == 59 {
		u = L
		v = B
		goto f
	}
	if B&65535 != 0 {
		am = B
		K = L
		goto B
	}
	u = L
	v = B
f:
	if l3 == 2 {
		n = u
		g = v
		goto b
	}
	if v&65535 == 0 {
		goto C
	}
	ao = v
	N = u
D:
	ap = 1
	O = N + ap
	C = ao - ap
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aO == 59 {
		n = O
		g = C
		goto b
	}
	if C&65535 != 0 {
		ao = C
		N = O
		goto D
	}
	n = O
	g = C
	goto b
y:
	s = l1
	t = 0
	goto e
A:
	u = s
	v = 0
	goto f
C:
	n = u
	g = 0
	goto b
l:
	d = l4
	e = l5
	f = 0
	goto a
E:
	d = j
	e = k
	f = l
	goto a
c:
	if i&65535 != 0 {
		w = r
		P = i
		b = j
		c = k
		h = l
		goto m
	}
	goto E
g:
	if ah == 59 {
		d = b
		e = c
		f = H
		goto a
	}
	if c&65535 == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	ai = 1
	r = af
	i = ag
	j = b + ai
	k = c - ai
	l = H + ai
	goto c
n:
	af = at
	ag = au
	ah = o
	H = h
	goto g
o:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(D+o<<9+aP<<1))))
	aw = 2
	E = w + aw
	x = P - aw
	Q = aQ
	goto p
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aq+aa))))
	if aD == 0 {
		r = X
		i = Y
		j = b
		k = c
		l = Z
		goto c
	}
	G = b
	ab = c
	ac = aa + (aq + 1)
	aE = Z
	aF = aD
G:
	if ab&65535 != 0 {
		goto H
	}
	ad = G
	ae = 0
I:
	aH = 1
	aI = aE + aH
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aJ != 0 {
		G = ad
		ab = ae
		ac = ac + aH
		aE = aI
		aF = aJ
		goto G
	}
	r = X
	i = Y
	j = ad
	k = ae
	l = aI
	goto c
q:
	X = E
	Y = x
	Z = h
	aa = Q
	goto h
i:
	if c&65535 == 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	W = 1
	r = T
	i = U
	j = b + W
	k = c - W
	l = V + W
	goto c
r:
	T = E
	U = x
	aC = o
	V = h
	goto i
t:
	af = ay
	ag = az
	ah = q
	H = p
	goto g
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D+q<<9+aS<<1))))
	aB = 2
	F = y + aB
	z = R - aB
	S = aT
	goto v
w:
	X = F
	Y = z
	Z = p
	aa = S
	goto h
x:
	T = F
	U = z
	aC = q
	V = p
	goto i
J:
	r = T
	i = U
	j = b
	k = 0
	l = V + 1
	goto c
H:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aF)
	aG = 1
	ad = G + aG
	ae = ab - aG
	goto I
F:
	r = af
	i = ag
	j = b
	k = 0
	l = H + 1
	goto c
j:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	goto k
}
func Fn26635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, af, ag, ah, ai, aj, ak, al, i, am, P, r, Q, R, l, n int32
	var o, p, q, b, k, c, d, e, f, g, h, an, ao, ap, s, S int32
	var aq, ar, as, T, U, at, au, V, W, av, aw, t, u, ax, ay, az int32
	var aA, X, aB, Y, Z, aC, aD, aE, aF, aa, aG, v, w, x, y, ab int32
	var ac, aH, aI, ad, aJ, aK, ae, aL, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O int32
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af|ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ah&1 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = Fn26632(m, l0, ai+l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	if aj == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
j:
	switch l3 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		goto j
	}
a:
	return
h:
	return
b:
	b = am
	k = q
	c = j
	d = al
	e = l
	f = n
	g = o
	h = p
c:
	switch k {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if d < b {
		goto r
	}
	if d <= b {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(aF+c<<(uint(aa)%32)))) = b
	aG = *(*int32)(unsafe.Add(a, uint32(i+f<<(uint(aa)%32))))
	v = aG
	w = d
	x = g
	y = f + 1
i:
	b = v
	k = 1
	c = c + 1
	d = w
	g = x
	h = y
	goto c
m:
	R = 1
	l = j
	n = R
	o = R
	p = j
	q = 3
	goto b
l:
	Q = 1
	l = Q
	n = j
	o = j
	p = Q
	q = 2
	goto b
n:
	r = 1
	l = j
	n = j
	o = r
	p = r
	q = r
	goto b
k:
	P = 1
	l = P
	n = P
	o = j
	p = j
	q = 0
	goto b
e:
	b = J
	k = 3
	c = K
	d = L
	f = N
	g = O
	goto c
f:
	b = E
	k = 2
	c = F
	d = G
	e = H
	h = I
	goto c
g:
	b = z
	k = 0
	c = A
	d = B
	e = C
	f = D
	goto c
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ae == 0 {
		goto a
	}
	Fn25474(m, ae)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto a
s:
	if b == 1114112 {
		goto d
	}
	ab = 1
	ac = 2
	aH = *(*int32)(unsafe.Add(a, uint32(l1+g<<(uint(ac)%32))))
	aI = *(*int32)(unsafe.Add(a, uint32(i+f<<(uint(ac)%32))))
	E = aI
	F = c
	G = aH
	H = g + ab
	I = f + ab
	goto f
q:
	if b < d {
		goto t
	}
	if d < b {
		goto u
	}
	if b == 1114112 {
		goto d
	}
	Y = 1
	Z = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(Z)%32))))
	aD = *(*int32)(unsafe.Add(a, uint32(i+h<<(uint(Z)%32))))
	J = aD
	K = c
	L = aC
	N = h + Y
	O = e + Y
	goto e
p:
	if b < d {
		goto v
	}
	if d < b {
		goto w
	}
	if b == 1114112 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = 2
	*(*int32)(unsafe.Add(a, uint32(aw+c<<(uint(t)%32)))) = b
	u = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1+g<<(uint(t)%32))))
	ay = *(*int32)(unsafe.Add(a, uint32(i+h<<(uint(t)%32))))
	z = ay
	A = c + u
	B = ax
	C = g + u
	D = h + u
	goto g
o:
	if b < d {
		goto x
	}
	if d < b {
		goto y
	}
	if b == 1114112 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = 2
	*(*int32)(unsafe.Add(a, uint32(ap+c<<(uint(s)%32)))) = b
	S = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(s)%32))))
	ar = *(*int32)(unsafe.Add(a, uint32(i+f<<(uint(s)%32))))
	v = ar
	w = aq
	x = e + S
	y = f + S
	goto i
x:
	an = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	E = an
	F = c
	G = d
	H = e
	I = f + 1
	goto f
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	J = b
	K = c
	L = ao
	N = f
	O = e + 1
	goto e
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = 2
	*(*int32)(unsafe.Add(a, uint32(as+c<<(uint(T)%32)))) = b
	U = 1
	at = *(*int32)(unsafe.Add(a, uint32(i+h<<(uint(T)%32))))
	J = at
	K = c + U
	L = d
	N = h + U
	O = g
	goto e
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = 2
	*(*int32)(unsafe.Add(a, uint32(au+c<<(uint(V)%32)))) = d
	W = 1
	av = *(*int32)(unsafe.Add(a, uint32(l1+g<<(uint(V)%32))))
	E = b
	F = c + W
	G = av
	H = g + W
	I = h
	goto f
t:
	az = *(*int32)(unsafe.Add(a, uint32(i+h<<2)))
	z = az
	A = c
	B = d
	C = e
	D = h + 1
	goto g
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = 2
	*(*int32)(unsafe.Add(a, uint32(aA+c<<(uint(X)%32)))) = d
	aB = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(X)%32))))
	v = b
	w = aB
	x = e + 1
	y = h
	goto i
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l1+g<<2)))
	z = b
	A = c
	B = aE
	C = g + 1
	D = f
	goto g
}
func Fn26645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, am, b, an, ao, ap, k, o, aq, ar, I, as, at, J, au, av int32
	var g, e, h, K, s, L, t, N, u, p, v, w, O, P, aw, x int32
	var y, ax, Q, l, R, ay, S, az, aA, aB, aC, z, q, aD, T, aE int32
	var aF, aG, aH, A, B, U, aI, V, W, r, aJ, X, aK, aL, aM, aN int32
	var Y, C, Z, aO, n, aP, aQ, aR, aa, D, aS, aT, aU, c, aV, ab int32
	var ac, i, aW, E, F, aX, G, ad, d, ae, af, ag, f, H, aY, ah int32
	var ai, aZ, aj, ak, a0, a1, a2, al, a3, a4, a5, a6, a7 int32
	_, _, _, _, _, _, _ = ao, au, aA, aF, aL, aQ, a1
	j = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	an = 91
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(an)
	ao = Fn26695(m, l1, b+14, j, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = k & -2
	if k < 4 {
		g = j
		e = o
		goto c
	}
	if k != o {
		g = j
		e = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		g = j
		e = o
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if as == 0 {
		goto e
	}
	g = j
	e = k
c:
	if g < e {
		goto h
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aO <= 0 {
		goto f
	}
	n = 0
j:
	aP = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aP)
	aQ = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = 0
	if n < D {
		c = D
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aS <= n {
		c = D
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+n<<2)))
	c = aU
g:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ab < 0 {
		goto k
	}
	ac = ab >> 5
l:
	if 0 < ac {
		goto m
	}
n:
	a0 = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a0)
	a1 = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = n + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if al < a4 {
		n = al
		goto j
	}
f:
	a5 = 93
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a5)
	a6 = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		m.G0 = b + 16
		return a6
	}
a:
	return 0
e:
	at = 94
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(at)
	J = 1
	au = Fn26695(m, l1, b+14, 0, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = J
	e = k - 1
	goto c
h:
	h = g
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = h << 2
	L = K + s
	t = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(t-55297) <= 1023 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn26643(m, l1, q, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = t - 1
	if T != q {
		goto q
	}
r:
	C = h + 2
s:
	if C < e {
		h = C
		goto o
	}
	goto i
d:
	if h < w {
		goto t
	}
u:
	C = A
	goto s
v:
	A = w
	goto d
p:
	N = s + 8
	u = N + K
	p = h
	v = N
w:
	w = p + 2
	if e <= w {
		goto v
	}
	O = 8
	P = p + 2
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw < 56320 {
		u = u + O
		p = P
		v = v + O
		goto w
	}
	x = v
	y = P
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = ax + x
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 57343 < l {
		A = y
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	Fn26643(m, l1, l, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = R - 1
	if S != l {
		goto y
	}
z:
	z = y + 2
	if z < e {
		x = x + 8
		y = z
		goto x
	}
	A = z
	goto d
y:
	if base.B2i32(l == R-2)&base.B2i32(l != 56319) == 0 {
		goto A
	}
B:
	Fn26643(m, l1, S, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	az = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(az)
	aA = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto B
q:
	if base.B2i32(q == t-2)&base.B2i32(q != 56319) == 0 {
		goto C
	}
D:
	Fn26643(m, l1, T, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto r
C:
	aE = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	aF = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto D
t:
	B = s
	U = h - 2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = aI + B
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn26643(m, l1, r, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = W - 1
	if X != r {
		goto F
	}
G:
	Y = U + 2
	if Y < p {
		B = B + 8
		U = Y
		goto E
	}
	goto u
F:
	if base.B2i32(r == W-2)&base.B2i32(r != 56319) == 0 {
		goto H
	}
I:
	Fn26643(m, l1, X, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
H:
	aK = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aK)
	aL = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
k:
	ac = aV
	goto l
m:
	i = 0
J:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if E < 0 {
		goto K
	}
	F = E >> 5
L:
	if uint32(F) <= uint32(i) {
		f = 65535
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&2 != 0 {
		goto M
	}
	G = aX
N:
	ad = G + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto O
	}
	if i <= 0 {
		f = d
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ad-2))))
	if ag&64512 != 55296 {
		f = d
		goto b
	}
	f = d + ag<<10 - 56613888
b:
	H = f
P:
	Fn26643(m, l1, H, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if uint32(H) < 65536 {
		goto Q
	}
	ah = 2
R:
	ai = ah + i
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aj < 0 {
		goto S
	}
	ak = aj >> 5
T:
	if ai < ak {
		i = ai
		goto J
	}
	goto n
K:
	F = aW
	goto L
M:
	G = c + 6
	goto N
O:
	ae = i + 1
	if ae == F {
		f = d
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(G+ae<<1))))
	if af&64512 != 56320 {
		f = d
		goto b
	}
	H = d<<10 + af - 56613888
	goto P
Q:
	ah = 1
	goto R
S:
	ak = aZ
	goto T
}
func Fn26695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, c, s, e, o, t, W, u, X, b, g, Y, v, f, Z, w int32
	var aa, ab, ac, p, h, ad, x, i, ae, y, af, z, ag, ah, A, ai int32
	var aj, B, j, ak, C, D, E, al, am, an, F, ao, G, q, ap, aq int32
	var H, ar, as, I, J, K, at, au, av, aw, L, ax, ay, N, az, aA int32
	var k, O, P, Q, R, aB, aC, aD, l, aE, S, T, U, aF, n, r int32
	var aG, aH, d int32
	_, _ = ap, az
	V = m.G0
	c = V - 80
	m.G0 = c
	if l1 == 0 {
		d = l0
		goto a
	}
	if l3 == 0 {
		d = l0
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&17 != 0 {
		d = l0
		goto a
	}
	e = l1 + l2<<1
	if l3 < 0 {
		goto j
	}
	b = l3
	g = s
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = base.I32_extend16_s(g)
	if v < 0 {
		goto l
	}
	f = v >> 5
m:
	if g&25 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g&2 != 0 {
		goto n
	}
	w = Z
o:
	if w-f < b {
		goto d
	}
	if g&4 != 0 {
		goto p
	}
	p = g
q:
	h = f + b
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h
	if 4 < b {
		l = p
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&2 != 0 {
		goto r
	}
	x = ad
s:
	i = f<<1 + x
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ae)
	if b < 2 {
		goto e
	}
	y = 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint16)(unsafe.Add(a, uint32(i+y))) = uint16(af)
	if b == y {
		goto e
	}
	z = 4
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(i+z))) = uint16(ag)
	if b != z {
		goto e
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*uint16)(unsafe.Add(a, uint32(i+6))) = uint16(ah)
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if h <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	aj = A | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aj)
	d = l0
a:
	m.G0 = c + 80
	return d
j:
	o = 0
u:
	t = o + 2
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+o))))
	if W != 0 {
		o = t
		goto u
	}
	u = (t - 2) >> 1
	if u == 0 {
		d = l0
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	b = u
	g = X
	goto k
l:
	f = Y
	goto m
f:
	if b <= 0 {
		n = l
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto v
	}
	S = aE
w:
	T = f<<1 + S
	if e == T {
		n = l
		goto g
	}
	U = b << 1
	if U != 0 {
		goto x
	}
y:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	n = aF
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if r <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	aH = n | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aH)
	d = l0
	goto a
d:
	B = f + b
	*(*int32)(unsafe.Add(a, uint32(c+76))) = B
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(b < 0)^base.B2i32(B < f) != 0 {
		goto A
	}
	if j&25 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&4 != 0 {
		goto B
	}
	G = 1
C:
	if G == 0 {
		goto c
	}
	if j&2 != 0 {
		goto D
	}
	q = F
E:
	if uint32(e+b<<1) <= uint32(q) {
		goto c
	}
	if uint32(q+f<<1) <= uint32(e) {
		goto c
	}
	ap = Fn26701(m, c+12, e, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H&2 != 0 {
		goto G
	}
	L = aw
H:
	ax = Fn26695(m, l0, L, 0, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = ax
I:
	az = Fn26714(m, c+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	d = N
	goto a
n:
	w = 29
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if ab != 1 {
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	p = ac
	goto q
r:
	x = l0 + 6
	goto s
t:
	ai = A&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	d = l0
	goto a
A:
	if j&4 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ak - 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D - E
	if D != E {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, al-4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
h:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = l0
	goto a
b:
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+76))
	O = 2147483637
	P = k>>2 + 128
	if O-k < P {
		goto J
	}
	Q = k + P
K:
	R = 0
	aB = Fn26702(m, l0, k, Q, 1, R, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		d = l0
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	l = aD
	goto f
B:
	ao = *(*int32)(unsafe.Add(a, uint32(F-4)))
	G = base.B2i32(ao == 1)
	goto C
D:
	q = l0 + 6
	goto E
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ar&4 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = as - 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J - K
	if J != K {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, at-4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
i:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	N = l0
	goto I
G:
	L = c + 18
	goto H
J:
	Q = O
	goto K
v:
	S = l0 + 6
	goto w
x:
	base.MemoryCopy(m, T, e, U)
	goto y
z:
	aG = n&31 | r<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	d = l0
	goto a
}
func Fn26701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	c = Fn26695(m, l0, l1, 0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l0
}
