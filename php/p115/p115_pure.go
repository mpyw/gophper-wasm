//go:build !arm64 && !amd64

package p115

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p114"
	"unsafe"
)

func Fn491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, q, p, P, Q, r, R, d, S, T, U int32
	var V, W, X, Y, Z, aa, ab, s, ac, t, u, ad, e, v, ae, n int32
	var af, ag, w, x, ah, y, c, ai, z, aj, ak, al, am, A, an, B int32
	var ao, C, ap, D, E, aq, f, F, ar, o, as, at, G, H, au, h int32
	var av, aw, i, ax, ay, g, az, I, aA, aB, j, aC, aD, aE, k, aF int32
	var aG, aH, l, aI, aJ int32
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	L = Fn9560(m, K, 8701570, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = 0
	p = Fn526(m, O, 1, q, q, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn15648(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	T = Fn15671(m, d, 0, 64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = Fn16395(m, d, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = Fn15675(m, d, 0, b+24, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < aa {
		goto j
	}
c:
	s = Fn14949(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t == 0 {
		goto l
	}
	e = t
m:
	v = s
n:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+64))
	n = base.I32_rem_s(ae+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n
	af = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if af == n {
		goto o
	}
p:
	w = 2
	*(*int32)(unsafe.Add(a, uint32(e+n<<(uint(w)%32)))) = v
	x = Fn14949(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x != 0 {
		v = x
		goto n
	}
	l = w
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	Fn15645(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15598(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
a:
	return
i:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
q:
	r = 0
	Fn8924(m, r, 2, 8410039, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn9485(m, y&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = c + 16
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = Fn15675(m, d, z, b+24, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al <= 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 1 {
		goto f
	}
	i = Fn9490(m, c, 1, h, 24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ay & -513
	j = i
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aC)+16)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aF != 0 {
		goto t
	}
	Fn11797(m, k+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
h:
	l = 3
	goto b
k:
	l = 2
	goto b
l:
	u = Fn9514(m, 1, 72)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	e = u
	goto m
o:
	ag = base.I32_rem_s(base.I32_extend8_s(n+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ag
	goto p
s:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	C = Fn14949(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D == 0 {
		goto w
	}
	f = D
x:
	F = C
y:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = base.I32_rem_s(ar+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = o
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if as == o {
		goto z
	}
A:
	G = 2
	*(*int32)(unsafe.Add(a, uint32(f+o<<(uint(G)%32)))) = F
	H = Fn14949(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if H != 0 {
		F = H
		goto y
	}
	l = G
	goto b
u:
	Fn27978(m, c)
	a = m.M
	goto d
v:
	l = 2
	goto b
w:
	E = Fn9514(m, 1, 72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	f = E
	goto x
z:
	at = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = at
	goto A
f:
	g = Fn9485(m, h&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	I = h + 1
	if I != 0 {
		goto B
	}
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		j = g
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB - 1
	j = g
	goto g
B:
	base.MemoryCopy(m, g+16, z, I)
	goto C
t:
	Fn9637(m, k, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn9525(m, w, y, z, A, x)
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
	Fn9533(m, 2, 8645888, 0)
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
	aG = Fn9626(m, v, p, p, p, c, g+-4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN == 25637016 {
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
	aS = Fn21654(m, aR, 20014, g+-32)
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
	aV = Fn21654(m, aU, 10015, g+-48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = aV
	goto i
b:
	Fn9622(m, c)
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
	Fn11207(m, i)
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
	Fn11207(m, h)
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
	at = Fn11633(m, v, 0)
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
	Fn8924(m, V, 2, 8902261, V)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ax = Fn21654(m, aw, f, b)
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
	Fn11591(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	F = 3
	Fn9524(m, F, F)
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
	aj = Fn9548(m, u, g+-8, P)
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
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn11591(m, i)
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
	Fn9438(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto h
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn9532(m, 2, 8579397, g+-16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
w:
	X = Fn9469(m)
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
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn11250(m, ae, 8587445, 9)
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
	l = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn11873(m, 8749650, e)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	O = 8675452
z:
	Q = O
	goto r
o:
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
func Fn2183(m *base.Module, l0 int32, l1 int32) {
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
	base.MemoryCopy(m, y+e, int32(20764544), g)
	goto m
a:
	return
n:
	h = g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[O].(func(*base.Module, int32, int32))(m, l1, h+20764544)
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
	base.MemoryCopy(m, B+i, k+20764544, C)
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
func Fn2524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, a7, l, C, a8, D, a9, ba, aj, ak, bb, E, F, c, bc, bd int32
	var al, am, be, G, b, an, H, bf, bg, ao, bh, bi, u, bj, ap, aq int32
	var bk, ar, v, as, bl, bm, at, I, i, bn, au, J, K, av, L, aw int32
	var ax, bo, ay, N, d, bp, w, bq, br, az, n, bs, x, bt, bu, aA int32
	var O, j, bv, bw, aB, P, Q, R, aC, bx, aD, by, S, r, bz, T int32
	var U, V, aE, aF, aG, W, aH, X, aI, Y, bA, e, aJ, g, Z, h int32
	var aK, aL, aM, o, aa, y, bB, p, aN, bC, bD, aO, bE, aP, ab, ac int32
	var ad, ae, aQ, bF, af, aR, ag, k, s, bG, bH, aS, aT, bI, bJ, aU int32
	var q, f, bK, bL, aV, ah, aW, aX, bM, aY, ai, aZ, a0, bN, a1, a2 int32
	var z, A, B, a3, a4, a5, a6, bO int32
	t = 0
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967292 {
		goto r
	}
	D = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 6 {
		goto s
	}
	aj = 1
	ak = Fn9542(m, D, aj)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ak == 0 {
		a1 = D
		a2 = aj
		goto g
	}
	E = ak
t:
	F = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bc == 6 {
		goto u
	}
	al = 2
	am = Fn9542(m, F, al)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if am == 0 {
		a1 = F
		a2 = al
		goto g
	}
	G = am
v:
	b = *(*int32)(unsafe.Add(a, uint32(G)+12))
	an = 9355702
	if C == 2 {
		I = an
		goto e
	}
	H = l0 + 80
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bf == 4 {
		goto w
	}
	ao = 3
	bh = Fn9548(m, H, l+12, ao)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto h
	}
	z = H
	A = ao
	B = 0
f:
	a3 = z
	a4 = A
	a5 = B
	a6 = 9
x:
	Fn9525(m, a6, a4, 0, a5, a3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
r:
	Fn9524(m, 2, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		a3 = t
		a4 = t
		a5 = t
		a6 = 1
		goto x
	}
a:
	return
g:
	z = a1
	A = a2
	B = 4
	goto f
s:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ba
	goto t
u:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	G = bd
	goto v
e:
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if i == -2147483648 {
		goto i
	}
	if 0 <= i {
		goto y
	}
	if 0-i <= c {
		goto j
	}
i:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
h:
	if C != 4 {
		I = an
		goto e
	}
	u = l0 + 96
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bj != 6 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != 0 {
		v = ar
		goto k
	}
	at = 0
A:
	I = at + 16
	goto e
w:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bg
	goto h
k:
	as = 16
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = Fn27955(m, v+as)
	a = m.M
	if bl == bm {
		at = v
		goto A
	}
	z = u
	A = 4
	B = as
	goto f
z:
	ap = 4
	aq = Fn9542(m, u, ap)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aq != 0 {
		v = aq
		goto k
	}
	z = u
	A = ap
	B = 16
	goto f
j:
	au = 16
	J = G + au
	K = E + au
	av = 0
	if c == av {
		goto B
	}
	L = av
C:
	aw = K + L
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if ax < 0 {
		goto l
	}
	if ax == 13 {
		goto D
	}
E:
	ay = L + 1
	if c != ay {
		L = ay
		goto C
	}
	N = c
m:
	if N < 0 {
		goto n
	}
	d = Fn9495(m, J, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if b != 0 {
		goto F
	}
G:
	n = Fn9495(m, K, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if c != 0 {
		goto H
	}
I:
	O = i>>31&c + i
	j = n + O
	switch b {
	case 0:
		f = j
		goto b
	case 1:
		goto J
	default:
	}
	aB = c - O
	if uint32(aB) < uint32(b) {
		goto K
	}
	P = c + n
	if base.B2i32(1023 < uint32(aB))&base.B2i32(9 <= uint32(b)) == 0 {
		goto L
	}
	Y = 0
	bA = m.G0
	e = bA - 1024
	m.G0 = e
	aJ = b - 1
	if uint32(P-j) <= uint32(aJ) {
		goto M
	}
	g = b + 1
	Z = -1024
N:
	h = e + Z
	*(*int32)(unsafe.Add(a, uint32(h+1052))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1048))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1044))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1036))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1032))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1028))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1024))) = g
	aK = Z + 32
	if aK != 0 {
		Z = aK
		goto N
	}
	aL = 3
	aM = b & aL
	if uint32(aL) <= uint32(aJ) {
		goto O
	}
	ac = Y
P:
	ad = b - ac
	ae = d + ac
	aQ = aM
Q:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*int32)(unsafe.Add(a, uint32(e+bF<<2))) = ad
	af = 1
	aR = aQ - af
	if aR != 0 {
		ad = ad - af
		ae = ae + af
		aQ = aR
		goto Q
	}
R:
	ag = P - b
	if uint32(ag) < uint32(j) {
		goto S
	}
	k = j
T:
	s = 0
U:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k+s))))
	if bG != bH {
		goto V
	}
	aS = s + 1
	if b != aS {
		s = aS
		goto U
	}
	q = k
d:
	m.G0 = e + 1024
	f = q
b:
	Fn9438(m, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if f != 0 {
		goto W
	}
	aV = 0
	if b == aV {
		goto X
	}
	ah = aV
Y:
	aW = J + ah
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if aX < 0 {
		goto o
	}
	if aX == 13 {
		goto Z
	}
aa:
	aY = ah + 1
	if b != aY {
		ah = aY
		goto Y
	}
	ai = b
p:
	if ai < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
y:
	if c < i {
		goto i
	}
	goto j
n:
	aZ = 0
	a0 = Fn2538(m, K, c, J, b, i, aZ, 1, aZ, I)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 <= a0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
B:
	N = c
	goto m
l:
	N = -1
	goto m
D:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	if bo == 10 {
		goto l
	}
	goto E
F:
	w = d
ac:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(br)
	az = w + 1
	if uint32(az) < uint32(d+b) {
		w = az
		goto ac
	}
	goto G
H:
	x = n
ad:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bu)
	aA = x + 1
	if uint32(aA) < uint32(n+c) {
		x = aA
		goto ad
	}
	goto I
J:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	bw = Fn27941(m, j, bv, c-O)
	a = m.M
	f = bw
	goto b
K:
	f = 0
	goto b
L:
	Q = P - b
	if uint32(Q) < uint32(j) {
		goto ae
	}
	R = 1
	aC = b - 2
	bx = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aD = b - R
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+aD))))
	S = j
af:
	r = Fn27941(m, S, bx, Q+R-S)
	a = m.M
	if r == 0 {
		goto ag
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r+aD))))
	if bz == by {
		goto ah
	}
ai:
	aI = r + 1
	if uint32(aI) <= uint32(Q) {
		S = aI
		goto af
	}
	f = 0
	goto b
ae:
	f = 0
	goto b
ag:
	f = 0
	goto b
ah:
	T = 0
	if aC == T {
		X = T
		goto q
	}
	U = d + R
	V = r + 1
	aE = aC
aj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aF == aG {
		goto ak
	}
	X = aF - aG
q:
	if X == 0 {
		f = r
		goto b
	}
	goto ai
ak:
	W = 1
	aH = aE - W
	if aH != 0 {
		U = U + W
		V = V + W
		aE = aH
		goto aj
	}
	X = T
	goto q
M:
	q = Y
	goto d
O:
	o = b
	aa = Y
al:
	y = d + aa
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	p = 2
	*(*int32)(unsafe.Add(a, uint32(e+bB<<(uint(p)%32)))) = o
	aN = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(y+aN))))
	*(*int32)(unsafe.Add(a, uint32(e+bC<<(uint(p)%32)))) = o - aN
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
	*(*int32)(unsafe.Add(a, uint32(e+bD<<(uint(p)%32)))) = o - p
	aO = 3
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(y+aO))))
	*(*int32)(unsafe.Add(a, uint32(e+bE<<(uint(p)%32)))) = o - aO
	aP = 4
	ab = aa + aP
	if b&-4 != ab {
		o = o - aP
		aa = ab
		goto al
	}
	if aM == 0 {
		goto R
	}
	ac = ab
	goto P
S:
	q = 0
	goto d
am:
	q = aT
	goto d
V:
	if b == s {
		goto an
	}
	aT = 0
	if k == ag {
		q = aT
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+bI<<2)))
	aU = k + bJ
	if uint32(aU) <= uint32(ag) {
		k = aU
		goto T
	}
	goto am
an:
	q = k
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - n
	goto c
X:
	ai = b
	goto p
o:
	ai = -1
	goto p
Z:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	if bM == 10 {
		goto o
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	goto c
}
func Fn2591(m *base.Module, l0 int32, l1 int32) {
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
	E = 24307284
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
	I = Fn9542(m, s, H)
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
	Fn9525(m, Q, T, 0, S, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	ba = Fn26647(m, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn26647(m, b+80)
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
	aw = Fn2390(m, b+80, t+16, av, b+12)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = aZ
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
	a5 = Fn2365(m, C, B, b+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[6])) = a7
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
	Fn9524(m, G, 2)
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
	L = Fn9542(m, u, K)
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
	Fn2376(m, ay, 9173265)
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
	d = Fn26805(m, 0, 8545125, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26792(m, d, 8545112, d, e)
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
	aK = Fn26907(m, w, Z, p, n+12)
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
	aM = Fn26792(m, d, ae, d, c+156)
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
	f = Fn26794(m, d, v, c+12, c+156)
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
	Fn23932(m, j, f, (A-f)>>1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	Fn26767(m, d)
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
	Fn26399(m, y<<1+ad, w, p)
	a = m.M
	goto K
Q:
	ad = b + 86
	goto R
g:
	aT = Fn26794(m, d, 9204158, c+12, e)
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
	Fn23932(m, j, aT, aW)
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
	Fn23932(m, j, f, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
s:
	Fn2372(m, 0, 8816656)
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
	Fn2376(m, 1, 8816631)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	Fn2372(m, 0, 9164043)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, 0)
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
	ae = Fn9627(m, z, b+16, A, b+108)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto k
	}
	Fn9622(m, A)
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
	ak = Fn9548(m, p, b+12, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9525(m, 9, 4, am, 0, p)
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
	Fn9524(m, 3, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
g:
	Fn9525(m, 9, R, 0, 28, Q)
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
	X = Fn9555(m, k, b+100, b+92, w)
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
	ab = Fn9555(m, l, b+96, b+88, y)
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
	Fn9525(m, B, 3, o, C, z)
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
	aq = Fn2850(m, b+108, ao, ap)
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
	ax = Fn26499(m, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = r + az
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto y
	}
	N = q
	O = r
z:
	aM = Fn26508(m, O, N, d, 2015, g, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[6])) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aP {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = Fn2850(m, b+104, as, at)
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
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	N = t
	O = aL
	goto z
C:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(d) <= uint32(s) {
		goto G
	}
	aC = Fn26508(m, I, h, s, 2015, g, e)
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
	aA = Fn26508(m, I, h, d, 2015, g, e)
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
	aH = Fn26510(m, c, i, K, g, e)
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
	aF = Fn26510(m, c, i, d, g, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
A:
	P = 0
	Fn2372(m, P, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(as)
	at = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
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
	Fn3114(m, L, l1, 17)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(J)
	K = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2520
	b = l1 + 1
	goto b
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = w - o + 4099
	g = Fn3530(m, o, x)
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
	Fn3365(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = Q
	goto q
r:
	Fn3366(m, l0)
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
	i = Fn3530(m, r, B)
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
	Fn3114(m, ad, ae, 13)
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
	Fn3365(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = ai
	goto x
y:
	Fn3366(m, l0)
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
	k = Fn3530(m, u, F)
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
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = Fn3513(m, l0, l1)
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
	aP = Fn3513(m, l0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	c = aP
	goto a
c:
	Fn3467(m, l0, l1, 11)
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
	Fn3467(m, l0, l1, 23)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = 1
	goto a
q:
	w = 1
	Fn3467(m, l0, l1, w)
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
	Fn3467(m, l0, l1, 23)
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
	Fn3467(m, l0, l1, 23)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = 1
	goto a
k:
	aH = Fn3505(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	goto a
n:
	aC = Fn3470(m, l0, l1, 2)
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
	aA = Fn3505(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = aA
	goto a
m:
	aw = Fn3476(m, l0, l1, 0)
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
	D = Fn3474(m, l0, b)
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
	Fn3467(m, l0, l1, 23)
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
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	D = Fn9542(m, s, C)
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
	F = Fn9542(m, t, E)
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
	b = Fn3616(m, l, 4)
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
	Fn9525(m, ag, af, 0, ae, ad)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return
k:
	Fn9524(m, 2, 4)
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
	K = Fn9545(m, J, I)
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
	P = Fn9542(m, v, O)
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
	au = Fn3619(m, k, u, b, S, base.B2i32(Q == S))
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
	as = Fn3622(m, base.B2i32(Q == R), k, u, R, b)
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
	if b == 22404112 {
		goto i
	}
	if uint32(d) < uint32(c) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aE = Fn3626(m, o, c, 0, d, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
	goto b
A:
	if b == 22404112 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[11])))
	f = aD
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	f = ay
	goto b
G:
	e = w
	goto H
I:
	p = Fn9488(m, e, 1, 24)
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
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aO = Fn3626(m, o, c, d, -1, b)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[11])))
	i = aN
	goto d
N:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	i = aJ
	goto d
O:
	g = X
	goto P
Q:
	q = Fn9488(m, g, 1, 24)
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
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	K = x<<1 + 22055104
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
	K = i<<1 + 22135966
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
	G = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[12]))))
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
	R = int32(*(*uint16)(unsafe.Add(c, uint32(r<<1)+uint32(_consts[13]))))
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
	k = 22489248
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
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bo, c, d, b, bp, l, K, ai, bq, br, bs, aj, bt, ak, bu int32
	var al, am, t, bv, bw, an, L, f, bx, by, bz, bA, u, v, ao, n int32
	var ap, bB, bC, bD, aq, bE, ar, bF, as, at, w, bG, bH, au, N, o int32
	var bI, bJ, bK, av, p, O, aw, bL, bM, ax, bN, ay, bO, az, aA, x int32
	var bP, bQ, aB, P, y, bR, Q, q, R, bS, bT, aC, bU, aD, bV, aE int32
	var aF, z, bW, bX, aG, S, A, aH, aI, bY, bZ, b0, aJ, aK, B, aL int32
	var aM, aN, C, b1, aO, b2, b3, b4, b5, b6, aP, b7, b8, aQ, b9, ca int32
	var cb, r, T, aR, cc, cd, ce, aS, cf, aT, cg, aU, aV, D, ch, ci int32
	var aW, U, g, cj, ck, cl, cm, V, cn, s, W, aX, co, cp, aY, cq int32
	var aZ, cr, a0, a1, E, cs, ct, a2, X, h, cu, cv, cw, cx, Y, a3 int32
	var cy, cz, cA, cB, a4, cC, cD, F, i, cE, a5, a6, Z, a7, a8, aa int32
	var a9, ba, ab, bb, e, j, G, bc, bd, be, ac, bf, bg, ad, H, bh int32
	var ae, I, J, af, bi, bj, bk, bl, cF, cG, cH, ag, bm, cI, bn, cJ int32
	var cK, k int32
	_, _ = b9, cJ
	ah = 0
	bo = m.G0
	c = bo - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9493(m, 1, 52)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22761632
	if l3 != 0 {
		goto I
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(b0)
	aJ = ah
	aK = b + 50
J:
	B = aJ
	aL = 0
	aM = aK
	aN = d + 52
K:
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if C < 0 {
		goto L
	}
	if B&base.B2i32(C != 0) != 0 {
		goto M
	}
	if C != 0 {
		goto N
	}
O:
	if B == 0 {
		goto k
	}
l:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(b6)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aP != 0 {
		goto P
	}
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	b9 = Fn11843(m, b+12, 0, 8421474, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
m:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	cB = cA & 65523
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cB)
	a4 = 1
R:
	cC = Fn4413(m, l2, l1, c+44)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	switch cC + 1 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cG&64 != 0 {
		ag = l1
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cH + 1
	ag = l1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	if a4 != 0 {
		goto U
	}
	bm = 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = cI + bm
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	cJ = Fn11843(m, b+16, 0, 8421460, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	k = bm
b:
	m.G0 = c + 48
	return k
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = 8952678
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	cz = cy&65523 | 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cz)
	a4 = a3
	goto R
p:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = 20
	aR = 0
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cc&4 != 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+(cg|T)<<2)))
	if aU == -1 {
		U = aR
		goto e
	}
	aV = aU
W:
	D = aV + aT
	ch = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ch != T {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ci != 0 {
		goto q
	}
	g = D
r:
	if g == 0 {
		V = cb
		goto s
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cj == 4 {
		goto X
	}
	cl = Fn11633(m, g, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	V = cl
s:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = 1000
	aX = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if co&4 != 0 {
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(cr|W)<<2)))
	if a0 == -1 {
		X = aX
		goto f
	}
	a1 = a0
Z:
	E = a1 + aZ
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cs != W {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ct != 0 {
		goto t
	}
	h = E
u:
	if h == 0 {
		Y = cn
		goto v
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cu == 4 {
		goto aa
	}
	cw = Fn11633(m, h, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Y = cw
v:
	if V == 1 {
		goto m
	}
	a3 = base.B2i32(Y == 1)
	goto o
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if u != 1 {
		goto p
	}
	goto l
I:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = 10
	ai = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bq&4 != 0 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+(bu|K)<<2)))
	if al == -1 {
		L = ai
		goto g
	}
	am = al
ac:
	t = am + ak
	bv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bv != K {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bw != 0 {
		goto x
	}
	f = t
y:
	if f == 0 {
		u = ah
		goto z
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bx == 4 {
		goto ad
	}
	bz = Fn11633(m, f, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	u = bz
z:
	v = 1
	ao = base.B2i32(u == v)
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bB&4 != 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar+(bF|v)<<2)))
	if as == -1 {
		N = ap
		goto h
	}
	at = as
af:
	w = at + ar
	bG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bG != v {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bH != 0 {
		goto A
	}
	o = w
B:
	if o != 0 {
		goto ag
	}
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(bK)
	av = b + 50
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = 1002
	aw = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bL&4 != 0 {
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+(bO|O)<<2)))
	if az == -1 {
		P = aw
		goto i
	}
	aA = az
aj:
	x = aA + ay
	bP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bP != O {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if bQ != 0 {
		goto C
	}
	y = x
D:
	if y != 0 {
		aH = av
		aI = y
		goto E
	}
	if o == 0 {
		aJ = ao
		aK = av
		goto J
	}
	goto w
g:
	f = L
	goto y
ab:
	br = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(K) < uint32(br) {
		goto ak
	}
al:
	f = 0
	goto y
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aj = bs + 160
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bt != 0 {
		L = aj
		goto g
	}
	goto al
am:
	L = ai
	goto g
x:
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if an != -1 {
		am = an
		goto ac
	}
	goto am
ad:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	u = by
	goto z
E:
	bY = Fn4338(m, c+40, aI)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto an
	}
	B = ao
	aL = 1
	aM = aH
	aN = c + 40
	goto K
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(base.B2i32(bR == Q))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = 1002
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bS&4 != 0 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+(bV|R)<<2)))
	if aE == -1 {
		S = Q
		goto j
	}
	aF = aE
aq:
	z = aF + aD
	bW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bW != R {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bX != 0 {
		goto F
	}
	A = z
G:
	if A == 0 {
		goto w
	}
	aH = b + 50
	aI = A
	goto E
h:
	o = N
	goto B
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(v) < uint32(bC) {
		goto ar
	}
as:
	o = 0
	goto B
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aq = bD + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bE != 0 {
		N = aq
		goto h
	}
	goto as
at:
	N = ap
	goto h
A:
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if au != -1 {
		at = au
		goto af
	}
	goto at
ag:
	bI = Fn4338(m, c+40, o)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto ao
	}
	goto ah
i:
	y = P
	goto D
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(O) < uint32(bM) {
		goto au
	}
av:
	y = 0
	goto D
au:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[14]))))
	if bN != 0 {
		P = ax + 16032
		goto i
	}
	goto av
aw:
	P = aw
	goto i
C:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aB != -1 {
		aA = aB
		goto aj
	}
	goto aw
j:
	A = S
	goto G
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(R) < uint32(bT) {
		goto ax
	}
ay:
	A = 0
	goto G
ax:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[14]))))
	if bU != 0 {
		S = aC + 16032
		goto j
	}
	goto ay
az:
	S = Q
	goto j
F:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aG != -1 {
		aF = aG
		goto aq
	}
	goto az
an:
	k = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2147483647
	Fn11873(m, 8958183, c+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = 0
	goto b
k:
	if l3 != 0 {
		goto p
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if b4 != 0 {
		goto m
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	a3 = b5
	goto o
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if B != 0 {
		goto l
	}
	goto k
M:
	if aL == 0 {
		goto aA
	}
	aO = 0
	Fn11873(m, 9081118, aO)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	k = aO
	goto b
N:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(b3)
	goto O
P:
	Fn9438(m, aP)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto Q
e:
	g = U
	goto r
V:
	cd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(T) < uint32(cd) {
		goto aB
	}
aC:
	g = 0
	goto r
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aS = ce + 320
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if cf != 0 {
		U = aS
		goto e
	}
	goto aC
aD:
	U = aR
	goto e
q:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aW != -1 {
		aV = aW
		goto W
	}
	goto aD
X:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ck
	goto s
f:
	h = X
	goto u
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(W) < uint32(cp) {
		goto aE
	}
aF:
	h = 0
	goto u
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[15]))))
	if cq != 0 {
		X = aY + 16000
		goto f
	}
	goto aF
aG:
	X = aX
	goto f
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a2 != -1 {
		a1 = a2
		goto Z
	}
	goto aG
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = cv
	goto v
T:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ag = cF
	goto n
S:
	F = l0 + 32
	i = l2 + 8
	if (i^F)&3 != 0 {
		goto aH
	}
	if i&3 == 0 {
		e = i
		j = F
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a5)
	if a5 == 0 {
		goto c
	}
	a6 = l0 + 33
	Z = l2 + 9
	if Z&3 == 0 {
		goto aI
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	if a7 == 0 {
		goto c
	}
	a8 = l0 + 34
	aa = l2 + 10
	if aa&3 == 0 {
		goto aJ
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	if a9 == 0 {
		goto c
	}
	ba = l0 + 35
	ab = l2 + 11
	if ab&3 == 0 {
		goto aK
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto c
	}
	e = l2 + 12
	j = l0 + 36
d:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = -2139062144
	if (16843008-G|G)&bc != bc {
		ae = e
		I = G
		J = j
		goto H
	}
	bd = e
	be = G
	ac = j
aL:
	*(*int32)(unsafe.Add(a, uint32(ac))) = be
	bf = 4
	bg = ac + bf
	ad = bd + bf
	H = *(*int32)(unsafe.Add(a, uint32(ad)))
	bh = -2139062144
	if (16843008-H|H)&bh == bh {
		bd = ad
		be = H
		ac = bg
		goto aL
	}
	ae = ad
	I = H
	J = bg
H:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
	if I&255 == 0 {
		goto c
	}
	af = ae + 1
	bi = J
aM:
	bj = 1
	bk = bi + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl != 0 {
		af = af + bj
		bi = bk
		goto aM
	}
c:
	k = 0
	goto b
aH:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ae = i
	I = cE
	J = F
	goto H
aI:
	e = Z
	j = a6
	goto d
aJ:
	e = aa
	j = a8
	goto d
aK:
	e = ab
	j = ba
	goto d
U:
	k = 1
	goto b
}
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, b, u, T, v, U, V, W, f, g, X, w, Y, x, h, i int32
	var Z, y, aa, z, j, k, ab, A, ac, B, l, n, ad, C, ae, D int32
	var E, af, o, ag, ah, p, ai, aj, q, ak, al, F, am, an, d, ao int32
	var r, G, H, ap, I, J, aq, ar, as, K, c, at, L, au, N, av int32
	var O, e, aw, P, ax, Q, ay, R, az, s, aA, aB, aC, aD, aE, t int32
	S = m.G0
	b = S - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[16]))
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
	v = Fn4520(m, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	Fn9438(m, v)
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
	o = Fn9469(m)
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
	Fn10032(m, q, ak, al, b+112, 5, b+32, F, F)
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
	d = Fn10019(m)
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
		K = 8710061
	}
