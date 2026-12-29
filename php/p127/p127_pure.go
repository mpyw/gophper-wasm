//go:build !arm64 && !amd64

package p127

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p126"
	"unsafe"
)

func Fn188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, i, j, k, e, l, n, o, f, b, p, q, r, s int32
	var t, g, u, v, w, x, y, z int32
	var A int64
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if b == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.G0 = c + 16
	return
c:
	e = l0 + d
	goto d
b:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn151(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch s - 1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + z*3600
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
h:
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = Fn315(m, A, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	Fn333(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, X, Y, h, Z, z, aa, g, i, j, A, B, C int32
	var ab, p, ac, c, ad, D, ae, E, F, af, d, G, ag, k, ah, ai int32
	var H, aj, q, ak, al, am, r, an, I, ao, s, ap, J, K, aq, e int32
	var L, ar, l, as, at, N, au, t, av, aw, ax, u, n, ay, az, aA int32
	var aB, aC, aD, O, v, w, aE, x, y, aF, aG, P, aH, Q, R, aI int32
	var f, S, aJ, o, aK, aL, T, aM int32
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	W = Fn9565(m, V, 8580701, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn9490(m, Y+1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aa
	i = h
	j = 0
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch A {
	case 0:
		goto f
	default:
	case 10, 13:
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	B = 1
	g = g + B
	i = i + B
	goto d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn15665(m, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	if y != 0 {
		goto j
	}
	P = Fn15016(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		goto k
	}
	f = Q
l:
	S = P
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = base.I32_rem_s(aJ+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = o
	aK = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aK == o {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f+o<<2))) = S
	T = Fn15016(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if T != 0 {
		S = T
		goto m
	}
	goto b
p:
	if z == j {
		goto q
	}
	c = Fn17024(m, h, z-j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = Fn17073(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	n = Fn15081(m, r, u, u, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n == 0 {
		O = -1
		goto t
	}
	az = Fn14650(m, 23330992, c+4, aw, ax, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn15712(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15083(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = az
t:
	v = r
	w = base.B2i32(0 < O)
e:
	Fn14272(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = v
	y = w
	goto c
f:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ab)
	goto p
g:
	C = 1
	g = g + C
	j = j + C
	goto d
q:
	p = 0
	Fn8929(m, p, 2, 9130274, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = p
	y = 0
	goto c
r:
	D = Fn15016(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D != 0 {
		goto u
	}
v:
	q = 0
	Fn8929(m, q, 2, 9130288, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = q
	y = 0
	goto c
u:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == 0 {
		goto w
	}
	d = E
x:
	G = D
y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = base.I32_rem_s(ag+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ah = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ah == k {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = G
	H = Fn15016(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		G = H
		goto y
	}
	goto v
w:
	F = Fn9519(m, 1, 72)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	d = F
	goto x
z:
	ai = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ai
	goto A
s:
	I = Fn15016(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if I == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if J == 0 {
		goto C
	}
	e = J
D:
	L = I
E:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+64))
	l = base.I32_rem_s(ar+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l
	as = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if as == l {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = L
	N = Fn15016(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto E
	}
	t = 0
	Fn8929(m, t, 2, 8410186, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = 0
	w = t
	goto e
B:
	s = 0
	Fn8929(m, s, 2, 8410186, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = s
	w = 0
	goto e
C:
	K = Fn9519(m, 1, 72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	e = K
	goto D
F:
	at = base.I32_rem_s(base.I32_extend8_s(l+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = at
	goto G
h:
	Fn9443(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	R = Fn9519(m, 1, 72)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	f = R
	goto l
n:
	aL = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aL
	goto o
}
func Fn784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, b, O, P, Q, l, r, s, R, S, t, T, n, u, U int32
	var v, V, W, X, Y, h, w, i, x, y, Z, g, z, o, aa, ab int32
	var A, B, ac, C, D, ad, ae, af, E, c, ag, ah, p, F, ai, aj int32
	var ak, al, am, an, e, G, f, ao, H, I, j, J, q, K, ap, aq int32
	var ar, L, as, at, au, av, aw, ax, ay, N, az, aA, aB int32
	_ = am
	k = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -20
	P = Fn9565(m, O, 9132883, d+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		h = 23161624
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if r == 8 {
		goto h
	}
	n = l
	u = r
i:
	if u&255 == 7 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = X
d:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(w)
	i = Fn11258(m, h, 8424730, 6)
	a = m.M
	if i == w {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x == 12 {
		goto k
	}
	g = i
	z = x
l:
	if z&255 == 0 {
		goto e
	}
	o = Fn11639(m, g, d+-1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	if ab == 1 {
		goto m
	}
	if 4294967287 < uint32(o-16) {
		p = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn11882(m, 9177674, d+-48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
h:
	s = 0
	Fn8929(m, s, 8192, 8939610, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if S != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	n = t
	u = T
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	h = U
	goto d
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch F - 15 {
	case 0, 16:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto n
	default:
	}
	if F == -15 {
		goto g
	}
n:
	Fn9538(m, 1, 9106202, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
e:
	p = 15
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	g = y
	z = Z
	goto l
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto o
	}
	C = g
	D = A
p:
	switch D&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		E = 8710982
	}
F:
	c = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8424730
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	Fn9537(m, 2, 8679376, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
D:
	E = 8705109
	goto F
r:
	c = 8780740
	goto b
q:
	c = 8800673
	goto b
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493992
	goto b
C:
	c = 8896023
	goto b
B:
	c = 8891287
	goto b
v:
	c = 8414685
	goto b
A:
	c = 8839066
	goto b
z:
	c = 8839331
	goto b
x:
	c = 8869551
	goto b
u:
	c = 8758555
	goto b
t:
	c = 8494133
	goto b
s:
	c = 8459864
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = af + 16
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	D = ac
	goto p
g:
	aj = Fn785(m, h, d+-12, d+-16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = Fn9574(m, l1, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e-28))) = G
	*(*int32)(unsafe.Add(a, uint32(e-52))) = 435
	*(*int32)(unsafe.Add(a, uint32(e-56))) = 436
	f = e - 32
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	H = e - 24
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = 15
	if j < G {
		goto G
	}
	q = j + p - J
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	K = e - 88
	ap = Fn13356(m, K, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto I
	}
	if j != -15 {
		goto c
	}
	if I == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = Fn13361(m, K, at, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto J
	}
	N = 0
	Fn8929(m, N, 2, 9237719, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9443(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto c
G:
	q = j - p + J
	goto H
I:
	Fn11805(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 0
	Fn8929(m, L, 2, 8434991, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
J:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9443(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto c
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, w, X, Y, b, q, Z, aa, ab, f, ac, ad, x, y, z int32
	var ae, h, af, A, ag, B, C, k, ah, ai, g, r, aj, ak, D, E int32
	var F, al, i, am, an, G, H, I, J, ao, K, j, ap, L, N, aq int32
	var O, e, ar, as, P, c, at, au, av, l, Q, aw, R, ax, s, ay int64
	var az, n, o, S, p, aA, T, U, aB, t, V, d, u int64
	if l2 == 2 {
		goto j
	}
	O = base.I64_extend_i32_s(l1)
	e = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(q != 31153)&base.B2i32(q != 7247) != 0 {
		d = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch Z + 5 {
	case 0, 5:
		goto k
	default:
		d = e
	}
a:
	u = d
l:
	if u < 0 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(u)
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if v != 0 {
		goto n
	}
	w = 0
o:
	Fn9220(m, 0, w, 8, 2, 1, 6, 8901149, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	return -1
n:
	W = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = W
	goto o
p:
	return 0
k:
	if 1 < uint32(l2) {
		d = e
		goto a
	}
	if l2 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		goto r
	}
	P = 0
s:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	c = O + P
t:
	if q == 7247 {
		goto u
	}
	if c < 0 {
		d = e
		goto a
	}
	U = c
v:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = U
	V = aB
w:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	d = t + V
	goto a
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c = O - ar
	goto t
r:
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	P = as
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab != 1 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if at+c < 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if ad <= f {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if x == 0 {
		goto x
	}
	y = x + f*20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 <= z {
		h = z
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ae != 1 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	l = -1
e:
	if l == -1 {
		d = e
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A != 0 {
		goto y
	}
z:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = aw + c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	u = R
	goto l
g:
	if c < 0 {
		goto A
	}
	o = c
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	S = base.I64_extend_i32_u(L)
	if uint64(o) < uint64(S) {
		goto C
	}
	p = S
D:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = p + aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	N = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = L - N
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + N
	t = o - p
	V = T
	goto w
b:
	af = Fn12009(m, h)
	a = m.M
	if af != 0 {
		goto E
	}
	av = Fn27777(m, h, c-au, 1)
	a = m.M
	l = av
	goto e
h:
	if ac == 0 {
		h = f
		goto b
	}
	l = -1
	goto e
x:
	h = f
	goto b
E:
	*(*int32)(unsafe.Add(a, _consts[6])) = 70
	l = -1
	goto e
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != -4 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto z
F:
	Fn28045(m, A)
	a = m.M
	goto G
A:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = ax + c
	if s < 0 {
		d = e
		goto a
	}
	C = 0
	k = -1
	if b == C {
		j = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah != 7247 {
		j = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch ai + 5 {
	case 0, 5:
		goto H
	default:
		j = k
	}
c:
	if j == -1 {
		d = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap != 7247 {
		U = s
		goto v
	}
	o = s
	goto B
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	r = 0
	aj = base.B2i32(g < r)
	if g < r {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	if ak <= g {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if D == 0 {
		goto I
	}
	E = D + g*20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= F {
		i = F
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al != 1 {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	n = -1
f:
	if n == -1 {
		j = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 7247 {
		goto J
	}
	G = C
	H = 88
K:
	*(*int32)(unsafe.Add(a, uint32(H+b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		goto L
	}
M:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	j = I
	goto c
d:
	am = Fn12009(m, i)
	a = m.M
	if am != 0 {
		goto N
	}
	az = Fn27777(m, i, ay, r)
	a = m.M
	n = az
	goto f
i:
	if aj == 0 {
		i = g
		goto d
	}
	n = -1
	goto f
I:
	i = g
	goto d
N:
	*(*int32)(unsafe.Add(a, _consts[6])) = 70
	n = -1
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = -1
	H = 48
	goto K
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != -4 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto M
O:
	Fn28045(m, J)
	a = m.M
	goto P
C:
	p = o
	goto D
m:
	return -1
}
func Fn849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, o, N, d, O, P, p, q, Q, e, f, R, S, r int32
	var s, T, g, t, h, u, v, w, U, V, x, W, y, X, i, z int32
	var A, Y, B, Z, aa, ab, C, ac, D, ad, ae, af, ag, ah, ai, aj int32
	var ak, E, al, am, an, F, ao, ap, G, aq, H, ar, as, I, at, au int32
	var av, aw, ax, ay, J, K, j, k, l, n, az int32
	_ = al
	c = 0
	L = m.G0
	b = L - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto g
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto h
	}
	p = 1
	q = Fn9547(m, d, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		J = d
		K = p
		goto e
	}
	e = q
i:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto j
	}
	r = 2
	s = Fn9547(m, f, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s == 0 {
		J = f
		K = r
		goto e
	}
	g = s
k:
	t = 25533812
	if o == 2 {
		i = t
		goto b
	}
	h = l0 + 80
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u != 4 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	y = x
m:
	if 0 <= y {
		i = b + 332
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = b + 336
	return
c:
	Fn9530(m, n, k, 0, l, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
g:
	Fn9529(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		j = c
		k = c
		l = 0
		n = 1
		goto c
	}
a:
	return
e:
	j = J
	k = K
	l = 4
	n = 9
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = b + 48
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = e + 16
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = 0
	Z = Fn910(m, b+328, A, A+Y, B, B, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	C = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = 0
	ad = Fn910(m, b+324, C, C+ac, D, D, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ai = Fn887(m, ag, ah, b+320, b+316, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+320))
	F = Fn901(m, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ap&64 != 0 {
		goto q
	}
	G = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	H = Fn901(m, aq, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	as = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if as&64 != 0 {
		goto s
	}
	I = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	at = Fn11266(m, b+32, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
d:
	Fn895(m, b+328)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn895(m, b+324)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn895(m, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn895(m, b+316)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[7])) = 0
	goto f
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+332))
	y = W
	goto m
l:
	v = 1
	if u == v {
		goto v
	}
	w = 3
	U = Fn9553(m, h, b+332, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto u
	}
	j = h
	k = w
	l = v
	n = 9
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	i = t
	goto b
n:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
o:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
p:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	E = 0
	al = Fn10008(m, ak, E, 8633463, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
q:
	G = 6
	goto r
s:
	I = 6
	goto t
}
func Fn1598(m *base.Module, l0 int32) {
	a := m.M
	var x, aa, ab, ac, ad, ae, y, o, af, z, ag, A, B, C, D, E int32
	var f, b, F, ah, ai, aj, G, g, ak, al, am, H, h, I, J, i int32
	var p, an, ao, ap, K, j, L, aq, ar, c, as, N, e, q, O, P int32
	var at, au, r, Q, av, R, aw, S, T, s, d, k, ax, t, U, ay int32
	var V, az, l, aA, u, W, aB, X, aC, v, Y, w, aD, Z, aE, n int32
	var aF, aG, aH, aI, aJ, aK int32
	_ = aH
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Fn12550(m, ab, 8514011, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = ae + 1
	if y != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = af + 1
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
c:
	if ac == 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A != 0 {
		goto k
	}
l:
	L = Fn9462(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ar)
	n = L
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = Fn1561(m, aG, 0, 8514011, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9443(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
m:
	return
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		goto m
	}
	goto j
b:
	Z = 0
	Fn11878(m, Z, 8844639, Z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = x
	goto d
n:
	c = Fn9490(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N == 0 {
		w = c
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 24
	O = N * q
	P = O - q
	at = base.I32_div_u_s(P, q)
	if at&1 == 0 {
		goto o
	}
	T = e
	s = c
p:
	if uint32(P) < 24 {
		w = s
		goto e
	}
	d = T
	k = s
q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ax != 0 {
		goto r
	}
	l = k
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if aA != 0 {
		goto t
	}
	v = l
u:
	Y = d + 48
	if Y != e+O {
		d = Y
		k = v
		goto q
	}
	w = v
e:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(aD)
	n = c
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 536870911
	D = A + C
	E = D & C
	if E == 0 {
		goto v
	}
	f = 0
	b = B
	F = (E + 1) & 1073741822
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if ah != 0 {
		goto x
	}
	g = f
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if ak != 0 {
		goto z
	}
	h = g
A:
	I = b + 48
	J = F - 2
	if J != 0 {
		f = h
		b = I
		F = J
		goto w
	}
	if D&1 != 0 {
		j = h
		goto f
	}
	i = h
	p = I
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if an == 0 {
		j = i
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = ap + 1
	if uint32(-25-i) < uint32(K) {
		goto b
	}
	j = i + K
f:
	if j != 0 {
		goto n
	}
	goto l
v:
	i = 0
	p = B
	goto B
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = aj + 1
	if uint32(-25-f) < uint32(G) {
		goto b
	}
	g = f + G
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(b+44)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = am + 1
	if uint32(-25-g) < uint32(H) {
		goto b
	}
	h = g + H
	goto A
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au != 0 {
		goto C
	}
	S = c
D:
	T = e + 24
	s = S
	goto p
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Q != 0 {
		goto E
	}
F:
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = c + av
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	S = R + 1
	goto D
E:
	base.MemoryCopy(m, c, r+16, Q)
	goto F
r:
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if U != 0 {
		goto G
	}
H:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	V = k + ay
	az = 32
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(az)
	l = V + 1
	goto s
G:
	base.MemoryCopy(m, k, t+16, U)
	goto H
t:
	u = *(*int32)(unsafe.Add(a, uint32(d+44)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = l + aB
	aC = 32
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aC)
	v = X + 1
	goto u
I:
	base.MemoryCopy(m, l, u+16, W)
	goto J
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, f, p, t, q, u, i, v, w, x, Q, R, y, z, j int32
	var S, T, A, B, U, V, W, C, k, c, X, Y, D, E, F, Z int32
	var g, aa, ab, ac, ad, ae, af, ag, ah, G, H, l, ai, I, aj, J int32
	var ak, al, am, an, K, L, ao, ap, aq, ar, N, h, as, at, au, av int32
	var n, r, O, P, s, aw, ax, ay, az, aA, aB, e int32
	var aC, o, aD, aE int64
	_ = aA
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if p&128 != 0 {
		goto j
	}
	if l5 == 0 {
		h = f
		goto g
	}
	if p&256 == 0 {
		goto k
	}
	h = f
g:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	Fn1737(m, l2, -1, 0, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	O = h
	P = h
l:
	s = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aw&1 == s {
		e = s
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+152))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+168))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+152))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = l5
	*(*int32)(unsafe.Add(a, uint32(d+-36))) = P
	*(*int32)(unsafe.Add(a, uint32(d+-40))) = ay
	*(*int64)(unsafe.Add(a, uint32(d+-48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = Fn27967(m, az, 9327953, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = s
b:
	m.G0 = b - -64
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	O = n
	P = r
	goto l
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = av + f
	r = f
	goto d
j:
	t = 0
	q = t - f
	if p&6 != 0 {
		goto m
	}
	u = t
n:
	if u != 0 {
		h = q
		goto g
	}
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if v != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q == -1 {
		l = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if R&61440 != 32768 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if uint32(y) < uint32(z) {
		goto p
	}
	j = z
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = j
	if j == 0 {
		goto r
	}
	B = Fn9490(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = B
	if B == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	C = V - W
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = C
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = base.B2i32(c < k)
	if c < k {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y <= c {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if D == 0 {
		goto s
	}
	E = D + c*20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= F {
		g = F
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if Z != 1 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	o = -1
f:
	if o != -1 {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn9443(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = 0
h:
	G = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = G
	H = G
v:
	l = H
e:
	if l == -1 {
		e = i
		goto b
	}
	if l4 != 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj == -1 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if uint32(L) < uint32(I) {
		e = i
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn1737(m, l2, -1, 0, ao, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = aq - ar
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	n = N
	r = q
	goto d
m:
	u = l5
	goto n
o:
	w = -1
	if v == w {
		goto y
	}
	x = 0
z:
	l = x
	goto e
y:
	x = w
	goto z
p:
	j = y
	goto q
r:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l3)+164)) = A
		l = A
		goto e
	}
a:
	return 0
c:
	aa = Fn12009(m, g)
	a = m.M
	if aa != 0 {
		goto A
	}
	aC = Fn27777(m, g, base.I64_extend_i32_s(C), k)
	a = m.M
	o = aC
	goto f
i:
	if X == 0 {
		g = c
		goto c
	}
	o = -1
	goto f
s:
	g = c
	goto c
A:
	*(*int32)(unsafe.Add(a, _consts[6])) = 70
	o = -1
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ae = Fn12026(m, ab, ac, ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if ae == af {
		H = k
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	Fn1751(m, l0, 8432037, d+-16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = i
	goto b
x:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	if uint32(J) < uint32(I) {
		e = i
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	Fn1737(m, l2, -1, 0, ak, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = am - an
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	n = K
	r = q
	goto d
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, g, F, h, G, H, I, J, K, L, r, N, i, j, O int32
	var s, P, Q, R, S, T, t, U, V, p, W, u, X, Y, Z, aa int32
	var ab, ac, ad, ae, c, v, af, ag, w, x, y, z, ah, ai, aj, ak int32
	var al, am, an, ao, A, e, q, k, l, ap, B, aq, ar, as, at, au int32
	var av, aw, n, ax, ay, az, o, d, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, C, f, aK, aL, D, aM, aN int32
	_, _, _, _, _, _, _ = G, I, Q, ab, ar, at, aM
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	g = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	I = Fn11300(m, g, 8893144, 5, b - -64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+92))
	r = m.T0[L].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = Fn28022(m, r)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	s = j + 16
	if i != 0 {
		goto g
	}
h:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	Q = Fn11300(m, g, 8815075, 4, b - -64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+136))
	Fn2562(m, S, b+8, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+80))
	p = m.T0[V].(func(*base.Module, int32, int32) int32)(m, t, b+44)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	Fn11328(m, u, p, 1894)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11320(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9487(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn11300(m, g, 8818335, 8, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11805(m, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn22939(m, b+8, h, 1, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c <= 0 {
		goto i
	}
	if uint32(c) <= 31 {
		goto j
	}
	if uint32(c+128) <= 8 {
		goto k
	}
	if uint32(c-65536) <= 34 {
		goto l
	}
	if uint32(c-65792) <= 32 {
		goto m
	}
	if uint32(c-66048) <= 13 {
		goto n
	}
	if uint32(c-66304) <= 21 {
		goto o
	}
	if uint32(c-66560) <= 8 {
		goto p
	}
	if c&-2 == 66816 {
		goto q
	}
	A = 9007263
r:
	e = A
b:
	q = e
s:
	k = Fn28022(m, q)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	B = l + 16
	if k != 0 {
		goto t
	}
u:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ar = Fn11300(m, g, 8842363, 6, b - -64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn25590(m, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn11264(m, 24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	n = -184
v:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ay = Fn22890(m, h, ax, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d <= 0 {
		goto w
	}
	if uint32(d) <= 31 {
		goto x
	}
	if uint32(d+128) <= 8 {
		goto y
	}
	if uint32(d-65536) <= 34 {
		goto z
	}
	if uint32(d-65792) <= 32 {
		goto A
	}
	if uint32(d-66048) <= 13 {
		goto B
	}
	if uint32(d-66304) <= 21 {
		goto C
	}
	if uint32(d-66560) <= 8 {
		goto D
	}
	if d&-2 == 66816 {
		goto E
	}
	C = 9007263
F:
	f = C
c:
	aK = Fn28022(m, o)
	a = m.M
	Fn9582(m, b+8, o, aK, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
G:
	D = n + 8
	if D != 0 {
		n = D
		goto v
	}
	aM = Fn11300(m, g, 8554130, 6, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
H:
	m.G0 = b + 80
	return g
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	G = Fn11300(m, g, 8893144, 5, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto H
g:
	base.MemoryCopy(m, s, r, i)
	goto h
i:
	v = b + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	switch af {
	case 0:
		y = 9357320
		goto d
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = z
	goto s
d:
	z = y
	goto e
I:
	y = b + 27
	goto d
J:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+28))
	w = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if w != 0 {
		goto K
	}
	x = 9357320
L:
	z = x
	goto e
K:
	x = w
	goto L
j:
	ah = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	e = ah
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	e = ai
	goto b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	e = aj
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	e = ak
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	e = al
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[17])))
	e = am
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[18])))
	e = an
	goto b
q:
	ao = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[19])))
	A = ao
	goto r
t:
	base.MemoryCopy(m, B, q, k)
	goto u
w:
	aA = Fn28022(m, o)
	a = m.M
	Fn9577(m, b+8, o, aA, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto G
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[12])))
	f = aC
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[13])))
	f = aD
	goto c
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[14])))
	f = aE
	goto c
A:
	aF = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[15])))
	f = aF
	goto c
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[16])))
	f = aG
	goto c
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[17])))
	f = aH
	goto c
D:
	aI = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[18])))
	f = aI
	goto c
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[19])))
	C = aJ
	goto F
}
func Fn2657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, H, b, I, n, J, g, K, L, o, N, O, h, P, Q, p int32
	var R, S, i, T, U, q, V, W, j, r, X, Y, Z, aa, k, ab int32
	var ac, s, ad, ae, l, t, u, v, af, w, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, x, aq, ar, as, at, au, av, aw, ax, ay, c, y int32
	var z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, d, e, A, B, C int32
	var D, E, F, G, aJ int32
	_ = aD
	f = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn2376(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-7) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 4 {
		goto i
	}
	o = 1
	N = Fn9553(m, g, b+28, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = g
		e = o
		goto b
	}
j:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	p = 2
	R = Fn9553(m, h, b+24, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = h
		e = p
		goto b
	}
l:
	i = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 4 {
		goto m
	}
	q = 3
	V = Fn9553(m, i, b+20, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = i
		e = q
		goto b
	}
n:
	j = l0 + 96
	r = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X == r {
		goto o
	}
	Z = Fn9553(m, j, b+16, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = j
		e = r
		goto b
	}
p:
	k = l0 + 112
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ab == 4 {
		goto q
	}
	s = 5
	ad = Fn9553(m, k, b+12, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = k
		e = s
		goto b
	}
r:
	if n != 5 {
		goto s
	}
t:
	v = Fn25472(m, 256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v != 0 {
		goto u
	}
	c = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = Fn2654(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = y
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(z)
	if c == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.T0[aH].(func(*base.Module, int32))(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
e:
	Fn9530(m, G, E, 0, F, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
h:
	Fn9529(m, 5, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	D = f
	E = f
	F = 0
	G = 1
	goto e
f:
	D = A
	E = B
	F = C
	G = 9
	goto e
b:
	A = d
	B = e
	C = 0
	goto f
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto r
g:
	x = Fn25472(m, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x == 0 {
		c = 0
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = Fn23319(m, x, ar, as, at, au, av, aw, b+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	goto g
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = Fn23318(m, v, ai, aj, ak, al, am, b+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto c
x:
	w = 6
	ag = Fn9553(m, l, b+8, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto g
	}
	A = l
	B = w
	C = u
	goto f
s:
	l = l0 + 128
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if t == 4 {
		goto w
	}
	u = 1
	if t != u {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto t
v:
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	aD = Fn9574(m, l1, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[20])) = y
	*(*int32)(unsafe.Add(a, uint32(aF-8))) = c
	goto d
}
func Fn2664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, b, A, B, C, D, n, o, E, F, G, g, p, H, q int32
	var I, r, J, s, K, L, d, N, O, P, Q, t, h, i, u, R int32
	var j, S, v, w, T, k, U, e, V, c, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, l, at, au, av, aw, ax, ay, az, x, aA, y, aB, aC int32
	_, _, _ = N, aw, aB
	f = 0
	z = m.G0
	b = z - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	Fn2376(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	if C == 8 {
		goto e
	}
	o = 0
f:
	E = Fn9566(m, B, o, 8533331, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	p = g - 16
	Fn2376(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = g - 8
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto g
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = g - 12
	N = Fn2395(m, b+32, K, L, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[24])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Q {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	h = base.I32_extend16_s(t)
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t&17 != 0 {
		j = f
		goto d
	}
	if h&2 != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h < 0 {
		goto j
	}
	v = h >> 5
k:
	w = 0
	T = m.G0
	k = T + -64
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= w {
		goto l
	}
m:
	m.G0 = k - -64
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[24])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= 0 {
		goto n
	}
	x = 8786208
o:
	Fn2384(m, p, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = s
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	aB = Fn26714(m, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
e:
	o = l0 + n
	goto f
g:
	r = 0
	Fn11878(m, r, 8598123, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	y = 3
	goto p
h:
	x = 9174738
	goto o
i:
	j = b + 38
	goto d
j:
	v = S
	goto k
l:
	e = Fn26701(m, k, j, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto q
	}
	l = w
r:
	if u == 6 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
b:
	aw = Fn26714(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto m
q:
	c = Fn12170(m, i, 23917656, 23894368, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
	ar = Fn12170(m, i, 23917656, 23935392, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar
	goto r
t:
	switch u {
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto b
z:
	am = Fn26747(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+124))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, c, am, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+220))
	m.T0[ak].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	m.T0[ah].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	m.T0[ae].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+188))
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
u:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+180))
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+188))
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, l, e, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, b, E, F, j, k, G, g, H, I, l, n, J, h, K int32
	var i, L, o, p, N, O, q, r, s, t, u, v, w, P, Q, x int32
	var R, S, T, U, y, f, V, c, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, z, ag, ah, ai, aj, e, A, ak, al, am, an, B, ao, C int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA int64
	_, _ = T, ak
	d = 0
	D = m.G0
	b = D - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	ay = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn2376(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto i
	}
	l = 1
	n = Fn9547(m, g, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		h = n
		goto d
	}
	q = g
	r = l
	s = 4
j:
	t = 9
	u = q
	v = s
	w = r
k:
	Fn9530(m, t, w, 0, v, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
a:
	return
e:
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	T = Fn9574(m, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = y - 16
	Fn2376(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = y - 12
	Fn2368(m, b+124, b+120, h+16, K, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[24])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Y {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ae = Fn25384(m, b+16, 13, ab, ac, ad, b+44, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z != 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[24])) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ai {
		goto o
	}
	Fn2769(m, l1, ae, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[24])) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 0 {
		goto b
	}
	Fn2384(m, f, 8926360)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	if uint32(x) < 2 {
		goto e
	}
	Fn9538(m, 2, 9107092, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	x = Q
	goto f
h:
	k = 1
	Fn9529(m, k, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = k
	u = d
	v = d
	w = d
	goto k
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 1 {
		goto e
	}
	i = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto q
	}
	p = 2
	N = Fn9553(m, i, b+116, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	q = i
	r = p
	s = 0
	goto j
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto d
q:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	x = o
	goto f
l:
	Fn2384(m, f, 8927984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	Fn9443(m, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn2386(m, b+4, b+44)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto r
	}
	A = 9357320
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	ak = Fn11852(m, b+12, 0, 9233869, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto t
	}
g:
	Fn11805(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	A = e + 16
	goto s
t:
	Fn2384(m, f, C)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, h, v, w, x, i, y, z, c, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, g, Y, j, Z, aa, k, ab, l, n, ac, ad, o int32
	var ae, af, d, ag, ah, ai, aj, ak, p, al, b, am int32
	var e, f int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aj, l1, 27)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = al | 4
	b = l1
b:
	am = m.G0
	m.G0 = am + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if U != 1 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, V, W, 14)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = Y | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Z&16 != 0 {
		goto j
	}
	Fn3370(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = ab
k:
	if n&1 != 0 {
		goto l
	}
	o = l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	b = l2
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, L, l1, 33)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = Fn3357(m, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, D, l1, 33)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = Fn3357(m, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if v&1 != 0 {
		goto w
	}
	i = h
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto y
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2542
	b = l1 + 1
	goto b
u:
	Fn3370(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto v
	}
a:
	return 0
w:
	Fn3371(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = x
	goto x
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	Fn3370(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
o:
	Fn3370(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
j:
	l = g
	n = j
	goto k
l:
	Fn3371(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = ad
	goto m
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, c, l, r, e, s, n, o, h, p, j, k, E, t, F int32
	var G, u, i, g, v, w, x, H, I, y, J, f, K, L, N, O int32
	var P, Q, R, S, T, z, U, V, A, W, q, B, X, C, Y, b int32
	d = 0
	D = m.G0
	c = D - 544
	m.G0 = c
	if l1 == 22731904 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v
	w = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if x != 0 {
		goto g
	}
	y = 8
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+540, c+16, y, c+y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == -1 {
		b = d
		goto a
	}
	if f == 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N == -1 {
		b = d
		goto a
	}
	if f == 2 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O == -1 {
		b = d
		goto a
	}
	if f == 3 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P == -1 {
		b = d
		goto a
	}
	if f == 4 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q == -1 {
		b = d
		goto a
	}
	if f == 5 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if R == -1 {
		b = d
		goto a
	}
	if f == 6 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if S == -1 {
		b = d
		goto a
	}
	if f == 7 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T == -1 {
		b = d
		goto a
	}
b:
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if U == 0 {
		b = z
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+540, c+16, 128, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if A == 0 {
		goto d
	}
	q = c + 16
	B = A
i:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X != -1 {
		goto j
	}
	b = 0
a:
	m.G0 = c + 544
	return b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&512 != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto l
	}
m:
	if l&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l | 512
	b = 1
	goto a
k:
	b = 1
	goto a
l:
	e = l0 + 16
	s = r
o:
	n = s - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = base.I32_extend8_s(o)
	if 0 <= h {
		i = e
		g = n
		goto c
	}
	if uint32((h+11)&255) < 203 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o&63)+uint32(_consts[30]))))
	if uint32(n) < uint32(p) {
		b = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if j&192 != 128 {
		b = d
		goto a
	}
	k = n - p
	switch p - 2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if o&62 == 0 {
		b = d
		goto a
	}
	i = e + 1
	g = k
c:
	if g != 0 {
		e = i + 1
		s = g
		goto o
	}
	goto m
q:
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < F {
		b = d
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < G {
		b = d
		goto a
	}
	if base.B2i32(j&48 == 0)&base.B2i32(h == -16) != 0 {
		b = d
		goto a
	}
	u = e + 3
	if h != -12 {
		i = u
		g = k
		goto c
	}
	if 143 < uint32(j) {
		b = d
		goto a
	}
	i = u
	g = k
	goto c
p:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < E {
		b = d
		goto a
	}
	if base.B2i32(j&32 == 0)&base.B2i32(h == -32) != 0 {
		b = d
		goto a
	}
	t = e + 2
	if h != -19 {
		i = t
		g = k
		goto c
	}
	if uint32(j) <= 159 {
		i = t
		g = k
		goto c
	}
	b = d
	goto a
n:
	b = 1
	goto a
g:
	H = m.T0[x].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = H
		goto a
	}
e:
	return 0
r:
	b = z
	goto a
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if Y != 0 {
		goto h
	}
	goto r
j:
	C = B - 1
	if C != 0 {
		q = q + 4
		B = C
		goto i
	}
	goto d
	goto d
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, l, z, A, n, B, C, D, E, F, p, G, H, I, q int32
	var J, K, L, N, e, O, f, P, r, Q, R, S, T, s, U, V int32
	var c, W, g, X, t, Y, Z, aa, ab, j, ac, u, ad, o, ae, af int32
	var ag, ah, d, ai, h, aj, v, ak, al, am, an, k, ao, w, x int32
	var y int64
	var ap float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto f
	}
	x = 0
g:
	return x
f:
	l = 0
	if i == l {
		n = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if z == 0 {
		n = l
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+144)))
	n = A
c:
	if n <= l1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = Fn20090(m, D, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch E - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	case 4:
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn19994(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn20088(m, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 2 <= uint32(d) {
		goto n
	}
	if d == 0 {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[31])))
	k = an
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ao&64 != 0 {
		goto p
	}
	w = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
b:
	x = 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, B, l0, 8977132, 266)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = Fn20087(m, T, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = Fn20088(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 2 <= uint32(c) {
		goto r
	}
	if c == 0 {
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[31])))
	j = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&64 != 0 {
		goto t
	}
	u = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	goto b
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = Fn20089(m, R, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = ap
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn19973(m, G, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(y)
	goto b
l:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	return p
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn19994(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn20088(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = Fn9490(m, e&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = f + 16
	if e != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(Q)
	goto b
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, K, l0, 8977132, 280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
x:
	base.MemoryCopy(m, r, q, e)
	goto y
r:
	g = Fn9493(m, c, 1, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = g + 16
	if c != 0 {
		goto z
	}
A:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(Y)
	j = g
	goto e
z:
	base.MemoryCopy(m, t, s, c)
	goto A
s:
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	j = Z
	goto e
t:
	u = 6
	goto u
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, af, l0, 8977132, 305)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
n:
	h = Fn9493(m, d, 1, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if d != 0 {
		goto B
	}
C:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(ak)
	k = h
	goto d
B:
	base.MemoryCopy(m, v, o, d)
	goto C
o:
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	k = al
	goto d
p:
	w = 6
	goto q
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ae, b, c, af, ag, j, k, ah, ai, C, D, l, n, E, aj, F int32
	var ak, G, o, H, p, al, am, an, ao, ap, aq, ar, I, as, J, d int32
	var at, K, au, av, aw, ax, ay, f, q, g, az, L, r, s, t, N int32
	var O, P, u, Q, v, aA, aB, aC, aD, R, w, e, S, T, U, aE int32
	var aF, aG, aH, V, aI, h, W, aJ, X, aK, x, y, z, Y, Z, aa int32
	var A, ab, B, ac, ad, aL, aM, aN, aO, i int32
	ae = m.G0
	b = ae - 96
	m.G0 = b
	c = Fn4858(m, l0, l5, l1, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto m
	}
	if j == 0 {
		goto c
	}
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if an != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9222(m, l0, l5, l3, 19, 9236117, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	Fn7985(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	i = 0
e:
	m.G0 = b + 96
	return i
f:
	aM = Fn4695(m, w, e, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		i = aM
		goto e
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9222(m, l0, l5, l3, 61, 8641134, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
o:
	Fn4834(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = 0
	d = Fn4882(m, I+16, as, J, J, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != q {
		goto q
	}
r:
	Fn7985(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn4695(m, 9216739, 1, d+36)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = aB
	goto e
c:
	Fn7985(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9222(m, l0, l5, l3, 61, 9213945, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
m:
	if j == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ai == 4 {
		goto s
	}
t:
	Fn7985(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn9222(m, l0, l5, l3, 44, 9280136, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
s:
	C = k + 16
	D = 8621488
	if C == D {
		goto u
	}
	l = C
	n = D
	E = 4
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[34]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[34]))))
	if F == G {
		goto w
	}
	p = F - G
g:
	if p == 0 {
		goto o
	}
	goto t
u:
	p = 0
	goto g
x:
	p = 0
	goto g
w:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto v
	}
	goto x
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn9222(m, l0, l5, l3, 16, 8641159, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	Fn9222(m, l0, l5, l3, 16, 8580673, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aD&8 != 0 {
		goto b
	}
	R = d + 36
	w = f + 17
	e = g - 1
	S = Fn11258(m, R, w, e)
	a = m.M
	if S != 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if V == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	h = aI + 20
	W = V * 24
A:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h-12))))
	if aJ == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(aK) < uint32(e) {
		goto i
	}
	x = 0
	if e == x {
		B = x
		goto j
	}
	y = X + 16
	z = w
	Y = e
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto C
	}
	B = Z - aa
j:
	if B == 0 {
		goto f
	}
i:
	ac = 24
	ad = W - ac
	if ad != 0 {
		h = h + ac
		W = ad
		goto A
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != az {
		goto h
	}
	L = 16
	r = 0
	if g == r {
		v = r
		goto k
	}
	s = f + L
	t = q + L
	N = g
D:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O == P {
		goto E
	}
	v = O - P
k:
	if v != 0 {
		goto h
	}
	goto r
E:
	u = 1
	Q = N - u
	if Q != 0 {
		s = s + u
		t = t + u
		N = Q
		goto D
	}
	v = r
	goto k
z:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T)+106)))
	if U&8 == 0 {
		goto b
	}
	if U&16 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+84))
	aF = Fn9267(m, aE, l3, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = aF
	goto e
C:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto B
	}
	B = x
	goto j
}
func Fn4777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, d, j, B, k, C, D, l, E int32
	var f, F, G, g, n, o, H, I, J, K, L, N, O, c, p, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, q, r, h, aa, ab, s int32
	var ac, t, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, u, an int32
	var ao, ap, aq, ar int64
	_, _, _, _, _, _ = C, I, S, X, ad, aj
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 88
	x = Fn9565(m, w, 9067644, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = i - A
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = Fn4884(m, j, l+16, E, 1, b+92, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if K&32 != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch p {
	case 0:
		goto c
	default:
	case 14:
		goto j
	case 15:
		goto k
	}
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	q = base.B2i32(Z == 47)
	r = p - q
	if uint32(r) < 5 {
		goto c
	}
	h = c + 16 + q
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aa^1634234414|(ab^114) != 0 {
		goto c
	}
	if r == 5 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if s == 92 {
		goto e
	}
	if s != 47 {
		goto c
	}
e:
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	t = 0
	ad = Fn10008(m, ac, t, 8396762, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	k = 0
	C = Fn10008(m, B, k, 8490653, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto l
	}
	n = 9357320
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if g != 0 {
		goto n
	}
	o = 9357320
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	I = Fn10008(m, H, 0, 8558515, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	n = 9299655
	goto m
n:
	o = g
	goto o
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Fn9443(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
c:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	e = Fn11854(m, 0, 9032305, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aj = Fn9575(m, l1, ai, 1, b+72, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	u = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
k:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int64)(unsafe.Add(a, uint32(c+23)))
	if aq^7809575397144162350|(ar^8392585648458000748) != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	X = Fn10008(m, W, 0, 8556513, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if ao^8391102699028377646|(ap^8099847274348508275) != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	S = Fn10008(m, R, 0, 8991136, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, W, b, X, w, Y, x, y, z, h, Z, aa, A, B, ab, e int32
	var i, ac, ad, C, ae, af, D, E, F, G, H, I, J, ag, K, ah int32
	var d, ai, c, aj, j, k, ak, al, am, an, ao, ap, L, N, O, l int32
	var n, aq, ar, as, at, P, Q, o, f, au, av, aw, ax, R, p, q int32
	var r, S, s, g, ay int32
	var t, T, U, az, u, V int64
	v = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-12)))
	z = *(*int32)(unsafe.Add(a, uint32(x-16)))
	h = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto h
	}
	A = 1
	B = Fn9547(m, h, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto c
	}
	G = 9
	H = h
	I = A
	J = 4
i:
	Fn9530(m, G, I, 0, J, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d <= 0 {
		goto k
	}
	c = Fn9490(m, d&2147483640+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = K - 1
	if 256 <= uint32(j) {
		goto l
	}
	t = base.I64_extend_i32_u(j)
	T = int64(uint64(t)>>1) | t
	U = int64(uint64(T)>>2) | T
	N = 16
	O = 0
	l = O
	n = O
m:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, b+8, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	if as != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == 0 {
		s = l
		g = n
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = P
	o = l
	f = n
	u = az & ((int64(uint64(U)>>4) | U) * 72340172838076673)
o:
	V = u & 255
	if uint64(t) < uint64(V) {
		goto p
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+N+base.I32_wrap_i64(V)))))
	*(*uint8)(unsafe.Add(a, uint32(f+(c+N)))) = uint8(ax)
	R = 0
	p = f + 1
	if uint32(d) <= uint32(p) {
		s = R
		g = p
		goto e
	}
	q = R
	r = p
q:
	S = Q - 1
	if S != 0 {
		Q = S
		o = q
		f = r
		u = int64(uint64(u) >> 8)
		goto o
	}
	s = q
	g = r
e:
	if uint32(g) < uint32(d) {
		l = s
		n = g
		goto m
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d)+16)) = uint8(ay)
	goto b
f:
	G = F
	H = D
	I = E
	J = 0
	goto i
g:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		D = v
		E = v
		F = 1
		goto f
	}
a:
	return
c:
	i = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 4 {
		goto s
	}
	C = 2
	ae = Fn9553(m, i, b+28, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	D = i
	E = C
	F = 9
	goto f
h:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	e = aa
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	goto d
j:
	Fn9543(m, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	k = 0
t:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, y, 0, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if an != 0 {
		goto u
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(al+(e+16)))))
	*(*uint8)(unsafe.Add(a, uint32(k+c+16))) = uint8(ap)
	L = k + 1
	if d != L {
		k = L
		goto t
	}
	goto r
u:
	Fn9443(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	Fn9443(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	if o < 50 {
		goto v
	}
	Fn9443(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 50
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn11878(m, av, 8501934, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
v:
	q = o + 1
	r = f
	goto q
}
func Fn5034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, d, I, J, b, K, L, N, O, P, Q, R, c, S, T, U int32
	var V, W, X, Y, t, e, i, Z, u, aa, v, ab, ac, ad, n, w int32
	var ae, af, ag, ah, x, ai, aj, ak, j, al, y, z, o, f, p, h int32
	var A, q, B, C, k, l, D, E, am, an, ao, r, ap, aq, g, ar int32
	var as, F, at, s, au, G, av int32
	_, _ = L, aj
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I == 8 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	L = Fn9987(m, K, 8413250, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
i:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	T = Fn9565(m, S, 8580701, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto j
	}
	t = -1
k:
	m.G0 = c + 32
	if t == -1 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if Z&2 != 0 {
		goto m
	}
	ae = Fn5451(m, b, i, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		goto d
	}
	Fn9443(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	O = Fn5550(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b != 0 {
		goto n
	}
	goto g
a:
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = Fn5476(m, b, 0, d, 9068399, 8580701, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = X
	t = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if x == 0 {
		goto o
	}
	if x&2 != 0 {
		goto e
	}
	j = Fn5463(m, b, d+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 0 {
		goto r
	}
s:
	Fn11750(m, b+136, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = ad
	w = ac
t:
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + n
	goto d
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(aa-v) {
		n = v
		w = u
		goto t
	}
	goto s
u:
	base.MemoryCopy(m, n+w, i, e)
	goto v
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = Fn5495(m, l0, l1, b, 0, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = Fn5554(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(r))) = 3822
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aq)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ar != 10 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if G&65280 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	goto b
p:
	y = 9123169
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == 0 {
		goto x
	}
	o = j + 1
	f = y
	p = 6
	h = z
y:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != A {
		k = f
		l = h
		goto c
	}
	if A == 0 {
		k = f
		l = h
		goto c
	}
	if p == 0 {
		k = f
		l = h
		goto c
	}
	q = 1
	B = f + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		o = o + q
		f = B
		p = p - q
		h = C
		goto y
	}
	k = B
	l = 0
c:
	D = k
	E = l
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Fn9443(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if E-am == 0 {
		goto e
	}
	goto q
x:
	D = y
	E = 0
	goto z
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if F&65280 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
	goto b
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, S, b, o, v, T, p, U, V, w, x, W, y, z, A, B int32
	var C, X, q, r, Y, Z, D, aa, ab, j, k, l, n, ac, E, f int32
	var ad, ae, af, ag, ah, ai, aj, ak, F, al, am, g, G, h, H, I int32
	var an, ao, c, s, J, ap, K, L, t, aq, ar, N, as, O, at, au int32
	var d, av, aw, P, ax, i, Q, ay, az, u int32
	var aA, R int64
	_ = aj
	e = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto j
	}
	p = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto k
	}
	w = 1
	x = Fn9547(m, p, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto g
	}
	j = p
	k = w
	l = 4
	n = 9
c:
	Fn9530(m, n, k, 0, l, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = -1
h:
	m.G0 = b + 16
	return u
i:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ae = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, ad+2, l2, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn5484(m, b, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l5 != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F != 0 {
		goto n
	}
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	u = 0
	goto h
d:
	if q != 0 {
		goto p
	}
	E = 23161624
q:
	f = E
	goto i
j:
	v = 1
	Fn9529(m, v, 3)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = e
		k = e
		l = e
		n = v
		goto c
	}
a:
	return 0
g:
	if o == 1 {
		f = 23161624
		goto i
	}
	z = l0 - -64
	A = 7
	B = 9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != A {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	q = X
s:
	if o != 3 {
		goto d
	}
	r = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto t
	}
	D = 3
	aa = Fn9553(m, r, b+12, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	j = r
	k = D
	l = 0
	n = B
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	y = V
	goto g
r:
	if C == 1 {
		q = 0
		goto s
	}
	j = z
	k = 2
	l = A
	n = B
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	goto d
p:
	E = q
	goto q
l:
	aj = 25712360
	aA = *(*int64)(unsafe.Add(a, _consts[38]))
	R = aA*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[38])) = R
	ak = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(R)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ak)
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = am
	G = F
	h = 65535
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if H != 6 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	s = ao
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J - 1
	if 0 < J {
		goto x
	}
	Fn5484(m, b, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = h
e:
	if c == 0 {
		i = d
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		i = d
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		i = d
		goto b
	}
	Fn9443(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = d
b:
	Q = G - 1
	if Q != 0 {
		g = g + (al<<1&8 ^ 24)
		G = Q
		h = i
		goto u
	}
	goto o
v:
	if H == 0 {
		i = h
		goto b
	}
	I = Fn11655(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = I
	s = I
	goto w
x:
	Fn5486(m, b, s, l1, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l5 == 0 {
		d = h
		goto e
	}
	K = 65535
	L = h & K
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if L == K {
		d = t
		goto e
	}
	if L == t&65535 {
		d = t
		goto e
	}
	if c == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	O = 0
	Fn8929(m, O, 2, 8454616, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = -1
	goto h
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, as, b, at, au, av, F, r, G, aw, H, I, h, i, j, J int32
	var n, k, ax, ay, l, K, L, az, g, N, O, P, s, t, Q, aA int32
	var R, aB, S, u, T, v, aC, aD, aE, aF, aG, w, U, V, x, y int32
	var W, aH, X, aI, Y, z, Z, A, aJ, aa, ab, ac, B, C, ad, aK int32
	var ae, aL, af, D, ag, E, aM, aN, aO, aP, aQ, aR, aS, aT, d, e int32
	var c, f, ah, ai, aj, p, q, ak, al, am, an, ao, ap, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, aq, a4, a5, a6, a7, ar int32
	o = 0
	as = m.G0
	b = as - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	au = Fn9565(m, at, 8994909, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto h
	}
	ar = -1
i:
	m.G0 = b + 48
	return ar
a:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	H = -1
	I = 0
	h = H
	i = H
	j = o
	J = G
	n = aw
	k = o
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ax&4 != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	l = ay
	K = n + 24
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if L == 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	if l == 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	if L == 10 {
		goto m
	}
	g = n
n:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == 5 {
		goto o
	}
	w = N
p:
	if w == 6 {
		goto q
	}
	aa = w
r:
	if aa != 4 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	ab = l + 16
	ac = 8722431
	if ab == ac {
		goto s
	}
	B = ab
	C = ac
	ad = 4
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[34]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[34]))))
	if ae == af {
		goto u
	}
	E = ae - af
d:
	if E != 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aM != 4 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	d = h
	e = i
	c = 1
	f = aN
b:
	ah = J - 1
	if ah != 0 {
		I = l
		h = d
		i = e
		j = c
		J = ah
		n = K
		k = f
		goto j
	}
	if c != 0 {
		goto w
	}
	ai = 0
x:
	p = d
	q = e
	ak = c
	al = f
	am = ai
y:
	if 0 <= p {
		goto z
	}
	an = 2
A:
	ao = 0
	if ao <= q {
		goto B
	}
	ap = ao
C:
	Fn5445(m, b+24, am+an+ap, 9042721, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5485(m, b+24, aV, aW, l1, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5483(m, b+24, aY, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ak != 0 {
		goto D
	}
E:
	if 0 <= p {
		goto F
	}
G:
	aq = 0
	if aq <= q {
		goto H
	}
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a7
	ar = aq
	goto i
c:
	aj = -1
	p = aj
	q = aj
	ak = o
	al = o
	am = 0
	goto y
k:
	l = I
	K = n + 16
	goto l
m:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	g = az + 8
	goto n
o:
	O = l + 16
	P = 8456596
	if O == P {
		goto I
	}
	s = O
	t = P
	Q = 5
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[34]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[34]))))
	if R == S {
		goto K
	}
	v = R - S
f:
	if v == 0 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = aG
	goto p
I:
	v = 0
	goto f
M:
	v = 0
	goto f
K:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto J
	}
	goto M
L:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC == 4 {
		goto N
	}
	aE = Fn11642(m, g, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
	e = i
	c = j
	f = k
	goto b
N:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aD
	e = i
	c = j
	f = k
	goto b
v:
	aS = Fn11642(m, g, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = h
	e = i
	c = 1
	f = aS
	goto b
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aO == 4 {
		goto P
	}
	aQ = Fn11642(m, g, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = h
	e = aQ
	c = j
	f = k
	goto b
q:
	U = l + 16
	V = 8686221
	if U == V {
		goto Q
	}
	x = U
	y = V
	W = 6
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[34]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[34]))))
	if X == Y {
		goto S
	}
	A = X - Y
g:
	if A == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = aJ
	goto r
Q:
	A = 0
	goto g
T:
	A = 0
	goto g
S:
	z = 1
	Z = W - z
	if Z != 0 {
		x = x + z
		y = y + z
		W = Z
		goto R
	}
	goto T
s:
	E = 0
	goto d
U:
	E = 0
	goto d
u:
	D = 1
	ag = ad - D
	if ag != 0 {
		B = B + D
		C = C + D
		ad = ag
		goto t
	}
	goto U
P:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	d = h
	e = aP
	c = j
	f = k
	goto b
w:
	ai = 2
	goto x
z:
	an = 4
	goto A
B:
	ap = 2
	goto C
D:
	Fn5446(m, b+24, 9087204, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn5481(m, b+24, al)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto E
F:
	Fn5446(m, b+24, 9024139, 5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn5481(m, b+24, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto G
H:
	Fn5446(m, b+24, 9075430, 6)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn5481(m, b+24, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, aU, b, c, O, aV, P, d, aW, Q, aX, r, R, S, s, t int32
	var T, U, aY, V, W, X, Y, Z, aa, ab, e, f, ac, ad, aZ, ae int32
	var af, a0, ag, ah, a1, ai, aj, a2, ak, al, u, a3, w, am, a4, an int32
	var a5, a6, x, ao, ap, a7, a8, n, aq, k, h, ar, as, a9, at, o int32
	var au, ba, av, aw, y, z, ax, bb, ay, bc, az, A, aA, B, aB, bd int32
	var aC, aD, C, D, aE, be, aF, bf, aG, E, aH, F, bg, aI, bh, aJ int32
	var aK, G, H, aL, bi, aM, bj, aN, I, aO, J, i, j, aP, K, p int32
	var L, bk, bl, q, bm, bn, bo, bp, g, bq, br, aQ, bs, aR, bt, bu int32
	var bv, bw, N, aS, bx, aT, by, bz, bA, v int32
	var bB, bC, bD, bE, bF int64
	l = 0
	aU = m.G0
	b = aU - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= c {
		goto k
	}
l:
	Fn9522(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = -1
c:
	m.G0 = b + 16
	return v
m:
	P = -1
	d = Fn9498(m, c, 16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if uint32(aX) < uint32(c) {
		u = -1
		goto d
	}
	r = 0
	if c == r {
		u = r
		goto d
	}
	R = Q + 48
	S = c & 3
	if S == 0 {
		goto n
	}
	s = d
	t = R
	T = S
o:
	bB = *(*int64)(unsafe.Add(a, uint32(t)))
	U = 8
	aY = *(*int32)(unsafe.Add(a, uint32(t+U)))
	*(*int32)(unsafe.Add(a, uint32(s+U))) = aY
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	V = 16
	W = t + V
	X = s + V
	Y = T - 1
	if Y != 0 {
		s = X
		t = W
		T = Y
		goto o
	}
	Z = X
	aa = W
	ab = c & -4
p:
	if uint32(c) < 4 {
		u = r
		goto d
	}
	e = Z
	f = aa
	ac = ab
q:
	bC = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(f+ad)))
	*(*int32)(unsafe.Add(a, uint32(e+ad))) = aZ
	*(*int64)(unsafe.Add(a, uint32(e))) = bC
	ae = 16
	bD = *(*int64)(unsafe.Add(a, uint32(f+ae)))
	af = 24
	a0 = *(*int32)(unsafe.Add(a, uint32(f+af)))
	*(*int32)(unsafe.Add(a, uint32(e+af))) = a0
	*(*int64)(unsafe.Add(a, uint32(e+ae))) = bD
	ag = 32
	bE = *(*int64)(unsafe.Add(a, uint32(f+ag)))
	ah = 40
	a1 = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+ag))) = bE
	ai = 48
	bF = *(*int64)(unsafe.Add(a, uint32(f+ai)))
	aj = 56
	a2 = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a2
	*(*int64)(unsafe.Add(a, uint32(e+ai))) = bF
	ak = -64
	al = ac - 4
	if al != 0 {
		e = e - ak
		f = f - ak
		ac = al
		goto q
	}
	u = r
d:
	if u == -1 {
		goto r
	}
	if O == 2 {
		goto s
	}
	ap = c
t:
	K = ap
	p = l
	L = l
u:
	Fn5445(m, b, K+L&1+base.B2i32(p != 0), 9126266, 6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bl == 6 {
		goto v
	}
	bo = Fn11655(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = bo
f:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn5485(m, b, g+16, bq, l1, l4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aQ&64 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = bs - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto e
	}
	if aQ&128 != 0 {
		goto w
	}
	Fn9443(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
e:
	if p != 0 {
		goto x
	}
y:
	if L&1 != 0 {
		goto z
	}
g:
	N = d + 16
	aS = K - 1
A:
	Fn5483(m, b, N, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aT = aS - 1
	if aT != 0 {
		N = N + 16
		aS = aT
		goto A
	}
	Fn9443(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bA
	v = 0
	goto c
k:
	O = base.I32_rem_u_s(c, int32(3))
	if O != 0 {
		goto m
	}
	goto l
a:
	return 0
n:
	Z = d
	aa = R
	ab = c
	goto p
r:
	Fn9443(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	v = P
	goto c
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	n = a8
	aq = ao
	k = l
	h = l
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	switch ar {
	case 0:
		i = k
		j = h
		goto b
	default:
		at = ar
		o = n
	case 10:
		goto D
	}
E:
	if at&255 != 6 {
		i = k
		j = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ba != 2 {
		i = k
		j = h
		goto b
	}
	av = au + 16
	aw = 9014332
	if av == aw {
		goto F
	}
	y = av
	z = aw
	ax = 2
G:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[34]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[34]))))
	if ay == az {
		goto H
	}
	B = ay - az
h:
	if B != 0 {
		goto I
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	i = bg + 16
	j = h
b:
	aP = aq - 1
	if aP != 0 {
		n = n + (a7<<1&8 ^ 24)
		aq = aP
		k = i
		h = j
		goto C
	}
	K = w
	p = i
	L = j
	goto u
s:
	w = c - 1
	am = d + w<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if a4 != 7 {
		goto K
	}
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ao != 0 {
		goto B
	}
	ap = w
	goto t
K:
	an = 0
	Fn8929(m, an, 2, 8782105, an)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	v = P
	goto c
D:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	at = a9
	o = as + 8
	goto E
L:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if bh != 2 {
		i = k
		j = h
		goto b
	}
	aJ = aI + 16
	aK = 9094582
	if aJ == aK {
		goto M
	}
	G = aJ
	H = aK
	aL = 2
N:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[34]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[34]))))
	if aM == aN {
		goto O
	}
	J = aM - aN
i:
	i = k
	j = base.B2i32(J == 0) | h
	goto b
F:
	B = 0
	goto h
P:
	B = 0
	goto h
H:
	A = 1
	aA = ax - A
	if aA != 0 {
		y = y + A
		z = z + A
		ax = aA
		goto G
	}
	goto P
I:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bd != 2 {
		i = k
		j = h
		goto b
	}
	aC = aB + 16
	aD = 9014112
	if aC == aD {
		goto Q
	}
	C = aC
	D = aD
	aE = 2
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[34]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[34]))))
	if aF == aG {
		goto S
	}
	F = aF - aG
j:
	if F != 0 {
		goto L
	}
	goto J
Q:
	F = 0
	goto j
T:
	F = 0
	goto j
S:
	E = 1
	aH = aE - E
	if aH != 0 {
		C = C + E
		D = D + E
		aE = aH
		goto R
	}
	goto T
M:
	J = 0
	goto i
U:
	J = 0
	goto i
O:
	I = 1
	aO = aL - I
	if aO != 0 {
		G = G + I
		H = H + I
		aL = aO
		goto N
	}
	goto U
v:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bm&64 != 0 {
		g = q
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bn + 1
	g = q
	goto f
w:
	Fn28045(m, g)
	a = m.M
	goto e
x:
	bu = Fn28022(m, p)
	a = m.M
	Fn5446(m, b, p, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto y
z:
	Fn5446(m, b, 9094582, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, F, b, G, o, H, I, J, g, p, h, j, q, K, L, N int32
	var k, l, O, r, s, t, u, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, v, ae, c, w, i, x, af, ag, ah, y int32
	var z, e, A, ai, aj, f, ak, B, al, am, C, D, an, ao, E, ap int32
	var aq, n int32
	d = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(d)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 54
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 55
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	o = -1
	H = Fn9565(m, G, 8994736, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		n = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p == 0 {
		n = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= h {
		goto d
	}
e:
	q = 0
	Fn8929(m, q, 2, 8768082, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = N
	l = L
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	r = 1
	if l&r != 0 {
		goto f
	}
	s = 2
g:
	t = 0
	if t < k {
		goto h
	}
	u = t
i:
	Fn5445(m, b - -64, O|p<<(uint(r)%32)+u+2, 9126251, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5485(m, b - -64, Q, R, l1, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	if T == 1 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < V {
		goto l
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5446(m, b - -64, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v != 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	n = 0
b:
	m.G0 = b + 80
	return n
a:
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if h != 0 {
		k = h
		l = j
		goto c
	}
	if j&1 == 0 {
		k = h
		l = j
		goto c
	}
	goto e
f:
	s = 3
	goto g
h:
	u = s
	goto i
j:
	Fn5446(m, b - -64, 9079569, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	Fn5446(m, b - -64, 9075430, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if X == 1 {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5481(m, b - -64, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
p:
	Fn5446(m, b - -64, 8388719, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ae
	w = v
	i = 0
	x = d
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if af&4 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = ah
	z = i
	e = ag
	A = c + 24
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai != 0 {
		goto u
	}
v:
	E = w - 1
	if E != 0 {
		c = A
		w = E
		i = z
		x = e
		goto r
	}
	goto o
s:
	y = i
	z = i + 1
	e = x
	A = c + 16
	goto t
u:
	aj = m.G0
	f = aj - 144
	m.G0 = f
	if e != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	B = f + 16
	al = Fn9116(m, B, 128, 8890537, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = B
	D = al
x:
	Fn5446(m, b - -64, C, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = f + 144
	Fn5483(m, b - -64, c, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto v
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = e + 16
	D = ak
	goto x
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, X, b, i, Y, n, Z, aa, q, r, ab, s, o, ac, ad, t int32
	var u, ae, v, w, x, y, z, A, af, e, B, C, D, E, F, ag int32
	var f, p, ah, G, H, ai, aj, ak, g, d, h, I, J, al, am, an int32
	var ao, K, ap, aq, ar, L, N, as, at, au, O, av, aw, P, ax, ay int32
	var az, Q, R, j, k, l, S, T, U, V, aA, W int32
	c = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto i
	}
	n = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	q = 1
	r = Fn9547(m, n, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		Q = n
		R = q
		goto e
	}
	s = r
k:
	o = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto l
	}
	t = 2
	u = Fn9547(m, o, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u == 0 {
		Q = o
		R = t
		goto e
	}
	v = u
m:
	if i == 2 {
		goto n
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if w == 3 {
		e = 1
		goto f
	}
	x = 2
	if w != x {
		goto o
	}
	e = 0
f:
	if uint32(i) < 4 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if B == 3 {
		f = 1
		goto g
	}
	C = 2
	if B != C {
		goto q
	}
	f = 0
g:
	if i != 5 {
		goto r
	}
	p = l0 + 112
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ah == 4 {
		goto s
	}
	H = 5
	ai = Fn9553(m, p, b+12, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = ak
	d = e
	h = f
b:
	if 0 <= g {
		goto u
	}
	I = 4
v:
	if d != 0 {
		goto w
	}
	J = 4
x:
	Fn5445(m, b+16, J, 9078123, 5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn5486(m, b+16, s, l1, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h != 0 {
		goto y
	}
	Fn5446(m, b+16, 9075430, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
z:
	if d != 0 {
		goto A
	}
	K = 9156951
B:
	Fn5446(m, b+16, K, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn5484(m, b+16, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	N = base.B2i32(ar < L)
	if N|(d^1) == L {
		goto C
	}
	if N == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 5 {
		goto c
	}
	P = 0
	Fn8929(m, P, 2, 9213673, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = az
	W = 0
E:
	m.G0 = b + 32
	return W
h:
	Fn9530(m, V, T, 0, U, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = -1
	goto E
i:
	Fn9529(m, 2, 5)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		S = c
		T = c
		U = c
		V = 1
		goto h
	}
a:
	return 0
d:
	S = j
	T = k
	U = l
	V = 9
	goto h
e:
	j = Q
	k = R
	l = 4
	goto d
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	s = aa
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	v = ad
	goto m
n:
	g = -1
	d = c
	h = c
	goto b
o:
	y = 3
	z = l0 + 80
	A = Fn9550(m, z, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A == 2 {
		j = z
		k = y
		l = x
		goto d
	}
	e = base.B2i32(A != 0)
	goto f
p:
	g = -1
	d = e
	h = c
	goto b
q:
	D = 4
	E = l0 + 96
	F = Fn9550(m, E, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if F == 2 {
		j = E
		k = D
		l = C
		goto d
	}
	f = base.B2i32(F != 0)
	goto g
r:
	g = -1
	d = e
	h = f
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	g = G
	d = e
	h = f
	goto b
t:
	j = p
	k = H
	l = 0
	goto d
u:
	I = 6
	goto v
w:
	J = I
	goto x
y:
	Fn5446(m, b+16, 9122232, 5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
A:
	K = 8388719
	goto B
C:
	Fn5446(m, b+16, 9028236, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
D:
	O = 0
	Fn8929(m, O, 2, 8759234, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, L, w, N, O, P, g, Q, R, x, S, T, U, V, i int32
	var f, W, y, X, l, n, z, A, B, j, C, k, D, E, Y, Z int32
	var c, o, aa, ab, p, ac, ad, F, G, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, d, ay int32
	var e, az, q, r, I, aA, aB, aC, s, aD, J, t, u, aE, K, v int32
	var aF int32
	var aG, aH, aI int64
	_, _ = am, at
	h = m.G0
	b = h + -64
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if L != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 7 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(V)+16))
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	if i != f {
		goto i
	}
j:
	E = 8586046
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn8929(m, 0, 8192, 8506763, h+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if Z != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o == 25552520 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if af == 2075 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	am = Fn10008(m, al, 0, 9035970, h+-48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
g:
	w = 0
	Fn11878(m, w, 8905544, w)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto c
	}
b:
	return
a:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ay&-50331649 | d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != -1 {
		goto o
	}
p:
	Fn11805(m, h+-16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 1 {
		goto q
	}
	T = Fn11286(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	d = l3
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if x&65280 == 0 {
		d = l3
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	d = l3
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if W&1 != 0 {
		goto r
	}
	B = i
s:
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(j == f)
	if j == f {
		k = C
		goto d
	}
	if j != 0 {
		B = j
		goto s
	}
	k = C
d:
	D = k
t:
	if D == 0 {
		E = 8492397
		goto k
	}
	goto j
r:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = X
	n = y - 1
v:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(z == f)
	if z == f {
		k = A
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto v
	}
	k = A
	goto d
u:
	D = 0
	goto t
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	if l4 != 0 {
		goto w
	}
	p = l3
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == ac {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = p | 33554432
	if F&65280 == 0 {
		d = G
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	d = G
	goto a
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c-32))))
	p = ab
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	d = p | 16777216
	goto a
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if ap&16 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	if H&65280 == 0 {
		d = l3
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	d = l3
	goto a
m:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if ag == 0 {
		goto z
	}
	goto n
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[41]))
	at = Fn10008(m, as, 0, 9036027, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
o:
	az = *(*int32)(unsafe.Add(a, _consts[42]))
	q = az + e*12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 4294967293 < uint32(r-1) {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+10)))
	if I == 255 {
		goto e
	}
	aA = I - 1
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(aA)
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e != aB {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	if aC-1 == e {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto p
B:
	Fn11284(m, e)
	a = m.M
	goto C
D:
	s = 0
	if e == s {
		v = s
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[42]))
	J = 12
	t = e
	u = aD + e*J - J
F:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != 0 {
		goto G
	}
	K = t - 1
	if K != 0 {
		t = K
		u = u - 12
		goto F
	}
	v = s
f:
	*(*int32)(unsafe.Add(a, _consts[43])) = v
	goto E
G:
	v = t
	goto f
}
func Fn6866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, g, R, S, T, s, U, k, d, f, h, b, i, V, j, W int32
	var t, u, l, v, w, x, y, c, e, z, A, B, C, n, X, Y int32
	var Z, o, aa, D, E, F, G, p, H, I, J, q, ab, K, r, ac int32
	var L, N, ad, ae, af, O, P int32
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	S = Fn9565(m, R, 8720096, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s < 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k - 12
	f = k - 8
	h = k - 16
	b = s
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == i {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= V {
		P = b
		goto d
	}
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	if b == 0 {
		goto j
	}
	if i < b {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	J = 4
	q = b << (uint(J) % 32)
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	K = i<<(uint(J)%32) - q
	r = ab + q
l:
	Fn11805(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = 16
	N = K - L
	if N != 0 {
		K = N
		r = r + L
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = Fn9491(m, ad, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
e:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	if O != b {
		b = O
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = g + 16
	return
a:
	return
g:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	P = -1
	goto d
i:
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	j = Fn9504(m, b, 16, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	t = b & 7
	if t != 0 {
		goto o
	}
	y = j
p:
	if uint32((b-1)&268435455) < 7 {
		goto c
	}
	c = y
q:
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(c+104))) = e
	*(*int32)(unsafe.Add(a, uint32(c+88))) = e
	*(*int32)(unsafe.Add(a, uint32(c+72))) = e
	*(*int32)(unsafe.Add(a, uint32(c+56))) = e
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	z = c + 128
	if z != j+b<<4 {
		c = z
		goto q
	}
	goto c
o:
	u = t
	l = j
r:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = v
	w = l + 16
	x = u - v
	if x != 0 {
		u = x
		l = w
		goto r
	}
	y = w
	goto p
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = i << 4
s:
	n = C - 16
	Fn11805(m, n+B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n != 0 {
		C = n
		goto s
	}
	Fn9443(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn9507(m, Z, b, 16, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != D {
		goto t
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto e
t:
	E = 4
	F = D << (uint(E) % 32)
	G = b<<(uint(E)%32) - F
	p = o + F + 8
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	H = 16
	I = G - H
	if I != 0 {
		G = I
		p = p + H
		goto u
	}
	goto f
	goto f
}
func Fn7218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, ag, H, j, I, ah, J, K, L, N, O, P, ai, k, aj int32
	var ak, Q, al, l, R, am, b, q, S, r, an, T, ao, U, n, s int32
	var V, d, o, ap, W, X, Y, aq, e, t, ar, as, at, Z, aa, h int32
	var au, av, u, ab, aw, i, ac, v, ax, ay, az, p, ad, f, aA, w int32
	var aB, aC, aD, aE, aF, aG, c, aH, g, x, aI, y, aJ, ae, aK, z int32
	var A, af, B, C, D, E, aL int32
	var aM int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto k
	}
	j = l0 + 48
	I = 9
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 7 {
		goto l
	}
	J = 1
	if F == J {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 3 {
		k = J
		goto d
	}
	L = 2
	if K == L {
		goto c
	}
	N = 2
	O = l0 - -64
	P = Fn9550(m, O, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if P == 2 {
		B = O
		C = N
		D = I
		E = L
		goto b
	}
	k = base.B2i32(P != 0)
d:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	Q = Fn11264(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k != 0 {
		goto e
	}
	if R&4 == 0 {
		goto e
	}
	Fn11270(m, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if r == 0 {
		h = q
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 4
	ao = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = ao + r<<(uint(T)%32)
	n = an + q<<(uint(T)%32)
	s = q
	V = r
m:
	d = U - 16
	o = 1 - V
n:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch ap {
	case 0:
		goto o
	default:
	case 10:
		goto p
	}
	e = d
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ar != 0 {
		goto q
	}
	Z = t
r:
	aM = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	aa = s + 1
	if o != 0 {
		U = d
		n = n + 16
		s = aa
		V = 0 - o
		goto m
	}
	h = aa
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av + (h - au)
	return
b:
	Fn9530(m, D, C, 0, E, B)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
k:
	G = 1
	Fn9529(m, G, 2)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		H = 0
		B = H
		C = H
		D = G
		E = 0
		goto b
	}
a:
	return
l:
	B = j
	C = 1
	D = I
	E = 6
	goto b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != 0 {
		goto s
	}
t:
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aq != 1 {
		e = d
		goto g
	}
	e = Y + 8
	goto g
o:
	W = 1
	X = o + W
	if X != W {
		d = d - 16
		o = X
		goto n
	}
	h = s
	goto f
q:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = at
	goto r
s:
	ab = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i = aw + u*(R<<(uint(ab)%32)&8^24)
	ac = 0
	v = u - ab
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ax&4 != 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i-4)))
	az = *(*int32)(unsafe.Add(a, uint32(i-8)))
	p = ay
	ad = az
	f = i - 24
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aA != 0 {
		goto x
	}
y:
	af = v - 1
	if af != -1 {
		i = f
		ac = p
		v = af
		goto u
	}
	goto t
v:
	p = ac
	ad = v
	f = i - 16
	goto w
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto z
	}
	if k != 0 {
		goto A
	}
	aF = Fn11309(m, w, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aF
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aH == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI != 10 {
		goto B
	}
	if x != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if ae&65280 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aK
	A = y
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
i:
	goto y
z:
	aB = Fn11292(m, w, p, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto h
A:
	aD = Fn11307(m, w, ad, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto h
B:
	z = x
	A = g
	goto j
C:
	z = x
	A = g
	goto j
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, ap, b, r, aq, ar, as, at, D, E, s, t, F, au, u, g int32
	var av, G, H, aw, I, J, ax, ay, az, K, c, aA, L, aB, aC, aD int32
	var v, N, aE, O, P, d, j, aF, aG, aH, e, h, Q, R, aI, S int32
	var aJ, T, f, U, w, V, aK, W, x, X, aL, Y, y, Z, k, l int32
	var aM, aa, aN, aO, ab, z, ac, A, n, aP, aQ, ad, aR, aS, ae, aT int32
	var aU, aV, aW, B, af, aX, i, ag, aY, aZ, a0, ah, a1, ai, a2, aj int32
	var ak, o, a3, a4, al, C, p, a5, a6, am, a7, a8, an, a9, ba, bb int32
	var bc, ao int32
	_, _ = aV, bb
	q = 0
	ap = m.G0
	b = ap - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	as = Fn9565(m, r, 9227550, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == -1 {
		goto d
	}
	D = 0
	if l2 != 0 {
		goto l
	}
	E = 5646
m:
	s = base.B2i32(l2 != D)
	t = E
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F != 0 {
		goto o
	}
p:
	aB = Fn11261(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	O = q
	P = N
	d = aE
	j = q
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aF&4 != 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aG
	h = aH
	Q = j
	R = d + 24
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aI {
	case 0:
		goto c
	default:
		f = d
	case 10:
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto v
	}
	if 2 <= uint32(U) {
		goto w
	}
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 != 0 {
		goto y
	}
z:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = Fn11307(m, ba, h, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
c:
	ao = P - 1
	if ao != 0 {
		O = e
		P = ao
		d = R
		j = Q
		goto q
	}
d:
	m.G0 = b + 48
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25554304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25554256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	aq = Fn9565(m, r, 8773002, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == -1 {
		goto d
	}
	s = q
	t = 5645
	goto n
b:
	return
l:
	E = D
	goto m
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = 0
	g = au
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if av != 7 {
		goto B
	}
	L = u + 1
	if F != L {
		u = L
		g = g + 16
		goto A
	}
	goto p
B:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if G == 10 {
		goto C
	}
	I = g
	J = G
D:
	switch J&255 - 2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8, 9, 13, 15:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 14:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	default:
		K = 8710982
	}
T:
	c = K
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, u+1, 8678550, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto d
R:
	K = 8705109
	goto T
F:
	c = 8780740
	goto a
E:
	c = 8800673
	goto a
M:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c = 8493992
	goto a
Q:
	c = 8896023
	goto a
P:
	c = 8891287
	goto a
J:
	c = 8414685
	goto a
O:
	c = 8839066
	goto a
N:
	c = 8839331
	goto a
L:
	c = 8869551
	goto a
I:
	c = 8758555
	goto a
H:
	c = 8494133
	goto a
G:
	c = 8459864
	goto a
K:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c = az + 16
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = aw
	goto D
r:
	e = O
	h = j
	Q = j + 1
	R = d + 16
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ == 1 {
		goto U
	}
	T = d
V:
	f = T
	goto u
U:
	T = S + 8
	goto V
v:
	if 2 <= uint32(U) {
		goto W
	}
X:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aS != 0 {
		goto Y
	}
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = Fn11292(m, aU, e, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto c
W:
	w = 16
	V = 1
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	x = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(x+(X|aL)<<2)))
	if Y == -1 {
		goto ab
	}
	y = Y + x
	Z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Z == e {
		A = y
		goto g
	}
	k = y
	l = Z
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aM != X {
		goto e
	}
	if l == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aN {
		goto e
	}
	aO = Fn28009(m, l+16, e+16, aa)
	a = m.M
	if aO == 0 {
		A = k
		goto g
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ab == -1 {
		goto ad
	}
	z = ab + x
	ac = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ac != e {
		k = z
		l = ac
		goto ac
	}
	A = z
g:
	n = A
h:
	if n != 0 {
		goto ae
	}
af:
	ad = V + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ad) < uint32(aR) {
		w = w + 16
		V = ad
		goto aa
	}
	goto X
ab:
	n = 0
	goto h
ad:
	n = 0
	goto h
ae:
	if s != 0 {
		goto c
	}
	aP = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto c
	}
	goto af
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
	goto Z
w:
	B = 16
	af = 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = *(*int32)(unsafe.Add(a, uint32(aX+B)))
	ag = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aY&4 != 0 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+(a2|h)<<2)))
	if aj == -1 {
		C = ag
		goto f
	}
	ak = aj
ai:
	o = ak + ai
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a3 != h {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if a4 != 0 {
		goto i
	}
	p = o
j:
	if p != 0 {
		goto aj
	}
ak:
	am = af + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(am) < uint32(a7) {
		B = B + 16
		af = am
		goto ag
	}
	goto x
f:
	p = C
	goto j
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(h) < uint32(aZ) {
		goto al
	}
am:
	p = 0
	goto j
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = a0 + h<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if a1 != 0 {
		C = ah
		goto f
	}
	goto am
an:
	C = ag
	goto f
i:
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if al != -1 {
		ak = al
		goto ai
	}
	goto an
aj:
	if s != 0 {
		goto c
	}
	a5 = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto c
	}
	goto ak
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	goto z
}
func Fn7867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, X, aH, z, aI, aJ, Y, Z, aK, u, A, aL, aM, aa, ab, aN int32
	var l, ac, ad, ae, af, ag, aO, v, ah, n, o, c, b, aP, aQ, B int32
	var ai, aj, ak, aR, al, aS, C, p, aT, D, E, F, am, an, ao, G int32
	var ap, H, aq, I, aU, d, ar, e, J, f, as, at, au, h, K, w int32
	var aV, i, av, aW, aX, aw, aY, ax, L, N, O, P, ay, aZ, Q, az int32
	var R, g, q, a0, a1, aA, aB, a2, a3, aC, j, S, x, k, r, a4 int32
	var aD, a5, a6, s, t, a7, aE, a8, aF, aG, T, U, V, W, a9 int32
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X&-2 != 2 {
		goto i
	}
	z = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto j
	}
	Y = 1
	Z = Fn9547(m, z, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Z == 0 {
		aF = z
		aG = Y
		goto g
	}
	u = Z
k:
	A = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 6 {
		goto l
	}
	aa = 2
	ab = Fn9547(m, A, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ab == 0 {
		aF = A
		aG = aa
		goto g
	}
	l = ab
m:
	if X == 2 {
		v = 0
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 3 {
		v = 1
		goto d
	}
	ad = 2
	if ac != ad {
		goto n
	}
	v = 0
d:
	ah = 16
	n = l + ah
	o = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = u + ah
	b = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch b {
	case 0:
		x = c
		goto e
	case 1:
		goto o
	default:
	}
	if uint32(o) < uint32(b) {
		goto c
	}
	B = c + o
	if base.B2i32(1023 < uint32(o))&base.B2i32(9 <= uint32(b)) == 0 {
		goto p
	}
	I = 0
	aU = m.G0
	d = aU - 1024
	m.G0 = d
	ar = b - 1
	if uint32(B-c) <= uint32(ar) {
		goto q
	}
	e = b + 1
	J = -1024
r:
	f = d + J
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	as = J + 32
	if as != 0 {
		J = as
		goto r
	}
	at = 3
	au = b & at
	if uint32(at) <= uint32(ar) {
		goto s
	}
	N = I
t:
	O = b - N
	P = n + N
	ay = au
u:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(d+aZ<<2))) = O
	Q = 1
	az = ay - Q
	if az != 0 {
		O = O - Q
		P = P + Q
		ay = az
		goto u
	}
v:
	R = B - b
	if uint32(R) < uint32(c) {
		goto w
	}
	g = c
x:
	q = 0
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	if a0 != a1 {
		goto z
	}
	aA = q + 1
	if b != aA {
		q = aA
		goto y
	}
	j = g
b:
	m.G0 = d + 1024
	S = j
A:
	if S != 0 {
		x = S
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	Fn9530(m, W, U, 0, V, T)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
i:
	Fn9529(m, 2, 3)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		T = y
		U = y
		V = y
		W = 1
		goto f
	}
a:
	return
g:
	T = aF
	U = aG
	V = 4
	W = 9
	goto f
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	u = aJ
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	l = aM
	goto m
B:
	v = base.B2i32(ag != 0)
	goto d
n:
	ae = 3
	af = l0 + 80
	ag = Fn9550(m, af, ae)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ag != 2 {
		goto B
	}
	T = af
	U = ae
	V = ad
	W = 9
	goto f
e:
	k = x - c
	if v != 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	s = a6 - k
	t = Fn9490(m, s&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aE = t + 16
	if s != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+s))) = uint8(a8)
	return
o:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	aQ = Fn28008(m, c, aP, o)
	a = m.M
	S = aQ
	goto A
p:
	if o-b < 0 {
		goto c
	}
	ai = b - 2
	aj = B - b
	ak = 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	al = b - ak
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n+al))))
	C = c
F:
	p = Fn28008(m, C, aR, aj+ak-C)
	a = m.M
	if p == 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+al))))
	if aT == aS {
		goto G
	}
H:
	aq = p + 1
	if uint32(aq) <= uint32(aj) {
		C = aq
		goto F
	}
	goto c
G:
	D = 0
	if ai == D {
		H = D
		goto h
	}
	E = l + 17
	F = p + 1
	am = ai
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if an == ao {
		goto J
	}
	H = an - ao
h:
	if H == 0 {
		x = p
		goto e
	}
	goto H
J:
	G = 1
	ap = am - G
	if ap != 0 {
		E = E + G
		F = F + G
		am = ap
		goto I
	}
	H = D
	goto h
q:
	j = I
	goto b
s:
	h = b
	K = I
K:
	w = n + K
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	i = 2
	*(*int32)(unsafe.Add(a, uint32(d+aV<<(uint(i)%32)))) = h
	av = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+av))))
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(i)%32)))) = h - av
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w+i))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<(uint(i)%32)))) = h - i
	aw = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w+aw))))
	*(*int32)(unsafe.Add(a, uint32(d+aY<<(uint(i)%32)))) = h - aw
	ax = 4
	L = K + ax
	if b&-4 != L {
		h = h - ax
		K = L
		goto K
	}
	if au == 0 {
		goto v
	}
	N = L
	goto t
w:
	j = 0
	goto b
L:
	j = aB
	goto b
z:
	if b == q {
		goto M
	}
	aB = 0
	if g == R {
		j = aB
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+a2<<2)))
	aC = g + a3
	if uint32(aC) <= uint32(R) {
		g = aC
		goto x
	}
	goto L
M:
	j = g
	goto b
C:
	r = Fn9490(m, k&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aD = r + 16
	if k != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aD))) = uint8(a5)
	return
N:
	base.MemoryCopy(m, aD, c, k)
	goto O
D:
	base.MemoryCopy(m, aE, x, s)
	goto E
}
func Fn8545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, b, n, x, y, z, o, g, A, p, B, C, D, E, F int32
	var G, H, I, q, h, J, K, L, N, i, O, r, P, Q, R, S int32
	var T, U, V, d, s, c, W, t, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, u, ak int32
	var al, am, e, v, j, k, f, an, ao int64
	_, _, _ = Z, ad, ag
	l = 0
	w = m.G0
	b = w - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	G = Fn9565(m, n, 8709958, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I-32)))
	if q != 0 {
		goto f
	}
g:
	Fn11882(m, 8491047, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O <= 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 <= r {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = Fn27643(m, i, S+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
k:
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = Fn9493(m, 1, s, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = c + 16
	e = 0
m:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	if uint64(e) < uint64(v) {
		goto n
	}
	f = e
o:
	if 0 <= f {
		goto p
	}
q:
	Z = Fn8543(m, d, b+44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn8929(m, 0, 2, 8569768, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn27633(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	x = Fn9565(m, n, 8709973, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(z-32)))
	if o != 0 {
		goto r
	}
s:
	Fn11882(m, 8491047, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if B == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = Fn27730(m, g, p+16, D, b - -64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g != 0 {
		goto t
	}
	goto s
u:
	Fn9543(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
v:
	al = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = Fn27731(m, h, al, K, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h != 0 {
		goto v
	}
	goto g
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(am)
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn27644(m, i, base.I64_extend_i32_u(r), P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	j = Fn27646(m, d, t+base.I32_wrap_i64(e), v-e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j < 0 {
		goto w
	}
	k = j + e
x:
	if 0 < j {
		e = k
		goto m
	}
	f = k
	goto o
w:
	k = -1
	goto x
d:
	ag = Fn27633(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f == 0 {
		goto y
	}
	u = base.I32_wrap_i64(f)
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if f != an {
		goto d
	}
	ao = Fn27646(m, d, b+44, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= ao {
		goto d
	}
	goto q
y:
	Fn9443(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	goto b
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, c, G, d, H, I, J, K, L, e, N int32
	var f, O, g, P, Q, R, S, T, h, U, i, V, j, W, X, Y int32
	var Z, aa, k, ab, l, ac, n, ad, ae, af, ag, ah, o, ai, p, aj int32
	var q, ak, al, am, an, ao, r, ap, s, aq, t, ar, as, at, au, av int32
	var u, aw, ax, v, w, x, y, ay, az, z, b, aA int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	switch l1 - 203 {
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
	case 6:
		goto k
	default:
	}
	switch l1 {
	case 0:
		goto l
	default:
		z = 1
	case 11:
		goto m
	case 21:
		goto n
	}
o:
	b = z
b:
	aA = m.G0
	m.G0 = aA + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 0
	goto o
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	goto c
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == v {
		goto p
	}
	x = 0
q:
	if w == 1 {
		goto r
	}
	y = x
s:
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = y
	b = 0
	goto b
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	if t != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
	u = 0
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = u
	b = 0
	goto b
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if q != 0 {
		goto x
	}
y:
	if l2 != 0 {
		goto z
	}
	r = 0
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = r
	b = 0
	goto b
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if n != 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	o = 0
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = o
	b = 0
	goto b
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if j != 0 {
		goto F
	}
G:
	if l2 != 0 {
		goto H
	}
	k = 0
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = k
	b = 0
	goto b
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if g != 0 {
		goto J
	}
K:
	if l2 != 0 {
		goto L
	}
	h = 0
M:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = h
	b = 0
	goto b
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if d != 0 {
		goto N
	}
O:
	if l2 != 0 {
		goto P
	}
	e = 0
Q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = e
	b = 0
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = F
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = D
	goto c
N:
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[H].(func(*base.Module, int32, int32))(m, d, c&1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto O
	}
a:
	return 0
P:
	J = *(*int32)(unsafe.Add(a, _consts[45]))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, c&1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto Q
J:
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[P].(func(*base.Module, int32, int32))(m, g, f&1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto K
L:
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l2, f&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto M
F:
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[W].(func(*base.Module, int32, int32))(m, j, i&1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l2, i&1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
	goto I
B:
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, n, l&1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto C
D:
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l2, l&1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
	goto E
x:
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ak].(func(*base.Module, int32, int32))(m, q, p&1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l2, p&1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = an
	goto A
t:
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ar].(func(*base.Module, int32, int32))(m, t, s&1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[45]))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l2, s&1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = au
	goto w
p:
	x = v
	goto q
r:
	y = 1
	goto s
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, P, Q, u, at, R, c, i, au, S, v, j, T, p int32
	var av, U, V, q, w, W, k, x, l, d, y, z, aw, A, ax, B int32
	var ay, X, Y, az, r, C, Z, aa, ab, aA, g, aB, aC, aD, D, n int32
	var e, E, F, aE, G, aF, H, aG, ac, ad, aH, s, I, ae, af, J int32
	var aI, ag, aJ, aK, aL, aM, aN, ah, f, o, aO, ai, aP, aQ, aR, aS int32
	var t, aT, aj, aU, aV, aW, aX, ak, al, aY, aZ, am, K, L, an, ao int32
	var N, a0, O, h int32
	var ap, a1, aq int64
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if as&1 != 0 {
		goto j
	}
	P = 25635828
k:
	ap = int64(*(*int32)(unsafe.Add(a, uint32(P))))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Q + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	at = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = u + at
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R
	c = u
	i = R
l:
	if uint32(i) <= uint32(c) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = c + au
	v = Fn28008(m, S, 38, i-S)
	a = m.M
	if l2 != 0 {
		goto f
	}
	if v != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i - c
e:
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	if am != 0 {
		goto m
	}
	K = 0
n:
	if l2 != 0 {
		h = K
		goto b
	}
	if am != 0 {
		h = K
		goto b
	}
	L = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = an + 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == N {
		h = L
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = a0 - N
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = O
	if O == 0 {
		h = L
		goto b
	}
	base.MemoryCopy(m, ao, N, O)
	h = L
b:
	m.G0 = b + 32
	return h
j:
	P = 25636728
	goto k
o:
	h = -1
	goto b
f:
	if v != 0 {
		goto p
	}
	j = i
q:
	T = j - c
	p = Fn28008(m, c, 61, T)
	a = m.M
	if p == 0 {
		goto r
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(av)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = p + 1
	q = U
	w = p - U
	W = V
	k = j - V
s:
	if w != 0 {
		goto t
	}
	ab = q
u:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aA)
	g = Fn9500(m, W, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	if aC != 0 {
		goto v
	}
	if k != 0 {
		goto w
	}
	ag = 0
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, aJ, b+12, ag, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto y
	}
z:
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = j + base.B2i32(j != ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aq = a1 + 1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aq
	if uint64(ap) < uint64(aq) {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if aZ == 0 {
		c = al
		i = ak
		goto l
	}
B:
	goto o
p:
	j = v
	goto q
r:
	q = c
	w = T
	W = 9357320
	k = 0
	goto s
t:
	x = w
	l = q
	d = q
C:
	y = x - 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z == 43 {
		goto D
	}
	if uint32(y) < 2 {
		goto c
	}
	if z != 37 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ax = Fn27872(m, A)
	a = m.M
	if ax == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ay = Fn27872(m, B)
	a = m.M
	if ay == 0 {
		goto c
	}
	X = 6
	Y = 9
	az = int32(uint32(B)>>(uint(X)%32))*Y + (B&15 | (int32(uint32(A)>>(uint(X)%32))*Y+A)<<4)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(az)
	r = x - 3
	C = d + 2
g:
	Z = 1
	aa = l + Z
	if r != 0 {
		x = r
		l = aa
		d = C + Z
		goto C
	}
	ab = aa
	goto u
D:
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aw)
	r = y
	C = d
	goto g
c:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	r = y
	C = d
	goto g
a:
	return 0
v:
	Fn9443(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
w:
	if k != 0 {
		goto E
	}
	J = g
F:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
	ag = J - g
	goto x
E:
	D = k
	n = g
	e = g
G:
	E = D - 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 43 {
		goto H
	}
	if uint32(E) < 2 {
		goto d
	}
	if F != 37 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aF = Fn27872(m, G)
	a = m.M
	if aF == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aG = Fn27872(m, H)
	a = m.M
	if aG == 0 {
		goto d
	}
	ac = 6
	ad = 9
	aH = int32(uint32(H)>>(uint(ac)%32))*ad + (H&15 | (int32(uint32(G)>>(uint(ac)%32))*ad+G)<<4)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	s = D - 3
	I = e + 2
h:
	ae = 1
	af = n + ae
	if s != 0 {
		D = s
		n = af
		e = I + ae
		goto G
	}
	J = af
	goto F
H:
	aE = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aE)
	s = E
	I = e
	goto h
d:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	s = E
	I = e
	goto h
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 2 <= uint32(f) {
		goto I
	}
	if f == 0 {
		goto J
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[31])))
	t = aS
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aT&64 != 0 {
		goto K
	}
	aj = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9063(m, aN, b+16, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
I:
	o = Fn9493(m, f, 1, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ai = o + 16
	if f != 0 {
		goto M
	}
N:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ai))) = uint8(aP)
	t = o
	goto i
M:
	base.MemoryCopy(m, ai, ah, f)
	goto N
J:
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	t = aQ
	goto i
K:
	aj = 6
	goto L
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn8929(m, 0, 2, 9220555, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto B
m:
	K = -1
	goto n
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aG, c, aH, g, aI, e, E, aJ, aK, aL, aM, aN, r, aO, aP, aQ int32
	var p, aR, F, aS, s, d, aT, aU, G, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, H, a9, I, J, ba, bb, K, L, bc int32
	var bd, be, bf, bg, bh, bi, bj, N, bk, t, O, P, bl, l, bm, bn int32
	var bo, bp, bq, n, u, br, f, h, bs, bt, v, Q, w, R, S, T int32
	var U, x, V, W, X, Y, Z, aa, ab, ac, ad, y, i, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, o, z, aq, ar, bu, as, bv int32
	var at, au, A, av, j, B, aw, bw, ax, C, ay, bx, az, D, aA, k int32
	var aB, aC, by, aD, aE, aF, bz, q, b int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = aG + l2*28
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = aH + l2*36
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l3 == aI {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bd != l3 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch be - 22 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	b = 0
b:
	return b
g:
	e = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch E - 22 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto k
	default:
	}
	switch E - 68 {
	case 0:
		goto l
	default:
		goto a
	case 3:
		b = e
		goto b
	}
j:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bb != 8 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if K == 0 {
		b = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 0 {
		b = e
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K+L*24))))
	if bc&128 == 0 {
		goto a
	}
	b = e
	goto b
k:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch a4 - 1 {
	case 0:
		goto m
	default:
		goto a
	case 7:
		goto n
	}
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch aJ {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	s = 0
f:
	d = s
q:
	if d == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if aU != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+240))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+64))
	if aV != 7274 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aW != 7275 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a3&4179 != 4096 {
		goto a
	}
	b = e
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if aR&16 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if F&2 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aS&15 - 1 {
	case 0:
		s = p
		goto f
	default:
		goto c
	case 2:
		goto r
	}
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aK&2 != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aM + aN<<4
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aO != 6 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aQ = Fn9414(m, l4, l0, aP)
	a = m.M
	d = aQ
	goto q
s:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aL
	goto t
r:
	if F&32 != 0 {
		s = p
		goto f
	}
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if I == 0 {
		b = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 0 {
		b = e
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I+J*24))))
	if ba&128 == 0 {
		goto a
	}
	b = e
	goto b
m:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if a5&2 != 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = a7 + a8<<4
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a9 != 7 {
		goto a
	}
	b = e
	goto b
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = a6
	goto v
i:
	l = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bm == l {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aE == 0 {
		b = l
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF < 0 {
		b = l
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+aF*24)))
	q = bz
e:
	if q&7 != 0 {
		b = l
		goto b
	}
	goto a
h:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	switch bf - 1 {
	case 0:
		goto x
	default:
		goto a
	case 7:
	}
	t = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if O == 0 {
		b = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P < 0 {
		b = t
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O+P*24))))
	if bl&128 == 0 {
		goto a
	}
	b = t
	goto b
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bg&2 != 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bi + bj<<4
z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bk != 7 {
		goto a
	}
	b = 1
	goto b
y:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bh
	goto z
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bn&2 != 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bp + bq<<4
B:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch u - 7 {
	case 0:
		goto C
	default:
	case 4:
		b = l
		goto b
	}
	aC = int32(1) << (uint(u) % 32)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if by != 0 {
		q = aC
		goto e
	}
	if u == 6 {
		goto D
	}
	aD = aC
E:
	q = aD
	goto e
C:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if br != 0 {
		goto F
	}
	f = -2147483520
G:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bs == 0 {
		goto H
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bt&4 != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ap == 0 {
		k = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	z = 24
	aq = ap * z
	ar = aq - z
	bu = base.I32_div_u_s(ar, z)
	if bu&1 != 0 {
		goto J
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if as != 0 {
		goto K
	}
	au = f
L:
	A = au
	av = o + 24
M:
	if uint32(ar) < 24 {
		k = A
		goto d
	}
	j = av
	B = A
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aw != 0 {
		goto O
	}
	C = B
P:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+32))))
	if ay != 0 {
		goto Q
	}
	D = C
R:
	aA = j + 48
	if aA != o+aq {
		j = aA
		B = D
		goto N
	}
	k = D
d:
	aB = k
S:
	q = aB
	goto e
A:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bo
	goto B
F:
	f = -1073741696
	goto G
H:
	aB = f | 536870912
	goto S
I:
	v = f | 2097152
	Q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Q == 0 {
		k = v
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	R = 4
	S = Q << (uint(R) % 32)
	T = S - 16
	U = (int32(uint32(T)>>(uint(R)%32)) + 1) & 3
	if U == 0 {
		goto T
	}
	x = w
	V = U << 4
	W = v
U:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if X != 0 {
		goto V
	}
	Y = 0
W:
	Z = Y | W
	aa = 16
	ab = x + aa
	ac = V - aa
	if ac != 0 {
		x = ab
		V = ac
		W = Z
		goto U
	}
	ad = ab
	y = Z
X:
	if uint32(T) < 48 {
		k = y
		goto d
	}
	i = ad
	ae = y
Y:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+56))))
	if af != 0 {
		goto Z
	}
	ag = 0
aa:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+40))))
	if ah != 0 {
		goto ab
	}
	ai = 0
ac:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if aj != 0 {
		goto ad
	}
	ak = 0
ae:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if al != 0 {
		goto af
	}
	am = 0
ag:
	an = ag | (ai | (ak | (am | ae)))
	ao = i - -64
	if ao != w+S {
		i = ao
		ae = an
		goto Y
	}
	k = an
	goto d
T:
	ad = w
	y = v
	goto X
V:
	Y = int32(1024) << (uint(X) % 32)
	goto W
Z:
	ag = int32(1024) << (uint(af) % 32)
	goto aa
ab:
	ai = int32(1024) << (uint(ah) % 32)
	goto ac
ad:
	ak = int32(1024) << (uint(aj) % 32)
	goto ae
af:
	am = int32(1024) << (uint(al) % 32)
	goto ag
J:
	A = f
	av = o
	goto M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bv != 0 {
		goto ah
	}
	at = 4194304
ai:
	au = int32(int64(int32(1024)<<(uint(as)%32))|int64(at)) | f
	goto L
ah:
	at = 8388608
	goto ai
O:
	bw = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if bw != 0 {
		goto aj
	}
	ax = 4194304
ak:
	C = int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax)) | B
	goto P
aj:
	ax = 8388608
	goto ak
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if bx != 0 {
		goto al
	}
	az = 4194304
am:
	D = int32(int64(int32(1024)<<(uint(ay)%32))|int64(az)) | C
	goto R
al:
	az = 8388608
	goto am
D:
	aD = -2147483584
	goto E
}
func Fn9396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, o, p, c, q, r, P, Q, R, S, s, T, t, d, U, u int32
	var V, W, v, w, x, y, X, e, b, f, z, Y, g, A, Z, h int32
	var B, aa, ab, i, C, ac, j, D, ad, E, F, ae, af, k, G, ag int32
	var l, H, ah, I, n, J, ai, aj, ak, K, L, N int32
	O = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = O + l3<<5
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		goto b
	}
	c = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = l2 + int32(uint32(q)>>3)&536870908
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(P) | int64(int32(1)<<(uint(q)%32)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = W
e:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		c = w
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 0 <= x {
		goto f
	}
g:
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = *(*int32)(unsafe.Add(a, uint32(R+S*56)+20))
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	t = s
	d = 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(T+d)))
	if l3 == U {
		V = *(*int32)(unsafe.Add(a, uint32(c)+56))
		v = V + d
		goto e
	}
	u = t - 1
	if u != 0 {
		t = u
		d = d + 4
		goto h
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = x
i:
	b = X + e*36
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 <= f {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= g {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= h {
		goto n
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+e*28)+24)))
	if ab == 137 {
		goto p
	}
	F = e + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(ae) <= uint32(F) {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+F*28)+24)))
	if af != 137 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= k {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= l {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto a
	}
	n = I
u:
	J = l2 + int32(uint32(n)>>3)&536870908
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(ai) | int64(int32(1)<<(uint(n)%32)))
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if l3 != aj {
		goto v
	}
	L = 24
w:
	N = *(*int32)(unsafe.Add(a, uint32(L+b)))
	if 0 <= N {
		e = N
		goto i
	}
	goto g
j:
	z = l2 + int32(uint32(f)>>3)&536870908
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(Y) | int64(int32(1)<<(uint(f)%32)))
	goto k
l:
	A = l2 + int32(uint32(g)>>3)&536870908
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(Z) | int64(int32(1)<<(uint(g)%32)))
	goto m
n:
	B = l2 + int32(uint32(h)>>3)&536870908
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(aa) | int64(int32(1)<<(uint(h)%32)))
	goto o
p:
	i = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if 0 <= i {
		goto x
	}
y:
	j = *(*int32)(unsafe.Add(a, uint32(b-24)))
	if 0 <= j {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if 0 <= E {
		n = E
		goto u
	}
	goto a
x:
	C = l2 + int32(uint32(i)>>3)&536870908
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(int64(ac) | int64(int32(1)<<(uint(i)%32)))
	goto y
z:
	D = l2 + int32(uint32(j)>>3)&536870908
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(int64(ad) | int64(int32(1)<<(uint(j)%32)))
	goto A
q:
	G = l2 + int32(uint32(k)>>3)&536870908
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(ag) | int64(int32(1)<<(uint(k)%32)))
	goto r
s:
	H = l2 + int32(uint32(l)>>3)&536870908
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(ah) | int64(int32(1)<<(uint(l)%32)))
	goto t
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == l3 {
		goto B
	}
	K = 32
C:
	L = K
	goto w
B:
	K = 28
	goto C
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, X, u, v, h, Y, c, w, n, x, y, z, i, o, Z, aa int32
	var p, e, ab, A, ac, B, ad, C, D, q, ae, E, F, G, H, I int32
	var J, j, f, K, r, L, N, s, d, af, O, b, t, P, ag, ah int32
	var Q, ai, R, aj, ak, al, g, S, T, am, an, U, ao, ap, aq, ar int32
	var V, W, as, k int32
	l = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = 2
	h = int32(uint32(l5) >> 5)
	Y = *(*int32)(unsafe.Add(a, uint32(X+u*l4<<(uint(v)%32)+h<<(uint(v)%32))))
	if int32(uint32(Y)>>(uint(l5)%32))&1 == l {
		k = l
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c+l3*56)))
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if n == x {
		k = l
		goto a
	}
	y = l5 & 31
	z = c + l4*56
	i = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if i == 1 {
		goto b
	}
	if i == 0 {
		goto b
	}
	if l4 == n {
		goto d
	}
	o = n
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+24))
	p = 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2+p<<2)))
	if e == l3 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 2
	ac = *(*int32)(unsafe.Add(a, uint32(ab+e*u<<(uint(A)%32)+h<<(uint(A)%32))))
	if int32(uint32(ac)>>(uint(y)%32))&1 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o*56)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(c+e*56)+36))
	if B < ad {
		goto g
	}
	E = e
h:
	if E != o {
		goto c
	}
	return 0
a:
	return k
b:
	G = i << 2
	H = -8
	I = G + (G+4)&H
	J = I + 72
	j = (I + 76) & H
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(j) <= uint32(K-r) {
		goto i
	}
	L = j + 16
	N = K - f
	if uint32(N) < uint32(L) {
		goto j
	}
	s = N
k:
	d = Fn9490(m, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + d
	O = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = O + j
	b = O
m:
	if J != 0 {
		goto n
	}
o:
	t = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	P = l4 * 56
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P+ag)+20))
	Q = ah << 2
	if Q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = ai + P
	aj = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = 2
	S = ak + al*l4<<(uint(g)%32) + h<<(uint(g)%32)
	T = int32(1) << (uint(y) % 32)
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(T) | int64(am))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	U = an + l4<<(uint(g)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t + (aj<<(uint(g)%32)+4)&-8
	ap = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(ap) < uint32(g) {
		k = b
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = 2
	W = aq + ar*l4<<(uint(V)%32) + h<<(uint(V)%32)
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(int64(as) | int64(T))
	k = b
	goto a
d:
	o = x
	goto e
c:
	F = p + 1
	if F != i {
		p = F
		goto f
	}
	goto b
g:
	C = e
r:
	D = 56
	q = *(*int32)(unsafe.Add(a, uint32(c+C*D)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c+q*D)+36))
	if B < ae {
		C = q
		goto r
	}
	E = q
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = r + j
	b = r
	goto m
j:
	s = L
	goto k
l:
	return 0
n:
	base.MemoryFill(m, b, int32(0), J)
	goto o
p:
	base.MemoryFill(m, t, int32(255), Q)
	goto q
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, f, k, g, O, b, t, u, l, P, v, Q, d, h, R, w int32
	var n, x, S, T, U, y, V, z, i, W, A, B, e, X, Y, o int32
	var C, Z, p, aa, ab, ac, D, q, E, ad, ae, af, r, ag, s, F int32
	var G, H, I, J, j, ah, K, L, ai, aj, c, ak, al int32
	_ = X
	N = m.G0
	f = N - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if k != 0 {
		goto f
	}
g:
	Fn9440(m, 8904480)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9449(m, l0, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9440(m, 8904480)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(l2) < 2093057 {
		goto c
	}
	d = (l2 + u) & (0 - t)
	if b == d {
		goto j
	}
	if uint32(d) < uint32(b) {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e = d - b
	if base.B2i32(uint32(l) <= uint32(B))&base.B2i32(uint32(e) <= uint32(B-l)) != 0 {
		goto e
	}
	X = Fn9444(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(C&1 == 0)&base.B2i32(uint32(Z-p) < uint32(e)) != 0 {
		goto h
	}
	if base.B2i32(uint32(e) <= uint32(o-p))&base.B2i32(uint32(p) <= uint32(o)) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	if aa == 0 {
		goto l
	}
	D = C
m:
	if D != 0 {
		c = 0
		goto b
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if E == 0 {
		goto c
	}
	ad = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l1, b, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	r = af + e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ag + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(r) < uint32(F) {
		goto n
	}
	G = r
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < uint32(H) {
		goto p
	}
	I = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if J == 0 {
		c = l1
		goto b
	}
	j = J
r:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == ah {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if K != 0 {
		j = K
		goto r
	}
	c = l1
b:
	m.G0 = f + 16
	return c
f:
	g = k
t:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 == O {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if v != 0 {
		g = v
		goto t
	}
	goto g
u:
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	u = t - 1
	if u&b != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(b) <= uint32(l) {
		goto i
	}
	Fn9440(m, 8904480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	if uint32(b) < uint32(l3) {
		goto v
	}
	L = l3
w:
	ai = Fn9458(m, l0, l1, l2, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
j:
	h = k
x:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 == R {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w != 0 {
		h = w
		goto x
	}
	c = l1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	c = l1
	goto b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x == 0 {
		goto c
	}
	S = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, b, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	y = b - d
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = U - y
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V - y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		c = l1
		goto b
	}
	i = z
z:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == W {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if A != 0 {
		i = A
		goto z
	}
	c = l1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	c = l1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	Fn9447(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	D = ac
	goto m
n:
	G = F
	goto o
p:
	I = H
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	c = l1
	goto b
v:
	L = b
	goto w
}
func Fn9819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, C, X, i, Y, p, Z, D, j, d, aa, E, ab, q int32
	var r, F, G, H, k, I, l, J, ac, n, ad, K, ae, s, af, ag int32
	var c, t, ah, e, ai, aj, u, ak, v, w, al, L, x, y, z, N int32
	var O, P, A, Q, B, am, an, f, ao, ap, aq, ar, as, at, o, R int32
	var au, av, aw, g, ax, ay, az, h, S, aA, T, aB, U, aC, aD, aE int32
	var aF int32
	V = m.G0
	b = V - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 1 {
		goto i
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 8 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if j != d {
		goto j
	}
	n = D
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if K&65280 == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
a:
	m.G0 = b + 128
	return
i:
	C = 1
	Fn9529(m, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto a
	}
b:
	return
f:
	s = 0
	af = Fn9632(m, p, s, s, s, b+108, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&262144 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[50]))
	if ai != aj {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
	v = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if u != v {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11577(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aa&1 != 0 {
		goto o
	}
	H = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == d)
	if k == d {
		l = I
		goto e
	}
	if k != 0 {
		H = k
		goto p
	}
	l = I
e:
	J = l
q:
	if J == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	n = ac
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = ab
	r = E - 1
s:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		l = G
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto s
	}
	l = G
	goto e
r:
	J = 0
	goto q
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 0 {
		goto t
	}
	Fn11880(m, 8839301, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9814(m, l1, o, R, au, av, 1, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ax | 8388608
	ay = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if ay == 0 {
		goto u
	}
v:
	if o != b+16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S&64 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aA - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto a
	}
	if S&128 != 0 {
		goto w
	}
	Fn9443(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c
	R = ah
	goto g
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	if t&16 != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if ap == 0 {
		goto c
	}
y:
	base.MemoryFill(m, b+16, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 7391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t & 2064
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	Fn11577(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	o = b + 16
	R = f
	goto g
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != al {
		goto d
	}
	L = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = u + L
	z = v + L
	N = w
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == P {
		goto A
	}
	B = O - P
h:
	if B != 0 {
		goto d
	}
	goto n
A:
	A = 1
	Q = N - A
	if Q != 0 {
		y = y + A
		z = z + A
		N = Q
		goto z
	}
	B = x
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ao != 0 {
		goto y
	}
	goto c
u:
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az | 16
	goto v
w:
	Fn28045(m, h)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn11880(m, 8575225, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, d, w, x, y, z, k, A, f, l, B, C, D, n, E, F int32
	var G, H, g, o, I, J, K, L, N, O, P, e, Q, R, S, h int32
	var p, T, U, q, V, W, X, r, Y, Z, aa, i, s, ab, ac, ad int32
	var ae, af, b int32
	var c, t, j, u float64
	v = m.G0
	d = v - 16
	m.G0 = d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch w {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 5:
		goto o
	case 9:
		goto p
	}
	Fn10548(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
c:
	b = 1
a:
	m.G0 = d + 16
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	b = 4
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 4
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 == 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	Fn11872(m, 2, 9243495, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&64 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	s = aa - i
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	switch s {
	case 0:
		goto s
	case 1:
		goto e
	default:
		b = i
		goto a
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 == 0 {
		goto t
	}
u:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	e = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(e)) != 0 {
		goto d
	}
	Fn11652(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 1
	p = S - h
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	switch p {
	case 0:
		goto x
	case 1:
		goto g
	default:
		b = h
		goto a
	}
h:
	if n&64 == 0 {
		goto y
	}
z:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	o = H - g
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	switch o {
	case 0:
		goto A
	case 1:
		goto i
	default:
		b = g
		goto a
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = D
	goto h
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&64 == 0 {
		goto B
	}
C:
	Fn10101(m, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	l = A - f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	switch l {
	case 0:
		goto D
	case 1:
		goto j
	default:
		b = f
		goto a
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	goto C
b:
	return 0
j:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C == 0 {
		n = k
		goto h
	}
	goto c
D:
	Fn11322(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = f
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	goto z
i:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	b = 6
	goto a
A:
	Fn11322(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = g
	goto a
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	goto u
v:
	Fn11653(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 0
	goto f
w:
	Fn11653(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto E
	}
	u = j
F:
	e = base.I32_trunc_sat_f64_u(u)
	goto f
E:
	u = base.F64_add(base.F64_ceil(j), t)
	goto F
g:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if U != 0 {
		goto G
	}
	q = 4
H:
	b = q
	goto a
x:
	Fn11322(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = h
	goto a
G:
	q = 1
	goto H
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
	goto r
e:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	b = 4
	goto a
s:
	Fn11322(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	b = i
	goto a
}
func Fn10113(m *base.Module, l0 int32) {
	a := m.M
	var h, k, T, j, n, U, b, V, o, W, p, X, q, Y, r, s int32
	var Z, t, u, aa, e, v, ab, ac, c, ad, w, ae, x, af, y, ag int32
	var z, A, ah, f, B, ai, C, aj, D, E, i, F, ak, d, al, G int32
	var am, H, an, I, ao, J, K, ap, g, L, aq, N, ar, O, P, Q int32
	var as, R, S, at, l, au, av int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if T&16 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != h {
		goto j
	}
	i = k
	F = h * 24
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if ak == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == 26 {
		goto m
	}
	J = d
	K = H
n:
	if K&-1008 != 0 {
		goto c
	}
	Fn11215(m, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	if L&128 != 0 {
		goto o
	}
	Fn9443(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	O = 24
	P = F - O
	if P != 0 {
		i = i + O
		F = P
		goto k
	}
h:
	Q = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = as << 2
	S = Q - R
	if S == Q {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, at+R, int32(255), S)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	au = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(au) <= uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	*(*int32)(unsafe.Add(a, _consts[52])) = l + 4
	return
i:
	j = k
	n = h * 24
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if U == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 26 {
		goto s
	}
	r = b
	s = p
t:
	if s&-1008 != 0 {
		goto e
	}
	Fn11215(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	t = 24
	u = n - t
	if u != 0 {
		j = j + t
		n = u
		goto q
	}
	goto h
r:
	Fn11804(m, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto e
	}
a:
	return
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if X&2 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	s = Y
	goto t
j:
	e = k
	v = h * 24
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if ac == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 26 {
		goto w
	}
	z = c
	A = x
x:
	if A&-1008 != 0 {
		goto f
	}
	Fn11215(m, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	if B&128 != 0 {
		goto y
	}
	Fn9443(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	D = 24
	E = v - D
	if E != 0 {
		e = e + D
		v = E
		goto u
	}
	goto h
v:
	Fn11804(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if af&2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = y
	A = ag
	goto x
y:
	Fn28045(m, f)
	a = m.M
	goto b
l:
	Fn11804(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if an&2 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = I
	K = ao
	goto n
o:
	Fn28045(m, g)
	a = m.M
	goto d
p:
	Fn11322(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
}
func Fn10302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, j, q, r, G, h, i, s, t, u, v, b, k, w, H, I int32
	var J, d, K, L, N, O, x, P, y, Q, R, S, T, U, e, V int32
	var W, X, Y, Z, z, aa, ab, c, f, ac, A, ad, ae, af, ag, l int32
	var ah, g, ai, aj, ak, B, al, am, n, an, ao, o, C, ap, aq, ar int32
	var as, p, at, D, au, E, av, aw, ax int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 12 {
		goto h
	}
	h = j
	i = q
i:
	s = i & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	b = h
	k = i
l:
	w = k & 255
	if w != 8 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, d, 0, L, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	x = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn11600(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if at == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ax + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	h = r
	i = G
	goto i
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 1
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ac) < 2 {
		goto n
	}
	A = Fn11286(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		l = A
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ag
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn11308(m, l, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ak != 0 {
		goto p
	}
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if C&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	goto b
j:
	c = h
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		c = u
		goto c
	}
	b = u
	k = v
	goto l
r:
	if uint32(k&255) <= 2 {
		goto s
	}
	Fn10294(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
m:
	if w != 6 {
		goto r
	}
	Fn10303(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
a:
	return 0
s:
	if i&255 != 10 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if Q == 0 {
		goto e
	}
	R = Fn10102(m, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
e:
	e = Fn11261(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if W != 2 {
		c = b
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		c = b
		goto c
	}
	Fn11322(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
n:
	l = f
	goto g
o:
	Fn10094(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
p:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	goto q
}
func Fn10481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, e, ag, f, ah, g, ai, aj, z, ak, al, am, an, k, ao int32
	var l, A, n, h, ap, aq, B, ar, as, i, C, at, au, D, o, p int32
	var q, E, c, F, G, H, I, av, J, aw, K, L, ax, N, ay, r int32
	var az, aA, aB, aC, s, t, O, P, Q, u, R, S, T, U, aD, V int32
	var aE, W, X, v, Y, aF, d, aG, Z, aa, w, x, ab, b, ac, aH int32
	var aI, aJ, ad, aK, ae, af, aL, aM int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah == 6 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 0 {
		goto f
	}
g:
	am = Fn11655(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+k<<2))) = am
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	if ao == 0 {
		D = k
		goto b
	}
	l = k
	A = j
	n = e
h:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		i = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	B = aq - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		i = l
		goto c
	}
	Fn9443(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = as
c:
	C = A + 1
	if uint32(C) <= uint32(i) {
		l = i
		A = C
		n = n + 4
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	return au
b:
	o = 1
	p = D + o
	if uint32(p) <= uint32(o) {
		goto i
	}
	q = p
j:
	E = q & 3
	if uint32(p) < 4 {
		goto k
	}
	c = e
	F = 0
	G = 512
	H = j
l:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = av + (aw + (ax + (ay + F)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = az & (aA & (aB & (G & aC)))
	t = H + K
	if q&-4 != t {
		c = c + 16
		F = r
		G = s
		H = t
		goto l
	}
	if E == 0 {
		v = r
		Y = s
		goto m
	}
	O = r
	P = s
	Q = t
n:
	u = l0 + (y + Q<<2)
	R = O
	S = P
	T = E
o:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = aD + R
	aE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = S & aE
	X = T - 1
	if X != 0 {
		u = u + 4
		R = V
		S = W
		T = X
		goto o
	}
	v = V
	Y = W
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn9490(m, v&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aa = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y | 22
	w = d + 16
	x = e
	ab = Z
p:
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		goto q
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	ae = w + aH
	af = ab + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(af) <= uint32(aL) {
		w = ae
		x = x + 4
		ab = af
		goto p
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aM)
	return l1 + 28
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ai&64 == 0 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+z<<2))) = g
	D = z
	goto b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
	goto t
f:
	Fn10101(m, l0)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto g
	}
a:
	return 0
i:
	q = o
	goto j
k:
	O = 0
	P = 512
	Q = j
	goto n
q:
	base.MemoryCopy(m, w, b+16, ac)
	goto r
}
func Fn10492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, t, i, l, z, n, A, g, j, c, B, C, o, k, D int32
	var Q, E, u, v, R, S, p, e, h, q, r, T, F, U, V, w int32
	var x, W, X, G, H, Y, y, I, Z, s, aa, J, f, ab, ac, ad int32
	var K, ae, af, L, ag, d, ah, ai, aj, N, ak, O, al, am, an, ao int32
	var ap, aq, ar int64
	P = m.G0
	b = P - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto h
	}
	if i != 8 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto j
	}
	A = b
k:
	p = n
	e = l0 + t
	h = A
	q = base.B2i32(n == 0)
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == 0 {
		goto m
	}
	if r&65280 == 0 {
		s = e
		goto d
	}
	if r&255 != 10 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if Y == 0 {
		s = H
		goto d
	}
	y = H
o:
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	s = y
d:
	ap = *(*int64)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if q != 0 {
		goto p
	}
	J = p
q:
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = ap
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	if ah == l0 {
		goto r
	}
e:
	if b != d {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aj == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ak - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	an = Fn10491(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.G0 = b + 16
	return an
s:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 10 {
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ar
	d = c
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if D != 0 {
		goto u
	}
	v = C
v:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R != 1 {
		d = k
		goto a
	}
	if E&65280 == 0 {
		d = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	d = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto w
	}
	c = b
x:
	B = base.B2i32(j == 0)
	if i == 8 {
		p = j
		e = g
		h = c
		q = B
		goto l
	}
	if i&3 == 0 {
		goto s
	}
	C = j
	o = g
	k = c
	D = B
	goto f
h:
	g = l0 + t
	goto g
i:
	if i != 1 {
		g = 0
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto y
	}
	z = b
z:
	C = l
	o = t
	k = z
	D = base.B2i32(l == 0)
	goto f
y:
	z = l
	goto z
j:
	A = n
	goto k
w:
	c = j
	goto x
u:
	v = b
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if q != 0 {
		goto A
	}
	F = p
B:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	d = h
	goto a
b:
	return 0
A:
	F = b
	goto B
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if U&4097 != 0 {
		y = e
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if q != 0 {
		goto C
	}
	x = p
D:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if W&-1008 == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	d = h
	goto a
C:
	x = b
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11215(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto F
p:
	J = b
	goto q
t:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aq
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ad - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		goto G
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if af == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
	d = c
	goto a
G:
	Fn9486(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	d = c
	goto a
r:
	Fn11613(m, l0, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn10833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, I, v, w, au, av, x, J, aw, K, i, ax, b, ay, az, L int32
	var y, N, O, f, aA, aB, aC, aD, aE, aF, j, aG, aH, P, aI, Q int32
	var R, aJ, S, aK, c, aL, k, aM, T, aN, z, A, U, V, W, l int32
	var X, n, Y, Z, o, aO, aP, aa, aQ, ab, ac, aR, ad, aS, d, aT int32
	var p, aU, ae, aV, B, C, af, ag, ah, q, ai, r, aj, D, g, aW int32
	var aX, aY, ak, h, E, aZ, a0, F, a1, a2, al, am, e, a3, s, a4 int32
	var an, a5, G, H, ao, ap, aq, t, ar, u, as, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh int32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(at)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + av
	J = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if J&65280 != 0 {
		goto l
	}
m:
	K = I - 12
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(i)>>(uint(ay)%32))&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if i&29360128 == 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if az != 8 {
		goto c
	}
	L = I - 16
	if i&4194304 != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aO&32 != 0 {
		goto p
	}
	ad = Fn10051(m, o, 388)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	d = ad
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if p == d {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aU&1 != 0 {
		goto q
	}
	ah = p
r:
	q = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(q == d)
	if q == d {
		r = ai
		goto d
	}
	if q != 0 {
		ah = q
		goto r
	}
	r = ai
d:
	aj = r
s:
	if aj != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(K)))
	if D&4096 != 0 {
		goto t
	}
u:
	if D&32768 == 0 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY != 8 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	if ak == 0 {
		goto f
	}
	h = ak
v:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aZ == 8 {
		goto w
	}
	if E != 0 {
		am = E
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if al != 0 {
		h = al
		goto v
	}
f:
	am = 0
x:
	e = am
A:
	if e == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if s == e {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a4&1 != 0 {
		goto B
	}
	aq = s
C:
	t = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(t == e)
	if t == e {
		u = ar
		goto g
	}
	if t != 0 {
		aq = t
		goto C
	}
	u = ar
g:
	as = u
D:
	if as != 0 {
		goto a
	}
e:
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a9 = Fn10064(m, D, b, int32(uint32(a8)>>31), 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto a
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10078(m, bf, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	return bh
l:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto m
n:
	return l1 + 28
a:
	return l1 + 28
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bd = Fn10076(m, y, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		goto E
	}
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	if i&524288 != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		goto c
	}
	O = y + 4
	f = O
G:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if aA&8 != 0 {
		goto H
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aG&32 != 0 {
		goto I
	}
	S = Fn10051(m, j, 388)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if S == 0 {
		goto h
	}
	c = S
k:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if k == c {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&1 != 0 {
		goto J
	}
	W = k
K:
	l = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(l == c)
	if l == c {
		n = X
		goto i
	}
	if l != 0 {
		W = l
		goto K
	}
	n = X
i:
	Y = n
L:
	if Y != 0 {
		goto a
	}
h:
	Z = f + 8
	if uint32(Z) < uint32(O+N<<3) {
		f = Z
		goto G
	}
	goto c
H:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = Fn10076(m, aB, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto h
	}
	goto a
b:
	return 0
I:
	aH = *(*int32)(unsafe.Add(a, _consts[55]))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(P-1)>>2)) < uint32(aH) {
		goto M
	}
N:
	R = Fn10043(m, j, 0, 128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if R != 0 {
		c = R
		goto k
	}
	goto h
M:
	aI = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = *(*int32)(unsafe.Add(a, uint32(aI+P)))
	if Q != 0 {
		c = Q
		goto k
	}
	goto N
J:
	T = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if T == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+288))
	z = aN
	A = T - 1
P:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = base.B2i32(U == c)
	if U == c {
		n = V
		goto i
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto P
	}
	n = V
	goto i
O:
	Y = 0
	goto L
p:
	aP = *(*int32)(unsafe.Add(a, _consts[55]))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(aP) {
		goto Q
	}
R:
	ac = Fn10043(m, o, 0, 128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if ac != 0 {
		d = ac
		goto j
	}
	goto c
Q:
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	if ab != 0 {
		d = ab
		goto j
	}
	goto R
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if ae == 0 {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = aV
	C = ae - 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(af == d)
	if af == d {
		r = ag
		goto d
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto T
	}
	r = ag
	goto d
S:
	aj = 0
	goto s
t:
	g = 0
	aW = Fn9632(m, b, g, g, g, g, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto a
	}
	goto u
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e = a0
	goto A
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a1 != 1 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a2 != 0 {
		goto f
	}
	goto z
B:
	an = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if an == 0 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+288))
	G = a5
	H = an - 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = base.B2i32(ao == e)
	if ao == e {
		u = ap
		goto g
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto V
	}
	u = ap
	goto g
U:
	as = 0
	goto D
}
func Fn11351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, c, ay, O, az, l, P, aA, k, v, n, aB, w, x, g, Q int32
	var y, R, z, S, A, T, U, V, B, aC, W, C, X, Y, o, aD int32
	var d, Z, aa, aE, aF, aG, aH, p, b, aI, ab, aJ, D, ac, aK, e int32
	var ad, ae, af, aL, h, ag, ah, i, ai, E, aM, aj, aN, q, ak, aO int32
	var r, F, s, aP, G, H, j, al, I, am, J, an, K, ao, ap, aq int32
	var L, aQ, ar, N, as, at, t, aR, f, aS, au, aT, aU, aV, aW, av int32
	var aw, u int32
	_, _ = aT, aV
	ax = m.G0
	c = ax - 16
	m.G0 = c
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ay&4 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = az + 20
	P = O * 24
l:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l-12))))
	if aA == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	if k == 0 {
		goto c
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < v {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if v <= 47 {
		goto m
	}
n:
	w = k + 16
	x = c + 12
	g = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = base.B2i32(Q == 45)
	R = w + y
	z = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(n)) != 0 {
		d = g
		goto a
	}
	S = n - y
	if 10 < S {
		d = g
		goto a
	}
	if base.B2i32(S == 10)&base.B2i32(51 <= z) != 0 {
		d = g
		goto a
	}
	A = z - 48
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	if Q == 45 {
		goto o
	}
	T = 1
p:
	if n != T {
		goto q
	}
	o = A
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aD == 45 {
		goto s
	}
	if o < 0 {
		d = g
		goto a
	}
t:
	d = 1
a:
	if d != 0 {
		goto u
	}
c:
	Z = 24
	aa = P - Z
	if aa != 0 {
		l = l + Z
		P = aa
		goto l
	}
g:
	if l1 != 0 {
		goto v
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aG&64 != 0 {
		u = l0
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
	u = l0
f:
	m.G0 = c + 16
	return u
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn9467(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if uint32(p) < 9 {
		D = 8
		goto h
	}
	if 33554433 <= uint32(p) {
		goto w
	}
	D = int32(2) << (uint(base.I32_clz(p-1)^31) % 32)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac != 0 {
		goto x
	}
y:
	u = b
	goto f
m:
	if v != 45 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((aB-58)&255) < 246 {
		goto c
	}
	goto n
o:
	T = 2
	goto p
q:
	U = y ^ -1 + n
	V = A
	B = R + 1
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	W = (aC - 48) & 255
	if 9 < uint32(W) {
		d = g
		goto a
	}
	C = V*10 + W
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	X = 1
	Y = U - X
	if Y != 0 {
		U = Y
		V = C
		B = B + X
		goto z
	}
	o = C
	goto r
s:
	if o-1 < 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - o
	goto t
v:
	aE = Fn11286(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		u = aE
		goto f
	}
d:
	return 0
w:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ab = 0
	Fn9438(m, ab, 9229820, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	D = ab
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = aK
	ad = ac * 24
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if ae == 12 {
		goto B
	}
	h = e
	ag = ae
C:
	if ag&255 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	i = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ai&65280 == 0 {
		r = h
		goto j
	}
	if ai&255 != 10 {
		q = h
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM != 1 {
		q = h
		goto k
	}
	aj = E + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if aN == 0 {
		r = aj
		goto j
	}
	q = aj
k:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
	r = q
j:
	if i != 0 {
		goto D
	}
	au = ah
E:
	aT = Fn11310(m, b, au, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
i:
	av = 24
	aw = ad - av
	if aw != 0 {
		e = e + av
		ad = aw
		goto A
	}
	goto y
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	h = af
	ag = aL
	goto C
e:
	aV = Fn11293(m, b, i, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	goto i
D:
	F = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < F {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F <= 47 {
		goto F
	}
G:
	G = i + 16
	H = c + 12
	j = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = base.B2i32(al == 45)
	am = G + I
	J = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		f = j
		goto b
	}
	an = s - I
	if 10 < an {
		f = j
		goto b
	}
	if base.B2i32(an == 10)&base.B2i32(51 <= J) != 0 {
		f = j
		goto b
	}
	K = J - 48
	*(*int32)(unsafe.Add(a, uint32(H))) = K
	if al == 45 {
		goto H
	}
	ao = 1
I:
	if s != ao {
		goto J
	}
	t = K
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aR == 45 {
		goto L
	}
	if t < 0 {
		f = j
		goto b
	}
M:
	f = 1
b:
	if f == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = aS
	goto E
F:
	if F != 45 {
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((aP-58)&255) < 246 {
		goto e
	}
	goto G
H:
	ao = 2
	goto I
J:
	ap = I ^ -1 + s
	aq = K
	L = am + 1
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ar = (aQ - 48) & 255
	if 9 < uint32(ar) {
		f = j
		goto b
	}
	N = aq*10 + ar
	*(*int32)(unsafe.Add(a, uint32(H))) = N
	as = 1
	at = ap - as
	if at != 0 {
		ap = at
		aq = N
		L = L + as
		goto N
	}
	t = N
	goto K
L:
	if t-1 < 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - t
	goto M
}
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, c, r, G, ad, ae, s, t, af, H, u, I, k, l, ag, J int32
	var ah, ai, K, v, L, w, n, f, aj, ak, al, x, am, an, ao, y int32
	var i, ap, N, O, aq, P, ar, as, at, au, Q, z, av, e, A, j int32
	var R, aw, S, T, B, g, ax, o, ay, U, V, C, h, az, p, aA int32
	var D, E, W, d, aB, F, aC, X, q, aD, aE, aF, aG, b, aH, aI int32
	var aJ, aK, Y, aL, Z, aM, aa, aN, ab, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	_ = ad
	ac = m.G0
	c = ac - 48
	m.G0 = c
	r = l0 + 44
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto i
	}
	s = G
j:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(af|s)<<2)))
	if H == -1 {
		goto k
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == l2 {
		w = u
		goto d
	}
	k = u
	l = I
l:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ag != s {
		goto c
	}
	if l == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if J != ah {
		goto c
	}
	ai = Fn28009(m, l+16, l2+16, J)
	a = m.M
	if ai == 0 {
		w = k
		goto d
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto m
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != l2 {
		k = v
		l = L
		goto l
	}
	w = v
d:
	n = w
e:
	if n == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if aj != ak {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if (x^am)&7 != 0 {
		y = x
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ao&2 != 0 {
		goto a
	}
	y = x
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y&64 != 0 {
		goto o
	}
	if l0 == i {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if as&2 == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 == 0 {
		goto p
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if au == 1 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	R = A - j
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aw == 1 {
		goto r
	}
	if 160 <= uint32(R) {
		goto s
	}
	U = 176
	V = A - e
	if uint32(V) <= uint32(U) {
		goto t
	}
	C = V
u:
	h = Fn9490(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[57])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + C
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	p = h + 16
v:
	base.MemoryCopy(m, p, l3, int32(156))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = p
	E = aA & -129
w:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	W = E
	d = D
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W | 1048576
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 2 {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aD&64 != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aF = Fn11293(m, r, l2, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aH != 95 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if aI != 95 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch aJ - 5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	}
a:
	m.G0 = c + 48
	return
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	Fn11874(m, 64, 9032141, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = Fn11774(m, l2)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = ae
	goto j
k:
	n = 0
	goto e
m:
	n = 0
	goto e
n:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = al
	goto g
o:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap&2 != 0 {
		goto H
	}
	N = i
I:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aq&2 != 0 {
		goto J
	}
	P = O
K:
	Fn11373(m, f, N, l3, P, l0, 0, 68)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
H:
	N = l0
	goto I
J:
	P = l0
	goto K
b:
	return
q:
	Q = 92
	z = Fn28044(m, Q)
	a = m.M
	base.MemoryCopy(m, z, l3, Q)
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = av
	d = z
	goto x
r:
	if 96 <= uint32(R) {
		goto L
	}
	S = 112
	T = A - e
	if uint32(T) <= uint32(S) {
		goto M
	}
	B = T
N:
	g = Fn9490(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[57])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + B
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 112
	o = g + 16
O:
	base.MemoryCopy(m, o, l3, int32(92))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = o
	E = ay | 33554432
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 96
	o = j
	goto O
M:
	B = S
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 160
	p = j
	goto v
t:
	C = U
	goto u
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if F != 0 {
		goto P
	}
Q:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
	goto z
P:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	goto Q
G:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if bl^7598247067776278367|(bm^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	goto a
R:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(Z)))
	if bh^7595168362051952479|(bi^8027224784820855397) == 0 {
		goto S
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bk = *(*int64)(unsafe.Add(a, uint32(l2+19)))
	if bj^7809639168886398815|(bk^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b
	goto a
T:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bg = int64(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bf^7598263560467406687|(bg^26478) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	goto a
F:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if bd^8391169743467536223|(be^1667855457) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
	goto a
U:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aV^1853185887|(aW^1952805742) == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if aY^1936285535|(aZ^1952805747) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 | 1073741824
	goto a
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if aT^1633902431|(aU^27756) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ab = l2 + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aN^1701273439|(aO^116) == 0 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ^1702059871|(aR^116) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS | 1073741824
	goto a
D:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aa = l2 + 24
	bc = int64(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bb^8462954688753721183|(bc^29795) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	goto a
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	Z = l2 + 19
	ba = *(*int64)(unsafe.Add(a, uint32(Z)))
	if a9^8247343735774601055|(ba^8386676065534439023) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM | 2097152
	goto a
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = l2 + 19
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK^1818451807|(aL^1701736300) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = b
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP | 1073741824
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX | 1073741824
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = b
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1 | 1073741824
	goto a
}
func Fn11642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, d, l, u, v, w, x, y, f, z, i, A, B, n, j int32
	var C, o, g, D, E, F, G, p, H, I, J, K, L, N, O, P int32
	var Q, R, S, q, T, U, c int32
	var e, r, k, s, h float64
	t = m.G0
	b = t - 96
	m.G0 = b
	d = l0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	d = T + 8
	goto e
a:
	m.G0 = b + 96
	return c
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = U
	goto a
h:
	c = 1
	goto a
i:
	c = 0
	goto a
f:
	switch l - 3 {
	case 0:
		goto h
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, p, b+72, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if S != 4 {
		goto r
	}
	q = R
s:
	c = q
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = base.B2i32(G != 0)
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = 0
	j = Fn11638(m, i+16, B, b+92, b+72, 1, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 4 {
		goto g
	}
	if j == 0 {
		c = j
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+72))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		g = 0
		goto c
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto t
	}
	o = -2147483648
u:
	if base.F64_lt(h, float64(-2.147483648e+09))|base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		g = o
		goto c
	}
	g = base.I32_trunc_sat_f64_s(h)
c:
	if l1 == 0 {
		c = g
		goto a
	}
	if base.F64_eq(h, base.F64_convert_i32_s(g)) != 0 {
		c = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	Fn11872(m, 8192, 8673252, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = g
	goto a
k:
	e = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(e)<<1) {
		goto v
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto w
	}
	f = base.I32_trunc_sat_f64_s(e)
d:
	if l1 == 0 {
		c = f
		goto a
	}
	if base.F64_eq(e, base.F64_convert_i32_s(f)) != 0 {
		c = f
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn11872(m, 8192, 8673193, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = f
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	c = w
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = v
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn11872(m, 2, 8917299, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 0
		goto d
	}
b:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn11872(m, 2, 8917299, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	r = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), r)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto x
	}
	s = k
y:
	f = base.I32_trunc_sat_f64_u(s)
	goto d
x:
	s = base.F64_add(base.F64_ceil(k), r)
	goto y
t:
	o = 2147483647
	goto u
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	Fn11872(m, 2, 8565988, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto q
r:
	q = 1
	goto s
}
func Fn11671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, e, b, E, F, G, H, k, I, J, o, p, l, K, L int32
	var h, N, q, O, i, r, P, Q, R, s, t, S, T, u, v, U int32
	var V, W, X, w, Y, Z, x, y, aa, z, A, ab, ac, ad, B, c int32
	var ae, f int32
	var d, C, n, D float64
	g = 0
	j = m.G0
	e = j + -64
	m.G0 = e
	b = l1
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch E - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
e:
	if l0 != b {
		goto m
	}
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 10 {
		goto o
	}
	z = b
	A = x
p:
	switch A&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		B = 8710982
	}
F:
	c = B
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	Fn11880(m, 8566377, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	f = -1
b:
	m.G0 = e - -64
	return f
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	w = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if w == 0 {
		goto e
	}
	Y = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, l0, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		f = g
		goto b
	}
	goto e
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	b = V + 8
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if l == 1 {
		goto G
	}
	h = Fn9490(m, l&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if O != 0 {
		goto H
	}
	u = g
	v = h
I:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(v+u)+16)) = uint8(U)
	f = g
	goto b
i:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(d)<<1) {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto K
	}
	k = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(d, base.F64_convert_i32_s(k)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	Fn11872(m, 8192, 8673193, j+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if J != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k ^ -1
	f = g
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = F ^ -1
	f = g
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	Fn11872(m, 2, 8917299, j+-32)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		k = 0
		goto f
	}
c:
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = -1
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = d
	Fn11872(m, 2, 8917299, j+-16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	C = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto M
	}
	D = n
N:
	k = base.I32_trunc_sat_f64_u(D)
	goto f
M:
	D = base.F64_add(base.F64_ceil(n), C)
	goto N
L:
	o = -1
	if l0 == b {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = o
	goto b
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	L = *(*int32)(unsafe.Add(a, uint32((K^255)<<2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	f = g
	goto b
H:
	i = 16
	r = q
O:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	R = Q ^ -1
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(R)
	s = i + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(i-15) < uint32(S) {
		i = s
		r = t
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = s - 16
	v = T
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto n
D:
	B = 8705109
	goto F
r:
	c = 8780740
	goto a
q:
	c = 8800673
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493992
	goto a
C:
	c = 8896023
	goto a
B:
	c = 8891287
	goto a
v:
	c = 8414685
	goto a
A:
	c = 8839066
	goto a
z:
	c = 8839331
	goto a
x:
	c = 8869551
	goto a
u:
	c = 8758555
	goto a
t:
	c = 8494133
	goto a
s:
	c = 8459864
	goto a
w:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = ad + 16
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = aa
	goto p
}
func Fn11778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, g, F, b, G, H, I, ap, aq, ar, as, at, au, av, aw, f int32
	var J, K, L, i, c, d, N, ax, j, O, ay, k, P, az, l, Q int32
	var aA, n, R, aB, o, S, aC, T, U, aD, p, h, V, aE, W, X int32
	var q, aF, r, aG, s, t, u, Y, Z, aa, v, ab, w, ac, ad, aH int32
	var ae, af, x, aI, y, aJ, z, A, B, ag, ah, ai, C, aj, D, ak int32
	var al, aK, aL, aM, aN, am, e, an, aO, aP, aQ, E int32
	_ = aP
	ao = m.G0
	g = ao - 16
	m.G0 = g
	F = 5381
	if 8 <= uint32(l1) {
		goto m
	}
	c = l0
	d = F
	N = l1
n:
	switch N - 1 {
	case 0:
		T = c
		U = d
		goto a
	case 1:
		o = c
		S = d
		goto b
	case 2:
		n = c
		R = d
		goto c
	case 3:
		l = c
		Q = d
		goto d
	case 4:
		k = c
		P = d
		goto e
	case 5:
		j = c
		O = d
		goto f
	case 6:
		goto o
	default:
		p = d
	}
p:
	h = p | -2147483648
	V = *(*int32)(unsafe.Add(a, _consts[59]))
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	W = *(*int32)(unsafe.Add(a, uint32(V+(p|aE)<<2)))
	if W != -1 {
		goto q
	}
r:
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(aH|h)<<2)))
	if ae != -1 {
		goto s
	}
t:
	al = l1&-8 + 24
	if l2 != 0 {
		goto u
	}
	aM = Fn9490(m, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	am = 86
	e = aM
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	an = e + 16
	if l1 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+an))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	aP = Fn11292(m, 25637844, e, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	E = e
h:
	m.G0 = g + 16
	return E
m:
	b = l0
	G = F
	H = l1
y:
	I = 7
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+I))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = 33
	J = ap + (aq+(ar+(as+(at+(au+(av+(aw+G*f)*f)*f)*f)*f)*f)*f)*f
	K = 8
	L = b + K
	i = H - K
	if uint32(I) < uint32(i) {
		b = L
		G = J
		H = i
		goto y
	}
	c = L
	d = J
	N = i
	goto n
a:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	p = aD + U*33
	goto p
b:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	T = o + 1
	U = aC + S*33
	goto a
c:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	S = aB + R*33
	goto b
d:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	R = aA + Q*33
	goto c
e:
	az = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	Q = az + P*33
	goto d
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	P = ay + O*33
	goto e
o:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	O = ax + d*33
	goto f
q:
	X = W
z:
	q = X + V
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aF != h {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aG != l1 {
		goto i
	}
	s = 0
	if l1 == s {
		w = s
		goto j
	}
	t = r + 16
	u = l0
	Y = l1
A:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Z == aa {
		goto B
	}
	w = Z - aa
j:
	if w == 0 {
		E = r
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ac != -1 {
		X = ac
		goto z
	}
	goto r
B:
	v = 1
	ab = Y - v
	if ab != 0 {
		t = t + v
		u = u + v
		Y = ab
		goto A
	}
	w = s
	goto j
s:
	af = ae
C:
	x = af + ad
	aI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aI != h {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aJ != l1 {
		goto k
	}
	z = 0
	if l1 == z {
		D = z
		goto l
	}
	A = y + 16
	B = l0
	ag = l1
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ah == ai {
		goto E
	}
	D = ah - ai
l:
	if D == 0 {
		E = y
		goto h
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak != -1 {
		af = ak
		goto C
	}
	goto t
E:
	C = 1
	aj = ag - C
	if aj != 0 {
		A = A + C
		B = B + C
		ag = aj
		goto D
	}
	D = z
	goto l
u:
	aK = Fn9441(m, al)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		am = 214
		e = aK
		goto v
	}
g:
	return 0
w:
	base.MemoryCopy(m, an, l0, l1)
	goto x
}
func Fn11992(m *base.Module, l0 int32) int32 {
	a := m.M
	var ax, bN, b, bO, n, bP, c, bQ, ay, bR, bS, az, aA, bT, H, s int32
	var o, I, aB, aC, aD, bU, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM int32
	var bV, aN, K, aO, aP, aQ, aR, aS, aT, bW, p, aU, aV, L, d, N int32
	var e, O, bX, bY, P, aW, aX, aY, t, u, bZ, b0, b1, b2, b3, v int32
	var q, Q, aZ, a0, a1, b4, a2, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var b5, bb, S, bc, bd, be, T, U, V, b6, bf, bg, bh, W, f, X int32
	var g, Y, b7, b8, Z, bi, bj, bk, w, x, b9, ca, cb, bl, aa, bm int32
	var ab, bn, ac, ad, ae, bo, bp, bq, cc, cd, ce, cf, y, z, cg, ch int32
	var br, bs, bt, bu, bv, bw, af, ag, A, h, B, r, bx, by, ah, i int32
	var ai, j, aj, ci, cj, ak, bz, bA, bB, C, D, ck, cl, cm, al, bC int32
	var bD, am, k, an, l, ao, cn, co, ap, bE, bF, bG, E, F, cp, cq int32
	var cr, bH, aq, bI, ar, bJ, as, G, cs, ct, at, bK, au, bL, av, bM int32
	var aw, cu int32
	ax = 0
	bN = m.G0
	b = bN - 1104
	m.G0 = b
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bO == ax {
		goto q
	}
r:
	m.G0 = b + 1104
	return 1
q:
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bP == 0 {
		goto s
	}
t:
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bQ != 1 {
		goto j
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ay = Fn9114(m, b - -64, 1024, 8580673, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	az = 32
	aA = Fn28014(m, bS, az)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bT == az {
		goto u
	}
	H = 0
v:
	if H != 0 {
		goto w
	}
	aP = n
x:
	aQ = 1024
	if aQ <= ay {
		goto y
	}
	aR = ay
z:
	y = aR
	z = aP
d:
	Fn8989(m, b - -64, y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn8989(m, 9352412, 2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	br = z
	bs = 1
A:
	bt = bs
	bu = base.B2i32(br == 304)
B:
	bv = b + 1100
	if bv != 0 {
		goto C
	}
	bw = l0 + 24
D:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = af
	if af != 0 {
		goto E
	}
	ag = 0
F:
	if ag == 0 {
		goto k
	}
	A = ag
	h = bt
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		at = h
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < 8 {
		G = h
		goto b
	}
	bx = 9158497
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if by != 0 {
		goto G
	}
	bB = bx
H:
	C = bB
	D = 0
f:
	ck = Fn27873(m, D)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cm = Fn27873(m, cl)
	a = m.M
	if ck-cm == 0 {
		goto I
	}
	if bu^1|base.B2i32(uint32(B) < 14) != 0 {
		G = h
		goto b
	}
	bC = 9159217
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bD != 0 {
		goto J
	}
	bG = bC
K:
	E = bG
	F = 0
g:
	cp = Fn27873(m, F)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cr = Fn27873(m, cq)
	a = m.M
	if cp-cr != 0 {
		G = h
		goto b
	}
	bH = b + 1100
	if bH != 0 {
		goto L
	}
	aq = l0 + 24
M:
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bI == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto O
	}
	bJ = 0
P:
	as = bJ
Q:
	if as != 0 {
		A = as
		goto l
	}
k:
	Fn8989(m, 9352412, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto r
s:
	if n == 200 {
		bt = ax
		bu = 0
		goto B
	}
	goto t
j:
	if c == 0 {
		goto c
	}
	aS = 32
	aT = Fn28014(m, c, aS)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bW == aS {
		goto R
	}
	p = 0
S:
	if p == 0 {
		goto c
	}
	if p-c < 5 {
		goto c
	}
	aU = 9214188
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV != 0 {
		goto T
	}
	aY = aU
U:
	t = aY
	u = 0
h:
	bZ = Fn27873(m, u)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	b1 = Fn27873(m, b0)
	a = m.M
	if bZ-b1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	b2 = Fn9114(m, b - -64, 1024, 8561018, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	v = p + 1
m:
	q = v + 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aZ = Q & 255
	if aZ == 32 {
		v = q
		goto m
	}
	if 4294967290 < uint32(Q-14) {
		v = q
		goto m
	}
	a0 = 1
	switch aZ - 43 {
	case 0:
		a1 = a0
		goto n
	default:
	case 2:
		goto V
	}
	a2 = q - 1
	a3 = Q
	a4 = a0
W:
	a5 = 0
	a6 = a3 - 48
	if uint32(a6) <= 9 {
		goto X
	}
	S = a5
Y:
	if a4 != 0 {
		goto Z
	}
	bc = S
aa:
	y = b2
	z = bc
	goto d
a:
	return 0
u:
	H = aA
	goto v
w:
	s = H + 1
o:
	o = s + 1
	I = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aB = I & 255
	if aB == 32 {
		s = o
		goto o
	}
	if 4294967290 < uint32(I-14) {
		s = o
		goto o
	}
	aC = 1
	switch aB - 43 {
	case 0:
		aD = aC
		goto p
	default:
	case 2:
		goto ab
	}
	aE = o - 1
	aF = I
	aG = aC
ac:
	aH = 0
	aI = aF - 48
	if uint32(aI) <= 9 {
		goto ad
	}
	K = aH
ae:
	if aG != 0 {
		goto af
	}
	aO = K
ag:
	aP = aO
	goto x
p:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	aE = o
	aF = bU
	aG = aD
	goto ac
ab:
	aD = 0
	goto p
ad:
	J = aE + 1
	aJ = aI
	aK = aH
ah:
	aL = 10
	aM = aK*aL - aJ
	bV = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aN = bV - 48
	if uint32(aN) < uint32(aL) {
		J = J + 1
		aJ = aN
		aK = aM
		goto ah
	}
	K = aM
	goto ae
af:
	aO = 0 - K
	goto ag
y:
	aR = aQ
	goto z
c:
	bd = b + 1100
	if bd != 0 {
		goto ai
	}
	be = l0 + 24
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be))) = T
	if T != 0 {
		goto ak
	}
	U = 0
al:
	if U != 0 {
		goto am
	}
an:
	ad = *(*int32)(unsafe.Add(a, _consts[64]))
	ae = 23241596
ao:
	bo = ae + 8
	bp = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bp == 0 {
		goto ap
	}
	if ad != bp {
		ae = bo
		goto ao
	}
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bq != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ce = Fn9114(m, b - -64, 1024, 8961930, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	y = ce
	z = n
	goto d
R:
	p = aT
	goto S
T:
	L = c + 1
	d = aU
	N = 4
	e = aV
ar:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O == 0 {
		t = d
		u = e
		goto h
	}
	if N == 0 {
		t = d
		u = e
		goto h
	}
	if e != O {
		goto as
	}
at:
	P = 1
	aW = d + P
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aX != 0 {
		L = L + P
		d = aW
		N = N - P
		e = aX
		goto ar
	}
	aY = aW
	goto U
as:
	bX = Fn27873(m, e)
	a = m.M
	bY = Fn27873(m, O)
	a = m.M
	if bX != bY {
		t = d
		u = e
		goto h
	}
	goto at
n:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	a2 = q
	a3 = b4
	a4 = a1
	goto W
V:
	a1 = 0
	goto n
X:
	R = a2 + 1
	a7 = a6
	a8 = a5
au:
	a9 = 10
	ba = a8*a9 - a7
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	bb = b5 - 48
	if uint32(bb) < uint32(a9) {
		R = R + 1
		a7 = bb
		a8 = ba
		goto au
	}
	S = ba
	goto Y
Z:
	bc = 0 - S
	goto aa
ai:
	be = bd
	goto aj
ak:
	U = T + 8
	goto al
am:
	V = U
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(b6) < 8 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = 9158497
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bh != 0 {
		goto ax
	}
	bk = bg
ay:
	w = bk
	x = 0
i:
	b9 = Fn27873(m, x)
	a = m.M
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cb = Fn27873(m, ca)
	a = m.M
	if b9-cb == 0 {
		br = n
		bs = 0
		goto A
	}
aw:
	bl = b + 1100
	if bl != 0 {
		goto az
	}
	aa = l0 + 24
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bm == 0 {
		goto aB
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto aC
	}
	bn = 0
aD:
	ac = bn
aE:
	if ac != 0 {
		V = ac
		goto av
	}
	goto an
ax:
	W = bf + 1
	f = bg
	X = 6
	g = bh
aF:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Y == 0 {
		w = f
		x = g
		goto i
	}
	if X == 0 {
		w = f
		x = g
		goto i
	}
	if g != Y {
		goto aG
	}
aH:
	Z = 1
	bi = f + Z
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bj != 0 {
		W = W + Z
		f = bi
		X = X - Z
		g = bj
		goto aF
	}
	bk = bi
	goto ay
aG:
	b7 = Fn27873(m, g)
	a = m.M
	b8 = Fn27873(m, Y)
	a = m.M
	if b7 != b8 {
		w = f
		x = g
		goto i
	}
	goto aH
az:
	aa = bl
	goto aA
aB:
	ac = 0
	goto aE
aC:
	bn = ab + 8
	goto aD
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	cc = Fn9114(m, b - -64, 1024, 8569116, b+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	y = cc
	z = n
	goto d
C:
	bw = bv
	goto D
E:
	ag = af + 8
	goto F
e:
	bK = b + 1100
	if bK != 0 {
		goto aI
	}
	au = l0 + 24
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if bL == 0 {
		goto aK
	}
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto aL
	}
	bM = 0
aM:
	aw = bM
aN:
	if aw != 0 {
		A = aw
		h = at
		goto l
	}
	goto k
b:
	Fn8989(m, r, B)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn8989(m, 9352412, 2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	at = G
	goto e
G:
	ah = r + 1
	i = bx
	ai = 6
	j = by
aO:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj == 0 {
		C = i
		D = j
		goto f
	}
	if ai == 0 {
		C = i
		D = j
		goto f
	}
	if j != aj {
		goto aP
	}
aQ:
	ak = 1
	bz = i + ak
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bA != 0 {
		ah = ah + ak
		i = bz
		ai = ai - ak
		j = bA
		goto aO
	}
	bB = bz
	goto H
aP:
	ci = Fn27873(m, j)
	a = m.M
	cj = Fn27873(m, aj)
	a = m.M
	if ci != cj {
		C = i
		D = j
		goto f
	}
	goto aQ
I:
	al = 1
	if h&al != 0 {
		at = al
		goto e
	}
	G = al
	goto b
J:
	am = r + 1
	k = bC
	an = 12
	l = bD
aR:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ao == 0 {
		E = k
		F = l
		goto g
	}
	if an == 0 {
		E = k
		F = l
		goto g
	}
	if l != ao {
		goto aS
	}
aT:
	ap = 1
	bE = k + ap
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bF != 0 {
		am = am + ap
		k = bE
		an = an - ap
		l = bF
		goto aR
	}
	bG = bE
	goto K
aS:
	cn = Fn27873(m, l)
	a = m.M
	co = Fn27873(m, ao)
	a = m.M
	if cn != co {
		E = k
		F = l
		goto g
	}
	goto aT
L:
	aq = bH
	goto M
N:
	as = 0
	goto Q
O:
	bJ = ar + 8
	goto P
aI:
	au = bK
	goto aJ
aK:
	aw = 0
	goto aN
aL:
	bM = av + 8
	goto aM
}
func Fn12444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, E, c, q, h, F, G, i, H, r, d, j, o, I, k, s int32
	var t, J, u, p, K, v, L, b, N, w, O, x, P, y, Q, z int32
	var R, S, l, T, U, V, f, W, X, Y, A, Z, aa, ab, n, ac int32
	var B, ad, ae, C, af, ag, D, ah, ai, aj, ak, g, al, am, an, ao int32
	var ap int32
	_ = T
	e = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	if l0 == e {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto b
	}
	if l2|l3 == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch G - 1 {
	case 0:
		r = 44
		goto f
	case 1:
		goto j
	default:
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn12393(m, l0, 1, 105, 3, l1, i, i, i, 9306210, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn12393(m, l0, 1, 105, 3, l1, h, h, h, 9319156, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
f:
	d = l0 + 108
	j = *(*int32)(unsafe.Add(a, uint32(r+q)))
	o = 0
	I = m.G0
	k = I - 16
	m.G0 = k
	if j == o {
		g = e
		goto c
	}
	if l1 == 0 {
		g = e
		goto c
	}
	if l3|l2 == 0 {
		g = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if s == 0 {
		goto k
	}
	v = s
l:
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		f = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	w = Fn12689(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		goto d
	}
	if l3 != 0 {
		goto m
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	z = Fn12289(m, v, l1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < z {
		goto q
	}
	if z < 0 {
		goto d
	}
	if d == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if S&4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	l = 0
	T = Fn12600(m, d, l, 526, 2, l1, l, l, l, 9325394, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	Fn12613(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = e
c:
	m.G0 = k + 16
	if g == 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+44))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ap & 1
	goto b
j:
	r = 48
	goto f
e:
	if d != 0 {
		goto t
	}
	n = 0
	Fn12269(m, n, n, n, 23, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	if f == 0 {
		g = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D != 0 {
		goto y
	}
z:
	aj = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[aj].(func(*base.Module, int32))(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = e
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if t != 0 {
		goto A
	}
	u = 0
B:
	p = Fn12286(m, 0, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = p
	if p == 0 {
		f = o
		goto e
	}
	v = p
	goto l
A:
	J = *(*int32)(unsafe.Add(a, uint32(t)+80))
	u = J
	goto B
d:
	f = b
	goto e
m:
	x = Fn12689(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if x == 0 {
		goto d
	}
	goto n
o:
	y = Fn12689(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		goto d
	}
	goto p
q:
	g = b
	goto c
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if W&2 != 0 {
		goto C
	}
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12269(m, A, Z, aa, 23, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12391(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
u:
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ad].(func(*base.Module, int32))(m, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
w:
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ah].(func(*base.Module, int32))(m, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto s
}
func Fn12743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, e, B, u, Y, C, Z, f, b, k, n, o, aa, ab, ac, g int32
	var v, ad, ae, p, af, w, D, E, F, G, ag, ah, ai, H, aj, I int32
	var J, c, h, x, y, d, K, ak, al, L, am, N, an, i, O, q int32
	var ao, ap, aq, j, z, ar, as, r, at, A, P, Q, R, S, au, av int32
	var aw, ax, T, ay, az, U, V, s, l, t int32
	var W int64
	_ = ah
	X = m.G0
	e = X - 128
	m.G0 = e
	if l2 != 0 {
		goto k
	}
	B = 32
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+52))
	f = C
	b = 0
	k = Y - C
	n = Z & 64
m:
	if n != 0 {
		goto n
	}
	if 31 < uint32(k) {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	if aa&64 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if f-ab < 501 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 499 < ac-f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = ad - ae
	if uint32(p) < 81 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = Fn12203(m, af, p-80)
	a = m.M
	if w != 0 {
		goto p
	}
	G = p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn12215(m, ag, g, G)
	a = m.M
a:
	ah = Fn12398(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = aj - I
	c = I
	h = J
	x = base.B2i32(k == J)
g:
	if h == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = base.I32_extend8_s(y)
	if b != 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
t:
	K = e + 16 + b
	ak = 49135
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ak)
	al = 189
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(al)
u:
	s = b + 3
e:
	l = 1
	t = s
f:
	f = c + l
	b = t
	k = h - l
	n = x
	goto m
k:
	B = 61
	goto l
n:
	c = f
	h = k
	x = n
	goto g
o:
	c = f
	h = k
	x = n
	goto g
p:
	D = *(*int32)(unsafe.Add(a, uint32(g)+36))
	E = D + w
	if uint32(E) < uint32(D) {
		goto v
	}
	F = E
w:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	G = p - w
	goto q
v:
	F = -1
	goto w
b:
	return
h:
	if uint32((d-65)&255) < 26 {
		goto x
	}
	U = d
y:
	*(*uint8)(unsafe.Add(a, uint32(e+16+b))) = uint8(U)
	V = 1
	l = V
	t = b + V
	goto f
z:
	if 99 < b {
		s = b
		goto e
	}
	goto h
i:
	T = e + 16 + b
	ay = 49135
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ay)
	az = 189
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(az)
	goto u
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+52)))
	if ao&64 != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c-ap < 501 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if 499 < aq-c {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = ar - as
	if uint32(r) < 81 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)+16))
	A = Fn12203(m, at, r-80)
	a = m.M
	if A != 0 {
		goto A
	}
	S = r
B:
	au = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Fn12215(m, au, j, S)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	Fn12227(m, e+8, av, e+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	if uint64(W) <= 4294967295 {
		goto C
	}
D:
	m.G0 = e + 128
	return
j:
	O = i + b
	if 100 < O {
		l = i
		t = b
		goto f
	}
	if i != 0 {
		goto E
	}
F:
	l = i
	t = O
	goto f
G:
	N = Fn12756(m, l1, c, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if N <= 0 {
		goto i
	}
	i = N
	goto j
H:
	if 0 <= d {
		goto z
	}
	L = Fn12756(m, l1, c, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 < L {
		i = L
		goto j
	}
	if 97 < b {
		s = b
		goto e
	}
	goto i
s:
	if d < 0 {
		goto G
	}
	goto h
r:
	switch y - 47 {
	case 0, 15:
		goto c
	default:
	}
	if d == 32 {
		goto c
	}
	if y == B {
		goto c
	}
	if d != 11 {
		goto I
	}
J:
	if d != 0 {
		goto H
	}
	if b <= 97 {
		goto t
	}
	s = b
	goto e
I:
	if uint32((d-9)&255) < 5 {
		goto c
	}
	goto J
E:
	base.MemoryCopy(m, e+16+b, c, i)
	goto F
A:
	P = *(*int32)(unsafe.Add(a, uint32(j)+36))
	Q = P + A
	if uint32(Q) < uint32(P) {
		goto K
	}
	R = Q
L:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = R
	S = r - A
	goto B
K:
	R = -1
	goto L
C:
	Fn12391(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto D
x:
	U = d | 32
	goto y
}
func Fn12839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, k, V, r, W, s, X, l, Y, b, t, u, c, Z, aa, ab int32
	var v, w, x, ac, ad, h, i, j, ae, y, af, z, ag, A, B, C int32
	var g, D, ah, E, F, e, G, H, I, n, o, J, ai, K, L, p int32
	var N, d, aj, f, O, ak, P, Q, al, am, an, R, ao, S, ap, aq int32
	var ar, T, U int32
	var as int64
	q = 0
	if l0 != 0 {
		goto g
	}
	U = -1
h:
	return U
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	k = l3 | 65536
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V != 0 {
		goto i
	}
	r = Fn12199(m, 50)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	if r == 0 {
		return -1
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		b = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	l = m.T0[X].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 0 {
		b = l
		goto d
	}
	return -1
a:
	return 0
d:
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
	t = 8821
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8820
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8817
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8816
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8815
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8811
	u = 8802
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8801
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8823
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8822
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8880
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8881
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	Z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if Z == -554844497 {
		goto k
	}
	v = q
	w = q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	x = 8884
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8885
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+296))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if j != 0 {
		goto m
	}
	if i == 0 {
		goto n
	}
	B = h
	C = i
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	g = B
c:
	*(*int32)(unsafe.Add(a, uint32(g)+436)) = 5
	*(*int32)(unsafe.Add(a, uint32(g)+364)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if D != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	E = 1024
	F = l3 & E
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = int32(uint32(F) >> 10)
	if F != 0 {
		goto r
	}
	e = k
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if H <= 0 {
		goto e
	}
	I = H
	n = G
u:
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = o
	J = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if J != 0 {
		goto v
	}
	p = o
	N = n
w:
	if 0 < p {
		I = p
		n = N
		goto u
	}
e:
	if e&16 != 0 {
		goto x
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aj != 0 {
		goto z
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = e & f
	O = int32(uint32(e) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O & f
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = int32(uint32(e)>>7) & f
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = int32(uint32(e)>>4) & f
	ak = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ak&8087648 | e&133921791
	P = 8
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = O&6 | int32(uint32(e)>>24)&P
	Q = e ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = int32(uint32(Q)>>12) & f
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = int32(uint32(Q)>>(uint(P)%32)) & f
f:
	if l2 != 0 {
		goto A
	}
B:
	if l1 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(an)+36))
	if R == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		goto b
	}
	S = Fn12689(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S
	if S != 0 {
		goto b
	}
	return -1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8882
	ab = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8883
	v = ab
	w = aa
	goto l
m:
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+296)) = j
		g = h
		goto c
	}
	if i == j {
		g = h
		goto c
	}
	Fn12220(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(y)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = af
	g = y
	goto c
n:
	z = Fn12218(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+296)) = z
	B = A
	C = z
	goto o
p:
	Fn13214(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto q
r:
	e = k - E
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto e
v:
	Fn12788(m, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(K+L<<2))) = 0
	p = L
	N = K
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto y
z:
	Fn12755(m, d, e)
	a = m.M
	goto f
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12407(m, al, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
b:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	U = T
	goto h
}
func Fn12991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, l, R, S, n, T, U, V, o, W, X, p, Y, q, b, r int32
	var s, t, u, e, v, g, w, x, Z, aa, y, ab, z, h, A, c int32
	var ac, ad, B, i, C, D, ae, E, af, ag, ah, ai, aj, F, j, ak int32
	var f, G, al, am, an, ao, H, ap, I, J, d, K, L, aq, ar, k int32
	var N, as, at, au, av, aw, ax, O, ay, P, az, aA int32
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if Q&1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if V&2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if q != 0 {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J != 0 {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if O != 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if P != 0 {
		goto q
	}
r:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[T].(func(*base.Module, int32))(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto b
s:
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[R].(func(*base.Module, int32))(m, l)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
		goto t
	}
a:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[W].(func(*base.Module, int32))(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
i:
	Fn13161(m, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto j
k:
	b = q
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t <= 0 {
		goto c
	}
	u = 0
	e = u
	v = u
	g = s
	w = t
v:
	x = *(*int32)(unsafe.Add(a, uint32(e+g)))
	if x != 0 {
		goto w
	}
	z = g
	h = w
x:
	A = v + 1
	if A < h {
		e = e + 4
		v = A
		g = z
		w = h
		goto v
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto y
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = b
	if r != 0 {
		b = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	goto l
w:
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y+e))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = y
	h = ab
	goto x
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac != 24 {
		f = c
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad <= 0 {
		f = c
		goto d
	}
	B = 0
	i = B
	C = c
	D = B
E:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(ae+i)))
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ag].(func(*base.Module, int32))(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ai].(func(*base.Module, int32))(m, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = D + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F < ak {
		i = i + 4
		C = j
		D = F
		goto E
	}
	f = j
d:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G != 0 {
		goto F
	}
G:
	an = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
F:
	al = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[al].(func(*base.Module, int32))(m, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
A:
	Fn12287(m, H, 8904)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	goto D
m:
	d = J
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L != 0 {
		goto I
	}
J:
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k != 0 {
		goto K
	}
L:
	aw = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if K != 0 {
		d = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	goto n
I:
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[aq].(func(*base.Module, int32))(m, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto J
K:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N != 0 {
		goto M
	}
N:
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto L
M:
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[as].(func(*base.Module, int32))(m, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto N
o:
	Fn12842(m, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = 0
	goto p
q:
	az = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[az].(func(*base.Module, int32))(m, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto r
}
func Fn13105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aR, b, Y, f, aS, u, Z, v, w, aa, aT, ab, i, ac, ad int32
	var aU, aV, ae, af, aW, ag, aX, aY, aZ, a0, ah, a1, a2, x, a3, y int32
	var a4, ai, d, aj, z, ak, A, B, al, a5, am, j, C, an, D, E int32
	var ao, a6, ap, k, F, aq, G, H, ar, a7, as, l, I, at, J, K int32
	var au, a8, av, n, L, aw, N, O, ax, a9, ay, o, ba, az, aA, h int32
	var bb, P, aB, Q, R, aC, bc, aD, p, aE, bd, be, q, bf, bg, bh int32
	var bi, bj, c, bk, S, aF, T, U, aG, bl, aH, r, bm, V, aI, W int32
	var X, aJ, bn, aK, s, bo, bp, aL, t, aM, bq, br, aN, aO, bs, aP int32
	var bt, bu, aQ, g int32
	_, _, _, _ = aU, a1, bd, bq
	e = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	if l2 == e {
		g = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if Y != 0 {
		goto p
	}
q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	aU = Fn13005(m, b+44, ad, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = 8771772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	Fn13013(m, l0, l2, 3036, 2, af, ae, 0, 9342479, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag == 0 {
		g = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[aX].(func(*base.Module, int32))(m, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = e
b:
	m.G0 = b + 48
	return g
r:
	aZ = Fn13029(m, l0, l1, f, b+36, b+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		g = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a1 = Fn13113(m, l0, l2, f, ah)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = Fn13109(m, l0, l2, -1, 8609133)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = Fn13110(m, l0, l2, 0, 1073741824, 9241361)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ai == 0 {
		goto d
	}
	d = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aj == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aw = 9003429
	if L == aw {
		goto u
	}
	if L == 0 {
		goto v
	}
	N = L
	O = aw
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ax != a9 {
		goto x
	}
	ay = 1
	if ax != 0 {
		N = N + ay
		O = O + ay
		goto w
	}
	o = 1
e:
	if o == 0 {
		goto c
	}
y:
	Fn13020(m, l0, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if az != 0 {
		d = az
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aA == 0 {
		goto d
	}
	h = aA
z:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bb == 0 {
		goto A
	}
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aE != 0 {
		h = aE
		goto z
	}
d:
	q = Fn13112(m, l0, l2, x, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if q == 0 {
		g = e
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bh = Fn13114(m, l0, 17, bg, ah)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bh
	Fn13111(m, l0, l2, x, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bk == 0 {
		t = c
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = 8657701
	if S == aF {
		goto C
	}
	if S == 0 {
		goto D
	}
	T = S
	U = aF
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != bl {
		goto F
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto E
	}
	r = 1
h:
	if r == 0 {
		t = c
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aI = 9003429
	if V == aI {
		goto G
	}
	if V == 0 {
		goto H
	}
	W = V
	X = aI
I:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ != bn {
		goto J
	}
	aK = 1
	if aJ != 0 {
		W = W + aK
		X = X + aK
		goto I
	}
	s = 1
i:
	if s == 0 {
		t = c
		goto g
	}
	bo = Fn13019(m, l0, c, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bo
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aL == 0 {
		goto f
	}
	t = aL
g:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	bq = Fn13005(m, b+44, aM, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aN = 9248179
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	Fn13013(m, l0, t, 3033, 2, aO, aN, 0, 9341130, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aP == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[bt].(func(*base.Module, int32))(m, aP)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
f:
	if x|y != 0 {
		goto K
	}
	aQ = 0
L:
	g = aQ
	goto b
p:
	f = Y
M:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aS == 0 {
		goto N
	}
O:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ac != 0 {
		f = ac
		goto M
	}
	goto q
N:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = 8771772
	if u == Z {
		goto P
	}
	if u == 0 {
		goto Q
	}
	v = u
	w = Z
R:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aa != aT {
		goto S
	}
	ab = 1
	if aa != 0 {
		v = v + ab
		w = w + ab
		goto R
	}
	i = 1
j:
	if i != 0 {
		goto r
	}
	goto O
P:
	i = 1
	goto j
Q:
	i = 0
	goto j
S:
	i = 0
	goto j
a:
	return 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = 8771772
	if z == ak {
		goto T
	}
	if z == 0 {
		goto U
	}
	A = z
	B = ak
V:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al != a5 {
		goto W
	}
	am = 1
	if al != 0 {
		A = A + am
		B = B + am
		goto V
	}
	j = 1
k:
	if j != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = 8894451
	if C == an {
		goto X
	}
	if C == 0 {
		goto Y
	}
	D = C
	E = an
Z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != a6 {
		goto aa
	}
	ap = 1
	if ao != 0 {
		D = D + ap
		E = E + ap
		goto Z
	}
	k = 1
l:
	if k != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = 8514583
	if F == aq {
		goto ab
	}
	if F == 0 {
		goto ac
	}
	G = F
	H = aq
ad:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ar != a7 {
		goto ae
	}
	as = 1
	if ar != 0 {
		G = G + as
		H = H + as
		goto ad
	}
	l = 1
m:
	if l != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = 8514573
	if I == at {
		goto af
	}
	if I == 0 {
		goto ag
	}
	J = I
	K = at
ah:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au != a8 {
		goto ai
	}
	av = 1
	if au != 0 {
		J = J + av
		K = K + av
		goto ah
	}
	n = 1
n:
	if n == 0 {
		goto y
	}
	goto c
T:
	j = 1
	goto k
U:
	j = 0
	goto k
W:
	j = 0
	goto k
X:
	k = 1
	goto l
Y:
	k = 0
	goto l
aa:
	k = 0
	goto l
ab:
	l = 1
	goto m
ac:
	l = 0
	goto m
ae:
	l = 0
	goto m
af:
	n = 1
	goto n
ag:
	n = 0
	goto n
ai:
	n = 0
	goto n
u:
	o = 1
	goto e
v:
	o = 0
	goto e
x:
	o = 0
	goto e
aj:
	bd = Fn13015(m, l0, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
A:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = 8894451
	if P == aB {
		goto ak
	}
	if P == 0 {
		goto al
	}
	Q = P
	R = aB
am:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aC != bc {
		goto an
	}
	aD = 1
	if aC != 0 {
		Q = Q + aD
		R = R + aD
		goto am
	}
	p = 1
o:
	if p != 0 {
		goto aj
	}
	goto B
ak:
	p = 1
	goto o
al:
	p = 0
	goto o
an:
	p = 0
	goto o
C:
	r = 1
	goto h
D:
	r = 0
	goto h
F:
	r = 0
	goto h
G:
	s = 1
	goto i
H:
	s = 0
	goto i
J:
	s = 0
	goto i
K:
	aQ = q
	goto L
}
func Fn13225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ao, b, G, H, k, r, s, g, I, J, h, K, L, ap, N int32
	var O, t, c, u, aq, P, Q, R, S, v, T, U, l, d, n, o int32
	var ar, w, V, W, p, as, at, au, av, aw, ax, x, e, X, y, Y int32
	var Z, ay, az, aA, q, z, f, aa, A, ab, i, ac, ad, B, C, aB int32
	var ae, af, aC, aD, ag, ah, ai, aj, ak, aE, D, al, j, aF, aG int32
	var am, E, an, aH int64
	F = 0
	ao = m.G0
	b = ao - 1056
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if uint32(l1) < 2 {
		goto b
	}
	if uint32(l1) <= 63 {
		goto m
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	E = base.I64_extend_i32_u(l1)
	an = base.I64_clz(E)
	p = base.B2i32(E<<(uint(an)%64)&288230376151711743 != am) + base.I32_wrap_i64(int64(uint64(E)>>(uint(58-an)%64)))
	as = Fn13226(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	au = Fn13226(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	aw = Fn13226(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x < 2 {
		goto o
	}
	e = x
p:
	if e != 2 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aA) < uint32(az) {
		j = e
		goto c
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = ai + aj
	if uint32(ai) < uint32(aj) {
		goto s
	}
e:
	Fn13227(m, l0, b+16, 2, b+1048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	j = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	aF = Fn13226(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto n
	}
b:
	m.G0 = b + 1056
	return
m:
	G = 1
	if uint32(G) < uint32(l1) {
		goto t
	}
u:
	goto b
t:
	H = 4
	k = G
	r = -1
	s = H + l0 - H
v:
	g = k - 1
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0+g<<(uint(I)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l0+k<<(uint(I)%32))))
	K = Fn13224(m, J, h)
	a = m.M
	if K == -2 {
		goto f
	}
	if 0 <= K {
		goto f
	}
	L = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn13224(m, h, ap)
	a = m.M
	if N == -2 {
		d = L
		goto d
	}
	if 0 < N {
		d = L
		goto d
	}
	O = Fn13224(m, h, J)
	a = m.M
	if O == -2 {
		goto g
	}
	if 0 <= O {
		goto g
	}
	d = g
d:
	n = s
	o = r
w:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ar
	if o == -1 {
		w = d
		goto h
	}
	if uint32(d) <= uint32(o) {
		n = n - 4
		o = o - 1
		goto w
	}
	w = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+w<<2))) = h
f:
	V = 1
	W = k + V
	if W != l1 {
		k = W
		r = r + V
		s = s + 4
		goto v
	}
	goto u
g:
	t = 0
	c = int32(uint32(g) >> 1)
	u = g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)))
	P = Fn13224(m, h, aq)
	a = m.M
	Q = 0
	if base.B2i32(P != -2)&base.B2i32(P <= Q) == Q {
		goto y
	}
	S = u - c
	if uint32(S) <= 1 {
		goto z
	}
	v = c
	T = u
	U = S
A:
	t = v
	c = int32(uint32(U)>>1) + v
	u = T
	goto x
i:
	if uint32(g) < uint32(l) {
		w = l
		goto h
	}
	d = l
	goto d
z:
	l = c + 1
	goto i
y:
	R = c - t
	if 2 <= uint32(R) {
		v = t
		T = c
		U = R
		goto A
	}
	l = c
	goto i
a:
	return
o:
	j = x
	goto c
B:
	j = al
	goto c
j:
	al = 1
	if al < D {
		e = D
		goto p
	}
	goto B
k:
	q = e - 1
	z = X
C:
	f = b + 16 + z
	aa = 4
	A = *(*int32)(unsafe.Add(a, uint32(f-aa)))
	ab = f - 12
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = A + i
	ad = f - 20
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = q + 1
	if uint32(aa) <= uint32(C) {
		goto D
	}
	ae = 0
E:
	af = base.B2i32(uint32(B) <= uint32(ac)) | ae
	if base.B2i32(af == 0)&base.B2i32(uint32(A) < uint32(i)) != 0 {
		D = C
		goto j
	}
	if af == 0 {
		goto l
	}
	if uint32(i) <= uint32(A) {
		goto l
	}
	Fn13227(m, l0, b+16, q, b+1048)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i + B
	aH = *(*int64)(unsafe.Add(a, uint32(f-8)))
	*(*int64)(unsafe.Add(a, uint32(f-16))) = aH
F:
	ag = 1
	ah = q - ag
	if ah != ag {
		q = ah
		z = z - 8
		goto C
	}
	goto r
q:
	X = e << 3
	y = X + (b + 16)
	Y = *(*int32)(unsafe.Add(a, uint32(y-12)))
	Z = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if uint32(Y) <= uint32(Z) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y-20)))
	if uint32(ay) <= uint32(Y+Z) {
		goto k
	}
	j = e
	goto c
D:
	aB = *(*int32)(unsafe.Add(a, uint32(f-28)))
	ae = base.B2i32(uint32(aB) <= uint32(i+B))
	goto E
l:
	Fn13227(m, l0, b+16, C, b+1048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto F
s:
	if l1 != ak {
		D = 2
		goto j
	}
	goto e
	goto e
}
func Fn13284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, D, d, E, l, F, r, G, H, s, t, u, I, v, w, p int32
	var x, y, i, f, J, K, z, L, b, N, n, O, P, Q, R, A int32
	var j, g, S, T, B, U, c, V, o, W, X, Y, e, Z, aa, ab int32
	var h, k int64
	var C float64
	q = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == q {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	switch G - 1 {
	case 0, 8:
		goto i
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, d+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, d+32)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8592135
	Fn13230(m, l0, 23, 9315432, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
i:
	s = 1
	t = l - s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != s {
		goto j
	}
	v = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = u + t<<2
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if p != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if i == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K - 1
	e = f
b:
	Fn13234(m, l0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aa, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(u+l<<2-8)))
	v = I
	goto k
n:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	C = base.F64_convert_i32_s(R)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	S = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T - 1
	e = g
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if x != 0 {
		goto n
	}
	goto m
d:
	z = 0
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		e = z
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+132))
	P = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12269(m, O, 0, P, 12, n+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = z
	goto b
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	e = b
	goto b
e:
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	c = m.T0[U].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		e = B
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+132))
	X = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12269(m, W, 0, X, 12, o+136)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = B
	goto b
p:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	e = c
	goto b
}
func Fn13511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, W, d, X, Y, Z, aa, z, ab, ac, ad, f, ae, af, ag, ah int32
	var A, ai, aj, ak, B, al, am, an, C, p, D, g, q, r, s, h int32
	var ao, ap, aq, e, ar, as, at, au, av, aw, ax, ay, az, E, i, F int32
	var j, k, aA, aB, aC, G, H, I, J, K, L, l, aD, aE, aF, N int32
	var O, P, Q, R, S, t, aG, n, o, aH, T, u, v, aI, aJ, U int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, V, aS, aT, aU, aV, aW, aX int32
	var aY, x, aZ, a0, a1, y, a2, b int32
	c = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if X != 0 {
		f = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+40)))
	if aa&8 != 0 {
		f = c
		goto c
	}
	z = 0
	ab = Fn13489(m, l0, 9, z, 769, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = c
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	f = base.B2i32(ad < 770)
c:
	ae = Fn13714(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	if l1 == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = an
k:
	if C <= 0 {
		goto l
	}
	if f != 0 {
		goto m
	}
	p = 65534
n:
	if am&128 != 0 {
		goto o
	}
	D = p
p:
	g = 1
	q = c
	r = c
q:
	s = g - 1
	h = 0
	if l1 == h {
		e = h
		goto d
	}
	if s < 0 {
		e = h
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= s {
		e = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+s<<2)))
	e = aq
d:
	ar = Fn13716(m, l0, e, 65537, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+96))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, l2, d+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	if q != 0 {
		t = 1
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	E = e + az&8
	i = *(*int32)(unsafe.Add(a, uint32(E)+32))
	F = 0
	j = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if j != k {
		goto t
	}
	K = F
u:
	L = K
v:
	if L < 0 {
		t = F
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if i != l {
		goto w
	}
	R = 0
x:
	S = R
y:
	t = base.B2i32(S <= 0)
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = t
	o = aG + r
z:
	if l1 == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aH
B:
	if g < T {
		goto C
	}
D:
	if n != 0 {
		goto E
	}
	u = 8670636
F:
	if o == 0 {
		v = u
		goto f
	}
	if n != 0 {
		goto G
	}
	v = u
f:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2299, 8539688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = 0
	Fn13998(m, l0, 80, 181, v, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = U
b:
	m.G0 = d + 16
	return b
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2238, 8539688)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 80, 191, A, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = c
	goto b
i:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2243, 8539688)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 80, 786691, B, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = c
	goto b
s:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2277, 8539688)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 786691, y, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = y
	goto b
G:
	if f == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, 23315180, l2, d+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2310, 8539688)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 80, 786691, w, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = w
	goto b
j:
	C = -1
	goto k
l:
	v = 8670636
	goto f
m:
	p = 65532
	goto n
o:
	D = p - 2
	goto p
r:
	n = q
	o = r
	goto z
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+116))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+40)))
	if aC&8 == 0 {
		goto H
	}
	if j == 256 {
		goto I
	}
	H = j
J:
	if k == 256 {
		goto K
	}
	I = k
L:
	if I < H {
		goto M
	}
	J = 1
N:
	K = J
	goto u
H:
	if j < k {
		goto O
	}
	G = 1
P:
	L = G
	goto v
O:
	G = -1
	goto P
I:
	H = 65280
	goto J
K:
	I = 65280
	goto L
M:
	J = -1
	goto N
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+116))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+40)))
	if aF&8 == 0 {
		goto Q
	}
	if i == 256 {
		goto R
	}
	O = i
S:
	if l == 256 {
		goto T
	}
	P = l
U:
	if P < O {
		goto V
	}
	Q = 1
W:
	R = Q
	goto x
Q:
	if i < l {
		goto X
	}
	N = 1
Y:
	S = N
	goto y
X:
	N = -1
	goto Y
R:
	O = 65280
	goto S
T:
	P = 65280
	goto U
V:
	Q = -1
	goto W
A:
	T = -1
	goto B
C:
	if uint32(o) < uint32(D) {
		g = g + 1
		q = n
		r = o
		goto q
	}
	goto D
E:
	u = 0
	goto F
g:
	V = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if aS&128 == 0 {
		b = V
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+96))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, 23315244, l2, d+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		b = V
		goto b
	}
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8984303, 2319, 8539688)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 80, 786691, x, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = x
	goto b
}
func Fn14361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, h, r, f, k, g, l, n, o, c, s, t, D, p, u int32
	var v, E, F, G, H, I, w, J, x, K, i, L, y, z, A, B int32
	var q, C, N, O, j, P, d int32
	var Q, R, S, T, U, V int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = e & 512
	if h != 0 {
		goto d
	}
	r = 4
e:
	f = *(*int32)(unsafe.Add(a, uint32(b+r)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10, 11:
		goto m
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(e)>>7)&4)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k != n {
		goto n
	}
	o = 0
o:
	switch l1 - 114 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 14:
		goto r
	case 16:
		goto s
	case 19:
		d = o
		goto a
	}
i:
	d = 0
a:
	return d
d:
	r = 0
	goto e
m:
	return 1
l:
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	return 1
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return P
q:
	if l3 == 0 {
		d = 1
		goto a
	}
	if h != 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if b == 0 {
		j = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		j = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == A {
		j = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if B != 0 {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	O = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	j = q
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	return 1
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto w
	}
x:
	Fn14500(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto y
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(x))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = V
	return 1
h:
	if l3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e & -4097
	return 1
g:
	if e&4096 == 0 {
		goto A
	}
B:
	return base.B2i32(g == 0)
r:
	if l2 < 0 {
		goto C
	}
	if o+g < l2 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + n
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E - l2
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F - l2
	return l2
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		d = 1
		goto a
	}
	if h == 0 {
		goto D
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	return 1
n:
	o = k - n
	goto o
D:
	if e&1024 == 0 {
		goto E
	}
	p = c
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(u))) = R
	return 1
E:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	p = D
	goto F
G:
	base.MemoryFill(m, s, int32(0), t)
	goto H
C:
	return -1
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if G != 0 {
		d = 0
		goto a
	}
	goto B
z:
	return g
w:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	goto x
y:
	return 0
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	return 1
u:
	base.MemoryCopy(m, A, z, B)
	goto v
}
func Fn14456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, av, aw, C, c, D, E, F, g, o, p, G, q, H, I int32
	var ax, ay, J, r, az, aA, s, h, i, j, aB, K, aC, k, L, N int32
	var O, d, l, P, Q, aD, R, t, aE, S, T, U, aF, V, u, aG int32
	var W, v, X, w, Y, Z, aa, ab, aH, ac, x, aI, ad, ae, y, af int32
	var ag, e, ah, n, ai, aJ, aj, z, aK, ak, al, am, aL, an, A, aM int32
	var ao, ap, aq, B, ar, as, at, au, aN, aO int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = Fn14412(m, l0, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto d
	}
	D = c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E != 0 {
		goto f
	}
	F = c
g:
	g = 0
	o = c
	p = f
	G = f
	q = f
	H = f
h:
	I = 2
	ax = *(*int32)(unsafe.Add(a, uint32(F+p<<(uint(I)%32))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = 31
	r = ax & ((g - ay) >> (uint(J) % 32))
	az = *(*int32)(unsafe.Add(a, uint32(D+q<<(uint(I)%32))))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = az & ((g - aA) >> (uint(J) % 32))
	*(*int32)(unsafe.Add(a, uint32(o))) = r + G - s
	if s == r {
		goto i
	}
	h = base.B2i32(uint32(r) < uint32(s))
j:
	i = 0 - h
	j = g + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = 31
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != b {
		g = j
		o = o + 4
		p = int32(uint32(j-aC)>>(uint(K)%32)) + p
		G = i
		q = int32(uint32(j-aB)>>(uint(K)%32)) + q
		H = h
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = b - 1
	if L == 0 {
		goto k
	}
	O = 0
	d = c
	l = k
	P = O
	Q = O
l:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aD & i
	t = R + P
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	S = t + aE
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	T = 4
	U = d + T
	aF = *(*int32)(unsafe.Add(a, uint32(l+T)))
	V = aF & i
	u = V + (base.B2i32(uint32(S) < uint32(t)) + base.B2i32(uint32(t) < uint32(R)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	W = u + aG
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	v = base.B2i32(uint32(u) < uint32(V)) + base.B2i32(uint32(W) < uint32(u))
	X = 8
	w = Q + 2
	if b&-2 != w {
		d = d + X
		l = l + X
		P = v
		Q = w
		goto l
	}
	if b&1 == 0 {
		ae = v
		goto m
	}
	Y = v
	Z = w
n:
	aa = Z << 2
	ab = c + aa
	aH = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	ac = aH & i
	x = ac + Y
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = x + aI
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	ae = base.B2i32(uint32(x) < uint32(ac)) + base.B2i32(uint32(ad) < uint32(x))
m:
	y = ae - h
	if L == 0 {
		goto o
	}
	ag = 0
	e = c
	ah = ag
	n = k
	ai = ag
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = aJ & y
	z = aj + ah
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = z + aK
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = 4
	am = e + al
	aL = *(*int32)(unsafe.Add(a, uint32(n+al)))
	an = aL & y
	A = an + (base.B2i32(uint32(ak) < uint32(z)) + base.B2i32(uint32(z) < uint32(aj)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = A + aM
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	ap = base.B2i32(uint32(A) < uint32(an)) + base.B2i32(uint32(ao) < uint32(A))
	aq = 8
	B = ai + 2
	if b&-2 != B {
		e = e + aq
		ah = ap
		n = n + aq
		ai = B
		goto p
	}
	if b&1 == 0 {
		goto a
	}
	ar = ap
	as = B
q:
	at = as << 2
	au = c + at
	aN = *(*int32)(unsafe.Add(a, uint32(au)))
	aO = *(*int32)(unsafe.Add(a, uint32(k+at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aN + (aO&y + ar)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return 1
b:
	return 0
c:
	return 0
d:
	D = C
	goto e
f:
	F = E
	goto g
i:
	h = H
	goto j
k:
	N = 0
	Y = N
	Z = N
	goto n
o:
	af = 0
	ar = af
	as = af
	goto q
}
func Fn14656(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, I, b, c, f, J, K, L, N, O, P, Q, k, h, l, n int32
	var o, p, q, r, s, t, u, i, v, w, x, R, S, T, U, y int32
	var d, V, W, X, Y, z, A, Z, aa, B, ab, ac, ad, ae, af, C int32
	var ag, ah, ai, D, aj, E, ak, al, am, an, ao, F, ap, aq, ar, as int32
	var at, G, au, H, av, aw, ax, ay, az, aA, aB, j, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, g int32
	_, _, _ = ag, aF, aN
	e = 0
	I = m.G0
	b = I - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = Fn16143(m, b, 50, K, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		g = e
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = Fn15682(m, O, b - -64, 80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 2 {
		goto e
	}
	k = 1431192645
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = 8
	n = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(h, l)
	if n == k {
		goto f
	}
	s = k
	t = n
g:
	if uint32(t) < uint32(s) {
		goto h
	}
	u = 1
i:
	i = u
j:
	if i != 0 {
		goto k
	}
	v = 0
l:
	w = v
	x = base.B2i32(i != 0)
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = Fn16880(m, S, 52, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto d
	}
	y = 0
	d = Fn16985(m, y, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = Fn14644(m, l0, 52, W, d, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < X {
		goto o
	}
	z = 809
	A = 524334
p:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8987065, z, 8821977)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 46, A, B, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14588(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15908(m, aL, 8987065, 1269)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn15080(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 144
	return g
a:
	return 0
e:
	w = b
	x = 1
	goto m
f:
	o = 17920
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	q = 8
	r = (p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))) & 65535
	if r == o {
		i = 0
		goto j
	}
	s = o
	t = r
	goto g
h:
	u = -1
	goto i
k:
	v = b
	goto l
d:
	ae = Fn14646(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto q
	}
	ag = Fn15080(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai
s:
	if f == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = Fn15542(m, c, b+60, w, D, E, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al <= 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an | 1024
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ao
v:
	if x == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn14188(m, at, b+56, 23349124)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto b
	}
	av = Fn15547(m, c, H, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto b
	}
	ax = Fn15549(m, c, 0, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15908(m, az, 8987065, 1255)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = Fn15905(m, aB, 8987065, 1256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if j == 0 {
		goto b
	}
	aD = Fn15549(m, c, j, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		goto b
	}
	aF = Fn15080(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn14152(m, aH, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 1
	goto c
o:
	Fn14588(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	z = 802
	A = 524299
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto v
r:
	D = 0
	goto s
t:
	E = 0
	goto u
w:
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = Fn14649(m, 23349124, F, F, ap, aq, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		g = 1
		goto c
	}
	goto b
	goto b
}
func Fn14895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bd, c, be, bf, b, bg, bh, bi, ah, bj, v, bk, bl, ai, bm int32
	var i, bn, w, aj, bo, bp, bq, br, x, bs, bt, ak, bu, bv, bw, bx int32
	var by, al, bz, am, d, bA, bB, bC, an, bD, bE, bF, bG, bH, ao, bI int32
	var bJ, bK, bL, bM, ap, bN, bO, bP, j, y, z, A, bQ, aq, bR, B int32
	var p, ar, as, at, C, au, av, D, E, aw, ax, F, G, ay, H, I int32
	var az, J, K, aA, aB, aC, aD, aE, aF, aG, aH, bS, L, aI, aJ, N int32
	var aK, O, P, aL, Q, R, aM, S, T, aN, aO, U, q, bT, bU, V int32
	var bV, k, bW, aP, aQ, aR, aS, W, l, aT, aU, aV, bX, aW, X, n int32
	var Y, aX, aY, bY, bZ, aZ, a0, a1, a2, a3, r, b0, b1, Z, b2, o int32
	var a4, e, f, g, h, b3, b4, a5, b5, a6, aa, b6, s, a7, t, ab int32
	var ac, a8, a9, b7, b8, ad, ae, af, ba, b9, ca, ag, cb, cc, bb, bc int32
	var cd, ce int32
	u = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	c = Fn14379(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	Fn14384(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b = Fn14386(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if bn&4096 == 0 {
		am = v
		goto f
	}
	w = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj == w {
		x = w
		goto g
	}
	bo = Fn14411(m, b, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		x = w
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	x = base.B2i32(base.B2i32(br == 0) == 0)
g:
	if x == 0 {
		goto n
	}
	bv = Fn14480(m, b, b, v, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		am = b
		goto f
	}
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8982323, 88, 8407185)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 16, 524291, al, al)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	o = b
c:
	a4 = 0
	e = a4
	f = a4
	g = o
	h = u
b:
	Fn14413(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14855(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
h:
	Fn14383(m, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15908(m, e, 8982323, 145)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	return h
e:
	o = 0
	goto c
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8982323, 66, 8407185)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 16, 524291, ah, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
m:
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8982323, 72, 8407185)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 16, 125, ai, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	o = b
	goto c
f:
	d = Fn14857(m, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	bE = Fn14879(m, i, d, 0, l2, am, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto q
	}
	bJ = Fn14874(m, i, d, b, 0, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto r
	}
	bO = Fn14868(m, i)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = base.I32_div_s(bO+7, int32(8))
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = z - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bQ&4 != 0 {
		goto s
	}
	if z == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(bS+A<<2)))
	aI = 0
	aJ = 16
	N = int32(uint32(L) >> (uint(aJ) % 32))
	if N != 0 {
		goto u
	}
	aK = aI
v:
	if N != 0 {
		goto w
	}
	O = L
x:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto y
	}
	aL = 0
z:
	if P != 0 {
		goto A
	}
	Q = O
B:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto C
	}
	aM = 0
D:
	if R != 0 {
		goto E
	}
	S = Q
F:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto G
	}
	aN = 0
H:
	if T != 0 {
		goto I
	}
	aO = S
J:
	U = A<<5 | base.B2i32(L != aI) | aK | aL | aM | aN + base.B2i32(1 < uint32(aO))
i:
	q = base.I32_div_s(U+7, int32(8))
	if uint32(j) < uint32(q) {
		goto K
	}
	k = Fn15905(m, j, 8982323, 124)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	aQ = j - q
	if aQ != 0 {
		goto M
	}
N:
	aR = k + j - q
	aS = 0
	W = Fn14403(m, b)
	a = m.M
	l = base.I32_div_s(W+7, int32(8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == aS {
		goto O
	}
	if uint32(W+14) < 15 {
		goto P
	}
	aU = 1
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = 2
	X = aV - bX<<(uint(aW)%32)
	n = aV
	Y = l
	aX = aS
Q:
	aY = 31
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+n&-4)))
	aZ = 255
	a0 = X >> (uint(aY) % 32) & int32(uint32(bZ)>>(uint(n<<3)%32)) & aZ
	a1 = a0 + aX
	*(*uint8)(unsafe.Add(a, uint32(Y+(aR-aU)))) = uint8(a1)
	a2 = 1
	a3 = Y - a2
	if a3 != 0 {
		X = X + a2
		n = int32(uint32(n+(aU-aT<<(uint(aW)%32)))>>(uint(aY)%32)) + n
		Y = a3
		aX = base.B2i32(uint32(a1&aZ) < uint32(a0))
		goto Q
	}
R:
	r = l
d:
	if r != q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	e = 0
	f = d
	g = b
	h = 1
	goto b
n:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8982323, 84, 8407185)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 16, 524304, ak, ak)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	o = b
	goto c
p:
	Fn15026(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15027(m, 8982323, 95, 8407185)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 16, 524304, an, an)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = b
	goto c
q:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8982323, 100, 8407185)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 16, 155, ao, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = u
	goto b
r:
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8982323, 110, 8407185)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 16, 155, ap, ap)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = u
	goto b
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aq {
		goto T
	}
	aG = y
U:
	if z != 0 {
		goto V
	}
	aH = 0
W:
	U = aH
	goto i
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	B = bR
	p = A
	ar = y
	as = aq
	at = y
X:
	if p != 0 {
		goto Y
	}
	C = -1
Z:
	au = 0
	av = 16
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	E = int32(uint32(D) >> (uint(av) % 32))
	if E != 0 {
		goto aa
	}
	aw = au
ab:
	ax = 0
	if E != 0 {
		goto ac
	}
	F = D
ad:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto ae
	}
	ay = ax
af:
	if G != 0 {
		goto ag
	}
	H = F
ah:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto ai
	}
	az = 0
aj:
	if I != 0 {
		goto ak
	}
	J = H
al:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto am
	}
	aA = 0
an:
	if K != 0 {
		goto ao
	}
	aB = J
ap:
	if p != 0 {
		goto aq
	}
	aC = aw | base.B2i32(D != ax) | ay | az | aA + base.B2i32(1 < uint32(aB))
ar:
	aD = (C^-1)&32 + ar + aC
	aE = 1
	aF = as - aE
	if aF != 0 {
		B = B + 4
		p = p - aE
		ar = aD
		as = aF
		at = C
		goto X
	}
	aG = aD
	goto U
Y:
	C = at
	goto Z
aa:
	aw = av
	goto ab
ac:
	F = E
	goto ad
ae:
	ay = 8
	goto af
ag:
	H = G
	goto ah
ai:
	az = 4
	goto aj
ak:
	J = I
	goto al
am:
	aA = 2
	goto an
ao:
	aB = K
	goto ap
aq:
	aC = au
	goto ar
V:
	aH = aG
	goto W
t:
	U = 0
	goto i
u:
	aK = aJ
	goto v
w:
	O = N
	goto x
y:
	aL = 8
	goto z
A:
	Q = P
	goto B
C:
	aM = 4
	goto D
E:
	S = R
	goto F
G:
	aN = 2
	goto H
I:
	aO = T
	goto J
K:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8982323, 121, 8407185)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 16, 786691, V, V)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = V
	goto b
L:
	aP = 0
	e = aP
	f = d
	g = b
	h = aP
	goto b
M:
	base.MemoryFill(m, k, int32(0), aQ)
	goto N
O:
	if uint32(W+14) < 15 {
		goto as
	}
	if l == 0 {
		goto R
	}
	base.MemoryFill(m, aR, int32(0), l)
	r = l
	goto d
as:
	r = 0
	goto d
P:
	r = 0
	goto d
S:
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8982323, 129, 8407185)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 16, 524291, Z, Z)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = k
	f = d
	g = b
	h = Z
	goto b
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 != 0 {
		goto at
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b6+a6<<2)))
	if uint32(aa) <= uint32(s) {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aa - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7 - t
	ab = 1
	ac = (a7 - ab) & 15
	if t&ab == 0 {
		ad = t
		ae = ac
		goto k
	}
	a8 = 1
	a9 = t - a8
	if ac != 0 {
		ad = a9
		ae = ac - a8
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b8
	ad = a9
	ae = 15
k:
	if aa == s+ab {
		goto j
	}
	af = ae
	ba = ad
au:
	if af == 0 {
		goto av
	}
	ag = af - 1
aw:
	if ag != 0 {
		goto ax
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cc
	bb = 15
ay:
	bc = ba - 2
	if bc != 0 {
		af = bb
		ba = bc
		goto au
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5 - 1
	goto h
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	ag = 15
	goto aw
ax:
	bb = ag - 1
	goto ay
}
func Fn15870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, cU, b, am, an, ao, cV, a8, cW, ap, E, a9, ba, bb, aq, bc int32
	var bd, ar, as, be, bf, at, au, bg, av, aw, bh, ax, ay, bi, bj, bk int32
	var bl, bm, bn, bo, bp, cX, az, bq, br, aA, bs, aB, aC, bt, aD, aE int32
	var bu, aF, aG, bv, bw, n, e, bx, q, cY, aH, aI, by, cZ, bz, d int32
	var c0, c1, c2, bA, c3, c4, bB, bC, aJ, F, c5, r, bD, bE, bF, c6 int32
	var c7, aK, aL, bG, bH, bI, bJ, bK, G, H, c8, c9, da, db, bL, dc int32
	var bM, dd, g, de, df, s, bN, dg, bO, I, t, bP, dh, bQ, di, h int32
	var u, dj, v, dk, aM, dl, dm, dn, do, J, dp, dq, bR, K, bS, dr int32
	var ds, dt, L, du, bT, dv, bU, dw, bV, dx, dy, aN, dz, i, dA, N int32
	var aO, dB, O, bW, aP, bX, bY, P, aQ, bZ, dC, Q, b0, dD, R, aR int32
	var b1, b2, b3, dE, S, w, b4, dF, j, dG, T, aS, dH, U, b5, aT int32
	var b6, b7, V, aU, b8, dI, W, b9, dJ, X, aV, ca, cb, cc, dK, Y int32
	var x, aW, dL, c, cd, ce, Z, aa, dM, dN, o, p, f, aX, cf, aY int32
	var cg, y, z, ch, ci, aZ, cj, ck, a0, cl, cm, cn, co, cp, ab, dO int32
	var cq, a1, cr, a2, cs, a3, ct, cu, cv, cw, cx, ac, cy, dP, ad, cz int32
	var cA, a4, a5, ae, cB, cC, dQ, af, cD, cE, dR, ag, cF, cG, cH, cI int32
	var A, cJ, dS, ah, cK, a6, a7, ai, cL, cM, dT, aj, cN, cO, dU, ak int32
	var cP, cQ, cR, l, cS, dV, dW, B, C, D, dX, dY, al int32
	var dZ, d0, d1, d2, d3, d4, cT, d5, d6 int64
	k = 0
	cU = m.G0
	b = cU - 144
	m.G0 = b
	if l0 == k {
		al = k
		goto h
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an - 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cV&4 != 0 {
		goto q
	}
	if an == 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(cX+ao<<2)))
	bq = 0
	br = 16
	aA = int32(uint32(az) >> (uint(br) % 32))
	if aA != 0 {
		goto s
	}
	bs = bq
t:
	if aA != 0 {
		goto u
	}
	aB = az
v:
	aC = int32(uint32(aB) >> 8)
	if aC != 0 {
		goto w
	}
	bt = 0
x:
	if aC != 0 {
		goto y
	}
	aD = aB
z:
	aE = int32(uint32(aD) >> 4)
	if aE != 0 {
		goto A
	}
	bu = 0
B:
	if aE != 0 {
		goto C
	}
	aF = aD
D:
	aG = int32(uint32(aF) >> 2)
	if aG != 0 {
		goto E
	}
	bv = 0
F:
	if aG != 0 {
		goto G
	}
	bw = aF
H:
	n = ao<<5 | base.B2i32(az != bq) | bs | bt | bu | bv + base.B2i32(1 < uint32(bw))
m:
	if n == 0 {
		al = k
		goto h
	}
	e = base.I32_div_s(n+7, int32(8))
	bx = e*3 + 4
	q = Fn15906(m, bx, 8986910, 206)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if q == 0 {
		al = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	aH = q + 4
	aI = aH + e
	by = aI + e
	if e < 0 {
		goto I
	}
	cZ = Fn14419(m, l2, by, e, 0, 1)
	a = m.M
	bz = cZ
J:
	if bz < 0 {
		B = k
		goto c
	}
	d = Fn14407(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	c1 = Fn14416(m, l3, l4, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto i
	}
	bA = l4<<3 - n
	if 0 < bA {
		goto K
	}
L:
	if l1 != 0 {
		goto M
	}
	bB = 0
N:
	if bB == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto P
	}
	F = 1
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ != c5 {
		G = F
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bD < r {
		G = F
		goto d
	}
	if aJ != 0 {
		goto R
	}
	bE = -1
S:
	if r < bD {
		goto n
	}
	if r <= 0 {
		goto T
	}
	bF = r<<2 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = bF + c6
	aL = c7 + bF
	bG = r + 1
U:
	bH = *(*int32)(unsafe.Add(a, uint32(aK)))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(bI) < uint32(bH) {
		G = F
		goto d
	}
	if uint32(bH) < uint32(bI) {
		goto n
	}
	bJ = 4
	bK = bG - 1
	if 2 <= bK {
		aK = aK - bJ
		aL = aL - bJ
		bG = bK
		goto U
	}
	H = 0
j:
	if H < 0 {
		goto o
	}
	c8 = Fn14448(m, d, d, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto o
	}
i:
	Fn14406(m, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	B = k
c:
	C = 0
	D = B
e:
	Fn15498(m, D)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn15910(m, q, bx, 8986910, 238)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	al = C
h:
	m.G0 = b + 144
	return al
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < a8 {
		goto V
	}
	bo = am
W:
	if an != 0 {
		goto X
	}
	bp = 0
Y:
	n = bp
	goto m
V:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = cW
	E = ao
	a9 = am
	ba = a8
	bb = am
Z:
	if E != 0 {
		goto aa
	}
	aq = -1
ab:
	bc = 0
	bd = 16
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	as = int32(uint32(ar) >> (uint(bd) % 32))
	if as != 0 {
		goto ac
	}
	be = bc
ad:
	bf = 0
	if as != 0 {
		goto ae
	}
	at = ar
af:
	au = int32(uint32(at) >> 8)
	if au != 0 {
		goto ag
	}
	bg = bf
ah:
	if au != 0 {
		goto ai
	}
	av = at
aj:
	aw = int32(uint32(av) >> 4)
	if aw != 0 {
		goto ak
	}
	bh = 0
al:
	if aw != 0 {
		goto am
	}
	ax = av
an:
	ay = int32(uint32(ax) >> 2)
	if ay != 0 {
		goto ao
	}
	bi = 0
ap:
	if ay != 0 {
		goto aq
	}
	bj = ax
ar:
	if E != 0 {
		goto as
	}
	bk = be | base.B2i32(ar != bf) | bg | bh | bi + base.B2i32(1 < uint32(bj))
at:
	bl = (aq^-1)&32 + a9 + bk
	bm = 1
	bn = ba - bm
	if bn != 0 {
		ap = ap + 4
		E = E - bm
		a9 = bl
		ba = bn
		bb = aq
		goto Z
	}
	bo = bl
	goto W
aa:
	aq = bb
	goto ab
ac:
	be = bd
	goto ad
ae:
	at = as
	goto af
ag:
	bg = 8
	goto ah
ai:
	av = au
	goto aj
ak:
	bh = 4
	goto al
am:
	ax = aw
	goto an
ao:
	bi = 2
	goto ap
aq:
	bj = ay
	goto ar
as:
	bk = bc
	goto at
X:
	bp = bo
	goto Y
r:
	n = 0
	goto m
s:
	bs = br
	goto t
u:
	aB = aA
	goto v
w:
	bt = 8
	goto x
y:
	aD = aC
	goto z
A:
	bu = 4
	goto B
C:
	aF = aE
	goto D
E:
	bv = 2
	goto F
G:
	bw = aG
	goto H
a:
	return 0
I:
	bz = -1
	goto J
o:
	if e < 0 {
		goto au
	}
	db = Fn14419(m, d, aI, e, 0, 1)
	a = m.M
	bL = db
av:
	Fn14406(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bL < 0 {
		B = k
		goto c
	}
	bM = Fn15501(m, l6, 9101795, l7)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = Fn15497(m, bM)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15503(m, bM)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if g != 0 {
		goto aw
	}
ax:
	Fn15498(m, g)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	B = 0
	goto c
K:
	c3 = Fn14488(m, d, d, bA)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto i
	}
	goto L
M:
	bB = d
	goto N
O:
	if d != 0 {
		goto ay
	}
	bC = base.B2i32(l1 != 0)
az:
	H = bC
	goto j
ay:
	bC = -1
	goto az
P:
	F = -1
	goto Q
d:
	H = G
	goto j
R:
	bE = 1
	goto S
n:
	G = bE
	goto d
T:
	H = 0
	goto j
au:
	bL = -1
	goto av
aA:
	J = 0
	dp = Fn15499(m, g, aH, e, J)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		C = J
		D = g
		goto e
	}
	bR = e + 4
	K = bR<<3 - 32
	bS = K - n
aB:
	dr = Fn14416(m, q, bR, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		C = J
		D = g
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dt | 4
	if K < 0 {
		goto k
	}
	L = int32(uint32(K) >> 5)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if du <= L {
		goto k
	}
	bT = K & 31
	if bT == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = dv + L<<2
	dw = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dw & int32(int64(bV<<(uint(bT)%32))^int64(bV))
k:
	if base.B2i32(bS <= 0) == 0 {
		goto aD
	}
aE:
	aN = 0
	dz = m.G0
	i = dz - 16
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dA != 0 {
		w = aN
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == 0 {
		w = aN
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dB == aN {
		goto aF
	}
	O = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O ^ -1
	bW = 1
	aP = O & bW
	if N < 2 {
		w = aP
		goto f
	}
	if N != 2 {
		goto aH
	}
	b2 = aP
	b3 = bW
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(aO+b3<<2)))
	if dE != 0 {
		goto aJ
	}
	S = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S ^ -1
	w = S & b2
f:
	if w != 0 {
		goto l
	}
	b4 = 0
	dF = m.G0
	j = dF - 16
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dG != 0 {
		x = b4
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		x = b4
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dH == 1 {
		goto aL
	}
	U = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U ^ -1
	b5 = 1
	aT = U & b5
	if T < 2 {
		x = aT
		goto g
	}
	if T != 2 {
		goto aN
	}
	cb = aT
	cc = b5
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(aS+cc<<2)))
	if dK != 0 {
		goto aP
	}
	Y = -1
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y ^ -1
	x = Y & cb
g:
	if x != 0 {
		goto l
	}
	aW = 0
	dL = m.G0
	c = dL - 16
	if l1 != 0 {
		goto aR
	}
	cd = aW
aS:
	if cd == 0 {
		goto aT
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dM&4 == 0 {
		goto aU
	}
aV:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto aW
	}
	f = p
aX:
	if f <= 0 {
		ac = aW
		goto aY
	}
	aX = aa
	cf = aW
	aY = Z
	cg = f
aZ:
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = *(*int32)(unsafe.Add(a, uint32(aY)))
	ch = y ^ z
	ci = 31
	aZ = (y - z ^ z | ch ^ y) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	cj = -1
	ck = aZ ^ cj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	a0 = (z ^ (y ^ (z - y) | ch)) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	cl = a0 ^ cj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = 1
	cn = cl&(aZ|cf&ck) | a0&cm
	co = 4
	cp = cg - cm
	if cp != 0 {
		aX = aX + co
		cf = cn
		aY = aY + co
		cg = cp
		goto aZ
	}
	ac = cn
aY:
	if o <= p {
		A = ac
		goto p
	}
	cy = o - f
	if cy&1 != 0 {
		goto a0
	}
	a4 = ac
	a5 = f
a1:
	if cy == 1 {
		A = a4
		goto p
	}
	ae = aa + a5<<2
	cB = o - a5
	cC = a4
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dQ != 0 {
		goto a3
	}
	af = -1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	cD = -1
	cE = af ^ cD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cE
	dR = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if dR != 0 {
		goto a5
	}
	ag = cD
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	cF = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF
	cG = 1
	cH = cF&cG | ag&(cE&cG|cC&af)
	cI = cB - 2
	if cI != 0 {
		ae = ae + 8
		cB = cI
		cC = cH
		goto a2
	}
	A = cH
p:
	if p <= o {
		l = A
		goto b
	}
	cJ = p - f
	if cJ&1 != 0 {
		goto a7
	}
	a6 = A
	a7 = f
a8:
	if cJ == 1 {
		l = a6
		goto b
	}
	ai = Z + a7<<2
	cL = p - a7
	cM = a6
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dT != 0 {
		goto ba
	}
	aj = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cN = -1
	cO = aj ^ cN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cO
	dU = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if dU != 0 {
		goto bc
	}
	ak = cN
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	cP = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	cQ = cP | ak&(cO|cM&aj)
	cR = cL - 2
	if cR != 0 {
		ai = ai + 8
		cL = cR
		cM = cQ
		goto a9
	}
	l = cQ
b:
	cS = l
be:
	if 0 <= cS {
		goto l
	}
	C = 1
	D = g
	goto e
aw:
	s = b + 32
	bN = 0
	if l5 == bN {
		bO = bN
		goto bf
	}
	dg = Fn28022(m, l5)
	a = m.M
	bO = dg
bf:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(s))) = 8445663
	I = b + 52
	if l7 != 0 {
		goto bg
	}
	h = I
bh:
	u = b + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(u))) = 8400527
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dj
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = d2
	v = b + 12
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(v))) = 8870045
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dk
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = d4
	aM = b + 12
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(aM))) = cT
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = dl
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = d6
	dm = Fn15500(m, g, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if 0 < dm {
		goto aA
	}
	goto ax
bg:
	t = b + 12
	bP = 0
	if l7 == bP {
		bQ = bP
		goto bi
	}
	dh = Fn28022(m, l7)
	a = m.M
	bQ = dh
bi:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(t))) = 8549627
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = di
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(I))) = d0
	h = b + 72
	goto bh
bj:
	B = g
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto k
aD:
	dx = Fn14489(m, l0, l0, bS)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		C = J
		D = g
		goto e
	}
	goto aE
l:
	dV = Fn15499(m, g, aH, e, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto aB
	}
	goto bj
aF:
	O = -1
	goto aG
aH:
	bX = 1
	bY = N - bX
	P = aO + 8
	aQ = 0
	bZ = aP
bk:
	dC = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if dC != 0 {
		goto bl
	}
	Q = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	b0 = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q ^ b0
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if dD != 0 {
		goto bn
	}
	R = b0
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R ^ -1
	aR = R & (bZ & Q)
	b1 = aQ + 2
	if bY&-2 != b1 {
		P = P + 8
		aQ = b1
		bZ = aR
		goto bk
	}
	if bY&bX == 0 {
		w = aR
		goto f
	}
	b2 = aR
	b3 = aQ + 3
	goto aI
bl:
	Q = 0
	goto bm
bn:
	R = 0
	goto bo
aJ:
	S = 0
	goto aK
aL:
	U = -1
	goto aM
aN:
	b6 = 1
	b7 = T - b6
	V = aS + 8
	aU = 0
	b8 = aT
bp:
	dI = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if dI != 0 {
		goto bq
	}
	W = -1
br:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	b9 = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W ^ b9
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if dJ != 0 {
		goto bs
	}
	X = b9
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X ^ -1
	aV = X & (b8 & W)
	ca = aU + 2
	if b7&-2 != ca {
		V = V + 8
		aU = ca
		b8 = aV
		goto bp
	}
	if b7&b6 == 0 {
		x = aV
		goto g
	}
	cb = aV
	cc = aU + 3
	goto aO
bq:
	W = 0
	goto br
bs:
	X = 0
	goto bt
aP:
	Y = 0
	goto aQ
aR:
	cd = l0
	goto aS
aT:
	ce = 0
	cS = base.B2i32(l1 == ce) - base.B2i32(l0 == ce)
	goto be
bu:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = ab - dO
	if cq != 0 {
		l = cq
		goto b
	}
	a1 = 0
	if ab <= a1 {
		l = a1
		goto b
	}
	cr = ab<<2 - 4
	a2 = cr + Z
	cs = ab + 1
	a3 = aa + cr
bv:
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ct == cu {
		goto bw
	}
	if uint32(cu) < uint32(ct) {
		goto bx
	}
	cx = -1
by:
	l = cx
	goto b
aU:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dN&4 == 0 {
		goto bu
	}
	goto aV
aW:
	f = o
	goto aX
bw:
	cv = 4
	cw = cs - 1
	if 2 <= cw {
		a2 = a2 - cv
		cs = cw
		a3 = a3 - cv
		goto bv
	}
	l = a1
	goto b
bx:
	cx = 1
	goto by
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	if dP != 0 {
		goto bz
	}
	ad = -1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cz = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz
	cA = 1
	a4 = cz&cA | ad&ac
	a5 = f + cA
	goto a1
bz:
	ad = 0
	goto bA
a3:
	af = 0
	goto a4
a5:
	ag = 0
	goto a6
a7:
	dS = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	if dS != 0 {
		goto bB
	}
	ah = -1
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cK = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cK
	a6 = cK | ah&A
	a7 = f + 1
	goto a8
bB:
	ah = 0
	goto bC
ba:
	aj = 0
	goto bb
bc:
	ak = 0
	goto bd
}
func Fn16235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var f, F, c, b, G, r, H, I, s, J, K, L, N, O, j, t int32
	var P, g, Q, R, u, S, k, T, l, U, v, V, W, X, Y, w int32
	var Z, h, aa, ab, ac, x, ad, y, ae, af, ag, ah, z, ai, n, o int32
	var e, aj, ak, al, am, an, ao, A, ap, B, aq, ar, as, at, au, C int32
	var av, aw, i, ax, p, ay, D, az, aA, aB, aC, aD, aE, aF, E, aG int32
	var aH, q, d, aI int32
	f = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	b = Fn15125(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if b == r {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn15189(m, K, l1, l2, L, b, l7, l8, l9)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = f
		goto b
	}
	j = 0
	if b == j {
		g = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		g = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = P
d:
	if g == 0 {
		goto g
	}
	k = g + l4
	if b == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
i:
	if l == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = U
k:
	if v&33554432 == 0 {
		n = k
		o = l4
		goto c
	}
	V = Fn15141(m, b, 22, 0, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto m
	}
	if l4 < h {
		goto n
	}
	y = l4 - h
	ae = Fn15141(m, b, 17, h, l3+y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		n = k
		o = y
		goto c
	}
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8979876, 77, 8419410)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 35, 786691, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f
b:
	Fn15126(m, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8979876, 34, 8419410)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 35, 524294, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = f
	goto b
g:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8979876, 52, 8419410)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 35, 786690, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = f
	goto b
c:
	e = Fn15906(m, n, 8979876, 83)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		d = f
		goto b
	}
	ak = Fn15131(m, b, e, c+12, l3, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = Fn15134(m, b, e+B, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = aw + B
	if b == 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ax
r:
	if p == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	D = ay
t:
	if D&33554432 == 0 {
		q = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az == 0 {
		q = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = Fn15141(m, b, 16, aA, e+i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB <= 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aH + i
e:
	if l6 != 0 {
		goto v
	}
w:
	if l5 != 0 {
		goto x
	}
y:
	d = e
	goto b
h:
	l = 0
	goto i
j:
	v = 0
	goto k
l:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8979876, 62, 8419410)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 35, 786691, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = f
	goto b
m:
	n = k + h
	o = l4
	goto c
n:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8979876, 70, 8419410)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 35, 119, x, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = f
	goto b
o:
	Fn15908(m, e, 8979876, 87)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8979876, 89, 8419410)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 35, 524294, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = f
	goto b
p:
	Fn15908(m, e, 8979876, 95)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8979876, 97, 8419410)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l2 != 0 {
		goto z
	}
	C = 8878012
A:
	Fn15028(m, 35, 116, C, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	goto b
z:
	C = 8878100
	goto A
q:
	p = 0
	goto r
s:
	D = 0
	goto t
u:
	Fn15908(m, e, 8979876, 110)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8979876, 112, 8419410)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 35, 786691, E, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto y
}
func Fn16427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, P, b, Q, j, k, R, l, n, S, o, p, T, q, r, U int32
	var s, t, V, u, v, W, w, x, X, y, z, Y, Z, aa, ab, A int32
	var ac, g, c, ad, e, f, ae, af, ag, ah, i, h, ai, aj, ak, d int32
	var B, C, al, D, E, am, F, G, an, H, ao, ap, aq, ar, as, I int32
	var J, at, au, K, av, L, aw, ax, N, ay, az, aA int32
	var aB, aC, aD, aE int64
	_ = ag
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 23547576 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn16444(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l1&3 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto f
	}
	n = Fn14410(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
f:
	if l1&1 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if I == 0 {
		goto d
	}
	J = Fn14235(m, 23546596, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if K == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av != 0 {
		goto d
	}
	L = Fn14248(m, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = L
	if L == 0 {
		goto b
	}
d:
	N = 76
	ay = Fn15877(m, 9, b+N, l0+N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn16445(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
i:
	k = Fn14410(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u != 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if A == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	g = ac
y:
	if g <= 0 {
		goto g
	}
	c = Fn16512(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto z
	}
A:
	if c != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c == 0 {
		goto b
	}
	e = 0
D:
	f = Fn15906(m, 20, 8987218, 524)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = Fn16524(m, af, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = 0
	if i == h {
		d = h
		goto e
	}
	if e < 0 {
		d = h
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai <= e {
		d = h
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+e<<2)))
	d = ak
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto E
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		goto G
	}
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		goto I
	}
h:
	H = e + 1
	if g != H {
		e = H
		goto D
	}
	ao = Fn16470(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto g
l:
	p = Fn14410(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	goto m
n:
	r = Fn14410(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	goto o
p:
	t = Fn14410(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if t == 0 {
		goto b
	}
	goto q
r:
	v = Fn14410(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if v == 0 {
		goto b
	}
	goto s
t:
	x = Fn14410(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if x == 0 {
		goto b
	}
	goto u
v:
	z = Fn14410(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		goto b
	}
	goto w
x:
	g = -1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10384
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10385
	goto C
E:
	C = Fn14410(m, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C == 0 {
		goto b
	}
	goto F
G:
	E = Fn14410(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	if E == 0 {
		goto b
	}
	goto H
I:
	G = Fn14410(m, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if G == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn17627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, C, D, f, E, l, F, G, n, H, e, I, J, K, L, N int32
	var O, P, Q, R, S, T, o, i, j, p, q, U, V, W, X, Y int32
	var Z, r, aa, s, g, t, h, ab, ac, ad, ae, af, ag, u, ah, v int32
	var ai, w, aj, ak, al, am, an, x, k, y, ao, ap, aq, ar, as, at int32
	var au, z, av, aw, ax, ay, az, aA, aB, A, b, c, B, aC int32
	var aD, aE int64
	d = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < d {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f&2 != 0 {
		goto e
	}
	B = d
f:
	aC = m.G0
	m.G0 = aC + 32
	return B
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != -1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l3 != 0 {
		goto h
	}
	t = l1
i:
	if t != 0 {
		b = 1
		c = d
		goto a
	}
	h = 0
	if f&4 == h {
		b = h
		c = d
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if f&16 == 0 {
		goto k
	}
	k = f
l:
	if k&1 != 0 {
		goto m
	}
	if k&8 == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l1, l4, l0+40, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = aA & 227
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
o:
	b = 1
	c = l4
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	B = b
	goto f
c:
	A = 0
	b = A
	c = A
	goto a
g:
	if l1 != l3 {
		b = d
		c = d
		goto a
	}
	if l3 == 0 {
		b = d
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l4) < uint32(l+8) {
		b = d
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F&1 != 0 {
		goto p
	}
	n = l
q:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aE
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l4 - n - 8
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-H, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = N | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l0+40, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto c
	}
	o = 8
	i = l1 + o
	j = l3 + o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U&1 != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, i, e, j+e, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if r != 0 {
		goto s
	}
	s = 0
t:
	b = base.B2i32(r != 0)
	c = s
	goto a
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aD
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = G
	goto q
b:
	return 0
r:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, i, e, i+e, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = 1
	c = e + Y + 8
	goto a
s:
	s = e
	goto t
h:
	t = 0
	goto i
j:
	if l3 == 0 {
		goto u
	}
	if f&16 != 0 {
		goto v
	}
	u = l4
w:
	if u != 0 {
		b = h
		c = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if v != 0 {
		goto x
	}
	w = 0
y:
	b = base.B2i32(v != 0)
	c = w
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-ab, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = af | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	b = 1
	c = l4
	goto a
v:
	u = 0
	goto w
x:
	w = l4
	goto y
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-aj, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = an | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	k = x
	goto l
m:
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l1, l4, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		b = h
		c = d
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	as = ar | 8
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto o
n:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn15027(m, 8982025, 434, 8717405)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	z = 0
	Fn15028(m, 57, 119, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	b = h
	c = d
	goto a
}
func Fn18545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, e, H, I, J, K, v, L, N, n, O, w, P, Q, R, o int32
	var S, x, T, U, j, k, V, W, X, Y, Z, aa, p, y, ab, ac int32
	var ad, ae, b, q, af, r, ag, s, ah, f, z, ai, A, g, aj, l int32
	var h, ak, c, i, B, al, C, am, t, an, ao, ap, D, aq, ar, E int32
	var as, u, at, au, d int32
	var av, aw, ax, ay, az, aA, F, aB, aC int64
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch H {
	case 0:
		goto d
	case 1:
		goto e
	default:
		d = 0
	}
b:
	m.G0 = e + 16
	return d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(v) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8984431, 197, 8778700)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 128, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = o
	goto b
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	J = Fn18546(m, l0, l1, l2, l3, I&1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		d = J
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	d = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8984431, 237, 8778882)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 106, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = n
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto k
	}
	T = Fn14403(m, x)
	a = m.M
	U = base.I32_div_s(T+7, int32(8))
	j = U
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	k = Fn15905(m, j, 8984431, 242)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	W = Fn18546(m, l0, k, e+12, j, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 1 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	u = 1
c:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15915(m, k, at, 8984431, 261)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = u
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto j
	}
	goto i
k:
	j = -1
	goto l
m:
	d = 0
	goto b
n:
	u = 0
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	b = ae - 144
	m.G0 = b
	q = Fn15176(m, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = Fn15501(m, ad, 9202863, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r == 0 {
		goto q
	}
	s = Fn15497(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto r
	}
	D = 0
s:
	Fn15498(m, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15503(m, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = D
t:
	m.G0 = b + 144
	if E == 0 {
		u = 0
		goto c
	}
	goto p
q:
	E = 0
	goto t
r:
	f = b + 32
	z = 0
	if q == z {
		A = z
		goto u
	}
	ai = Fn28022(m, q)
	a = m.M
	A = ai
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445663
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8410798
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	av = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aw
	l = b + 72
	if y != 0 {
		goto v
	}
	c = l
w:
	i = b + 12
	B = 0
	if p == B {
		C = B
		goto x
	}
	al = Fn28022(m, p)
	a = m.M
	C = al
x:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8765624
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(t))) = F
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	aB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aC
	ao = Fn15499(m, s, l1, Z, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = base.B2i32(0 < ao)
	goto s
v:
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8695906
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	ax = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = ay
	c = b + 92
	goto w
}
func Fn18631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, b, C, d, j, k, p, l, n, o, q, r, s, Q, R int32
	var S, T, U, x, V, W, X, t, e, u, v, w, g, h, i, D int32
	var E, F, Y, A, G, Z, aa, ab, ac, H, ad, ae, I, af, ag, ah int32
	var ai, aj, ak, y, J, al, am, z, an, K, L, ao, ap, N, aq, O int32
	var ar, B, as, at, au, f int32
	c = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		f = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto f
	}
	d = l1
	j = C
	k = c
	p = c
	l = c
	n = c
	o = c
	q = c
	r = c
	s = c
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch Q - 100 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = k
		e = p
		u = l
		v = n
		w = o
		g = q
		h = r
		i = s
	case 10:
		goto k
	case 12:
		goto l
	}
c:
	D = d + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		d = D
		j = E
		k = t
		p = e
		l = u
		n = v
		o = w
		q = g
		r = h
		s = i
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if F == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	A = Y
n:
	if g != 0 {
		goto o
	}
p:
	if h != 0 {
		goto q
	}
r:
	if e == 0 {
		goto g
	}
	y = 0
	J = l0 + 4
	al = Fn17141(m, J, e, i, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		f = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(J)))
	if z != 0 {
		goto s
	}
t:
	B = 0
	as = Fn17144(m, l0, B, B, e, i, 9130039, B, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		f = y
		goto b
	}
g:
	f = 1
b:
	m.G0 = b + 16
	return f
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if au != 0 {
	}
u:
	goto g
d:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8968196, x, 8612477)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = 0
	goto b
v:
	if l == 0 {
		t = k
		e = p
		u = d
		v = n
		w = o
		g = q
		h = r
		i = d
		goto c
	}
	x = 136
	goto d
e:
	t = k
	e = p
	u = l
	v = n
	w = o
	g = q
	h = r
	i = s
	goto c
l:
	U = Fn28015(m, 8549721, j+1)
	a = m.M
	if U == 0 {
		goto v
	}
	goto e
k:
	T = Fn28015(m, 8870335, j+1)
	a = m.M
	if T != 0 {
		goto e
	}
	if n == 0 {
		t = k
		e = p
		u = l
		v = d
		w = o
		g = q
		h = d
		i = s
		goto c
	}
	x = 125
	goto d
j:
	S = Fn28015(m, 8400528, j+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if o == 0 {
		t = k
		e = p
		u = l
		v = n
		w = d
		g = d
		h = r
		i = s
		goto c
	}
	x = 114
	goto d
i:
	R = Fn28015(m, 8445725, j+1)
	a = m.M
	if R != 0 {
		goto e
	}
	if k == 0 {
		t = d
		e = d
		u = l
		v = n
		w = o
		g = q
		h = r
		i = s
		goto c
	}
	x = 103
	goto d
a:
	return 0
m:
	A = 0
	goto n
o:
	G = 0
	Z = Fn15993(m, g, b+12, G, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = G
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn15908(m, ab, 8985796, 204)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto p
q:
	I = 0
	af = Fn15993(m, h, b+12, I, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		f = I
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15908(m, ah, 8985796, 214)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ak
	goto r
s:
	if z == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)+12))
	K = 1
	L = int32(uint32(an)>>(uint(K)%32)) & K
x:
	if L != 0 {
		goto y
	}
	O = Fn15178(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if O <= 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	goto t
w:
	L = 0
	goto x
y:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8985796, 228, 8529863)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 183, N, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = y
	goto b
	goto u
}
func Fn18686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, N, w, B, c, b, h, i, j, k, o, p, q, r, O, P int32
	var C, D, Q, y, R, E, F, S, z, T, x, U, V, W, s, t int32
	var u, v, e, f, g, l, G, H, I, X, J, Y, Z, aa, ab, ac int32
	var A, K, ad, ae, af, ag, ah, ai, L, aj, ak, al, n int32
	d = 0
	N = m.G0
	w = N - 16
	m.G0 = w
	if l1 == d {
		n = 1
		goto b
	}
	if l0 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
	}
f:
	n = 1
b:
	m.G0 = w + 16
	return n
j:
	n = 0
	goto b
k:
	c = l1
	b = B
	h = d
	i = d
	j = d
	k = d
	o = d
	p = d
	q = d
	r = d
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch O - 100 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		s = h
		t = i
		u = j
		v = k
		e = o
		f = p
		g = q
		l = r
	case 12:
		goto o
	}
c:
	G = c + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		c = G
		b = H
		h = s
		i = t
		j = u
		k = v
		o = e
		p = f
		q = g
		r = l
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = X
q:
	if e == 0 {
		goto g
	}
	Y = Fn17141(m, l0+4, e, l, J)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	n = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8967988, x, 8611668)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	Fn15028(m, 57, 252, 8909657, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	goto b
r:
	if k == 0 {
		s = h
		t = i
		u = j
		v = c
		e = o
		f = p
		g = q
		l = c
		goto c
	}
	x = 85
	goto d
e:
	s = h
	t = i
	u = j
	v = k
	e = o
	f = p
	g = q
	l = r
	goto c
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch R - 97 {
	case 0:
		goto s
	default:
		s = h
		t = i
		u = j
		v = k
		e = o
		f = p
		g = q
		l = r
		goto c
	case 17:
		goto t
	}
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if C != 105 {
		goto u
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if D != 100 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	y = Q
h:
	if y != 0 {
		goto e
	}
	if i == 0 {
		s = h
		t = c
		u = j
		v = k
		e = o
		f = c
		g = q
		l = r
		goto c
	}
	x = 59
	goto d
m:
	P = Fn28015(m, 8445725, b+1)
	a = m.M
	if P != 0 {
		goto e
	}
	if h == 0 {
		s = c
		t = i
		u = j
		v = k
		e = c
		f = p
		g = q
		l = r
		goto c
	}
	x = 48
	goto d
u:
	y = 105 - C
	goto h
v:
	y = 100 - D
	goto h
t:
	T = Fn28015(m, 8549722, b+2)
	a = m.M
	if T == 0 {
		goto r
	}
	goto e
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if E != 115 {
		goto w
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if F != 115 {
		goto x
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	z = S
i:
	if z != 0 {
		goto e
	}
	if j == 0 {
		s = h
		t = i
		u = c
		v = k
		e = o
		f = p
		g = c
		l = r
		goto c
	}
	x = 74
	goto d
w:
	z = 115 - E
	goto i
x:
	z = 115 - F
	goto i
a:
	return 0
p:
	J = 0
	goto q
g:
	if g != 0 {
		goto y
	}
z:
	if f == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, ag, ah, 8985598, 122)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	L = 0
	aj = Fn15993(m, f, l0+12, L, l0+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = L
		goto b
	}
	goto f
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, aa, ab, 8985598, 122)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	A = 0
	K = l0 + 24
	ad = Fn15993(m, g, l0+20, A, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		n = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(af-1048577) < 4293918727 {
		n = A
		goto b
	}
	goto z
	goto f
}
func Fn19192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ai, k, O, P, d, l, g, q, n, o, p, r, s, t, aj int32
	var ak, al, Q, R, am, D, an, A, ao, ap, aq, u, e, v, w, x int32
	var h, i, j, S, T, E, ar, as, y, U, B, V, F, W, G, z int32
	var X, C, Y, H, Z, I, at, au, av, aw, aa, ax, ay, b, ab, ac int32
	var J, ad, K, ae, af, ag, L, c int32
	var az, aA, ah, N, aB, aC, aD, aE, aF, aG, aH, aI int64
	f = 0
	ai = m.G0
	k = ai - 16
	m.G0 = k
	if l0 == f {
		c = f
		goto a
	}
	O = 1
	if l1 == 0 {
		c = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		c = O
		goto a
	}
	d = l1
	l = 0
	g = P
	q = f
	n = f
	o = f
	p = f
	r = f
	s = f
	t = f
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aj - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		u = l
		e = q
		v = n
		w = o
		x = p
		h = r
		i = s
		j = t
	case 8:
		goto m
	case 16:
		goto n
	}
c:
	S = d + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		d = S
		l = u
		g = T
		q = e
		n = v
		o = w
		p = x
		r = h
		s = i
		t = j
		goto j
	}
	if j != 0 {
		goto o
	}
p:
	if h == 0 {
		goto f
	}
	at = Fn15979(m, h, l0+136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = k + 16
	return c
d:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn15027(m, 8965148, A, 8614987)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	Fn15028(m, 57, 252, 8909657, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = 0
	goto a
q:
	if n == 0 {
		u = l
		e = q
		v = d
		w = o
		x = p
		h = r
		i = s
		j = d
		goto c
	}
	A = 149
	goto d
e:
	u = l
	e = q
	v = n
	w = o
	x = p
	h = r
	i = s
	j = t
	goto c
n:
	an = Fn28015(m, 8775263, g+1)
	a = m.M
	if an == 0 {
		goto q
	}
	goto e
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q != 101 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if R != 121 {
		goto s
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	D = am
g:
	if D != 0 {
		goto e
	}
	if p == 0 {
		u = l
		e = d
		v = n
		w = o
		x = d
		h = r
		i = s
		j = t
		goto c
	}
	A = 138
	goto d
l:
	al = Fn28015(m, 8553643, g+1)
	a = m.M
	if al != 0 {
		goto e
	}
	if o == 0 {
		u = l
		e = q
		v = n
		w = d
		x = p
		h = r
		i = d
		j = t
		goto c
	}
	A = 127
	goto d
k:
	ak = Fn28015(m, 8553643, g+1)
	a = m.M
	if ak != 0 {
		goto e
	}
	if l == 0 {
		u = d
		e = q
		v = n
		w = o
		x = p
		h = d
		i = s
		j = t
		goto c
	}
	A = 116
	goto d
r:
	D = 101 - Q
	goto g
s:
	D = 121 - R
	goto g
b:
	return 0
o:
	E = 0
	ar = Fn15979(m, j, k+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		c = E
		goto a
	}
	y = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != 0 {
		goto t
	}
	B = 16
u:
	switch B - 8 {
	case 0, 8:
		goto v
	default:
		G = 0
	}
h:
	if G == 0 {
		c = E
		goto a
	}
	z = l0 + 72
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X != 0 {
		goto w
	}
	C = 16
x:
	switch C - 8 {
	case 0, 8:
		goto y
	default:
		I = 0
	}
i:
	if I == 0 {
		c = E
		goto a
	}
	goto p
v:
	V = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if V != 0 {
		goto z
	}
	F = 16
A:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = F
	W = 1
	if B == F {
		G = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = B
	az = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = az ^ 238
	G = W
	goto h
t:
	B = U
	goto u
z:
	F = V
	goto A
y:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if Y != 0 {
		goto B
	}
	H = 16
C:
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = H
	Z = 1
	if C == H {
		I = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aA ^ 238
	I = Z
	goto i
w:
	C = X
	goto x
B:
	H = Y
	goto C
f:
	if i == 0 {
		goto D
	}
	av = Fn15979(m, i, l0+140)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		c = 0
		goto a
	}
D:
	if e == 0 {
		c = 1
		goto a
	}
	aa = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax != 5 {
		c = aa
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ay != 16 {
		c = aa
		goto a
	}
	b = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ac != 0 {
		goto E
	}
	J = 2
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ad != 0 {
		goto G
	}
	K = 4
H:
	ah = *(*int64)(unsafe.Add(a, uint32(ab)))
	N = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if K != 0 {
		goto I
	}
	ae = 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if J != 0 {
		goto K
	}
	af = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag != 0 {
		goto M
	}
	L = 16
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah ^ 8317987319222330741
	if L == 16 {
		goto O
	}
P:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI
	c = 1
	goto a
E:
	J = ac
	goto F
G:
	K = ad
	goto H
I:
	ae = K
	goto J
K:
	af = J
	goto L
M:
	L = ag
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N ^ 7237128888997146499
	goto P
}
func Fn19202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, q, D, E, F, G, f, H, g, I, J, K, r, L, N int32
	var h, O, P, Q, i, R, S, T, U, j, V, W, X, Y, k, Z int32
	var s, aa, ab, ac, l, ad, n, o, t, u, v, w, ae, af, ag, ah int32
	var ai, p, aj, x, y, ak, al, am, e, an, ao, ap, aq, ar, z, as int32
	var at, au, av, aw, A, ax, d, ay, az, aA, aB, aC, aD, aE, aF, b int32
	var B, aG, aH int64
	_, _, _ = E, I, ay
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch q - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		f = q
	}
j:
	if f != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = 0
	I = Fn19200(m, l0, H, g, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	r = K
l:
	switch r {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
h:
	if l2 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(l3) < uint32(S) {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(l3) <= uint32(W) {
		goto d
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8985154, 514, 8930616)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 36, 106, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	b = k
b:
	m.G0 = c + 16
	return b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		f = G
		goto j
	}
a:
	return 0
m:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8985154, 502, 8930616)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 193, i, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = i
	goto b
n:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8985154, 498, 8930616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 192, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = h
	goto b
k:
	r = f
	goto l
d:
	s = 0
	if l4 == s {
		n = s
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(l5) <= uint32(aa) {
		n = l5
		goto e
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8985154, 523, 8930616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 184, l, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = l
	goto b
o:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8985154, 509, 8930616)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 36, 124, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	b = j
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	o = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = t + o
	if uint32(u) <= uint32(o) {
		goto p
	}
	v = u
q:
	if t != 0 {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = w
	if l2 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, l4, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		x = 0
		y = 0
		goto f
	}
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8985154, 551, 8930616)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 204, p, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = p
	goto b
p:
	v = o
	goto q
r:
	w = v
	goto s
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = Fn19204(m, l0, c+12, ak, al, am, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ao) <= uint32(e) {
		goto u
	}
g:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8985154, 566, 8930616)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 189, z, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn19205(m, l0, aD, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b = base.B2i32(aF == 1)
	goto b
t:
	x = l4
	y = n
	goto f
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, at, e, x, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	B = 1000000000
	ay = Fn27780(m, 0, B, d+8)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aH = base.I64_div_u_s(aG, B)
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aH
	az = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == 0 {
		goto c
	}
	aB = Fn19201(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aB
	goto c
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(e) <= uint32(ap) {
		goto v
	}
	goto g
	goto g
}
func Fn19209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, D, d, b, E, c, o, e, p, F, q, f, r, G, s, g int32
	var t, H, u, h, v, I, w, i, x, J, y, j, z, K, A, k int32
	var B, L, N, O, P, Q, R, S, T, U, C, V, W, l int32
	n = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	b = Fn15906(m, 168, 8985154, 805)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 42
	if l2 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto c
	}
	o = c
	e = l2 + 4
e:
	if o != 8 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
g:
	q = c
	f = l2 + 4
h:
	if q != 9 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
j:
	s = c
	g = l2 + 4
k:
	if s != 10 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
m:
	u = c
	h = l2 + 4
n:
	if u != 15 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
p:
	w = c
	i = l2 + 4
q:
	if w != 7 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
s:
	y = c
	j = l2 + 4
t:
	if y != 18 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
v:
	A = c
	k = l2 + 4
w:
	if A != 19 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 6442450943
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 3600
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 256
	N = m.T0[l3].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	if l1 == 0 {
		goto y
	}
	P = Fn19206(m, b, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(R) <= uint32(S) {
		goto z
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8985154, 854, 8425065)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 194, C, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.T0[l4].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 16
	return l
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p != 0 {
		o = p
		e = e + 8
		goto e
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r != 0 {
		q = r
		f = f + 8
		goto h
	}
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if t != 0 {
		s = t
		g = g + 8
		goto k
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v != 0 {
		u = v
		h = h + 8
		goto n
	}
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if x != 0 {
		w = x
		i = i + 8
		goto q
	}
	goto s
u:
	z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if z != 0 {
		y = z
		j = j + 8
		goto t
	}
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if B != 0 {
		A = B
		k = k + 8
		goto w
	}
	goto c
y:
	l = b
	goto b
z:
	l = b
	goto b
}
func Fn19774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, R, e, S, T, w, k, x, U, y, z, l, V, W, X, Y int32
	var Z, n, aa, o, A, p, B, ab, C, D, c, E, q, F, ac, G int32
	var H, d, ad, r, ae, h, af, ag, ah, ai, I, aj, f, ak, al, am int32
	var J, an, s, ao, ap, t, aq, i, ar, as, K, b, L, at, au, av int32
	var aw, ax, N, ay, O, u, az, aA, P, aB, aC, j, aD, aE, aF, aG int32
	var Q, aH, g int32
	v = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	S = Fn17616(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto e
	}
	k = l1
	x = w
l:
	U = Fn28015(m, 8507675, x)
	a = m.M
	if U == 0 {
		goto m
	}
	y = k + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		k = y
		x = z
		goto l
	}
e:
	l = 0
n:
	if l == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	W = Fn15981(m, l, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8990130, 115, 8530751)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 104, n, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = n
c:
	m.G0 = e + 16
	return g
b:
	g = 0
	goto c
a:
	return 0
f:
	o = 1
	if l1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto g
	}
	p = l1
	B = A
o:
	ab = Fn28015(m, 8531600, B)
	a = m.M
	if ab == 0 {
		goto p
	}
	C = p + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		p = C
		B = D
		goto o
	}
g:
	c = 0
q:
	if l1 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto h
	}
	q = l1
	F = E
r:
	ac = Fn28015(m, 8700517, F)
	a = m.M
	if ac == 0 {
		goto s
	}
	G = q + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		q = G
		F = H
		goto r
	}
h:
	d = 0
t:
	if c|d == 0 {
		g = o
		goto c
	}
	if c != 0 {
		goto u
	}
	r = v
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if d != 0 {
		goto w
	}
	h = v
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	if c != 0 {
		goto y
	}
z:
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == 5 {
		goto i
	}
A:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8990130, 131, 8530751)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 104, I, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	l = k
	goto n
p:
	c = p
	goto q
s:
	d = q
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ad
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = ae
	goto x
i:
	f = Fn14198(m, 23330376)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if s != 40 {
		goto C
	}
	i = 160
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = m.G0
	K = 32
	b = as - K
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + K
	L = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	at = Fn14138(m, 23377660, b+20, b+28)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = b + 32
	if at == 0 {
		goto D
	}
	if r != 0 {
		goto E
	}
	O = 0
F:
	u = Fn14222(m, f, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if u < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != aA {
		goto G
	}
	j = u
H:
	if d == 0 {
		goto k
	}
	if j < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	Fn14223(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = o
	goto c
y:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 5 {
		goto A
	}
	goto z
B:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8990130, 135, 8530751)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, 524301, J, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
I:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8990130, 70, 8970538)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 153, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = t
	goto d
C:
	if s == 128 {
		goto J
	}
	if s != 64 {
		goto I
	}
	i = 120
	goto d
J:
	i = 58
	goto d
D:
	Fn14223(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8990130, 144, 8530751)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 524301, N, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
E:
	O = e + 12
	goto F
G:
	if h != 0 {
		goto K
	}
	P = 0
L:
	aB = Fn14222(m, f, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = aB
	goto H
K:
	P = e + 8
	goto L
k:
	Fn14223(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 <= j {
		g = o
		goto c
	}
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8990130, 167, 8530751)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 104, Q, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, b, s, e, X, Y, t, j, Z, u, k, l, g, n, o, h int32
	var v, w, x, aa, p, y, d, ab, ac, z, A, ad, ae, B, af, C int32
	var D, q, E, F, f, r, c, ag, ah, ai, aj, ak, al, am, an, G int32
	var H, I, J, K, ao, L, N, O, P, Q, ap, R, S, T, aq, U int32
	var V, i int32
	W = m.G0
	b = W - 48
	m.G0 = b
	s = l1 + 33
	e = int32(uint32(s) >> 12)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e < X {
		goto g
	}
h:
	j = Fn20255(m, l0, e, b+28)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto i
	}
	k = j
	l = u
j:
	if e != 0 {
		goto k
	}
	g = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if k != 0 {
		i = k
		goto c
	}
	if e != 0 {
		goto m
	}
	n = 136
n:
	o = l + n
	h = l1 - g
	if h != 1 {
		goto d
	}
	v = 32768 - n
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, o, int32(0), v)
d:
	w = l + 16384
	x = h - 1
	aa = *(*int32)(unsafe.Add(a, uint32(o+x<<2)))
	if aa == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto a
	}
	y = p + 33
	d = int32(uint32(y) >> 12)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab <= d {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(ac+d<<2)))
	if z == 0 {
		goto e
	}
	if d != 0 {
		goto o
	}
	A = 136
p:
	D = p
	q = z
	E = A
q:
	if d != 0 {
		goto r
	}
	F = 0
s:
	f = D - F
	r = 0
t:
	c = r + q
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	if f < ag {
		goto u
	}
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	if f < ai {
		goto w
	}
x:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	if f < ak {
		goto y
	}
z:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	if f < am {
		goto A
	}
B:
	G = r + 8
	if G != 16384 {
		r = G
		goto t
	}
	H = f<<2 + E
	I = 16384 - H
	if I == 0 {
		goto a
	}
	base.MemoryFill(m, H+q, int32(0), I)
a:
	J = l2 * 383 & 8191
	K = w + J<<1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if ao == 0 {
		S = K
		goto f
	}
	if h == 0 {
		goto C
	}
	L = g - l1
	N = J
D:
	O = 1
	P = (N + O) & 8191
	Q = w + P<<(uint(O)%32)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ap == 0 {
		S = Q
		goto f
	}
	R = L + 1
	if R != 0 {
		L = R
		N = P
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 68859
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	T = 11
	Fn19918(m, T, 9006668, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	i = T
c:
	m.G0 = b + 48
	return i
i:
	U = 1
	if uint32(j) <= uint32(U) {
		goto E
	}
	V = j
F:
	i = V
	goto c
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	if t != 0 {
		k = 0
		l = t
		goto j
	}
	goto h
b:
	return 0
k:
	g = s&-4096 - 34
	goto l
m:
	n = 0
	goto n
e:
	ad = Fn20255(m, l0, d, b+40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == 0 {
		goto a
	}
	if ad != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto G
	}
	C = 136
H:
	D = af
	q = B
	E = C
	goto q
o:
	A = 0
	goto p
G:
	C = 0
	goto H
r:
	F = y&-4096 - 34
	goto s
u:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = uint16(ah)
	goto v
w:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = uint16(aj)
	goto x
y:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint16(al)
	goto z
A:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint16(an)
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(o+x&4095<<2))) = l2
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(h)
	i = 0
	goto c
E:
	V = U
	goto F
}
func Fn20455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, w, x int64
	var l, h, n, T, y, z, A, f, b, i, U, V, j, B, o, p int32
	var C, D, E, F, G, H, I, k, q, J, K, c, L, r, N, O int32
	var s, g, d, W, X, Y, Z, aa, ab, ac, ad, t, ae, u, af, ag int32
	var ah, v, P, Q, R, S, ai, aj, ak int32
	e = base.I64_extend_i32_u(l4) - base.I64_extend_i32_u(l2)
	if l3 == 0 {
		goto a
	}
	if uint64(e) < 18446744073709551608 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if uint32(l&15) < 3 {
		goto a
	}
	h = base.I32_wrap_i64(e)
	n = 0 - h
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(l)>>4) - 12 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto a
	default:
	}
	y = 1
	if y<<(uint(n)%32)&278 == 0 {
		goto a
	}
	f = y
	b = 1 - h
c:
	i = l1 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
	V = U | l&15
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(V)
	j = l4 - f
	if j != 0 {
		goto i
	}
j:
	B = (b - 1) & 3
	if B != 0 {
		goto k
	}
	H = j
	I = b
l:
	if uint32(b-2) < 3 {
		goto b
	}
	k = H
	q = I
m:
	J = 8
	*(*int32)(unsafe.Add(a, uint32(q+(i-4)))) = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(k, J)
	K = q - 4
	if K != 1 {
		k = 0
		q = K
		goto m
	}
b:
	return
a:
	if l2 != l4 {
		goto n
	}
o:
	if l3 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, ak+l1, l3, l4)
	goto b
h:
	if e != -4 {
		goto a
	}
	f = 5
	b = 9
	goto c
g:
	if n&11 != 2 {
		goto a
	}
	A = 3
	f = A
	b = A - h
	goto c
f:
	if int32(1)<<(uint(n)%32)&138 == 0 {
		goto a
	}
	z = 2
	f = z
	b = z - h
	goto c
i:
	base.MemoryCopy(m, i+b, l3+f, j)
	goto j
k:
	o = j
	p = b
	C = B
p:
	*(*uint8)(unsafe.Add(a, uint32(p+(i-1)))) = uint8(o)
	D = int32(uint32(o) >> 8)
	E = 1
	F = p - E
	G = C - E
	if G != 0 {
		o = D
		p = F
		C = G
		goto p
	}
	H = D
	I = F
	goto l
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = e + base.I64_extend_i32_u(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.I64_extend_i32_u(r) < w {
		goto q
	}
	v = c
	P = L
r:
	Q = l1 + l2
	R = P - Q
	if R != 0 {
		goto s
	}
t:
	S = base.I32_wrap_i64(e)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj + S
	goto o
q:
	N = base.I32_wrap_i64(w)
	O = 100
	if r != 0 {
		goto u
	}
	s = O
v:
	if uint32(s) < uint32(N) {
		goto w
	}
	g = s
x:
	x = base.I64_extend_i32_u(g)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(Y) <= uint32(c) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(Z) <= uint32(c) {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(aa) {
		goto d
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint32(g) <= uint32(ab) {
		u = c
		goto e
	}
d:
	ac = Fn19944(m, d, c, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto A
	}
	t = ac
B:
	if t != 0 {
		u = t
		goto e
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ae)
	goto b
u:
	s = r << 1
	goto v
w:
	g = N + O
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ah
	P = ag
	goto r
y:
	W = Fn19943(m, d, x)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		t = W
		goto B
	}
A:
	return
z:
	if 129 <= uint32(g) {
		goto d
	}
	u = c
	goto e
s:
	base.MemoryCopy(m, l1+v+l4, Q+v, R)
	goto t
}
func Fn20700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, i, r, s, D, c, j, b, ap, E, t, aq, k, l, n, F int32
	var G, ar, H, I, J, as, o, K, L, N, u, at, O, P, p, au int32
	var Q, R, S, T, av, aw, v, w, x, U, ax, ay, V, W, X, Y int32
	var q, Z, az, aA, y, z, A, aa, aB, aC, ab, ac, e, ad, ae, B int32
	var af, ag, aD, ah, h, C, ai, aE, aF, aG, aH, aI, aJ, aK, aL, aj int32
	var aM, ak, al, aN, aO, am, d, aP, aQ, aR, aS, aT, aU, aV, an, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, g int32
	_, _ = a0, a2
	ao = m.G0
	i = ao - 16
	m.G0 = i
	r = 7
	s = -1
	if l2 == 0 {
		f = r
		g = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		f = r
		g = s
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = Fn19943(m, c, base.I64_extend_i32_u(j)+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if b == 0 {
		f = r
		g = s
		goto a
	}
	if j != 0 {
		goto j
	}
k:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(E)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[75]))))
	if aq < E {
		goto l
	}
m:
	o = 0
	if b == o {
		p = o
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K == 0 {
		p = o
		goto e
	}
	L = K
	N = o
	u = b + 1
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L&255)+uint32(_consts[76]))))
	O = at + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		L = P
		N = O
		u = u + 1
		goto n
	}
	p = O
e:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	Q = p & 255
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p&15)+64)))
	T = R + S*12
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+7)))
	if Q != av {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	v = aw
	w = b
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == U {
		goto p
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[76]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[76]))))
	if ax != ay {
		goto f
	}
q:
	V = 1
	v = v + V
	w = w + V
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	m.G0 = i + 16
	return f
b:
	return 0
j:
	base.MemoryCopy(m, b, D, j)
	goto k
l:
	if t == 91 {
		goto r
	}
	k = t
s:
	l = 1
	n = b
t:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	if k == F {
		goto u
	}
	H = l
	I = F
v:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	J = 1
	l = H + J
	n = n + J
	goto t
r:
	k = 93
	goto s
w:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(as)
	goto m
u:
	G = l + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	if ar != k {
		goto w
	}
	H = G
	I = k
	goto v
g:
	aW = *(*int32)(unsafe.Add(a, _consts[77]))
	if aW != 0 {
		goto x
	}
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[a4].(func(*base.Module, int32))(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	f = an
	g = e
	goto a
c:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aP) <= uint32(b) {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(aQ) <= uint32(b) {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(aS) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	f = d
	g = e
	goto a
A:
	if 0 <= e {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	Fn19984(m, l0, 8573115, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	am = 1
	if c == 0 {
		an = am
		goto g
	}
	d = am
	goto c
d:
	goto A
f:
	W = 1
	X = base.I32_extend16_s(au)
	if X <= W {
		goto C
	}
	Y = X
D:
	q = 0
E:
	Z = R + q*12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if az != Q {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = aA
	z = b
F:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == aa {
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[76]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[76]))))
	if aB != aC {
		goto i
	}
H:
	ab = 1
	y = y + ab
	z = z + ab
	goto F
p:
	if x != 0 {
		goto q
	}
	e = S
	goto d
C:
	Y = W
	goto D
I:
	e = -1
	goto d
i:
	ac = q + 1
	if ac != Y {
		q = ac
		goto E
	}
	goto I
G:
	if A != 0 {
		goto H
	}
	e = q
	goto d
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ae == 0 {
		goto J
	}
	B = ad + 12
	af = -1
K:
	ag = af + 1
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD != ae {
		B = B + 16
		af = ag
		goto K
	}
	ah = ag
L:
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+364))
	if ai == h {
		d = h
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+181)))
	if aE != 0 {
		d = h
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aF != 0 {
		d = h
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+368))
	aH = *(*int32)(unsafe.Add(a, uint32(ad+ah<<4)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+e*12)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aG, 26, aH, aI, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aj == 1 {
		goto M
	}
	if aj&-3 == 0 {
		d = h
		goto c
	}
	ak = 1
	al = 8652067
N:
	Fn19984(m, l0, al, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	d = h
	goto c
J:
	ah = -32768
	goto L
M:
	ak = 23
	al = 8894810
	goto N
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aU == 0 {
		an = d
		goto g
	}
	Fn19923(m, c, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	f = d
	g = e
	goto a
z:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	f = d
	g = e
	goto a
x:
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = 25704416
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = a1 - aY
	a2 = 25704452
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = a3 - 1
	goto y
}
func Fn21082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, i, g, u, j, F, v, G, H, I, b, J, K, L, N int32
	var w, x, y, p, k, O, l, P, Q, q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, z, r, n, A, s, ac, B, o, C, ad, d int32
	var ae, e, t, af, D, h int32
	var E, ag, ah, ai, aj, ak, al, am, an, ao int64
	_, _ = W, Y
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == f {
		h = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 0 < i {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != 0 {
		h = f
		goto b
	}
	H = Fn19928(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
i:
	if i < -4 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	return 0
b:
	return h
j:
	w = base.I32_wrap_i64(E)
	if w != 0 {
		goto k
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	y = 63
	if y <= x {
		goto m
	}
	p = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 1
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	k = p*12 + b + 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O != 0 {
		goto d
	}
	l = c * 56
	P = Fn19928(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto o
	}
p:
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
d:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[77]))
	if S != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
	return l1
s:
	if c != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L == 0 {
		h = f
		goto b
	}
	goto c
f:
	g = l1 + 40
	u = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if j <= 0 {
		goto e
	}
	if j == c {
		goto s
	}
	if j != c-1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if F == j {
		goto c
	}
e:
	v = u - 1
	if v != 0 {
		g = g + 12
		u = v
		goto t
	}
	goto g
a:
	return 0
h:
	E = base.I64_extend_i32_s(i)*12 + 56
	b = Fn19930(m, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	goto i
k:
	base.MemoryFill(m, b, int32(0), w)
	goto l
m:
	p = y
	goto n
u:
	if l != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 0 < z {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = b
	goto b
o:
	q = Fn19930(m, base.I64_extend_i32_u(l))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q != 0 {
		goto u
	}
	goto p
q:
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = Z - 1
	goto r
v:
	base.MemoryFill(m, q, int32(0), l)
	goto w
x:
	r = z
	n = f
z:
	A = r - 1
	s = l1 + 32 + A*12
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < ac {
		goto A
	}
	D = n
B:
	if 2 <= uint32(r) {
		r = A
		n = D
		goto z
	}
	goto y
A:
	B = 0
	o = B
	C = B
C:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ad + n*56 + o
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = ae + o
	ai = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	t = C + 1
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < af {
		o = o + 56
		C = t
		goto C
	}
	D = t + n
	goto B
}
func Fn21125(m *base.Module, l0 int32) {
	a := m.M
	var t, e, f, g, u, v, w, x, y, z, A, B, C, D, c, h int32
	var E, F, G, l, H, I, n, b, o, d, i, J, K, L, p, N int32
	var O, j, P, Q, R, S, T, U, V, W, X, Y, q, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, r, aj, ak, s, k, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	_, _, _, _, _, _, _, _, _, _, _, _ = y, A, H, N, T, V, ad, af, ap, ar, az, aB
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < t {
		goto d
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ak {
		goto f
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	if av != 0 {
		goto h
	}
i:
	aD = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
d:
	e = 0
j:
	f = l0 + 20 + e*24
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if n != 0 {
		goto o
	}
p:
	r = e + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r < aj {
		e = r
		goto j
	}
	goto e
k:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	if u != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[C].(func(*base.Module, int32))(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
q:
	v = *(*int32)(unsafe.Add(a, _consts[79]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 25704416
		z = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = z - w
		A = 25704452
		B = *(*int32)(unsafe.Add(a, _consts[81]))
		*(*int32)(unsafe.Add(a, _consts[81])) = B - 1
		goto r
	}
a:
	return
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn21126(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn21127(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if l != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 0
	H = Fn20134(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto t
o:
	b = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto x
	}
y:
	q = b + 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	if Z != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o != 0 {
		b = o
		goto u
	}
	goto p
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn21126(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn21127(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if p != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 0
	N = Fn20134(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto C
x:
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	if P != 0 {
		goto D
	}
E:
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[X].(func(*base.Module, int32))(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto y
D:
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25704416
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = U - R
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = W - 1
	goto E
z:
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ag - 1
	goto A
f:
	s = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto g
F:
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	if al != 0 {
		goto H
	}
I:
	at = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[at].(func(*base.Module, int32))(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
H:
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25704416
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = aq - an
	ar = 25704452
	as = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = as - 1
	goto I
h:
	aw = *(*int32)(unsafe.Add(a, _consts[79]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25704416
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = aA - ax
	aB = 25704452
	aC = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = aC - 1
	goto i
}
func Fn21441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ae, c, af, f, ag, w, ah, g, x, y, r, z, ai, aj, ak int32
	var al, A, am, an, ao, ap, B, d, j, C, k, D, E, aq, F, G int32
	var ar, H, l, s, I, J, as, K, n, L, o, N, O, h, P, Q int32
	var R, S, T, U, V, p, t, W, X, Y, u, Z, aa, v, ab, ac int32
	var b, q, at, ad, au, av, aw, ax, e int32
	i = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if af&1 == i {
		goto f
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	e = i
a:
	m.G0 = c + 16
	return e
b:
	if l1 == 0 {
		e = b
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		e = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ad != 0 {
		goto g
	}
	if l0 == 0 {
		e = b
		goto a
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw <= 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q & 255
	Fn21519(m, l1, l0, 8952384, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	e = b
	goto a
i:
	g = f + 56
	x = i
j:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(y)
	r = *(*int32)(unsafe.Add(a, uint32(g-20)))
	if r == y {
		goto c
	}
	z = g - 16
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj&1 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, c+15)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto k
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ap)
c:
	B = x + 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if uint32(B) < uint32(d) {
		g = g + 28
		x = B
		goto j
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	if d == 0 {
		goto m
	}
	C = 0
	if d != 1 {
		goto n
	}
	I = C
	J = j
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+I*28)+56)))
	if as&1 != 0 {
		n = J
		goto e
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	n = K
e:
	if n&1 == 0 {
		goto p
	}
	L = d & 3
	o = 0
	if 4 <= uint32(d) {
		goto q
	}
	W = o
	X = o
r:
	Y = X
	u = W*28 + f + 40
	Z = L
s:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa != 0 {
		goto t
	}
	v = Y
u:
	ab = Z - 1
	if ab != 0 {
		Y = v
		u = u + 28
		Z = ab
		goto s
	}
	ac = v
v:
	b = ac
	q = 1
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if ag != 0 {
		goto i
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	b = i
	q = w
	goto b
d:
	return 0
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if an&1 == 0 {
		goto c
	}
	goto l
m:
	b = 0
	q = j
	goto b
n:
	k = f + 84
	D = C
	E = j
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k-28))))
	if aq&1 == 0 {
		goto x
	}
	G = E
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar&1 == 0 {
		goto z
	}
	l = G
A:
	s = D + 2
	if d&-2 != s {
		k = k + 56
		D = s
		E = l
		goto w
	}
	if d&1 == 0 {
		n = l
		goto e
	}
	I = s
	J = l
	goto o
x:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	G = F
	goto y
z:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(H)
	l = H
	goto A
p:
	b = 0
	q = n
	goto b
q:
	N = o
	O = o
	h = f + 124
B:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h-28)))
	R = *(*int32)(unsafe.Add(a, uint32(h-56)))
	S = *(*int32)(unsafe.Add(a, uint32(h-84)))
	if S != 0 {
		goto C
	}
	T = O
D:
	if R != 0 {
		goto E
	}
	U = T
F:
	if Q != 0 {
		goto G
	}
	V = U
H:
	if P != 0 {
		goto I
	}
	p = V
J:
	t = N + 4
	if d&-4 != t {
		N = t
		O = p
		h = h + 112
		goto B
	}
	if L == 0 {
		ac = p
		goto v
	}
	W = t
	X = p
	goto r
C:
	T = S
	goto D
E:
	U = R
	goto F
G:
	V = Q
	goto H
I:
	p = P
	goto J
t:
	v = aa
	goto u
g:
	if l0 == 0 {
		e = b
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if 0 < au {
		goto h
	}
	e = b
	goto a
}
func Fn22237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, E, F, G, t, e, n, u, i, H, I, v, J, K, f int32
	var o, w, j, L, N, x, O, P, g, y, k, Q, R, z, S, A int32
	var T, d, p, U, V, c, q, B, r, C, D, s, l, W int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	h = int32(uint32(b) >> 24)
	if base.B2i32(4294967238 <= uint32(h-123))&base.B2i32(5 < uint32(h-91)) == 0 {
		goto e
	}
	t = h
	e = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(t)
	n = int32(uint32(b) >> 16)
	u = n & 255
	if uint32(u-123) < 4294967238 {
		goto b
	}
	if uint32(u-91) < 6 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(n)
	f = e + 1
g:
	o = int32(uint32(b) >> 8)
	w = o & 255
	if uint32(w-123) < 4294967238 {
		goto c
	}
	if uint32(w-91) < 6 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(o)
	g = f + 1
h:
	y = b & 255
	if uint32(y-123) < 4294967238 {
		goto d
	}
	if uint32(y-91) < 6 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(b)
	d = g + 1
i:
	p = d + l1
	if l2 == 0 {
		goto j
	}
	V = 8250
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(V)
	c = -195
k:
	q = c + l2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+195))))
	if B == 0 {
		goto l
	}
	r = c + p
	*(*uint8)(unsafe.Add(a, uint32(r+197))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q+196))))
	if C == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(r+198))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q+197))))
	if D == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(r+199))) = uint8(D)
	s = c + 3
	if s != 0 {
		c = s
		goto k
	}
	l = s + d + 197
a:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l+l1))) = uint8(W)
	return
e:
	E = 93
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>28))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(G)
	t = 91
	e = 4
	goto f
b:
	i = l1 + e
	H = 91
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
	I = 93
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(I)
	v = 15
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n&v)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>20)&v)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(K)
	f = e + 4
	goto g
c:
	j = l1 + f
	L = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	N = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(N)
	x = 15
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o&x)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>12)&x)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(P)
	g = f + 4
	goto h
d:
	k = l1 + g
	Q = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	R = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(R)
	z = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b&z)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(S)
	A = 4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(A)%32))&z)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(T)
	d = g + A
	goto i
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(U)
	return
l:
	l = c + d + 197
	goto a
n:
	l = c + d + 199
	goto a
m:
	l = c + d + 198
	goto a
}
func Fn22289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, t, u, E, v, F, G, w, H, I, J, c, K, d int32
	var i, L, N, j, O, P, k, Q, R, l, S, T, n, U, V, o int32
	var W, X, p, Y, Z, q, r, x, y, h, z, s, A, e, aa, ab int32
	var ac, ad, ae, af, ag, ah, f, g, ai, aj, ak, B int32
	C = m.G0
	b = C - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	w = 0
	H = Fn22261(m, l0, w, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	B = 0
g:
	m.G0 = b + 32
	return B
d:
	Fn22254(m, l0, b, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto h
	}
	v = base.B2i32(t&2048 == 0)
i:
	if v == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13342(m, F, b, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
j:
	goto e
b:
	return 0
h:
	v = base.B2i32(t&u != u)
	goto i
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	d = 9
	i = J<<(uint(c)%32) | K<<(uint(d)%32)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = L<<(uint(c)%32) | N<<(uint(d)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = O<<(uint(c)%32) | P<<(uint(d)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = Q<<(uint(c)%32) | R<<(uint(d)%32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	n = S<<(uint(c)%32) | T<<(uint(d)%32)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	o = U<<(uint(c)%32) | V<<(uint(d)%32)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	p = W<<(uint(c)%32) | X<<(uint(d)%32)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	q = Y<<(uint(c)%32) | Z<<(uint(d)%32)
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 16
	y = -16711936
	h = 8
	z = int32(uint32((r^base.I32_rotr(r, x))&y)>>(uint(h)%32)) ^ base.I32_rotr(r, h)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = int32(uint32((s^base.I32_rotr(s, x))&y)>>(uint(h)%32)) ^ base.I32_rotr(s, h)
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = 1
	aa = int32(uint32(q) >> (uint(e) % 32))
	ab = int32(uint32(p) >> (uint(e) % 32))
	ac = int32(uint32(o) >> (uint(e) % 32))
	ad = int32(uint32(n) >> (uint(e) % 32))
	ae = int32(uint32(l) >> (uint(e) % 32))
	af = int32(uint32(k) >> (uint(e) % 32))
	if uint32(i-131072) < 4294836223 {
		goto c
	}
	ag = base.I32_div_s(i, int32(2))
	if uint32(j-131072) < 4294836223 {
		goto c
	}
	ah = base.I32_div_s(j, int32(2))
	f = 131072
	g = -131073
	if base.B2i32(uint32(k-f) < uint32(g))|base.B2i32(uint32(l-f) < uint32(g))|base.B2i32(uint32(n-f) < uint32(g))|base.B2i32(uint32(o-f) < uint32(g))|base.B2i32(uint32(p-f) < uint32(g))|base.B2i32(uint32(q-f) < uint32(g)) == 0 {
		goto k
	}
c:
	Fn22243(m, l0, 8846761)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = k
	B = 3
	goto g
k:
	if !(A|z < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = A
		*(*int32)(unsafe.Add(a, uint32(l1)+80)) = z
		*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(ah)
		*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(ag)
		*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(aa)
		*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(ab)
		*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(ac)
		*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(ad)
		*(*uint16)(unsafe.Add(a, uint32(l1)+66)) = uint16(ae)
		*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(af)
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak | 524288
		goto a
	}
	Fn22243(m, l0, 8475916)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, am, A, an, B, ao, C, D, E, F, G, f, h, H, I, J int32
	var K, L, N, b, c, i, j, r, s, O, ap, aq, d, P, ar, e int32
	var k, as, t, at, au, Q, av, l, aw, n, ax, o, ay, R, az, u int32
	var aA, S, aB, T, aC, aD, v, aE, aF, aG, aH, w, aI, aJ, aK, U int32
	var V, W, X, Y, Z, aa, ab, p, q, ac, ad, ae, af, aL, aM, ag int32
	var ah, aN, g, ai, aO, x, aP, aQ, aj, aR, ak, aS, aT, al, aU, aV int32
	var y, aW, aX, aY int32
	z = l2 << 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z+am)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an+z)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ao + l2<<3
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	H = *(*int32)(unsafe.Add(a, uint32(h)+52))
	I = *(*int32)(unsafe.Add(a, uint32(h)+48))
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = int32(uint32(L) >> 1)
	if N != 0 {
		b = F
		c = G
		i = E
		j = D
		r = A
		s = B
		O = N
		for {
			ap = int32(*(*int16)(unsafe.Add(a, uint32(s))))
			aq = int32(*(*int16)(unsafe.Add(a, uint32(r))))
			d = 2
			P = aq << (uint(d) % 32)
			ar = *(*int32)(unsafe.Add(a, uint32(K+P)))
			e = 1
			k = f + ar<<(uint(e)%32)
			as = int32(*(*int16)(unsafe.Add(a, uint32(i))))
			t = as << (uint(e) % 32)
			at = int32(*(*uint16)(unsafe.Add(a, uint32(k+t))))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(at)
			au = *(*int32)(unsafe.Add(a, uint32(P+I)))
			Q = ap << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(H+Q)))
			l = f + (au+av)>>16<<(uint(e)%32)
			aw = int32(*(*uint16)(unsafe.Add(a, uint32(l+t))))
			*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(aw)
			n = 4
			ax = *(*int32)(unsafe.Add(a, uint32(Q+J)))
			o = f + ax<<(uint(e)%32)
			ay = int32(*(*uint16)(unsafe.Add(a, uint32(o+t))))
			*(*uint16)(unsafe.Add(a, uint32(c+n))) = uint16(ay)
			R = 6
			az = int32(*(*int16)(unsafe.Add(a, uint32(i+d))))
			u = az << (uint(e) % 32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(k+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+R))) = uint16(aA)
			S = 8
			aB = int32(*(*uint16)(unsafe.Add(a, uint32(l+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+S))) = uint16(aB)
			T = 10
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(u+o))))
			*(*uint16)(unsafe.Add(a, uint32(c+T))) = uint16(aC)
			aD = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			v = aD << (uint(e) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(k+v))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aE)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(l+v))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(aF)
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(v+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+n))) = uint16(aG)
			aH = int32(*(*int16)(unsafe.Add(a, uint32(j+d))))
			w = aH << (uint(e) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(k+w))))
			*(*uint16)(unsafe.Add(a, uint32(b+R))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l+w))))
			*(*uint16)(unsafe.Add(a, uint32(b+S))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(w+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+T))) = uint16(aK)
			U = j + n
			V = 12
			W = c + V
			X = i + n
			Y = b + V
			Z = r + d
			aa = s + d
			ab = O - e
			if ab != 0 {
				b = Y
				c = W
				i = X
				j = U
				r = Z
				s = aa
				O = ab
				continue
			}
			break
			break
		}
		p = Y
		q = W
		ac = X
		ad = U
		ae = Z
		af = aa
	} else {
		p = F
		q = G
		ac = E
		ad = D
		ae = A
		af = B
	}
	if L&1 != 0 {
		aL = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		ag = 2
		ah = aM << (uint(ag) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(K+ah)))
		g = 1
		ai = f + aN<<(uint(g)%32)
		aO = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
		x = aO << (uint(g) % 32)
		aP = int32(*(*uint16)(unsafe.Add(a, uint32(ai+x))))
		*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aP)
		aQ = *(*int32)(unsafe.Add(a, uint32(ah+I)))
		aj = aL << (uint(ag) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(H+aj)))
		ak = f + (aQ+aR)>>16<<(uint(g)%32)
		aS = int32(*(*uint16)(unsafe.Add(a, uint32(ak+x))))
		*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aS)
		aT = *(*int32)(unsafe.Add(a, uint32(aj+J)))
		al = f + aT<<(uint(g)%32)
		aU = int32(*(*uint16)(unsafe.Add(a, uint32(al+x))))
		*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aU)
		aV = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
		y = aV << (uint(g) % 32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai+y))))
		*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aW)
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(y+ak))))
		*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aX)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(al+y))))
		*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(aY)
	} else {
	}
	return
}
func Fn22748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, k, ae, af, b, l, d, w, e, ag, x, ah, y, ai, aj, o int32
	var z, j, A, B, ak, al, p, am, C, an, q, ao, ap, r, D, E int32
	var F, aq, ar, G, H, I, J, K, L, N, O, f, c, s, as, g int32
	var t, P, u, Q, v, n, R, at, S, T, U, au, V, W, h, i int32
	var av, aw, X, Y, ax, ay, Z, aa, az, aA, ab, ac int32
	ad = m.G0
	k = ad - 144
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	l = 0
	for {
		d = l + k
		w = 96
		e = l + af
		ag = *(*int32)(unsafe.Add(a, uint32(e+128)))
		x = -64
		ah = int32(*(*int16)(unsafe.Add(a, uint32(b-x))))
		y = ag * ah
		ai = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		aj = *(*int32)(unsafe.Add(a, uint32(e)))
		o = 13
		z = ai*aj<<(uint(o)%32) | 1024
		j = 11
		A = (y*-11586 + z) >> (uint(j) % 32)
		B = 32
		ak = *(*int32)(unsafe.Add(a, uint32(e+B)))
		al = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		p = ak * al
		am = *(*int32)(unsafe.Add(a, uint32(e+w)))
		C = 48
		an = int32(*(*int16)(unsafe.Add(a, uint32(b+C))))
		q = am * an
		ao = *(*int32)(unsafe.Add(a, uint32(e+160)))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		r = ao * ap
		D = 2
		E = (p - (q + r)) << (uint(D) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+w))) = A - E
		F = 24
		*(*int32)(unsafe.Add(a, uint32(d+F))) = A + E
		aq = int32(*(*int16)(unsafe.Add(a, uint32(b+B))))
		ar = *(*int32)(unsafe.Add(a, uint32(e-x)))
		G = aq * ar * 10033
		H = y*5793 + z
		I = G + H
		J = (p + r) * 2998
		K = J + (p+q)<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(d+120))) = (I - K) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (K + I) >> (uint(j) % 32)
		L = H - G
		N = J + (r-q)<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(d+72))) = (L - N) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+C))) = (L + N) >> (uint(j) % 32)
		O = l + 4
		if O != F {
			b = b + D
			l = O
			continue
		}
		break
		break
	}
	f = ae + 128
	c = k
	s = 0
	for {
		as = *(*int32)(unsafe.Add(a, uint32(l3+s)))
		g = as + l4
		t = *(*int32)(unsafe.Add(a, uint32(c+20)))
		P = 4
		u = *(*int32)(unsafe.Add(a, uint32(c+P)))
		Q = (t + u) * 2998
		v = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = 13
		R = Q + (v+u)<<(uint(n)%32)
		at = *(*int32)(unsafe.Add(a, uint32(c)))
		S = at<<(uint(n)%32) + 131072
		T = *(*int32)(unsafe.Add(a, uint32(c+16)))
		U = S + T*5793
		au = *(*int32)(unsafe.Add(a, uint32(c+8)))
		V = au * 10033
		W = U + V
		h = 18
		i = 1023
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(R+W)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(W-R)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(aw)
		X = (u - (t + v)) << (uint(n) % 32)
		Y = T*-11586 + S
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(X+Y)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(Y-X)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ay)
		Z = Q + (t-v)<<(uint(n)%32)
		aa = U - V
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(Z+aa)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(aa-Z)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aA)
		ab = 24
		ac = s + P
		if ac != ab {
			c = c + ab
			s = ac
			continue
		}
		break
		break
	}
	m.G0 = k + 144
	return
}
func Fn22763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, X, Y, Z, v, f, i, l, aa, n, b, c, ab, j, o, ac int32
	var w, ad, p, ae, q, x, af, ag, y, g, z, r, s, A, ah, ai int32
	var B, aj, ak, C, al, am, D, E, h, F, G, an, ao, H, ap, aq int32
	var I, ar, as, J, K, L, d, e, at, au, k, av, aw, t, N, O int32
	var P, Q, R, ax, ay, az, aA, u, S, T, U, V, aB, aC, aD int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+124))
	if Y == 8 {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if Z == 12 {
			v = 16
		} else {
			v = 1
		}
		f = v
	} else {
		f = 1
	}
	i = 1
	l = l4 << (uint(i) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = l + aa
	b = W + 4096
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = 10033
	o = f * j
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	w = ab * (o * ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	p = f << 13
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	q = 2048
	x = ad*(p*ae) | q
	af = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	y = af * (f * ag)
	g = 5793
	z = x + y*g
	r = -8192
	s = 65536
	A = (w+z)<<(uint(i)%32)&r + s
	ah = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	B = ah * (o * ai)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	C = aj*(p*ak) | q
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l2)+36)))
	D = al * (f * am)
	E = C + D*g
	h = 12
	F = (B + E) >> (uint(h) % 32)
	G = A + F*g
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	H = an * (o * ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	I = ap * (f * aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	J = ar*(p*as) | q
	K = I*g + J
	L = (H + K) >> (uint(h) % 32) * j
	d = 16
	e = 32766
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(G+L)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(G-L)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(au)
	k = 2147472062
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(F*k+A)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = aw + l
	N = (y*k+x)<<(uint(i)%32)&r + s
	O = -11586
	P = (D*O + C) >> (uint(h) % 32)
	Q = N + P*g
	R = (I*O + J) >> (uint(h) % 32) * j
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(Q+R)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(Q-R)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(P*k+N)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aA + l
	S = (z-w)<<(uint(i)%32)&r + s
	T = (E - B) >> (uint(h) % 32)
	U = S + T*g
	V = (K - H) >> (uint(h) % 32) * j
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(U+V)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(U-V)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(T*k+S)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(aD)
	return
}
func Fn22834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, w, L, N, O, P, x, l, Q, e, j, c, R, n, S int32
	var T, y, o, f, U, p, V, W, z, A, g, k, B, q, C, h int32
	var X, D, Y, E, r, d, i, Z, s, aa, t, F, ab, G, ac, u int32
	var H, ad, ae, af, ag, ah, ai, aj, v, I, ak, J, al int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if K != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e <= 0 {
		g = e
		k = e
		goto b
	}
	j = e<<2 + 23883680
	c = e
i:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l+R<<1))))
	if 0 <= n {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(0-n)>>(uint(T)%32)) != 0 {
		goto d
	}
k:
	y = 1
	if y < c {
		j = j - 4
		c = c - y
		goto i
	}
	A = 0
l:
	g = A
	k = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if q <= g {
		goto m
	}
	v = q
	I = e
n:
	if v <= I {
		goto o
	}
e:
	return 1
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22836(m, l0, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (O + 1) & 7
	P = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x - 1
	goto h
p:
	x = w
	goto q
a:
	return 0
d:
	o = j
	f = c
r:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l+U<<1))))
	if 0 <= p {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if int32(uint32(0-p)>>(uint(W)%32)) != 0 {
		g = c
		k = f
		goto b
	}
t:
	z = 1
	if z < f {
		o = o - 4
		f = f - z
		goto r
	}
	A = c
	goto l
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(n)>>(uint(S)%32)) == 0 {
		goto k
	}
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if int32(uint32(p)>>(uint(V)%32)) == 0 {
		goto t
	}
	g = c
	k = f
	goto b
m:
	C = b + 212
	h = q
u:
	X = *(*int32)(unsafe.Add(a, uint32(b+B<<2+148)))
	D = X + h*3
	if k < h {
		goto v
	}
w:
	E = 2
	r = h<<(uint(E)%32) + 23883680
	d = D - E
	i = h
x:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l+Z<<1))))
	if 0 <= s {
		goto y
	}
	G = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	u = int32(uint32(G-s) >> (uint(ac) % 32))
	if u == G {
		goto f
	}
	if u != 1 {
		goto z
	}
	Fn22837(m, l0, d, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn22837(m, l0, C, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if i < g {
		h = i + 1
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	v = i + 1
	I = aj
	goto n
v:
	Fn22837(m, l0, D-3, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
A:
	Fn22837(m, l0, d, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn22837(m, l0, C, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	Fn22837(m, l0, d, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = r + 4
	d = d + 3
	i = i + 1
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	t = int32(uint32(s) >> (uint(aa) % 32))
	if t == 0 {
		goto f
	}
	if t == 1 {
		goto A
	}
	F = 1
	Fn22837(m, l0, d+F, t&F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
z:
	H = 1
	Fn22837(m, l0, d+H, u&H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b+B<<2+148)))
	J = 3
	Fn22837(m, l0, ak+v*J-J, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, h, H, I, p, J, K, L, q, N, O, P, i, j int32
	var Q, c, r, e, R, S, T, U, d, V, W, f, k, s, X, Y int32
	var t, Z, aa, ab, ac, u, ad, ae, v, g, af, w, l, x, ag, ah int32
	var ai, aj, ak, al, n int32
	var y int64
	var o, z, A, B, C, D, E float64
	F = m.G0
	b = F - 16
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto a
	}
	h = Fn22980(m, l1, l2, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < I {
		goto a
	}
	if l3 < h {
		goto e
	}
	q = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if 0^base.B2i32(q < l2) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = Fn22980(m, l1, N, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	i = O
	j = h
g:
	if base.B2i32(l3 < i)&base.B2i32(j <= l3) == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	e = Fn22975(m, c, base.F64_convert_i32_s(j+r), r, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn22975(m, c, base.F64_convert_i32_s(i+1), 0, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto a
	}
	d = Fn22975(m, c, base.F64_convert_i32_s(l3+1), 0, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < W {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, _consts[83]))
	z = base.F64_div(base.F64_convert_i32_s(d-e), o)
	if base.F64_ge(z, float64(0)) != 0 {
		goto i
	}
	A = float64(-0.5)
j:
	f = base.I32_trunc_sat_f64_s(base.F64_add(z, A))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = base.F64_div(base.F64_convert_i32_s(S-e), o)
	if base.F64_ge(B, float64(0)) != 0 {
		goto k
	}
	C = float64(-0.5)
l:
	k = base.I32_trunc_sat_f64_s(base.F64_add(B, C))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(base.B2i32(k == 12))
	s = Fn22976(m, l1, l2, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto a
	}
	if l3 < s {
		goto m
	}
	u = s
n:
	if k != 12 {
		g = f
		goto c
	}
	ad = Fn22982(m, c, e, d, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		g = f
		goto c
	}
	v = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = v
c:
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		goto a
	}
	if g <= 0 {
		goto o
	}
p:
	w = 0
	D = base.F64_div(base.F64_convert_i32_s(d-u), o)
	if base.F64_ge(D, float64(0)) != 0 {
		goto q
	}
	E = float64(-0.5)
r:
	l = base.I32_trunc_sat_f64_s(base.F64_add(D, E))
	if l < 0 {
		goto s
	}
	x = l
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	if k != 12 {
		n = w
		goto d
	}
	ag = Fn22981(m, c, d, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		n = w
		goto d
	}
	ai = Fn22975(m, c, base.F64_convert_i32_s(d-25), 0, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn22982(m, c, e, ai, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	n = base.B2i32(ak == 0)
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
a:
	m.G0 = b + 16
	return
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
e:
	p = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	if 1^base.B2i32(p < l2) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = Fn22980(m, l1, J, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	i = h
	j = K
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
i:
	A = float64(0.5)
	goto j
k:
	C = float64(0.5)
	goto l
m:
	t = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	if 1^base.B2i32(t < l2) != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn22976(m, l1, Z, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ac {
		goto a
	}
	u = aa
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 12
	goto p
q:
	E = float64(0.5)
	goto r
s:
	x = l + 12
	goto t
}
func Fn24284(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, bb, b, bc, Y, e, c, bd, Z, be, bf, t, i, u, j, bg int32
	var bh, v, bi, k, aa, ab, w, ac, ad, ae, af, ag, ah, d, x, ai int32
	var bj, aj, y, ak, al, h, am, z, an, l, bk, bl, A, bm, n, ao int32
	var ap, B, aq, ar, as, at, au, av, o, aw, bn, bo, ax, ay, C, az int32
	var bp, f, bq, aA, D, p, aB, aC, E, aD, F, aE, G, H, br, bs int32
	var I, bt, aF, aG, bu, bv, bw, bx, aH, aI, aJ, aK, J, aL, aM, by int32
	var bz, K, bA, aN, aO, bB, bC, bD, bE, L, bF, g, bG, aP, N, q int32
	var O, aQ, aR, aS, P, aT, Q, R, bH, bI, S, bJ, aU, aV, bK, bL int32
	var bM, bN, bO, aW, aX, bP, aY, aZ, T, U, r, bQ, a0, bR, bS, bT int32
	var s, bU, a1, bV, bW, bX int32
	var a2, V, W, a3, a4, a5, a6, a7, a8 int64
	var a9, ba float64
	_, _, _, _, _, _, _, _, _ = be, br, bu, bw, bB, bD, bH, bK, bM
	X = 0
	bb = m.G0
	b = bb + -64
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if Y < X {
		goto g
	}
	e = Y >> 5
h:
	c = l0 + 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bd == 0 {
		goto i
	}
	t = -1
	i = e & (e >> 31)
	u = e - i
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j&1 != 0 {
		d = t
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	if bg == 0 {
		d = t
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto j
	}
	v = bh
k:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 0 {
		goto l
	}
	k = j >> 5
m:
	if i < k {
		goto n
	}
	aa = k
o:
	ab = 0
	if ab <= i {
		goto p
	}
	w = ab
q:
	ac = k - w
	if u < ac {
		goto r
	}
	ad = ac
s:
	ae = 0
	if ae <= u {
		goto t
	}
	af = ae
u:
	ag = Fn26957(m, v+w<<1, af, 23929226, t)
	a = m.M
	if ag != 0 {
		goto v
	}
	ah = -1
w:
	d = ah
b:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ai = x >> 5
	if d < 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x < 0 {
		goto y
	}
	y = ai
z:
	if d < y {
		goto A
	}
	ak = y
B:
	al = aj
	h = ak
C:
	if x < 0 {
		goto D
	}
	am = ai
E:
	z = am - h
	an = -1
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l&1 != 0 {
		o = an
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	if bk == 0 {
		o = an
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto F
	}
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 0 {
		goto H
	}
	n = l >> 5
I:
	if h < n {
		goto J
	}
	ao = n
K:
	ap = 0
	if ap <= h {
		goto L
	}
	B = ap
M:
	aq = n - B
	if z < aq {
		goto N
	}
	ar = aq
O:
	as = 0
	if as <= z {
		goto P
	}
	at = as
Q:
	au = Fn26957(m, A+B<<1, at, 23929232, -1)
	a = m.M
	if au != 0 {
		goto R
	}
	av = -1
S:
	o = av
c:
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if ax < 0 {
		goto T
	}
	ay = ax >> 5
U:
	if o < ay-1 {
		goto V
	}
W:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aI == aH {
		goto X
	}
	a2 = base.I64_extend_i32_u(aI)
	if aJ&1 != 0 {
		goto Y
	}
	V = 1
Z:
	aK = int32(uint32(aJ) >> 1)
	if aK != 0 {
		goto aa
	}
	a7 = V
ab:
	a8 = a7
ac:
	a9 = base.F64_convert_i64_u(a8)
	if base.F64_ge(l1, float64(0)) == 0 {
		goto d
	}
	if base.F64_lt(l1, float64(1)) == 0 {
		goto d
	}
	ba = base.F64_floor(base.F64_add(base.F64_mul(l1, a9), float64(0.5)))
ad:
	if aw < aH {
		goto ae
	}
	aM = aw >> 5
af:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn24297(m, b, by, base.I32_trunc_sat_f64_s(ba), l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aN < K {
		goto ag
	}
	aO = aN >> 5
ah:
	bB = Fn26751(m, l2, l3, K, b, K, aO)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26714(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 < d {
		goto ai
	}
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aW < 0 {
		goto ak
	}
	aX = aW >> 5
al:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aY < 0 {
		goto am
	}
	aZ = aY >> 5
an:
	T = aX + aM - aZ
	U = d
ao:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto ap
	}
aq:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s != 0 {
		goto ar
	}
as:
	m.G0 = b - -64
	return
g:
	e = bc
	goto h
i:
	Z = 0
	be = Fn26751(m, l2, l3, Z, c, Z, e)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		T = X
		U = e
		goto ao
	}
a:
	return
j:
	v = l0 + 22
	goto k
l:
	k = bi
	goto m
n:
	aa = i
	goto o
p:
	w = aa
	goto q
r:
	ad = u
	goto s
t:
	af = ad
	goto u
v:
	ah = (ag - v) >> 1
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = bj
	h = 0
	goto C
y:
	y = aj
	goto z
A:
	ak = d
	goto B
D:
	am = al
	goto E
F:
	A = l0 + 22
	goto G
H:
	n = bm
	goto I
J:
	ao = h
	goto K
L:
	B = ao
	goto M
N:
	ar = z
	goto O
P:
	at = ar
	goto Q
R:
	av = (au - A) >> 1
	goto S
T:
	ay = bo
	goto U
V:
	C = o + 2
	az = 2147483647
	bp = m.G0
	f = bp - 16
	m.G0 = f
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = base.I32_extend16_s(aA)
	if D < 0 {
		goto at
	}
	p = D >> 5
au:
	if C < p {
		goto av
	}
	aB = p
aw:
	aC = 0
	if aC <= C {
		goto ax
	}
	E = aC
ay:
	if aA&17 == 0 {
		goto az
	}
aA:
	G = -2
	H = l0 + 22
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H + E<<1
	br = Fn26703(m, b, 0, f+12, G)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bs
	m.G0 = f + 16
	I = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aF < I {
		goto aB
	}
	aG = aF >> 5
aC:
	bu = Fn26751(m, l2, l3, I, b, I, aG)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26714(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto W
at:
	p = bq
	goto au
av:
	aB = C
	goto aw
ax:
	E = aB
	goto ay
az:
	aD = p - E
	if az < aD {
		goto aD
	}
	F = aD
aE:
	if D&2 != 0 {
		goto aF
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE != 0 {
		G = F
		H = aE
		goto e
	}
	goto aA
aD:
	F = az
	goto aE
aF:
	G = F
	H = l0 + 22
	goto e
aB:
	aG = bt
	goto aC
X:
	a8 = 0
	goto ac
Y:
	V = a2
	goto Z
aa:
	J = aK
	W = a2
	a3 = V
aG:
	a4 = W * W
	if J&1 != 0 {
		goto aH
	}
	a5 = 1
aI:
	a6 = a5 * a3
	aL = int32(uint32(J)>>1) & 32767
	if aL != 0 {
		J = aL
		W = a4
		a3 = a6
		goto aG
	}
	a7 = a6
	goto ab
aH:
	a5 = a4
	goto aI
d:
	ba = base.F64_div(l1, a9)
	goto ad
ae:
	aM = bn
	goto af
ag:
	aO = bA
	goto ah
ai:
	L = 0
	bF = m.G0
	g = bF - 16
	m.G0 = g
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = base.I32_extend16_s(aP)
	if N < L {
		goto aJ
	}
	q = N >> 5
aK:
	if L < q {
		goto aL
	}
	O = q
aM:
	if aP&17 == 0 {
		goto aN
	}
aO:
	Q = -2
	R = l0 + 22
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R + O<<1
	bH = Fn26703(m, b, 0, g+12, Q)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bI
	m.G0 = g + 16
	S = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aU < S {
		goto aP
	}
	aV = aU >> 5
aQ:
	bK = Fn26751(m, l2, l3, S, b, S, aV)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26714(m, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto aj
aJ:
	q = bG
	goto aK
aL:
	O = L
	goto aM
aN:
	aQ = q - O
	if d < aQ {
		goto aR
	}
	aR = aQ
aS:
	aS = 0
	if aS <= d {
		goto aT
	}
	P = aS
aU:
	if N&2 != 0 {
		goto aV
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aT != 0 {
		Q = P
		R = aT
		goto f
	}
	goto aO
aR:
	aR = d
	goto aS
aT:
	P = aR
	goto aU
aV:
	Q = P
	R = l0 + 22
	goto f
aP:
	aV = bJ
	goto aQ
ak:
	aX = bO
	goto al
am:
	aZ = bP
	goto an
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if U < bQ {
		goto aW
	}
	a0 = 0
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	m.T0[bS].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, r, l1, l2, l3-a0, l4, l5)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aq
aW:
	a0 = T
	goto aX
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if U < bU {
		goto aY
	}
	a1 = 0
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	m.T0[bW].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, s, l1, l2, l3-a1, l4, l5)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto as
aY:
	a1 = T
	goto aZ
}
func Fn24479(m *base.Module, l0 int32) {
	a := m.M
	var S, T, d, p, b, f, q, U, V, W, r, X, Y, Z, s, aa int32
	var ab, ac, t, u, g, v, w, ad, x, ae, af, ag, ah, h, y, ai int32
	var z, aj, A, B, C, i, D, E, ak, F, al, am, an, ao, j, G int32
	var ap, H, aq, ar, as, at, I, au, J, av, e, K, L, k, aw, ax int32
	var ay, N, az, aA, aB, l, aC, aD, aE, O, aF, aG, aH, P, aI, aJ int32
	var aK, n, aL, aM, aN, o, aO, aP, aQ, c, Q, R, aR, aS, aT, aU int32
	_ = ar
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e != 0 {
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if O != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if P != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if n != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if o != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if c != 0 {
		goto t
	}
u:
	aU = m.G0
	m.G0 = aU + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto v
	}
	J = d
w:
	Fn25474(m, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto e
v:
	b = p
	f = d + 4
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r != 0 {
		goto A
	}
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s != 0 {
		goto C
	}
D:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t != 0 {
		goto E
	}
F:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A != 0 {
		goto G
	}
H:
	ar = Fn26714(m, b+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		b = I
		f = f + 4
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = au
	goto w
y:
	U = Fn24274(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn24939(m, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto z
	}
a:
	return
A:
	X = Fn24274(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn24939(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto B
C:
	aa = Fn24274(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn24939(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto D
E:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u != 0 {
		goto I
	}
	z = t
J:
	Fn25474(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto F
I:
	g = 0
	v = 0
	w = u
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	x = *(*int32)(unsafe.Add(a, uint32(ad+g)))
	if x != 0 {
		goto L
	}
	h = w
M:
	y = v + 1
	if uint32(y) < uint32(h) {
		g = g + 4
		v = y
		w = h
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = ai
	goto J
L:
	ae = Fn24274(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn24939(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = ah
	goto M
G:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B != 0 {
		goto N
	}
	H = A
O:
	Fn25474(m, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto H
N:
	C = 0
	i = C
	D = C
	E = B
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(ak+i)))
	if F != 0 {
		goto Q
	}
	j = E
R:
	G = D + 1
	if uint32(G) < uint32(j) {
		i = i + 4
		D = G
		E = j
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = ap
	goto O
Q:
	al = Fn24274(m, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn24939(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = ao
	goto R
f:
	K = e - 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		goto S
	}
T:
	Fn24939(m, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
S:
	k = L<<6 + e + -64
U:
	aw = Fn26714(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != e {
		k = k + -64
		goto U
	}
	goto T
h:
	az = Fn24569(m, N)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn24939(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.T0[aD].(func(*base.Module, int32))(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
l:
	aF = Fn24274(m, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn24939(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
n:
	aI = Fn24274(m, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn24939(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto o
p:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.T0[aM].(func(*base.Module, int32))(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto q
r:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.T0[aP].(func(*base.Module, int32))(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 0 {
		goto b
	}
	R = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	if R != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	goto u
}
func Fn24713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, aG, aH, f, b, bT, W, X, bU, Y, aI, g, aJ, aK, aL, v int32
	var h, Z, bV, aa, aM, bW, aN, ab, H, bX, ac, ad, bY, ae, aO, i int32
	var aP, aQ, aR, w, aS, I, j, bZ, aT, aU, b0, af, ag, b1, ah, aV int32
	var k, aW, aX, aY, x, t, ai, b2, aj, aZ, b3, a0, a1, a2, a3, ak int32
	var al, y, b4, am, an, b5, ao, a4, l, a5, a6, a7, z, a8, J, n int32
	var b6, a9, ba, b7, ap, aq, b8, ar, bb, o, bc, bd, be, A, u, as int32
	var b9, at, bf, bg, bh, ca, bi, bj, E, F, K, L, O, bk, au, cb int32
	var P, av, cc, bl, aw, bm, G, bn, Q, cd, bo, bp, N, e, ce, bq int32
	var br, cf, ax, ay, cg, az, bs, p, bt, bu, bv, B, c, bw, ch, bx int32
	var ci, cj, ck, R, by, cl, cm, bz, q, cn, bA, bB, co, aA, aB, cp int32
	var aC, bC, r, bD, bE, bF, C, d, bG, cq, bH, cr, cs, ct, S, bI int32
	var cu, cv, bJ, cw, aD, aE, cx, aF, bK, s, bL, bM, bN, D, bO, T int32
	var U, cy, bP, bQ, bR, V int32
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aG < 0 {
		goto t
	}
	aH = aG >> 5
u:
	if 0 < aH {
		goto v
	}
	bR = l2
w:
	V = bR - l2
k:
	return V
t:
	aH = bS
	goto u
v:
	f = 0
	b = l2
x:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto y
	}
	X = W >> 5
z:
	if uint32(X) <= uint32(f) {
		v = 65535
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W&2 != 0 {
		goto A
	}
	Y = bU
B:
	aI = Y + f<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if g&63488 != 55296 {
		v = g
		goto a
	}
	if g&1024 == 0 {
		goto C
	}
	if f <= 0 {
		v = g
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aI-2))))
	if aL&64512 != 55296 {
		v = g
		goto a
	}
	v = g + aL<<10 - 56613888
a:
	h = v
D:
	Z = 0
	if h < Z {
		aa = Z
		goto o
	}
	if uint32(h) <= 255 {
		goto E
	}
	if 27 < uint32(h-8206) {
		aa = Z
		goto o
	}
	aa = base.B2i32(uint32(h-8232) < 4294967272)
o:
	aM = aa
F:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aN < 0 {
		goto G
	}
	ab = aN >> 5
H:
	if uint32(h) < 65536 {
		goto I
	}
	H = 2
J:
	if aM != 0 {
		goto K
	}
	bJ = -1
	if ab <= b {
		V = bJ
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aD < 0 {
		goto L
	}
	aE = aD >> 5
M:
	if uint32(aE) <= uint32(b) {
		D = 65535
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD&2 != 0 {
		goto N
	}
	aF = cx
O:
	bK = aF + b<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if s&63488 != 55296 {
		D = s
		goto b
	}
	if s&1024 == 0 {
		goto P
	}
	if b <= 0 {
		D = s
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bK-2))))
	if bN&64512 != 55296 {
		D = s
		goto b
	}
	D = s + bN<<10 - 56613888
b:
	bO = D
Q:
	if bO != h {
		V = bJ
		goto k
	}
	T = f + H
	U = H + b
p:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bP < 0 {
		goto R
	}
	bQ = bP >> 5
S:
	if T < bQ {
		f = T
		b = U
		goto x
	}
	bR = U
	goto w
y:
	X = bT
	goto z
A:
	Y = l0 + 6
	goto B
C:
	aJ = f + 1
	if aJ == X {
		v = g
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aJ<<1))))
	if aK&64512 != 56320 {
		v = g
		goto a
	}
	h = g<<10 + aK - 56613888
	goto D
E:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))))
	aM = int32(uint32(bV)>>2) & 1
	goto F
G:
	ab = bW
	goto H
I:
	H = 1
	goto J
K:
	if ab <= b {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ac < 0 {
		goto U
	}
	ad = ac >> 5
V:
	if uint32(ad) <= uint32(b) {
		w = 65535
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac&2 != 0 {
		goto W
	}
	ae = bY
X:
	aO = ae + b<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if i&63488 != 55296 {
		w = i
		goto c
	}
	if i&1024 == 0 {
		goto Y
	}
	if b <= 0 {
		w = i
		goto c
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aO-2))))
	if aR&64512 != 55296 {
		w = i
		goto c
	}
	w = i + aR<<10 - 56613888
c:
	aS = w
Z:
	if aS != h {
		goto aa
	}
	I = H + b
	j = f + H
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aT < 0 {
		goto ab
	}
	aU = aT >> 5
ac:
	if j == aU {
		E = j
		F = I
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if af < 0 {
		goto ad
	}
	ag = af >> 5
ae:
	if uint32(ag) <= uint32(j) {
		x = 65535
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af&2 != 0 {
		goto af
	}
	ah = b1
ag:
	aV = ah + j<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if k&63488 != 55296 {
		x = k
		goto e
	}
	if k&1024 == 0 {
		goto ah
	}
	if j <= 0 {
		x = k
		goto e
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aV-2))))
	if aY&64512 != 55296 {
		x = k
		goto e
	}
	x = k + aY<<10 - 56613888
e:
	t = x
ai:
	ai = 0
	if t < ai {
		aj = ai
		goto q
	}
	if uint32(t) <= 255 {
		goto aj
	}
	if 27 < uint32(t-8206) {
		aj = ai
		goto q
	}
	aj = base.B2i32(uint32(t-8232) < 4294967272)
q:
	aZ = aj
ak:
	if aZ == 0 {
		E = j
		F = I
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a0 < 0 {
		goto al
	}
	a1 = a0 >> 5
am:
	if a1 <= I {
		E = j
		F = I
		goto d
	}
	if uint32(t) < 65536 {
		goto an
	}
	a2 = 2
ao:
	a3 = t
	ak = j
	al = a2
	y = I
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto aq
	}
	an = am >> 5
ar:
	if uint32(an) <= uint32(y) {
		z = 65535
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if am&2 != 0 {
		goto as
	}
	ao = b5
at:
	a4 = ao + y<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if l&63488 != 55296 {
		z = l
		goto f
	}
	if l&1024 == 0 {
		goto au
	}
	if y <= 0 {
		z = l
		goto f
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a4-2))))
	if a7&64512 != 55296 {
		z = l
		goto f
	}
	z = l + a7<<10 - 56613888
f:
	a8 = z
av:
	if a8 != a3 {
		E = ak
		F = y
		goto d
	}
	J = al + y
	n = ak + al
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if a9 < 0 {
		goto aw
	}
	ba = a9 >> 5
ax:
	if n == ba {
		E = n
		F = J
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ap < 0 {
		goto ay
	}
	aq = ap >> 5
az:
	if uint32(aq) <= uint32(n) {
		A = 65535
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap&2 != 0 {
		goto aA
	}
	ar = b8
aB:
	bb = ar + n<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if o&63488 != 55296 {
		A = o
		goto g
	}
	if o&1024 == 0 {
		goto aC
	}
	if n <= 0 {
		A = o
		goto g
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bb-2))))
	if be&64512 != 55296 {
		A = o
		goto g
	}
	A = o + be<<10 - 56613888
g:
	u = A
aD:
	as = 0
	if u < as {
		at = as
		goto r
	}
	if uint32(u) <= 255 {
		goto aE
	}
	if 27 < uint32(u-8206) {
		at = as
		goto r
	}
	at = base.B2i32(uint32(u-8232) < 4294967272)
r:
	bf = at
aF:
	if bf == 0 {
		E = n
		F = J
		goto d
	}
	bg = 1
	if uint32(u) < 65536 {
		goto aG
	}
	bh = 2
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bi < 0 {
		goto aI
	}
	bj = bi >> 5
aJ:
	if J < bj {
		a3 = u
		ak = n
		al = bh
		y = J
		goto ap
	}
	K = n
	L = J
	O = bg
l:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	au = base.I32_extend16_s(bk)
	if bk&17 != 0 {
		P = 0
		goto s
	}
	if au&2 != 0 {
		P = l0 + 6
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = cb
s:
	av = P + K<<1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au < 0 {
		goto aK
	}
	bl = au >> 5
aL:
	aw = bl - K
	if aw <= 0 {
		N = av
		goto j
	}
	bm = 1
	G = av
	bn = aw + bm
aM:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if 256 <= uint32(Q) {
		goto aN
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[86]))))
	if cd&4 == 0 {
		N = G
		goto j
	}
aO:
	bo = 1
	bp = bn - bo
	if bo < bp {
		G = G + 2
		bn = bp
		goto aM
	}
	N = av + aw<<(uint(bm)%32)
j:
	e = L
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bq < 0 {
		goto aQ
	}
	br = bq >> 5
aR:
	if e < br {
		goto aS
	}
aT:
	bz = -1
	if (O^bz)&base.B2i32(e == L) != 0 {
		V = bz
		goto k
	}
	q = (N - P) >> 1
aU:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bA < 0 {
		goto aV
	}
	bB = bA >> 5
aW:
	if bB <= q {
		T = q
		U = e
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aA < 0 {
		goto aX
	}
	aB = aA >> 5
aY:
	if uint32(aB) <= uint32(q) {
		C = 65535
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA&2 != 0 {
		goto aZ
	}
	aC = cp
a0:
	bC = aC + q<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if r&63488 != 55296 {
		C = r
		goto h
	}
	if r&1024 == 0 {
		goto a1
	}
	if q <= 0 {
		C = r
		goto h
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bC-2))))
	if bF&64512 != 55296 {
		C = r
		goto h
	}
	C = r + bF<<10 - 56613888
h:
	d = C
a2:
	if uint32(d) < 65536 {
		goto a3
	}
	bG = 2
a4:
	if uint32(d) <= 55295 {
		goto a5
	}
	if uint32(d) <= 65535 {
		goto a6
	}
	if 1114111 < uint32(d) {
		S = 6052
		goto m
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[87]))))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cs<<1)+uint32(_consts[88]))))
	S = d&31 + ct<<2
m:
	bI = 1
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(bI)%32))+uint32(_consts[88]))))
	cv = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[89])))
	if cv&bI != 0 {
		q = bG + q
		goto aU
	}
	T = q
	U = e
	goto p
T:
	K = f
	L = b
	O = 0
	goto l
U:
	ad = bX
	goto V
W:
	ae = l1 + 6
	goto X
Y:
	aP = b + 1
	if aP == ad {
		w = i
		goto c
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae+aP<<1))))
	if aQ&64512 != 56320 {
		w = i
		goto c
	}
	aS = i<<10 + aQ - 56613888
	goto Z
aa:
	K = f
	L = b
	O = 0
	goto l
d:
	K = E
	L = F
	O = 1
	goto l
ab:
	aU = bZ
	goto ac
ad:
	ag = b0
	goto ae
af:
	ah = l0 + 6
	goto ag
ah:
	aW = j + 1
	if aW == ag {
		x = k
		goto e
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ah+aW<<1))))
	if aX&64512 != 56320 {
		x = k
		goto e
	}
	t = k<<10 + aX - 56613888
	goto ai
aj:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	aZ = int32(uint32(b2)>>2) & 1
	goto ak
al:
	a1 = b3
	goto am
an:
	a2 = 1
	goto ao
aq:
	an = b4
	goto ar
as:
	ao = l1 + 6
	goto at
au:
	a5 = y + 1
	if a5 == an {
		z = l
		goto f
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+a5<<1))))
	if a6&64512 != 56320 {
		z = l
		goto f
	}
	a8 = l<<10 + a6 - 56613888
	goto av
aw:
	ba = b6
	goto ax
ay:
	aq = b7
	goto az
aA:
	ar = l0 + 6
	goto aB
aC:
	bc = n + 1
	if bc == aq {
		A = o
		goto g
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(ar+bc<<1))))
	if bd&64512 != 56320 {
		A = o
		goto g
	}
	u = o<<10 + bd - 56613888
	goto aD
aE:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[86]))))
	bf = int32(uint32(b9)>>2) & 1
	goto aF
aG:
	bh = bg
	goto aH
aI:
	bj = ca
	goto aJ
aK:
	bl = cc
	goto aL
aN:
	if uint32((Q-8234)&65535) < 65508 {
		N = G
		goto j
	}
	if 24 <= uint32((Q-8208)&65535) {
		goto aO
	}
	N = G
	goto j
aQ:
	br = ce
	goto aR
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ax < 0 {
		goto a7
	}
	ay = ax >> 5
a8:
	if uint32(ay) <= uint32(e) {
		B = 65535
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ax&2 != 0 {
		goto a9
	}
	az = cg
ba:
	bs = az + e<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if p&63488 != 55296 {
		B = p
		goto i
	}
	if p&1024 == 0 {
		goto bb
	}
	if e <= 0 {
		B = p
		goto i
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bs-2))))
	if bv&64512 != 55296 {
		B = p
		goto i
	}
	B = p + bv<<10 - 56613888
i:
	c = B
bc:
	if uint32(c) < 65536 {
		goto bd
	}
	bw = 2
be:
	if uint32(c) <= 55295 {
		goto bf
	}
	if uint32(c) <= 65535 {
		goto bg
	}
	if 1114111 < uint32(c) {
		R = 6052
		goto n
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[87]))))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+cj<<1)+uint32(_consts[88]))))
	R = c&31 + ck<<2
n:
	by = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(by)%32))+uint32(_consts[88]))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[89])))
	if cm&by != 0 {
		e = bw + e
		goto aP
	}
	goto aT
a7:
	ay = cf
	goto a8
a9:
	az = l1 + 6
	goto ba
bb:
	bt = e + 1
	if bt == ay {
		B = p
		goto i
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(az+bt<<1))))
	if bu&64512 != 56320 {
		B = p
		goto i
	}
	c = p<<10 + bu - 56613888
	goto bc
bd:
	bw = 1
	goto be
bf:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[88]))))
	R = c&31 + ch<<2
	goto n
bg:
	if uint32(c) < 56320 {
		goto bh
	}
	bx = 0
bi:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bx)+uint32(_consts[88]))))
	R = c&31 + ci<<2
	goto n
bh:
	bx = 640
	goto bi
aV:
	bB = cn
	goto aW
aX:
	aB = co
	goto aY
aZ:
	aC = l0 + 6
	goto a0
a1:
	bD = q + 1
	if bD == aB {
		C = r
		goto h
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aC+bD<<1))))
	if bE&64512 != 56320 {
		C = r
		goto h
	}
	d = r<<10 + bE - 56613888
	goto a2
a3:
	bG = 1
	goto a4
a5:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[88]))))
	S = d&31 + cq<<2
	goto m
a6:
	if uint32(d) < 56320 {
		goto bj
	}
	bH = 0
bk:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bH)+uint32(_consts[88]))))
	S = d&31 + cr<<2
	goto m
bj:
	bH = 640
	goto bk
L:
	aE = cw
	goto M
N:
	aF = l1 + 6
	goto O
P:
	bL = b + 1
	if bL == aE {
		D = s
		goto b
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aF+bL<<1))))
	if bM&64512 != 56320 {
		D = s
		goto b
	}
	bO = s<<10 + bM - 56613888
	goto Q
R:
	bQ = cy
	goto S
}
func Fn24900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, ab, b, ac, ad, D, E, F, G, ae, i, e, af, f, ag, r int32
	var ah, j, ai, H, I, aj, J, ak, al, K, am, g, an, ao, d, c int32
	var ap, L, s, t, u, v, N, w, aq, O, ar, as, at, au, x, y int32
	var P, Q, k, l, R, S, av, n, aw, z, o, A, T, U, V, p int32
	var ax, W, ay, X, az, Y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, Z, aM, aa, q int32
	var B, C int64
	_, _ = ay, aA
	h = 0
	ab = m.G0
	b = ab - 320
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < ac {
		q = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < 0 {
		goto f
	}
	E = D >> 5
g:
	if 129 <= E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 48
	F = b + 44
	G = 128
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < 0 {
		goto i
	}
	e = i >> 5
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		goto k
	}
	H = e
l:
	I = H
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	J = b + 48
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(J+I<<1))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = Fn26443(m, al, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto b
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23942320
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = m.G0
	d = ao - 208
	m.G0 = d
	c = Fn26707(m, d+140, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	if t <= 0 {
		l = t
		goto d
	}
	u = 0
	v = s
	N = L
	w = h
p:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v&2 != 0 {
		goto q
	}
	O = aq
r:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(O+u))))
	if ar == 47 {
		goto s
	}
	x = v
	y = N
t:
	P = w + 1
	Q = base.I32_extend16_s(x)
	if Q < 0 {
		goto u
	}
	k = Q >> 5
v:
	if P < k {
		u = u + 2
		v = x
		N = y
		w = P
		goto p
	}
	if k <= 128 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
e:
	aA = Fn26714(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = d + 208
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == 23942698 {
		goto w
	}
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == 23942698 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == 23942698 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF == 23942698 {
		goto C
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG == 23942698 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 23942698 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 23942698 {
		goto I
	}
J:
	aK = Fn24902(m, aI, b+16, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM <= Z {
		goto K
	}
	aa = Z
L:
	q = aa
b:
	m.G0 = b + 320
	return q
f:
	E = ad
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	q = h
	goto b
i:
	e = ae
	goto j
k:
	if i&1 != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f != 0 {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	I = e
	goto m
N:
	if e <= 0 {
		j = f
		goto c
	}
	if G < e {
		j = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto O
	}
	r = ag
P:
	if r == f {
		j = f
		goto c
	}
	Fn26969(m, f, r, e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	j = ah
c:
	ai = Fn26973(m, j, G, e, l2)
	a = m.M
	H = ai
	goto l
O:
	r = l1 + 6
	goto P
a:
	return 0
d:
	R = 0
	S = 129
	av = m.G0
	n = av - 16
	m.G0 = n
	if d == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if z < 0 {
		goto R
	}
	o = z >> 5
S:
	if R < o {
		goto T
	}
	A = o
U:
	T = o - A
	if l < T {
		goto V
	}
	U = T
W:
	V = 0
	if V <= l {
		goto X
	}
	p = V
Y:
	if p <= S {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	ay = Fn26974(m, d, S, p, n+12)
	a = m.M
Q:
	m.G0 = n + 16
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = C
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = X
	Fn26857(m, an, d, g, d+204)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if 0 < Y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	goto e
n:
	t = L
	goto o
q:
	O = c + 6
	goto r
s:
	Fn26749(m, c, w, 58)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = au
	y = at
	goto t
u:
	k = y
	goto v
R:
	o = aw
	goto S
T:
	A = R
	goto U
V:
	U = l
	goto W
X:
	p = U
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&2 != 0 {
		goto ab
	}
	W = ax
ac:
	Fn26466(m, A<<1+W, d, p)
	a = m.M
	goto aa
ab:
	W = c + 6
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto J
K:
	aa = aK
	goto L
}
func Fn25002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, af, b, ag, ah, ai, aj, ak, al, am, y, an, z, ao, f, ap int32
	var aq, ar, A, B, C, k, as, at, au, c, av, l, aw, ax, ay, az int32
	var d, aA, g, aB, aC, aD, D, E, F, G, n, aE, H, o, p, aF int32
	var aG, I, J, K, L, aH, q, N, aI, aJ, aK, aL, aM, aN, e, O int32
	var aO, aP, P, Q, R, r, s, h, i, S, T, U, V, W, X, Y int32
	var Z, aa, ab, t, aQ, j, u, v, aR, ac, ad, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, w, ae int32
	_, _, _, _, _, _ = ay, aJ, aL, aX, a5, a7
	x = 0
	af = m.G0
	b = af - 192
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x < ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	if ah == 2 {
		goto f
	}
	ai = Fn26563(m, 25706588)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto f
	}
	Fn24373(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[91])) = al
	Fn26564(m, 25706588)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	z = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= z {
		goto m
	}
	f = z
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		w = x
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aq {
	case 0:
		C = 9357320
		goto g
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	if y <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto c
a:
	return 0
m:
	f = an
	goto n
d:
	m.G0 = b + 192
	return w
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = b + 8
	av = m.G0
	l = av - 48
	m.G0 = l
	aw = Fn26583(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ae = 16
	ay = Fn25595(m, b+ae, f+ae)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = Fn25595(m, b+52, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < aB {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aC == 0 {
		goto r
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aD {
	case 0:
		o = 9357320
		goto e
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as != 0 {
		goto u
	}
v:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au + 1
	w = f
	goto d
g:
	k = C
	goto h
o:
	C = l0 + 19
	goto g
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if A != 0 {
		goto w
	}
	B = 9357320
x:
	k = B
	goto h
w:
	B = A
	goto x
u:
	at = Fn28015(m, k, 8454427)
	a = m.M
	if at != 0 {
		goto q
	}
	goto v
b:
	m.G0 = l + 48
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23943436
	ad = b + 52
	aS = Fn25595(m, b+156, ad)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn22875(m, aU, b+144, c, b+140, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23943436
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aX = Fn25590(m, aS)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Fn26834(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Fn26834(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Fn26834(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn25590(m, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn25590(m, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = aW
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
i:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aF {
	case 0:
		K = 9357320
		goto j
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = o
	goto i
s:
	o = d + 19
	goto e
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		o = E
		goto e
	}
	F = 9357320
	G = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if G != 0 {
		goto A
	}
	n = F
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE == 64 {
		goto C
	}
	H = n
D:
	p = H
	goto i
A:
	n = G
	goto B
C:
	H = F
	goto D
k:
	aH = Fn28015(m, L, p)
	a = m.M
	if aH == 0 {
		goto b
	}
	q = 0
	N = Fn25594(m, l+12, p, q, q, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn25598(m, d, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25590(m, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aN == 0 {
		goto E
	}
	e = b + 88
	O = Fn25613(m, l0, 8662724, e, 15, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aP {
		goto F
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O+e))) = uint8(P)
	if O == P {
		goto b
	}
	if e == 0 {
		goto G
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R != 0 {
		goto H
	}
	Z = Q
I:
	if Z&255 != 0 {
		goto J
	}
	aa = 0
K:
	ab = aa
L:
	t = ab
l:
	if t == 0 {
		goto M
	}
	if e != 0 {
		goto N
	}
O:
	Fn25003(m, d, 8662724, e, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
j:
	L = K
	goto k
y:
	K = d + 19
	goto j
z:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if I != 0 {
		goto P
	}
	J = 9357320
Q:
	L = J
	goto k
P:
	J = I
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
G:
	t = -1
	goto l
H:
	r = b + 89
	s = 8472841
	h = Q
	i = R
R:
	if h&255 == 0 {
		goto S
	}
	if uint32((i-65)&255) < 26 {
		goto T
	}
	S = i
U:
	T = 255
	if uint32((h-65)&T) < 26 {
		goto V
	}
	U = h
W:
	V = S&T - U&255
	if V != 0 {
		ab = V
		goto L
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = 1
	if X != 0 {
		r = r + Y
		s = s + Y
		h = W
		i = X
		goto R
	}
	Z = W
	goto I
S:
	t = 1
	goto l
T:
	S = i | 32
	goto U
V:
	U = h | 32
	goto W
J:
	aa = -1
	goto K
M:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aQ)
	goto b
N:
	j = e
X:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((u-65)&255) < 26 {
		goto Y
	}
	v = u
Z:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	if v&255 != 0 {
		j = j + 1
		goto X
	}
	goto O
Y:
	v = u | 32
	goto Z
}
func Fn25394(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, as, n, H, at, I, o, au, p, J, av, K, q, L, N, aw int32
	var O, r, P, Q, ax, R, s, S, j, ay, t, az, T, u, U, v int32
	var aA, w, aB, V, x, W, X, Y, k, Z, aa, e, c, b, f, l int32
	var aC, y, ab, aD, ac, z, ad, A, aE, B, aF, ae, C, af, ag, ah int32
	var g, h, i, ai, aj, aG, aH, D, aI, ak, aJ, aK, aL, al, E int32
	var am, F float64
	var an, ao, G, ap, aq, ar, aM int64
	d = 0
	am = float64(0)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < as {
		F = am
		goto d
	}
	n = 0
i:
	H = n + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n))))
	if at != 0 {
		n = H
		goto i
	}
	I = (H - 2) >> 1
	switch I - 10 {
	case 0, 6:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return float64(0)
d:
	return F
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		aa = o
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	p = au - 48
	if 10 <= uint32(p&65535) {
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	K = av - 48
	if 10 <= uint32(K&65535) {
		goto l
	}
	q = K
m:
	if q < 0 {
		k = p
		goto a
	}
	L = 10
	N = q + p*L
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	O = aw - 48
	if uint32(L) <= uint32(O&65535) {
		goto n
	}
	r = O
o:
	if r < 0 {
		k = N
		goto a
	}
	P = 10
	Q = r + N*P
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	R = ax - 48
	if uint32(P) <= uint32(R&65535) {
		goto p
	}
	s = R
q:
	if s < 0 {
		k = Q
		goto a
	}
	S = 10
	j = s + Q*S
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	t = ay - 48
	if uint32(S) <= uint32(t&65535) {
		k = j
		goto a
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	T = az - 48
	if 10 <= uint32(T&65535) {
		goto r
	}
	u = T
s:
	if u < 0 {
		X = t
		goto f
	}
	U = 10
	v = u + t*U
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	w = aA - 48
	if uint32(U) <= uint32(w&65535) {
		X = v
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	V = aB - 48
	if 10 <= uint32(V&65535) {
		goto t
	}
	x = V
u:
	if x < 0 {
		goto v
	}
	e = v
	c = o
	b = j
	f = x + w*10
b:
	if I != 16 {
		goto w
	}
	l = 0
	if l < c {
		goto x
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	y = aC - 48
	if 10 <= uint32(y&65535) {
		goto y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	ac = aD - 48
	if 10 <= uint32(ac&65535) {
		goto z
	}
	z = ac
A:
	if z < 0 {
		ag = y
		goto g
	}
	ad = 10
	A = z + y*ad
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	B = aE - 48
	if uint32(ad) <= uint32(B&65535) {
		ag = A
		goto g
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	ae = aF - 48
	if 10 <= uint32(ae&65535) {
		goto B
	}
	C = ae
C:
	if C < 0 {
		goto D
	}
	g = C + B*10
	h = c
	i = A
c:
	ai = h
	an = base.I64_extend_i32_u(i * 3600000)
	ao = base.I64_extend_i32_u(g * 60000)
E:
	if 0 < ai {
		F = am
		goto d
	}
	G = base.I64_extend_i32_s(b) - 1
	ap = G * 365
	if 0 < b {
		goto F
	}
	D = 0 - b
	aI = base.I32_div_u_s(D, int32(400))
	ak = -1
	aJ = base.I32_div_u_s(D, int32(100))
	aq = base.I64_extend_i32_s(1721422-int32(uint32(D)>>2)) + base.I64_extend_i32_s(aI^ak) + ap
	ar = base.I64_extend_i32_s(aJ ^ ak)
G:
	if b&3 != 0 {
		E = 0
		goto h
	}
	aK = base.I32_rem_s(b, int32(100))
	if aK != 0 {
		E = 12
		goto h
	}
	aL = base.I32_rem_s(b, int32(400))
	if aL != 0 {
		goto H
	}
	al = 12
I:
	E = al
h:
	aM = int64(*(*int16)(unsafe.Add(a, uint32((e-1)<<1+E<<1)+uint32(_consts[94]))))
	F = base.F64_convert_i64_s(an + ao + (aM+(base.I64_extend_i32_s(f)+aq-ar)-2440586)*86400000)
	goto d
e:
	e = d
	c = aa
	b = 0
	f = d
	goto b
k:
	J = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	aa = J
	goto e
a:
	Z = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	e = 0
	c = Z
	b = k
	f = d
	goto b
l:
	q = -1
	goto m
n:
	r = -1
	goto o
p:
	s = -1
	goto q
f:
	Y = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	e = X
	c = Y
	b = j
	f = d
	goto b
r:
	u = -1
	goto s
t:
	x = -1
	goto u
v:
	W = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	e = v
	c = W
	b = j
	f = w
	goto b
w:
	ai = c
	an = 0
	ao = 0
	goto E
x:
	g = l
	h = c
	i = 0
	goto c
y:
	ab = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	g = l
	h = ab
	i = 0
	goto c
g:
	ah = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	g = l
	h = ah
	i = ag
	goto c
z:
	z = -1
	goto A
B:
	C = -1
	goto C
D:
	af = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	g = B
	h = af
	i = A
	goto c
F:
	aj = base.I32_wrap_i64(G)
	aG = base.I32_div_u_s(aj, int32(400))
	aH = base.I32_div_u_s(aj, int32(100))
	aq = base.I64_extend_i32_u(aG) + (ap + int64(uint64(G)>>2)&1073741823) + 1721423
	ar = base.I64_extend_i32_u(aH)
	goto G
H:
	al = 0
	goto I
}
func Fn25817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, p, D, b, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, j, T, e, k int32
	var l, n, U, V, h, W, X, Y, Z, q, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, r, i, aj, ak, al, am, s, an, ao, ap, aq, ar, o int32
	var as, f, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, t int32
	var aF, aG, aH, aI int32
	_, _ = F, P
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < v {
		goto c
	}
	d = l3 - l2
	if 0 <= d {
		goto e
	}
f:
	x = Fn27095(m, l4, d, l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
g:
	if 0 <= d {
		goto h
	}
i:
	A = Fn27095(m, l5, d, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto c
	}
	p = Fn25592(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = Fn25405(m, p, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25590(m, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	if H <= 0 {
		goto k
	}
	if b == 0 {
		goto c
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.T0[aH].(func(*base.Module, int32))(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d <= w {
		goto g
	}
	goto f
a:
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if d <= z {
		goto j
	}
	goto i
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, b, l1, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < L {
		goto b
	}
	if l2 != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	j = m.T0[S].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == -1 {
		goto n
	}
	if l3 <= j {
		goto o
	}
	k = j
	n = l2
	e = k
	l = n
p:
	if l2 < e {
		goto q
	}
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	o = m.T0[ar].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if o == -1 {
		f = e
		goto d
	}
	if o < l3 {
		k = o
		n = e
		e = k
		l = n
		goto p
	}
	f = e
d:
	if l3 <= f {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < at {
		goto b
	}
	Fn26990(m, l1, base.I64_extend_i32_s(f), base.I64_extend_i32_s(l3), c, l6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < av {
		goto b
	}
	Fn24248(m, l4, f, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn26444(m, az, c, g+15)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if aC == 0 {
		goto s
	}
	t = aA
t:
	m.G0 = g + 16
	Fn24248(m, l5, t, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+64))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	f = l2
	goto d
o:
	f = l2
	goto d
q:
	Fn26990(m, l1, base.I64_extend_i32_s(l), base.I64_extend_i32_s(e), c, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < V {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= h {
		goto u
	}
v:
	X = Fn27095(m, l4, h+1, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	q = Z
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+q<<2))) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ab + 1
w:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn26444(m, ad, c, c+47)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if ag == 0 {
		goto y
	}
	r = ae
z:
	i = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if -1 <= i {
		goto A
	}
B:
	ak = Fn27095(m, l5, i+1, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	s = am
D:
	an = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(an+s<<2))) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ao + 1
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ap {
		goto b
	}
	goto r
u:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if h < W {
		q = h
		goto x
	}
	goto v
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	r = ai
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i < aj {
		s = i
		goto D
	}
	goto B
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	t = aE
	goto t
}
func Fn26121(m *base.Module, l0 int32) float64 {
	f := m.M
	var i, j, k, l, n, o, p, q, r, c, g float64
	var w, s, x, y, z, h, d, b, a, e, t, A, u, v int32
	i = float64(-1.23456789e+08)
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		h = 4756
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[96]))))
	z = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&126+y<<1)+uint32(_consts[95]))))
	h = l0&31 + z<<2
b:
	d = int32(*(*uint16)(unsafe.Add(f, uint32(h<<1)+uint32(_consts[95]))))
	b = int32(uint32(d) >> 6)
	if b == 0 {
		g = i
		goto c
	}
	if uint32(d) <= 703 {
		goto f
	}
	if uint32(d) <= 1343 {
		goto g
	}
	if uint32(d) <= 11263 {
		goto h
	}
	if uint32(d) <= 30719 {
		goto i
	}
	if uint32(d) <= 49151 {
		goto j
	}
	if uint32(d) <= 51455 {
		goto k
	}
	if uint32(d) <= 52991 {
		goto l
	}
	if 54015 < uint32(d) {
		g = i
		goto c
	}
	v = 1
	g = base.F64_div(base.F64_convert_i32_u(b<<(uint(v)%32)&6|v), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
c:
	return g
d:
	w = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[95]))))
	h = l0&31 + w<<2
	goto b
e:
	if uint32(l0) < 56320 {
		goto m
	}
	s = 0
n:
	x = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&268435454+s)+uint32(_consts[95]))))
	h = l0&31 + x<<2
	goto b
m:
	s = 640
	goto n
f:
	return base.F64_convert_i32_u(b - 1)
g:
	return base.F64_convert_i32_u(b - 11)
h:
	return base.F64_convert_i32_u(b - 21)
i:
	return base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12), base.F64_convert_i32_u(b&15+1))
j:
	j = base.F64_convert_i32_u(int32(uint32(b)>>5) - 14)
	a = b & 31
	if uint32(a) < 2 {
		goto o
	}
	k = base.F64_mul(j, float64(10000))
	if uint32(a) < 6 {
		c = k
		e = a - 2
		goto a
	}
	l = base.F64_mul(k, float64(10000))
	if uint32(a) < 10 {
		c = l
		e = a - 6
		goto a
	}
	n = base.F64_mul(l, float64(10000))
	if uint32(a) < 14 {
		c = n
		e = a - 10
		goto a
	}
	o = base.F64_mul(n, float64(10000))
	if uint32(a) < 18 {
		c = o
		e = a - 14
		goto a
	}
	p = base.F64_mul(o, float64(10000))
	if uint32(a) < 22 {
		c = p
		e = a - 18
		goto a
	}
	q = base.F64_mul(p, float64(10000))
	if uint32(a) < 26 {
		c = q
		e = a - 22
		goto a
	}
	r = base.F64_mul(q, float64(10000))
	if uint32(a) < 30 {
		c = r
		e = a - 26
		goto a
	}
	c = base.F64_mul(r, float64(10000))
	e = a - 30
a:
	switch e - 1 {
	case 0:
	case 1:
		goto p
	case 2:
		goto q
	default:
		g = c
		goto c
	}
	return base.F64_mul(c, float64(10))
p:
	return base.F64_mul(c, float64(100))
q:
	return base.F64_mul(c, float64(1000))
o:
	c = j
	e = a + 2
	goto a
k:
	t = 2
	A = *(*int32)(unsafe.Add(f, uint32(b&3<<(uint(t)%32))+uint32(_consts[97])))
	return base.F64_convert_i32_u(A * (int32(uint32(b)>>(uint(t)%32)) - 191))
l:
	u = 1
	return base.F64_div(base.F64_convert_i32_u(b<<(uint(u)%32)&6|u), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
}
func Fn26139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, aq, ar, G, H, I, J, as, at, K, c, au, av, aw, k int32
	var ax, l, L, ay, N, az, f, n, aA, d, aB, O, o, g, P, Q int32
	var p, R, S, T, q, U, r, s, aC, aD, aE, t, V, aF, u, aG int32
	var v, W, aH, X, aI, h, w, aJ, e, aK, Y, x, i, Z, aa, y int32
	var ab, ac, ad, z, ae, A, B, aL, aM, af, aN, ag, aO, ah, C, aP int32
	var D, ai, E, aQ, aj, aR, aS, ak, aT, aU, aV, aW, aX, al, aY, aZ int32
	var a0, F, am, an, a1, j, a2, a3, a4, ao, a5, a6, a7, a8, a9, ba int32
	var bb, bc int32
	_, _, _, _, _, _, _ = aC, aL, aU, aW, aZ, a9, bb
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G < H {
		goto g
	}
	I = G
h:
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	F = 1024
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am <= F {
		goto k
	}
	an = am
l:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if 0 <= a1 {
		goto m
	}
	j = an
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a2 < j {
		goto o
	}
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn26041(m, l0, l1, a6, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = b + 128
	return
g:
	I = ar
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	a9 = Fn26714(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26714(m, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J == 0 {
		goto q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if as&1 != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = 8
	c = l0 + K
	Fn26061(m, at, J, K, 17836, c, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l < 0 {
		goto s
	}
	L = l >> 5
t:
	if uint32(k) < uint32(L) {
		goto u
	}
	f = 65535
v:
	n = k + 1
	aA = m.G0
	d = aA - 16
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = base.I32_extend16_s(O)
	if o < 0 {
		goto w
	}
	g = o >> 5
x:
	if n < g {
		goto y
	}
	P = g
z:
	Q = 0
	if Q <= n {
		goto A
	}
	p = Q
B:
	if O&17 == 0 {
		goto C
	}
D:
	r = -2
	s = l0 + 14
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + p<<1
	aC = Fn26703(m, b - -64, 0, d+12, r)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	m.G0 = d + 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 2 <= aE {
		goto E
	}
F:
	aZ = Fn26714(m, b - -64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	return
s:
	L = ax
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto G
	}
	N = ay
H:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+N))))
	f = az
	goto v
G:
	N = l0 + 14
	goto H
w:
	g = aB
	goto x
y:
	P = n
	goto z
A:
	p = P
	goto B
C:
	R = g - p
	if f < R {
		goto I
	}
	S = R
J:
	T = 0
	if T <= f {
		goto K
	}
	q = T
L:
	if o&2 != 0 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U != 0 {
		r = q
		s = U
		goto e
	}
	goto D
I:
	S = f
	goto J
K:
	q = S
	goto L
M:
	r = q
	s = l0 + 14
	goto e
E:
	t = 8
	V = 1
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = *(*int32)(unsafe.Add(a, uint32(aF+t)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if v < 0 {
		goto O
	}
	W = v >> 5
P:
	if uint32(u) < uint32(W) {
		goto Q
	}
	h = 65535
R:
	w = u + 1
	aJ = m.G0
	e = aJ - 16
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = base.I32_extend16_s(Y)
	if x < 0 {
		goto S
	}
	i = x >> 5
T:
	if w < i {
		goto U
	}
	Z = i
V:
	aa = 0
	if aa <= w {
		goto W
	}
	y = aa
X:
	if Y&17 == 0 {
		goto Y
	}
Z:
	A = -2
	B = l0 + 14
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + y<<1
	aL = Fn26703(m, b, 0, e+12, A)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	m.G0 = e + 16
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if af&1 != 0 {
		goto aa
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ag&1 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = base.I32_extend16_s(af)
	if ah < 0 {
		goto ab
	}
	C = ah >> 5
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = base.I32_extend16_s(ag)
	if D < 0 {
		goto ad
	}
	ai = D >> 5
ae:
	if C != ai {
		goto c
	}
	E = b - -64
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D&2 != 0 {
		goto af
	}
	aj = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if aS&2 != 0 {
		goto ah
	}
	ak = aR
ai:
	aT = Fn28009(m, ak, aj, C<<1)
	a = m.M
	if aT == 0 {
		goto d
	}
c:
	aU = Fn26721(m, b - -64, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn26714(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	al = V + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if al < aY {
		t = t + 8
		V = al
		goto N
	}
	goto F
O:
	W = aG
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v&2 != 0 {
		goto aj
	}
	X = aH
ak:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+X))))
	h = aI
	goto R
aj:
	X = l0 + 14
	goto ak
S:
	i = aK
	goto T
U:
	Z = w
	goto V
W:
	y = Z
	goto X
Y:
	ab = i - y
	if h < ab {
		goto al
	}
	ac = ab
am:
	ad = 0
	if ad <= h {
		goto an
	}
	z = ad
ao:
	if x&2 != 0 {
		goto ap
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae != 0 {
		A = z
		B = ae
		goto f
	}
	goto Z
al:
	ac = h
	goto am
an:
	z = ac
	goto ao
ap:
	A = z
	B = l0 + 14
	goto f
aa:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aN&1 == 0 {
		goto c
	}
	goto d
ab:
	C = aO
	goto ac
ad:
	ai = aP
	goto ae
af:
	aj = b + 6
	goto ag
ah:
	ak = E + 6
	goto ai
k:
	an = F
	goto l
m:
	j = F
	goto n
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25474(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ao = Fn25472(m, j<<1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	if ao != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn27429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dk, b, aw, dl, c, dm, ax, ay, P, aj, Q, dn, ak, R, az, al int32
	var do, dp, aA, dq, dr, aB, ds, aC, aD, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, am, an, ao, ap, S, T, q int32
	var aE, K, l, aF, d, aG, aH, h, aI, aJ, aK, x, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, y, aV, aW, aX, aY, aZ, a0, aq, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, r, bh int32
	var L, n, bi, e, bj, bk, i, bl, bm, bn, z, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, A, by, bz, bA, bB, bC, bD, ar, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, s, bU, N int32
	var o, bV, f, bW, bX, j, bY, bZ, b0, B, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, C, cb, cc, cd, ce, cf, cg, as, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, t, cx, O, p int32
	var cy, g, cz, cA, k, cB, cC, cD, D, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, E, cO, cP, cQ, cR, cS, cT, at, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, au, U, db, dc int32
	var dd, dJ, dK, de, dL, dM, df, dN, dO, dP, dQ, dg, dR, dS, dT, dU int32
	var dV, dW, dX, dY, av, dZ, V, d0, d1, d2, d3, d4, d5, d6, W, X int32
	var Y, d7, Z, F, u, d8, aa, d9, ab, G, ea, ac, H, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, dh, ev, ew, ex, ey, ad, w, ae, ez, af, I, v, eA, ag, eB int32
	var ah, eC, ai, J, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, di, dj int64
	dk = m.G0
	b = dk - 528
	m.G0 = b
	aw = b + 80
	dl = m.G0
	c = dl - 176
	m.G0 = c
	dm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	ax = 4
	eT = *(*int64)(unsafe.Add(a, uint32(l2+ax)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = eT
	ay = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	P = c
	aj = ay
	Q = ax
	for {
		if Q&3 != 0 {
			aB = aj
		} else {
			dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>2))+uint32(_consts[98]))))
			ak = 24
			R = base.I32_rotl(aj, ak)
			az = 8
			al = 255
			do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(az)%32))&al)+uint32(_consts[99]))))
			dp = int32(*(*uint8)(unsafe.Add(a, uint32(R&al)+uint32(_consts[99]))))
			aA = 16
			dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(aA)%32))&al)+uint32(_consts[99]))))
			dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(ak)%32)))+uint32(_consts[99]))))
			aB = dn ^ (do<<(uint(az)%32) | dp | dq<<(uint(aA)%32) | dr<<(uint(ak)%32))
		}
		ds = *(*int32)(unsafe.Add(a, uint32(P)))
		aC = aB ^ ds
		*(*int32)(unsafe.Add(a, uint32(P+16))) = aC
		aD = Q + 1
		if aD != 44 {
			P = P + 4
			aj = aC
			Q = aD
			continue
		}
		break
		break
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	eU = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+84))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+92))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+100))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+108))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+116))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+124))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+132))) = e0
	du = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+140))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(aw - -64))) = dv
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+148))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+156))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+164))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+172))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+180))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+188))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+196))) = e7
	dw = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+204))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+208))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+212))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+216))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+220))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+224))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+228))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+232))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+236))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+240))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+244))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+248))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+252))) = dI
	m.G0 = c + 176
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1+6))))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = an
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1+2))))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ap
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e9
	S = b + 320
	T = b - -64
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = 24
	K = int32(uint32(q) >> (uint(aE) % 32))
	l = 1
	aF = K << (uint(l) % 32)
	d = 27
	aG = aF ^ q>>31&d
	aH = aG ^ K
	h = 7
	aI = aH << (uint(l) % 32)
	aJ = int32(uint32(base.I32_extend8_s(aH))>>(uint(h)%32))&d ^ aI
	aK = 16
	x = int32(uint32(q) >> (uint(aK) % 32))
	aL = x << (uint(l) % 32)
	aM = int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&d ^ aL
	aN = aM << (uint(l) % 32)
	aO = aN ^ int32(uint32(base.I32_extend8_s(aL))>>(uint(h)%32))&d
	aP = aO ^ x
	aQ = q << (uint(l) % 32)
	aR = aQ ^ int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&d
	aS = aR << (uint(l) % 32)
	aT = aS ^ int32(uint32(base.I32_extend8_s(aQ))>>(uint(h)%32))&d
	aU = 8
	y = int32(uint32(q) >> (uint(aU) % 32))
	aV = y << (uint(l) % 32)
	aW = int32(uint32(base.I32_extend8_s(y))>>(uint(h)%32))&d ^ aV
	aX = aW ^ y
	aY = aX << (uint(l) % 32)
	aZ = int32(uint32(base.I32_extend8_s(aX))>>(uint(h)%32))&d ^ aY
	a0 = aZ ^ y
	aq = 255
	a1 = q ^ aR
	a2 = a1 << (uint(l) % 32)
	a3 = int32(uint32(base.I32_extend8_s(a1))>>(uint(h)%32))&d ^ a2
	a4 = a3 ^ q
	a5 = aW << (uint(l) % 32)
	a6 = a5 ^ int32(uint32(base.I32_extend8_s(aV))>>(uint(h)%32))&d
	a7 = a6 ^ y
	a8 = x ^ aM
	a9 = a8 << (uint(l) % 32)
	ba = int32(uint32(base.I32_extend8_s(a8))>>(uint(h)%32))&d ^ a9
	bb = aG << (uint(l) % 32)
	bc = bb ^ int32(uint32(base.I32_extend8_s(aF))>>(uint(h)%32))&d
	bd = K ^ bc
	be = x ^ ba
	bf = q ^ aT
	bg = K ^ aJ
	*(*int32)(unsafe.Add(a, uint32(S))) = ((aJ^aP)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(aI))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aS))>>(uint(h)%32))&d^aT<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(aP))>>(uint(h)%32))&d^a0<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(a0))>>(uint(h)%32))&d^q^K^x)&aq<<(uint(aU)%32) | ((a4^(a7^ba))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(a9))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(bb))>>(uint(h)%32))&d^bc<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(a7))>>(uint(h)%32))&d^int32(uint32(base.I32_extend8_s(a4))>>(uint(h)%32))&d^K^x^y)&aq | (int32(uint32(base.I32_extend8_s(a5))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(a2))>>(uint(h)%32))&d^bd<<(uint(l)%32))^a6<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bd))>>(uint(h)%32))&d^(a3^be)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(be))>>(uint(h)%32))&d^q^K^y)&aq<<(uint(aK)%32) | (int32(uint32(base.I32_extend8_s(aY))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aN))>>(uint(h)%32))&d^(aO^bf)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(h)%32))&d)^(bg^aZ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(h)%32))&d^q^x^y)<<(uint(aE)%32)
	r = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bh = 24
	L = int32(uint32(r) >> (uint(bh) % 32))
	n = 1
	bi = L << (uint(n) % 32)
	e = 27
	bj = bi ^ r>>31&e
	bk = bj ^ L
	i = 7
	bl = bk << (uint(n) % 32)
	bm = int32(uint32(base.I32_extend8_s(bk))>>(uint(i)%32))&e ^ bl
	bn = 16
	z = int32(uint32(r) >> (uint(bn) % 32))
	bo = z << (uint(n) % 32)
	bp = int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&e ^ bo
	bq = bp << (uint(n) % 32)
	br = bq ^ int32(uint32(base.I32_extend8_s(bo))>>(uint(i)%32))&e
	bs = br ^ z
	bt = r << (uint(n) % 32)
	bu = bt ^ int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&e
	bv = bu << (uint(n) % 32)
	bw = bv ^ int32(uint32(base.I32_extend8_s(bt))>>(uint(i)%32))&e
	bx = 8
	A = int32(uint32(r) >> (uint(bx) % 32))
	by = A << (uint(n) % 32)
	bz = int32(uint32(base.I32_extend8_s(A))>>(uint(i)%32))&e ^ by
	bA = bz ^ A
	bB = bA << (uint(n) % 32)
	bC = int32(uint32(base.I32_extend8_s(bA))>>(uint(i)%32))&e ^ bB
	bD = bC ^ A
	ar = 255
	bE = r ^ bu
	bF = bE << (uint(n) % 32)
	bG = int32(uint32(base.I32_extend8_s(bE))>>(uint(i)%32))&e ^ bF
	bH = bG ^ r
	bI = bz << (uint(n) % 32)
	bJ = bI ^ int32(uint32(base.I32_extend8_s(by))>>(uint(i)%32))&e
	bK = bJ ^ A
	bL = z ^ bp
	bM = bL << (uint(n) % 32)
	bN = int32(uint32(base.I32_extend8_s(bL))>>(uint(i)%32))&e ^ bM
	bO = bj << (uint(n) % 32)
	bP = bO ^ int32(uint32(base.I32_extend8_s(bi))>>(uint(i)%32))&e
	bQ = L ^ bP
	bR = z ^ bN
	bS = r ^ bw
	bT = L ^ bm
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ((bm^bs)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bl))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bv))>>(uint(i)%32))&e^bw<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(i)%32))&e^bD<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bD))>>(uint(i)%32))&e^r^L^z)&ar<<(uint(bx)%32) | ((bH^(bK^bN))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bM))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bO))>>(uint(i)%32))&e^bP<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bK))>>(uint(i)%32))&e^int32(uint32(base.I32_extend8_s(bH))>>(uint(i)%32))&e^L^z^A)&ar | (int32(uint32(base.I32_extend8_s(bI))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bF))>>(uint(i)%32))&e^bQ<<(uint(n)%32))^bJ<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(i)%32))&e^(bG^bR)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(i)%32))&e^r^L^A)&ar<<(uint(bn)%32) | (int32(uint32(base.I32_extend8_s(bB))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bq))>>(uint(i)%32))&e^(br^bS)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(i)%32))&e)^(bT^bC)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&e^r^z^A)<<(uint(bh)%32)
	s = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bU = 24
	N = int32(uint32(s) >> (uint(bU) % 32))
	o = 1
	bV = N << (uint(o) % 32)
	f = 27
	bW = bV ^ s>>31&f
	bX = bW ^ N
	j = 7
	bY = bX << (uint(o) % 32)
	bZ = int32(uint32(base.I32_extend8_s(bX))>>(uint(j)%32))&f ^ bY
	b0 = 16
	B = int32(uint32(s) >> (uint(b0) % 32))
	b1 = B << (uint(o) % 32)
	b2 = int32(uint32(base.I32_extend8_s(B))>>(uint(j)%32))&f ^ b1
	b3 = b2 << (uint(o) % 32)
	b4 = b3 ^ int32(uint32(base.I32_extend8_s(b1))>>(uint(j)%32))&f
	b5 = b4 ^ B
	b6 = s << (uint(o) % 32)
	b7 = b6 ^ int32(uint32(base.I32_extend8_s(s))>>(uint(j)%32))&f
	b8 = b7 << (uint(o) % 32)
	b9 = b8 ^ int32(uint32(base.I32_extend8_s(b6))>>(uint(j)%32))&f
	ca = 8
	C = int32(uint32(s) >> (uint(ca) % 32))
	cb = C << (uint(o) % 32)
	cc = int32(uint32(base.I32_extend8_s(C))>>(uint(j)%32))&f ^ cb
	cd = cc ^ C
	ce = cd << (uint(o) % 32)
	cf = int32(uint32(base.I32_extend8_s(cd))>>(uint(j)%32))&f ^ ce
	cg = cf ^ C
	as = 255
	ch = s ^ b7
	ci = ch << (uint(o) % 32)
	cj = int32(uint32(base.I32_extend8_s(ch))>>(uint(j)%32))&f ^ ci
	ck = cj ^ s
	cl = cc << (uint(o) % 32)
	cm = cl ^ int32(uint32(base.I32_extend8_s(cb))>>(uint(j)%32))&f
	cn = cm ^ C
	co = B ^ b2
	cp = co << (uint(o) % 32)
	cq = int32(uint32(base.I32_extend8_s(co))>>(uint(j)%32))&f ^ cp
	cr = bW << (uint(o) % 32)
	cs = cr ^ int32(uint32(base.I32_extend8_s(bV))>>(uint(j)%32))&f
	ct = N ^ cs
	cu = B ^ cq
	cv = s ^ b9
	cw = N ^ bZ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ((bZ^b5)<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(bY))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b8))>>(uint(j)%32))&f^b9<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(b5))>>(uint(j)%32))&f^cg<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cg))>>(uint(j)%32))&f^s^N^B)&as<<(uint(ca)%32) | ((ck^(cn^cq))<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(cp))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(cr))>>(uint(j)%32))&f^cs<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(cn))>>(uint(j)%32))&f^int32(uint32(base.I32_extend8_s(ck))>>(uint(j)%32))&f^N^B^C)&as | (int32(uint32(base.I32_extend8_s(cl))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(ci))>>(uint(j)%32))&f^ct<<(uint(o)%32))^cm<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(ct))>>(uint(j)%32))&f^(cj^cu)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cu))>>(uint(j)%32))&f^s^N^C)&as<<(uint(b0)%32) | (int32(uint32(base.I32_extend8_s(ce))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b3))>>(uint(j)%32))&f^(b4^cv)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cv))>>(uint(j)%32))&f)^(cw^cf)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cw))>>(uint(j)%32))&f^s^B^C)<<(uint(bU)%32)
	t = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cx = 24
	O = int32(uint32(t) >> (uint(cx) % 32))
	p = 1
	cy = O << (uint(p) % 32)
	g = 27
	cz = cy ^ t>>31&g
	cA = cz ^ O
	k = 7
	cB = cA << (uint(p) % 32)
	cC = int32(uint32(base.I32_extend8_s(cA))>>(uint(k)%32))&g ^ cB
	cD = 16
	D = int32(uint32(t) >> (uint(cD) % 32))
	cE = D << (uint(p) % 32)
	cF = int32(uint32(base.I32_extend8_s(D))>>(uint(k)%32))&g ^ cE
	cG = cF << (uint(p) % 32)
	cH = cG ^ int32(uint32(base.I32_extend8_s(cE))>>(uint(k)%32))&g
	cI = cH ^ D
	cJ = t << (uint(p) % 32)
	cK = cJ ^ int32(uint32(base.I32_extend8_s(t))>>(uint(k)%32))&g
	cL = cK << (uint(p) % 32)
	cM = cL ^ int32(uint32(base.I32_extend8_s(cJ))>>(uint(k)%32))&g
	cN = 8
	E = int32(uint32(t) >> (uint(cN) % 32))
	cO = E << (uint(p) % 32)
	cP = int32(uint32(base.I32_extend8_s(E))>>(uint(k)%32))&g ^ cO
	cQ = cP ^ E
	cR = cQ << (uint(p) % 32)
	cS = int32(uint32(base.I32_extend8_s(cQ))>>(uint(k)%32))&g ^ cR
	cT = cS ^ E
	at = 255
	cU = t ^ cK
	cV = cU << (uint(p) % 32)
	cW = int32(uint32(base.I32_extend8_s(cU))>>(uint(k)%32))&g ^ cV
	cX = cW ^ t
	cY = cP << (uint(p) % 32)
	cZ = cY ^ int32(uint32(base.I32_extend8_s(cO))>>(uint(k)%32))&g
	c0 = cZ ^ E
	c1 = D ^ cF
	c2 = c1 << (uint(p) % 32)
	c3 = int32(uint32(base.I32_extend8_s(c1))>>(uint(k)%32))&g ^ c2
	c4 = cz << (uint(p) % 32)
	c5 = c4 ^ int32(uint32(base.I32_extend8_s(cy))>>(uint(k)%32))&g
	c6 = O ^ c5
	c7 = D ^ c3
	c8 = t ^ cM
	c9 = O ^ cC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ((cC^cI)<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(cB))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cL))>>(uint(k)%32))&g^cM<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(cI))>>(uint(k)%32))&g^cT<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(cT))>>(uint(k)%32))&g^t^O^D)&at<<(uint(cN)%32) | ((cX^(c0^c3))<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(c2))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(c4))>>(uint(k)%32))&g^c5<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(c0))>>(uint(k)%32))&g^int32(uint32(base.I32_extend8_s(cX))>>(uint(k)%32))&g^O^D^E)&at | (int32(uint32(base.I32_extend8_s(cY))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cV))>>(uint(k)%32))&g^c6<<(uint(p)%32))^cZ<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c6))>>(uint(k)%32))&g^(cW^c7)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c7))>>(uint(k)%32))&g^t^O^E)&at<<(uint(cD)%32) | (int32(uint32(base.I32_extend8_s(cR))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cG))>>(uint(k)%32))&g^(cH^c8)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c8))>>(uint(k)%32))&g)^(c9^cS)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c9))>>(uint(k)%32))&g^t^D^E)<<(uint(cx)%32)
	da = b + 352
	base.MemoryCopy(m, da, b+80, int32(176))
	au = 0
	for {
		U = da + au
		db = U + 28
		dc = 16
		dd = U + dc
		dJ = *(*int32)(unsafe.Add(a, uint32(dd)))
		dK = Fn27409(m, dJ)
		a = m.M
		de = U + 20
		dL = *(*int32)(unsafe.Add(a, uint32(de)))
		dM = Fn27409(m, dL)
		a = m.M
		df = U + 24
		dN = *(*int32)(unsafe.Add(a, uint32(df)))
		dO = Fn27409(m, dN)
		a = m.M
		dP = *(*int32)(unsafe.Add(a, uint32(db)))
		dQ = Fn27409(m, dP)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(db))) = dQ
		*(*int32)(unsafe.Add(a, uint32(df))) = dO
		*(*int32)(unsafe.Add(a, uint32(de))) = dM
		*(*int32)(unsafe.Add(a, uint32(dd))) = dK
		dg = au + dc
		if dg != 144 {
			au = dg
			continue
		}
		break
		break
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = am ^ (dR ^ dS)
	dT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = an ^ (dT ^ dU)
	dV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ap ^ (dV ^ dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ao ^ (dX ^ dY)
	av = 0
	for {
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
		V = b + 352 + av
		d0 = *(*int32)(unsafe.Add(a, uint32(V+148)))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ ^ d0
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+320))
		d2 = *(*int32)(unsafe.Add(a, uint32(V+144)))
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = d1 ^ d2
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
		d4 = *(*int32)(unsafe.Add(a, uint32(V+156)))
		*(*int32)(unsafe.Add(a, uint32(b)+284)) = d3 ^ d4
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
		d6 = *(*int32)(unsafe.Add(a, uint32(V+152)))
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5 ^ d6
		fa = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = fd
		W = b + 288
		X = b + 48
		Y = b + 32
		d7 = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = *(*int32)(unsafe.Add(a, uint32(X)+12))
		F = 8
		u = 255
		d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&u)+uint32(_consts[100]))))
		aa = *(*int32)(unsafe.Add(a, uint32(X)))
		d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa&u)+uint32(_consts[100]))))
		ab = *(*int32)(unsafe.Add(a, uint32(X)+8))
		G = 16
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(G)%32))&u)+uint32(_consts[100]))))
		ac = *(*int32)(unsafe.Add(a, uint32(X)+4))
		H = 24
		eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(H)%32)))+uint32(_consts[100]))))
		ec = Fn27409(m, d8<<(uint(F)%32)|d9|ea<<(uint(G)%32)|eb<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W))) = d7 ^ ec
		ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac&u)+uint32(_consts[100]))))
		ef = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&u)+uint32(_consts[100]))))
		eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&u)+uint32(_consts[100]))))
		eh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(H)%32)))+uint32(_consts[100]))))
		ei = Fn27409(m, ee|ef<<(uint(F)%32)|eg<<(uint(G)%32)|eh<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+4)) = ed ^ ei
		ej = *(*int32)(unsafe.Add(a, uint32(Y)+8))
		ek = int32(*(*uint8)(unsafe.Add(a, uint32(ab&u)+uint32(_consts[100]))))
		el = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&u)+uint32(_consts[100]))))
		em = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&u)+uint32(_consts[100]))))
		en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(H)%32)))+uint32(_consts[100]))))
		eo = Fn27409(m, ek|el<<(uint(F)%32)|em<<(uint(G)%32)|en<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+8)) = ej ^ eo
		ep = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		eq = int32(*(*uint8)(unsafe.Add(a, uint32(Z&u)+uint32(_consts[100]))))
		er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&u)+uint32(_consts[100]))))
		es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(G)%32))&u)+uint32(_consts[100]))))
		et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(H)%32)))+uint32(_consts[100]))))
		eu = Fn27409(m, eq|er<<(uint(F)%32)|es<<(uint(G)%32)|et<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+12)) = ep ^ eu
		fe = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = ff
		dh = av - 16
		if dh != -144 {
			av = dh
			continue
		}
		break
		break
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ev ^ ap
	ew = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew ^ ao
	ex = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ex ^ am
	ey = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ey ^ an
	fg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	ad = b + 288
	w = 16
	ae = b + w
	ez = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = 8
	v = 255
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(I)%32))&v)+uint32(_consts[100]))))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ag&v)+uint32(_consts[100]))))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(w)%32))&v)+uint32(_consts[100]))))
	ai = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	J = 24
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(J)%32)))+uint32(_consts[100]))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez ^ (eA<<(uint(I)%32) | eB | eC<<(uint(w)%32) | eD<<(uint(J)%32))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ai&v)+uint32(_consts[100]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(I)%32))&v)+uint32(_consts[100]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(w)%32))&v)+uint32(_consts[100]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(J)%32)))+uint32(_consts[100]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eE ^ (eF | eG<<(uint(I)%32) | eH<<(uint(w)%32) | eI<<(uint(J)%32))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ah&v)+uint32(_consts[100]))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(I)%32))&v)+uint32(_consts[100]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(w)%32))&v)+uint32(_consts[100]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(J)%32)))+uint32(_consts[100]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eJ ^ (eK | eL<<(uint(I)%32) | eM<<(uint(w)%32) | eN<<(uint(J)%32))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(af&v)+uint32(_consts[100]))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(I)%32))&v)+uint32(_consts[100]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(w)%32))&v)+uint32(_consts[100]))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(J)%32)))+uint32(_consts[100]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eO ^ (eP | eQ<<(uint(I)%32) | eR<<(uint(w)%32) | eS<<(uint(J)%32))
	di = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dj
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = di
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	m.G0 = b + 528
	return
}
func Fn27757(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var I, e, v, w, c, x, o, j, y, p, J, z, K, L, A, N int32
	var B, q, r, k, O, P, Q, R, s, C, l, t, S, b, d, D int32
	var f, T, n, U, V, g, E, W, u, X, Y, Z, aa, ab, h, ac int32
	var ad, i int32
	var F, G, H, ae, af int64
	I = m.G0
	e = I - 80
	m.G0 = e
	v = l3 - 257
	if 2 < uint32(v&65535) {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	if l2 != 0 {
		goto h
	}
d:
	w = 0
	if l5 != 0 {
		goto i
	}
j:
	i = w
b:
	m.G0 = e + 80
	return i
h:
	c = Fn28044(m, 44)
	a = m.M
	if c == 0 {
		goto k
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16
	o = v<<6 + 128
	j = int32(uint32(o&65528) >> 3)
	y = 0
	p = Fn15101(m, y, 9203405, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		goto l
	}
	A = 0
m:
	Fn15079(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	B = 20
	q = o & 65535
	if q != 256 {
		goto n
	}
	r = 23462552
f:
	k = Fn15125(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	P = Fn15137(m, k, r, e, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 1 {
		l = k
		goto p
	}
	Fn15126(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = B
g:
	C = 0
	if l5 != 0 {
		goto q
	}
r:
	l = C
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto c
	}
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	G = base.I64_extend_i32_u(j)
	if 2147483648 <= uint64(G) {
		goto s
	}
	d = Fn28044(m, 8)
	a = m.M
	if d != 0 {
		goto t
	}
u:
	if l5 != 0 {
		goto v
	}
w:
	h = t
e:
	m.G0 = b + 80
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h == 0 {
		goto x
	}
	if l4 == 0 {
		i = c
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(o&65532)>>2)))))
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ad)
	i = c
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto j
k:
	x = 0
	if l5 != 0 {
		goto y
	}
z:
	i = x
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto z
a:
	return 0
l:
	z = 0
	K = Fn15579(m, l0, base.I32_wrap_i64(l1), l2, int32(uint32(j)>>1), 1000, p, j<<1|2, e, z, z)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = K
	goto m
c:
	Fn28045(m, c)
	a = m.M
	i = 0
	goto b
n:
	if q == 192 {
		r = 23461684
		goto f
	}
	if q != 128 {
		s = B
		goto g
	}
	r = 23460816
	goto f
o:
	s = 14
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	goto r
s:
	if l5 != 0 {
		goto A
	}
B:
	h = t
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto B
C:
	g = b + 32
	E = 9203405
	W = Fn28022(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8445663
	u = b + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(u))) = H
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ae = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	Y = Fn15557(m, n, j+e, base.I32_wrap_i64(G), b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto D
	}
	if l5 != 0 {
		goto E
	}
F:
	Fn15554(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15565(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn28045(m, d)
	a = m.M
	h = t
	goto e
t:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	f = Fn15563(m, D, 9130039, 8472407)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto G
	}
H:
	Fn28045(m, d)
	a = m.M
	goto u
G:
	n = Fn15553(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if n != 0 {
		goto C
	}
	Fn15565(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto H
v:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto w
D:
	h = d
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto F
x:
	Fn27754(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, E, b, ag, e, d, h, F, i, G, j, H, k, I, J int32
	var K, l, L, ah, n, o, N, w, ai, O, P, x, Q, R, y, S int32
	var T, U, aj, p, V, W, q, X, ak, r, s, Y, z, Z, al, aa int32
	var am, A, B, ab, C, ac, t, ad, u, v, ae, D, f, af int32
	_, _, _, _, _ = ag, ah, ai, ak, am
	if l1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 8
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto d
	}
	e = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(g, E)
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(d)>>2)) <= uint32(e) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 8
	if b == -1794895138 {
		goto f
	}
	i = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(h, F)
g:
	G = d - e<<2
	if uint32(G) <= uint32(i) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = 8
	if b == -1794895138 {
		goto h
	}
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(H)%32)) ^ base.I32_rotr(j, H)
i:
	if uint32(G) <= uint32(k) {
		goto a
	}
	if (i|k)&3 != 0 {
		goto a
	}
	I = c + i&-4
	J = e & -2
	K = I + J<<2
	l = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = 8
	ah = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto j
	}
	n = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(L)%32)) ^ base.I32_rotr(l, L)
k:
	if uint32(d) <= uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	N = 8
	if b == -1794895138 {
		goto l
	}
	w = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(N)%32)) ^ base.I32_rotr(o, N)
m:
	if uint32(d-n) <= uint32(w) {
		goto a
	}
	ai = base.B2i32(b == -1794895138)
	O = int32(uint32(e) >> 1)
	P = w
	x = e
	Q = n
	R = O
	y = O
	S = 0
	T = J
n:
	U = c + Q
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P+U))))
	if aj != 0 {
		f = 0
		goto b
	}
	p = Fn28015(m, l0, U)
	a = m.M
	if p == 0 {
		goto o
	}
	if x == 1 {
		f = 0
		goto b
	}
	am = base.B2i32(p < 0)
	if p < 0 {
		goto p
	}
	A = R
q:
	if p < 0 {
		goto r
	}
	B = x - y
s:
	ab = int32(uint32(B) >> 1)
	C = A + ab
	ac = I + C<<3
	t = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = 8
	if b == -1794895138 {
		goto t
	}
	u = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(t, ad)
u:
	if uint32(d) <= uint32(u) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 8
	if b == -1794895138 {
		goto v
	}
	D = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(v, ae)
w:
	if uint32(D) < uint32(d-u) {
		P = D
		x = B
		Q = u
		R = C
		y = ab
		S = A
		T = C << 1
		goto n
	}
a:
	f = 0
b:
	if f != 0 {
		goto x
	}
	af = l0
y:
	return af
c:
	return l0
d:
	e = g
	goto e
f:
	i = h
	goto g
h:
	k = j
	goto i
j:
	n = l
	goto k
l:
	w = o
	goto m
o:
	V = 2
	W = c + int32(uint32(k)>>2)<<(uint(V)%32) + T<<(uint(V)%32)
	q = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = 8
	ak = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto z
	}
	r = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(X)%32)) ^ base.I32_rotr(q, X)
A:
	if uint32(d) <= uint32(r) {
		f = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = 8
	if b == -1794895138 {
		goto B
	}
	z = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(Y)%32)) ^ base.I32_rotr(s, Y)
C:
	if uint32(d-r) <= uint32(z) {
		goto a
	}
	Z = r + c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z+Z))))
	if al != 0 {
		goto D
	}
	aa = Z
E:
	f = aa
	goto b
z:
	r = q
	goto A
B:
	z = s
	goto C
D:
	aa = 0
	goto E
p:
	A = S
	goto q
r:
	B = y
	goto s
t:
	u = t
	goto u
v:
	D = v
	goto w
x:
	af = f
	goto y
}