J:
	c = K
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 16
	Fn11871(m, 8919825, b)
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
	Fn9438(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	s = 1
f:
	Fn11796(m, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn11796(m, b+96)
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
	f = Fn27955(m, l2)
	a = m.M
	g = Fn9485(m, f&-8+24)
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
	h = Fn27955(m, l3)
	a = m.M
	i = Fn9485(m, h&-8+24)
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
	j = Fn27955(m, l4)
	a = m.M
	k = Fn9485(m, j&-8+24)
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
	l = Fn27955(m, l5)
	a = m.M
	n = Fn9485(m, l&-8+24)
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
	e = Fn10019(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + P
	Fn11873(m, 9106755, b+P)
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
	Fn9438(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
H:
	K = 8704188
	goto J
v:
	c = 8779819
	goto b
u:
	c = 8799752
	goto b
C:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c = 8493834
	goto b
G:
	c = 8894789
	goto b
F:
	c = 8890053
	goto b
z:
	c = 8414624
	goto b
E:
	c = 8837936
	goto b
D:
	c = 8838188
	goto b
B:
	c = 8868385
	goto b
y:
	c = 8757634
	goto b
x:
	c = 8493975
	goto b
w:
	c = 8459706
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
	Fn27978(m, d)
	a = m.M
	goto c
T:
	Fn27978(m, e)
	a = m.M
	goto c
}
func Fn4585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, f, w, k, an, ao, x, y, ap, z, l, aq, ar, A, B, as int32
	var C, D, at, g, c, au, av, h, aw, E, ax, n, o, F, G, H int32
	var i, I, j, J, ay, p, az, aA, aB, q, aC, aD, K, aE, aF, aG int32
	var L, r, aH, aI, N, aJ, aK, O, aL, P, Q, aM, R, S, T, aN int32
	var aO, U, b, V, aP, aQ, W, X, Y, Z, aR, aa, aS, ab, aT, ac int32
	var aU, ad, s, aV, aW, aX, ae, aY, aZ, af, a0, a1, d, a2, ag, ah int32
	var a3, a4, ai, t, a5, a6, u, e, a7, a8, aj, a9, ak, ba, bb, bc int32
	var bd, be, v, bf, al, bg int32
	_ = bd
	am = m.G0
	f = am - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 3 {
		goto n
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 8 {
		goto o
	}
	p = c
p:
	if p == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, aA+16, 0, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
r:
	al = 0
	Fn8924(m, al, 8, 8853225, al)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if d != 0 {
		goto s
	}
	Fn27076(m, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if 7 < uint32(t) {
		goto f
	}
	if int32(1)<<(uint(t)%32)&225 == 0 {
		goto f
	}
	if b == 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if a5 == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+724))
	u = a6
h:
	e = Fn4567(m, u)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8924(m, 0, 2, 8575593, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj&64 != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto v
	}
	Fn9438(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	Fn27076(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if b == 0 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ai = a4
y:
	t = ai
	goto g
z:
	ah = 0
	Fn11869(m, ah, 8479551, ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
i:
	aP = Fn27124(m, b, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto r
	}
	W = 16
	X = U + W
	Y = V + W
	Z = Fn27096(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if Z != 0 {
		goto A
	}
B:
	ad = 0
	s = Fn27101(m, b, Y, X, ad, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aW&2 == 0 {
		d = s
		goto j
	}
	if b == 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ae = aX
D:
	if ae == 0 {
		d = s
		goto j
	}
	Fn27076(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn27062(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 0
	a0 = Fn27101(m, b, Y, X, af, af)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = a0
j:
	if d == 0 {
		goto w
	}
	if d == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = a2
F:
	t = ag
	goto g
k:
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	T = 0
	Fn8924(m, T, 8192, 8910371, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if S == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S-16)))
	U = R
	b = aO
	V = z
	goto i
l:
	r = l0 + 80
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aH == 6 {
		goto G
	}
	N = Fn9542(m, r, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		O = N
		goto m
	}
	Fn9525(m, 9, 3, 0, 4, r)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
H:
	Fn9524(m, 2, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	if w != 2 {
		goto H
	}
	k = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		goto I
	}
	x = 1
	y = Fn9542(m, k, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if y == 0 {
		C = k
		D = x
		goto J
	}
	z = y
K:
	l = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto L
	}
	A = 2
	B = Fn9542(m, l, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B != 0 {
		R = B
		goto k
	}
	C = l
	D = A
J:
	Fn9525(m, 9, D, 0, 4, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
I:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	z = ao
	goto K
a:
	return
L:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	R = ar
	goto k
d:
	q = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 6 {
		goto M
	}
	K = Fn9542(m, q, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if K != 0 {
		L = K
		goto l
	}
	Fn9525(m, 9, 2, 0, 4, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	if c == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if h == c {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aw&1 != 0 {
		goto N
	}
	H = h
O:
	i = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(i == c)
	if i == c {
		j = I
		goto e
	}
	if i != 0 {
		H = i
		goto O
	}
	j = I
e:
	J = j
P:
	if J != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	p = ay
	goto p
N:
	E = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if E == 0 {
		goto Q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = ax
	o = E - 1
R:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = base.B2i32(F == c)
	if F == c {
		j = G
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto R
	}
	j = G
	goto e
Q:
	J = 0
	goto P
q:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
M:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	L = aD
	goto l
m:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(aL-16)))
	if P != 0 {
		U = O
		b = P
		V = L
		goto i
	}
	Q = 0
	Fn11869(m, Q, 8915501, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
G:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	O = aI
	goto m
A:
	aa = Z
S:
	Fn27076(m, aa)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = Fn27096(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto S
	}
	ac = 0
	Fn8924(m, ac, 8, 8438276, ac)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto B
C:
	ae = 1
	goto D
E:
	ag = 7
	goto F
x:
	ai = 1
	goto y
t:
	u = 9327185
	goto h
u:
	u = 9301590
	goto h
v:
	Fn27978(m, e)
	a = m.M
	goto c
s:
	bc = *(*int32)(unsafe.Add(a, _consts[20]))
	bd = Fn9569(m, l1, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(v-12))) = d
	*(*int32)(unsafe.Add(a, uint32(v-16))) = b
	goto b
}
func Fn4722(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn9560(m, ag, 8625957, b - -64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	if G != 0 {
		e = G
		goto f
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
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
	f = Fn4836(m, i, h, J, 2, J)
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
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	as = Fn10001(m, ar, 0, 9279011, b+48)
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
	Fn9438(m, f)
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
	bg = Fn4875(m, bb, bc, bd, be, bf)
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
	Fn9438(m, g)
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
	Fn9438(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = Fn4880(m, b+92)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = Fn10001(m, a4, 0, 8923439, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	aD = 25545332
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto x
	}
	w = Q
y:
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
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
	aJ = Fn27942(m, n+16, c+16, T)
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
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aL != 1 {
		goto m
	}
	aM = 25545656
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto D
	}
	B = W
E:
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	aP = *(*int32)(unsafe.Add(a, _consts[27]))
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
	aS = Fn27942(m, q+16, c+16, Z)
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
	aU = Fn4880(m, b+92)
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
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	aX = Fn10001(m, aW, 0, 8455503, b+16)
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
	Fn9438(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
c:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ax&8 == 0 {
		goto J
	}
K:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ay == 1 {
		goto L
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = Fn4836(m, az, aA, b+88, 2, 0)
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
	k = 9355702
	goto c
J:
	L = Fn11250(m, 25545332, k, j)
	a = m.M
	if L != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto K
L:
	N = Fn11250(m, 25545656, k, j)
	a = m.M
	if N != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto M
x:
	aE = Fn11765(m, c)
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
	aN = Fn11765(m, c)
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
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = Fn10001(m, bk, 0, 8926288, b+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	L = Fn4826(m, d, K, b+76, b+68, x, n, w)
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
	P = Fn4826(m, d, O, b+76, b+68, x, y, y)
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
	U = Fn11843(m, l5, 0, 8439517, b+48)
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
	X = Fn4827(m, d, W, l1, l2, l3, b - -64, b+72)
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
	q = Fn27941(m, j, 122, i)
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
	D = Fn4828(m, l0, l1, l2, l3, e+12, l5)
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
	S = Fn11843(m, l5, 0, 8547748, b+32)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if h&96 == 0 {
		goto e
	}
	if h&128 != 0 {
		goto e
	}
	if z&1 == 0 {
		goto e
	}
	ab = Fn11250(m, g+36, 8629342, 14)
	a = m.M
	if ab != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ad = Fn11843(m, l5, 0, 8778519, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = -1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Z = Fn11843(m, l5, 0, 8538392, b)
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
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
	as = Fn4828(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto b
d:
	t = Fn27941(m, j, 116, i)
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
	G = Fn4828(m, l0, l1, l2, l3, f+12, l5)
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
	ak = Fn11843(m, l5, 4096, 8620733, e)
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
	aq = Fn11843(m, l5, 4096, 8620611, f)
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
func Fn6205(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, F, I, 0, G, H)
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
	g = Fn9655(m, av, aw, 0)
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
	Fn9524(m, 0, B)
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
	Fn11869(m, K, 8491073, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9532(m, 1, 8549143, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[30]))
	a0 = Fn9980(m, aZ, 8676049, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
e:
	aK = 25636348
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[31])) = aM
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
	*(*int32)(unsafe.Add(a, _consts[31])) = aL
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
	Fn9481(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	c = b
	goto c
}
func Fn6311(m *base.Module) int32 {
	a := m.M
	var e, b, G, ak, al, am, u, l, H, an, ao, ap, n, I, aq, J int32
	var K, h, o, ar, as, at, c, L, N, O, au, av, aw, P, ax, Q int32
	var R, ay, az, v, w, aA, S, x, T, p, q, aB, U, aC, aD, V int32
	var y, W, z, r, s, A, X, B, aE, C, aF, aG, Y, aH, D, Z int32
	var aa, ab, i, aI, aJ, aK, aL, ac, aM, ad, aN, aO, aP, aQ, t, aR int32
	var aS, aT, aU, ae, aV, aW, aX, af, aY, aZ, a0, E, F, a1, d, f int32
	var a2, a3, a4, k, a5, a6, j, a7, ag, ah, ai, aj, a8, a9, ba, g int32
	_, _, _ = ay, aF, aS
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = Fn8035(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	al = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if al == 1 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	l = *(*int32)(unsafe.Add(a, uint32(u)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if H&65280 != 0 {
		goto k
	}
	n = l
l:
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if I != 0 {
		goto m
	}
n:
	Fn11796(m, e+-32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8037(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	g = ba
b:
	m.G0 = b - -64
	return g
a:
	return 0
i:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+48)) = uint8(am)
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = ap
	goto l
m:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = 0
	K = I
	h = aq
	o = 0
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ar&4 != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = as
	L = at
	N = o
	O = h + 24
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if au == 0 {
		goto c
	}
	if c == 0 {
		goto s
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if aw != 10 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ax != 7 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto t
	}
	v = R
u:
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(w+(aA|v)<<2)))
	if S == -1 {
		goto v
	}
	x = S + w
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if T == c {
		z = x
		goto e
	}
	p = x
	q = T
w:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != v {
		goto d
	}
	if q == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aC {
		goto d
	}
	aD = Fn27942(m, q+16, c+16, U)
	a = m.M
	if aD == 0 {
		z = p
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto x
	}
	y = V + w
	W = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if W != c {
		p = y
		q = W
		goto w
	}
	z = y
e:
	r = z
f:
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A != 0 {
		goto y
	}
	C = s
z:
	aF = Fn11736(m, e+-8, C, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	D = C
	Z = Y
	aa = aH
A:
	ab = c + 16
	if s != 0 {
		goto B
	}
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = Fn27941(m, ab, 124, aI)
	a = m.M
	if aJ != 0 {
		goto D
	}
	t = D + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(aR) <= uint32(t) {
		goto E
	}
	ae = i
F:
	aV = 124
	*(*uint8)(unsafe.Add(a, uint32(t+ae+15))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = t
	Fn8030(m, e+-8, r, e+-12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	af = K - 1
	if af != 0 {
		J = c
		K = af
		h = O
		o = N
		goto p
	}
	goto n
q:
	c = J
	L = o
	N = o + 1
	O = h + 16
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn8924(m, 0, 2, 8953180, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
t:
	ay = Fn11765(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = az
	goto u
v:
	r = 0
	goto f
x:
	r = 0
	goto f
y:
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = X + s
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(B) < uint32(aE) {
		D = B
		Z = A
		aa = X
		goto A
	}
	C = B
	goto z
B:
	base.MemoryCopy(m, Z+aa+16, ab, s)
	goto C
D:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = aL - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto g
	}
	Fn9438(m, i)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = 0
	Fn8924(m, ad, 2, 9282953, e+-48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn11796(m, e+-32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8037(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = ad
	goto b
E:
	aS = Fn11736(m, e+-8, t, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = aU
	goto F
o:
	F = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+a1)+16)) = uint8(F)
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == F {
		g = F
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a2) <= uint32(f) {
		goto G
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a3&64 != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4 != 1 {
		goto h
	}
	k = Fn9490(m, d, 1, f, 24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6 & -513
	g = k
	goto b
G:
	g = d
	goto b
h:
	j = Fn9485(m, f&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(ag) {
		goto H
	}
	ah = ag
I:
	ai = ah + 1
	if ai != 0 {
		goto J
	}
K:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a8&64 != 0 {
		g = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 - 1
	g = j
	goto b
H:
	ah = f
	goto I
J:
	aj = 16
	base.MemoryCopy(m, j+aj, d+aj, ai)
	goto K
}
func Fn7000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, e, Y, Z, aa, o, ab, ac, ad, ae, f, c, af, z int32
	var ag, p, q, A, B, C, g, D, h, E, ah, ai, aj, r, ak, al int32
	var am, F, an, s, ao, ap, aq, ar, as, G, at, au, i, av, t, aw int32
	var H, ax, I, ay, J, K, az, aA, aB, aC, L, aD, j, u, aE, N int32
	var aF, aG, k, l, v, aH, aI, aJ, aK, aL, O, aM, aN, aO, aP, P int32
	var d, w, aQ, aR, aS, aT, aU, x, aV, aW, aX, aY, Q, aZ, a0, n int32
	var a1, y, a2, R, a3, S, a4, T, U, a5, a6, a7, a8, V int32
	_, _, _ = Z, ac, ak
	W = m.G0
	b = W - 48
	m.G0 = b
	Fn6971(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 < e {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1-e < o {
		goto f
	}
	if o == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = Fn10001(m, ab, 0, 8953781, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
	Z = Fn10001(m, Y, 0, 8954061, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ae == l1 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	if f != c {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn6971(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	ak = Fn11432(m, ai, aj, r, 8722341, 4, r, 1, b+32, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if F != -1 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	Fn6971(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int32)(unsafe.Add(a, uint32(G)+64))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i = m.T0[au].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	if H&65280 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(I)+64))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if J != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto b
	}
	Fn6971(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	n = m.T0[a0].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	if R&65280 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	T = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if T != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a8
	V = 4
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = V
	goto b
j:
	d = l0 + 24
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if L <= l1 {
		k = L
		goto d
	}
	Fn6971(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == j {
		k = j
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+64))
	N = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if N == 0 {
		k = j
		goto d
	}
	m.T0[N].(func(*base.Module, int32))(m, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = aG
d:
	l = l0 + 24
	if l1 <= k {
		d = l
		goto c
	}
s:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		d = l
		goto c
	}
	Fn6971(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(O)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	m.T0[aN].(func(*base.Module, int32))(m, O)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = aP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = P
	if P < l1 {
		goto s
	}
	d = l
	goto c
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if af&1 != 0 {
		goto t
	}
	C = f
u:
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == c)
	if g == c {
		h = D
		goto e
	}
	if g != 0 {
		C = g
		goto u
	}
	h = D
e:
	E = h
v:
	if E == 0 {
		goto r
	}
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if z == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+288))
	p = ag
	q = z - 1
x:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = base.B2i32(A == c)
	if A == c {
		h = B
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto x
	}
	h = B
	goto e
w:
	E = 0
	goto v
m:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if F <= l1-an {
		goto b
	}
	goto n
o:
	K = l0 + 48
	m.T0[J].(func(*base.Module, int32, int32))(m, I, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if aA == 0 {
		goto b
	}
	Fn11796(m, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto b
p:
	U = l0 + 48
	m.T0[T].(func(*base.Module, int32, int32))(m, S, U)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a6 == 0 {
		goto b
	}
	Fn11796(m, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	V = 0
	goto q
}
func Fn7159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	H = 25552272
	A = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[37])) = z
	I = 25552280
	B = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = z
	J = 25552288
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(d)
	ab = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[46]))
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
	Q = Fn9627(m, u, 25552224, 25552272, b)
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
	Fn9525(m, r, o, q, n, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[41])) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[42])) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[43])) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[44])) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[45])) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[46])) = am
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	D = 32
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(D)%64)
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(D)%64)
c:
	m.G0 = b - -64
	return
i:
	Fn9622(m, 25552272)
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
	e = Fn11278(m, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(W) <= 1 {
		goto o
	}
	Fn11339(m, e, l2, l3)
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
	Fn11796(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	F = 32
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(F)%64)
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[41])) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[42])) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[43])) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[44])) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[45])) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[46])) = az
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(F)%64)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
e:
	s = 2
	Fn9524(m, s, s)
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
	*(*int64)(unsafe.Add(a, _consts[41])) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[42])) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[43])) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[44])) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[45])) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[46])) = as
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	E = 32
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_extend_i32_u(j) | base.I64_extend_i32_u(h)<<(uint(E)%64)
	*(*int64)(unsafe.Add(a, _consts[38])) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(g)<<(uint(E)%64)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
o:
	Fn11338(m, e, 309, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7186(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn9548(m, k, b+12, y)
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
	Fn9525(m, t, v, X, X, u)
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
	Fn9524(m, x, x)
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
	ag = Fn9548(m, l, b+8, A)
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
	Fn9533(m, 2, 9211118, 0)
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
	h = Fn11257(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	aw = Fn11261(m, h, 0, 1)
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
	aE = Fn11299(m, T, aD, i)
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
	aI = Fn11301(m, aH, i)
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
	Fn11869(m, B, 8929435, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	g = Fn11257(m, e+n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	C = 1
	al = Fn11261(m, g, C, C)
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
	Fn9438(m, g)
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
	Fn9438(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ap, aq, n, ar, as, L, at, N, o, O, c, au, av, aw, j int32
	var d, P, Q, ax, ay, e, R, x, S, az, T, y, U, p, q, aA int32
	var V, aB, aC, W, z, X, A, f, Y, aD, aE, aF, aG, Z, aH, aI int32
	var aJ, aa, aK, ab, aL, ac, ad, r, aM, aN, ae, B, g, af, aO, aP int32
	var aQ, aR, C, aS, b, s, t, D, aT, aU, aV, aW, aX, aY, u, aZ int32
	var ag, a0, a1, h, a2, a3, ah, a4, a5, E, a6, a7, a8, ai, a9, v int32
	var l, ba, bb, bc, bd, be, bf, aj, bg, F, bh, bi, bj, ak, bk, bl int32
	var bm, bn, al, bo, bp, am, bq, i, br, k, G, bs, H, bt, an, bu int32
	var I, J, ao, K, bv int32
	var bw int64
	w = 0
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < w {
		goto t
	}
	n = m.G0
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(n) <= uint32(ar) {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L != 0 {
		goto v
	}
w:
	m.G0 = n
	K = 1
k:
	bv = m.G0
	m.G0 = bv + 32
	return K
t:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = n
	K = 0
	goto k
u:
	Fn10088(m)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto l
	}
a:
	return 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = w
	o = w
	O = L
	c = at
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au&4 != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = aw
	d = av
	P = o
	Q = c + 24
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ax {
	case 0:
		goto c
	default:
		e = c
	case 10:
		goto A
	}
B:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if d != 0 {
		goto C
	}
	if R&255 != 7 {
		goto e
	}
	Z = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aH&4 != 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+(aL|j)<<2)))
	if ac == -1 {
		B = Z
		goto f
	}
	ad = ac
E:
	r = ad + ab
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aM != j {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aN != 0 {
		goto m
	}
	g = r
n:
	if g == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch af - 7 {
	case 0:
		b = g
		s = af
		t = 0
		D = g
		goto g
	default:
	case 3:
		goto F
	}
e:
	aQ = Fn11302(m, l0, j, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = aQ
G:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if br == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bs != 10 {
		goto H
	}
	if G != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if an&65280 == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	I = bu
	J = H
o:
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
c:
	ao = O - 1
	if ao != 0 {
		N = d
		o = P
		O = ao
		c = Q
		goto x
	}
	goto w
y:
	j = o
	d = N
	P = o + 1
	Q = c + 16
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	e = ay + 8
	goto B
g:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if aU&32 != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if aW&32 != 0 {
		goto p
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 10 {
		goto J
	}
	if t == 0 {
		v = s
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY != u {
		h = u
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ&1 == 0 {
		h = u
		goto h
	}
p:
	ag = 0
	Fn11869(m, ag, 8905902, ag)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.G0 = n
	K = 0
	goto k
q:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	b = C
	s = 10
	t = 1
	D = aS + 8
	goto g
C:
	if R&255 != 7 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(S|az)<<2)))
	if T == -1 {
		goto K
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == d {
		A = y
		goto r
	}
	p = y
	q = U
L:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aA != S {
		goto j
	}
	if q == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != aB {
		goto j
	}
	aC = Fn27942(m, q+16, d+16, V)
	a = m.M
	if aC == 0 {
		A = p
		goto r
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == -1 {
		goto M
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != d {
		p = z
		q = X
		goto L
	}
	A = z
r:
	f = A
s:
	if f == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Y - 7 {
	case 0:
		b = f
		s = Y
		t = 0
		D = f
		goto g
	default:
	case 3:
		goto N
	}
i:
	aF = Fn11285(m, l0, d, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	i = aF
	goto G
K:
	f = 0
	goto s
M:
	f = 0
	goto s
N:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if aE == 7 {
		C = f
		goto q
	}
	goto i
f:
	g = B
	goto n
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) < uint32(aI) {
		goto O
	}
P:
	g = 0
	goto n
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = aJ + j<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aK != 0 {
		B = aa
		goto f
	}
	goto P
Q:
	B = Z
	goto f
m:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ae != -1 {
		ad = ae
		goto E
	}
	goto Q
F:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if aP == 7 {
		C = g
		goto q
	}
	goto e
b:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bf != 0 {
		goto R
	}
S:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bh != 0 {
		goto T
	}
	ak = F
U:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = Fn7199(m, bk, ak)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bn != 0 {
		goto V
	}
W:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bp != 0 {
		goto X
	}
Y:
	if bl != 0 {
		goto c
	}
	goto l
d:
	if v&255 != 7 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ba) < 2 {
		goto b
	}
	bb = Fn11278(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bd&64 != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = be - 1
	goto b
h:
	bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah == 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E&255 == 7 {
		goto aa
	}
	if E&65280 == 0 {
		v = E
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9 + 1
	goto b
J:
	if t == 0 {
		v = s
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	h = a1
	goto h
Z:
	Fn9481(m, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = a5
	goto d
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = Fn11278(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	goto b
R:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bg | 32
	goto S
T:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bi | 32
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = bj
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo & -33
	goto W
X:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bq & -33
	goto Y
H:
	I = G
	J = k
	goto o
I:
	I = G
	J = k
	goto o
}
func Fn7386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b9, av, f, aw, ax, ca, h, cb, ay, az, cc, aA, cd, i, aB int32
	var aC, ce, aD, k, l, cf, cg, aE, aF, ch, n, o, p, aG, aH, aI int32
	var aJ, ci, b, cj, aK, aL, aM, aN, q, r, aO, ck, aP, cl, aQ, s int32
	var aR, t, cm, u, aS, aT, aU, v, w, aV, cn, aW, co, aX, x, aY int32
	var y, aZ, a0, a1, z, A, a2, cp, a3, cq, a4, B, a5, C, cr, j int32
	var a6, a7, D, E, a8, cs, a9, ct, ba, F, bb, G, bc, d, bd, H int32
	var I, be, cu, bf, cv, bg, J, bh, K, bi, bj, L, N, bk, cw, bl int32
	var cx, bm, O, bn, P, bo, bp, Q, R, bq, cy, br, cz, bs, S, bt int32
	var T, bu, bv, U, V, bw, cA, bx, cB, by, W, bz, X, cC, e, bA int32
	var bB, bC, Y, Z, bD, cD, bE, cE, bF, aa, bG, ab, cF, ac, bH, bI int32
	var ad, ae, bJ, cG, bK, cH, bL, af, bM, ag, cI, ah, bN, bO, ai, aj int32
	var bP, cJ, bQ, cK, bR, ak, bS, al, cL, am, bT, bU, an, ao, bV, cM int32
	var bW, cN, bX, ap, bY, aq, cO, bZ, b0, b1, ar, as, b2, cP, b3, cQ int32
	var b4, at, b5, au, c, cR, b6, b7, b8, cS int32
	g = 0
	b9 = m.G0
	av = 65536
	f = b9 - av
	m.G0 = f
	base.MemoryFill(m, f, g, av)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aw-3) <= 4294967293 {
		goto x
	}
	h = l0 + 48
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cb != 6 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA != 0 {
		i = aA
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, 12))
	aD = 0
	k = cd
z:
	if aw == 1 {
		goto A
	}
	l = l0 - -64
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cf == 6 {
		goto B
	}
	aE = 2
	aF = Fn9542(m, l, aE)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if aF != 0 {
		b = aF
		goto f
	}
	n = l
	o = aE
	p = 4
g:
	aG = 9
	aH = n
	aI = o
	aJ = p
C:
	Fn9525(m, aG, aI, 0, aJ, aH)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
d:
	m.G0 = f + 65536
	return
h:
	Fn9533(m, 2, 8813645, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	goto d
a:
	cR = Fn12071(m, aD+16, c, f)
	a = m.M
	if cR < 0 {
		goto D
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	b7 = 8
	if (b6<<(uint(b7)%32)|int32(uint32(b6)>>(uint(b7)%32)))&65535 != 0 {
		goto E
	}
	b8 = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b8
	goto d
G:
	if b == 0 {
		c = 15
		goto a
	}
	aK = 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == aK {
		goto H
	}
	u = aL
I:
	aS = 2
	if u != aS {
		j = u
		goto i
	}
	aT = b + 16
	aU = 9042266
	if aT == aU {
		goto J
	}
	v = aT
	w = aU
	aV = 2
K:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[5]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[5]))))
	if aW == aX {
		goto L
	}
	y = aW - aX
j:
	if y == 0 {
		c = aS
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aZ != 2 {
		j = aZ
		goto i
	}
	a0 = b + 16
	a1 = 9012794
	if a0 == a1 {
		goto M
	}
	z = a0
	A = a1
	a2 = 2
N:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[5]))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[5]))))
	if a3 == a4 {
		goto O
	}
	C = a3 - a4
k:
	if C == 0 {
		c = 15
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = cr
i:
	if j != 3 {
		e = j
		goto c
	}
	a6 = b + 16
	a7 = 9052494
	if a6 == a7 {
		goto P
	}
	D = a6
	E = a7
	a8 = 3
Q:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[5]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[5]))))
	if a9 == ba {
		goto R
	}
	G = a9 - ba
l:
	if G == 0 {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bc != 3 {
		e = bc
		goto c
	}
	d = b + 16
	bd = 9008545
	if d == bd {
		goto T
	}
	H = d
	I = bd
	be = 3
U:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[5]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[5]))))
	if bf == bg {
		goto V
	}
	K = bf - bg
m:
	if K == 0 {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bi != 3 {
		e = bi
		goto c
	}
	bj = 9132990
	if d == bj {
		goto X
	}
	L = d
	N = bj
	bk = 3
Y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[5]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[5]))))
	if bl == bm {
		goto Z
	}
	P = bl - bm
n:
	if P == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bo != 3 {
		e = bo
		goto c
	}
	bp = 9136039
	if d == bp {
		goto ab
	}
	Q = d
	R = bp
	bq = 3
ac:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[5]))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[5]))))
	if br == bs {
		goto ad
	}
	T = br - bs
o:
	if T == 0 {
		goto ae
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bu != 3 {
		e = bu
		goto c
	}
	bv = 9017869
	if d == bv {
		goto af
	}
	U = d
	V = bv
	bw = 3
ag:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[5]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[5]))))
	if bx == by {
		goto ah
	}
	X = bx - by
p:
	if X == 0 {
		goto ai
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = cC
c:
	bA = 5
	if e == bA {
		goto aj
	}
	ac = e
ak:
	if ac == 4 {
		goto al
	}
	ah = ac
am:
	if ah == 3 {
		goto an
	}
	am = ah
ao:
	if am == 5 {
		goto ap
	}
	bZ = am
aq:
	if bZ != 2 {
		goto h
	}
	b0 = b + 16
	b1 = 9166584
	if b0 == b1 {
		goto ar
	}
	ar = b0
	as = b1
	b2 = 2
as:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[5]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[5]))))
	if b3 == b4 {
		goto at
	}
	au = b3 - b4
q:
	if au != 0 {
		goto h
	}
	c = 38
	goto a
r:
	Fn9538(m, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto d
f:
	if k != 0 {
		goto G
	}
	goto r
A:
	if k == 0 {
		goto r
	}
	c = 15
	goto a
x:
	ax = 1
	Fn9524(m, ax, 2)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		aG = ax
		aH = g
		aI = g
		aJ = g
		goto C
	}
b:
	return
e:
	aB = 16
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = Fn27955(m, i+aB)
	a = m.M
	if aC == ce {
		aD = i
		k = aC
		goto z
	}
	n = h
	o = 1
	p = aB
	goto g
y:
	ay = 1
	az = Fn9542(m, h, ay)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if az != 0 {
		i = az
		goto e
	}
	n = h
	o = ay
	p = 16
	goto g
B:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	b = cg
	goto f
H:
	aM = b + 16
	aN = 9136399
	if aM == aN {
		goto au
	}
	q = aM
	r = aN
	aO = 1
av:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[5]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[5]))))
	if aP == aQ {
		goto aw
	}
	t = aP - aQ
s:
	if t == 0 {
		c = aK
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = cm
	goto I
au:
	t = 0
	goto s
ax:
	t = 0
	goto s
aw:
	s = 1
	aR = aO - s
	if aR != 0 {
		q = q + s
		r = r + s
		aO = aR
		goto av
	}
	goto ax
J:
	y = 0
	goto j
ay:
	y = 0
	goto j
L:
	x = 1
	aY = aV - x
	if aY != 0 {
		v = v + x
		w = w + x
		aV = aY
		goto K
	}
	goto ay
M:
	C = 0
	goto k
az:
	C = 0
	goto k
O:
	B = 1
	a5 = a2 - B
	if a5 != 0 {
		z = z + B
		A = A + B
		a2 = a5
		goto N
	}
	goto az
P:
	G = 0
	goto l
aA:
	G = 0
	goto l
R:
	F = 1
	bb = a8 - F
	if bb != 0 {
		D = D + F
		E = E + F
		a8 = bb
		goto Q
	}
	goto aA
S:
	c = 12
	goto a
T:
	K = 0
	goto m
aB:
	K = 0
	goto m
V:
	J = 1
	bh = be - J
	if bh != 0 {
		H = H + J
		I = I + J
		be = bh
		goto U
	}
	goto aB
W:
	c = 255
	goto a
X:
	P = 0
	goto n
aC:
	P = 0
	goto n
Z:
	O = 1
	bn = bk - O
	if bn != 0 {
		L = L + O
		N = N + O
		bk = bn
		goto Y
	}
	goto aC
aa:
	c = 6
	goto a
ab:
	T = 0
	goto o
aD:
	T = 0
	goto o
ad:
	S = 1
	bt = bq - S
	if bt != 0 {
		Q = Q + S
		R = R + S
		bq = bt
		goto ac
	}
	goto aD
ae:
	c = 257
	goto a
af:
	X = 0
	goto p
aE:
	X = 0
	goto p
ah:
	W = 1
	bz = bw - W
	if bz != 0 {
		U = U + W
		V = V + W
		bw = bz
		goto ag
	}
	goto aE
ai:
	c = 16
	goto a
aj:
	bB = b + 16
	bC = 9111410
	if bB == bC {
		goto aF
	}
	Y = bB
	Z = bC
	bD = 5
aG:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[5]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[5]))))
	if bE == bF {
		goto aH
	}
	ab = bE - bF
t:
	if ab == 0 {
		c = bA
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = cF
	goto ak
aF:
	ab = 0
	goto t
aI:
	ab = 0
	goto t
aH:
	aa = 1
	bG = bD - aa
	if bG != 0 {
		Y = Y + aa
		Z = Z + aa
		bD = bG
		goto aG
	}
	goto aI
al:
	bH = b + 16
	bI = 9136054
	if bH == bI {
		goto aJ
	}
	ad = bH
	ae = bI
	bJ = 4
aK:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[5]))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[5]))))
	if bK == bL {
		goto aL
	}
	ag = bK - bL
u:
	if ag == 0 {
		goto aM
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = cI
	goto am
aJ:
	ag = 0
	goto u
aN:
	ag = 0
	goto u
aL:
	af = 1
	bM = bJ - af
	if bM != 0 {
		ad = ad + af
		ae = ae + af
		bJ = bM
		goto aK
	}
	goto aN
aM:
	c = 28
	goto a
an:
	bN = b + 16
	bO = 9016508
	if bN == bO {
		goto aO
	}
	ai = bN
	aj = bO
	bP = 3
aP:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[5]))))
	if bQ == bR {
		goto aQ
	}
	al = bQ - bR
v:
	if al == 0 {
		goto aR
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = cL
	goto ao
aO:
	al = 0
	goto v
aS:
	al = 0
	goto v
aQ:
	ak = 1
	bS = bP - ak
	if bS != 0 {
		ai = ai + ak
		aj = aj + ak
		bP = bS
		goto aP
	}
	goto aS
aR:
	c = 33
	goto a
ap:
	bT = b + 16
	bU = 9052492
	if bT == bU {
		goto aT
	}
	an = bT
	ao = bU
	bV = 5
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[5]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[5]))))
	if bW == bX {
		goto aV
	}
	aq = bW - bX
w:
	if aq == 0 {
		goto aW
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bZ = cO
	goto aq
aT:
	aq = 0
	goto w
aX:
	aq = 0
	goto w
aV:
	ap = 1
	bY = bV - ap
	if bY != 0 {
		an = an + ap
		ao = ao + ap
		bV = bY
		goto aU
	}
	goto aX
aW:
	c = 35
	goto a
ar:
	au = 0
	goto q
aY:
	au = 0
	goto q
at:
	at = 1
	b5 = b2 - at
	if b5 != 0 {
		ar = ar + at
		as = as + at
		b2 = b5
		goto as
	}
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
E:
	b8 = 3
	goto F
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	Fn11865(m, 1, 8750193, e)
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
	Fn11865(m, 1, 8750193, e+16)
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
	i = Fn9490(m, d, 1, f, 24)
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
	g = Fn9485(m, f&-8+24)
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
func Fn7743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, b, o, N, O, P, Q, R, j, S, T, U, V, k, W int32
	var p, q, X, Y, r, Z, n, g, aa, s, ab, ac, ad, ae, c, af int32
	var t, d, ag, ah, u, l, v, w, x, y, z, A, B, C, D, ai int32
	var aj, E, F, i, ak, al, am, G, an, h, ao, ap, aq, H, ar, as int32
	var I, at, J, au, av, K, aw, ax, ay, az, f int32
	e = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	o = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = Fn27941(m, o, e, N)
	a = m.M
	if O != 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	j = Fn11250(m, l1, 8439227, 4)
	a = m.M
	if j == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if S == 4 {
		goto m
	}
	U = Fn11633(m, j, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = U
n:
	if 4294967267 < uint32(k-32) {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn11873(m, 8961278, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 48
	return f
j:
	Fn11873(m, 8601443, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = e
		goto b
	}
a:
	return 0
d:
	g = Fn9461(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	ab = Fn4936(m, s, 17, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto o
	}
	c = Fn9461(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t < 0 {
		goto c
	}
	d = Fn7280(m, s, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 22 <= uint32(ah) {
		goto p
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	K = av - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
q:
	Fn9438(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	Fn11873(m, 8448346, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 12
	Q = Fn9111(m, b+38, 10, 9272276, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = Q
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = Fn9111(m, b+38, 10, 9272276, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn11250(m, l1, 8473094, 4)
	a = m.M
	if Y == 0 {
		n = q
		goto d
	}
	r = 0
	Fn8924(m, r, 2, 8902058, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = q
	goto d
l:
	p = 12
	goto e
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	k = T
	goto n
o:
	Fn11873(m, 8473053, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = e
	goto b
p:
	u = c + 16
	l = 0
r:
	v = 46
	w = l + d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	switch x - 43 {
	case 0:
		y = v
		goto s
	default:
	case 18:
		goto f
	}
	y = x
s:
	z = l + c
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(y)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(w+17))))
	switch A - 43 {
	case 0:
		B = v
		goto t
	default:
	case 18:
		goto f
	}
	B = A
t:
	*(*uint8)(unsafe.Add(a, uint32(z+17))) = uint8(B)
	C = l + 2
	if C != 22 {
		l = C
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&64 != 0 {
		goto g
	}
	if D&128 != 0 {
		goto u
	}
	Fn9438(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	Fn9438(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(u+F))) = uint8(E)
	i = Fn11778(m, b+38, n, u, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	h = Fn7362(m, o, i+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ap&64 != 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	H = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto i
	}
	Fn9438(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	if h == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 12 < uint32(as) {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I&64 != 0 {
		f = e
		goto b
	}
	if I&128 != 0 {
		goto w
	}
	Fn9438(m, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = e
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto c
	}
	if J&128 == 0 {
		goto q
	}
	Fn27978(m, d)
	a = m.M
	goto c
u:
	Fn27978(m, d)
	a = m.M
	goto g
v:
	f = h
	goto b
w:
	Fn27978(m, h)
	a = m.M
	f = e
	goto b
}
func Fn7778(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn9542(m, u, G)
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
	Fn9525(m, y, z, 0, A, x)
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
	Fn11797(m, l+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 6
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = 0
	t = Fn9276(m, V, ah, 8, aB|1, W, W, s, b+20, b+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9209(m, s)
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
	Fn9438(m, d)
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
	Fn11797(m, k+8)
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
	Fn9208(m)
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
	S = Fn9266(m)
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
	Fn9208(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	ap = Fn11503(m, O, 8435288, ao)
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
	Fn9524(m, F, 5)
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
	ak = Fn9548(m, w, b+24, 4)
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
	Fn9634(m, k, T)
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
	Fn9636(m, l)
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
	X = 8589576
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Fn8924(m, 0, 2, 9232585, b)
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
	Fn11797(m, n+8)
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
	Fn11797(m, o+8)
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
	Fn9634(m, n, aG)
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
	Fn9438(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
z:
	Fn9637(m, o, e)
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
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn9485(m, b&-8+24)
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
	e = Fn9485(m, u&-8+24)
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
func Fn7905(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn9542(m, x, L)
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
	Fn9525(m, P, O, 0, R, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = Fn9485(m, n&-8+24)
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
	aD = Fn27940(m, ad, ae, 8)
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
	Fn9524(m, J, J)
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
	aB = Fn27940(m, d+12, 0, 16)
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
func Fn7916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, ae, b, E, F, af, t, ag, ah, G, H, ai, k, l, I, J int32
	var K, aj, u, v, w, x, ak, n, L, al, am, e, N, O, an, ao int32
	var f, ap, aq, c, y, ar, z, as, A, at, au, av, g, P, aw, Q int32
	var B, o, ax, ay, az, R, aA, S, T, U, V, p, aB, aC, aD, aE int32
	var W, aF, aG, X, aH, Y, aI, Z, C, aJ, aK, aL, aa, q, aM, ab int32
	var r, s, h, d, aN, D, ac, aO, aP, aQ, i, aR, aS, ad, aT int32
	_, _, _ = at, ay, aC
	j = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto j
	}
	t = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto k
	}
	G = 1
	H = Fn9542(m, t, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 0 {
		k = H
		goto g
	}
	u = 9
	v = t
	w = G
	x = 4
h:
	Fn9525(m, u, w, 0, x, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = Fn9485(m, h&-8+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	D = d + 16
	if h != 0 {
		goto m
	}
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(h+D))) = uint8(ac)
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = Fn7917(m, D, aO, s, r, ac)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aR&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = aS - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto e
	}
	Fn9438(m, i)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto l
c:
	ab = 0
	r = ab
	s = ab
	goto b
f:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aM
	s = q + 16
	goto b
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa != 0 {
		q = aa
		goto f
	}
	r = 0
	s = j
	goto b
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if L == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = am
	N = L
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if O != 6 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ap&64 != 0 {
		c = f
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
	c = f
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(z) < uint32(as) {
		g = z
		P = y
		goto t
	}
	A = z
u:
	at = Fn11736(m, b+8, A, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = A
	P = av
t:
	aw = 60
	*(*uint8)(unsafe.Add(a, uint32(g+P+15))) = uint8(aw)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B + g
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ax) <= uint32(o) {
		goto v
	}
	S = g
	T = Q
w:
	if B != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = o
	p = o + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aB) <= uint32(p) {
		goto z
	}
	W = V
A:
	aF = 62
	*(*uint8)(unsafe.Add(a, uint32(p+W+15))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = p
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto d
	}
	if X&128 != 0 {
		goto B
	}
	Fn9438(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	Z = N - 1
	if Z != 0 {
		e = e + (al<<1&8 ^ 24)
		N = Z
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aJ)+16)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aL
	goto f
j:
	F = 1
	Fn9524(m, F, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		u = F
		v = j
		w = j
		x = 0
		goto h
	}
a:
	return
g:
	if E == 1 {
		goto c
	}
	l = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto o
	}
	switch I - 1 {
	case 0:
		r = 0
		s = j
		goto b
	default:
	case 6:
		goto p
	}
	J = 2
	K = Fn9542(m, l, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto f
	}
	u = 9
	v = l
	w = J
	x = 27
	goto h
k:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	k = ah
	goto g
r:
	if O == 0 {
		goto d
	}
	an = Fn11646(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto i
s:
	A = 1
	goto u
v:
	ay = Fn11736(m, b+8, o, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aA
	T = R
	goto w
x:
	U = 16
	base.MemoryCopy(m, S+T+U, c+U, B)
	goto y
z:
	aC = Fn11736(m, b+8, p, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = aE
	goto A
B:
	Fn27978(m, c)
	a = m.M
	goto d
m:
	base.MemoryCopy(m, D, k+16, h)
	goto n
}
func Fn7928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, a3, c, E, a4, F, a5, a6, ag, ah, a7, G, H, w, a8, a9 int32
	var ai, aj, ba, x, b, y, I, bb, bc, ak, bd, be, J, al, bf, am int32
	var bg, bh, r, bi, an, z, K, A, bj, s, t, L, ao, B, bk, j int32
	var k, ap, aq, ar, as, at, au, av, aw, ax, ay, az, C, N, l, aA int32
	var n, aB, bl, bm, O, u, bn, P, Q, R, aC, aD, aE, S, aF, T int32
	var aG, U, bo, d, aH, e, V, f, aI, aJ, aK, o, W, D, bp, p int32
	var aL, bq, br, aM, bs, aN, X, Y, Z, aa, aO, bt, ab, aP, ac, h int32
	var v, bu, bv, aQ, aR, bw, bx, aS, i, aT, aU, aV, aW, g, aX, aY int32
	var ad, ae, af, aZ, a0, a1, a2, by int32
	q = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-5) <= 4294967292 {
		goto j
	}
	F = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto k
	}
	ag = 1
	ah = Fn9542(m, F, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ah == 0 {
		aX = F
		aY = ag
		goto f
	}
	G = ah
l:
	H = l0 - -64
	w = *(*int32)(unsafe.Add(a, uint32(G)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 == 6 {
		goto m
	}
	ai = 2
	aj = Fn9542(m, H, ai)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aj == 0 {
		aX = H
		aY = ai
		goto f
	}
	x = aj
n:
	b = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 1
	if E == 2 {
		r = y
		goto c
	}
	I = l0 + 80
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bb == 4 {
		goto o
	}
	ak = 3
	bd = Fn9548(m, I, c+12, ak)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto g
	}
	ad = I
	ae = 0
	af = ak
h:
	aZ = ad
	a0 = ae
	a1 = af
	a2 = 9
p:
	Fn9525(m, a2, a1, 0, a0, aZ)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
j:
	Fn9524(m, 2, 4)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		aZ = q
		a0 = q
		a1 = q
		a2 = 1
		goto p
	}
a:
	return
f:
	ad = aX
	ae = 4
	af = aY
	goto h
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = a6
	goto l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	x = a9
	goto n
c:
	if b == 0 {
		goto q
	}
	an = G + 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto r
	}
	s = an
	t = w
s:
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	j = t
u:
	k = x + 16
	if b == 1 {
		goto v
	}
	if uint32(j) < uint32(b) {
		goto w
	}
	ax = b - 2
	ay = 1
	az = b - ay
	C = j + s
	N = C - b
	l = 0
	aA = j
	n = s
x:
	aB = 0
	if base.B2i32(base.B2i32(uint32(b) < 9) == aB)&base.B2i32(1023 < uint32(aA)) == aB {
		goto y
	}
	U = 0
	bo = m.G0
	d = bo - 1024
	m.G0 = d
	aH = b - 1
	if uint32(C-n) <= uint32(aH) {
		goto z
	}
	e = b + 1
	V = -1024
A:
	f = d + V
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	aI = V + 32
	if aI != 0 {
		V = aI
		goto A
	}
	aJ = 3
	aK = b & aJ
	if uint32(aJ) <= uint32(aH) {
		goto B
	}
	Y = U
C:
	Z = b - Y
	aa = k + Y
	aO = aK
D:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(d+bt<<2))) = Z
	ab = 1
	aP = aO - ab
	if aP != 0 {
		Z = Z - ab
		aa = aa + ab
		aO = aP
		goto D
	}
E:
	ac = C - b
	if uint32(ac) < uint32(n) {
		goto F
	}
	h = n
G:
	v = 0
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+v))))
	if bu != bv {
		goto I
	}
	aQ = v + 1
	if b != aQ {
		v = aQ
		goto H
	}
	i = h
d:
	m.G0 = d + 1024
	if i == 0 {
		g = l
		goto b
	}
	aT = i
J:
	aU = l + 1
	aV = aT + b
	aW = C - aV
	if uint32(b) <= uint32(aW) {
		l = aU
		aA = aW
		n = aV
		goto x
	}
	g = aU
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto e
g:
	if E != 4 {
		r = y
		goto c
	}
	J = l0 + 96
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if al != 4 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	r = 0
	goto c
o:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	goto g
L:
	am = 4
	bg = Fn9548(m, J, c+8, am)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		ad = J
		ae = y
		af = am
		goto h
	}
	r = 0
	goto c
K:
	if al != 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	r = y
	goto c
q:
	Fn9538(m, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
r:
	if z < 0 {
		goto M
	}
	A = z
N:
	if uint32(A) <= uint32(w) {
		goto O
	}
P:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
O:
	s = A + an
	t = w - A
	goto s
M:
	K = z + w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if K < 0 {
		goto P
	}
	A = K
	goto N
t:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L < 0 {
		goto Q
	}
	B = L
R:
	if base.B2i32(uint32(B) <= uint32(t))&base.B2i32(0 <= B) != 0 {
		j = B
		goto u
	}
	Fn9533(m, 4, 9235878, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto e
Q:
	ao = L + t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	B = ao
	goto R
v:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	aq = Fn27941(m, s, ap, j)
	a = m.M
	if aq == 0 {
		goto S
	}
	ar = 0
	as = aq
T:
	at = 1
	au = ar + at
	av = as + at
	aw = Fn27941(m, av, ap, j+s-av)
	a = m.M
	if aw != 0 {
		ar = au
		as = aw
		goto T
	}
	g = au
	goto b
S:
	g = 0
	goto b
w:
	g = 0
	goto b
y:
	if uint32(N) < uint32(n) {
		g = l
		goto b
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k+az))))
	O = n
U:
	u = Fn27941(m, O, bl, N+ay-O)
	a = m.M
	if u == 0 {
		g = l
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u+az))))
	if bn == bm {
		goto V
	}
W:
	aG = u + 1
	if uint32(aG) <= uint32(N) {
		O = aG
		goto U
	}
	g = l
	goto b
V:
	P = 0
	if ax == P {
		T = P
		goto i
	}
	Q = x + 17
	R = u + 1
	aC = ax
X:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aD == aE {
		goto Y
	}
	T = aD - aE
i:
	if T == 0 {
		aT = u
		goto J
	}
	goto W
Y:
	S = 1
	aF = aC - S
	if aF != 0 {
		Q = Q + S
		R = R + S
		aC = aF
		goto X
	}
	T = P
	goto i
z:
	i = U
	goto d
B:
	o = b
	W = U
Z:
	D = k + W
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	p = 2
	*(*int32)(unsafe.Add(a, uint32(d+bp<<(uint(p)%32)))) = o
	aL = 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D+aL))))
	*(*int32)(unsafe.Add(a, uint32(d+bq<<(uint(p)%32)))) = o - aL
	br = int32(*(*uint8)(unsafe.Add(a, uint32(D+p))))
	*(*int32)(unsafe.Add(a, uint32(d+br<<(uint(p)%32)))) = o - p
	aM = 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D+aM))))
	*(*int32)(unsafe.Add(a, uint32(d+bs<<(uint(p)%32)))) = o - aM
	aN = 4
	X = W + aN
	if b&-4 != X {
		o = o - aN
		W = X
		goto Z
	}
	if aK == 0 {
		goto E
	}
	Y = X
	goto C
F:
	i = 0
	goto d
aa:
	i = aR
	goto d
I:
	if b == v {
		goto ab
	}
	aR = 0
	if h == ac {
		i = aR
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	bx = *(*int32)(unsafe.Add(a, uint32(d+bw<<2)))
	aS = h + bx
	if uint32(aS) <= uint32(ac) {
		h = aS
		goto G
	}
	goto aa
ab:
	i = h
	goto d
}
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bi = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bl
	au = 25640724
	bm = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bm
	Fn11745(m, au, 4)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bn
	av = 25640760
	bo = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bo
	Fn11745(m, av, 8)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aw
	bp = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bq
	Fn11733(m)
	a = m.M
	br = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bt
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	az = 25635604
	bu = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	aA = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(bu, int64(32))
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn11478(m, b+208, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = 8
	*(*int32)(unsafe.Add(a, _consts[64])) = v
	j = 0
	Fn11252(m, b+v, j, j, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = Fn11253(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	w = Fn11481(m, b+56, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	aM = Fn8064(m, k, f, aK, aL, l, l3, b+8)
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
	E = *(*int32)(unsafe.Add(a, _consts[71]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if aV == 1 {
		goto p
	}
	G = E
q:
	H = Fn11481(m, b+56, 0)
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
	Fn9438(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	Fn11468(m, b+72)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn11312(m, b+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9978(m)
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
	O = 25635629
	P = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	c = b + 72
	a5 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = a8
	R = 25640724
	a9 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = a9
	Fn11745(m, R, 4)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ba
	S = 25640760
	bb = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bb
	Fn11745(m, S, 8)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	bc = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bd
	Fn11733(m)
	a = m.M
	be = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bg
	U = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	W = 25635604
	bh = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bh, int64(32))
	Y = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn11478(m, b+8, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = Fn11253(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn9477(m, 32768)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	*(*int32)(unsafe.Add(a, _consts[67])) = 6355
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 16
	*(*int32)(unsafe.Add(a, _consts[68])) = b + 56
	ag = Fn11463(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto t
	}
	Fn11796(m, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn9684(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[70]))
	i = al
v:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9438(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto v
	}
	Fn11468(m, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(P)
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
	Fn9438(m, aq)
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
	Fn11795(m, aR)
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
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(C) <= uint32(n) {
		goto b
	}
	aT = Fn8064(m, k, 267, n, C-n, l, l3, b+8)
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
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(aW)
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = F
	G = F
	goto q
}
func Fn8082(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn9542(m, B, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if O != 0 {
		f = O
		goto i
	}
	Fn9525(m, 9, 1, 0, 4, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	Fn9524(m, 0, 4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	Fn9525(m, 1, p, p, p, p)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = Fn9982(m, l0, h, aO, g)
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
	ba = *(*int32)(unsafe.Add(a, _consts[76]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	Fn9533(m, 2, 9034624, b)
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
	aE = Fn9548(m, C, b+28, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto k
	}
	P = 0
	Fn9525(m, 9, 3, P, P, C)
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
	Fn9525(m, 9, 2, 0, 6, i)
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
	Y = *(*int32)(unsafe.Add(a, _consts[77]))
	if Y == 0 {
		goto C
	}
	Z = 4
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn9525(m, Z, Z, aM+16, 0, k)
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
	j = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Fn9525(m, 9, 4, 0, 19, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23159960
	aR = *(*int32)(unsafe.Add(a, _consts[78]))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9645(m, aR, aS, 8515591, 6, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	a7 = *(*int32)(unsafe.Add(a, _consts[78]))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9645(m, a7, a8, 8515591, 6, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	a2 = Fn8905(m, l1, b - -64)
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
	aS = Fn8907(m, l1)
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
	aW = Fn27946(m, l2, 43)
	a = m.M
	if aW != 0 {
		goto z
	}
	N = af
A:
	aX = Fn27946(m, l2, 110)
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
	Fn9217(m, 25491428, 0, l3, 34, 8684631, b)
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
	a4 = Fn11843(m, b+52, 0, 8559722, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = Fn9226(m, a6, b+56)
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
	H = Fn12033(m, b - -64, Y, b+16)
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
	Fn9438(m, aQ)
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
	a1 = Fn27955(m, G)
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
	Fn9438(m, bb)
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
	r = Fn27955(m, b - -64)
	a = m.M
	s = Fn9485(m, r&-8+24)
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
	bl = Fn9184(m, H, l2, Z, base.B2i32(Y&1 == 0))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aa = bl
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if bn == 1 {
		goto Q
	}
	aC = aa
R:
	if aC != 0 {
		goto S
	}
	bI = Fn12021(m, H)
	a = m.M
	goto G
O:
	if Z != 0 {
		goto T
	}
	bh = Fn9470(m)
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
	bj = Fn9228(m, 25491440, t, Z, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = bj
	goto P
T:
	bf = Fn9436(m, 168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = bf
	goto U
Q:
	ab = 0
	Fn7451(m, ab, ab, ab)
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
	u = Fn27955(m, b - -64)
	a = m.M
	v = Fn9485(m, u&-8+24)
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
	Fn9438(m, aE)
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
	bE = Fn9230(m, bD, 3)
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
	aK = Fn12035(m, aJ, g+24)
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
	bv = Fn27882(m, l)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if bv == 0 {
		I = aH
		goto l
	}
	Fn27883(m, l)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = 8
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
	Fn9438(m, J)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ag
}
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, b, j, am, z, r, an, ao, ap, A, B, aq, l, s, ar, C int32
	var as, at, D, n, E, au, g, h, F, av, t, G, H, aw, I, ax int32
	var J, K, L, o, p, N, O, P, Q, R, S, T, c, d, U, V int32
	var W, X, Y, Z, aa, ab, ay, az, e, aA, aB, ac, aC, aD, aE, u int32
	var aF, aG, ad, k, i, aH, ae, aI, v, w, aJ, af, aK, x, y, aL int32
	var ag, q, aM, ah, ai, aN, aO, aP, aQ, aR, aj, aS, aT, aU, aV, aW int32
	var ak, f int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	al = m.G0
	b = al - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&268435539 != 0 {
		goto i
	}
	if j&4096 == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if A == 0 {
		goto l
	}
	ay = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	ac = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
	aj = 0
	Fn10032(m, ac, e, l1, b+32, l2, l3, l4, aj)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aT == 0 {
		goto n
	}
	Fn11796(m, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aj
b:
	m.G0 = b + 48
	return f
e:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	f = -1
	goto b
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if j&1 != 0 {
		r = 9036245
		goto f
	}
	if j&2 != 0 {
		r = 9032539
		goto f
	}
	if j&268435456 != 0 {
		goto o
	}
	z = 9032753
p:
	r = z
f:
	Fn11869(m, 0, r, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	z = 9034357
	goto p
a:
	return 0
j:
	ao = Fn9565(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto e
	}
	goto k
l:
	B = Fn11597(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l == 0 {
		goto d
	}
	s = B + 32
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if ar&2 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if C == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[81]))
	at = *(*int32)(unsafe.Add(a, uint32(as+C)))
	D = at
q:
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = n + l<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if au != 1 {
		goto r
	}
	L = l & 3
	if L != 0 {
		goto s
	}
	S = s
	T = n
t:
	if uint32((l-1)&268435455) < 3 {
		goto d
	}
	c = S
	d = T
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	U = 24
	a1 = *(*int64)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(c+U))) = a1
	V = 16
	a2 = *(*int64)(unsafe.Add(a, uint32(d+V)))
	*(*int64)(unsafe.Add(a, uint32(c+V))) = a2
	W = 40
	a3 = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(c+W))) = a3
	X = 32
	a4 = *(*int64)(unsafe.Add(a, uint32(d+X)))
	*(*int64)(unsafe.Add(a, uint32(c+X))) = a4
	Y = 48
	a5 = *(*int64)(unsafe.Add(a, uint32(d+Y)))
	*(*int64)(unsafe.Add(a, uint32(c+Y))) = a5
	Z = 56
	a6 = *(*int64)(unsafe.Add(a, uint32(d+Z)))
	*(*int64)(unsafe.Add(a, uint32(c+Z))) = a6
	aa = -64
	ab = d - aa
	if ab != E {
		c = c - aa
		d = ab
		goto u
	}
	goto d
g:
	D = l1 + 32
	goto q
r:
	g = s
	h = n
v:
	F = 4
	av = *(*int32)(unsafe.Add(a, uint32(h+F)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	G = 8
	H = *(*int32)(unsafe.Add(a, uint32(h+G)))
	*(*int32)(unsafe.Add(a, uint32(g+G))) = H
	*(*int32)(unsafe.Add(a, uint32(g+F))) = av
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if H&65280 != 0 {
		goto w
	}
x:
	I = 12
	ax = *(*int32)(unsafe.Add(a, uint32(h+I)))
	*(*int32)(unsafe.Add(a, uint32(g+I))) = ax
	J = 16
	K = h + J
	if K != E {
		g = g + J
		h = K
		goto v
	}
	goto d
w:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
	goto x
s:
	o = s
	p = n
	N = L
y:
	aX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aY
	O = 16
	P = o + O
	Q = p + O
	R = N - 1
	if R != 0 {
		o = P
		p = Q
		N = R
		goto y
	}
	S = P
	T = Q
	goto t
m:
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if aD != 0 {
		goto z
	}
	u = 0
	if l4 == u {
		f = u
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if aF == 0 {
		f = u
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	ad = 32
	k = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l4+ad)))
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ae = aH & 4
	if ae != 0 {
		goto A
	}
	if uint32(k) <= uint32(i) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = i
	y = aK + i*24 + 8
B:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aL != 0 {
		q = x
		goto h
	}
	ag = x + 1
	if k != ag {
		x = ag
		y = y + 24
		goto B
	}
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	Fn11869(m, 0, 9032192, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ | 256
	Fn11796(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = -1
	goto b
z:
	Fn11796(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = -1
	goto b
h:
	if uint32(k) <= uint32(q) {
		goto c
	}
	if ae != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ah = aM + q*24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ai != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, 0)) = aN
E:
	goto c
A:
	if uint32(k) <= uint32(i) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	v = i
	w = aI + i<<4 + 8
F:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aJ != 0 {
		q = v
		goto h
	}
	af = v + 1
	if k != af {
		v = af
		w = w + 16
		goto F
	}
	goto c
C:
	*(*int32)(unsafe.Add(a, 0)) = q
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(b+ad))) = ai
	goto c
n:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU | 256
	Fn11796(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = -1
	goto b
}
func Fn9614(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ae == 1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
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
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = k
	Fn27720(m, 1)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = h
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
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	if A == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	R = 0
	S = A
	T = af + A*24
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[84])) = b + 16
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
	*(*int32)(unsafe.Add(a, _consts[84])) = f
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
	*(*int32)(unsafe.Add(a, _consts[84])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = s
	Fn27720(m, 1)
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
	ao = 25636280
	ap = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = b + 192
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
	Fn12098(m, E, aa)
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
func Fn10310(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10093(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 25636024
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, g, A, V, l1, l0)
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
	Fn11591(m, g)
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
	G = Fn11278(m, i)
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
	d = Fn10291(m, q, l0+au, l0)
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
	Fn11207(m, j)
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
	Fn10286(m)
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
	Fn10097(m, F, l0)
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
	Fn10284(m, b, l0+O, P, l1, l0)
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
	aa = Fn10094(m, C)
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
	h = Fn11253(m)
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
	Fn11863(m, 8192, 8909013, 0)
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
	Fn11314(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
v:
	Fn10097(m, D, l0)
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
	aB = Fn10099(m, d, p, 1, int32(uint32(aA)>>31), f+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
	goto h
s:
	Fn11795(m, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10356(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn11278(m, c)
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
	i = Fn10357(m, g, l0+an, l0)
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
	Fn10346(m, p, e, l1, l0)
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
	Fn11795(m, aG)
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
	Fn11795(m, aT)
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
	Fn11795(m, aY)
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
	Fn11795(m, aM)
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
	Fn10354(m, d, l0+al, l1, l0)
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
	Fn10353(m, ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	b = Fn11253(m)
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
	Fn11863(m, 8192, 8909013, 0)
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
	Fn11314(m, b)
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
	Fn10097(m, j, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = 25636024
	goto d
s:
	e = j
	goto d
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[87])))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = k
	goto u
}
func Fn10451(m *base.Module, l0 int32, l1 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, _consts[88]))
	ap = Fn11597(m, ao)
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
	u = Fn11253(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = u
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	v = Fn11284(m, u, aC, c)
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
	Fn11795(m, aN)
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
	R = Fn11646(m, c)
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
	aR = Fn11645(m, c)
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
	J = Fn11633(m, c, 0)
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
	x = Fn11253(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = Fn11299(m, x, 0, c)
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
	X = *(*int32)(unsafe.Add(a, _consts[90]))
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
	ac = Fn11535(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	goto b
x:
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(D, D) != 0 {
		goto c
	}
	Fn11636(m, 7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
d:
	i = 1
	d = Fn11588(m, c, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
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
	if ah != 23221520 {
		j = i
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = int32(uint32(ai&32) >> 5)
h:
	aj = Fn11343(m, d, j)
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
	Fn11314(m, d)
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
	Fn11636(m, 8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	k = Fn11342(m, as)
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
	av = Fn11278(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = av
	goto z
}
func Fn10827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, aH, A, R, S, aI, T, b, U, V, aJ, g, B, W, h, aK int32
	var X, aL, aM, C, aN, Y, D, aO, i, n, Z, aP, c, E, o, aQ int32
	var aa, F, ab, ac, j, aR, aS, aT, aU, aV, aW, p, aX, aY, ad, aZ int32
	var ae, af, a0, ag, a1, d, a2, q, a3, ah, a4, G, H, ai, aj, ak int32
	var r, al, s, am, an, t, a5, a6, ao, a7, ap, aq, a8, ar, a9, e int32
	var ba, u, bb, as, bc, I, J, at, au, av, v, aw, w, ax, K, k int32
	var bd, be, bf, ay, l, L, bg, bh, N, bi, bj, az, aA, f, bk, x int32
	var bl, aB, bm, O, P, aC, aD, aE, y, aF, z, aG, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + aH
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if R == 12 {
		goto p
	}
	T = R
	b = A
q:
	U = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	V = T & 255
	if V == 10 {
		goto r
	}
	g = b
s:
	B = U - 12
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if int32(uint32(W)>>(uint(V)%32))&1 != 0 {
		goto t
	}
	if b == g {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if aK&16 != 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X - 1
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 0
	if Y&65280 == D {
		i = b
		n = D
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	i = b
	n = D
d:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(Z)>>(uint(aP)%32))&1 == 0 {
		c = i
		E = n
		o = Z
		goto k
	}
	return l1 + 28
p:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	T = aI
	b = S
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	g = aJ + 8
	goto s
t:
	return l1 + 28
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if o&29360128 == 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ != 8 {
		goto c
	}
	aa = U - 16
	if o&4194304 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a5&32 != 0 {
		goto y
	}
	ar = Fn10044(m, t, 388)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if ar == 0 {
		goto c
	}
	e = ar
l:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if u == e {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bb&1 != 0 {
		goto z
	}
	av = u
A:
	v = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = base.B2i32(v == e)
	if v == e {
		w = aw
		goto e
	}
	if v != 0 {
		av = v
		goto A
	}
	w = aw
e:
	ax = w
B:
	if ax != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if K&4096 != 0 {
		goto C
	}
D:
	if K&32768 == 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bf != 8 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if ay == 0 {
		goto g
	}
	l = ay
E:
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bg == 8 {
		goto F
	}
	if L != 0 {
		aA = L
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N != 0 {
		goto H
	}
I:
	az = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if az != 0 {
		l = az
		goto E
	}
g:
	aA = 0
G:
	f = aA
J:
	if f == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if x == f {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bl&1 != 0 {
		goto K
	}
	aE = x
L:
	y = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = base.B2i32(y == f)
	if y == f {
		z = aF
		goto h
	}
	if y != 0 {
		aE = y
		goto L
	}
	z = aF
h:
	aG = z
M:
	if aG != 0 {
		goto a
	}
f:
	if E != 0 {
		goto N
	}
m:
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	br = Fn10057(m, K, c, int32(uint32(bq)>>31), 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br != 0 {
		goto a
	}
n:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10070(m, bx, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	return bz
u:
	c = g
	E = 0
	o = W
	goto k
v:
	i = g
	n = h
	goto d
w:
	bA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	Fn9481(m, h)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		i = b
		n = 0
		goto d
	}
b:
	return 0
a:
	return l1 + 28
O:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	bv = Fn10069(m, F, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv == 0 {
		goto n
	}
	goto a
x:
	F = *(*int32)(unsafe.Add(a, uint32(aa)))
	if o&524288 != 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab == 0 {
		goto c
	}
	ac = F + 4
	j = ac
P:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aR&8 != 0 {
		goto Q
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aX&32 != 0 {
		goto R
	}
	ag = Fn10044(m, p, 388)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ag == 0 {
		goto i
	}
	d = ag
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if q == d {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a3&1 != 0 {
		goto S
	}
	ak = q
T:
	r = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(r == d)
	if r == d {
		s = al
		goto j
	}
	if r != 0 {
		ak = r
		goto T
	}
	s = al
j:
	am = s
U:
	if am != 0 {
		goto a
	}
i:
	an = j + 8
	if uint32(an) < uint32(ac+ab<<3) {
		j = an
		goto P
	}
	goto c
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = Fn10069(m, aS, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto i
	}
	goto a
R:
	aY = *(*int32)(unsafe.Add(a, _consts[91]))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ad-1)>>2)) < uint32(aY) {
		goto V
	}
W:
	af = Fn10036(m, p, 0, 128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if af != 0 {
		d = af
		goto o
	}
	goto i
V:
	aZ = *(*int32)(unsafe.Add(a, _consts[81]))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ+ad)))
	if ae != 0 {
		d = ae
		goto o
	}
	goto W
S:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ah == 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	G = a4
	H = ah - 1
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = base.B2i32(ai == d)
	if ai == d {
		s = aj
		goto j
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto Y
	}
	s = aj
	goto j
X:
	am = 0
	goto U
y:
	a6 = *(*int32)(unsafe.Add(a, _consts[91]))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ao-1)>>2)) < uint32(a6) {
		goto Z
	}
aa:
	aq = Fn10036(m, t, 0, 128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if aq != 0 {
		e = aq
		goto l
	}
	goto c
Z:
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+ao)))
	if ap != 0 {
		e = ap
		goto l
	}
	goto aa
z:
	as = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if as == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+288))
	I = bc
	J = as - 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = base.B2i32(at == e)
	if at == e {
		w = au
		goto e
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto ac
	}
	w = au
	goto e
ab:
	ax = 0
	goto B
C:
	k = 0
	bd = Fn9626(m, c, k, k, k, k, k)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto a
	}
	goto D
F:
	bh = *(*int32)(unsafe.Add(a, uint32(L)+16))
	f = bh
	goto J
H:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bi != 1 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bj != 0 {
		goto g
	}
	goto I
K:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aB == 0 {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+288))
	O = bm
	P = aB - 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = base.B2i32(aC == f)
	if aC == f {
		z = aD
		goto h
	}
	if P != 0 {
		O = O + 4
		P = P - 1
		goto ae
	}
	z = aD
	goto h
ad:
	aG = 0
	goto M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bn != 0 {
		goto n
	}
	goto m
	goto m
}
func Fn10955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, h, e, o, p, K, L, q, N, r, O, P, Q, R, c, s int32
	var S, T, U, t, V, b, i, u, W, X, Y, v, Z, aa, ab, ac int32
	var ad, ae, af, w, ag, g, x, y, z, j, ah, ai, aj, k, A, ak int32
	var al, am, an, ao, ap, l, aq, ar, n, B, as, C, d, at, D, E int32
	var au, av, aw, ax, ay, F, az, G, aA, aB, aC, H, aD, aE, aF, aG int32
	var aH, aI, I, aJ, aK, aL, aM, aN, aO, aP, f int32
	var aQ int64
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if K == 0 {
		goto h
	}
	q = p
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	if N&2 != 0 {
		goto j
	}
	c = q
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(s != 10) == 0 {
		goto l
	}
	switch s - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	I = 0
	Fn11869(m, I, 8548355, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK&6 != 0 {
		goto p
	}
q:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aM
b:
	m.G0 = h + 16
	return f
h:
	Fn10097(m, o, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		q = 25636024
		goto i
	}
a:
	return 0
j:
	r = 0
	Fn11869(m, r, 8586909, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 != 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = R
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto s
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	c = S + 8
	goto k
c:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	f = 1
	goto b
v:
	Fn11224(m, e, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
n:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if u == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[92]))
	if W == i {
		goto w
	}
	C = 0
	d = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, c, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D != 0 {
		goto x
	}
	E = d
y:
	if E == 0 {
		goto z
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = F
	az = *(*int32)(unsafe.Add(a, uint32(d)+64))
	G = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if G == F {
		goto d
	}
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE&-1008 != 0 {
		goto e
	}
	Fn11207(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG&6 != 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aI
	goto b
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = aQ
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	goto c
D:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
	goto E
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y == 0 {
		goto F
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if ae == 0 {
		goto G
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ar
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if B&65280 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
f:
	f = l1 + 28
	goto b
F:
	v = 0
	Fn11869(m, v, 8779951, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 != 0 {
		goto H
	}
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ad
	goto b
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto I
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af == 0 {
		k = b
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto J
	}
	j = w
K:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ah != 0 {
		k = j
		goto g
	}
	ai = Fn11226(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = ai
g:
	if e != k {
		goto v
	}
	A = 0
	Fn11869(m, A, 8641215, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am&6 != 0 {
		goto L
	}
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ao
	goto b
J:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g = ag
N:
	x = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if x != 0 {
		g = x
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if y != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	j = g
	goto K
O:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = z
	goto P
L:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+an)+8)) = 0
	goto M
x:
	E = C
	goto y
z:
	if D == 0 {
		goto Q
	}
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw&6 != 0 {
		goto S
	}
T:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ay
	goto b
Q:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	Fn11869(m, 0, 8586347, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto R
S:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	goto T
d:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = d
	goto c
A:
	Fn11591(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 0
	goto C
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
	goto q
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+8)) = 1
	goto u
}
func Fn10981(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	D = *(*int32)(unsafe.Add(a, uint32(an+C)))
	if D != 0 {
		goto o
	}
p:
	ao = Fn9563(m, c)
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
	at = Fn27942(m, j+16, e+16, I)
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
	ax = Fn11567(m, aw, L)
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
	Fn10077(m, b, e)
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
	aQ = Fn9565(m, c)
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
	Fn11869(m, 0, 9030561, d)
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
	Fn11800(m, o)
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
	p = Fn10048(m, ac, ad, 512)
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
	Fn10063(m, B)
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
	S = 8905830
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
	Fn11869(m, 0, 9030427, d+32)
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
	S = 8788201
	goto K
L:
	T = 8968932
	goto M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	Fn11869(m, 0, 8401112, d+16)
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
	aW = Fn9564(m, b, e, aV)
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
func Fn11048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, g, R, S, h, z, T, aO, aP, aQ, aR, U, aS, V, W, X int32
	var l, A, aT, B, C, c, D, E, Y, Z, j, aU, aV, aW, aX, aY int32
	var aZ, n, a0, a1, aa, a2, ab, ac, a3, ad, a4, d, a5, o, a6, ae int32
	var a7, F, G, af, ag, ah, p, ai, q, aj, ak, r, a8, a9, al, ba int32
	var am, an, bb, ao, bc, e, bd, s, be, ap, bf, H, I, aq, ar, as int32
	var t, at, u, au, J, v, bg, bh, bi, av, k, K, bj, bk, L, bl int32
	var bm, aw, ax, f, bn, w, bo, ay, bp, N, O, az, aA, aB, x, aC int32
	var y, aD, bq, P, br, aE, aF, bs, Q, bt, bu, bv, bw, bx, by, i int32
	var bz, aG, aH, bA, aI, aJ, bB, bC, bD, aK, b, bE, aL, bF, aM, bG int32
	var bH int32
	var bI int64
	aN = m.G0
	g = aN - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if base.B2i32(S&6 == 0)&base.B2i32(S == 1) != 0 {
		goto o
	}
	h = l0 + R
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z == T&255 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	U = *(*int32)(unsafe.Add(a, uint32(aP+aR*24)))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+28))
	V = int32(uint32(T) >> 16)
	W = aS + V*20
	X = W - 12
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if z == 10 {
		goto q
	}
	B = z
	C = 0
	c = h
r:
	if int32(uint32(l)>>(uint(B)%32))&1 != 0 {
		goto a
	}
	D = W - 16
	if l&29360128 == 0 {
		goto d
	}
	if B&255 != 8 {
		goto d
	}
	if l&4194304 != 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a8&32 != 0 {
		goto t
	}
	ao = Fn10044(m, r, 388)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if ao == 0 {
		goto d
	}
	e = ao
l:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if s == e {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if be&1 != 0 {
		goto u
	}
	as = s
v:
	t = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(t == e)
	if t == e {
		u = at
		goto e
	}
	if t != 0 {
		as = t
		goto v
	}
	u = at
e:
	au = u
w:
	if au != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(X)))
	if J&4096 != 0 {
		goto x
	}
y:
	if J&32768 == 0 {
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bi != 8 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if av == 0 {
		goto g
	}
	k = av
z:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bj == 8 {
		goto A
	}
	if K != 0 {
		ax = K
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aw != 0 {
		k = aw
		goto z
	}
g:
	ax = 0
B:
	f = ax
E:
	if f == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if w == f {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bo&1 != 0 {
		goto F
	}
	aB = w
G:
	x = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = base.B2i32(x == f)
	if x == f {
		y = aC
		goto h
	}
	if x != 0 {
		aB = x
		goto G
	}
	y = aC
h:
	aD = y
H:
	if aD != 0 {
		goto a
	}
f:
	if C != 0 {
		goto I
	}
J:
	P = 0
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = *(*int32)(unsafe.Add(a, uint32(br)+32))
	if aE == P {
		Q = P
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		Q = P
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Q = int32(uint32(bs) >> 31)
m:
	bt = Fn10057(m, J, c, Q, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	if bt == 0 {
		goto i
	}
a:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	return bH + 28
o:
	h = R
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = aT
	C = A
	c = A + 8
	goto r
i:
	bI = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bI
	i = Fn9850(m, g+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aG == 10 {
		goto K
	}
	aI = h
	aJ = aG
L:
	switch aJ&255 - 2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8, 9, 13, 15:
		goto U
	case 10:
		goto V
	case 11:
		goto W
	case 12:
		goto X
	case 14:
		goto Y
	case 16:
		goto Z
	case 17:
		goto aa
	default:
		aK = 8710061
	}
ab:
	b = aK
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn9537(m, U, V, 8681305, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aL&64 != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = bF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto a
	}
	if aL&128 != 0 {
		goto ac
	}
	Fn9438(m, i)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	goto a
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bx = Fn10069(m, E, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx != 0 {
		goto a
	}
	goto i
s:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if l&524288 != 0 {
		goto ad
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y == 0 {
		goto d
	}
	Z = E + 4
	j = Z
ae:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aU&8 != 0 {
		goto af
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a0&32 != 0 {
		goto ag
	}
	ad = Fn10044(m, n, 388)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if ad == 0 {
		goto j
	}
	d = ad
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if o == d {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a6&1 != 0 {
		goto ah
	}
	ah = o
ai:
	p = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(p == d)
	if p == d {
		q = ai
		goto k
	}
	if p != 0 {
		ah = p
		goto ai
	}
	q = ai
k:
	aj = q
aj:
	if aj != 0 {
		goto a
	}
j:
	ak = j + 8
	if uint32(ak) < uint32(Z+Y<<3) {
		j = ak
		goto ae
	}
	goto d
af:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = Fn10069(m, aV, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	if aY == 0 {
		goto j
	}
	goto a
c:
	return 0
ag:
	a1 = *(*int32)(unsafe.Add(a, _consts[91]))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(a1) {
		goto ak
	}
al:
	ac = Fn10036(m, n, 0, 128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if ac != 0 {
		d = ac
		goto n
	}
	goto j
ak:
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+aa)))
	if ab != 0 {
		d = ab
		goto n
	}
	goto al
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if ae == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+288))
	F = a7
	G = ae - 1
an:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = base.B2i32(af == d)
	if af == d {
		q = ag
		goto k
	}
	if G != 0 {
		F = F + 4
		G = G - 1
		goto an
	}
	q = ag
	goto k
am:
	aj = 0
	goto aj
t:
	a9 = *(*int32)(unsafe.Add(a, _consts[91]))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(al-1)>>2)) < uint32(a9) {
		goto ao
	}
ap:
	an = Fn10036(m, r, 0, 128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if an != 0 {
		e = an
		goto l
	}
	goto d
ao:
	ba = *(*int32)(unsafe.Add(a, _consts[81]))
	am = *(*int32)(unsafe.Add(a, uint32(ba+al)))
	if am != 0 {
		e = am
		goto l
	}
	goto ap
u:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ap == 0 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+288))
	H = bf
	I = ap - 1
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = base.B2i32(aq == e)
	if aq == e {
		u = ar
		goto e
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto ar
	}
	u = ar
	goto e
aq:
	au = 0
	goto w
x:
	v = 0
	bg = Fn9626(m, c, v, 2, v, v, v)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if bg != 0 {
		goto a
	}
	goto y
A:
	bk = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f = bk
	goto E
C:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bl != 1 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bm != 0 {
		goto g
	}
	goto D
F:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if ay == 0 {
		goto as
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+288))
	N = bp
	O = ay - 1
at:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = base.B2i32(az == f)
	if az == f {
		y = aA
		goto h
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto at
	}
	y = aA
	goto h
as:
	aD = 0
	goto H
I:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if bq != 0 {
		goto i
	}
	goto J
Z:
	aK = 8704188
	goto ab
N:
	b = 8779819
	goto b
M:
	b = 8799752
	goto b
U:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b = 8493834
	goto b
Y:
	b = 8894789
	goto b
X:
	b = 8890053
	goto b
R:
	b = 8414624
	goto b
W:
	b = 8837936
	goto b
V:
	b = 8838188
	goto b
T:
	b = 8868385
	goto b
Q:
	b = 8757634
	goto b
P:
	b = 8493975
	goto b
O:
	b = 8459706
	goto b
S:
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	b = bD + 16
	goto b
K:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	aI = aH + 8
	aJ = bA
	goto L
ac:
	Fn27978(m, i)
	a = m.M
	goto a
}
func Fn11300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, S, T, U, V, f, W, X, Y, Z, aa, c, ab int32
	var ac, ad, ae, af, ag, ah, i, ai, aj, q, ak, al, am, d, an, ao int32
	var ap, aq, r, s, t, j, u, ar, v, as, w, x, k, at, au, y int32
	var av, aw, ax, z, A, B, g, ay, C, az, aA, aB, D, E, aC, aD int32
	var aE, aF, F, G, H, I, J, l, K, L, N, O, P, aG, aH, aI int32
	var aJ, Q, R, h int32
	var e int64
	_, _, _, _ = U, X, Z, aw
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != -2147483648 {
		goto g
	}
	b = 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&4 != 0 {
		goto i
	}
	if o&8 != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(as|b)<<2)))
	if w != -1 {
		goto k
	}
l:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av) < uint32(ar) {
		goto b
	}
	aw = Fn11287(m, l0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z * 24
	g = A + B
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = (ay | b) << 2
	az = *(*int32)(unsafe.Add(a, uint32(A+C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aA+C))) = B
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB <= b {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	Q = aD
	R = aE
	h = g
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	return h
g:
	b = n
	goto h
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = b << 4
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(I) < uint32(b) {
		goto p
	}
d:
	O = 1
	P = b + O
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG + O
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	Q = aH
	R = aI
	h = H
	goto o
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b) < uint32(p) {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(W) <= uint32(int32(uint32(f)>>1)) {
		goto e
	}
	X = Fn11259(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+b<<4)+8)))
	if T != 0 {
		goto r
	}
	U = Fn11266(m, l0, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	return 0
a:
	return 0
e:
	if uint32(f) <= uint32(p) {
		goto s
	}
t:
	Z = Fn11266(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto t
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(c) {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ak&128 != 0 {
		goto v
	}
	if c == 8 {
		goto w
	}
	ap = Fn9485(m, c<<5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
x:
	s = 0
	t = s - c<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	j = c << 3
	u = r + j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if j == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), j)
	goto b
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ab&128 != 0 {
		goto y
	}
	if c == 8 {
		goto z
	}
	ag = Fn9485(m, c<<4|8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
f:
	ai = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = i - aj<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(q-8))) = -1
	goto c
y:
	ac = Fn9436(m, c<<4|8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = ac
	goto f
z:
	ae = Fn9469(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto f
v:
	al = Fn9436(m, c<<5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
	goto x
w:
	d = Fn9472(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	ao = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ao)
	e = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - -64
	goto b
k:
	x = w
A:
	k = x + v
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if at != b {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if au == 0 {
		return 0
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y != -1 {
		x = y
		goto A
	}
	goto l
m:
	D = b + 1
	if D < b {
		goto C
	}
	E = D
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	goto n
C:
	E = 2147483647
	goto D
p:
	J = I << 4
	l = F + J + 8
	K = G - J
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	L = 16
	N = K - L
	if N != 0 {
		l = l + L
		K = N
		goto E
	}
	goto d
	goto d
}
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = 8588409
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H == -2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[94]))))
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
	ak = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))))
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
	al = Fn27955(m, c)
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
	A = *(*int32)(unsafe.Add(a, uint32(as<<(uint(ab)%32))+uint32(_consts[96])))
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
	c = 8568410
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
	c = 8564931
	goto a
u:
	b = f
	c = 8564991
	goto a
t:
	b = f
	c = 8565045
	goto a
s:
	b = f
	c = 8566992
	goto a
r:
	b = f
	c = 8568410
	goto a
w:
	w = 0
	Q = P
E:
	R = 2
	am = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(R)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(am<<(uint(R)%32))+uint32(_consts[96])))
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
	U = Fn27955(m, x)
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
func Fn12284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, Y, Z, e, aa, ab, ac, ad, ae, af, B, g, ag, ah, q, ai int32
	var aj, ak, al, r, C, c, D, h, i, s, j, E, am, an, ao, ap int32
	var aq, ar, F, k, as, at, au, G, H, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, I, b, J, l, n, t, o, K, aE, aF, aG, aH, aI, aJ int32
	var f, L, d, u, aK, aL, p, aM, v, N, O, P, Q, aN, R, aO int32
	var w, S, aP, aQ, aR, aS, aT, aU, T, x, U, y, aV, aW, aX, aY int32
	var V, z, W, A, aZ, a0, a1 int32
	_, _, _, _, _ = ap, aH, aR, aW, a0
	Fn12285(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn12341(m, l0)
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
	Fn12254(m, l0)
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
	aj = Fn12412(m, q, 0, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto i
	}
	Fn12324(m, l0)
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
	a0 = Fn12331(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		C = z
		goto p
	}
a:
	return
n:
	g = Fn12416(m, 9210684)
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
	Fn12324(m, l0)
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
	ap = Fn12331(m, l0)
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
	Fn12251(m, l0, 1)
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
	aW = Fn12331(m, l0)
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
	Fn12276(m, l0)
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
	Fn12332(m, l0, 60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
j:
	Fn12329(m, l0, 60, 0)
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
	Fn12276(m, l0)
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
	Fn12286(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
k:
	Fn12279(m, l0)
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
	aH = Fn12331(m, l0)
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
	v = Fn12136(m, aM, p-80)
	a = m.M
	if v != 0 {
		goto J
	}
	Q = p
K:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Fn12148(m, aN, d, Q)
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
	aR = Fn12331(m, l0)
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
func Fn12795(m *base.Module, l0 int32) int32 {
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
	bL = Fn12797(m, aO, e, base.B2i32(aK == 0))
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
	Fn12799(m, l0, b0)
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
	bt = Fn12797(m, bs, aD, 1)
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
	bK = Fn12798(m, l0, bJ, r, aI, e)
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
	bO = Fn12625(m, aT, aS)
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
func Fn14357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ay, b, I, J, j, k, az, aA, e, f, c, x, K, y, L int32
	var g, h, N, O, z, P, Q, A, R, S, T, U, V, l, aB, W int32
	var B, X, C, Y, D, Z, aa, ab, ac, ad, n, ae, aC, o, af, ag int32
	var E, F, p, ah, ai, aD, q, aj, ak, aE, r, al, am, an, ao, i int32
	var ap, aF, s, aq, G, H, t, ar, as, aG, u, at, au, aH, v, av int32
	var aw, ax, d int32
	w = 0
	ay = m.G0
	b = ay - 16
	if l1 != 0 {
		goto c
	}
	I = w
d:
	if I == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if az&4 == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e < f {
		goto h
	}
	c = f
i:
	if c <= 0 {
		n = w
		goto j
	}
	x = k
	K = w
	y = j
	L = c
k:
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	N = g ^ h
	O = 31
	z = (g - h ^ h | N ^ g) >> (uint(O) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	P = -1
	Q = z ^ P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	A = (h ^ (g ^ (h - g) | N)) >> (uint(O) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	R = A ^ P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	S = 1
	T = R&(z|K&Q) | A&S
	U = 4
	V = L - S
	if V != 0 {
		x = x + U
		K = T
		y = y + U
		L = V
		goto k
	}
	n = T
j:
	if e <= f {
		i = n
		goto b
	}
	ae = e - c
	if ae&1 != 0 {
		goto l
	}
	E = n
	F = c
m:
	if ae == 1 {
		i = E
		goto b
	}
	p = k + F<<2
	ah = e - F
	ai = E
n:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD != 0 {
		goto o
	}
	q = -1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	aj = -1
	ak = q ^ aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	aE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aE != 0 {
		goto q
	}
	r = aj
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	al = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	am = 1
	an = al&am | r&(ak&am|ai&q)
	ao = ah - 2
	if ao != 0 {
		p = p + 8
		ah = ao
		ai = an
		goto n
	}
	i = an
b:
	if f <= e {
		d = i
		goto a
	}
	ap = f - c
	if ap&1 != 0 {
		goto s
	}
	G = i
	H = c
t:
	if ap == 1 {
		d = G
		goto a
	}
	t = j + H<<2
	ar = f - H
	as = G
u:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG != 0 {
		goto v
	}
	u = -1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	at = -1
	au = u ^ at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	aH = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aH != 0 {
		goto x
	}
	v = at
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	av = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	aw = av | v&(au|as&u)
	ax = ar - 2
	if ax != 0 {
		t = t + 8
		ar = ax
		as = aw
		goto u
	}
	d = aw
a:
	return d
c:
	I = l0
	goto d
e:
	J = 0
	return base.B2i32(l1 == J) - base.B2i32(l0 == J)
z:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = l - aB
	if W != 0 {
		d = W
		goto a
	}
	B = 0
	if l <= B {
		d = B
		goto a
	}
	X = l<<2 - 4
	C = X + j
	Y = l + 1
	D = k + X
A:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if Z == aa {
		goto B
	}
	if uint32(aa) < uint32(Z) {
		goto C
	}
	ad = -1
D:
	d = ad
	goto a
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&4 == 0 {
		goto z
	}
	goto g
h:
	c = e
	goto i
B:
	ab = 4
	ac = Y - 1
	if 2 <= ac {
		C = C - ab
		Y = ac
		D = D - ab
		goto A
	}
	d = B
	goto a
C:
	ad = 1
	goto D
l:
	aC = *(*int32)(unsafe.Add(a, uint32(k+c<<2)))
	if aC != 0 {
		goto E
	}
	o = -1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	af = o ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = 1
	E = af&ag | o&n
	F = c + ag
	goto m
E:
	o = 0
	goto F
o:
	q = 0
	goto p
q:
	r = 0
	goto r
s:
	aF = *(*int32)(unsafe.Add(a, uint32(j+c<<2)))
	if aF != 0 {
		goto G
	}
	s = -1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	aq = s ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	G = aq | s&i
	H = c + 1
	goto t
G:
	s = 0
	goto H
v:
	u = 0
	goto w
x:
	v = 0
	goto y
}
func Fn14410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var oE, oF, a8, r, fF, fG, fH, a9, ba, fI, fJ, bb, bc, bd, fK, fL int32
	var be, bf, bg, bh, fM, fN, bi, bj, bk, bl, bm, fO, fP, bn, bo, bp int32
	var bq, br, bs, fQ, fR, bt, bu, bv, bw, bx, by, bz, fS, fT, bA, bB int32
	var bC, bD, bE, bF, fU, fV, bG, bH, bI, bJ, bK, fW, fX, bL, bM, bN int32
	var bO, fY, fZ, bP, bQ, bR, f0, f1, bS, bT, f2, f3, bU, f4, bV, bW int32
	var ag, w, s, bX, oG, f5, oH, oI, x, Q, ah, bY, bZ, ai, oJ, oK int32
	var b0, oL, oM, b1, oN, oO, b2, f6, oP, oQ, f7, f8, f9, ga, R, y int32
	var b, p, gb, t, gc, b3, gd, oR, ge, gf, b4, gg, oS, gh, aj, gi int32
	var gj, gk, gl, gm, b5, b6, gn, gp, gq, gr, gs, gt, ak, al, c, q int32
	var gu, b7, gv, oT, gw, gx, b8, gy, oU, gz, am, gA, gB, gC, gD, gE int32
	var b9, ca, gF, gG, gH, gI, gJ, gK, an, ao, gL, z, o, d, gM, gN int32
	var gO, cb, cc, gP, gQ, cd, ce, cf, gR, gS, cg, ch, ci, cj, gT, gU int32
	var ck, cl, cm, cn, co, gV, gW, cp, cq, cr, cs, ct, cu, gX, gY, cv int32
	var cw, cx, cy, cz, cA, cB, gZ, g0, cC, cD, cE, cF, cG, cH, g1, g2 int32
	var cI, cJ, cK, cL, cM, g3, g4, cN, cO, cP, cQ, g5, g6, cR, cS, cT int32
	var g7, g8, cU, cV, g9, ha, cW, hb, u, hc, hd, he, hf, cX, cY, hg int32
	var hh, cZ, c0, c1, hi, hj, c2, c3, c4, c5, hk, hl, c6, c7, c8, c9 int32
	var da, hm, hn, db, dc, dd, de, df, dg, ho, hp, dh, di, dj, dk, dl int32
	var dm, dn, hq, hr, do, dp, dq, dr, ds, dt, hs, ht, du, dv, dw, dx int32
	var dy, hu, hv, dz, dA, dB, dC, hw, hx, dD, dE, dF, hy, hz, dG, dH int32
	var hA, hB, dI, hC, n, hD, hE, hF, dJ, dK, hG, hH, dL, dM, dN, hI int32
	var hJ, dO, dP, dQ, dR, hK, hL, dS, dT, dU, dV, dW, hM, hN, dX, dY int32
	var dZ, d0, d1, d2, hO, hP, d3, d4, d5, d6, d7, d8, d9, hQ, hR, ea int32
	var eb, ec, ed, ee, ef, hS, hT, eg, eh, ei, ej, ek, hU, hV, el, em int32
	var en, eo, hW, hX, ep, eq, er, hY, hZ, es, et, h0, h1, eu, h2, h3 int32
	var A, B, C, h4, S, ev, ew, ex, h5, h6, h7, ap, ey, ez, eA, eB int32
	var T, h8, aq, eC, h9, ia, U, ar, as, at, au, eD, eE, ib, eF, ic int32
	var id, ie, eG, eH, ig, av, eI, D, E, F, ih, V, eJ, eK, eL, ii int32
	var ij, ik, aw, eM, eN, eO, eP, W, il, ax, eQ, im, in, X, ay, az int32
	var aA, aB, eR, eS, io, eT, ip, aC, eU, G, H, I, iq, eV, ir, is int32
	var it, iu, aD, iv, eW, iw, eX, ix, eY, iy, eZ, iz, e0, iA, e1, e2 int32
	var iB, iC, iD, aE, aF, aG, aH, Y, aI, iE, iF, iG, e3, iH, iI, iJ int32
	var e4, iK, aJ, aK, aL, e5, iL, iM, iN, iO, e6, iP, iQ, iR, iS, iT int32
	var e7, iU, e8, iV, iW, aM, iX, J, K, L, iY, Z, e9, fa, fb, iZ int32
	var i0, i1, aN, fc, fd, fe, ff, aa, i2, aO, fg, i3, i4, ab, aP, aQ int32
	var aR, aS, fh, fi, i5, i6, i7, i8, ac, i9, ja, jb, N, O, P, jc int32
	var ad, fj, fk, fl, jd, je, jf, aT, fm, fn, fo, fp, ae, jg, aU, fq int32
	var jh, ji, af, aV, aW, aX, aY, fr, fs, jj, jk, jl, jm, jn, jo, jp int32
	var aZ, oV, jq, oW int32
	var oX, oY, jr, oZ, o0, o1, o2, e, js, i, jt, o3, o4, o5, o6, o7 int64
	var o8, ju, jv, jw, o9, pa, pb, pc, pd, pe, pf, pg, jx, jy, jz, jA int64
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, jB, jC, jD, jE, jF, pr int64
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, jG, jH, jI, jJ, jK int64
	var jL, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, jM int64
	var jN, jO, jP, jQ, jR, jS, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int64
	var p1, p2, p3, p4, p5, p6, jT, jU, jV, jW, jX, jY, jZ, j0, p7, p8 int64
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, j1, j2, j3, j4 int64
	var j5, j6, j7, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, j8 int64
	var j9, ka, kb, kc, kd, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, ke int64
	var kf, kg, kh, ki, qH, qI, qJ, qK, qL, qM, qN, qO, kj, kk, kl, km int64
	var qP, qQ, qR, qS, qT, qU, kn, ko, kp, qV, qW, qX, qY, kq, kr, qZ int64
	var q0, ks, q1, q2, kt, q3, q4, q5, q6, f, ku, j, kv, q7, q8, q9 int64
	var ra, rb, rc, kw, kx, ky, rd, re, rf, rg, rh, ri, rj, rk, kz, kA int64
	var kB, kC, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, kD, kE, kF, kG int64
	var kH, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, kI, kJ, kK int64
	var kL, kM, kN, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT int64
	var rU, kO, kP, kQ, kR, kS, kT, kU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, k3, k4 int64
	var k5, k6, k7, k8, k9, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz int64
	var sA, la, lb, lc, ld, le, lf, sB, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var sK, lg, lh, li, lj, lk, sL, sM, sN, sO, sP, sQ, sR, sS, ll, lm int64
	var ln, lo, sT, sU, sV, sW, sX, sY, lp, lq, lr, sZ, s0, s1, s2, ls int64
	var lt, s3, s4, lu, v, s5, s6, lv, s7, s8, s9, ta, g, lw, k, lx int64
	var tb, tc, td, te, tf, tg, ly, lz, lA, th, ti, tj, tk, tl, tm, tn int64
	var to, lB, lC, lD, lE, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, lF int64
	var lG, lH, lI, lJ, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK int64
	var lK, lL, lM, lN, lO, lP, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int64
	var tV, tW, tX, tY, lQ, lR, lS, lT, lU, lV, lW, tZ, t0, t1, t2, t3 int64
	var t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, lX, lY, lZ, l7, l8 int64
	var l9, ma, mb, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur int64
	var us, mc, md, me, mf, mg, mh, mi, ut, uu, uv, uw, ux, uy, uz, uA int64
	var uB, uC, uD, uE, mj, mk, ml, mm, mn, mo, uF, uG, uH, uI, uJ, uK int64
	var uL, uM, uN, uO, mp, mq, mr, ms, mt, uP, uQ, uR, uS, uT, uU, uV int64
	var uW, mu, mv, mw, mx, uX, uY, uZ, u0, u1, u2, my, mz, mA, u3, u4 int64
	var u5, u6, mB, mC, u7, u8, mD, u9, va, mE, vb, vc, vd, ve, h, mF int64
	var l, mG, vf, vg, vh, vi, vj, vk, mH, mI, mJ, vl, vm, vn, vo, vp int64
	var vq, vr, vs, mK, mL, mM, mN, vt, vu, vv, vw, vx, vy, vz, vA, vB int64
	var vC, mO, mP, mQ, mR, mS, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM int64
	var vN, vO, mT, mU, mV, mW, mX, mY, vP, vQ, vR, vS, vT, vU, vV, vW int64
	var vX, vY, vZ, v0, v1, v2, mZ, m0, m1, m2, m3, m4, m5, v3, v4, v5 int64
	var v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, m6, m7, m8 int64
	var m9, na, nb, nc, nd, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt int64
	var wu, wv, ww, ne, nf, ng, nh, ni, nj, nk, wx, wy, wz, wA, wB, wC int64
	var wD, wE, wF, wG, wH, wI, nl, nm, nn, no, np, nq, wJ, wK, wL, wM int64
	var wN, wO, wP, wQ, wR, wS, nr, ns, nt, nu, nv, wT, wU, wV, wW, wX int64
	var wY, wZ, w0, nw, nx, ny, nz, w1, w2, w3, w4, w5, w6, nA, nB, nC int64
	var w7, w8, w9, xa, nD, nE, xb, xc, nF, nG, nH, xd, xe, nI, xf, xg int64
	var a0, nJ, xh, xi, nK, xj, xk, nL, ft, nM, nN, xl, xm, nO, fu, nP int64
	var xn, xo, nQ, xp, xq, a1, nR, xr, xs, nS, xt, xu, nT, nU, fv, nV int64
	var nW, xv, xw, nX, xx, xy, a2, nY, xz, xA, nZ, xB, xC, n0, fw, n1 int64
	var n2, xD, xE, n3, fx, n4, xF, xG, n5, xH, xI, a3, n6, xJ, xK, n7 int64
	var xL, xM, n8, n9, fy, oa, ob, xN, xO, oc, xP, xQ, a4, od, xR, xS int64
	var oe, xT, xU, of, fz, og, oh, xV, xW, oi, fA, oj, xX, xY, ok, xZ int64
	var x0, a5, ol, x1, x2, om, x3, x4, on, oo, fB, op, oq, x5, x6, or int64
	var x7, x8, a6, os, x9, ya, ot, yb, yc, ou, fC, ov, ow, yd, ye, ox int64
	var fD, oy, yf, yg, oz, yh, yi, a7, oA, yj, yk, oB, yl, ym, oC, oD int64
	var fE int64
	_ = oG
	oE = m.G0
	m.G0 = oE - 32
	oF = m.G0
	if oF < 0 {
		goto w
	}
	a8 = l4 | l5
	r = base.I32_div_s(l3, int32(2))
	if l3 != 8 {
		goto h
	}
	if a8 != 0 {
		goto h
	}
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jr = oX * oY
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(jr)
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	o1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	e = 32
	js = o1*o2 + int64(uint64(jr)>>(uint(e)%64))
	i = 4294967295
	jt = oZ*o0 + js&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(jt)
	o3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	o5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fF = base.I32_wrap_i64(int64(uint64(jt) >> (uint(e) % 64)))
	fG = fF + base.I32_wrap_i64(int64(uint64(js)>>(uint(e)%64)))
	o7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ju = base.I64_extend_i32_u(fG) + o7*o8
	jv = o5*o6 + ju&i
	jw = o3*o4 + jv&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(jw)
	o9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pe = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fH = base.I32_wrap_i64(int64(uint64(ju) >> (uint(e) % 64)))
	a9 = fH + base.B2i32(uint32(fG) < uint32(fF))
	ba = a9 + base.I32_wrap_i64(int64(uint64(jv)>>(uint(e)%64)))
	fI = ba + base.I32_wrap_i64(int64(uint64(jw)>>(uint(e)%64)))
	pf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jx = base.I64_extend_i32_u(fI) + pf*pg
	jy = pd*pe + jx&i
	jz = pb*pc + jy&i
	jA = o9*pa + jz&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(jA)
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	po = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fJ = base.B2i32(uint32(a9) < uint32(fH)) + base.B2i32(uint32(ba) < uint32(a9)) + base.B2i32(uint32(fI) < uint32(ba))
	bb = fJ + base.I32_wrap_i64(int64(uint64(jx)>>(uint(e)%64)))
	bc = bb + base.I32_wrap_i64(int64(uint64(jy)>>(uint(e)%64)))
	bd = bc + base.I32_wrap_i64(int64(uint64(jz)>>(uint(e)%64)))
	fK = bd + base.I32_wrap_i64(int64(uint64(jA)>>(uint(e)%64)))
	pp = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	jB = base.I64_extend_i32_u(fK) + pp*pq
	jC = pn*po + jB&i
	jD = pl*pm + jC&i
	jE = pj*pk + jD&i
	jF = ph*pi + jE&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(jF)
	pr = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ps = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	px = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fL = base.B2i32(uint32(bb) < uint32(fJ)) + base.B2i32(uint32(bc) < uint32(bb)) + base.B2i32(uint32(bd) < uint32(bc)) + base.B2i32(uint32(fK) < uint32(bd))
	be = fL + base.I32_wrap_i64(int64(uint64(jB)>>(uint(e)%64)))
	bf = be + base.I32_wrap_i64(int64(uint64(jC)>>(uint(e)%64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(jD)>>(uint(e)%64)))
	bh = bg + base.I32_wrap_i64(int64(uint64(jE)>>(uint(e)%64)))
	fM = bh + base.I32_wrap_i64(int64(uint64(jF)>>(uint(e)%64)))
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jG = base.I64_extend_i32_u(fM) + pB*pC
	jH = pz*pA + jG&i
	jI = px*py + jH&i
	jJ = pv*pw + jI&i
	jK = pt*pu + jJ&i
	jL = pr*ps + jK&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(jL)
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fN = base.B2i32(uint32(be) < uint32(fL)) + base.B2i32(uint32(bf) < uint32(be)) + base.B2i32(uint32(bg) < uint32(bf)) + base.B2i32(uint32(bh) < uint32(bg)) + base.B2i32(uint32(fM) < uint32(bh))
	bi = fN + base.I32_wrap_i64(int64(uint64(jG)>>(uint(e)%64)))
	bj = bi + base.I32_wrap_i64(int64(uint64(jH)>>(uint(e)%64)))
	bk = bj + base.I32_wrap_i64(int64(uint64(jI)>>(uint(e)%64)))
	bl = bk + base.I32_wrap_i64(int64(uint64(jJ)>>(uint(e)%64)))
	bm = bl + base.I32_wrap_i64(int64(uint64(jK)>>(uint(e)%64)))
	fO = bm + base.I32_wrap_i64(int64(uint64(jL)>>(uint(e)%64)))
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	jM = base.I64_extend_i32_u(fO) + pP*pQ
	jN = pN*pO + jM&i
	jO = pL*pM + jN&i
	jP = pJ*pK + jO&i
	jQ = pH*pI + jP&i
	jR = pF*pG + jQ&i
	jS = pD*pE + jR&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(jS)
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	p0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fP = base.B2i32(uint32(bi) < uint32(fN)) + base.B2i32(uint32(bj) < uint32(bi)) + base.B2i32(uint32(bk) < uint32(bj)) + base.B2i32(uint32(bl) < uint32(bk)) + base.B2i32(uint32(bm) < uint32(bl)) + base.B2i32(uint32(fO) < uint32(bm))
	bn = fP + base.I32_wrap_i64(int64(uint64(jM)>>(uint(e)%64)))
	bo = bn + base.I32_wrap_i64(int64(uint64(jN)>>(uint(e)%64)))
	bp = bo + base.I32_wrap_i64(int64(uint64(jO)>>(uint(e)%64)))
	bq = bp + base.I32_wrap_i64(int64(uint64(jP)>>(uint(e)%64)))
	br = bq + base.I32_wrap_i64(int64(uint64(jQ)>>(uint(e)%64)))
	bs = br + base.I32_wrap_i64(int64(uint64(jR)>>(uint(e)%64)))
	fQ = bs + base.I32_wrap_i64(int64(uint64(jS)>>(uint(e)%64)))
	p5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jT = base.I64_extend_i32_u(fQ) + p5*p6
	jU = p3*p4 + jT&i
	jV = p1*p2 + jU&i
	jW = pZ*p0 + jV&i
	jX = pX*pY + jW&i
	jY = pV*pW + jX&i
	jZ = pT*pU + jY&i
	j0 = pR*pS + jZ&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(j0)
	p7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	qb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qe = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fR = base.B2i32(uint32(bn) < uint32(fP)) + base.B2i32(uint32(bo) < uint32(bn)) + base.B2i32(uint32(bp) < uint32(bo)) + base.B2i32(uint32(bq) < uint32(bp)) + base.B2i32(uint32(br) < uint32(bq)) + base.B2i32(uint32(bs) < uint32(br)) + base.B2i32(uint32(fQ) < uint32(bs))
	bt = fR + base.I32_wrap_i64(int64(uint64(jT)>>(uint(e)%64)))
	bu = bt + base.I32_wrap_i64(int64(uint64(jU)>>(uint(e)%64)))
	bv = bu + base.I32_wrap_i64(int64(uint64(jV)>>(uint(e)%64)))
	bw = bv + base.I32_wrap_i64(int64(uint64(jW)>>(uint(e)%64)))
	bx = bw + base.I32_wrap_i64(int64(uint64(jX)>>(uint(e)%64)))
	by = bx + base.I32_wrap_i64(int64(uint64(jY)>>(uint(e)%64)))
	bz = by + base.I32_wrap_i64(int64(uint64(jZ)>>(uint(e)%64)))
	fS = bz + base.I32_wrap_i64(int64(uint64(j0)>>(uint(e)%64)))
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	qk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	j1 = base.I64_extend_i32_u(fS) + qj*qk
	j2 = qh*qi + j1&i
	j3 = qf*qg + j2&i
	j4 = qd*qe + j3&i
	j5 = qb*qc + j4&i
	j6 = p9*qa + j5&i
	j7 = p7*p8 + j6&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(j7)
	ql = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fT = base.B2i32(uint32(bt) < uint32(fR)) + base.B2i32(uint32(bu) < uint32(bt)) + base.B2i32(uint32(bv) < uint32(bu)) + base.B2i32(uint32(bw) < uint32(bv)) + base.B2i32(uint32(bx) < uint32(bw)) + base.B2i32(uint32(by) < uint32(bx)) + base.B2i32(uint32(bz) < uint32(by)) + base.B2i32(uint32(fS) < uint32(bz))
	bA = fT + base.I32_wrap_i64(int64(uint64(j1)>>(uint(e)%64)))
	bB = bA + base.I32_wrap_i64(int64(uint64(j2)>>(uint(e)%64)))
	bC = bB + base.I32_wrap_i64(int64(uint64(j3)>>(uint(e)%64)))
	bD = bC + base.I32_wrap_i64(int64(uint64(j4)>>(uint(e)%64)))
	bE = bD + base.I32_wrap_i64(int64(uint64(j5)>>(uint(e)%64)))
	bF = bE + base.I32_wrap_i64(int64(uint64(j6)>>(uint(e)%64)))
	fU = bF + base.I32_wrap_i64(int64(uint64(j7)>>(uint(e)%64)))
	qv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	j8 = base.I64_extend_i32_u(fU) + qv*qw
	j9 = qt*qu + j8&i
	ka = qr*qs + j9&i
	kb = qp*qq + ka&i
	kc = qn*qo + kb&i
	kd = ql*qm + kc&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(kd)
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fV = base.B2i32(uint32(bA) < uint32(fT)) + base.B2i32(uint32(bB) < uint32(bA)) + base.B2i32(uint32(bC) < uint32(bB)) + base.B2i32(uint32(bD) < uint32(bC)) + base.B2i32(uint32(bE) < uint32(bD)) + base.B2i32(uint32(bF) < uint32(bE)) + base.B2i32(uint32(fU) < uint32(bF))
	bG = fV + base.I32_wrap_i64(int64(uint64(j8)>>(uint(e)%64)))
	bH = bG + base.I32_wrap_i64(int64(uint64(j9)>>(uint(e)%64)))
	bI = bH + base.I32_wrap_i64(int64(uint64(ka)>>(uint(e)%64)))
	bJ = bI + base.I32_wrap_i64(int64(uint64(kb)>>(uint(e)%64)))
	bK = bJ + base.I32_wrap_i64(int64(uint64(kc)>>(uint(e)%64)))
	fW = bK + base.I32_wrap_i64(int64(uint64(kd)>>(uint(e)%64)))
	qF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ke = base.I64_extend_i32_u(fW) + qF*qG
	kf = qD*qE + ke&i
	kg = qB*qC + kf&i
	kh = qz*qA + kg&i
	ki = qx*qy + kh&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(ki)
	qH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	qJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fX = base.B2i32(uint32(bG) < uint32(fV)) + base.B2i32(uint32(bH) < uint32(bG)) + base.B2i32(uint32(bI) < uint32(bH)) + base.B2i32(uint32(bJ) < uint32(bI)) + base.B2i32(uint32(bK) < uint32(bJ)) + base.B2i32(uint32(fW) < uint32(bK))
	bL = fX + base.I32_wrap_i64(int64(uint64(ke)>>(uint(e)%64)))
	bM = bL + base.I32_wrap_i64(int64(uint64(kf)>>(uint(e)%64)))
	bN = bM + base.I32_wrap_i64(int64(uint64(kg)>>(uint(e)%64)))
	bO = bN + base.I32_wrap_i64(int64(uint64(kh)>>(uint(e)%64)))
	fY = bO + base.I32_wrap_i64(int64(uint64(ki)>>(uint(e)%64)))
	qN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	kj = base.I64_extend_i32_u(fY) + qN*qO
	kk = qL*qM + kj&i
	kl = qJ*qK + kk&i
	km = qH*qI + kl&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(km)
	qP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fZ = base.B2i32(uint32(bL) < uint32(fX)) + base.B2i32(uint32(bM) < uint32(bL)) + base.B2i32(uint32(bN) < uint32(bM)) + base.B2i32(uint32(bO) < uint32(bN)) + base.B2i32(uint32(fY) < uint32(bO))
	bP = fZ + base.I32_wrap_i64(int64(uint64(kj)>>(uint(e)%64)))
	bQ = bP + base.I32_wrap_i64(int64(uint64(kk)>>(uint(e)%64)))
	bR = bQ + base.I32_wrap_i64(int64(uint64(kl)>>(uint(e)%64)))
	f0 = bR + base.I32_wrap_i64(int64(uint64(km)>>(uint(e)%64)))
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	kn = base.I64_extend_i32_u(f0) + qT*qU
	ko = qR*qS + kn&i
	kp = qP*qQ + ko&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(kp)
	qV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	f1 = base.B2i32(uint32(bP) < uint32(fZ)) + base.B2i32(uint32(bQ) < uint32(bP)) + base.B2i32(uint32(bR) < uint32(bQ)) + base.B2i32(uint32(f0) < uint32(bR))
	bS = f1 + base.I32_wrap_i64(int64(uint64(kn)>>(uint(e)%64)))
	bT = bS + base.I32_wrap_i64(int64(uint64(ko)>>(uint(e)%64)))
	f2 = bT + base.I32_wrap_i64(int64(uint64(kp)>>(uint(e)%64)))
	qX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	kq = base.I64_extend_i32_u(f2) + qX*qY
	kr = qV*qW + kq&i
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(kr)
	qZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	q0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	f3 = base.B2i32(uint32(bS) < uint32(f1)) + base.B2i32(uint32(bT) < uint32(bS)) + base.B2i32(uint32(f2) < uint32(bT))
	bU = f3 + base.I32_wrap_i64(int64(uint64(kq)>>(uint(e)%64)))
	f4 = bU + base.I32_wrap_i64(int64(uint64(kr)>>(uint(e)%64)))
	ks = qZ*q0 + base.I64_extend_i32_u(f4)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(ks)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(ks)>>(uint(e)%64))) + (base.B2i32(uint32(bU) < uint32(f3)) + base.B2i32(uint32(f4) < uint32(bU)))
i:
	oW = m.G0
	m.G0 = oW + 32
	return
w:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l3 <= 15 {
		goto x
	}
	R = 1
	y = r << 2
	b = l1 + y
	p = l4 + r
	gb = 0
	t = gb - l4
	if gb <= t {
		goto j
	}
	gc = 2
	b3 = p<<(uint(gc)%32) - t<<(uint(gc)%32) + b - 4
	gd = t
y:
	oR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if oR == 0 {
		goto z
	}
	al = -1
d:
	c = l2 + y
	q = l5 + r
	if 0 <= l5 {
		goto k
	}
	gu = 2
	b7 = q<<(uint(gu)%32) - l5<<(uint(gu)%32) + l2 - 4
	gv = l5
A:
	oT = *(*int32)(unsafe.Add(a, uint32(b7)))
	if oT == 0 {
		goto B
	}
	ao = -1
e:
	switch al*3 + ao + 4 {
	case 0:
		goto C
	case 1, 3, 4, 5, 7:
		goto D
	case 2:
		goto E
	case 6:
		goto F
	case 8:
		goto G
	default:
		z = R
	}
b:
	if l3&2147483646 != 16 {
		goto l
	}
	if a8 != 0 {
		goto l
	}
	o = l6 + l3<<2
	d = l6 + 32
	q1 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	q2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kt = q1 * q2
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(kt)
	q3 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	q4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	q6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	f = 32
	ku = q5*q6 + int64(uint64(kt)>>(uint(f)%64))
	j = 4294967295
	kv = q3*q4 + ku&j
	*(*uint32)(unsafe.Add(a, uint32(o)+4)) = uint32(kv)
	q7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	q8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gM = base.I32_wrap_i64(int64(uint64(kv) >> (uint(f) % 64)))
	gN = gM + base.I32_wrap_i64(int64(uint64(ku)>>(uint(f)%64)))
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	rc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kw = base.I64_extend_i32_u(gN) + rb*rc
	kx = q9*ra + kw&j
	ky = q7*q8 + kx&j
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(ky)
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	re = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	rg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ri = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gO = base.I32_wrap_i64(int64(uint64(kw) >> (uint(f) % 64)))
	cb = gO + base.B2i32(uint32(gN) < uint32(gM))
	cc = cb + base.I32_wrap_i64(int64(uint64(kx)>>(uint(f)%64)))
	gP = cc + base.I32_wrap_i64(int64(uint64(ky)>>(uint(f)%64)))
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kz = base.I64_extend_i32_u(gP) + rj*rk
	kA = rh*ri + kz&j
	kB = rf*rg + kA&j
	kC = rd*re + kB&j
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(kC)
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ro = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	gQ = base.B2i32(uint32(cb) < uint32(gO)) + base.B2i32(uint32(cc) < uint32(cb)) + base.B2i32(uint32(gP) < uint32(cc))
	cd = gQ + base.I32_wrap_i64(int64(uint64(kz)>>(uint(f)%64)))
	ce = cd + base.I32_wrap_i64(int64(uint64(kA)>>(uint(f)%64)))
	cf = ce + base.I32_wrap_i64(int64(uint64(kB)>>(uint(f)%64)))
	gR = cf + base.I32_wrap_i64(int64(uint64(kC)>>(uint(f)%64)))
	rt = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	kD = base.I64_extend_i32_u(gR) + rt*ru
	kE = rr*rs + kD&j
	kF = rp*rq + kE&j
	kG = rn*ro + kF&j
	kH = rl*rm + kG&j
	*(*uint32)(unsafe.Add(a, uint32(o)+16)) = uint32(kH)
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	rw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	rA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	rC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	rE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gS = base.B2i32(uint32(cd) < uint32(gQ)) + base.B2i32(uint32(ce) < uint32(cd)) + base.B2i32(uint32(cf) < uint32(ce)) + base.B2i32(uint32(gR) < uint32(cf))
	cg = gS + base.I32_wrap_i64(int64(uint64(kD)>>(uint(f)%64)))
	ch = cg + base.I32_wrap_i64(int64(uint64(kE)>>(uint(f)%64)))
	ci = ch + base.I32_wrap_i64(int64(uint64(kF)>>(uint(f)%64)))
	cj = ci + base.I32_wrap_i64(int64(uint64(kG)>>(uint(f)%64)))
	gT = cj + base.I32_wrap_i64(int64(uint64(kH)>>(uint(f)%64)))
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kI = base.I64_extend_i32_u(gT) + rF*rG
	kJ = rD*rE + kI&j
	kK = rB*rC + kJ&j
	kL = rz*rA + kK&j
	kM = rx*ry + kL&j
	kN = rv*rw + kM&j
	*(*uint32)(unsafe.Add(a, uint32(o)+20)) = uint32(kN)
	rH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	rI = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	rK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	rM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	rO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	rQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	rS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	gU = base.B2i32(uint32(cg) < uint32(gS)) + base.B2i32(uint32(ch) < uint32(cg)) + base.B2i32(uint32(ci) < uint32(ch)) + base.B2i32(uint32(cj) < uint32(ci)) + base.B2i32(uint32(gT) < uint32(cj))
	ck = gU + base.I32_wrap_i64(int64(uint64(kI)>>(uint(f)%64)))
	cl = ck + base.I32_wrap_i64(int64(uint64(kJ)>>(uint(f)%64)))
	cm = cl + base.I32_wrap_i64(int64(uint64(kK)>>(uint(f)%64)))
	cn = cm + base.I32_wrap_i64(int64(uint64(kL)>>(uint(f)%64)))
	co = cn + base.I32_wrap_i64(int64(uint64(kM)>>(uint(f)%64)))
	gV = co + base.I32_wrap_i64(int64(uint64(kN)>>(uint(f)%64)))
	rT = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	rU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	kO = base.I64_extend_i32_u(gV) + rT*rU
	kP = rR*rS + kO&j
	kQ = rP*rQ + kP&j
	kR = rN*rO + kQ&j
	kS = rL*rM + kR&j
	kT = rJ*rK + kS&j
	kU = rH*rI + kT&j
	*(*uint32)(unsafe.Add(a, uint32(o)+24)) = uint32(kU)
	rV = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	rY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	rZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	r0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	r1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	r6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	r7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	r8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gW = base.B2i32(uint32(ck) < uint32(gU)) + base.B2i32(uint32(cl) < uint32(ck)) + base.B2i32(uint32(cm) < uint32(cl)) + base.B2i32(uint32(cn) < uint32(cm)) + base.B2i32(uint32(co) < uint32(cn)) + base.B2i32(uint32(gV) < uint32(co))
	cp = gW + base.I32_wrap_i64(int64(uint64(kO)>>(uint(f)%64)))
	cq = cp + base.I32_wrap_i64(int64(uint64(kP)>>(uint(f)%64)))
	cr = cq + base.I32_wrap_i64(int64(uint64(kQ)>>(uint(f)%64)))
	cs = cr + base.I32_wrap_i64(int64(uint64(kR)>>(uint(f)%64)))
	ct = cs + base.I32_wrap_i64(int64(uint64(kS)>>(uint(f)%64)))
	cu = ct + base.I32_wrap_i64(int64(uint64(kT)>>(uint(f)%64)))
	gX = cu + base.I32_wrap_i64(int64(uint64(kU)>>(uint(f)%64)))
	r9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sa = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kV = base.I64_extend_i32_u(gX) + r9*sa
	kW = r7*r8 + kV&j
	kX = r5*r6 + kW&j
	kY = r3*r4 + kX&j
	kZ = r1*r2 + kY&j
	k0 = rZ*r0 + kZ&j
	k1 = rX*rY + k0&j
	k2 = rV*rW + k1&j
	*(*uint32)(unsafe.Add(a, uint32(o)+28)) = uint32(k2)
	sb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	sd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	se = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	sf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	sg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sh = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	si = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	gY = base.B2i32(uint32(cp) < uint32(gW)) + base.B2i32(uint32(cq) < uint32(cp)) + base.B2i32(uint32(cr) < uint32(cq)) + base.B2i32(uint32(cs) < uint32(cr)) + base.B2i32(uint32(ct) < uint32(cs)) + base.B2i32(uint32(cu) < uint32(ct)) + base.B2i32(uint32(gX) < uint32(cu))
	cv = gY + base.I32_wrap_i64(int64(uint64(kV)>>(uint(f)%64)))
	cw = cv + base.I32_wrap_i64(int64(uint64(kW)>>(uint(f)%64)))
	cx = cw + base.I32_wrap_i64(int64(uint64(kX)>>(uint(f)%64)))
	cy = cx + base.I32_wrap_i64(int64(uint64(kY)>>(uint(f)%64)))
	cz = cy + base.I32_wrap_i64(int64(uint64(kZ)>>(uint(f)%64)))
	cA = cz + base.I32_wrap_i64(int64(uint64(k0)>>(uint(f)%64)))
	cB = cA + base.I32_wrap_i64(int64(uint64(k1)>>(uint(f)%64)))
	gZ = cB + base.I32_wrap_i64(int64(uint64(k2)>>(uint(f)%64)))
	sn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	so = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	k3 = base.I64_extend_i32_u(gZ) + sn*so
	k4 = sl*sm + k3&j
	k5 = sj*sk + k4&j
	k6 = sh*si + k5&j
	k7 = sf*sg + k6&j
	k8 = sd*se + k7&j
	k9 = sb*sc + k8&j
	*(*uint32)(unsafe.Add(a, uint32(o)+32)) = uint32(k9)
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ss = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	st = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	su = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	sw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	sy = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	g0 = base.B2i32(uint32(cv) < uint32(gY)) + base.B2i32(uint32(cw) < uint32(cv)) + base.B2i32(uint32(cx) < uint32(cw)) + base.B2i32(uint32(cy) < uint32(cx)) + base.B2i32(uint32(cz) < uint32(cy)) + base.B2i32(uint32(cA) < uint32(cz)) + base.B2i32(uint32(cB) < uint32(cA)) + base.B2i32(uint32(gZ) < uint32(cB))
	cC = g0 + base.I32_wrap_i64(int64(uint64(k3)>>(uint(f)%64)))
	cD = cC + base.I32_wrap_i64(int64(uint64(k4)>>(uint(f)%64)))
	cE = cD + base.I32_wrap_i64(int64(uint64(k5)>>(uint(f)%64)))
	cF = cE + base.I32_wrap_i64(int64(uint64(k6)>>(uint(f)%64)))
	cG = cF + base.I32_wrap_i64(int64(uint64(k7)>>(uint(f)%64)))
	cH = cG + base.I32_wrap_i64(int64(uint64(k8)>>(uint(f)%64)))
	g1 = cH + base.I32_wrap_i64(int64(uint64(k9)>>(uint(f)%64)))
	sz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	la = base.I64_extend_i32_u(g1) + sz*sA
	lb = sx*sy + la&j
	lc = sv*sw + lb&j
	ld = st*su + lc&j
	le = sr*ss + ld&j
	lf = sp*sq + le&j
	*(*uint32)(unsafe.Add(a, uint32(o)+36)) = uint32(lf)
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	sE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	sG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	sI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g2 = base.B2i32(uint32(cC) < uint32(g0)) + base.B2i32(uint32(cD) < uint32(cC)) + base.B2i32(uint32(cE) < uint32(cD)) + base.B2i32(uint32(cF) < uint32(cE)) + base.B2i32(uint32(cG) < uint32(cF)) + base.B2i32(uint32(cH) < uint32(cG)) + base.B2i32(uint32(g1) < uint32(cH))
	cI = g2 + base.I32_wrap_i64(int64(uint64(la)>>(uint(f)%64)))
	cJ = cI + base.I32_wrap_i64(int64(uint64(lb)>>(uint(f)%64)))
	cK = cJ + base.I32_wrap_i64(int64(uint64(lc)>>(uint(f)%64)))
	cL = cK + base.I32_wrap_i64(int64(uint64(ld)>>(uint(f)%64)))
	cM = cL + base.I32_wrap_i64(int64(uint64(le)>>(uint(f)%64)))
	g3 = cM + base.I32_wrap_i64(int64(uint64(lf)>>(uint(f)%64)))
	sJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lg = base.I64_extend_i32_u(g3) + sJ*sK
	lh = sH*sI + lg&j
	li = sF*sG + lh&j
	lj = sD*sE + li&j
	lk = sB*sC + lj&j
	*(*uint32)(unsafe.Add(a, uint32(o)+40)) = uint32(lk)
	sL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	sM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	sP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	sQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	g4 = base.B2i32(uint32(cI) < uint32(g2)) + base.B2i32(uint32(cJ) < uint32(cI)) + base.B2i32(uint32(cK) < uint32(cJ)) + base.B2i32(uint32(cL) < uint32(cK)) + base.B2i32(uint32(cM) < uint32(cL)) + base.B2i32(uint32(g3) < uint32(cM))
	cN = g4 + base.I32_wrap_i64(int64(uint64(lg)>>(uint(f)%64)))
	cO = cN + base.I32_wrap_i64(int64(uint64(lh)>>(uint(f)%64)))
	cP = cO + base.I32_wrap_i64(int64(uint64(li)>>(uint(f)%64)))
	cQ = cP + base.I32_wrap_i64(int64(uint64(lj)>>(uint(f)%64)))
	g5 = cQ + base.I32_wrap_i64(int64(uint64(lk)>>(uint(f)%64)))
	sR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	ll = base.I64_extend_i32_u(g5) + sR*sS
	lm = sP*sQ + ll&j
	ln = sN*sO + lm&j
	lo = sL*sM + ln&j
	*(*uint32)(unsafe.Add(a, uint32(o)+44)) = uint32(lo)
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g6 = base.B2i32(uint32(cN) < uint32(g4)) + base.B2i32(uint32(cO) < uint32(cN)) + base.B2i32(uint32(cP) < uint32(cO)) + base.B2i32(uint32(cQ) < uint32(cP)) + base.B2i32(uint32(g5) < uint32(cQ))
	cR = g6 + base.I32_wrap_i64(int64(uint64(ll)>>(uint(f)%64)))
	cS = cR + base.I32_wrap_i64(int64(uint64(lm)>>(uint(f)%64)))
	cT = cS + base.I32_wrap_i64(int64(uint64(ln)>>(uint(f)%64)))
	g7 = cT + base.I32_wrap_i64(int64(uint64(lo)>>(uint(f)%64)))
	sX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	sY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lp = base.I64_extend_i32_u(g7) + sX*sY
	lq = sV*sW + lp&j
	lr = sT*sU + lq&j
	*(*uint32)(unsafe.Add(a, uint32(o)+48)) = uint32(lr)
	sZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	g8 = base.B2i32(uint32(cR) < uint32(g6)) + base.B2i32(uint32(cS) < uint32(cR)) + base.B2i32(uint32(cT) < uint32(cS)) + base.B2i32(uint32(g7) < uint32(cT))
	cU = g8 + base.I32_wrap_i64(int64(uint64(lp)>>(uint(f)%64)))
	cV = cU + base.I32_wrap_i64(int64(uint64(lq)>>(uint(f)%64)))
	g9 = cV + base.I32_wrap_i64(int64(uint64(lr)>>(uint(f)%64)))
	s1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	ls = base.I64_extend_i32_u(g9) + s1*s2
	lt = sZ*s0 + ls&j
	*(*uint32)(unsafe.Add(a, uint32(o)+52)) = uint32(lt)
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	s4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	ha = base.B2i32(uint32(cU) < uint32(g8)) + base.B2i32(uint32(cV) < uint32(cU)) + base.B2i32(uint32(g9) < uint32(cV))
	cW = ha + base.I32_wrap_i64(int64(uint64(ls)>>(uint(f)%64)))
	hb = cW + base.I32_wrap_i64(int64(uint64(lt)>>(uint(f)%64)))
	lu = s3*s4 + base.I64_extend_i32_u(hb)
	*(*uint32)(unsafe.Add(a, uint32(o)+56)) = uint32(lu)
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = base.I32_wrap_i64(int64(uint64(lu)>>(uint(f)%64))) + (base.B2i32(uint32(cW) < uint32(ha)) + base.B2i32(uint32(hb) < uint32(cW)))
	hc = z
H:
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lv = s5 * s6
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(lv)
	s7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	s9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ta = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	g = 32
	lw = s9*ta + int64(uint64(lv)>>(uint(g)%64))
	k = 4294967295
	lx = s7*s8 + lw&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(lx)
	tb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	td = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	te = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hd = base.I32_wrap_i64(int64(uint64(lx) >> (uint(g) % 64)))
	he = hd + base.I32_wrap_i64(int64(uint64(lw)>>(uint(g)%64)))
	tf = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ly = base.I64_extend_i32_u(he) + tf*tg
	lz = td*te + ly&k
	lA = tb*tc + lz&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(lA)
	th = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ti = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hf = base.I32_wrap_i64(int64(uint64(ly) >> (uint(g) % 64)))
	cX = hf + base.B2i32(uint32(he) < uint32(hd))
	cY = cX + base.I32_wrap_i64(int64(uint64(lz)>>(uint(g)%64)))
	hg = cY + base.I32_wrap_i64(int64(uint64(lA)>>(uint(g)%64)))
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lB = base.I64_extend_i32_u(hg) + tn*to
	lC = tl*tm + lB&k
	lD = tj*tk + lC&k
	lE = th*ti + lD&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(lE)
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hh = base.B2i32(uint32(cX) < uint32(hf)) + base.B2i32(uint32(cY) < uint32(cX)) + base.B2i32(uint32(hg) < uint32(cY))
	cZ = hh + base.I32_wrap_i64(int64(uint64(lB)>>(uint(g)%64)))
	c0 = cZ + base.I32_wrap_i64(int64(uint64(lC)>>(uint(g)%64)))
	c1 = c0 + base.I32_wrap_i64(int64(uint64(lD)>>(uint(g)%64)))
	hi = c1 + base.I32_wrap_i64(int64(uint64(lE)>>(uint(g)%64)))
	tx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ty = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	lF = base.I64_extend_i32_u(hi) + tx*ty
	lG = tv*tw + lF&k
	lH = tt*tu + lG&k
	lI = tr*ts + lH&k
	lJ = tp*tq + lI&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(lJ)
	tz = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	tB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hj = base.B2i32(uint32(cZ) < uint32(hh)) + base.B2i32(uint32(c0) < uint32(cZ)) + base.B2i32(uint32(c1) < uint32(c0)) + base.B2i32(uint32(hi) < uint32(c1))
	c2 = hj + base.I32_wrap_i64(int64(uint64(lF)>>(uint(g)%64)))
	c3 = c2 + base.I32_wrap_i64(int64(uint64(lG)>>(uint(g)%64)))
	c4 = c3 + base.I32_wrap_i64(int64(uint64(lH)>>(uint(g)%64)))
	c5 = c4 + base.I32_wrap_i64(int64(uint64(lI)>>(uint(g)%64)))
	hk = c5 + base.I32_wrap_i64(int64(uint64(lJ)>>(uint(g)%64)))
	tJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lK = base.I64_extend_i32_u(hk) + tJ*tK
	lL = tH*tI + lK&k
	lM = tF*tG + lL&k
	lN = tD*tE + lM&k
	lO = tB*tC + lN&k
	lP = tz*tA + lO&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(lP)
	tL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	tM = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hl = base.B2i32(uint32(c2) < uint32(hj)) + base.B2i32(uint32(c3) < uint32(c2)) + base.B2i32(uint32(c4) < uint32(c3)) + base.B2i32(uint32(c5) < uint32(c4)) + base.B2i32(uint32(hk) < uint32(c5))
	c6 = hl + base.I32_wrap_i64(int64(uint64(lK)>>(uint(g)%64)))
	c7 = c6 + base.I32_wrap_i64(int64(uint64(lL)>>(uint(g)%64)))
	c8 = c7 + base.I32_wrap_i64(int64(uint64(lM)>>(uint(g)%64)))
	c9 = c8 + base.I32_wrap_i64(int64(uint64(lN)>>(uint(g)%64)))
	da = c9 + base.I32_wrap_i64(int64(uint64(lO)>>(uint(g)%64)))
	hm = da + base.I32_wrap_i64(int64(uint64(lP)>>(uint(g)%64)))
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	lQ = base.I64_extend_i32_u(hm) + tX*tY
	lR = tV*tW + lQ&k
	lS = tT*tU + lR&k
	lT = tR*tS + lS&k
	lU = tP*tQ + lT&k
	lV = tN*tO + lU&k
	lW = tL*tM + lV&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(lW)
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hn = base.B2i32(uint32(c6) < uint32(hl)) + base.B2i32(uint32(c7) < uint32(c6)) + base.B2i32(uint32(c8) < uint32(c7)) + base.B2i32(uint32(c9) < uint32(c8)) + base.B2i32(uint32(da) < uint32(c9)) + base.B2i32(uint32(hm) < uint32(da))
	db = hn + base.I32_wrap_i64(int64(uint64(lQ)>>(uint(g)%64)))
	dc = db + base.I32_wrap_i64(int64(uint64(lR)>>(uint(g)%64)))
	dd = dc + base.I32_wrap_i64(int64(uint64(lS)>>(uint(g)%64)))
	de = dd + base.I32_wrap_i64(int64(uint64(lT)>>(uint(g)%64)))
	df = de + base.I32_wrap_i64(int64(uint64(lU)>>(uint(g)%64)))
	dg = df + base.I32_wrap_i64(int64(uint64(lV)>>(uint(g)%64)))
	ho = dg + base.I32_wrap_i64(int64(uint64(lW)>>(uint(g)%64)))
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lX = base.I64_extend_i32_u(ho) + ud*ue
	lY = ub*uc + lX&k
	lZ = t9*ua + lY&k
	l7 = t7*t8 + lZ&k
	l8 = t5*t6 + l7&k
	l9 = t3*t4 + l8&k
	ma = t1*t2 + l9&k
	mb = tZ*t0 + ma&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(mb)
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	ul = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	um = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	un = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	up = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	uq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hp = base.B2i32(uint32(db) < uint32(hn)) + base.B2i32(uint32(dc) < uint32(db)) + base.B2i32(uint32(dd) < uint32(dc)) + base.B2i32(uint32(de) < uint32(dd)) + base.B2i32(uint32(df) < uint32(de)) + base.B2i32(uint32(dg) < uint32(df)) + base.B2i32(uint32(ho) < uint32(dg))
	dh = hp + base.I32_wrap_i64(int64(uint64(lX)>>(uint(g)%64)))
	di = dh + base.I32_wrap_i64(int64(uint64(lY)>>(uint(g)%64)))
	dj = di + base.I32_wrap_i64(int64(uint64(lZ)>>(uint(g)%64)))
	dk = dj + base.I32_wrap_i64(int64(uint64(l7)>>(uint(g)%64)))
	dl = dk + base.I32_wrap_i64(int64(uint64(l8)>>(uint(g)%64)))
	dm = dl + base.I32_wrap_i64(int64(uint64(l9)>>(uint(g)%64)))
	dn = dm + base.I32_wrap_i64(int64(uint64(ma)>>(uint(g)%64)))
	hq = dn + base.I32_wrap_i64(int64(uint64(mb)>>(uint(g)%64)))
	ur = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	us = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mc = base.I64_extend_i32_u(hq) + ur*us
	md = up*uq + mc&k
	me = un*uo + md&k
	mf = ul*um + me&k
	mg = uj*uk + mf&k
	mh = uh*ui + mg&k
	mi = uf*ug + mh&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(mi)
	ut = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	uu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	uv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ux = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hr = base.B2i32(uint32(dh) < uint32(hp)) + base.B2i32(uint32(di) < uint32(dh)) + base.B2i32(uint32(dj) < uint32(di)) + base.B2i32(uint32(dk) < uint32(dj)) + base.B2i32(uint32(dl) < uint32(dk)) + base.B2i32(uint32(dm) < uint32(dl)) + base.B2i32(uint32(dn) < uint32(dm)) + base.B2i32(uint32(hq) < uint32(dn))
	do = hr + base.I32_wrap_i64(int64(uint64(mc)>>(uint(g)%64)))
	dp = do + base.I32_wrap_i64(int64(uint64(md)>>(uint(g)%64)))
	dq = dp + base.I32_wrap_i64(int64(uint64(me)>>(uint(g)%64)))
	dr = dq + base.I32_wrap_i64(int64(uint64(mf)>>(uint(g)%64)))
	ds = dr + base.I32_wrap_i64(int64(uint64(mg)>>(uint(g)%64)))
	dt = ds + base.I32_wrap_i64(int64(uint64(mh)>>(uint(g)%64)))
	hs = dt + base.I32_wrap_i64(int64(uint64(mi)>>(uint(g)%64)))
	uD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	mj = base.I64_extend_i32_u(hs) + uD*uE
	mk = uB*uC + mj&k
	ml = uz*uA + mk&k
	mm = ux*uy + ml&k
	mn = uv*uw + mm&k
	mo = ut*uu + mn&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(mo)
	uF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	uH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ht = base.B2i32(uint32(do) < uint32(hr)) + base.B2i32(uint32(dp) < uint32(do)) + base.B2i32(uint32(dq) < uint32(dp)) + base.B2i32(uint32(dr) < uint32(dq)) + base.B2i32(uint32(ds) < uint32(dr)) + base.B2i32(uint32(dt) < uint32(ds)) + base.B2i32(uint32(hs) < uint32(dt))
	du = ht + base.I32_wrap_i64(int64(uint64(mj)>>(uint(g)%64)))
	dv = du + base.I32_wrap_i64(int64(uint64(mk)>>(uint(g)%64)))
	dw = dv + base.I32_wrap_i64(int64(uint64(ml)>>(uint(g)%64)))
	dx = dw + base.I32_wrap_i64(int64(uint64(mm)>>(uint(g)%64)))
	dy = dx + base.I32_wrap_i64(int64(uint64(mn)>>(uint(g)%64)))
	hu = dy + base.I32_wrap_i64(int64(uint64(mo)>>(uint(g)%64)))
	uN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mp = base.I64_extend_i32_u(hu) + uN*uO
	mq = uL*uM + mp&k
	mr = uJ*uK + mq&k
	ms = uH*uI + mr&k
	mt = uF*uG + ms&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(mt)
	uP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	uT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hv = base.B2i32(uint32(du) < uint32(ht)) + base.B2i32(uint32(dv) < uint32(du)) + base.B2i32(uint32(dw) < uint32(dv)) + base.B2i32(uint32(dx) < uint32(dw)) + base.B2i32(uint32(dy) < uint32(dx)) + base.B2i32(uint32(hu) < uint32(dy))
	dz = hv + base.I32_wrap_i64(int64(uint64(mp)>>(uint(g)%64)))
	dA = dz + base.I32_wrap_i64(int64(uint64(mq)>>(uint(g)%64)))
	dB = dA + base.I32_wrap_i64(int64(uint64(mr)>>(uint(g)%64)))
	dC = dB + base.I32_wrap_i64(int64(uint64(ms)>>(uint(g)%64)))
	hw = dC + base.I32_wrap_i64(int64(uint64(mt)>>(uint(g)%64)))
	uV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	mu = base.I64_extend_i32_u(hw) + uV*uW
	mv = uT*uU + mu&k
	mw = uR*uS + mv&k
	mx = uP*uQ + mw&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(mx)
	uX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	u0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hx = base.B2i32(uint32(dz) < uint32(hv)) + base.B2i32(uint32(dA) < uint32(dz)) + base.B2i32(uint32(dB) < uint32(dA)) + base.B2i32(uint32(dC) < uint32(dB)) + base.B2i32(uint32(hw) < uint32(dC))
	dD = hx + base.I32_wrap_i64(int64(uint64(mu)>>(uint(g)%64)))
	dE = dD + base.I32_wrap_i64(int64(uint64(mv)>>(uint(g)%64)))
	dF = dE + base.I32_wrap_i64(int64(uint64(mw)>>(uint(g)%64)))
	hy = dF + base.I32_wrap_i64(int64(uint64(mx)>>(uint(g)%64)))
	u1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	u2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	my = base.I64_extend_i32_u(hy) + u1*u2
	mz = uZ*u0 + my&k
	mA = uX*uY + mz&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(mA)
	u3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	u4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hz = base.B2i32(uint32(dD) < uint32(hx)) + base.B2i32(uint32(dE) < uint32(dD)) + base.B2i32(uint32(dF) < uint32(dE)) + base.B2i32(uint32(hy) < uint32(dF))
	dG = hz + base.I32_wrap_i64(int64(uint64(my)>>(uint(g)%64)))
	dH = dG + base.I32_wrap_i64(int64(uint64(mz)>>(uint(g)%64)))
	hA = dH + base.I32_wrap_i64(int64(uint64(mA)>>(uint(g)%64)))
	u5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	mB = base.I64_extend_i32_u(hA) + u5*u6
	mC = u3*u4 + mB&k
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(mC)
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hB = base.B2i32(uint32(dG) < uint32(hz)) + base.B2i32(uint32(dH) < uint32(dG)) + base.B2i32(uint32(hA) < uint32(dH))
	dI = hB + base.I32_wrap_i64(int64(uint64(mB)>>(uint(g)%64)))
	hC = dI + base.I32_wrap_i64(int64(uint64(mC)>>(uint(g)%64)))
	mD = u7*u8 + base.I64_extend_i32_u(hC)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(mD)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(mD)>>(uint(g)%64))) + (base.B2i32(uint32(dI) < uint32(hB)) + base.B2i32(uint32(hC) < uint32(dI)))
	n = l0 + l3<<2
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	va = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	mE = u9 * va
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(mE)
	vb = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	vd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	ve = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	h = 32
	mF = vd*ve + int64(uint64(mE)>>(uint(h)%64))
	l = 4294967295
	mG = vb*vc + mF&l
	*(*uint32)(unsafe.Add(a, uint32(n)+4)) = uint32(mG)
	vf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vg = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	vh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	hD = base.I32_wrap_i64(int64(uint64(mG) >> (uint(h) % 64)))
	hE = hD + base.I32_wrap_i64(int64(uint64(mF)>>(uint(h)%64)))
	vj = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	mH = base.I64_extend_i32_u(hE) + vj*vk
	mI = vh*vi + mH&l
	mJ = vf*vg + mI&l
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(mJ)
	vl = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	vn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	vp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	hF = base.I32_wrap_i64(int64(uint64(mH) >> (uint(h) % 64)))
	dJ = hF + base.B2i32(uint32(hE) < uint32(hD))
	dK = dJ + base.I32_wrap_i64(int64(uint64(mI)>>(uint(h)%64)))
	hG = dK + base.I32_wrap_i64(int64(uint64(mJ)>>(uint(h)%64)))
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	mK = base.I64_extend_i32_u(hG) + vr*vs
	mL = vp*vq + mK&l
	mM = vn*vo + mL&l
	mN = vl*vm + mM&l
	*(*uint32)(unsafe.Add(a, uint32(n)+12)) = uint32(mN)
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	vx = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	vz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	hH = base.B2i32(uint32(dJ) < uint32(hF)) + base.B2i32(uint32(dK) < uint32(dJ)) + base.B2i32(uint32(hG) < uint32(dK))
	dL = hH + base.I32_wrap_i64(int64(uint64(mK)>>(uint(h)%64)))
	dM = dL + base.I32_wrap_i64(int64(uint64(mL)>>(uint(h)%64)))
	dN = dM + base.I32_wrap_i64(int64(uint64(mM)>>(uint(h)%64)))
	hI = dN + base.I32_wrap_i64(int64(uint64(mN)>>(uint(h)%64)))
	vB = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	mO = base.I64_extend_i32_u(hI) + vB*vC
	mP = vz*vA + mO&l
	mQ = vx*vy + mP&l
	mR = vv*vw + mQ&l
	mS = vt*vu + mR&l
	*(*uint32)(unsafe.Add(a, uint32(n)+16)) = uint32(mS)
	vD = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	vF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	vH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	vJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	vL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	hJ = base.B2i32(uint32(dL) < uint32(hH)) + base.B2i32(uint32(dM) < uint32(dL)) + base.B2i32(uint32(dN) < uint32(dM)) + base.B2i32(uint32(hI) < uint32(dN))
	dO = hJ + base.I32_wrap_i64(int64(uint64(mO)>>(uint(h)%64)))
	dP = dO + base.I32_wrap_i64(int64(uint64(mP)>>(uint(h)%64)))
	dQ = dP + base.I32_wrap_i64(int64(uint64(mQ)>>(uint(h)%64)))
	dR = dQ + base.I32_wrap_i64(int64(uint64(mR)>>(uint(h)%64)))
	hK = dR + base.I32_wrap_i64(int64(uint64(mS)>>(uint(h)%64)))
	vN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	vO = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	mT = base.I64_extend_i32_u(hK) + vN*vO
	mU = vL*vM + mT&l
	mV = vJ*vK + mU&l
	mW = vH*vI + mV&l
	mX = vF*vG + mW&l
	mY = vD*vE + mX&l
	*(*uint32)(unsafe.Add(a, uint32(n)+20)) = uint32(mY)
	vP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	vQ = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	vR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	vS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	vV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	vZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	v0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	hL = base.B2i32(uint32(dO) < uint32(hJ)) + base.B2i32(uint32(dP) < uint32(dO)) + base.B2i32(uint32(dQ) < uint32(dP)) + base.B2i32(uint32(dR) < uint32(dQ)) + base.B2i32(uint32(hK) < uint32(dR))
	dS = hL + base.I32_wrap_i64(int64(uint64(mT)>>(uint(h)%64)))
	dT = dS + base.I32_wrap_i64(int64(uint64(mU)>>(uint(h)%64)))
	dU = dT + base.I32_wrap_i64(int64(uint64(mV)>>(uint(h)%64)))
	dV = dU + base.I32_wrap_i64(int64(uint64(mW)>>(uint(h)%64)))
	dW = dV + base.I32_wrap_i64(int64(uint64(mX)>>(uint(h)%64)))
	hM = dW + base.I32_wrap_i64(int64(uint64(mY)>>(uint(h)%64)))
	v1 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	v2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	mZ = base.I64_extend_i32_u(hM) + v1*v2
	m0 = vZ*v0 + mZ&l
	m1 = vX*vY + m0&l
	m2 = vV*vW + m1&l
	m3 = vT*vU + m2&l
	m4 = vR*vS + m3&l
	m5 = vP*vQ + m4&l
	*(*uint32)(unsafe.Add(a, uint32(n)+24)) = uint32(m5)
	v3 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	v4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	v5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	v6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	v9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	wb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	wd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	we = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	wf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	hN = base.B2i32(uint32(dS) < uint32(hL)) + base.B2i32(uint32(dT) < uint32(dS)) + base.B2i32(uint32(dU) < uint32(dT)) + base.B2i32(uint32(dV) < uint32(dU)) + base.B2i32(uint32(dW) < uint32(dV)) + base.B2i32(uint32(hM) < uint32(dW))
	dX = hN + base.I32_wrap_i64(int64(uint64(mZ)>>(uint(h)%64)))
	dY = dX + base.I32_wrap_i64(int64(uint64(m0)>>(uint(h)%64)))
	dZ = dY + base.I32_wrap_i64(int64(uint64(m1)>>(uint(h)%64)))
	d0 = dZ + base.I32_wrap_i64(int64(uint64(m2)>>(uint(h)%64)))
	d1 = d0 + base.I32_wrap_i64(int64(uint64(m3)>>(uint(h)%64)))
	d2 = d1 + base.I32_wrap_i64(int64(uint64(m4)>>(uint(h)%64)))
	hO = d2 + base.I32_wrap_i64(int64(uint64(m5)>>(uint(h)%64)))
	wh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wi = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	m6 = base.I64_extend_i32_u(hO) + wh*wi
	m7 = wf*wg + m6&l
	m8 = wd*we + m7&l
	m9 = wb*wc + m8&l
	na = v9*wa + m9&l
	nb = v7*v8 + na&l
	nc = v5*v6 + nb&l
	nd = v3*v4 + nc&l
	*(*uint32)(unsafe.Add(a, uint32(n)+28)) = uint32(nd)
	wj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	wl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	wn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	wp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	wr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ws = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	wt = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	hP = base.B2i32(uint32(dX) < uint32(hN)) + base.B2i32(uint32(dY) < uint32(dX)) + base.B2i32(uint32(dZ) < uint32(dY)) + base.B2i32(uint32(d0) < uint32(dZ)) + base.B2i32(uint32(d1) < uint32(d0)) + base.B2i32(uint32(d2) < uint32(d1)) + base.B2i32(uint32(hO) < uint32(d2))
	d3 = hP + base.I32_wrap_i64(int64(uint64(m6)>>(uint(h)%64)))
	d4 = d3 + base.I32_wrap_i64(int64(uint64(m7)>>(uint(h)%64)))
	d5 = d4 + base.I32_wrap_i64(int64(uint64(m8)>>(uint(h)%64)))
	d6 = d5 + base.I32_wrap_i64(int64(uint64(m9)>>(uint(h)%64)))
	d7 = d6 + base.I32_wrap_i64(int64(uint64(na)>>(uint(h)%64)))
	d8 = d7 + base.I32_wrap_i64(int64(uint64(nb)>>(uint(h)%64)))
	d9 = d8 + base.I32_wrap_i64(int64(uint64(nc)>>(uint(h)%64)))
	hQ = d9 + base.I32_wrap_i64(int64(uint64(nd)>>(uint(h)%64)))
	wv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	ww = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	ne = base.I64_extend_i32_u(hQ) + wv*ww
	nf = wt*wu + ne&l
	ng = wr*ws + nf&l
	nh = wp*wq + ng&l
	ni = wn*wo + nh&l
	nj = wl*wm + ni&l
	nk = wj*wk + nj&l
	*(*uint32)(unsafe.Add(a, uint32(n)+32)) = uint32(nk)
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	wz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	wB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	wD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	wF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	hR = base.B2i32(uint32(d3) < uint32(hP)) + base.B2i32(uint32(d4) < uint32(d3)) + base.B2i32(uint32(d5) < uint32(d4)) + base.B2i32(uint32(d6) < uint32(d5)) + base.B2i32(uint32(d7) < uint32(d6)) + base.B2i32(uint32(d8) < uint32(d7)) + base.B2i32(uint32(d9) < uint32(d8)) + base.B2i32(uint32(hQ) < uint32(d9))
	ea = hR + base.I32_wrap_i64(int64(uint64(ne)>>(uint(h)%64)))
	eb = ea + base.I32_wrap_i64(int64(uint64(nf)>>(uint(h)%64)))
	ec = eb + base.I32_wrap_i64(int64(uint64(ng)>>(uint(h)%64)))
	ed = ec + base.I32_wrap_i64(int64(uint64(nh)>>(uint(h)%64)))
	ee = ed + base.I32_wrap_i64(int64(uint64(ni)>>(uint(h)%64)))
	ef = ee + base.I32_wrap_i64(int64(uint64(nj)>>(uint(h)%64)))
	hS = ef + base.I32_wrap_i64(int64(uint64(nk)>>(uint(h)%64)))
	wH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	nl = base.I64_extend_i32_u(hS) + wH*wI
	nm = wF*wG + nl&l
	nn = wD*wE + nm&l
	no = wB*wC + nn&l
	np = wz*wA + no&l
	nq = wx*wy + np&l
	*(*uint32)(unsafe.Add(a, uint32(n)+36)) = uint32(nq)
	wJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	wL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	wN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	wP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	hT = base.B2i32(uint32(ea) < uint32(hR)) + base.B2i32(uint32(eb) < uint32(ea)) + base.B2i32(uint32(ec) < uint32(eb)) + base.B2i32(uint32(ed) < uint32(ec)) + base.B2i32(uint32(ee) < uint32(ed)) + base.B2i32(uint32(ef) < uint32(ee)) + base.B2i32(uint32(hS) < uint32(ef))
	eg = hT + base.I32_wrap_i64(int64(uint64(nl)>>(uint(h)%64)))
	eh = eg + base.I32_wrap_i64(int64(uint64(nm)>>(uint(h)%64)))
	ei = eh + base.I32_wrap_i64(int64(uint64(nn)>>(uint(h)%64)))
	ej = ei + base.I32_wrap_i64(int64(uint64(no)>>(uint(h)%64)))
	ek = ej + base.I32_wrap_i64(int64(uint64(np)>>(uint(h)%64)))
	hU = ek + base.I32_wrap_i64(int64(uint64(nq)>>(uint(h)%64)))
	wR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	nr = base.I64_extend_i32_u(hU) + wR*wS
	ns = wP*wQ + nr&l
	nt = wN*wO + ns&l
	nu = wL*wM + nt&l
	nv = wJ*wK + nu&l
	*(*uint32)(unsafe.Add(a, uint32(n)+40)) = uint32(nv)
	wT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	wV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	wX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	hV = base.B2i32(uint32(eg) < uint32(hT)) + base.B2i32(uint32(eh) < uint32(eg)) + base.B2i32(uint32(ei) < uint32(eh)) + base.B2i32(uint32(ej) < uint32(ei)) + base.B2i32(uint32(ek) < uint32(ej)) + base.B2i32(uint32(hU) < uint32(ek))
	el = hV + base.I32_wrap_i64(int64(uint64(nr)>>(uint(h)%64)))
	em = el + base.I32_wrap_i64(int64(uint64(ns)>>(uint(h)%64)))
	en = em + base.I32_wrap_i64(int64(uint64(nt)>>(uint(h)%64)))
	eo = en + base.I32_wrap_i64(int64(uint64(nu)>>(uint(h)%64)))
	hW = eo + base.I32_wrap_i64(int64(uint64(nv)>>(uint(h)%64)))
	wZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	w0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	nw = base.I64_extend_i32_u(hW) + wZ*w0
	nx = wX*wY + nw&l
	ny = wV*wW + nx&l
	nz = wT*wU + ny&l
	*(*uint32)(unsafe.Add(a, uint32(n)+44)) = uint32(nz)
	w1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	w2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	w3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	w4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	hX = base.B2i32(uint32(el) < uint32(hV)) + base.B2i32(uint32(em) < uint32(el)) + base.B2i32(uint32(en) < uint32(em)) + base.B2i32(uint32(eo) < uint32(en)) + base.B2i32(uint32(hW) < uint32(eo))
	ep = hX + base.I32_wrap_i64(int64(uint64(nw)>>(uint(h)%64)))
	eq = ep + base.I32_wrap_i64(int64(uint64(nx)>>(uint(h)%64)))
	er = eq + base.I32_wrap_i64(int64(uint64(ny)>>(uint(h)%64)))
	hY = er + base.I32_wrap_i64(int64(uint64(nz)>>(uint(h)%64)))
	w5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	w6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	nA = base.I64_extend_i32_u(hY) + w5*w6
	nB = w3*w4 + nA&l
	nC = w1*w2 + nB&l
	*(*uint32)(unsafe.Add(a, uint32(n)+48)) = uint32(nC)
	w7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	w8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	hZ = base.B2i32(uint32(ep) < uint32(hX)) + base.B2i32(uint32(eq) < uint32(ep)) + base.B2i32(uint32(er) < uint32(eq)) + base.B2i32(uint32(hY) < uint32(er))
	es = hZ + base.I32_wrap_i64(int64(uint64(nA)>>(uint(h)%64)))
	et = es + base.I32_wrap_i64(int64(uint64(nB)>>(uint(h)%64)))
	h0 = et + base.I32_wrap_i64(int64(uint64(nC)>>(uint(h)%64)))
	w9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	xa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	nD = base.I64_extend_i32_u(h0) + w9*xa
	nE = w7*w8 + nD&l
	*(*uint32)(unsafe.Add(a, uint32(n)+52)) = uint32(nE)
	xb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	xc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	h1 = base.B2i32(uint32(es) < uint32(hZ)) + base.B2i32(uint32(et) < uint32(es)) + base.B2i32(uint32(h0) < uint32(et))
	eu = h1 + base.I32_wrap_i64(int64(uint64(nD)>>(uint(h)%64)))
	h2 = eu + base.I32_wrap_i64(int64(uint64(nE)>>(uint(h)%64)))
	nF = xb*xc + base.I64_extend_i32_u(h2)
	*(*uint32)(unsafe.Add(a, uint32(n)+56)) = uint32(nF)
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = base.I32_wrap_i64(int64(uint64(nF)>>(uint(h)%64))) + (base.B2i32(uint32(eu) < uint32(h1)) + base.B2i32(uint32(h2) < uint32(eu)))
	nG = 0
	h3 = 0
	if l3 <= h3 {
		goto I
	}
	if 4 <= uint32(l3) {
		goto J
	}
	ey = l6
	ez = l0
	eA = n
	eB = l3
	nM = nG
K:
	nN = nM
	T = h3
	h8 = eB
L:
	xl = int64(*(*uint32)(unsafe.Add(a, uint32(eA+T))))
	xm = int64(*(*uint32)(unsafe.Add(a, uint32(ez+T))))
	nO = xl + (nN + xm)
	*(*uint32)(unsafe.Add(a, uint32(ey+T))) = uint32(nO)
	fu = int64(uint64(nO) >> 32)
	aq = T + 4
	eC = h8 - 1
	if eC != 0 {
		nN = fu
		T = aq
		h8 = eC
		goto L
	}
	if uint32(eB) < 4 {
		fv = fu
		goto m
	}
	h9 = 0
	ia = h9
	nP = fu
	U = h9
M:
	ar = U + (ey + aq)
	as = U + (eA + aq)
	xn = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	at = U + (ez + aq)
	xo = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	nQ = xn + (nP + xo)
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(nQ)
	au = 4
	xp = int64(*(*uint32)(unsafe.Add(a, uint32(as+au))))
	xq = int64(*(*uint32)(unsafe.Add(a, uint32(at+au))))
	a1 = 32
	nR = xp + (xq + int64(uint64(nQ)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+au))) = uint32(nR)
	eD = 8
	xr = int64(*(*uint32)(unsafe.Add(a, uint32(as+eD))))
	xs = int64(*(*uint32)(unsafe.Add(a, uint32(at+eD))))
	nS = xr + (xs + int64(uint64(nR)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+eD))) = uint32(nS)
	eE = 12
	xt = int64(*(*uint32)(unsafe.Add(a, uint32(as+eE))))
	xu = int64(*(*uint32)(unsafe.Add(a, uint32(at+eE))))
	nT = xt + (xu + int64(uint64(nS)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+eE))) = uint32(nT)
	nU = int64(uint64(nT) >> (uint(a1) % 64))
	ib = ia + au
	if eC != ib {
		ia = ib
		nP = nU
		U = U + 16
		goto M
	}
	fv = nU
m:
	eF = base.I32_wrap_i64(fv)
N:
	if hc == 0 {
		ip = eF
		goto n
	}
	iW = eF
O:
	aM = l6 + l3<<2
	oa = 0
	iX = 0
	if l3 <= iX {
		goto P
	}
	if 4 <= uint32(l3) {
		goto Q
	}
	fc = aM
	fd = aM
	fe = l6
	ff = l3
	og = oa
R:
	oh = og
	aa = iX
	i2 = ff
S:
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(fe+aa))))
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(fd+aa))))
	oi = xV + (oh + xW)
	*(*uint32)(unsafe.Add(a, uint32(fc+aa))) = uint32(oi)
	fA = int64(uint64(oi) >> 32)
	aO = aa + 4
	fg = i2 - 1
	if fg != 0 {
		oh = fA
		aa = aO
		i2 = fg
		goto S
	}
	if uint32(ff) < 4 {
		fB = fA
		goto o
	}
	i3 = 0
	i4 = i3
	oj = fA
	ab = i3
T:
	aP = ab + (fc + aO)
	aQ = ab + (fe + aO)
	xX = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	aR = ab + (fd + aO)
	xY = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	ok = xX + (oj + xY)
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(ok)
	aS = 4
	xZ = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+aS))))
	x0 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+aS))))
	a5 = 32
	ol = xZ + (x0 + int64(uint64(ok)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+aS))) = uint32(ol)
	fh = 8
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fh))))
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fh))))
	om = x1 + (x2 + int64(uint64(ol)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fh))) = uint32(om)
	fi = 12
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fi))))
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fi))))
	on = x3 + (x4 + int64(uint64(om)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fi))) = uint32(on)
	oo = int64(uint64(on) >> (uint(a5) % 64))
	i5 = i4 + aS
	if fg != i5 {
		i4 = i5
		oj = oo
		ab = ab + 16
		goto T
	}
	fB = oo
o:
	i6 = base.I32_wrap_i64(fB)
U:
	i7 = i6 + iW
V:
	i8 = 2
	ac = l0 + r<<(uint(i8)%32)
	i9 = l3 << (uint(i8) % 32)
	ja = l6 + i9
	op = 0
	jb = 0
	if l3 <= jb {
		goto W
	}
	if 4 <= uint32(l3) {
		goto X
	}
	fm = ac
	fn = ac
	fo = ja
	fp = l3
	ov = op
Y:
	ow = ov
	ae = jb
	jg = fp
Z:
	yd = int64(*(*uint32)(unsafe.Add(a, uint32(fo+ae))))
	ye = int64(*(*uint32)(unsafe.Add(a, uint32(fn+ae))))
	ox = yd + (ow + ye)
	*(*uint32)(unsafe.Add(a, uint32(fm+ae))) = uint32(ox)
	fD = int64(uint64(ox) >> 32)
	aU = ae + 4
	fq = jg - 1
	if fq != 0 {
		ow = fD
		ae = aU
		jg = fq
		goto Z
	}
	if uint32(fp) < 4 {
		fE = fD
		goto p
	}
	jh = 0
	ji = jh
	oy = fD
	af = jh
aa:
	aV = af + (fm + aU)
	aW = af + (fo + aU)
	yf = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	aX = af + (fn + aU)
	yg = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	oz = yf + (oy + yg)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(oz)
	aY = 4
	yh = int64(*(*uint32)(unsafe.Add(a, uint32(aW+aY))))
	yi = int64(*(*uint32)(unsafe.Add(a, uint32(aX+aY))))
	a7 = 32
	oA = yh + (yi + int64(uint64(oz)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+aY))) = uint32(oA)
	fr = 8
	yj = int64(*(*uint32)(unsafe.Add(a, uint32(aW+fr))))
	yk = int64(*(*uint32)(unsafe.Add(a, uint32(aX+fr))))
	oB = yj + (yk + int64(uint64(oA)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+fr))) = uint32(oB)
	fs = 12
	yl = int64(*(*uint32)(unsafe.Add(a, uint32(aW+fs))))
	ym = int64(*(*uint32)(unsafe.Add(a, uint32(aX+fs))))
	oC = yl + (ym + int64(uint64(oB)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+fs))) = uint32(oC)
	oD = int64(uint64(oC) >> (uint(a7) % 64))
	jj = ji + aY
	if fq != jj {
		ji = jj
		oy = oD
		af = af + 16
		goto aa
	}
	fE = oD
p:
	jk = base.I32_wrap_i64(fE)
ab:
	jl = jk + i7
	if jl == 0 {
		goto c
	}
	jm = i9 + ac
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = jn + jl
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo
	if uint32(jn) <= uint32(jo) {
		goto c
	}
	jp = 2
	aZ = r<<(uint(jp)%32) + l3<<(uint(jp)%32) + l0 + 4
ac:
	oV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jq = oV + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jq
	if jq == 0 {
		aZ = aZ + 4
		goto ac
	}
c:
	goto i
x:
	bV = l3 + l4
	bW = l3 + l5
	if bW <= bV {
		goto ad
	}
	ag = bV
	w = l2
	s = bW
	bX = l1
ae:
	if ag <= 0 {
		goto af
	}
	f5 = l0 + s<<2
	oH = *(*int32)(unsafe.Add(a, uint32(bX)))
	oI = Fn14322(m, l0, w, s, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5))) = oI
	if ag == 1 {
		goto a
	}
	x = ag
	Q = 0
ag:
	ah = Q + f5
	bY = 4
	bZ = l0 + Q
	ai = Q + bX
	oJ = *(*int32)(unsafe.Add(a, uint32(ai+bY)))
	oK = Fn14321(m, bZ+bY, w, s, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+bY))) = oK
	if x == 2 {
		goto a
	}
	b0 = 8
	oL = *(*int32)(unsafe.Add(a, uint32(ai+b0)))
	oM = Fn14321(m, bZ+b0, w, s, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+b0))) = oM
	if uint32(x) < 4 {
		goto a
	}
	b1 = 12
	oN = *(*int32)(unsafe.Add(a, uint32(ai+b1)))
	oO = Fn14321(m, bZ+b1, w, s, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+b1))) = oO
	if x == 4 {
		goto a
	}
	b2 = 16
	f6 = Q + b2
	oP = *(*int32)(unsafe.Add(a, uint32(ai+b2)))
	oQ = Fn14321(m, f6+l0, w, s, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+b2))) = oQ
	if 5 < uint32(x) {
		x = x - 4
		Q = f6
		goto ag
	}
a:
	f7 = l4 + l5
	if 0 <= f7 {
		goto c
	}
	f8 = 0
	f9 = f8 - f7<<2
	if f9 == f8 {
		goto c
	}
	ga = 2
	base.MemoryFill(m, l0+l3<<3+l4<<(uint(ga)%32)+l5<<(uint(ga)%32), int32(0), f9)
	goto i
ad:
	ag = bW
	w = l1
	s = bV
	bX = l2
	goto ae
af:
	oG = Fn14322(m, l0, w, s, 0)
	a = m.M
	goto a
n:
	aC = l6 + l3<<2
	eU = 0
	if l3 <= eU {
		goto ah
	}
	if 4 <= uint32(l3) {
		goto ai
	}
	aF = aC
	aG = l6
	aH = aC
	Y = l3
	aI = eU
aj:
	if Y&1 != 0 {
		goto ak
	}
	iH = aF
	iI = aG
	iJ = aH
	e4 = aI
	iK = Y
al:
	if Y == 1 {
		e8 = e4
		goto q
	}
	aJ = iH
	aK = iI
	aL = iJ
	e5 = e4
	iL = iK
am:
	iM = *(*int32)(unsafe.Add(a, uint32(aK)))
	iN = iM - e5
	iO = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iN - iO
	e6 = 4
	iP = *(*int32)(unsafe.Add(a, uint32(aK+e6)))
	iQ = base.B2i32(uint32(iN) < uint32(iO)) + base.B2i32(uint32(iM) < uint32(e5))
	iR = iP - iQ
	iS = *(*int32)(unsafe.Add(a, uint32(aL+e6)))
	*(*int32)(unsafe.Add(a, uint32(aJ+e6))) = iR - iS
	iT = base.B2i32(uint32(iR) < uint32(iS)) + base.B2i32(uint32(iP) < uint32(iQ))
	e7 = 8
	iU = iL - 2
	if iU != 0 {
		aJ = aJ + e7
		aK = aK + e7
		aL = aL + e7
		e5 = iT
		iL = iU
		goto am
	}
	e8 = iT
q:
	iV = e8
an:
	i7 = ip - iV
	goto V
r:
	av = 0
	Fn14410(m, l0, l1, l2, r, av, av, eH)
	a = m.M
	eI = l0 + l3<<2
	Fn14410(m, eI, b, c, r, l4, l5, eH)
	a = m.M
	nV = 0
	if l3 <= av {
		goto ao
	}
	if 4 <= uint32(l3) {
		goto ap
	}
	eM = l6
	eN = l0
	eO = eI
	eP = l3
	n1 = nV
aq:
	n2 = n1
	W = av
	il = eP
ar:
	xD = int64(*(*uint32)(unsafe.Add(a, uint32(eO+W))))
	xE = int64(*(*uint32)(unsafe.Add(a, uint32(eN+W))))
	n3 = xD + (n2 + xE)
	*(*uint32)(unsafe.Add(a, uint32(eM+W))) = uint32(n3)
	fx = int64(uint64(n3) >> 32)
	ax = W + 4
	eQ = il - 1
	if eQ != 0 {
		n2 = fx
		W = ax
		il = eQ
		goto ar
	}
	if uint32(eP) < 4 {
		fy = fx
		goto s
	}
	im = 0
	in = im
	n4 = fx
	X = im
as:
	ay = X + (eM + ax)
	az = X + (eO + ax)
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	aA = X + (eN + ax)
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	n5 = xF + (n4 + xG)
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(n5)
	aB = 4
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(az+aB))))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(aA+aB))))
	a3 = 32
	n6 = xH + (xI + int64(uint64(n5)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ay+aB))) = uint32(n6)
	eR = 8
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(az+eR))))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eR))))
	n7 = xJ + (xK + int64(uint64(n6)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ay+eR))) = uint32(n7)
	eS = 12
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(az+eS))))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eS))))
	n8 = xL + (xM + int64(uint64(n7)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ay+eS))) = uint32(n8)
	n9 = int64(uint64(n8) >> (uint(a3) % 64))
	io = in + aB
	if eQ != io {
		in = io
		n4 = n9
		X = X + 16
		goto as
	}
	fy = n9
s:
	eT = base.I32_wrap_i64(fy)
at:
	if ig != 0 {
		iW = eT
		goto O
	}
	ip = eT
	goto n
t:
	eG = l3 << 2
	if eG != 0 {
		goto au
	}
av:
	eH = l6 + l3<<3
	ig = R
	goto r
l:
	ic = 2
	id = 0
	ie = l6 + l3<<3
	Fn14410(m, l6+l3<<(uint(ic)%32), l6, l6+r<<(uint(ic)%32), r, id, id, ie)
	a = m.M
	eH = ie
	ig = z
	goto r
D:
	if l3&2147483646 != 16 {
		goto t
	}
	if a8 != 0 {
		goto t
	}
	u = l6 + l3<<2
	v = 0
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(u))) = v
	hc = R
	goto H
G:
	Fn14409(m, l6, l1, b, p, t)
	a = m.M
	Fn14409(m, l6+y, c, l2, q, l5)
	a = m.M
	z = R
	goto b
F:
	Fn14409(m, l6, l1, b, p, t)
	a = m.M
	gL = 0
	Fn14409(m, l6+y, l2, c, q, gL-l5)
	a = m.M
	z = gL
	goto b
E:
	Fn14409(m, l6, b, l1, p, l4)
	a = m.M
	Fn14409(m, l6+y, c, l2, q, l5)
	a = m.M
	z = 0
	goto b
C:
	Fn14409(m, l6, b, l1, p, l4)
	a = m.M
	Fn14409(m, l6+y, l2, c, q, 0-l5)
	a = m.M
	z = R
	goto b
j:
	if t <= 0 {
		goto u
	}
	gf = 2
	b4 = t<<(uint(gf)%32) + p<<(uint(gf)%32) + l1 - 4
	gg = t + 1
aw:
	oS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if oS == 0 {
		goto ax
	}
	al = 1
	goto d
z:
	ge = gd + 1
	if ge != 0 {
		b3 = b3 - 4
		gd = ge
		goto y
	}
	goto j
u:
	aj = 0
	if p == aj {
		ak = aj
		goto f
	}
	gi = (p - 1) << 2
	gj = *(*int32)(unsafe.Add(a, uint32(l1+gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(b+gi)))
	if gj != gk {
		goto ay
	}
	if p < 2 {
		ak = aj
		goto f
	}
	gm = p<<2 - 8
	b5 = l1 + gm
	b6 = b + gm
	gn = p - 1
az:
	gp = *(*int32)(unsafe.Add(a, uint32(b5)))
	gq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gp == gq {
		goto aA
	}
	if uint32(gq) < uint32(gp) {
		goto aB
	}
	gt = -1
aC:
	ak = gt
f:
	al = ak
	goto d
ax:
	gh = gg - 1
	if 2 <= gh {
		b4 = b4 - 4
		gg = gh
		goto aw
	}
	goto u
ay:
	if uint32(gk) < uint32(gj) {
		goto aD
	}
	gl = -1
aE:
	al = gl
	goto d
aD:
	gl = 1
	goto aE
aA:
	gr = 4
	gs = gn - 1
	if 0 < gs {
		b5 = b5 - gr
		b6 = b6 - gr
		gn = gs
		goto az
	}
	ak = aj
	goto f
aB:
	gt = 1
	goto aC
k:
	if l5 <= 0 {
		goto v
	}
	gx = 2
	b8 = l5<<(uint(gx)%32) + q<<(uint(gx)%32) + c - 4
	gy = l5 + 1
aF:
	oU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if oU == 0 {
		goto aG
	}
	ao = 1
	goto e
B:
	gw = gv + 1
	if gw != 0 {
		b7 = b7 - 4
		gv = gw
		goto A
	}
	goto k
v:
	am = 0
	if q == am {
		an = am
		goto g
	}
	gA = (q - 1) << 2
	gB = *(*int32)(unsafe.Add(a, uint32(c+gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(l2+gA)))
	if gB != gC {
		goto aH
	}
	if q < 2 {
		an = am
		goto g
	}
	gE = q<<2 - 8
	b9 = c + gE
	ca = l2 + gE
	gF = q - 1
aI:
	gG = *(*int32)(unsafe.Add(a, uint32(b9)))
	gH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gG == gH {
		goto aJ
	}
	if uint32(gH) < uint32(gG) {
		goto aK
	}
	gK = -1
aL:
	an = gK
g:
	ao = an
	goto e
aG:
	gz = gy - 1
	if 2 <= gz {
		b8 = b8 - 4
		gy = gz
		goto aF
	}
	goto v
aH:
	if uint32(gC) < uint32(gB) {
		goto aM
	}
	gD = -1
aN:
	ao = gD
	goto e
aM:
	gD = 1
	goto aN
aJ:
	gI = 4
	gJ = gF - 1
	if 0 < gJ {
		b9 = b9 - gI
		ca = ca - gI
		gF = gJ
		goto aI
	}
	an = am
	goto g
aK:
	gK = 1
	goto aL
I:
	eF = 0
	goto N
J:
	A = l6
	B = l0
	C = n
	h4 = l3
	nH = nG
aO:
	xd = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	xe = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	nI = xd + (nH + xe)
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(nI)
	S = 4
	xf = int64(*(*uint32)(unsafe.Add(a, uint32(C+S))))
	xg = int64(*(*uint32)(unsafe.Add(a, uint32(B+S))))
	a0 = 32
	nJ = xf + xg + int64(uint64(nI)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(A+S))) = uint32(nJ)
	ev = 8
	xh = int64(*(*uint32)(unsafe.Add(a, uint32(C+ev))))
	xi = int64(*(*uint32)(unsafe.Add(a, uint32(B+ev))))
	nK = xh + xi + int64(uint64(nJ)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(A+ev))) = uint32(nK)
	ew = 12
	xj = int64(*(*uint32)(unsafe.Add(a, uint32(C+ew))))
	xk = int64(*(*uint32)(unsafe.Add(a, uint32(B+ew))))
	nL = xj + xk + int64(uint64(nK)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(A+ew))) = uint32(nL)
	ft = int64(uint64(nL) >> (uint(a0) % 64))
	ex = 16
	h5 = A + ex
	h6 = C + ex
	h7 = B + ex
	ap = h4 - S
	if uint32(S) <= uint32(ap) {
		A = h5
		B = h7
		C = h6
		h4 = ap
		nH = ft
		goto aO
	}
	if ap == 0 {
		fv = ft
		goto m
	}
	ey = h5
	ez = h7
	eA = h6
	eB = ap
	nM = ft
	goto K
au:
	base.MemoryFill(m, l6+eG, int32(0), eG)
	goto av
ao:
	eT = 0
	goto at
ap:
	D = l6
	E = l0
	F = eI
	ih = l3
	nW = nV
aP:
	xv = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	xw = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	nX = xv + (nW + xw)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(nX)
	V = 4
	xx = int64(*(*uint32)(unsafe.Add(a, uint32(F+V))))
	xy = int64(*(*uint32)(unsafe.Add(a, uint32(E+V))))
	a2 = 32
	nY = xx + xy + int64(uint64(nX)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+V))) = uint32(nY)
	eJ = 8
	xz = int64(*(*uint32)(unsafe.Add(a, uint32(F+eJ))))
	xA = int64(*(*uint32)(unsafe.Add(a, uint32(E+eJ))))
	nZ = xz + xA + int64(uint64(nY)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+eJ))) = uint32(nZ)
	eK = 12
	xB = int64(*(*uint32)(unsafe.Add(a, uint32(F+eK))))
	xC = int64(*(*uint32)(unsafe.Add(a, uint32(E+eK))))
	n0 = xB + xC + int64(uint64(nZ)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+eK))) = uint32(n0)
	fw = int64(uint64(n0) >> (uint(a2) % 64))
	eL = 16
	ii = D + eL
	ij = F + eL
	ik = E + eL
	aw = ih - V
	if uint32(V) <= uint32(aw) {
		D = ii
		E = ik
		F = ij
		ih = aw
		nW = fw
		goto aP
	}
	if aw == 0 {
		fy = fw
		goto s
	}
	eM = ii
	eN = ik
	eO = ij
	eP = aw
	n1 = fw
	goto aq
ah:
	iV = 0
	goto an
ai:
	G = aC
	H = l6
	I = aC
	iq = l3
	eV = eU
aQ:
	ir = *(*int32)(unsafe.Add(a, uint32(H)))
	is = ir - eV
	it = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G))) = is - it
	if uint32(ir) < uint32(eV) {
		goto aR
	}
	iu = 0
aS:
	aD = 4
	iv = *(*int32)(unsafe.Add(a, uint32(H+aD)))
	eW = iu - base.B2i32(uint32(is) < uint32(it)) + iv
	iw = *(*int32)(unsafe.Add(a, uint32(I+aD)))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = eW - iw
	eX = 8
	ix = *(*int32)(unsafe.Add(a, uint32(H+eX)))
	eY = ix - base.B2i32(uint32(eW) < uint32(iw)) - base.B2i32(uint32(iv) < uint32(eW))
	iy = *(*int32)(unsafe.Add(a, uint32(I+eX)))
	*(*int32)(unsafe.Add(a, uint32(G+eX))) = eY - iy
	eZ = 12
	iz = *(*int32)(unsafe.Add(a, uint32(H+eZ)))
	e0 = iz - base.B2i32(uint32(eY) < uint32(iy)) - base.B2i32(uint32(ix) < uint32(eY))
	iA = *(*int32)(unsafe.Add(a, uint32(I+eZ)))
	*(*int32)(unsafe.Add(a, uint32(G+eZ))) = e0 - iA
	e1 = base.B2i32(uint32(e0) < uint32(iA)) + base.B2i32(uint32(iz) < uint32(e0))
	e2 = 16
	iB = G + e2
	iC = I + e2
	iD = H + e2
	aE = iq - aD
	if uint32(aD) <= uint32(aE) {
		G = iB
		H = iD
		I = iC
		iq = aE
		eV = e1
		goto aQ
	}
	if aE == 0 {
		e8 = e1
		goto q
	}
	aF = iB
	aG = iD
	aH = iC
	Y = aE
	aI = e1
	goto aj
aR:
	iu = -1
	goto aS
ak:
	iE = *(*int32)(unsafe.Add(a, uint32(aG)))
	iF = iE - aI
	iG = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iF - iG
	e3 = 4
	iH = aF + e3
	iI = aG + e3
	iJ = aH + e3
	e4 = base.B2i32(uint32(iF) < uint32(iG)) + base.B2i32(uint32(iE) < uint32(aI))
	iK = Y - 1
	goto al
P:
	i6 = 0
	goto U
Q:
	J = aM
	K = aM
	L = l6
	iY = l3
	ob = oa
aT:
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	oc = xN + (ob + xO)
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(oc)
	Z = 4
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(L+Z))))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(K+Z))))
	a4 = 32
	od = xP + xQ + int64(uint64(oc)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+Z))) = uint32(od)
	e9 = 8
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(L+e9))))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(K+e9))))
	oe = xR + xS + int64(uint64(od)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+e9))) = uint32(oe)
	fa = 12
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(L+fa))))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(K+fa))))
	of = xT + xU + int64(uint64(oe)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+fa))) = uint32(of)
	fz = int64(uint64(of) >> (uint(a4) % 64))
	fb = 16
	iZ = J + fb
	i0 = L + fb
	i1 = K + fb
	aN = iY - Z
	if uint32(Z) <= uint32(aN) {
		J = iZ
		K = i1
		L = i0
		iY = aN
		ob = fz
		goto aT
	}
	if aN == 0 {
		fB = fz
		goto o
	}
	fc = iZ
	fd = i1
	fe = i0
	ff = aN
	og = fz
	goto R
W:
	jk = 0
	goto ab
X:
	N = ac
	O = ac
	P = ja
	jc = l3
	oq = op
aU:
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	x6 = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	or = x5 + (oq + x6)
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(or)
	ad = 4
	x7 = int64(*(*uint32)(unsafe.Add(a, uint32(P+ad))))
	x8 = int64(*(*uint32)(unsafe.Add(a, uint32(O+ad))))
	a6 = 32
	os = x7 + x8 + int64(uint64(or)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+ad))) = uint32(os)
	fj = 8
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(P+fj))))
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(O+fj))))
	ot = x9 + ya + int64(uint64(os)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+fj))) = uint32(ot)
	fk = 12
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(P+fk))))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(O+fk))))
	ou = yb + yc + int64(uint64(ot)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+fk))) = uint32(ou)
	fC = int64(uint64(ou) >> (uint(a6) % 64))
	fl = 16
	jd = N + fl
	je = P + fl
	jf = O + fl
	aT = jc - ad
	if uint32(ad) <= uint32(aT) {
		N = jd
		O = jf
		P = je
		jc = aT
		oq = fC
		goto aU
	}
	if aT == 0 {
		fE = fC
		goto p
	}
	fm = jd
	fn = jf
	fo = je
	fp = aT
	ov = fC
	goto Y
}
func Fn14988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn14989(m, l0, h, aC, I, J)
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
	O = Fn14989(m, l0, h, b+32, d+12, d+8)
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
	Fn15841(m, q, 8988253, 472)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	r = Fn15838(m, k, 8988253, 475)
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
	X = Fn15046(m, e, l, W, 48, g+12)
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
	ab = Fn15046(m, e, t, u, aa, g+8)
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
	a2 = Fn14989(m, l0, h, a1, I, J)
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
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8988253, 429, 8787027)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 32, 786691, B, B)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		c = -1
		goto b
	}
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8988253, 433, 8787027)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 32, 786691, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = -1
	goto b
j:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8988253, 437, 8787027)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 32, 786691, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = -1
	goto b
k:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8988253, 441, 8787027)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 32, 786691, G, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = -1
	goto b
l:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8988253, 445, 8787027)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 32, 786691, H, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = -1
	goto b
m:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8988253, 163, 8458887)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 32, 786691, N, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = -1
	goto b
n:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8988253, 457, 8787027)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 32, 786691, Q, Q)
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
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8988253, 467, 8787027)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 32, 102, T, T)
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
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8988253, 477, 8787027)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 32, 786688, U, U)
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
func Fn16932(m *base.Module, l0 int32) int32 {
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
	b = Fn16112(m, i)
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
	aE = Fn16461(m, aD)
	a = m.M
	B = aE
x:
	if B <= 0 {
		goto y
	}
	aF = Fn16111(m, i)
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
	aK = Fn16902(m, b, aI, aJ)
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
	aN = Fn16462(m, aM, C)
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
	d = Fn16117(m, Q, aV, aW)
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
	S = Fn16085(m, aY, aZ)
	a = m.M
	if S != 0 {
		u = S
		goto j
	}
	T = 8
	U = Fn14088(m, d+T, j+T)
	a = m.M
	if U != 0 {
		u = U
		goto j
	}
	V = 24
	W = Fn14088(m, d+V, j+V)
	a = m.M
	if W != 0 {
		u = W
		goto j
	}
	X = 40
	a0 = Fn14027(m, d+X, j+X)
	a = m.M
	u = a0
j:
	if u != 0 {
		goto G
	}
	a2 = Fn16115(m, b, d, c+28, c+24, c+20, c+16, c+12)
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
	Fn16095(m, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn16108(m, k)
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
	bh = Fn16934(m, l0)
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
	bo = Fn16934(m, l0)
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
	Fn16095(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn16108(m, b)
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
	Fn16095(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn16108(m, b)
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
	Fn16108(m, b)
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
	aP = Fn16077(m, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn16069(m, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn15505(m, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = aT
	goto F
G:
	Fn16095(m, d)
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
	a6 = Fn16116(m, a4, a5)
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
func Fn17205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Z, b, H, aa, ab, ac, v, g, w, x, I, J, ad, ae, af int32
	var ag, K, y, z, h, L, N, ah, O, ai, aj, A, ak, al, am, B int32
	var C, P, an, ao, ap, k, Q, R, S, i, d, aq, c, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, T, aH, D int32
	var j, U, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, bn, bo, W int32
	var bp, bq, X, Y, br, e, n, o, p, q, r, s, t, f, bs, bt int64
	var E, F, G int64
	u = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	aa = H & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(aa)
	if H&48 != 16 {
		goto b
	}
	W = u
c:
	m.G0 = b + 80
	return W
b:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+131))
	*(*int64)(unsafe.Add(a, uint32(b)+39)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+139)))
	ac = ab | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ac)
	if l3 != 0 {
		goto d
	}
	S = 0
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(l3) << (uint(Y) % 64)
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br << (uint(Y) % 64)
	i = l0 + 152
	d = l0 + 92
	aq = m.G0
	c = aq - 16
	m.G0 = c
	if d&7 != 0 {
		goto f
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	E = bs
	F = bt
g:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E<<63 | int64(uint64(F)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = (0-F&G)&-2233785415175766016 ^ int64(uint64(E)>>(uint(G)%64))
	Fn17176(m, i, c)
	a = m.M
	m.G0 = c + 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto h
	}
i:
	D = l3 & -16
	if D != 0 {
		goto j
	}
k:
	j = l3 & 15
	if j != 0 {
		goto l
	}
m:
	l = 16
	Fn17209(m, i, b, b+l, l)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aK = aI ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+141)))
	aN = aL ^ aM
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+142)))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+146)))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+147)))
	a5 = a3 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	a8 = a6 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+149)))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	be = bc ^ bd
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	bj = bi & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = Fn15065(m, bk, l0+108, b+32, b, l)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = S | base.B2i32(bl == 0) ^ 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	bo = V<<2 | bn&235 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(bo)
	W = V
	goto c
d:
	v = l1
	g = l3
	w = u
	x = l2
	I = u
n:
	J = 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn15065(m, ad, b - -64, b+60, b+32, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 1
	if 2 <= uint32(g) {
		goto o
	}
	C = 0
p:
	P = C + w
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b - -64 + C))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+P))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(l2+P))) = uint8(ap)
q:
	k = 16
	Q = I | base.B2i32(ae == 0)
	R = w + k
	if uint32(R) < uint32(l3) {
		v = v + k
		g = g - k
		w = R
		x = x + k
		I = Q
		goto n
	}
	S = base.B2i32(Q != 0)
	goto e
a:
	return 0
o:
	K = 1
	if uint32(g) <= uint32(K) {
		goto r
	}
	y = g
s:
	if 16 <= uint32(y) {
		goto t
	}
	z = y
u:
	h = 0
v:
	L = h + x
	N = b - -64 + h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = h + v
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aj)
	A = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N+A))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O+A))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(L+A))) = uint8(am)
	B = h + 2
	if z&30 != B {
		h = B
		goto v
	}
	if z&1 == 0 {
		goto q
	}
	C = B
	goto p
r:
	y = K
	goto s
t:
	z = 16
	goto u
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aG)
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	E = e<<(uint(n)%64) | e&o<<(uint(p)%64) | (e&q<<(uint(r)%64) | e&s<<(uint(t)%64)) | (int64(uint64(e)>>(uint(t)%64))&s | int64(uint64(e)>>(uint(r)%64))&q | (int64(uint64(e)>>(uint(p)%64))&o | int64(uint64(e)>>(uint(n)%64))))
	F = f<<(uint(n)%64) | f&o<<(uint(p)%64) | (f&q<<(uint(r)%64) | f&s<<(uint(t)%64)) | (int64(uint64(f)>>(uint(t)%64))&s | int64(uint64(f)>>(uint(r)%64))&q | (int64(uint64(f)>>(uint(p)%64))&o | int64(uint64(f)>>(uint(n)%64))))
	goto g
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn17209(m, i, b, T, (aH+15)&-16)
	a = m.M
	goto i
j:
	Fn17209(m, i, b, l2, D)
	a = m.M
	goto k
l:
	U = 16 - j
	if U != 0 {
		goto w
	}
x:
	if j != 0 {
		goto y
	}
z:
	Fn17209(m, i, b, b - -64, 16)
	a = m.M
	goto m
w:
	base.MemoryFill(m, b - -64 | j, int32(0), U)
	goto x
y:
	base.MemoryCopy(m, b - -64, l2+D, j)
	goto z
}
func Fn18548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, Y, B, H, d, c, j, q, k, l, n, o, r, s, t, u int32
	var Z, aa, ab, ac, ad, I, J, ae, D, K, L, af, E, A, ag, ah int32
	var ai, v, b, w, x, y, z, f, g, h, i, N, O, P, aj, ak int32
	var al, F, am, Q, an, R, ao, ap, G, S, aq, ar, as, at, T, au int32
	var C, av, aw, ax, ay, az, aA, aB, aC, U, V, aD, aE, W, X, aF int32
	var aG, p int32
	e = 0
	Y = m.G0
	B = Y - 16
	m.G0 = B
	if l0 == e {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto e
	}
	d = l1
	c = H
	j = e
	q = e
	k = e
	l = e
	n = e
	o = e
	r = e
	s = e
	t = e
	u = e
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch Z - 100 {
	case 0:
		goto n
	default:
		v = j
		b = q
		w = k
		x = l
		y = n
		z = o
		f = r
		g = s
		h = t
		i = u
	case 5:
		goto o
	case 9:
		goto p
	case 15:
		goto q
	}
c:
	N = d + 20
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		d = N
		c = O
		j = v
		q = b
		k = w
		l = x
		n = y
		o = z
		r = f
		s = g
		t = h
		u = i
		goto m
	}
	if i != 0 {
		goto r
	}
s:
	if h != 0 {
		goto t
	}
u:
	if b == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if au == 4 {
		goto v
	}
	az = Fn15909(m, b, T)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
d:
	p = 0
b:
	m.G0 = B + 16
	return p
e:
	p = 1
	goto b
g:
	v = j
	b = q
	w = k
	x = l
	y = n
	z = o
	f = r
	g = s
	h = t
	i = u
	goto c
h:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8966589, A, 8613295)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	Fn14961(m, 57, 252, 8908320, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ad - 97 {
	case 0:
		goto w
	default:
		v = j
		b = q
		w = k
		x = l
		y = n
		z = o
		f = r
		g = s
		h = t
		i = u
		goto c
	case 8:
		goto x
	}
p:
	ac = Fn27948(m, 8867296, c+1)
	a = m.M
	if ac != 0 {
		goto g
	}
	if k == 0 {
		v = j
		b = d
		w = d
		x = l
		y = n
		z = o
		f = r
		g = s
		h = t
		i = u
		goto c
	}
	A = 232
	goto h
o:
	ab = Fn27948(m, 8639589, c+1)
	a = m.M
	if ab != 0 {
		goto g
	}
	if l == 0 {
		v = j
		b = q
		w = k
		x = d
		y = n
		z = o
		f = d
		g = s
		h = t
		i = u
		goto c
	}
	A = 221
	goto h
n:
	aa = Fn27948(m, 8445567, c+1)
	a = m.M
	if aa != 0 {
		goto g
	}
	if j == 0 {
		v = d
		b = q
		w = k
		x = l
		y = n
		z = o
		f = r
		g = s
		h = d
		i = u
		goto c
	}
	A = 197
	goto h
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if K != 122 {
		goto y
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if L != 101 {
		goto z
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = af
i:
	if E != 0 {
		goto g
	}
	if n == 0 {
		v = j
		b = q
		w = k
		x = l
		y = d
		z = o
		f = r
		g = s
		h = t
		i = d
		goto c
	}
	A = 258
	goto h
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if I != 108 {
		goto A
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if J != 116 {
		goto B
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = ae
j:
	if D != 0 {
		goto g
	}
	if o == 0 {
		v = j
		b = q
		w = k
		x = l
		y = n
		z = d
		f = r
		g = d
		h = t
		i = u
		goto c
	}
	A = 247
	goto h
A:
	D = 108 - I
	goto j
B:
	D = 116 - J
	goto j
y:
	E = 122 - K
	goto i
z:
	E = 101 - L
	goto i
a:
	return 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj == 1 {
		goto C
	}
	R = -1
D:
	ao = Fn15914(m, i, R)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto d
	}
	goto s
C:
	if P == 0 {
		goto E
	}
	Q = Fn15111(m, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q <= 0 {
		goto d
	}
	R = Q
	goto D
E:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8984167, 203, 8772838)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 129, F, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = F
	goto b
t:
	G = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S == G {
		p = G
		goto b
	}
	aq = Fn15109(m, S)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15927(m, h, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		p = G
		goto b
	}
	goto u
f:
	if g == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
k:
	if f == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		goto H
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	goto e
I:
	aB = Fn15927(m, b, 9119567)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		p = C
		goto b
	}
	goto f
v:
	C = 0
	switch T {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
	default:
		p = C
		goto b
	}
	ax = Fn15927(m, b, 9008864)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	p = C
	goto b
J:
	av = Fn15927(m, b, 9008762)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto f
	}
	p = C
	goto b
K:
	aD = Fn15929(m, g, U, V)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto d
	}
	goto k
F:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V != 0 {
		goto K
	}
	goto G
L:
	aF = Fn15929(m, f, W, X)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto e
	}
	goto d
H:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if X != 0 {
		goto L
	}
	goto l
	goto l
}
func Fn18786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	eg = Fn18771(m, l0, bl)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		bm = r
		goto i
	}
	ei = Fn15687(m, l0+8, dg, bl)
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
	es = Fn18771(m, l0, j+12)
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
	bp = Fn14312(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if bp == 0 {
		bu = h
		goto k
	}
	g = Fn14340(m)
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
	i = Fn14340(m)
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
	eF = Fn14330(m, g, eD, i, eE, bp)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14337(m, i)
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
	Fn14339(m, bu)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14316(m, bp)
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
	em = Fn18771(m, l0, t)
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
	dD = Fn18771(m, l0, x)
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
	d2 = Fn15710(m, l, c, 0, n)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		e = f
		goto b
	}
	E = Fn14312(m, l)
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
	d6 = Fn15161(m, d5, E, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 1 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	d9 = Fn15161(m, d8, E, 0)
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
	Fn14959(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn14960(m, 8984517, c9, 8792644)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	db = 0
	Fn14961(m, 10, da, db, db)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	dc = 0
L:
	Fn14316(m, E)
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
	dF = Fn15710(m, l, c, 0, x)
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
	d0 = Fn15703(m, l, c, p, p, aY, bk, n, 0)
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
	dR = Fn15706(m, l, c, z, ah, aD, n, 0)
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
	eo = Fn14358(m, G, 23344248)
	a = m.M
	if eo < 0 {
		goto cN
	}
	ep = Fn14358(m, G, dj)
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
func Fn18804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn14312(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c == 0 {
		Q = g
		goto e
	}
	Fn14317(m, c)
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
	aY = Fn27948(m, 8772979, T)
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
	aZ = Fn14741(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn15909(m, r, aZ)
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
	Fn15841(m, cg, 8975940, 757)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn15841(m, ci, 8975940, 758)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if c != 0 {
		goto D
	}
h:
	Fn14316(m, c)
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
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8975940, 675, 8531027)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 57, 177, R, R)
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
	a3 = Fn27948(m, 8507795, X)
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
	a4 = Fn14794(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn15909(m, t, a4)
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
	a8 = Fn27948(m, 8850161, ab)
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
	a9 = Fn14801(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn15909(m, v, a9)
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
	bd = Fn27948(m, 8507695, af)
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
	be = Fn14795(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn15909(m, x, be)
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
	bi = Fn27948(m, 8397626, aj)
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
	bl = Fn27948(m, 8476223, ao)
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
	bp = Fn27948(m, 8445176, au)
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
	bs = Fn15927(m, h, 9186085)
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
	bj = Fn15909(m, z, am)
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
	bn = Fn15909(m, B, k)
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
	by = Fn27948(m, 8407714, aC)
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
	aG = Fn14824(m, e, aF, 4, bC, bD, c)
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
	bu = Fn27948(m, 8766830, ay)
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
	bw = Fn15909(m, F, int32(uint32(bv)>>12)&1)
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
	bq = Fn15927(m, h, 9171314)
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
	aI = 8534406
an:
	bO = Fn14801(m, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn15900(m, 0, l1, 8701568, bO)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		b = f
		goto b
	}
	bS = Fn15901(m, 0, l1, 8808665, aI)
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
	bZ = Fn14817(m, e, d+28, d+24, d+20)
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
	b2 = Fn15900(m, 0, l1, 9200373, b1)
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
	b5 = Fn15900(m, 0, l1, 9189278, b4)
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
	b8 = Fn15900(m, 0, l1, 9185623, b7)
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
	ca = Fn14748(m, e, 0, l1, c, d+12)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		b = f
		goto b
	}
	cc = Fn18815(m, l0, 0, l1, 1, d+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		b = f
		goto b
	}
	ce = Fn18816(m, l0, 0, l1)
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
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8975940, 741, 8531027)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 220, H, H)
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
	aI = 8534396
	goto an
ao:
	bU = Fn14816(m, e, d+28)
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
	bX = Fn15900(m, 0, l1, 8625299, bW)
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
func Fn18857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, V, c, N, O, e, b, g, h, i, j, k, l, n, u, v int32
	var w, x, y, z, A, W, X, Y, Z, aa, ab, ac, P, Q, ad, L int32
	var R, ae, S, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, I, aq int32
	var ar, as, B, C, D, E, F, G, H, f, o, p, q, r, s, t int32
	var T, U, at, au, av, aw, J int32
	var K int64
	d = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	if l0 == d {
		J = d
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	if l1 == N {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto e
	}
	e = l1
	b = O
	g = d
	h = d
	i = d
	j = d
	k = d
	l = d
	n = d
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch W - 98 {
	case 0:
		goto i
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
	case 11:
		goto j
	case 14:
		goto k
	case 17:
		goto l
	}
b:
	T = e + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		e = T
		b = U
		g = B
		h = C
		i = D
		j = E
		k = F
		l = G
		n = H
		u = f
		v = o
		w = p
		x = q
		y = r
		z = s
		A = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if f == 0 {
		goto e
	}
	at = Fn15927(m, f, 9355702)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if at != 0 {
		goto e
	}
	J = 0
f:
	m.G0 = c + 48
	return J
e:
	av = Fn18866(m, l0, c+8, l2, l3, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	J = av
	goto f
a:
	B = g
	C = h
	D = i
	E = j
	F = k
	G = l
	H = n
	f = u
	o = v
	p = w
	q = x
	r = y
	s = z
	t = A
	goto b
c:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	Fn14960(m, 8964398, I, 8614600)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	J = 0
	goto f
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af != 101 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ag != 99 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ah != 117 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai != 114 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aj != 105 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ak != 116 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if al != 121 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am != 45 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch an - 98 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch ac - 114 {
	case 0:
		goto o
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	case 3:
		goto p
	}
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y != 97 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch Z - 110 {
	case 0:
		goto q
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	case 10:
		goto r
	}
i:
	X = Fn27948(m, 8507876, b+1)
	a = m.M
	if X != 0 {
		goto a
	}
	if g == 0 {
		B = e
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = e
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 303
	goto c
r:
	ab = Fn27948(m, 8773032, b+3)
	a = m.M
	if ab != 0 {
		goto a
	}
	if i == 0 {
		B = g
		C = h
		D = e
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = e
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 333
	goto c
q:
	aa = Fn27948(m, 8445162, b+3)
	a = m.M
	if aa != 0 {
		goto a
	}
	if h == 0 {
		B = g
		C = e
		D = i
		E = j
		F = k
		G = l
		H = n
		f = e
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 322
	goto c
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R != 98 {
		goto s
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = ae
t:
	if S != 0 {
		goto a
	}
	if k == 0 {
		B = g
		C = h
		D = i
		E = j
		F = e
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = e
		s = z
		t = A
		goto b
	}
	I = 361
	goto c
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if P != 105 {
		goto u
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q != 118 {
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	L = ad
g:
	if L != 0 {
		goto a
	}
	if j == 0 {
		B = g
		C = h
		D = i
		E = e
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = e
		r = y
		s = z
		t = A
		goto b
	}
	I = 350
	goto c
u:
	L = 105 - P
	goto g
v:
	L = 118 - Q
	goto g
s:
	S = 98 - R
	goto t
n:
	ap = Fn27948(m, 8398961, b+10)
	a = m.M
	if ap != 0 {
		goto a
	}
	if n == 0 {
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = e
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = e
		goto b
	}
	I = 420
	goto c
m:
	ao = Fn27948(m, 8507876, b+10)
	a = m.M
	if ao != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = h
		D = i
		E = j
		F = k
		G = e
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = e
		t = A
		goto b
	}
	I = 409
	goto c
d:
	return 0
}
func Fn20261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn20308(m, l0, l2, 0)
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
	Fn20308(m, l0, l2, aC)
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
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	aT = Fn20078(m, b, aS, -1, g, g, e+12, g)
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
	aY = Fn19928(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn20308(m, l0, l2, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 25510880
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = Fn19911(m, a1)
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
	Fn20308(m, l0, l2, 8848706)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
n:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	Fn20007(m, b)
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
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[98]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[98]))))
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
	am = 25702500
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[98]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[98]))))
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	if y == ac {
		goto Z
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[98]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[98]))))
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
	Fn20308(m, l0, l2, 8418568)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto p
r:
	Fn20308(m, l0, l2, 8848706)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto p
e:
	aB = 0
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
func Fn20341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, G, p, H, h, q, r, I, i, s, f, J, K, t, L, b int32
	var N, O, j, P, Q, R, S, T, U, V, W, X, Y, Z, aa, u int32
	var v, w, x, ab, ac, y, ad, ae, af, g, ag, ah, ai, aj, ak, k int32
	var al, am, an, l, ao, ap, z, aq, A, c, n, o, ar int32
	var as, d, at, B, C, D, E, e, au int64
	_, _, _, _ = U, W, aa, am
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	if l1 == p {
		goto b
	}
	H = Fn27955(m, l1)
	a = m.M
	h = H & 1073741823
	if uint32(h) < 2 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(q != 92)&base.B2i32(q != 47) != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[100]))
	if r <= 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	i = I
	s = r
k:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+52))
	K = Fn27948(m, J, l1)
	a = m.M
	if K != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = L + 1
	n = f
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	if l4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23765288
	o = 0
g:
	ar = m.G0
	m.G0 = ar + 32
	return o
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	au = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	n = c
	goto f
h:
	o = A
	goto g
b:
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	if ab != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, _consts[104]))
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto c
	}
i:
	A = 7
	goto h
e:
	b = Fn19863(m, base.I64_extend_i32_u(h+59))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		A = 7
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	as = int64(*(*int32)(unsafe.Add(a, _consts[100])))
	j = Fn19865(m, O, as<<2+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	aa = 25702376
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(j+u<<2))) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, _consts[101])) = j
	v = 1
	*(*int32)(unsafe.Add(a, _consts[100])) = u + v
	w = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	at = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	x = h + v
	if x != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	n = b
	goto f
l:
	t = s - 1
	if t != 0 {
		i = i + 4
		s = t
		goto k
	}
	goto e
a:
	return 0
p:
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	if Q != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 7
	goto g
s:
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25702016
	V = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = V - S
	W = 25702052
	X = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = X - 1
	goto t
q:
	base.MemoryCopy(m, w, l1, x)
	goto r
o:
	ac = *(*int32)(unsafe.Add(a, _consts[109]))
	y = m.T0[ac].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(ae) <= 55 {
		goto u
	}
v:
	B = *(*int64)(unsafe.Add(a, _consts[111]))
	if B <= 0 {
		goto d
	}
	C = base.I64_extend_i32_s(y)
	D = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	if B-C <= D {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
d:
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	g = m.T0[af].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[107]))
	k = ai + ak
	*(*int32)(unsafe.Add(a, _consts[107])) = k
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(al) < uint32(k) {
		goto x
	}
y:
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[108]))
	l = an + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = l
	ao = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(l) <= uint32(ao) {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = l
	c = g
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[110])) = 56
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	E = *(*int64)(unsafe.Add(a, _consts[115]))
	if E == 0 {
		goto d
	}
	if D < E-C {
		goto d
	}
	goto i
x:
	*(*int32)(unsafe.Add(a, _consts[113])) = k
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 | 128
	goto n
}
func Fn20361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	H = Fn19911(m, G)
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
	Fn19867(m, b+56, 9294976, 7)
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
	Fn19867(m, b+56, g, z)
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
	aA = Fn19879(m, b+56)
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
	E = Fn19904(m, aD, f, -1, 128, D, l0+4, D)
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
	aN = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aN].(func(*base.Module, int32))(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if E != 0 {
		goto w
	}
	aU = Fn20362(m, l0)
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
	S = *(*int32)(unsafe.Add(a, _consts[105]))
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
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = P - L
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = R - 1
	goto y
i:
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	if U != 0 {
		goto z
	}
A:
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Y = 25702016
	Z = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = Z - W
	aa = 25702052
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
	t = Fn19881(m, 8580213, b+48)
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
	ai = Fn19870(m, d, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = ai
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19872(m, b+56, 9224138, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = Fn27955(m, g)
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
	Fn19872(m, b+56, 9062658, b+16)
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
	aJ = 25702016
	aK = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aK - aH
	aL = 25702052
	aM = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aM - 1
	goto v
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = Fn19928(m, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aS = Fn19881(m, 8580213, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	h = E
	goto d
}
func Fn20406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, q, C, l, r, D, n, E, F, s, G, o, t, u, v, H int64
	var I, J, K int64
	var L, N, O, P, e, c, d, i, Q, R, S, T, U, V, W, X int32
	var w, j, k, Y, Z, x, b, h, aa, ab, ac, ad, ae, p, g, f int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, y, aC, aD, aE, aF, z, aG, aH, aI int32
	var aJ, A int32
	if l1 == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(B) <= uint64(q+base.I64_extend_i32_u(l2)+2) {
		goto f
	}
	l = q
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 34
	*(*uint8)(unsafe.Add(a, uint32(O+base.I32_wrap_i64(l)))) = uint8(P)
	e = l1
	c = l2
h:
	if 4 <= uint32(c) {
		goto i
	}
	j = 0
j:
	if uint32(c) <= uint32(j) {
		goto k
	}
	k = j
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[116]))))
	if Z != 0 {
		goto m
	}
	b = k
a:
	if uint32(b) < uint32(c) {
		goto n
	}
	h = b
o:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto p
	}
	n = r
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 34
	*(*uint8)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(n)))) = uint8(ac)
b:
	return
f:
	L = Fn20399(m, l0, l2+2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	l = C
	goto g
c:
	return
n:
	if b != 0 {
		goto r
	}
	p = e
	g = c
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch f - 34 {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto u
	default:
	}
	if f != 92 {
		goto e
	}
t:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(F) < uint64(s+base.I64_extend_i32_u(g)+3) {
		goto v
	}
	o = s
w:
	t = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o + t
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(ah+base.I32_wrap_i64(o)))) = uint8(ai)
	u = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u + t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_wrap_i64(u)))) = uint8(f)
d:
	A = 1
	e = p + A
	c = g - A
	goto h
x:
	b = d + 3
	goto a
y:
	b = d + 1
	goto a
z:
	b = d + 2
	goto a
i:
	d = 0
A:
	i = e + d
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[116]))))
	if R == 0 {
		b = d
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[116]))))
	if T == 0 {
		goto y
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[116]))))
	if V == 0 {
		goto z
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[116]))))
	if X == 0 {
		goto x
	}
	w = d + 4
	if uint32(d+7) < uint32(c) {
		d = w
		goto A
	}
	j = w
	goto j
k:
	b = j
	goto a
m:
	x = k + 1
	if x != c {
		k = x
		goto l
	}
	h = c
	goto o
p:
	if h != 0 {
		goto B
	}
C:
	D = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = D + base.I64_extend_i32_u(h)
	goto q
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aa+base.I32_wrap_i64(r), e, h)
	goto C
r:
	if b != 0 {
		goto D
	}
E:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E + base.I64_extend_i32_u(b)
	p = e + b
	g = c - b
	goto s
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, ad+ae, e, b)
	goto E
e:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(H) < uint64(I+base.I64_extend_i32_u(g)+7) {
		goto F
	}
G:
	if int32(1)<<(uint(f)%32)&-14081 == 0 {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = 92
	*(*uint8)(unsafe.Add(a, uint32(au+av))) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 117
	*(*uint8)(unsafe.Add(a, uint32(ax+ay+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 48
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+2))) = uint8(y)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+3))) = uint8(y)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(z)%32)))+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+z))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(aH+aI+5))) = uint8(aJ)
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K + 6
	goto d
u:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = 39
	*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_wrap_i64(v)))) = uint8(al)
	goto d
v:
	af = Fn20399(m, l0, g+3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = G
	goto w
F:
	am = Fn20399(m, l0, g+7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am != 0 {
		goto b
	}
	goto G
H:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = 92
	*(*uint8)(unsafe.Add(a, uint32(ao+ap))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(ar+as+1))) = uint8(at)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J + 2
	goto d
}
func Fn20444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, e, b, A, B, C, D, E, F, G, H, I, J, h, K, L int32
	var i, N, O, P, Q, R, S, T, o, U, V, W, f, X, Y, Z int32
	var aa, ab, j, ac, ad, ae, k, af, ag, ah, ai, g, aj, c, ak, al int32
	var am, p, an, ao, ap, l, aq, ar, n, as, at, au, av, aw, ax, q int32
	var ay, r, az, s, t, d, aA, u int32
	var v, w, x, y int64
	_, _ = ad, ak
	z = m.G0
	e = z - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if A != 0 {
		goto g
	}
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	D = C | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(D)
	if b != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	if S != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[104]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
f:
	if g != 0 {
		c = g
		goto c
	}
d:
	if l1 == 0 {
		goto b
	}
	Fn20066(m, b, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
g:
	Fn19917(m, l0, 8607867, 0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto h
	}
a:
	return
c:
	base.MemoryFill(m, c, int32(0), int32(140))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	ak = Fn20515(m, l0, 14104, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	p = Fn19882(m, 40, c+100, 8631422, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ao)
	ap = 663
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	l = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	aq = 151
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	as = Fn20100(m, n+40, p, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != l {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if av != 0 {
		goto b
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < ax {
		goto k
	}
l:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(q)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if r == q {
		goto b
	}
	Fn19917(m, r, 8397341, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	t = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if t == 0 {
		goto b
	}
	d = t
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aA + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if u != 0 {
		d = u
		goto m
	}
	goto b
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	if uint32(E) <= 139 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if i != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = P + 1
	Q = Fn20059(m, b, 140)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if F == 0 {
		goto q
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if H != 0 {
		goto d
	}
r:
	I = Fn20059(m, b, 140)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = G + 1
	goto r
o:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = L + 1
	c = h
	goto c
p:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O + 1
	c = i
	goto c
j:
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	o = m.T0[T].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(V) <= 139 {
		goto s
	}
t:
	v = *(*int64)(unsafe.Add(a, _consts[111]))
	if v <= 0 {
		goto e
	}
	w = base.I64_extend_i32_s(o)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	if v-w <= x {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
e:
	W = *(*int32)(unsafe.Add(a, _consts[104]))
	f = m.T0[W].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[106]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[107]))
	j = Z + ab
	*(*int32)(unsafe.Add(a, _consts[107])) = j
	ac = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(ac) < uint32(j) {
		goto v
	}
w:
	ad = 25702052
	ae = *(*int32)(unsafe.Add(a, _consts[108]))
	k = ae + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = k
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(k) <= uint32(af) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = k
	c = f
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[110])) = 140
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	y = *(*int64)(unsafe.Add(a, _consts[115]))
	if y == 0 {
		goto e
	}
	if x < y-w {
		goto e
	}
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[113])) = j
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto l
}
func Fn20518(m *base.Module, l0 int32, l1 int32) {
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
	Fn20606(m, d, J)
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
	R = Fn19996(m, Q+f, i, -1, -1)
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
	at = Fn20697(m, b+44, as, b+40, b+36, b+32)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = Fn19996(m, aw+ax*80+g, ay, -1, -1)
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
	aG = Fn19996(m, aD+aE*120+g, aF, -1, -1)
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
	aN = Fn19996(m, aK+aL*160+g, aM, -1, -1)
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
	aT = Fn19996(m, aR+aS*40+g, at, -1, -1)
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
	r = 8889594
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
	ah = Fn19996(m, ag+f, r, -1, -1)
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
	al = Fn27955(m, i)
	a = m.M
	s = al + 1
	n = Fn19876(m, j, base.I64_extend_i32_u(s))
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
	aq = Fn19996(m, ap+f, o, -1, 14031)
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
	X = Fn20047(m, j, 8562329, b+16)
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
	ac = Fn19996(m, ab+f, X, -1, 14031)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aj = Fn20047(m, j, 8949523, b)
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
func Fn21103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, X, B, c, Y, C, Z, aa, ab, e, D, ac, ad, ae, E int32
	var af, n, ag, s, ah, F, ai, aj, G, t, ak, al, am, an, ao, ap int32
	var ba, aq, f, bb, g, bc, bd, be, bf, ar, bg, bh, as, H, bi, at int32
	var bj, bk, bl, I, bm, bn, au, av, bo, bp, J, K, aw, d, ax, L int32
	var ay, az, aA, h, N, aB, aC, aD, O, aE, o, aF, u, aG, P, aH int32
	var aI, Q, v, aJ, aK, aL, aM, aN, aO, bq, aP, i, br, w, x, bs int32
	var bt, R, bu, aQ, bv, j, k, S, aR, aS, aT, T, aU, p, aV, y int32
	var aW, U, aX, aY, V, z, aZ, a0, a1, a2, a3, a4, bw, a5, l, bx int32
	var by, bz, bA, a6, bB, bC int32
	var a7, A, a8, q, bD, r, bE, W int64
	a9 = m.G0
	b = a9 - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	c = B + base.I32_wrap_i64(a7)
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	C = Y & 255
	if 0 <= Y {
		g = C
		A = 1
		goto e
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aa = Z & 255
	if 0 <= Z {
		goto k
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= ab {
		goto l
	}
	e = b + 40
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= D {
		goto m
	}
	ac = 255
	ad = D & ac
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	E = ae & ac
	if 0 <= ae {
		goto n
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	n = (af&127 | ad<<14) & 2080895
	if 0 <= af {
		goto o
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	s = (E<<14 | ag&127) & 2080895
	if 0 <= ag {
		goto p
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = ah | n<<14
	ai = base.I32_extend8_s(ah)
	if 0 <= ai {
		goto q
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	G = aj&255 | s<<14
	t = s | n<<7
	if 0 <= aj {
		goto r
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	al = ak&255 | F<<14
	if 0 <= ak {
		goto s
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ao = an&255 | G<<14
	ap = al & 2080895
	if 0 <= an {
		goto t
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aq = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ao<<8&532709120|(ba|ap<<(uint(aq)%32))) | base.I64_extend_i32_u(int32(uint32(ai)>>3)&aq|t<<4)<<32
	f = 9
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = bb & 2147483647
	A = base.I64_extend_i32_u(f)
e:
	a8 = A + a7
	q = a8 + base.I64_extend_i32_u(g)
	bD = int64(*(*int32)(unsafe.Add(a, uint32(X)+8)))
	if bD < q {
		goto h
	}
	if g == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if l2 <= bc {
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	Fn21031(m, ar, 9280791, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
f:
	m.G0 = b + 48
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = l2
	as = l2 + g
	H = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if uint32(as) <= uint32(H) {
		goto v
	}
	if H != 0 {
		goto w
	}
	at = 64
x:
	r = base.I64_extend_i32_s(at)
y:
	if uint64(r) < uint64(base.I64_extend_i32_u(as)) {
		r = r << 1
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bk = Fn19861(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	if bk != 0 {
		goto i
	}
	I = Fn19865(m, bj, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = I
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(r)
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	au = bn
	av = I
z:
	if g != 0 {
		goto A
	}
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = bo + g
C:
	*(*uint32)(unsafe.Add(a, uint32(l1)+44)) = uint32(q)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = q
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = bp
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aw <= J {
		goto D
	}
	d = J + B
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	L = ax & 255
	if 0 <= ax {
		w = 1
		x = L
		goto g
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	az = ay & 255
	if 0 <= ay {
		goto E
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= aA {
		goto F
	}
	h = b + 40
	N = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= N {
		goto G
	}
	aB = 255
	aC = N & aB
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	O = aD & aB
	if 0 <= aD {
		goto H
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	o = (aE&127 | aC<<14) & 2080895
	if 0 <= aE {
		goto I
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	u = (O<<14 | aF&127) & 2080895
	if 0 <= aF {
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	P = aG | o<<14
	aH = base.I32_extend8_s(aG)
	if 0 <= aH {
		goto K
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	Q = aI&255 | u<<14
	v = u | o<<7
	if 0 <= aI {
		goto L
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aK = aJ&255 | P<<14
	if 0 <= aJ {
		goto M
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aN = aM&255 | Q<<14
	aO = aK & 2080895
	if 0 <= aM {
		goto N
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aP = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aN<<8&532709120|(bq|aO<<(uint(aP)%32))) | base.I64_extend_i32_u(int32(uint32(aH)>>3)&aP|v<<4)<<32
	i = 9
b:
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = i
	x = br & 2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = w + J
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bs + x
O:
	bE = int64(*(*int32)(unsafe.Add(a, uint32(K)+8)))
	if bE <= q {
		goto j
	}
	aQ = K
	W = q
P:
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j = bv + base.I32_wrap_i64(W)
	k = l1 + 88
	S = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= S {
		goto Q
	}
	aR = 255
	aS = S & aR
	aT = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	T = aT & aR
	if 0 <= aT {
		goto R
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	p = (aU&127 | aS<<14) & 2080895
	if 0 <= aU {
		goto S
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	y = (T<<14 | aV&127) & 2080895
	if 0 <= aV {
		goto T
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	U = aW | p<<14
	aX = base.I32_extend8_s(aW)
	if 0 <= aX {
		goto U
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	V = aY&255 | y<<14
	z = y | p<<7
	if 0 <= aY {
		goto V
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	a0 = aZ&255 | U<<14
	if 0 <= aZ {
		goto W
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	a3 = a2&255 | V<<14
	a4 = a0 & 2080895
	if 0 <= a2 {
		goto X
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	a5 = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a3<<8&532709120|(bw|a4<<(uint(a5)%32))) | base.I64_extend_i32_u(int32(uint32(aX)>>3)&a5|z<<4)<<32
	l = 9
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = W + base.I64_extend_i32_u(l)
	goto f
k:
	g = C<<7&16256 | aa
	A = 2
	goto e
l:
	g = aa<<7&16256 | C<<14&2080768 | ab
	A = 3
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(D) & 255
	f = 1
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ad<<7&16256 | E)
	f = 2
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n | E<<7&16256)
	f = 3
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(s | n<<7)
	f = 4
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F|s<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	f = 5
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G|F<<7&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	f = 6
	goto a
s:
	am = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(al&-266354561|G<<(uint(am)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
	f = am
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ao&-266354561|ap<<7) | base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
	f = 8
	goto a
d:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto C
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	au = l2
	av = bi
	goto z
w:
	at = H
	goto x
A:
	base.MemoryCopy(m, au+av, B+base.I32_wrap_i64(a8), g)
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aw + 1
	goto O
E:
	w = 2
	x = L<<7&16256 | az
	goto g
F:
	w = 3
	x = az<<7&16256 | L<<14&2080768 | aA
	goto g
G:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(N) & 255
	i = 1
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aC<<7&16256 | O)
	i = 2
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(o | O<<7&16256)
	i = 3
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(u | o<<7)
	i = 4
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(P|u<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	i = 5
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(Q|P<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	i = 6
	goto b
M:
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aK&-266354561|Q<<(uint(aL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
	i = aL
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aN&-266354561|aO<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
	i = 8
	goto b
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bx != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	Fn21031(m, a6, 9280791, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
	goto f
j:
	Fn21084(m, l0, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bu <= 4 {
		goto j
	}
	aQ = R
	W = 4
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(S) & 255
	l = 1
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aS<<7&16256 | T)
	l = 2
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(p | T<<7&16256)
	l = 3
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(y | p<<7)
	l = 4
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(U|y<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	l = 5
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(V|U<<7&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
	l = 6
	goto c
W:
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a0&-266354561|V<<(uint(a1)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>11))<<32
	l = a1
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a3&-266354561|a4<<7) | base.I64_extend_i32_u(int32(uint32(z)>>4))<<32
	l = 8
	goto c
}
func Fn21204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, U, V, W, X, r, b, Y, c, B, Z, d, s, C, aa, ab int32
	var ac, ad, ae, n, j, af, ag, D, E, F, ah, G, ai, aj, w, t int32
	var H, ak, al, am, an, ao, k, o, ap, aq, I, J, ar, as, at, e int32
	var f, x, u, K, au, av, aw, ax, ay, v, p, az, aA, L, N, aB int32
	var aC, aD, l, aE, aF, y, aG, aH, O, P, g, h, i, aI, Q, R int32
	var aJ, z, aK, S, aL, T, aM, aN, aO, aP, aQ, q, aR, aS int32
	A = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	Fn21203(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto p
	}
	r = 0
	b = A
q:
	if l1&512 != 0 {
		goto r
	}
	c = A
	B = r
s:
	if l1&1024 != 0 {
		goto t
	}
	d = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 & 255
	if b != 0 {
		goto v
	}
	w = 0
	if c == w {
		goto w
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	H = 514
	if t&H != H {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ak != 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = al
	o = t
h:
	if o&2 == 0 {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ap != 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = aq
	f = k
c:
	x = 8
	if d == 0 {
		g = e
		h = f
		i = x
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	K = 514
	if u&K != K {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if au != 1 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = av
	p = u
k:
	if p&2 == 0 {
		goto l
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if az != 1 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = aA
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	aE = Fn19861(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto x
	}
	y = Fn19863(m, base.I64_extend_i32_s(l)+1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	if y == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = aH + 1
	if O == 0 {
		g = e
		h = f
		i = x
		goto b
	}
	if v != 0 {
		goto z
	}
	P = 9355702
A:
	base.MemoryCopy(m, y, P, O)
	g = e
	h = f
	i = x
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	R = Fn21098(m, Q, h, g, i, 0, l0+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if R != 0 {
		q = R
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + 1
	if V == 2 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aQ == 0 {
		goto f
	}
	q = 0
e:
	return q
a:
	return 0
p:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = 1
	b = X
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+r<<2)))
	c = Y
	B = r + 1
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l4+B<<2)))
	d = Z
	goto u
v:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	C = 514
	if s&C != C {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aa != 1 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = s
	j = ab
n:
	if n&2 == 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if af != 1 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = ag
	h = j
	i = 128
	goto b
m:
	if s&1 != 0 {
		n = s
		j = 0
		goto n
	}
	ac = Fn19870(m, b, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	n = ae
	j = ac
	goto n
o:
	D = n & 65535
	if n&16 != 0 {
		goto C
	}
	G = 128
	if D&1 != 0 {
		g = 0
		h = j
		i = G
		goto b
	}
	ai = Fn19987(m, b, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = ai
	h = j
	i = G
	goto b
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 128
	if D&1024 == 0 {
		g = E
		h = j
		i = F
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	g = ah + E
	h = j
	i = F
	goto b
w:
	e = w
	f = 0
	goto c
g:
	if t&1 != 0 {
		k = 0
		o = t
		goto h
	}
	am = Fn19870(m, c, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	k = am
	o = ao
	goto h
i:
	I = o & 65535
	if o&16 != 0 {
		goto D
	}
	if I&1 != 0 {
		e = w
		f = k
		goto c
	}
	as = Fn19987(m, c, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = as
	f = k
	goto c
D:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1024 == 0 {
		e = J
		f = k
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	e = ar + J
	f = k
	goto c
j:
	if u&1 != 0 {
		v = 0
		p = u
		goto k
	}
	aw = Fn19870(m, d, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	v = aw
	p = ay
	goto k
l:
	L = p & 65535
	if p&16 != 0 {
		goto E
	}
	if L&1 != 0 {
		l = 0
		goto d
	}
	aC = Fn19987(m, d, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = aC
	goto d
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L&1024 == 0 {
		l = N
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	l = aB + N
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return 7
y:
	return 7
z:
	P = v
	goto A
f:
	aR = Fn21206(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return aR
B:
	S = Fn21205(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if S != 0 {
		q = S
		goto e
	}
	T = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM != 0 {
		q = T
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+68))
	if aP == 1 {
		q = T
		goto e
	}
	goto f
	goto f
}
func Fn21575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21571(m, l1)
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
	Fn21869(m, g)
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
	ad = Fn21768(m, l0, b+36, 23)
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
	i = Fn21578(m, l1, b, 1)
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
	k = Fn21575(m, l0, c, j)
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
	q = Fn21577(m, l1, T)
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
	R = Fn21576(m, l1, P, Q)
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
	g = Fn21868(m, x)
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
	Fn21869(m, y)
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
func Fn22597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	U = *(*int32)(unsafe.Add(a, uint32(T&w<<(uint(v)%32))+uint32(_consts[122])))
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32((T+V)&w<<(uint(v)%32))+uint32(_consts[122])))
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
func Fn23404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	f = Fn23405(m, e+4, l1, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 24307336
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
	aE = Fn23390(m, d+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = d + 32
	return
f:
	i = Fn23405(m, e+8, l1, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	S = Fn23405(m, e+12, l1, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn23218(m, g+4, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	c = Fn25405(m, 284)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23895680
	O = Fn23205(m, c+4)
	a = m.M
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23902588
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	Fn23406(m, i, ac, y, 1, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn23218(m, j+4, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	Fn23406(m, f, ak+4, l1 - -64, 1, l4)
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
	Fn23406(m, f, ar, G, F, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn23218(m, o+4, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902452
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
	Fn23406(m, f, am+72, l, n-1, l4)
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
func Fn23516(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn23512(m, l0, l1)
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
	Fn23512(m, l0, l1)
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
func Fn24068(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var am, an, ao, l, C, D, n, E, ap, aq, F, G, ar, H, g, h int32
	var I, o, p, f, i, as, J, q, K, at, au, L, r, av, aw, ax int32
	var N, O, s, P, Q, ay, az, t, b, R, S, aA, T, U, aB, V int32
	var W, X, j, k, aC, c, aD, aE, u, Y, v, Z, aa, aF, aG, w int32
	var ab, x, ac, ad, d, ae, af, aH, ag, aI, ah, aJ, aK, aL, ai, aj int32
	var ak, al, aM, y, aN int32
	var z float64
	var aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX, e, B int64
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	l = base.I32_extend16_s(am + (an + ao))
	if 0 < l {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aM * 1000
	y = al + 4
b:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aN * 1000
	return
f:
	z = base.F64_floor(base.F64_div(l1, float64(1000)))
	if l2 != 0 {
		goto g
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if 0 < C {
		goto h
	}
	n = base.I32_extend16_s(0 - C)
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if n < E {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = aq + base.I32_extend16_s(n-E)<<3
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	A = aR<<32 | aS
c:
	if base.F64_lt(z, base.F64_convert_i64_s(A)) != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		ar = *(*int32)(unsafe.Add(a, uint32(G)))
		*(*int32)(unsafe.Add(a, uint32(l5))) = ar * 1000
		y = G + 4
		goto b
	}
g:
	H = 3
	g = l4 & H
	h = l3 & H
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	o = 12
	p = l
	f = l&65535 - 1
j:
	i = p - 1
	if base.I32_extend16_s(p) <= I {
		goto k
	}
	q = base.I32_extend16_s(i - I)
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if q < K {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = au + base.I32_extend16_s(q-K)<<3
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(L+4))))
	e = aW<<32 | aX
d:
	if l2 == 0 {
		B = e
		goto e
	}
	if base.F64_ge(z, base.F64_convert_i64_s(e-86400)) == 0 {
		B = e
		goto e
	}
	if f == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+(f-s)&65535))))
	Q = N + P<<3
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = N
	b = ay + az
	R = O
	S = P<<(uint(s)%32) | s
n:
	aA = *(*int32)(unsafe.Add(a, uint32(S<<2+t)))
	T = 0
	U = base.B2i32(aA == T)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R+i&65535))))
	V = t + aB<<3
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = base.B2i32(W != T)
	j = U & X
	k = X | U ^ 1
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	c = W + aC
	if b <= c {
		goto o
	}
	aF = base.B2i32(g == 1)
	if k&aF != 0 {
		goto p
	}
	aG = base.B2i32(g == 3)
	if j&aG != 0 {
		goto q
	}
	if l4&o == 4 {
		goto r
	}
	w = c
s:
	if k != 0 {
		goto t
	}
	ab = w
u:
	if g == 3 {
		goto v
	}
	x = w
w:
	if j != 0 {
		goto x
	}
	ac = x
y:
	if g == 1 {
		goto z
	}
	ad = x
A:
	d = ad
a:
	B = e + base.I64_extend_i32_s(d)
e:
	if base.F64_ge(z, base.F64_convert_i64_s(B)) != 0 {
		goto B
	}
	ae = base.I32_extend16_s(f)
	if 0 < ae {
		p = ae
		f = f - 1
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aH * 1000
	aj = af
	ak = 1
C:
	y = ak<<2 + aj
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(D+4))))
	A = aO<<32 | aP
	goto c
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(ap+n<<2))))
	A = aQ
	goto c
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ah = aI + i&65535
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aK = *(*int32)(unsafe.Add(a, uint32(ag+aJ<<3)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aK * 1000
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = 1
	aj = ag
	ak = aL<<(uint(ai)%32) | ai
	goto C
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = as + i&65535<<3
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(J+4))))
	e = aT<<32 | aU
	goto d
l:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aV = int64(*(*int32)(unsafe.Add(a, uint32(at+q<<2))))
	e = aV
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = r
	b = av + aw
	R = ax
	S = 1
	goto n
o:
	aD = base.B2i32(h == 1)
	if aD&k != 0 {
		d = b
		goto a
	}
	aE = base.B2i32(h == 3)
	if aE&j != 0 {
		d = b
		goto a
	}
	if l3&o != o {
		goto D
	}
	u = b
E:
	if k != 0 {
		goto F
	}
	Y = u
G:
	if h == 3 {
		goto H
	}
	v = u
I:
	if j != 0 {
		goto J
	}
	Z = v
K:
	if h == 1 {
		goto L
	}
	aa = v
M:
	d = aa
	goto a
D:
	u = c
	goto E
F:
	Y = c
	goto G
H:
	v = Y
	goto I
J:
	Z = c
	goto K
L:
	aa = Z
	goto M
p:
	d = c
	goto a
q:
	d = c
	goto a
r:
	w = b
	goto s
t:
	ab = b
	goto u
v:
	x = ab
	goto w
x:
	ac = b
	goto y
z:
	ad = ac
	goto A
}
func Fn24498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn24994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, b, N, O, P, c, Q, R, S, t, T, g, u, v, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, i, w, ah, x, n int32
	var y, ai, o, p, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, z, ay, q, az, aA, aB, A, aC, B, C, aD, aE int32
	var aF, aG, aH, aI, aJ, D, E, aK, h, F, G, aL, aM, aN, r, H int32
	var aO, j, e, aP, f, aQ, s, aR, k, aS, I, J, aT, l, aU, aV int32
	var K int32
	var aW int64
	_, _, _, _, _, _, _, _, _, _, _, _ = R, X, ac, ae, ak, am, as, au, aD, aF, aI, aU
	L = m.G0
	b = L - 160
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N <= 0 {
		goto i
	}
	K = -1
j:
	m.G0 = b + 160
	return K
i:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24307284
	if l2|l3 != 0 {
		goto k
	}
l:
	if l0 == 0 {
		goto e
	}
	c = Fn12103(m, l0, 23915624, 23892336, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	d = Fn12103(m, l0, 23915624, 23933360, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	switch l1 - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	l = -1
c:
	aU = Fn26647(m, b+88)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = l
	goto j
k:
	Fn26681(m, b+88, l2, l3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto l
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = b + 88
	H = b + 20
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if j < 0 {
		goto p
	}
	e = j >> 5
q:
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aP <= 0 {
		goto r
	}
	I = e
s:
	J = I
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	l = J
	goto c
u:
	E = b + 88
	aK = m.G0
	h = aK - 16
	m.G0 = h
	F = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if F != 0 {
		goto v
	}
w:
	Fn26629(m, E)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
x:
	m.G0 = h + 16
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	l = -1
	goto c
m:
	switch l1 {
	case 0:
		goto u
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	l = -1
	goto c
C:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	i = c + 98
	if i == 0 {
		goto D
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		goto E
	}
	x = 0
	n = c + 100
F:
	y = x + 1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ai != 0 {
		x = y
		n = n + 2
		goto F
	}
	o = y
	p = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	aW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn26687(m, b+24, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26655(m, b+88, b+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26647(m, b+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
B:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+216))
	m.T0[aa].(func(*base.Module, int32, int32))(m, b+24, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26655(m, b+88, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26647(m, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
A:
	X = Fn23087(m, c, b+88)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
z:
	t = b + 88
	T = m.G0
	g = T - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if u != 0 {
		goto G
	}
H:
	Fn26629(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
I:
	m.G0 = g + 16
	goto b
y:
	R = Fn23085(m, c, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	v = 1
	Fn23588(m, u+752, v, v, t, g+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V <= 0 {
		goto I
	}
	goto H
D:
	w = 0
	o = w
	p = w
	goto f
E:
	o = 0
	p = i
	goto f
o:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	z = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if z <= 0 {
		goto b
	}
	q = 0
J:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+156))
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, b+24, d, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if B < A {
		goto K
	}
	C = B >> 5
L:
	aD = Fn26686(m, b+88, b+24, A, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn26647(m, b+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aH)
	aI = Fn26628(m, b+88, b+24, 0, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = q + 1
	if z != D {
		q = D
		goto J
	}
	goto b
n:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+192))
	m.T0[aq].(func(*base.Module, int32, int32))(m, b+24, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn26655(m, b+88, b+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26647(m, b+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
K:
	C = aC
	goto L
v:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	Fn23588(m, F+752, 1, G, E, h+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aM <= 0 {
		goto x
	}
	goto w
p:
	e = aO
	goto q
r:
	if l3 < 0 {
		goto g
	}
	if j&1 != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	if l3 == 0 {
		goto h
	}
	if f != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	J = e
	goto t
h:
	if e <= 0 {
		k = f
		goto d
	}
	if l3 < e {
		k = f
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j&2 != 0 {
		goto M
	}
	s = aQ
N:
	if s == f {
		k = f
		goto d
	}
	Fn26902(m, f, s, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	k = aR
d:
	aS = Fn26906(m, k, l3, e, l4)
	a = m.M
	I = aS
	goto s
M:
	s = b + 94
	goto N
}
func Fn26146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	y = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[123]))))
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
	B = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[124])))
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
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))))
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
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(I)%32))+uint32(_consts[126]))))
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
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(F)%32))+uint32(_consts[126]))))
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
func Fn26506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn26568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aj = Fn26565(m, l0, ai+l2)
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
	Fn25407(m, ae)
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
func Fn26628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = Fn26634(m, c+12, e, b)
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
	ax = Fn26628(m, l0, L, 0, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = ax
I:
	az = Fn26647(m, c+12)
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
	Fn25407(m, al-4)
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
	aB = Fn26635(m, l0, k, Q, 1, R, R)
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
	Fn25407(m, at-4)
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
func Fn26634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	c = Fn26628(m, l0, l1, 0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l0
}
func Fn27982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, L, af, u, G, N, q, al, aP, aQ, aR, aS, t, H, am, b4 int32
	var b5, O, aT, aU, b6, b7, f, b8, aV, ag, o, d, b9, v, an, ca int32
	var cb, P, aW, aX, aY, aZ, a0, w, Q, ao, R, a1, a2, a3, a4, j int32
	var a5, a6, cc, cd, ce, cf, ap, aq, b, h, S, cg, ch, ci, a7, cj int32
	var a8, a9, ck, cl, ah, T, x, ar, cm, cn, U, ba, bb, bc, bd, be int32
	var y, V, as, W, bf, bg, k, bh, bi, co, cp, cq, cr, at, au, r int32
	var av, bj, bk, bl, cs, aw, bm, bn, I, ax, bo, bp, bq, ct, ay, z int32
	var cu, br, bs, bt, A, az, aA, aB, J, ai, bu, cv, g, bv, aj, p int32
	var e, cw, B, aC, cx, cy, X, bw, bx, by, bz, bA, C, Y, aD, Z int32
	var bB, bC, bD, bE, l, bF, bG, cz, cA, cB, cC, aE, aF, c, i, aa int32
	var cD, cE, cF, bH, cG, bI, bJ, cH, cI, ak, ab, D, aG, cJ, cK, ac int32
	var bK, bL, bM, bN, bO, E, ad, aH, ae, bP, bQ, n, bR, bS, cL, cM int32
	var cN, cO, aI, aJ, s, aK, bT, bU, bV, cP, aL, bW, bX, K, aM, bY int32
	var bZ, b0, cQ, aN, F, cR, b1, b2, b3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ca, cd, ch, ck, cm, cp, cx, cA, cE, cH, cJ, cM
	aO = 16
	if uint32(l0) <= uint32(aO) {
		goto r
	}
	L = l0
s:
	if L&(L-1) == 0 {
		goto t
	}
	af = 32
u:
	if uint32(af) < uint32(L) {
		af = af << 1
		goto u
	}
	u = af
v:
	if uint32(-64-u) <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	G = (l1 + 19) & -16
y:
	N = Fn27977(m, u+G+12)
	a = m.M
	if N == 0 {
		goto z
	}
	q = N - 8
	if (u-1)&N == 0 {
		goto A
	}
	al = N - 4
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	aQ = 0
	aR = (u+N-1)&(aQ-u) - 8
	if uint32(aR-q) <= 15 {
		goto B
	}
	aS = aQ
C:
	t = aR + aS
	H = t - q
	am = aP&-8 - H
	if aP&3 == 0 {
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = 1
	aT = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am | b5&O | aT
	aU = t + am
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = b6 | O
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H | b7&O | aT
	f = H + q
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b8 | O
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aV&O != 0 {
		b = q
		h = H
		goto a
	}
	if aV&2 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	o = ag + H
	d = q - ag
	b9 = *(*int32)(unsafe.Add(a, _consts[129]))
	if d != b9 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = 3
	if a3&a4 != a4 {
		b = d
		h = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3 & -2
	*(*int32)(unsafe.Add(a, _consts[130])) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o | 1
d:
	A = t
m:
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&3 == 0 {
		goto b
	}
	aA = az & -8
	if uint32(aA) <= uint32(G+16) {
		goto b
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G | az&aB | 2
	J = A + G
	ai = aA - G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai | 3
	bu = A + aA
	cv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cv | aB
	g = J + ai
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bv&aB != 0 {
		c = J
		i = ai
		goto c
	}
	if bv&2 == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aj + ai
	e = J - aj
	cw = *(*int32)(unsafe.Add(a, _consts[129]))
	if e != cw {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = 3
	if bD&bE != bE {
		c = e
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bD & -2
	*(*int32)(unsafe.Add(a, _consts[130])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
b:
	return A + 8
r:
	L = aO
	goto s
t:
	u = L
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[80])) = 48
	return 0
x:
	G = 16
	goto y
z:
	return 0
A:
	A = q
	goto m
B:
	aS = u
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b4 + H
	A = t
	goto m
g:
	goto d
a:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S & -2
	*(*int32)(unsafe.Add(a, uint32(b+h))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 1
	r = h
H:
	if uint32(r) <= 255 {
		goto I
	}
	if uint32(r) <= 16777215 {
		goto J
	}
	I = 31
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ax = I << 2
	bo = *(*int32)(unsafe.Add(a, _consts[131]))
	bp = int32(1) << (uint(I) % 32)
	if bo&bp == 0 {
		goto L
	}
	if I != 31 {
		goto M
	}
	bq = 0
N:
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[132])))
	ay = r << (uint(bq) % 32)
	z = ct
O:
	cu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cu&-8 == r {
		goto P
	}
	br = z + int32(uint32(ay)>>29)&4
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if bs != 0 {
		ay = ay << 1
		z = bs
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(br+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
i:
	if P == 0 {
		b = d
		h = o
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a6 = a5 << 2
	cc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[132])))
	if cc == d {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if d == cf {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
S:
	if j == 0 {
		b = d
		h = o
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto U
	}
V:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aq == 0 {
		b = d
		h = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = j
	b = d
	h = o
	goto a
W:
	j = 0
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v
	b = d
	h = o
	goto a
E:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ag) <= 255 {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if d != v {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aX != 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aY == 0 {
		goto W
	}
	aZ = aY
	a0 = d + 16
ab:
	Q = aZ
	R = a0
	w = Q
	ao = R
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a1 != 0 {
		Q = a1
		R = w + 20
		w = Q
		ao = R
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a2 != 0 {
		Q = a2
		R = w + 16
		w = Q
		ao = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	j = w
	goto i
Y:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != an {
		goto X
	}
	ca = 25712060
	cb = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = cb & base.I32_rotl(int32(-2), int32(uint32(ag)>>3))
	b = d
	h = o
	goto a
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aW
	j = v
	goto i
aa:
	aZ = aX
	a0 = d + 20
	goto ab
Q:
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[132]))) = j
	if j != 0 {
		goto T
	}
	cd = 25712064
	ce = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ce & base.I32_rotl(int32(-2), a5)
	b = d
	h = o
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = j
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = j
	goto V
e:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T | 1
	if b != a9 {
		r = T
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bi = bh << 2
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132])))
	if co == f {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if f == cr {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = k
ae:
	if k == 0 {
		goto e
	}
af:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if at != 0 {
		goto ag
	}
ah:
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	goto e
ai:
	k = 0
	goto j
G:
	cg = *(*int32)(unsafe.Add(a, _consts[134]))
	if cg == f {
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a9 == f {
		goto ak
	}
	T = S&-8 + h
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(S) <= 255 {
		goto al
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x != f {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bb != 0 {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bc == 0 {
		goto ai
	}
	bd = bc
	be = f + 16
ao:
	V = bd
	W = be
	y = V
	as = W
o:
	bf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bf != 0 {
		V = bf
		W = y + 20
		y = V
		as = W
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bg != 0 {
		V = bg
		W = y + 16
		y = V
		as = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	k = y
	goto j
aj:
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	ch = 25712072
	ci = *(*int32)(unsafe.Add(a, _consts[135]))
	a7 = ci + h
	*(*int32)(unsafe.Add(a, _consts[135])) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 | 1
	cj = *(*int32)(unsafe.Add(a, _consts[129]))
	if b != cj {
		goto g
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = a8
	*(*int32)(unsafe.Add(a, _consts[129])) = a8
	goto d
ak:
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	ck = 25712068
	cl = *(*int32)(unsafe.Add(a, _consts[130]))
	ah = cl + h
	*(*int32)(unsafe.Add(a, _consts[130])) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah | 1
	*(*int32)(unsafe.Add(a, uint32(b+ah))) = ah
	goto d
al:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ar != x {
		*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
		goto e
	}
	cm = 25712060
	cn = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = cn & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
	goto e
am:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ba
	k = x
	goto j
an:
	bd = bb
	be = f + 20
	goto ao
ac:
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132]))) = k
	if k != 0 {
		goto af
	}
	cp = 25712064
	cq = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = cq & base.I32_rotl(int32(-2), bh)
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = k
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = k
	goto ah
I:
	av = r & 248
	bj = av + 25712100
	bk = *(*int32)(unsafe.Add(a, _consts[133]))
	bl = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if bk&bl == 0 {
		goto ap
	}
	cs = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[136])))
	aw = cs
aq:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[136]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
ap:
	*(*int32)(unsafe.Add(a, _consts[133])) = int32(int64(bl) | int64(bk))
	aw = bj
	goto aq
J:
	bm = base.I32_clz(int32(uint32(r) >> 8))
	bn = 1
	I = int32(uint32(r)>>(uint(38-bm)%32))&bn | bm<<(uint(bn)%32) ^ 62
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[132]))) = b
	*(*int32)(unsafe.Add(a, _consts[131])) = int32(int64(bp) | int64(bo))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 25712364
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
M:
	bq = 25 - int32(uint32(I)>>1)
	goto N
P:
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	goto g
h:
	goto b
c:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa&2 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa & -2
	*(*int32)(unsafe.Add(a, uint32(c+i))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	s = i
as:
	if uint32(s) <= 255 {
		goto at
	}
	if uint32(s) <= 16777215 {
		goto au
	}
	K = 31
av:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = K << 2
	bY = *(*int32)(unsafe.Add(a, _consts[131]))
	bZ = int32(1) << (uint(K) % 32)
	if bY&bZ == 0 {
		goto aw
	}
	if K != 31 {
		goto ax
	}
	b0 = 0
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132])))
	aN = s << (uint(b0) % 32)
	F = cQ
az:
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cR&-8 == s {
		goto aA
	}
	b1 = F + int32(uint32(aN)>>29)&4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if b2 != 0 {
		aN = aN << 1
		F = b2
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b1+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto b
k:
	if X == 0 {
		c = e
		i = p
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = bF << 2
	cz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132])))
	if cz == e {
		goto aB
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if e == cC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
aD:
	if l == 0 {
		c = e
		i = p
		goto c
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE != 0 {
		goto aF
	}
aG:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aF == 0 {
		c = e
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = l
	c = e
	i = p
	goto c
aH:
	l = 0
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = B
	c = e
	i = p
	goto c
F:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aj) <= 255 {
		goto aJ
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != B {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bx != 0 {
		goto aL
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if by == 0 {
		goto aH
	}
	bz = by
	bA = e + 16
aM:
	Y = bz
	Z = bA
	C = Y
	aD = Z
p:
	bB = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bB != 0 {
		Y = bB
		Z = C + 20
		C = Y
		aD = Z
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bC != 0 {
		Y = bC
		Z = C + 16
		C = Y
		aD = Z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	l = C
	goto k
aJ:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aC {
		goto aI
	}
	cx = 25712060
	cy = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = cy & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	c = e
	i = p
	goto c
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bw
	l = B
	goto k
aL:
	bz = bx
	bA = e + 20
	goto aM
aB:
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132]))) = l
	if l != 0 {
		goto aE
	}
	cA = 25712064
	cB = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = cB & base.I32_rotl(int32(-2), bF)
	c = e
	i = p
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = l
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = l
	goto aG
f:
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 1
	if c != bJ {
		s = ab
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = ab
	goto b
l:
	if ac == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bS = bR << 2
	cL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[132])))
	if cL == g {
		goto aN
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if g == cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = n
aP:
	if n == 0 {
		goto f
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aI != 0 {
		goto aR
	}
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aJ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = n
	goto f
aT:
	n = 0
	goto l
ar:
	cD = *(*int32)(unsafe.Add(a, _consts[134]))
	if cD == g {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[129]))
	if bJ == g {
		goto aV
	}
	ab = aa&-8 + i
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aa) <= 255 {
		goto aW
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D != g {
		goto aX
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bL != 0 {
		goto aY
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bM == 0 {
		goto aT
	}
	bN = bM
	bO = g + 16
aZ:
	ad = bN
	ae = bO
	E = ad
	aH = ae
q:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bP != 0 {
		ad = bP
		ae = E + 20
		E = ad
		aH = ae
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bQ != 0 {
		ad = bQ
		ae = E + 16
		E = ad
		aH = ae
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	n = E
	goto l
aU:
	*(*int32)(unsafe.Add(a, _consts[134])) = c
	cE = 25712072
	cF = *(*int32)(unsafe.Add(a, _consts[135]))
	bH = cF + i
	*(*int32)(unsafe.Add(a, _consts[135])) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH | 1
	cG = *(*int32)(unsafe.Add(a, _consts[129]))
	if c != cG {
		goto h
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = bI
	*(*int32)(unsafe.Add(a, _consts[129])) = bI
	goto b
aV:
	*(*int32)(unsafe.Add(a, _consts[129])) = c
	cH = 25712068
	cI = *(*int32)(unsafe.Add(a, _consts[130]))
	ak = cI + i
	*(*int32)(unsafe.Add(a, _consts[130])) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak | 1
	*(*int32)(unsafe.Add(a, uint32(c+ak))) = ak
	goto b
aW:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG != D {
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
		*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
		goto f
	}
	cJ = 25712060
	cK = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = cK & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
	goto f
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bK
	n = D
	goto l
aY:
	bN = bL
	bO = g + 20
	goto aZ
aN:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[132]))) = n
	if n != 0 {
		goto aQ
	}
	cM = 25712064
	cN = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = cN & base.I32_rotl(int32(-2), bR)
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = n
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = n
	goto aS
at:
	aK = s & 248
	bT = aK + 25712100
	bU = *(*int32)(unsafe.Add(a, _consts[133]))
	bV = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bU&bV == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[136])))
	aL = cP
a1:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[136]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto b
a0:
	*(*int32)(unsafe.Add(a, _consts[133])) = int32(int64(bV) | int64(bU))
	aL = bT
	goto a1
au:
	bW = base.I32_clz(int32(uint32(s) >> 8))
	bX = 1
	K = int32(uint32(s)>>(uint(38-bW)%32))&bX | bW<<(uint(bX)%32) ^ 62
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132]))) = c
	*(*int32)(unsafe.Add(a, _consts[131])) = int32(int64(bZ) | int64(bY))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 25712364
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto b
ax:
	b0 = 25 - int32(uint32(K)>>1)
	goto ay
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	goto h
}
