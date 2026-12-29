//go:build !arm64 && !amd64

package p133

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p132"
	"math"
	"unsafe"
)

func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, x, b, y, k, z, A, B, C, l, D, n, E, o, F, G int32
	var H, I, J, K, L, N, p, d, O, g, P, Q, R, q, S, r int32
	var T, U, e, V, h, W, X, Y, s, Z, t, aa, ab, ac, f, ad int32
	var i, ae, af, ag, u, ah, v, ai, aj, w, ak, c int32
	_, _, _, _ = B, Q, X, af
	j = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	Fn350(m, l2, l3, b+76, b+72, b+68, b - -64, b+60)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < z {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	Fn334(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ac != 0 {
		goto c
	}
	f = Fn10026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	i = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn10008(m, ae, i, 8684075, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u&64 != 0 {
		c = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	v = ah - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		c = i
		goto b
	}
	if u&128 != 0 {
		goto h
	}
	Fn9443(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 80
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn10008(m, A, 0, 9233842, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o != 0 {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn334(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
	goto b
i:
	Fn325(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	Fn325(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	Fn329(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
f:
	d = Fn10026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	g = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn10008(m, P, g, 8684302, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		c = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		c = g
		goto b
	}
	if q&128 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = g
	goto b
o:
	Fn28045(m, d)
	a = m.M
	c = g
	goto b
g:
	e = Fn10026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	h = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn10008(m, W, h, 8684208, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&64 != 0 {
		c = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		c = h
		goto b
	}
	if s&128 != 0 {
		goto p
	}
	Fn9443(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = h
	goto b
p:
	Fn28045(m, e)
	a = m.M
	c = h
	goto b
c:
	Fn343(m, p, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	c = 1
	goto b
h:
	Fn28045(m, f)
	a = m.M
	c = i
	goto b
q:
	Fn343(m, w, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, ak, e, b, al, am, an, ao, N, ap, aq, ar, as, y, at, au int32
	var av, aw, ax, ay, az, O, z, c, aA, aB, aC, aD, aE, A, aF, P int32
	var B, Q, C, j, k, D, aG, aH, R, S, T, t, u, aI, aJ, aK int32
	var l, aL, n, aM, U, aN, f, E, V, F, W, G, X, o, Y, aO int32
	var g, H, Z, I, aa, J, ab, p, aP, aQ, K, aR, aS, aT, aU, aV int32
	var aW, v, aX, ac, ad, ae, h, q, aY, af, aZ, a0, w, a1, ag, ah int32
	var ai, i, r, a2, aj, a3, a4, d, a5, a6, a7, a8, x, a9, s int32
	_, _, _, _, _ = ar, at, av, ax, az
	L = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	b = -1
	al = Fn9253(m, l0, L, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		s = b
		goto c
	}
	an = Fn9246(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 60 {
		s = b
		goto c
	}
	N = 0
	ap = Fn9253(m, l0, N, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		s = b
		goto c
	}
	ar = 25697564
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	at = 25697552
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	av = 25697568
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	ax = 25697572
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	az = 25697560
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	z = 0
	c = Fn12840(m, 201, z, l0, z, z, 2144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = as
	*(*int32)(unsafe.Add(a, _consts[2])) = au
	*(*int32)(unsafe.Add(a, _consts[3])) = aw
	*(*int32)(unsafe.Add(a, _consts[4])) = ay
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	if O == 0 {
		goto i
	}
j:
	if c == 0 {
		s = b
		goto c
	}
k:
	aB = Fn12796(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 1 {
		x = b
		goto f
	}
	aD = Fn12823(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 1 {
		goto k
	}
	A = Fn12825(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if A == 0 {
		x = b
		goto f
	}
	P = 8745688
	B = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q == B {
		t = P
		u = B
		goto g
	}
	C = A + 1
	j = P
	k = Q
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 0 {
		goto m
	}
	if k == D {
		goto h
	}
	aG = Fn27873(m, k)
	a = m.M
	aH = Fn27873(m, D)
	a = m.M
	if aG == aH {
		goto h
	}
	t = j
	u = k
g:
	aI = Fn27873(m, u)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aK = Fn27873(m, aJ)
	a = m.M
	if aI-aK != 0 {
		x = b
		goto f
	}
	l = Fn12820(m, c, 8738386)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = Fn12820(m, c, 8478836)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	if n == 0 {
		d = b
		goto b
	}
	U = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((aN-48)&255) {
		o = U
		goto d
	}
	f = l + 1
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E == 0 {
		goto o
	}
	if uint32((E-48)&255) < 10 {
		f = f + 1
		goto n
	}
	if 25 < uint32((E&223-65)&255) {
		o = U
		goto d
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if V == 0 {
		o = 1
		goto d
	}
	F = f + 1
	W = V
p:
	G = base.B2i32(uint32((W&223-65)&255) < 26)
	if G == 0 {
		o = G
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if X != 0 {
		F = F + 1
		W = X
		goto p
	}
	o = G
d:
	if o == 0 {
		d = b
		goto b
	}
	Y = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 9 < uint32((aO-48)&255) {
		p = Y
		goto e
	}
	g = n + 1
q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		goto r
	}
	if uint32((H-48)&255) < 10 {
		g = g + 1
		goto q
	}
	if 25 < uint32((H&223-65)&255) {
		p = Y
		goto e
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 0 {
		p = 1
		goto e
	}
	I = g + 1
	aa = Z
s:
	J = base.B2i32(uint32((aa&223-65)&255) < 26)
	if J == 0 {
		p = J
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ab != 0 {
		I = I + 1
		aa = ab
		goto s
	}
	p = J
e:
	if p == 0 {
		d = b
		goto b
	}
	if l1 == 0 {
		goto t
	}
	aP = Fn9498(m, 1, 24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	K = 0
	aR = Fn28007(m, l, K, 10)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aR
	aU = Fn28007(m, n, 0, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX != 0 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a1 == 0 {
		d = K
		goto b
	}
	if w == 0 {
		goto w
	}
	ag = Fn28022(m, w)
	a = m.M
	ah = 0
	if ah < ag {
		goto x
	}
	ai = ah
y:
	i = ai
z:
	r = Fn9490(m, i&-8+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aj = r + 16
	if i != 0 {
		goto A
	}
B:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aj))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = r
	d = K
b:
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[a5].(func(*base.Module, int32))(m, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[a7].(func(*base.Module, int32))(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	x = d
f:
	Fn12818(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = x
c:
	m.G0 = e + 16
	return s
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto j
C:
	t = S
	u = B
	goto g
m:
	t = j
	u = k
	goto g
h:
	R = 1
	S = j + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T != 0 {
		C = C + R
		j = S
		k = T
		goto l
	}
	goto C
t:
	d = 0
	goto b
u:
	if v == 0 {
		goto D
	}
	ac = Fn28022(m, v)
	a = m.M
	ad = 0
	if ad < ac {
		goto E
	}
	ae = ad
F:
	h = ae
G:
	q = Fn9490(m, h&-8+24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	af = q + 16
	if h != 0 {
		goto H
	}
I:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+af))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = q
	goto v
D:
	h = 0
	goto G
E:
	ae = ac
	goto F
H:
	base.MemoryCopy(m, af, v, h)
	goto I
w:
	i = 0
	goto z
x:
	ai = ag
	goto y
A:
	base.MemoryCopy(m, aj, w, i)
	goto B
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, I, J, K, h, L, s, N, l, O, c, P, e int32
	var Q, R, S, T, U, V, W, n, X, Y, o, Z, aa, ab, t, p int32
	var f, ac, u, v, i, j, w, ad, ae, q, af, ag, x, ah, ai, aj int32
	var y, ak, z, al, A, B, am, d, C, an, k, ao, ap, D, aq, r int32
	var ar, as, E, at, g, au, av int32
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	I = Fn9565(m, H, 8990889, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = Fn544(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	l = Fn15178(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn9490(m, l&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = Fn15082(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	R = Fn15088(m, e, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = Fn15090(m, e, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	n = c + 16
	X = Fn15091(m, e, n, b+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if Z == 1 {
		goto g
	}
	p = o << 1
	f = Fn9490(m, p&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto h
	}
i:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(p+u))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	Fn15083(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn546(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
a:
	return
f:
	s = 0
	Fn8929(m, s, 2, 8696781, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	z = Fn15016(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
k:
	r = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		g = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		g = r
		goto c
	}
	Fn9443(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = r
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(n+o))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto l
	}
	t = 262
m:
	g = t
	goto c
l:
	t = 6
	goto m
h:
	i = u
	j = n
	w = v
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ae)
	q = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af&15)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i+q))) = uint8(ag)
	x = w - q
	if x != 0 {
		i = i + 2
		j = j + q
		w = x
		goto n
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A == 0 {
		goto o
	}
	d = A
p:
	C = z
q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = base.I32_rem_s(an+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ao == k {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = C
	D = Fn15016(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D != 0 {
		C = D
		goto q
	}
	goto k
o:
	B = Fn9519(m, 1, 72)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = B
	d = B
	goto p
r:
	ap = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ap
	goto s
}
func Fn711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, u, b, h, v, w, x, c, y, n, z, i, o, j, A, B int32
	var C, D, E, p, q, F, G, H, I, J, e, K, r, L, N, O int32
	var P, Q, R, S, T, f, U, V, k, W, X, d, Y, Z, g, aa int32
	var ab, ac, s, ad, ae, af, t, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_ = aq
	l = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(l)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 87
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	w = Fn9565(m, v, 8990912, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	c = h - 72
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+27)))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h-68)))
	p = 0
	q = Fn19975(m, E, i+16, p, p, b+88)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
g:
	n = 0
	Fn11878(m, n, 8916504, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = h - 68
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Fn19979(m, K, i+16, o, b+80, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = Fn19972(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S - 100 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	if ah == 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = Fn19978(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn697(m, c, q, 8580673, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn19931(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = Fn19995(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	Fn697(m, c, r, 8570376, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ag == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto c
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if U == 0 {
		goto p
	}
	k = 0
	if f == k {
		d = k
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if W == 0 {
		d = k
		goto f
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	d = X
f:
	Y = Fn11264(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if d <= 0 {
		goto c
	}
	g = 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn712(m, c, aa, g, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = Fn19993(m, ac, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn28022(m, s)
	a = m.M
	Fn9584(m, l1, s, ae, b - -64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = g + 1
	if d != t {
		g = t
		goto q
	}
	goto c
p:
	Fn712(m, c, f, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = Fn20170(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = Fn19995(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn697(m, c, aj, 8570344, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, F, ad, ae, G, H, af, ag, ah, ai, e, p, I, aj int32
	var J, n, ak, K, L, q, r, c, f, s, al, t, u, v, N, am int32
	var O, g, an, P, d, Q, ao, w, R, x, y, S, ap, T, o, aq int32
	var z, A, B, U, ar, V, h, W, C, as, X, D, i, j, at, Y int32
	var au, av, Z, aw, E, k, l, ax, aa, ay int32
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	if l2 != 0 {
		goto i
	}
	F = 8580701
j:
	ad = Fn9565(m, ac, F, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if H == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(p) <= 14 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = aj
n:
	if q == 0 {
		goto a
	}
	r = q
o:
	if l2 != 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = Fn12547(m, r, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if Z == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if E == 0 {
		goto a
	}
	k = Fn28022(m, E)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if k != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aa))) = uint8(ay)
a:
	m.G0 = b + 32
	return
i:
	F = 9289000
	goto j
b:
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	Fn11878(m, 0, 9036108, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
s:
	if e == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		goto h
	}
	n = J
t:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ak == 1 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if K != 0 {
		n = K
		goto t
	}
h:
	L = 0
v:
	q = L
	goto n
l:
	I = int32(1) << (uint(p) % 32)
	if I&23616 != 0 {
		goto a
	}
	if I&8704 != 0 {
		goto s
	}
	if p == 1 {
		r = e
		goto o
	}
	goto m
u:
	L = n
	goto v
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = r
w:
	s = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if s == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if al == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == c {
		goto x
	}
	if t == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	u = t
	v = c
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N != am {
		goto B
	}
	O = 1
	if N != 0 {
		u = u + O
		v = v + O
		goto A
	}
	g = 1
c:
	if g == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+36))
	X = an + 12
C:
	D = *(*int32)(unsafe.Add(a, uint32(X)))
	if D == 0 {
		goto a
	}
	i = Fn28022(m, D)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if i != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(au)
	goto a
F:
	X = d + 8
	goto C
e:
	P = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if P != 0 {
		goto G
	}
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if as == 1 {
		f = C
		goto w
	}
	goto a
x:
	g = 1
	goto c
y:
	g = 0
	goto c
z:
	g = 0
	goto c
B:
	g = 0
	goto c
G:
	d = P
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = 8527647
	if w == R {
		goto J
	}
	if w == 0 {
		goto K
	}
	x = w
	y = R
L:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S != ap {
		goto M
	}
	T = 1
	if S != 0 {
		x = x + T
		y = y + T
		goto L
	}
	o = 1
g:
	if o == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if z == c {
		goto N
	}
	if z == 0 {
		goto O
	}
	if c == 0 {
		goto P
	}
	A = z
	B = c
Q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U != ar {
		goto R
	}
	V = 1
	if U != 0 {
		A = A + V
		B = B + V
		goto Q
	}
	h = 1
d:
	if h != 0 {
		goto F
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != 0 {
		d = W
		goto I
	}
	goto H
J:
	o = 1
	goto g
K:
	o = 0
	goto g
M:
	o = 0
	goto g
N:
	h = 1
	goto d
O:
	h = 0
	goto d
P:
	h = 0
	goto d
R:
	h = 0
	goto d
D:
	base.MemoryCopy(m, Y, D, i)
	goto E
q:
	base.MemoryCopy(m, aa, E, k)
	goto r
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, g, h, r, c, W, s, f, l, t, u, X, Y, v, Z int32
	var w, d, aa, x, ab, ac, y, ad, z, i, A, n, ae, B, af, ag int32
	var ah, j, C, k, ai, D, o, E, F, G, H, p, I, J, aj, K int32
	var L, N, O, e, P, ak, Q, al, R, am, S, an, T, ao, ap, aq int32
	var q, U, ar, as int32
	_, _ = ap, ar
	V = m.G0
	b = V - 16
	m.G0 = b
	if l3 != 0 {
		goto e
	}
	g = 9357320
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(r) < 2 {
		i = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r - 1
	c = Fn11286(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		i = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 24
	t = s * l
	u = t - l
	X = base.I32_div_u_s(u, l)
	if X&1 == 0 {
		goto g
	}
	w = f
h:
	if uint32(u) < 24 {
		i = c
		goto b
	}
	d = w
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aa != 0 {
		goto j
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if ac != 0 {
		goto l
	}
m:
	z = d + 48
	if z != f+t {
		d = z
		goto i
	}
	i = c
b:
	A = Fn11258(m, i, g, l4)
	a = m.M
	if A == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(C) < 2 {
		q = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C - 1
	k = Fn11286(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = 4
	F = D << (uint(E) % 32)
	G = F - 16
	H = (int32(uint32(G)>>(uint(E)%32)) + 1) & 3
	if H != 0 {
		goto o
	}
	O = o
p:
	if uint32(G) < 48 {
		goto d
	}
	e = O
q:
	P = e + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ak != 0 {
		goto r
	}
s:
	Q = e + 24
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if al != 0 {
		goto t
	}
u:
	R = e + 40
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if am != 0 {
		goto v
	}
w:
	S = e + 56
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if an != 0 {
		goto x
	}
y:
	T = e - -64
	if T != o+F {
		e = T
		goto q
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	ap = Fn11300(m, ao, g, l4, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = k
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l2 != 0 {
		goto z
	}
	U = 12
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ar = Fn11309(m, q, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = b + 16
	return
e:
	g = l3
	goto f
a:
	return
g:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 0 {
		goto B
	}
C:
	w = f + 24
	goto h
B:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	goto C
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	goto m
n:
	n = Fn9467(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn11260(m, n, 8, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11299(m, ag, g, l4, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = n
	goto c
o:
	p = o
	I = H << 4
D:
	J = p + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aj != 0 {
		goto E
	}
F:
	K = 16
	L = p + K
	N = I - K
	if N != 0 {
		p = L
		I = N
		goto D
	}
	O = L
	goto p
E:
	*(*int32)(unsafe.Add(a, uint32(J))) = 12
	goto F
r:
	*(*int32)(unsafe.Add(a, uint32(P))) = 12
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 12
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = 12
	goto y
z:
	U = 13
	goto A
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, D, d, r, h, E, F, G, H, e, i, I, J, j, K int32
	var s, q, k, l, L, N, O, P, n, t, f, c, g, u, Q, R int32
	var v, w, S, T, U, V, W, X, Y, x, y, Z, z, A, aa, ab int32
	var ac, B, b, ad, ae, af, ag, ah, ai, aj, C, ak, al, am int32
	var an int64
	_, _, _ = V, ad, al
	o = 0
	p = 33554432
	D = m.G0
	d = D - 32
	m.G0 = d
	if l2 == o {
		goto g
	}
	h = Fn11258(m, l2, 8600031, 6)
	a = m.M
	if h == 0 {
		e = l1
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if E == 4 {
		goto h
	}
	G = Fn11642(m, h, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
e:
	i = Fn11258(m, l2, 8524441, 7)
	a = m.M
	if i == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto j
	}
	j = i
k:
	if e == 1024 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 7 {
		goto m
	}
	s = 0
n:
	q = p
	k = s
f:
	l = Fn11258(m, l2, 8537559, 5)
	a = m.M
	if l == 0 {
		f = e
		c = q
		g = k
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L == 4 {
		goto o
	}
	O = Fn11642(m, l, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
p:
	if n&83886080 != 0 {
		goto q
	}
	t = n | 33554432
r:
	f = e
	c = t
	g = k
d:
	u = 402653184
	if c&u == u {
		goto s
	}
	v = c & 268435456
	w = c & 134217728
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if S == 7 {
		goto t
	}
	if c&16777216 != 0 {
		goto u
	}
	Fn1808(m, l0, f, c, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c&67108864 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	C = Fn11261(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	al = Fn11308(m, C, d+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
g:
	if l1 == -1 {
		goto v
	}
	if l3&83886080 != 0 {
		goto w
	}
	r = l3 | 33554432
x:
	f = l1
	c = r
	g = o
	goto d
v:
	f = l3
	c = p
	g = o
	goto d
w:
	r = l3
	goto x
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
	goto e
a:
	return
i:
	q = p
	k = 0
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	j = J + 8
	goto k
l:
	q = 0
	k = j
	goto f
m:
	s = j
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N
	goto p
q:
	t = n
	goto r
s:
	Fn11805(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	Fn9538(m, l4, 9108028, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
t:
	if c&33554432 != 0 {
		goto y
	}
	Fn1812(m, l0, f, c, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
y:
	Fn11805(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		goto z
	}
	if w != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = Fn9987(m, U, 9228876, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
u:
	if v != 0 {
		goto B
	}
	Fn11805(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x == 10 {
		goto D
	}
	z = l0
	A = x
E:
	switch A&255 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	default:
		B = 8710982
	}
U:
	b = B
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ad = Fn10008(m, Y, 0, 9235007, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn11805(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
S:
	B = 8705109
	goto U
G:
	b = 8780740
	goto b
F:
	b = 8800673
	goto b
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b = 8493992
	goto b
R:
	b = 8896023
	goto b
Q:
	b = 8891287
	goto b
K:
	b = 8414685
	goto b
P:
	b = 8839066
	goto b
O:
	b = 8839331
	goto b
M:
	b = 8869551
	goto b
J:
	b = 8758555
	goto b
I:
	b = 8494133
	goto b
H:
	b = 8459864
	goto b
L:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b = ac + 16
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = Z
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
}
func Fn1911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, t, H, e, I, f, d, J, K, g, L, u, N, l int32
	var n, v, w, x, h, y, i, z, O, o, P, Q, R, p, S, T int32
	var U, V, A, W, q, X, Y, Z, aa, B, ab, ac, c, ad, j, C int32
	var ae, af, r, ag, ah, D, ai, aj, ak, al, k, E, am, an, s, ao int32
	var ap, aq, ar, as, at int32
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 3 {
		goto i
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto j
	}
	o = d
k:
	if o == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, Q+16, 0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	t = 3
	Fn9529(m, t, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
e:
	p = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto m
	}
	U = Fn9553(m, p, b+28, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto g
	}
	A = 0
	Fn9530(m, 9, 2, A, A, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
j:
	if d == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if g == d {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto n
	}
	x = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == d)
	if h == d {
		i = y
		goto f
	}
	if h != 0 {
		x = h
		goto o
	}
	i = y
f:
	z = i
p:
	if z != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	o = O
	goto k
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = N
	n = u - 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == d)
	if v == d {
		i = w
		goto f
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	i = w
	goto f
q:
	z = 0
	goto p
l:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
g:
	q = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto s
	}
	Z = Fn9553(m, q, b+24, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	B = 0
	Fn9530(m, 9, 3, B, B, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	goto g
h:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if ad != 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if k < am {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if an < k {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if s < ao {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if ap < s {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E+k<<2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+s))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto b
s:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	goto h
t:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if C == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if j < ae {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if af < j {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if r < ag {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if !(ah < r) {
		D = 2
		ai = *(*int32)(unsafe.Add(a, uint32(C+j<<(uint(D)%32))))
		aj = *(*int32)(unsafe.Add(a, uint32(ai+r<<(uint(D)%32))))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = aj
		goto b
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn8929(m, 0, 8, 8553680, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	Fn8929(m, 0, 8, 8553680, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, ak, b, al, F, am, o, G, H, an, p, ao, q, r, s, t int32
	var ap, aq, ar, as, at, au, I, c, k, i, J, av, aw, ax, K, ay int32
	var L, az, N, O, l, aA, aB, P, u, d, Q, R, aC, v, w, aD int32
	var j, S, aE, aF, aG, T, aH, U, aI, V, W, n, aJ, aK, X, x int32
	var e, Y, Z, aL, y, z, aM, aa, f, g, h, ab, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, ac, a0, a1, ad, a2, a3, ae, af, ag, ah, A, B, C, ai float64
	var D, aj, a4, a5, a6, a7, a8, a9 float64
	E = 0
	ak = m.G0
	b = ak - 176
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 2 {
		goto j
	}
	o = l0 + 48
	G = 9
	H = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 7 {
		q = H
		r = G
		s = o
		t = 1
		goto e
	}
	p = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 7 {
		goto k
	}
	q = H
	r = G
	s = p
	t = 2
e:
	Fn9530(m, r, t, 0, q, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
k:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if ar != 6 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if au == 6 {
		goto m
	}
	Fn9538(m, 2, 8505263, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
j:
	F = 2
	Fn9529(m, F, F)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		q = E
		r = 1
		s = E
		t = 0
		goto e
	}
a:
	return
l:
	Fn9538(m, 1, 8505263, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, 2, 8734233, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9537(m, 1, 8734233, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
m:
	I = 0
	c = I
	k = I
p:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	J = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if av&4 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(az|c)<<2)))
	if N == -1 {
		u = J
		goto c
	}
	O = N
r:
	l = O + L
	aA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aA != c {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aB != 0 {
		goto f
	}
	d = l
g:
	if d != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	S = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aE&4 != 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(aI|c)<<2)))
	if V == -1 {
		x = S
		goto d
	}
	W = V
v:
	n = W + U
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ != c {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aK != 0 {
		goto h
	}
	e = n
i:
	if e != 0 {
		goto w
	}
x:
	aa = c + 1
	if aa != 6 {
		c = aa
		k = k + 8
		goto p
	}
	f = b + 32
	g = b + 128
	h = b + 80
	a2 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)+40))
	ae = *(*float64)(unsafe.Add(a, uint32(g)+32))
	af = *(*float64)(unsafe.Add(a, uint32(g)+40))
	ag = *(*float64)(unsafe.Add(a, uint32(g)))
	ah = *(*float64)(unsafe.Add(a, uint32(g)+8))
	A = *(*float64)(unsafe.Add(a, uint32(h)))
	B = *(*float64)(unsafe.Add(a, uint32(h)+16))
	C = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(g)+16))
	D = *(*float64)(unsafe.Add(a, uint32(h)+24))
	aj = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_add(base.F64_mul(C, ai), base.F64_mul(D, aj))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(base.F64_mul(A, ai), base.F64_mul(B, aj))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(base.F64_mul(ag, C), base.F64_mul(ah, D))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(base.F64_mul(ag, A), base.F64_mul(ah, B))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_add(a3, base.F64_add(base.F64_mul(C, ae), base.F64_mul(D, af)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_add(a2, base.F64_add(base.F64_mul(A, ae), base.F64_mul(B, af)))
	ab = Fn11261(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	Fn11270(m, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	Fn9588(m, l1, 0, a4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	Fn9588(m, l1, 1, a5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	Fn9588(m, l1, 2, a6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+56))
	Fn9588(m, l1, 3, a7)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+64))
	Fn9588(m, l1, 4, a8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+72))
	Fn9588(m, l1, 5, a9)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
c:
	d = u
	goto g
q:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(c) < uint32(aw) {
		goto y
	}
z:
	d = 0
	goto g
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = ax + c<<4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ay != 0 {
		u = K
		goto c
	}
	goto z
A:
	u = J
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P != -1 {
		O = P
		goto r
	}
	goto A
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q == 10 {
		goto B
	}
	v = d
	w = Q
C:
	if 2 < uint32((w-4)&255) {
		goto o
	}
	if w&255 == 5 {
		goto D
	}
	aZ = Fn11654(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = aZ
E:
	*(*float64)(unsafe.Add(a, uint32(b+128+k))) = ac
	goto t
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	v = R + 8
	w = aC
	goto C
D:
	aY = *(*float64)(unsafe.Add(a, uint32(v)))
	ac = aY
	goto E
d:
	e = x
	goto i
u:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(c) < uint32(aF) {
		goto F
	}
G:
	e = 0
	goto i
F:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = aG + c<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aH != 0 {
		x = T
		goto d
	}
	goto G
H:
	x = S
	goto d
h:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != -1 {
		W = X
		goto v
	}
	goto H
w:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Y == 10 {
		goto I
	}
	y = e
	z = Y
J:
	if 2 < uint32((z-4)&255) {
		goto n
	}
	if z&255 == 5 {
		goto K
	}
	a1 = Fn11654(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = a1
L:
	*(*float64)(unsafe.Add(a, uint32(b+80+k))) = ad
	goto x
I:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	y = Z + 8
	z = aL
	goto J
K:
	a0 = *(*float64)(unsafe.Add(a, uint32(y)))
	ad = a0
	goto L
}
func Fn2233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, p, j, c, q, d, r, s, t, e, u, g, v, w, k int32
	var x, h, y, l, C, i, n, o, z, A, D, E, F, f, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	B = m.G0
	b = B - 16
	m.G0 = b
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = int32(uint32(j)>>3) & 63
	if uint32(c) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	d = q - c
	r = d << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t + int32(uint32(d)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = 64 - c
	if uint32(e) <= uint32(d) {
		u = l1 + 28
		if e != 0 {
			base.MemoryCopy(m, u+c, int32(20767584), e)
		} else {
		}
		Fn2232(m, l1, u)
		a = m.M
		if uint32(c^127) < uint32(d) {
			g = e
			for {
				Fn2232(m, l1, g+20767584)
				a = m.M
				v = g - -64
				if uint32(g+127) < uint32(d) {
					g = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = e
		}
		k = w
		x = 0
	} else {
		k = 0
		x = c
	}
	h = l1 + 28
	y = d - k
	if y != 0 {
		base.MemoryCopy(m, x+h, k+20767584, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = C + base.B2i32(4294967231 < uint32(l))
	i = int32(uint32(l)>>3) & 63
	if 56 <= uint32(i) {
		n = 64 - i
		if n != 0 {
			base.MemoryCopy(m, i+h, b+8, n)
		} else {
		}
		Fn2232(m, l1, h)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = i
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+h, b+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 8
	G = int32(uint32(F) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = int32(uint32(aa) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ac)
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = b + 16
	return
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, aa, b, w, ab, I, ac, x, y, ad, J, z, ae, K, k, c int32
	var d, af, ag, L, ah, e, A, h, l, i, g, B, N, O, ai, aj int32
	var ak, f, al, am, C, P, Q, D, n, E, F, G, an, H, R, S int32
	var o, ao, ap, aq, T, ar, p, q, r, U, s, t, V, W, as, u int32
	var X, Y, Z, v int32
	_ = an
	j = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w = Fn2342(m, l3, l4, b+8, 20813664, l6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	x = Fn27877(m, 20813664)
	a = m.M
	if x == -1 {
		goto f
	}
	y = Fn27877(m, l6)
	a = m.M
	if y == -1 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))))
	if uint32(ad) < 216 {
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, _consts[20])) = 28
	c = -1
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	A = ah
	h = e
	l = j
	i = -1
	g = j
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	if B != 0 {
		goto n
	}
	N = 0
o:
	if B != 0 {
		goto p
	}
	O = 0
q:
	ai = Fn27878(m, c, N, O, b+16, b+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == 4 {
		s = l
		t = g
		goto g
	}
	if ai != -1 {
		f = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	switch ak - 1 {
	case 0:
		f = l
		goto c
	default:
	case 24:
		goto r
	case 27:
		goto s
	}
	f = 6
c:
	if uint32(g) < uint32(l5) {
		p = A
		q = h
		r = i
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if al == am {
		goto t
	}
	Q = 0
	D = h - e
	if 5 <= uint32(D) {
		goto u
	}
	o = Q
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if ao != ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = o + 4
	p = aq - T
	q = e + T
	r = int32(uint32(D-o)>>2) + i
d:
	U = g + 1
	if B != 0 {
		A = p
		h = q
		l = f
		i = r
		g = U
		goto m
	}
	s = f
	t = U
g:
	if d == 0 {
		u = s
		X = t
		goto w
	}
	V = s
	W = t
x:
	Fn9443(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = V
	X = W
w:
	if c&1 == 0 {
		goto y
	}
z:
	if uint32(X) < uint32(l5) {
		goto A
	}
	Y = u
B:
	if u != 0 {
		goto C
	}
	Z = Y
D:
	v = Z
e:
	m.G0 = b + 32
	return v
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		v = w
		goto e
	}
	Fn9443(m, I)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = w
	goto e
j:
	J = 1
	z = x<<(uint(J)%32) | y<<16 | J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[19]))))
	K = ae - 202
	if 8 < uint32(K) {
		goto E
	}
	if int32(1)<<(uint(K)%32)&263 == 0 {
		goto F
	}
	k = Fn28044(m, 8)
	a = m.M
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	c = k
	goto b
E:
	c = z
	goto b
F:
	c = z
	goto b
G:
	c = -1
	goto b
k:
	if d != 0 {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	if ag == 28 {
		goto J
	}
	L = 1
K:
	v = L
	goto e
H:
	Fn9443(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto I
J:
	L = 2
	goto K
l:
	V = j
	W = j
	goto x
n:
	N = b + 24
	goto o
p:
	O = b + 20
	goto q
r:
	f = 4
	goto c
s:
	f = 5
	goto c
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = ar
	q = e
	r = -1
	goto d
t:
	if i == -1 {
		goto L
	}
	C = i
M:
	P = A - 4
	if P != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	if l7 == 0 {
		s = f
		t = g
		goto g
	}
	goto h
L:
	C = g
	goto M
N:
	p = P
	q = h + 4
	r = C
	goto d
u:
	n = Q
	E = 4
O:
	F = *(*int32)(unsafe.Add(a, uint32(e+E)))
	G = *(*int32)(unsafe.Add(a, uint32(e+n)))
	an = base.B2i32(F == G)
	if F == G {
		goto P
	}
	H = 0
Q:
	if F == G {
		goto R
	}
	R = n
S:
	S = E - R + 4
	if uint32(S) < uint32(D) {
		n = H
		E = S
		goto O
	}
	o = H
	goto v
P:
	H = n + 4
	goto Q
R:
	R = 0
	goto S
y:
	Fn28045(m, c)
	a = m.M
	goto z
A:
	Y = 9
	goto B
C:
	Z = u
	goto D
}
func Fn2649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, u, b, v, w, x, y, k, z, A, B, g, c, C, l, n int32
	var o, D, h, E, F, G, H, I, d, J, e, K, p, L, N, O int32
	var f, P, Q, R, S, T, q, U, V, W, X, r, Y, Z, aa, ab int32
	var i, ac, ad, ae, af, s, ag, ah, ai int32
	var aj, t float64
	_, _ = S, ac
	j = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	Fn2376(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	if x == 8 {
		goto d
	}
	k = 0
e:
	z = Fn9566(m, w, k, 9069318, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	c = g - 16
	Fn2376(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = g - 8
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	h = g - 12
	aj = Fn22885(m, n, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < G {
		goto g
	}
	t = base.F64_div(aj, float64(1000))
	if base.F64_gt(base.F64_abs(t), float64(9.223372036854776e+18)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_trunc_sat_f64_s(t)
	d = Fn9114(m, b - -64, 22, 8729681, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn9490(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto i
	}
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+136))
	f = Fn2563(m, O, c, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[23]))
	S = Fn9574(m, l1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(q)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+188))
	Fn10040(m, V, q, b+48, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if X != 0 {
		goto l
	}
	Fn11805(m, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	ac = Fn11440(m, ab, i, i, 8817467, 11, b+96, 1, f, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	switch ae {
	case 0, 2:
		goto m
	default:
	}
n:
	Fn11805(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn11805(m, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
d:
	k = l0 + 16
	goto e
f:
	o = 0
	Fn11878(m, o, 8622578, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, c, 8924711)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn2382(m, c, 1, 8608546)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	base.MemoryCopy(m, p, b - -64, d)
	goto j
k:
	Fn11805(m, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Fn11805(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto n
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y | 256
	Fn11805(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = b + 48
	goto c
m:
	Fn2382(m, c, 1, 8924670)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = l1
	goto c
}
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, k, V, t, A, B, h, l, W, X, Y, n, C, D, Z int32
	var aa, o, ab, p, d, b, i, E, F, ac, G, ad, ae, H, u, q int32
	var I, v, J, af, K, ag, w, L, N, ah, ai, aj, ak, g, al, O int32
	var r, x, P, y, Q, am, an, ao, R, e, ap, S, z, T, U, aq int32
	var s, ar, j int32
	_ = Y
	f = 0
	c = (l1 + 3) & -4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if V == f {
		goto f
	}
	t = k + 4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if A == 0 {
		goto d
	}
	B = f
	h = A
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c == l {
		goto h
	}
	Y = base.B2i32(uint32(l) < uint32(c))
	if uint32(l) < uint32(c) {
		goto i
	}
	n = h
j:
	if uint32(l) < uint32(c) {
		goto k
	}
	C = 8
l:
	D = *(*int32)(unsafe.Add(a, uint32(h+C)))
	if D != 0 {
		B = n
		h = D
		goto g
	}
	if n == 0 {
		goto d
	}
	Z = Fn2961(m, k, n, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
e:
	if o != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + 1
		return o
	}
f:
	p = c + 4
	if p == 0 {
		j = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = i + p
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) <= uint32(F) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = f
		goto b
	}
	if i == 0 {
		goto n
	}
	K = (F - i) & -4
	if 5 <= uint32(K) {
		goto o
	}
p:
	g = Fn3536(m, 1, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	e = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + 1
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = e
	T = S
	U = S + p
s:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	s = aq + T
t:
	if s == 0 {
		j = f
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	j = s + 4
b:
	return j
d:
	o = 0
	goto e
h:
	W = Fn2961(m, k, h, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		o = W
		goto e
	}
a:
	return 0
i:
	n = B
	goto j
k:
	C = 4
	goto l
m:
	z = b
	T = i
	U = E
	goto s
n:
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		goto u
	}
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	u = (c + 7) & -4
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= uint32(u^-1) {
		goto v
	}
	I = H
w:
	if uint32(q) < uint32(u) {
		goto x
	}
	v = q
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	J = Fn3534(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	s = J
	goto t
u:
	ad = Fn3537(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto c
v:
	I = q
	goto w
x:
	v = u + I
	goto y
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 4
	L = K - w
	*(*int32)(unsafe.Add(a, uint32(ag+i))) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2960(m, N, N+w, L, ah+ai+w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	goto p
q:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = (c + 7) & -4
	if uint32(r) <= uint32(x^-1) {
		goto z
	}
	P = O
A:
	if uint32(r) < uint32(x) {
		goto B
	}
	y = r
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	Q = Fn3534(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto D
	}
	an = Fn3537(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	R = an
E:
	e = R
	goto r
z:
	P = r
	goto A
B:
	y = P + x
	goto C
D:
	R = g
	goto E
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, n, w, x, o, y, z, A, h, B, C, D, p, E, F int32
	var c, G, H, I, J, K, L, N, q, O, P, Q, i, R, S, T int32
	var r, U, V, d, W, X, Y, s, j, k, t, g, Z, l, aa, b int32
	var ab int32
	var ac, e, ad, f int64
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch n - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto c
	case 17:
		goto f
	default:
	}
	if n != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if J != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, K, L, 13)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ad
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto g
	}
	i = q
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if R&1 != 0 {
		goto i
	}
	r = i
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	b = l2
b:
	ab = m.G0
	m.G0 = ab + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(j+1) {
		goto l
	}
	l = j
m:
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + 1
	b = l1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, w, l1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ac
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if y&16 == 0 {
		goto n
	}
	h = o
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if B&1 != 0 {
		goto p
	}
	p = h
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2518
	b = l1 + 1
	goto b
a:
	return 0
n:
	Fn3370(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = A
	goto o
p:
	Fn3371(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = D
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
g:
	Fn3370(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = Q
	goto h
i:
	Fn3371(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = T
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - k + 4097
	g = Fn3535(m, k, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + t
	l = g + (j - k)
	goto m
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, t, h, c, b, g, d, u, n, v, I, w, x, y, z, J int32
	var A, B, C, o, D, E, F, p, q, r, G, s, K, H, j, e int32
	var f, i, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l + t
	if t == 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	c = l2
	b = l
j:
	g = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d - 14 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 13:
		goto m
	}
	if uint32((d-33)&255) <= 93 {
		goto n
	}
	if base.I32_extend8_s(d) < 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = K
o:
	if H != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = g
c:
	e = j
	f = c + 4
a:
	if uint32(h) <= uint32(e) {
		i = e
		k = f
		goto d
	}
	if uint32(f) < uint32(l2+l3<<2) {
		c = f
		b = e
		goto j
	}
	i = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - i
	return (k - l2) >> 2
f:
	i = l
	k = l2
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = g
	f = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = g
	f = c
	goto a
m:
	if h-g <= 2 {
		goto p
	}
	x = b + 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if z != 36 {
		goto e
	}
	if y != 41 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J != 67 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = x
	f = c
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	u = c + 4
	if uint32(h) <= uint32(g) {
		e = g
		f = u
		goto a
	}
	n = b + 2
	if uint32(n) < uint32(h) {
		goto q
	}
	v = n
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I == 36 {
		goto s
	}
	w = n
t:
	e = w
	f = u
	goto a
q:
	v = b + 3
	goto r
s:
	w = v
	goto t
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	if z == 36 {
		goto u
	}
	A = b + 2
v:
	if y == 41 {
		goto w
	}
	B = A
x:
	j = B
	goto c
u:
	A = b + 3
	goto v
w:
	B = x
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	j = g
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 1 {
		H = C
		goto o
	}
	if g == h {
		goto y
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((o-33)&255) {
		s = -1
		goto h
	}
	if uint32(d) <= 70 {
		goto z
	}
	if d == 73 {
		goto b
	}
	if 125 < uint32(d) {
		goto b
	}
	p = -13414
	q = 22315952
	r = 188
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q+d*r+o<<1+p))))
	if G != 0 {
		s = G
		goto h
	}
b:
	s = -1
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	j = b + 2
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = h
	k = c + 4
	goto d
z:
	D = -254
	E = 22289344
	F = 380
	if d != 34 {
		p = D
		q = E
		r = F
		goto i
	}
	if uint32(o) < 102 {
		p = D
		q = E
		r = F
		goto i
	}
	goto b
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var s, y, g, t, e, i, u, k, c, n, E, h, f, j, o, v int32
	var z, A, B, l, C, p, w, D, a, b, q, x, r int32
	s = *(*int32)(unsafe.Add(d, uint32(l0)))
	y = *(*int32)(unsafe.Add(d, uint32(l1)))
	g = s + y
	if y == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	t = l2
	e = s
i:
	i = e + 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	k = base.I32_extend8_s(u)
	if 0 <= k {
		goto j
	}
	if 6 <= uint32((k+95)&255) {
		goto k
	}
	if uint32(g) <= uint32(i) {
		a = i
		b = -1
		goto a
	}
l:
	o = e + 2
	v = -1
	z = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 93 < uint32((z+95)&255) {
		a = o
		b = v
		goto a
	}
	A = u*94 + z
	if 23985 < uint32(A) {
		a = o
		b = v
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(d, uint32(A<<1)+uint32(_consts[24]))))
	if B == 0 {
		a = o
		b = v
		goto a
	}
	a = o
	b = B
a:
	*(*int32)(unsafe.Add(d, uint32(t))) = b
	q = t + 4
	if uint32(g) <= uint32(a) {
		x = q
		r = a
		goto d
	}
	if uint32(q) < uint32(l2+l3<<2) {
		t = q
		e = a
		goto i
	}
	x = q
	r = a
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = r
	*(*int32)(unsafe.Add(d, uint32(l1))) = g - r
	return (x - l2) >> 2
c:
	x = l2
	r = s
	goto d
j:
	a = i
	b = u
	goto a
b:
	l = e + 4
	C = int32(*(*uint8)(unsafe.Add(d, uint32(e)+3)))
	if uint32((C+1)&255) < 162 {
		a = l
		b = c
		goto a
	}
	p = j*94 + C - 15134
	if h != 0 {
		goto e
	}
	if 8852 <= uint32(p) {
		goto e
	}
	w = 22491696
f:
	D = int32(*(*uint16)(unsafe.Add(d, uint32(p<<1+w-322))))
	if D == 0 {
		a = l
		b = c
		goto a
	}
	a = l
	b = D
	goto a
g:
	if uint32(g) <= uint32(f) {
		a = f
		b = c
		goto a
	}
	goto b
m:
	if base.B2i32(h == 1)&base.B2i32(uint32(j) < 243) != 0 {
		goto g
	}
	if h != 13 {
		a = f
		b = c
		goto a
	}
	if 231 < uint32(j) {
		a = f
		b = c
		goto a
	}
	if uint32(f) < uint32(g) {
		goto b
	}
	a = f
	b = c
	goto a
k:
	if k == -61 {
		goto h
	}
	if 59 < uint32((k+62)&255) {
		goto h
	}
	if uint32(i) < uint32(g) {
		goto l
	}
h:
	c = -1
	if k != -114 {
		a = i
		b = c
		goto a
	}
	if uint32(g) <= uint32(i) {
		a = i
		b = c
		goto a
	}
	n = e + 2
	E = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	h = E - 161
	if 13 < uint32(h) {
		a = n
		b = c
		goto a
	}
	if int32(1)<<(uint(h)%32)&8195 == 0 {
		a = n
		b = c
		goto a
	}
	if uint32(g) <= uint32(n) {
		a = n
		b = c
		goto a
	}
	f = e + 3
	j = int32(*(*uint8)(unsafe.Add(d, uint32(e)+2)))
	if uint32(j) < 161 {
		a = f
		b = c
		goto a
	}
	if h != 0 {
		goto m
	}
	if uint32(j) < 167 {
		goto g
	}
	if j == 195 {
		a = f
		b = c
		goto a
	}
	if 59 < uint32((j+62)&255) {
		a = f
		b = c
		goto a
	}
	if uint32(f) < uint32(g) {
		goto b
	}
	a = f
	b = c
	goto a
e:
	if h != 1 {
		goto n
	}
	if !(7811 <= uint32(p)) {
		w = 22509088
		goto f
	}
n:
	if h != 13 {
		a = l
		b = c
		goto a
	}
	if 6750 < uint32(p) {
		a = l
		b = c
		goto a
	}
	w = 22524400
	goto f
}
func Fn4051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, y, z, A, k, B, C, D, d, f, E, F, G, H int32
	var I, J, K, c, g, L, N, O, P, l, Q, R, S, T, U, n int32
	var o, V, W, X, Y, Z, aa, p, h, i, q, ab, ac, ad, ae, af int32
	var r, s, ag, ah, ai, aj, ak, t, al, am, an, ao, ap, u, aq, ar int32
	var as, at, au, av, e, aw, v, ax, ay, az, aA, aB, w, aC, aD, aE int32
	var aF, aG, aH int32
	_, _ = S, az
	j = 0
	x = m.G0
	b = x - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 636
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 628
	if z == 8 {
		goto d
	}
	k = j
e:
	B = Fn9566(m, y, k, 8556841, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+636))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+856))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+140))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+632))
	W = *(*int32)(unsafe.Add(a, uint32(b)+628))
	X = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, o, V, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 640
	return
d:
	k = l0 + 16
	goto e
a:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn11878(m, 0, 8916315, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	n = g
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	base.MemoryCopy(m, b+68, i, int32(560))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+524)) = 0
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ab&1 == q {
		e = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == 0 {
		e = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+856))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn4099(m, ai, an, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	e = av
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto l
	}
	w = e
m:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	Fn11524(m, aD+524)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	base.MemoryCopy(m, aH, b+68, int32(560))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+856))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+140))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	w = aB
	goto m
}
func Fn4623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, d, f, n, r, s, t, u, Y, Z, v, aa, w, g, e, ab int32
	var x, ac, o, p, y, z, A, h, B, i, C, ad, D, E, F, G int32
	var ae, af, ag, j, ah, c, q, ai, H, I, aj, ak, al, am, an, J int32
	var ao, K, L, ap, N, O, aq, ar, as, P, b, at, Q, k, au, R int32
	var av, S, aw, ax, T, l, ay, U, az, V, aA, aB, W int32
	X = m.G0
	d = X - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) <= 2 {
		goto i
	}
	Fn9529(m, 0, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
e:
	if c != 0 {
		goto j
	}
	l = Fn27208(m, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	if l < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto c
i:
	if f != 0 {
		goto m
	}
	s = 0
n:
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	u = 0
	Fn8929(m, u, 8192, 8911708, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
	v = 0
	Fn11878(m, v, 8479709, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
f:
	Fn9537(m, 1, 8935392, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if g != e {
		goto p
	}
	D = w
q:
	E = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if E != 0 {
		goto r
	}
	G = 0
	Fn11878(m, G, 8916859, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
s:
	if r&255 != 8 {
		goto f
	}
	goto g
m:
	n = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f != 1 {
		goto s
	}
	if r&255 == 8 {
		goto g
	}
	s = n
	goto n
a:
	return
o:
	Z = *(*int32)(unsafe.Add(a, uint32(t-16)))
	c = s
	q = Z
	goto e
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ab&1 != 0 {
		goto t
	}
	A = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == e)
	if h == e {
		i = B
		goto d
	}
	if h != 0 {
		A = h
		goto u
	}
	i = B
d:
	C = i
v:
	if C == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	D = ad
	goto q
t:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = ac
	p = x - 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = base.B2i32(y == e)
	if y == e {
		i = z
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto x
	}
	i = z
	goto d
w:
	C = 0
	goto v
r:
	if f == 2 {
		goto y
	}
	F = 0
z:
	c = F
	q = E
	goto e
y:
	F = l0 - -64
	goto z
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ai - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 10 {
		goto C
	}
	N = c
	O = K
D:
	switch O&255 - 2 {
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
		P = 8710982
	}
T:
	b = P
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8678668, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
h:
	k = Fn27209(m, q, Q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if k == 0 {
		goto U
	}
	if k < 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= J {
		Q = J
		goto h
	}
	Fn11882(m, 8915465, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 16
	aj = Fn28006(m, I, d+12, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if al == I+am {
		Q = aj
		goto h
	}
	Fn11882(m, 8915465, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
R:
	P = 8705109
	goto T
F:
	b = 8780740
	goto b
E:
	b = 8800673
	goto b
M:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b = 8493992
	goto b
Q:
	b = 8896023
	goto b
P:
	b = 8891287
	goto b
J:
	b = 8414685
	goto b
O:
	b = 8839066
	goto b
N:
	b = 8839331
	goto b
L:
	b = 8869551
	goto b
I:
	b = 8758555
	goto b
H:
	b = 8494133
	goto b
G:
	b = 8459864
	goto b
K:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b = as + 16
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = ap
	goto D
U:
	R = 0
	Fn8929(m, R, 2, 8492028, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
V:
	S = Fn11718(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ax&64 != 0 {
		goto W
	}
	T = 262
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto c
W:
	T = 6
	goto X
k:
	U = 0
	Fn8929(m, U, 2, 8492028, U)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	V = Fn11718(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	aB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aB&64 != 0 {
		goto Y
	}
	W = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto c
Y:
	W = 6
	goto Z
}
func Fn4687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ak, b, C, al, D, am, an, k, ao, ap, aq, ar, E, F, G int32
	var H, l, as, at, au, I, av, aw, n, ax, ay, J, az, aA, o, K int32
	var aB, aC, aD, aE, p, q, r, s, t, u, aF, aG, aH, aI, aJ, L int32
	var N, aK, c, O, P, Q, R, v, aL, d, aM, aN, e, w, f, h int32
	var i, S, T, U, g, j, V, W, X, aO, Y, aP, x, y, Z, aQ int32
	var aa, ab, aR, z, ac int32
	var A, ad, ae, af, ag, ah, aS, aT, ai, aU, aj int64
	_ = aM
	B = 0
	ak = m.G0
	b = ak - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967293 {
		goto k
	}
	D = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 9 {
		goto l
	}
m:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	if F != 0 {
		goto n
	}
	G = 9
o:
	if F != 0 {
		goto p
	}
	H = 14
q:
	r = G
	s = D
	t = E
	u = H
d:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	aG = Fn9143(m, as, 2, b+12, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	aK = m.G0
	c = aK - 32
	m.G0 = c
	O = L | N
	if O != 0 {
		goto s
	}
	ac = 0
t:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto e
k:
	Fn9529(m, 3, 4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		r = 1
		s = B
		t = B
		u = 0
		goto d
	}
a:
	return
f:
	l = l0 - -64
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 4 {
		goto u
	}
	I = 2
	av = Fn9553(m, l, b+8, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		p = l
		q = I
		goto g
	}
v:
	n = l0 + 80
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ax == 4 {
		goto w
	}
	J = 3
	az = Fn9553(m, n, b+4, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		p = n
		q = J
		goto g
	}
x:
	if C == 3 {
		goto b
	}
	o = l0 + 96
	K = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aB == K {
		goto y
	}
	aD = Fn9553(m, o, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	p = o
	q = K
g:
	r = 9
	s = p
	t = q
	u = 0
	goto d
l:
	an = *(*int32)(unsafe.Add(a, _consts[29]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap == aq {
		goto f
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
n:
	G = E
	goto o
p:
	H = 0
	goto q
u:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	goto b
r:
	Fn9537(m, 1, 8484526, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	if O != 0 {
		goto z
	}
A:
	ad = 1
	ae = A + ad
	if uint64(ae) <= uint64(ad) {
		goto B
	}
	R = 16
	v = c + R
	aL = m.G0
	d = aL - R
	m.G0 = d
	if v != 0 {
		goto C
	}
D:
	m.G0 = d + 16
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ai = aS + aT*1000000
	if A <= ai {
		e = 0
		goto c
	}
	aU = base.I64_div_s(A-ai, int64(1000))
	e = base.I32_wrap_i64(aU)
c:
	w = c + 8
	f = 1
	h = w
	i = 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= S {
		goto F
	}
	if uint32(i) < uint32(f) {
		goto h
	}
G:
	aR = Fn12033(m, w, f, e)
	a = m.M
	z = aR
i:
	ac = z
	goto t
z:
	if L != 0 {
		goto H
	}
	P = 4098
I:
	if N != 0 {
		goto J
	}
	Q = 4097
K:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(Q)
	goto A
H:
	P = 4099
	goto I
J:
	Q = P
	goto K
B:
	if base.I32_wrap_i64(ae)-1 != 0 {
		e = -1
		goto c
	}
	e = 0
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aM = Fn27780(m, 0, 1000, d+8)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ag = 1000000000
	ah = base.I64_div_u_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(v))) = ah
	aN = base.I32_div_u_s(base.I32_wrap_i64(af-ah*ag), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(aN)
	goto D
h:
	h = h + 8
	i = i + 1
	goto E
j:
	if T == U {
		goto G
	}
	g = Fn28044(m, 8)
	a = m.M
	if g != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 48
	z = -1
	goto i
F:
	T = Fn12040(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) <= uint32(i) {
		goto j
	}
	if T != U {
		goto j
	}
	goto h
L:
	j = 0
	V = f
M:
	W = j + g
	aj = *(*int64)(unsafe.Add(a, uint32(w+j)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aj
	X = base.I32_wrap_i64(aj)
	if 0 <= X {
		goto N
	}
O:
	Y = V - 1
	if Y != 0 {
		j = j + 8
		V = Y
		goto M
	}
	aP = Fn12033(m, g, f, e)
	a = m.M
	x = g + 6
	y = c + 14
	Z = 1
P:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aQ)
	aa = 8
	ab = Z - 1
	if ab != 0 {
		x = x + aa
		y = y + aa
		Z = ab
		goto P
	}
	Fn28045(m, g)
	a = m.M
	z = aP
	goto i
N:
	aO = Fn12040(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	goto O
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, k, b, av, J, aw, K, ax, L, N, s, ay, az, O, aA, aB int32
	var P, aC, Q, l, R, aD, n, d, S, t, g, u, i, T, v, U int32
	var V, o, p, W, X, aE, Y, c, aF, aG, Z, aa, w, aH, aI, ab int32
	var ac, x, y, z, ad, ae, af, A, ag, B, ah, aJ, q, ai, aj, r int32
	var C, ak, al, aK, aL, am, an, e, f, aM, ao, aN, D, E, aO, ap int32
	var aq, aP, F, G, aQ, ar, h, aR, H, aS, aT, as, j, at, aU, aV int32
	var aW, aX, aY, I int32
	_, _ = aK, aR
	au = m.G0
	k = au - 16
	m.G0 = k
	b = Fn9467(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	J = 0
	Fn11260(m, b, 64, J, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 != 1 {
		goto h
	}
	if K&255 != 47 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ax != 0 {
		goto i
	}
e:
	aA = Fn9233(m, 22772732, b, 0, 8623239)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	I = aA
j:
	m.G0 = k + 16
	return I
b:
	return 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if P != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = aM & 4
	if ao == 0 {
		goto p
	}
	aq = 3
	if uint32(e) <= uint32(f) {
		j = aq
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = f
	G = aP + f<<4 + 8
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ != 0 {
		h = F
		goto f
	}
	ar = F + 1
	if e != ar {
		F = ar
		G = G + 16
		goto q
	}
	j = aq
d:
	at = j
r:
	if at != 3 {
		goto s
	}
	aX = Fn9233(m, 22772732, b, 0, 8623239)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	I = aX
	goto j
i:
	L = base.B2i32(K&255 == 47)
	N = l1 - L
	if uint32(N) < 5 {
		goto c
	}
	s = l0 + L
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	if ay^1634234414|(az^114) != 0 {
		goto c
	}
	if N == 5 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if O == 92 {
		goto e
	}
	if O != 47 {
		goto c
	}
	goto e
h:
	if l1 == 0 {
		goto c
	}
	goto i
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Q = l1 ^ -1
	l = aC + 20
	R = P * 24
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l-12))))
	if aD == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(d) <= uint32(l1) {
		goto u
	}
v:
	c = n + 16
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aF == 47 {
		goto w
	}
	x = 0
	if l1 == x {
		B = x
		goto k
	}
	y = c
	z = l0
	ad = l1
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ae == af {
		goto y
	}
	B = ae - af
k:
	if B != 0 {
		goto a
	}
	ah = l1 + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aJ != 47 {
		goto a
	}
	q = ah + 1
	ai = d + Q
	aj = Fn28008(m, q, 47, ai)
	a = m.M
	if aj == 0 {
		r = ai
		C = q
		goto l
	}
	r = aj + (l1 + (q + Q) ^ -1)
	C = q
l:
	if r == 0 {
		goto a
	}
	ak = r
	al = C
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	aK = Fn11300(m, b, al, ak, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
a:
	am = 24
	an = R - am
	if an != 0 {
		l = l + am
		R = an
		goto t
	}
	goto o
u:
	if d == 0 {
		goto a
	}
	if uint32(d) < uint32(l1) {
		goto a
	}
	if l1 == 0 {
		goto A
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if S == 0 {
		goto B
	}
	t = n + 17
	g = l0
	u = l1 - 1
	i = S
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != T {
		o = g
		p = i
		goto g
	}
	if T == 0 {
		o = g
		p = i
		goto g
	}
	if u == 0 {
		o = g
		p = i
		goto g
	}
	v = 1
	U = g + v
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if V != 0 {
		t = t + v
		g = U
		u = u - v
		i = V
		goto C
	}
	o = U
	p = 0
g:
	W = o
	X = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = X - aE
E:
	if Y == 0 {
		goto a
	}
	goto v
A:
	Y = 0
	goto E
B:
	W = l0
	X = 0
	goto D
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(aG == 47)
	aa = d - Z
	if uint32(aa) < 5 {
		goto m
	}
	w = c + Z
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if aH^1634234414|(aI^114) != 0 {
		goto m
	}
	if aa == 5 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if ab == 47 {
		goto a
	}
	if ab == 92 {
		goto a
	}
m:
	ac = Fn28008(m, c, 47, d)
	a = m.M
	if ac == 0 {
		ak = d
		al = c
		goto z
	}
	r = ac - c
	C = c
	goto l
y:
	A = 1
	ag = ad - A
	if ag != 0 {
		y = y + A
		z = z + A
		ad = ag
		goto x
	}
	B = x
	goto k
f:
	aR = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto F
	}
	H = 2
G:
	if ao != 0 {
		j = H
		goto d
	}
	if uint32(e) <= uint32(h) {
		j = H
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+h*24)+20))
	if aT != 0 {
		goto H
	}
	as = 2
I:
	j = as
	goto d
p:
	if uint32(e) <= uint32(f) {
		h = f
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = f
	E = aN + f*24 + 8
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 0 {
		h = D
		goto f
	}
	ap = D + 1
	if e != ap {
		D = ap
		E = E + 24
		goto J
	}
	at = 3
	goto r
F:
	H = 3
	goto G
H:
	as = 1
	goto I
s:
	Fn11346(m, b, 309, 3573, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = Fn9233(m, 22772732, b, 0, 8623239)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	I = aV
	goto j
}
func Fn4703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, j, s, t, u, v, w, x, y, z, A, B, g, k int32
	var C, D, e, E, l, F, G, H, n, f, I, J, K, o, L, p int32
	var N, O, P, Q, R, S, T, d, U, V, W, q, X, Y, r, Z int32
	var aa, h, ab, ac, ad, ae int32
	_, _ = R, ab
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	s = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if s != j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	if t|u&8 == 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -17
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	x = Fn9561(m, w, 9289264, c+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if z == 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= A {
		goto d
	}
	Fn9538(m, 5, 9212670, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
b:
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
i:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if v&8 != 0 {
		goto b
	}
	goto j
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if k == 0 {
		goto l
	}
m:
	e = Fn4704(m, g, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto n
	}
	n = 0
o:
	f = Fn9269(m, e+16, 8992232, 8, 0, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	if f == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p <= 0 {
		goto f
	}
	N = Fn9253(m, f, p, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 <= N {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn8929(m, 0, 2, 8701618, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9235(m, f, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if C == 47 {
		goto b
	}
	D = Fn28030(m, g+16, 9215678)
	a = m.M
	if D != 0 {
		goto b
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	G = Fn11511(m, l, 8435396, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = Fn9257(m, f, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		h = 2
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto h
	}
	Fn9443(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	h = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	ab = Fn9235(m, f, 3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto r
	}
	q = 262
s:
	h = q
	goto g
r:
	q = 6
	goto s
}
func Fn4949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aH, c, aI, b, u, aJ, v, T, U, aK, aL, aM, j, w, aN int32
	var V, W, aO, aP, x, y, z, A, aQ, aR, B, aS, aT, X, Y, aU int32
	var aV, aW, aX, aY, Z, f, C, D, E, g, F, G, H, I, J, K int32
	var L, N, aa, ab, ac, ad, aZ, k, ae, h, a0, af, l, ag, d, ah int32
	var ai, a1, aj, O, ak, al, n, am, an, a2, o, ao, ap, a3, aq, ar int32
	var a4, P, as, p, Q, i, a5, at, au, av, q, a6, aw, ax, e, ay int32
	var R, a7, az, r, aA, aB, S, aC, aD, a8, s, aE, aF, a9, aG, ba int32
	_ = aX
	t = 0
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(u) {
		goto i
	}
	if u == 0 {
		goto j
	}
	v = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 4 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	j = 0
e:
	if u != 2 {
		goto l
	}
	w = l0 - -64
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aN == 4 {
		goto m
	}
	W = 2
	aO = Fn9553(m, w, c+8, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto n
	}
	x = 0
	y = w
	z = W
	A = 9
f:
	Fn9530(m, A, z, 0, x, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	C = 4
	E = Z
	F = b + 24
	H = 1
	f = C
	D = E
	g = F
	G = H
o:
	I = 30
	J = 1812433253
	K = f + (int32(uint32(D)>>(uint(I)%32))^D)*J - 3
	*(*int32)(unsafe.Add(a, uint32(g-12))) = K
	L = f + (int32(uint32(K)>>(uint(I)%32))^K)*J - 2
	*(*int32)(unsafe.Add(a, uint32(g-8))) = L
	N = f + (int32(uint32(L)>>(uint(I)%32))^L)*J - 1
	*(*int32)(unsafe.Add(a, uint32(g-4))) = N
	if base.B2i32(f == 624) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 624
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ != 0 {
		goto q
	}
	k = ac
	ae = ad
r:
	h = b + k
	a0 = *(*int32)(unsafe.Add(a, uint32(h+1596)))
	af = h + 12
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a0 ^ int32(uint32(l&2147483646|ae&-2147483648)>>(uint(ag)%32)) ^ (0-l&ag)&-1727483681
	if k == 904 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+1600)))
	P = *(*int32)(unsafe.Add(a, uint32(h+16)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 ^ int32(uint32(P&2147483646|l&-2147483648)>>(uint(as)%32)) ^ (0-P&as)&-1727483681
	k = k + 8
	ae = P
	goto r
c:
	aU = Fn4941(m, c+12, 4, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[38]))
	aX = Fn9987(m, aW, 8934418, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
l:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if j == Y {
		goto b
	}
	goto c
g:
	if B != 0 {
		goto t
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if j == X {
		goto b
	}
	goto c
n:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aR
	goto g
i:
	Fn9529(m, 0, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		x = 0
		y = t
		z = t
		A = 1
		goto f
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto c
u:
	aL = Fn9553(m, v, c+12, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto v
	}
	j = 0
	goto e
k:
	U = 1
	if T != U {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = 1
	goto e
v:
	x = 1
	y = v
	z = U
	A = 9
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	B = V
	goto g
t:
	if B == 1 {
		goto w
	}
	Fn9538(m, 2, 9066564, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
w:
	Fn11872(m, 8192, 8913834, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	if j != 0 {
		goto c
	}
	goto b
p:
	aa = (int32(uint32(N)>>30) ^ N) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(g))) = f + aa
	ab = 4
	C = f + ab
	E = aa + (G + 3)
	F = g + 16
	H = G + ab
	f = C
	D = E
	g = F
	G = H
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto d
q:
	p = ac
	Q = ad
x:
	i = b + p
	a5 = *(*int32)(unsafe.Add(a, uint32(i+1596)))
	at = 0
	au = 1
	av = i + 12
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a5 ^ (at-Q&au)&-1727483681 ^ int32(uint32(q&2147483646|Q&-2147483648)>>(uint(au)%32))
	if base.B2i32(p == 904) == at {
		goto y
	}
	e = i - 896
	ay = -396
	R = q
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	az = 0
	r = 1
	aA = -1727483681
	aB = e + 912
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 2147483646
	aD = -2147483648
	*(*int32)(unsafe.Add(a, uint32(e+908))) = a7 ^ (az-R&r)&aA ^ int32(uint32(S&aC|R&aD)>>(uint(r)%32))
	a8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+916)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 ^ (az-S&r)&aA ^ int32(uint32(s&aC|S&aD)>>(uint(r)%32))
	aE = e + 8
	aF = ay + 2
	if aF != 0 {
		e = aE
		ay = aF
		R = s
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e+916))) = a9 ^ (0-s&aG)&-1727483681 ^ int32(uint32(ba&2147483646|s&-2147483648)>>(uint(aG)%32))
	goto h
s:
	d = h - 896
	ah = -396
	ai = l
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = d + 912
	O = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 2147483646
	al = -2147483648
	n = 1
	am = 0
	an = -1727483681
	*(*int32)(unsafe.Add(a, uint32(d+908))) = a1 ^ int32(uint32(O&ak|ai&al)>>(uint(n)%32)) ^ (am-O&n)&an
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = *(*int32)(unsafe.Add(a, uint32(d+916)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 ^ int32(uint32(o&ak|O&al)>>(uint(n)%32)) ^ (am-o&n)&an
	ao = d + 8
	ap = ah + 2
	if ap != 0 {
		d = ao
		ah = ap
		ai = o
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(d+916))) = a3 ^ int32(uint32(aq&2147483646|o&-2147483648)>>(uint(ar)%32)) ^ (0-aq&ar)&-1727483681
	goto h
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+1600)))
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 ^ (0-q&aw)&-1727483681 ^ int32(uint32(ax&2147483646|q&-2147483648)>>(uint(aw)%32))
	p = p + 8
	Q = ax
	goto x
}
func Fn5037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, s, Q, R, d int32
	var i, S, t, T, u, U, V, W, l, v, X, Y, Z, aa, g, ab int32
	var ac, w, x, n, e, o, h, y, p, z, A, j, k, B, C, ad int32
	var ae, af, q, ag, ah, ai, aj, ak, f, al, am, D, an, r, ao, E int32
	var ap int32
	_, _ = J, aj
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if P&2 != 0 {
		goto j
	}
	Fn5445(m, c, 0, 9029223, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if S&2 != 0 {
		goto k
	}
	X = Fn5451(m, b, i, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto d
	}
	Fn9443(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	s = 0
	Fn8929(m, s, 1, 9290095, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = Fn5463(m, b, c+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 6 {
		goto m
	}
	Fn9443(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if ah == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = Fn9987(m, ai, 9289914, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al != 10 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = W
	v = V
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(T-u) {
		l = u
		v = t
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+v, i, d)
	goto t
m:
	w = 9029222
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto u
	}
	n = g + 1
	e = w
	o = 5
	h = x
v:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != y {
		j = e
		k = h
		goto c
	}
	if y == 0 {
		j = e
		k = h
		goto c
	}
	if o == 0 {
		j = e
		k = h
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		h = A
		goto v
	}
	j = z
	k = 0
c:
	B = j
	C = k
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if C-ad != 0 {
		goto e
	}
	Fn5551(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
u:
	B = w
	C = 0
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	goto b
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, g, aB, aC, aD, c, d, aE, aF, N, v, w, l, aG int32
	var O, i, P, e, aH, Q, R, n, S, x, y, aI, aJ, T, o, U int32
	var aK, z, V, W, X, Y, A, aL, Z, aM, aa, p, ab, B, C, aN int32
	var aO, ac, q, ad, aP, D, ae, af, ag, ah, E, aQ, ai, aR, aj, ak int32
	var F, al, G, H, aS, am, r, an, ao, I, aT, aU, J, ap, aq, K int32
	var aV, ar, aW, f, aX, aY, as, aZ, at, a0, au, L, a1, a2, av, a3 int32
	var a4, aw, ax, a5, a6, a7, a8, a9, ba, bb, bc, bd, ay, j, be, bf int32
	var bg, s, bh, h, bi, bj, k, bk, az, bl, bm, t int32
	aA = m.G0
	b = aA - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	c = u + aD
	d = Fn9490(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	v = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if v != 0 {
		goto f
	}
g:
	if u != 0 {
		goto h
	}
i:
	w = 0
	if c <= w {
		i = w
		goto e
	}
	l = w
j:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	if aG == 123 {
		i = l
		goto e
	}
	O = l + 1
	if c != O {
		l = O
		goto j
	}
k:
	if c <= 0 {
		goto l
	}
	R = 0
	if c != 1 {
		goto m
	}
	Y = d
	A = R
n:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = 8
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(A&65280)>>(uint(Z)%32)))<<1)+uint32(_consts[40]))))
	f = aM ^ A<<(uint(Z)%32)
b:
	aX = Fn11418(m, 8740230, 27)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	av = 0
	a3 = Fn5476(m, av, av, b+44, 9029883, 8580701, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = 1
	ax = a3
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aw)
	Fn9443(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a7 = Fn5932(m, g, base.I32_extend16_s(f&16383), a6, ax)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= a7 {
		goto q
	}
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = -1
d:
	m.G0 = b + 48
	return t
a:
	return 0
f:
	base.MemoryCopy(m, d, N+16, v)
	goto g
h:
	base.MemoryCopy(m, d+v, l1+16, u)
	goto i
s:
	if e <= 0 {
		goto t
	}
	aj = d + i
	ak = 0
	if e != 1 {
		goto u
	}
	aq = aj
	K = ak
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	ar = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((aV^int32(uint32(K&65280)>>(uint(ar)%32)))<<1)+uint32(_consts[40]))))
	f = aW ^ K<<(uint(ar)%32)
	goto b
c:
	if c <= 0 {
		goto w
	}
	aa = 0
	if c != 1 {
		goto x
	}
	ah = d
	E = aa
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = 8
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((aQ^int32(uint32(E&65280)>>(uint(ai)%32)))<<1)+uint32(_consts[40]))))
	f = aR ^ E<<(uint(ai)%32)
	goto b
z:
	if i^-1+c == e {
		goto c
	}
	if e != 0 {
		goto s
	}
	goto c
e:
	if c == i {
		goto k
	}
	P = i + 1
	if c <= P {
		goto c
	}
	e = 0
A:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+P)))))
	if aH == 125 {
		goto z
	}
	Q = e + 1
	if i^-1+c != Q {
		e = Q
		goto A
	}
	goto c
l:
	f = 0
	goto b
m:
	n = d
	S = c & 2147483646
	x = R
B:
	y = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = 65280
	o = 8
	U = int32(*(*uint16)(unsafe.Add(a, uint32((aJ^int32(uint32(x&T)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[40]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32((U^x<<(uint(o)%32))&T)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[40]))))
	z = aK ^ U<<(uint(o)%32)
	V = 2
	W = n + V
	X = S - V
	if X != 0 {
		n = W
		S = X
		x = z
		goto B
	}
	if c&1 == 0 {
		f = z
		goto b
	}
	Y = W
	A = z
	goto n
w:
	f = 0
	goto b
x:
	p = d
	ab = c & 2147483646
	B = aa
C:
	C = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p+C))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ac = 65280
	q = 8
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((aO^int32(uint32(B&ac)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[40]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32((ad^B<<(uint(q)%32))&ac)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[40]))))
	D = aP ^ ad<<(uint(q)%32)
	ae = 2
	af = p + ae
	ag = ab - ae
	if ag != 0 {
		p = af
		ab = ag
		B = D
		goto C
	}
	if c&1 == 0 {
		f = D
		goto b
	}
	ah = af
	E = D
	goto y
t:
	f = 0
	goto b
u:
	F = aj
	al = e & 2147483646
	G = ak
D:
	H = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F+H))))
	am = 65280
	r = 8
	an = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(G&am)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[40]))))
	ao = 2
	I = F + ao
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((an^G<<(uint(r)%32))&am)>>(uint(r)%32))^aT)<<(uint(H)%32))+uint32(_consts[40]))))
	J = aU ^ an<<(uint(r)%32)
	ap = al - ao
	if ap != 0 {
		F = I
		al = ap
		G = J
		goto D
	}
	if e&1 == 0 {
		f = J
		goto b
	}
	aq = I
	K = J
	goto v
o:
	as = Fn11418(m, 8820396, 22)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if as <= 0 {
		goto E
	}
	au = as
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9015224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	L = 0
	a1 = Fn5476(m, L, L, b+44, 9014823, 8877361, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aw = L
	ax = a1
	goto p
E:
	at = 0
	Fn8929(m, at, 8, 8553912, at)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	au = 1440
	goto F
G:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ay = -1
	j = Fn5911(m, g, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if j == 0 {
		t = ay
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if bf != 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if s == 0 {
		goto I
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+96))
	if bj != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+36))) = h
		*(*int32)(unsafe.Add(a, uint32(b+40))) = s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	k = Fn9490(m, h&-8+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	az = k + 16
	if h != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(h+az))) = uint8(bl)
L:
	Fn5910(m, j, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	t = 0
	goto d
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if a9 == 0 {
		goto G
	}
	goto r
H:
	Fn5910(m, j, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = ay
	goto d
I:
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	goto L
J:
	base.MemoryCopy(m, az, s, h)
	goto K
}
func Fn6228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, e, q, F, G, r, H, s, I, J, K, L int32
	var t, c, N, O, P, Q, j, k, f, u, R, S, T, l, v, U int32
	var g, V, W, w, X, Y, Z, aa, ab, ac, ad, x, d, ae, af, ag int32
	var ah, n, o, h, y, ai, aj, ak, p, z, al, i, am, an, A, ao int32
	var ap, aq, ar, as int32
	_, _, _, _ = P, aa, ag, ar
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if q != 0 {
		goto g
	}
h:
	r = 0
	Fn11878(m, r, 8491231, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	if F == G {
		goto b
	}
	goto h
i:
	J = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(L)+36))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if c != 0 {
		goto j
	}
	x = t
k:
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if d == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	ag = Fn9574(m, b, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(n-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(n-16))) = d
	*(*int32)(unsafe.Add(a, uint32(n-12))) = ae
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = h
	y = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ai&64 == 0 {
		goto l
	}
	p = o
	z = y
m:
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = z
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	A = 262
o:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+352))
	ar = Fn11293(m, ao, aq, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if I != 0 {
		goto i
	}
	goto f
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, _consts[43]))
	P = Fn9574(m, b, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(j-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(j-16))) = c
	*(*int32)(unsafe.Add(a, uint32(j-12))) = N
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = f
	u = 6
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if R&64 == 0 {
		goto p
	}
	l = k
	v = u
q:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = v
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = w
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+348))
	aa = Fn11293(m, X, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	x = ad
	goto k
p:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	v = 262
	goto q
r:
	w = u
	goto s
l:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ak
	z = 262
	goto m
n:
	A = y
	goto o
}
func Fn6435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, av, b, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, t int32
	var aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR, k, aS, u, aT, aU int32
	var H, aV, g, I, aW, aX, v, w, aY, J, x, K, l, n, aZ, L int32
	var a0, a1, N, y, O, z, A, P, a2, a3, B, e, a4, a5, f, a6 int32
	var Q, C, a7, R, o, D, a8, S, a9, ba, T, p, U, bb, h, i int32
	var V, bc, E, W, X, bd, Y, be, Z, aa, ab, q, ac, r, ad, ae int32
	var af, ag, ah, ai, c, d, aj, ak, al, am, an, ao, ap, aq, j, bf int32
	var bg, bh, ar, bi, bj, as, s, bk, at, au, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	_, _, _, _, _, _ = aG, aI, aK, aM, aO, aW
	F = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	az = Fn9565(m, ay, 8994805, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aE < 0 {
		goto k
	}
	aG = 25697564
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	aI = 25697552
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	aK = 25697568
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	aM = 25697572
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	aO = 25697560
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = Fn12385(m, aP, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aH
	*(*int32)(unsafe.Add(a, _consts[2])) = aJ
	*(*int32)(unsafe.Add(a, _consts[3])) = aL
	*(*int32)(unsafe.Add(a, _consts[4])) = aN
	*(*int32)(unsafe.Add(a, _consts[5])) = G
	if G == 0 {
		goto l
	}
m:
	if k == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto o
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 2 {
		goto p
	}
q:
	B = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn9490(m, (a4-int32(uint32(a5^-1)>>30)&1)<<4+120)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = 72
	base.MemoryFill(m, f, int32(0), Q)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = B
	C = f + Q
	Fn11602(m, C, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = R
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == R {
		goto c
	}
	D = f + 104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a8&2 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if S == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+S)))
	T = ba
r:
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = p + o<<4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bb != 1 {
		goto s
	}
	ab = o & 3
	if ab != 0 {
		goto t
	}
	ah = D
	ai = p
u:
	if uint32((o-1)&268435455) < 3 {
		goto c
	}
	c = ah
	d = ai
v:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bp
	aj = 24
	bq = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bq
	ak = 16
	br = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = br
	al = 40
	bs = *(*int64)(unsafe.Add(a, uint32(d+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bs
	am = 32
	bt = *(*int64)(unsafe.Add(a, uint32(d+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bt
	an = 48
	bu = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bu
	ao = 56
	bv = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bv
	ap = -64
	aq = d - ap
	if aq != U {
		c = c - ap
		d = aq
		goto v
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bf != 0 {
		goto w
	}
	ar = 0
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bi
	Fn399(m, f, k)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto g
	}
	s = as
y:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bk == 1 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if at != 0 {
		s = at
		goto y
	}
g:
	au = 0
A:
	Fn397(m, f, au, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 48
	return
a:
	return
j:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
k:
	Fn9538(m, 4, 8751287, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	B = 0
	goto e
p:
	H = u + 44
	aV = *(*int32)(unsafe.Add(a, _consts[44]))
	g = *(*int32)(unsafe.Add(a, uint32(aV)+304))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		goto B
	}
	v = I
C:
	w = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w+(aY|v)<<2)))
	if J == -1 {
		goto D
	}
	x = J + w
	K = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if K == g {
		z = x
		goto h
	}
	l = x
	n = K
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aZ != v {
		goto d
	}
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != a0 {
		goto d
	}
	a1 = Fn28009(m, n+16, g+16, L)
	a = m.M
	if a1 == 0 {
		z = l
		goto h
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == -1 {
		goto F
	}
	y = N + w
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O != g {
		l = y
		n = O
		goto E
	}
	z = y
h:
	A = z
i:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a3 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a2 != a3 {
		B = P
		goto e
	}
	goto q
B:
	aW = Fn11774(m, g)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = aX
	goto C
D:
	A = 0
	goto i
F:
	A = 0
	goto i
f:
	T = e + 32
	goto r
s:
	h = D
	i = p
G:
	V = 4
	bc = *(*int32)(unsafe.Add(a, uint32(i+V)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(i+W)))
	*(*int32)(unsafe.Add(a, uint32(h+W))) = X
	*(*int32)(unsafe.Add(a, uint32(h+V))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if X&65280 != 0 {
		goto H
	}
I:
	Y = 12
	be = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = be
	Z = 16
	aa = i + Z
	if aa != U {
		h = h + Z
		i = aa
		goto G
	}
	goto c
H:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
	goto I
t:
	q = D
	ac = ab
	r = p
J:
	bm = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bn
	ad = 16
	ae = q + ad
	af = r + ad
	ag = ac - 1
	if ag != 0 {
		q = ae
		ac = ag
		r = af
		goto J
	}
	ah = ae
	ai = af
	goto u
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bg&64 == 0 {
		goto K
	}
L:
	ar = j
	goto x
K:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + 1
	goto L
z:
	au = s
	goto A
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, F, G, q, r, s, H, d, I, J, K, L, N, t, O, P int32
	var b, h, j, k, u, v, i, Q, w, R, S, T, x, U, V, e int32
	var y, z, W, X, Y, A, l, f, g, n, Z, B, aa, C, ab, D int32
	var c, o, E, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au int64
	p = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		o = -1
		goto b
	}
	r = 1
	s = int32(uint32(q-r) >> (uint(r) % 32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H | 2
	if l1 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = O + P*t
	if s == 0 {
		goto g
	}
	h = p
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	v = h << (uint(u) % 32)
	i = v | u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != Q {
		goto i
	}
	e = i
	y = j
	z = k
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, b, z+e*y, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = A + l*e
	g = A + l*h
	if l == 32 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
m:
	if uint32(e) < uint32(s) {
		h = e
		goto h
	}
	n = e
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = Z & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa != 0 {
		goto n
	}
o:
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = ab + D*n
	if c == b {
		o = C
		goto b
	}
	if D == 32 {
		goto p
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	o = C
b:
	E = o
q:
	ac = m.G0
	m.G0 = ac + 32
	return E
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 32 {
		ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = ai
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	goto c
a:
	return 0
g:
	n = 0
	goto d
i:
	w = v + 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, k+j*w, k+i*j, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto r
	}
	x = i
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = x
	y = V
	z = U
	goto j
r:
	x = w
	goto s
k:
	n = h
	goto d
l:
	aj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B | 1
	goto o
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	E = 0
	goto q
}
func Fn7034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, G, H, b, I, p, J, e, K, c, q, L, N, O, d int32
	var P, i, Q, R, S, T, U, r, V, W, f, X, j, Y, s, Z int32
	var k, t, aa, u, ab, ac, ad, ae, v, af, w, g, ag, x, ah, y int32
	var l, ai, aj, ak, al, am, z, an, ao, h, ap, n, aq, A, ar, o int32
	var B, as, C, at, au, av, aw, D, ax int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if I == -1 {
		goto i
	}
	e = b - 120
	Fn6976(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = b - 96
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.T0[N].(func(*base.Module, int32))(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = b - 56
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	Fn6976(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+64))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f = m.T0[W].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = s
	*(*int32)(unsafe.Add(a, uint32(b-84))) = Y
	*(*int32)(unsafe.Add(a, uint32(b-88))) = j
	if s&65280 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
e:
	k = b - 72
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+64))
	u = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if u != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	v = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = v
c:
	ax = m.G0
	m.G0 = ax + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9528(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto c
	}
a:
	return
i:
	p = 0
	Fn11878(m, p, 8923822, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
b:
	goto c
d:
	Fn6976(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == w {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+64))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if x != 0 {
		goto l
	}
	l = g
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	Fn6976(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(z)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	h = m.T0[ao].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = A
	*(*int32)(unsafe.Add(a, uint32(b-84))) = aq
	*(*int32)(unsafe.Add(a, uint32(b-88))) = n
	if A&65280 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
f:
	o = b - 72
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+64))
	C = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if C != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	D = 4
o:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = D
	goto b
j:
	m.T0[u].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if ac == 0 {
		goto b
	}
	Fn11805(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 0
	goto k
l:
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto b
	}
	l = y
	goto m
n:
	m.T0[C].(func(*base.Module, int32, int32))(m, B, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	if au == 0 {
		goto b
	}
	Fn11805(m, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	goto o
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aq, d, G, H, ar, c, I, f, J, as, at, q, r, au, K int32
	var s, L, j, k, av, N, aw, ax, O, t, P, u, g, Q, R, S int32
	var v, T, ay, l, az, U, aA, aB, aC, aD, aE, n, aF, w, x, aG int32
	var V, y, z, A, W, X, Y, B, Z, C, aa, h, aH, aI, D, aJ int32
	var aK, ab, i, aL, aM, aN, aO, aP, aQ, aR, ac, aS, aT, aU, ad, ae int32
	var af, aV, E, ag, aW, aX, o, ah, aY, aZ, a0, ai, F, a1, aj, a2 int32
	var ak, al, a3, am, an, a4, a5, a6, ao, b, a7, a8, ap, e int32
	_, _, _ = as, aD, aO
	p = 0
	aq = m.G0
	d = aq - 48
	m.G0 = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 10 {
		goto k
	}
	c = l2
	I = G
l:
	switch I&255 - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak == 10 {
		goto o
	}
	am = c
	an = ak
p:
	switch an&255 - 2 {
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
		ao = 8710982
	}
F:
	b = ao
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn8929(m, 0, 2, 8680036, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a8 != 0 {
		goto G
	}
	ap = 0
H:
	e = ap
b:
	m.G0 = d + 48
	return e
n:
	aS = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(d) <= uint32(aS) {
		goto I
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ag != 0 {
		goto L
	}
M:
	F = 0
N:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a1 == 0 {
		e = F
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a2 & -33
	e = F
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J == 0 {
		goto O
	}
	q = J
P:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r+(au|q)<<2)))
	if K == -1 {
		goto Q
	}
	s = K + r
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L == f {
		u = s
		goto f
	}
	j = s
	k = L
R:
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if av != q {
		goto d
	}
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N != aw {
		goto d
	}
	ax = Fn28009(m, k+16, f+16, N)
	a = m.M
	if ax == 0 {
		u = j
		goto f
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto S
	}
	t = O + r
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if P != f {
		j = t
		k = P
		goto R
	}
	u = t
f:
	g = u
g:
	if g == 0 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 12 {
		goto T
	}
	v = g
	T = Q
U:
	if T == 10 {
		goto V
	}
	l = v
W:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if az != 0 {
		goto X
	}
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = Fn11293(m, aB, aC, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	e = p
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	c = H + 8
	I = ar
	goto l
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	w = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	if n != w {
		goto Z
	}
aa:
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	if aa == 0 {
		goto e
	}
	h = aa
ab:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aH == 8 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != 0 {
		goto ad
	}
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ab != 0 {
		h = ab
		goto ab
	}
e:
	i = 0
af:
	if i == 0 {
		e = p
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = Fn11293(m, aM, aN, d+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	e = p
	goto b
O:
	as = Fn11774(m, f)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = at
	goto P
Q:
	g = 0
	goto g
S:
	g = 0
	goto g
T:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if S == 0 {
		goto h
	}
	v = R
	T = S
	goto U
V:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	l = ay + 8
	goto W
X:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
	goto Y
c:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	Fn8929(m, 0, 2, 9033898, d+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	if aR != 0 {
		goto ag
	}
	ac = 0
ah:
	e = ac
	goto b
Z:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != aG {
		goto i
	}
	V = 16
	y = 0
	if x == y {
		C = y
		goto j
	}
	z = n + V
	A = w + V
	W = x
ai:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if X == Y {
		goto aj
	}
	C = X - Y
j:
	if C != 0 {
		goto i
	}
	goto aa
aj:
	B = 1
	Z = W - B
	if Z != 0 {
		z = z + B
		A = A + B
		W = Z
		goto ai
	}
	C = y
	goto j
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = aI
	goto af
ad:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aJ != 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aK != 0 {
		goto e
	}
	goto ae
ag:
	ac = -1
	goto ah
I:
	Fn10096(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	e = -1
	goto b
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ae | 32
		goto K
	}
	af = 0
	Fn11878(m, af, 8907198, af)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	e = -1
	goto b
L:
	aW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+16))
	o = aX
	ah = ag
ak:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aY != 0 {
		goto al
	}
am:
	ai = ah - 1
	if ai != 0 {
		o = o + (aW<<1&8 ^ 24)
		ah = ai
		goto ak
	}
	goto M
al:
	aZ = Fn7190(m, l0, l1, o, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ == -1 {
		F = -1
		goto N
	}
	goto am
D:
	ao = 8705109
	goto F
r:
	b = 8780740
	goto a
q:
	b = 8800673
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b = 8493992
	goto a
C:
	b = 8896023
	goto a
B:
	b = 8891287
	goto a
v:
	b = 8414685
	goto a
A:
	b = 8839066
	goto a
z:
	b = 8839331
	goto a
x:
	b = 8869551
	goto a
u:
	b = 8758555
	goto a
t:
	b = 8494133
	goto a
s:
	b = 8459864
	goto a
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b = a6 + 16
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	an = a3
	goto p
G:
	ap = -1
	goto H
}
func Fn7215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, a0, b, ab, a1, ac, a2, ad, a3, ae, af, ag, ah, a4, a5, a6 int32
	var z, ai, a7, a8, i, aj, ak, al, a9, am, j, k, o, an, ba, bb int32
	var bc, ao, bd, ap, be, aq, ar, p, bf, bg, as, A, l, bh, bi, bj int32
	var bk, bl, d, c, B, q, bm, C, D, g, at, E, au, F, av, G int32
	var aw, ax, ay, H, bn, az, I, aA, aB, r, bo, e, s, aC, bp, bq int32
	var br, aD, bs, aE, bt, aF, aG, t, bu, bv, aH, J, K, aI, bw, bx int32
	var L, N, by, aJ, O, aK, u, v, bz, aL, bA, bB, aM, P, aN, Q int32
	var R, w, aO, n, S, x, bC, T, U, h, aP, V, aQ, W, aR, X int32
	var aS, aT, aU, Y, bD, aV, Z, aW, aX, y, bE, f, bF, bG, bH, bI int32
	var bJ, bK, aY, bL, aZ int32
	_, _, _, _ = bj, bw, bG, bI
	aa = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	ab = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != ab {
		goto q
	}
	ad = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 7 {
		goto r
	}
	ae = 1
	af = ad
	ag = 9
	ah = 6
s:
	Fn9530(m, ag, ae, 0, ah, af)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	m.G0 = b + 32
	return
r:
	a5 = Fn11261(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ai == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i = a8
	aj = ai
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch ak {
	case 0:
		goto b
	default:
		am = ak
		j = i
	case 10:
		goto u
	}
v:
	switch am&255 - 4 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	aY = 0
	Fn8929(m, aY, 2, 8920331, aY)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	aZ = aj - 1
	if aZ != 0 {
		i = i + (a7<<1&8 ^ 24)
		aj = aZ
		goto t
	}
	goto j
q:
	ac = 1
	Fn9529(m, ac, ac)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		ae = aa
		af = aa
		ag = ab
		ah = 0
		goto s
	}
a:
	return
u:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = a9
	j = al + 8
	goto v
x:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < B {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B <= 47 {
		goto y
	}
z:
	C = c + 16
	D = b + 8
	g = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = base.B2i32(at == 45)
	au = C + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(F == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		e = g
		goto c
	}
	av = q - E
	if 10 < av {
		e = g
		goto c
	}
	if base.B2i32(av == 10)&base.B2i32(51 <= F) != 0 {
		e = g
		goto c
	}
	G = F - 48
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	if at == 45 {
		goto A
	}
	aw = 1
B:
	if q != aw {
		goto C
	}
	r = G
D:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bo == 45 {
		goto E
	}
	if r < 0 {
		e = g
		goto c
	}
F:
	e = 1
c:
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bp&4 != 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+(bt|s)<<2)))
	if aF == -1 {
		J = aC
		goto g
	}
	aG = aF
H:
	t = aG + aE
	bu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bu != s {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bv != 0 {
		goto k
	}
	K = t
l:
	w = K
I:
	if w == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bK + 1
	goto b
w:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	an = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ba&4 != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(be|o)<<2)))
	if aq == -1 {
		A = an
		goto h
	}
	ar = aq
L:
	p = ar + ap
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf != o {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bg != 0 {
		goto m
	}
	l = p
n:
	if l == 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
	goto b
h:
	l = A
	goto n
K:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(o) < uint32(bb) {
		goto N
	}
O:
	l = 0
	goto n
N:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = bc + o<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bd != 0 {
		A = ao
		goto h
	}
	goto O
P:
	A = an
	goto h
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if as != -1 {
		ar = as
		goto L
	}
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = Fn11307(m, bh, bi, b+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI == 0 {
		goto Q
	}
	L = aI
R:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(N+(by|L)<<2)))
	if aJ == -1 {
		goto S
	}
	O = aJ + N
	aK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aK == c {
		Q = O
		goto o
	}
	u = O
	v = aK
T:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bz != L {
		goto i
	}
	if v == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL != bA {
		goto i
	}
	bB = Fn28009(m, v+16, c+16, aL)
	a = m.M
	if bB == 0 {
		Q = u
		goto o
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aM == -1 {
		goto U
	}
	P = aM + N
	aN = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aN != c {
		u = P
		v = aN
		goto T
	}
	Q = P
o:
	R = Q
p:
	w = R
	goto I
y:
	if B != 45 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((bm-58)&255) < 246 {
		goto e
	}
	goto z
A:
	aw = 2
	goto B
C:
	ax = E ^ -1 + q
	ay = G
	H = au + 1
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	az = (bn - 48) & 255
	if 9 < uint32(az) {
		e = g
		goto c
	}
	I = ay*10 + az
	*(*int32)(unsafe.Add(a, uint32(D))) = I
	aA = 1
	aB = ax - aA
	if aB != 0 {
		ax = aB
		ay = I
		H = H + aA
		goto V
	}
	r = I
	goto D
E:
	if r-1 < 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - r
	goto F
g:
	K = J
	goto l
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(s) < uint32(bq) {
		goto W
	}
X:
	K = 0
	goto l
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = br + s<<4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bs != 0 {
		J = aD
		goto g
	}
	goto X
Y:
	J = aC
	goto g
k:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aH != -1 {
		aG = aH
		goto H
	}
	goto Y
Q:
	bw = Fn11774(m, c)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = bx
	goto R
S:
	R = 0
	goto p
U:
	R = 0
	goto p
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(n)+16)))
	if 57 < S {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S <= 47 {
		goto Z
	}
aa:
	T = n + 16
	U = b + 28
	h = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.B2i32(aP == 45)
	aQ = T + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		f = h
		goto d
	}
	aR = x - V
	if 10 < aR {
		f = h
		goto d
	}
	if base.B2i32(aR == 10)&base.B2i32(51 <= W) != 0 {
		f = h
		goto d
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if aP == 45 {
		goto ab
	}
	aS = 1
ac:
	if x != aS {
		goto ad
	}
	y = X
ae:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bE == 45 {
		goto af
	}
	if y < 0 {
		f = h
		goto d
	}
ag:
	f = 1
d:
	if f == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = Fn11307(m, aO, bF, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
f:
	bI = Fn11292(m, aO, n, b+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
Z:
	if S != 45 {
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if uint32((bC-58)&255) < 246 {
		goto f
	}
	goto aa
ab:
	aS = 2
	goto ac
ad:
	aT = V ^ -1 + x
	aU = X
	Y = aQ + 1
ah:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aV = (bD - 48) & 255
	if 9 < uint32(aV) {
		f = h
		goto d
	}
	Z = aU*10 + aV
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	aW = 1
	aX = aT - aW
	if aX != 0 {
		aT = aX
		aU = Z
		Y = Y + aW
		goto ah
	}
	y = Z
	goto ae
af:
	if y-1 < 0 {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - y
	goto ag
}
func Fn7265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, k, y, d, z, l, A, B, n, C, D, g, o, p, E int32
	var F, h, G, q, H, e, I, r, J, K, f, s, t, L, N, O int32
	var P, Q, R, S, c, u, T, U, i, j, V, v, W, w int32
	var X, Y, Z int64
	_ = P
	x = m.G0
	b = x - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if k&-2 != 2 {
		goto e
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 7 {
		goto f
	}
	n = l0 - -64
	C = Fn9633(m, n, b+32, b+12, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	Fn9628(m, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 80
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = K
	s = r
i:
	t = f + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	P = Fn10037(m, b+32, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch S {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
c:
	w = s - 1
	if w != 0 {
		f = f + (J<<1&8 ^ 24)
		s = w
		goto i
	}
b:
	m.G0 = b + 112
	return
e:
	Fn9529(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
f:
	Fn9530(m, 9, 1, 0, 6, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		goto l
	}
	o = 9
m:
	if g != 0 {
		goto n
	}
	p = 12
o:
	Fn9530(m, o, 2, g, p, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	o = 2
	goto m
n:
	p = 0
	goto o
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if q&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if v&65280 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto c
p:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	Fn9486(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, s, az, y, aA, aB, aC, U, aD, V, W, aE, aF, t, u int32
	var v, aG, z, aH, aI, aJ, X, aK, Y, aL, aM, A, o, Z, j, p int32
	var h, c, aN, aO, w, B, aa, ab, ac, aP, ad, aQ, C, q, aR, D int32
	var E, F, ae, af, ag, G, ah, H, ai, I, aS, d, aj, e, J, f int32
	var ak, al, am, k, K, x, aT, l, an, aU, aV, ao, aW, ap, L, N int32
	var O, P, aq, aX, Q, ar, R, i, r, aY, aZ, as, at, a0, a1, au int32
	var n, g, av, S, aw, ax, a2, T, a3 int32
	ay = m.G0
	b = ay - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if az == 6 {
		t = l1
		u = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if y&65280 != 0 {
		goto i
	}
	U = y
j:
	if U&255 == 6 {
		goto k
	}
	V = b + 16
	W = Fn9559(m, V, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if W != 0 {
		t = V
		u = W
		goto d
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aw = b + 16
	ax = l2
l:
	Fn11805(m, aw)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	T = ax
m:
	if T == b {
		goto n
	}
f:
	m.G0 = b + 32
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aG == 6 {
		A = l2
		o = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if z&65280 != 0 {
		goto o
	}
	X = z
p:
	if X&255 == 6 {
		goto q
	}
	Y = Fn9559(m, b, 2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Y != 0 {
		A = b
		o = Y
		goto e
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	S = b
r:
	if t != b+16 {
		T = S
		goto m
	}
	aw = t
	ax = S
	goto l
i:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = aC
	goto j
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = b + 16
	u = aD
	goto d
b:
	return
e:
	Z = 16
	j = o + Z
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = u + Z
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch c {
	case 0:
		g = h
		goto a
	case 1:
		goto s
	default:
	}
	w = 0
	if uint32(p) < uint32(c) {
		g = w
		goto a
	}
	B = h + p
	if base.B2i32(1023 < uint32(p))&base.B2i32(9 <= uint32(c)) == 0 {
		goto t
	}
	I = 0
	aS = m.G0
	d = aS - 1024
	m.G0 = d
	aj = c - 1
	if uint32(B-h) <= uint32(aj) {
		goto u
	}
	e = c + 1
	J = -1024
v:
	f = d + J
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	ak = J + 32
	if ak != 0 {
		J = ak
		goto v
	}
	al = 3
	am = c & al
	if uint32(al) <= uint32(aj) {
		goto w
	}
	N = I
x:
	O = c - N
	P = j + N
	aq = am
y:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<2))) = O
	Q = 1
	ar = aq - Q
	if ar != 0 {
		O = O - Q
		P = P + Q
		aq = ar
		goto y
	}
z:
	R = B - c
	if uint32(R) < uint32(h) {
		goto A
	}
	i = h
B:
	r = 0
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	if aY != aZ {
		goto D
	}
	as = r + 1
	if c != as {
		r = as
		goto C
	}
	n = i
c:
	m.G0 = d + 1024
	g = n
a:
	if g != 0 {
		goto E
	}
	av = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	S = A
	goto r
o:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	X = aJ
	goto p
q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	A = b
	o = aK
	goto e
s:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aO = Fn28008(m, h, aN, p)
	a = m.M
	g = aO
	goto a
t:
	if p-c < 0 {
		g = w
		goto a
	}
	aa = c - 2
	ab = B - c
	ac = 1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	ad = c - ac
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+ad))))
	C = h
G:
	q = Fn28008(m, C, aP, ab+ac-C)
	a = m.M
	if q == 0 {
		g = w
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+ad))))
	if aQ != aR {
		goto g
	}
	D = 0
	if aa == D {
		H = D
		goto h
	}
	E = o + 17
	F = q + 1
	ae = aa
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if af == ag {
		goto I
	}
	H = af - ag
h:
	if H != 0 {
		goto g
	}
	g = q
	goto a
J:
	g = w
	goto a
g:
	ai = q + 1
	if uint32(ai) <= uint32(ab) {
		C = ai
		goto G
	}
	goto J
I:
	G = 1
	ah = ae - G
	if ah != 0 {
		E = E + G
		F = F + G
		ae = ah
		goto H
	}
	H = D
	goto h
u:
	n = I
	goto c
w:
	k = c
	K = I
K:
	x = j + K
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(d+aT<<(uint(l)%32)))) = k
	an = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x+an))))
	*(*int32)(unsafe.Add(a, uint32(d+aU<<(uint(l)%32)))) = k - an
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+l))))
	*(*int32)(unsafe.Add(a, uint32(d+aV<<(uint(l)%32)))) = k - l
	ao = 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+ao))))
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(l)%32)))) = k - ao
	ap = 4
	L = K + ap
	if c&-4 != L {
		k = k - ap
		K = L
		goto K
	}
	if am == 0 {
		goto z
	}
	N = L
	goto x
A:
	n = 0
	goto c
L:
	n = at
	goto c
D:
	if c == r {
		goto M
	}
	at = 0
	if i == R {
		n = at
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+a0<<2)))
	au = i + a1
	if uint32(au) <= uint32(R) {
		i = au
		goto B
	}
	goto L
M:
	n = i
	goto c
E:
	av = 3
	goto F
n:
	Fn11805(m, T)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn8034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, o, p, E, q, r, s, t, F, u, k, v, G, j, H int32
	var I, l, J, K, d, L, N, w, O, n, P, c, e, Q, R, S int32
	var g, T, U, h, V, x, y, z, A, W, X, Y, f, Z, B, aa int32
	var ab, ac, i, ad, ae, C, af int32
	_ = ab
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	if o == 1 {
		j = 0
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 3 {
		j = 1
		goto c
	}
	r = 2
	if q == r {
		goto g
	}
	s = l0 - -64
	t = Fn9550(m, s, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if t != 2 {
		goto h
	}
	u = 9
	k = r
	v = s
i:
	Fn9530(m, u, k, 0, k, v)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	H = Fn8033(m, l0+48, 1, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == -1 {
		goto l
	}
	if j != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = Fn8990(m, d+16, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ad&64 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	C = ae - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
h:
	j = base.B2i32(t != 0)
	goto c
g:
	j = 0
	goto c
f:
	p = 1
	Fn9529(m, p, 2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		u = p
		k = 0
		v = 0
		goto i
	}
b:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l+J)+16)) = uint8(K)
	goto k
l:
	if d == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
m:
	if d != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[37]))
	f = Y
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto o
	}
	B = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto a
n:
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(d+P)+16)) = uint8(n)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == n {
		f = n
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(Q) <= uint32(e) {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto e
	}
	g = Fn9495(m, c, 1, e, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = g
	goto d
q:
	f = c
	goto d
e:
	h = Fn9490(m, e&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = x
s:
	z = y + 1
	if z != 0 {
		goto t
	}
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = h
	goto d
r:
	y = e
	goto s
t:
	A = 16
	base.MemoryCopy(m, h+A, c+A, z)
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X - 1
	goto w
o:
	B = 6
	goto p
}
func Fn8069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, c, j, E, d, F, k, G, H, r, s, t, e, f, u, I int32
	var l, v, w, J, x, K, y, z, b, L, N, h, O, n, P, A int32
	var Q, R, S, o, g, T, B, p, U, V, q, W, X, C, Y, Z int32
	var i int32
	_ = Y
	D = m.G0
	c = D - 16
	m.G0 = c
	if l5 != 0 {
		goto d
	}
	if 256 <= l1 {
		goto e
	}
	q = Fn8077(m, l2, l3, l6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if X&64 != 0 {
		goto g
	}
	C = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
b:
	Y = Fn11309(m, l0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 1
c:
	m.G0 = c + 16
	return i
d:
	j = Fn8077(m, l2, l3, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	d = Fn11606(m, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	k = 4
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = k
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l2 - H
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = k
	if G&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if s < 5 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	e = t - -64
	f = d + 96
l:
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(e+u)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if w&65280 != 0 {
		goto m
	}
n:
	x = 12
	K = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = K
	y = 16
	z = e + y
	if uint32(z) < uint32(t+s<<4) {
		e = z
		f = f + y
		goto l
	}
	goto b
a:
	return 0
i:
	i = 0
	goto c
j:
	r = 6
	goto k
m:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	goto n
e:
	b = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11270(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = Fn8077(m, l2, l3, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	o = 4
	g = O + h<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l4
	if T&64 != 0 {
		goto p
	}
	B = 262
q:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	p = h + 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + (p - U)
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R + (h - Q)
	Fn11805(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = A
	goto c
p:
	B = 6
	goto q
f:
	i = 0
	goto c
g:
	C = 6
	goto h
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aB, b, c, L, aC, N, aD, O, y, z, P, aE, aF, aG, Q int32
	var aH, n, A, g, o, p, R, S, T, h, q, U, V, W, aI, X int32
	var aJ, B, C, Y, aK, Z, aa, aL, r, aM, D, ab, aN, ac, s, E int32
	var i, t, u, ad, ae, af, j, v, ag, ah, ai, aO, aj, aP, F, G int32
	var ak, aQ, al, am, aR, w, aS, H, an, ao, aT, k, aU, ap, aq, aV int32
	var aW, aX, aY, aZ, ar, as, I, e, at, J, l, a0, a1, au, K, a2 int32
	var a3, d int32
	var f, av, aw, a4, a5, ax, ay, az, a6, a7, aA int64
	_, _ = aD, aH
	x = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == x {
		d = x
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == -1 {
		d = x
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC != 0 {
		goto n
	}
	N = 0
o:
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aD = base.B2i32(f != -1)
	if f != -1 {
		goto p
	}
	O = 0
q:
	y = Fn12025(m, L, l1, l2, O)
	a = m.M
	if y <= 0 {
		goto r
	}
	e = y
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if at == 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if J == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == 0 {
		d = e
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a0&1 == 0 {
		d = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	au = a1 + e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = au
	K = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn9239(m, J, 7, K, K, K, au, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	d = e
a:
	m.G0 = b + 32
	return d
n:
	N = 64
	goto o
p:
	O = N
	goto q
r:
	z = y
t:
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	if P != 6 {
		k = P
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE != 1 {
		goto u
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	Q = -1
	aH = base.B2i32(f == -1)
	if f == -1 {
		n = Q
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 2147482 < uint64(av) {
		n = Q
		goto d
	}
	aw = 1000
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a5 = base.I64_div_s(a4, aw)
	n = base.I32_wrap_i64(av*aw + a5)
d:
	A = b + 24
	g = 1
	o = A
	p = 1
v:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= R {
		goto w
	}
	if uint32(p) < uint32(g) {
		goto e
	}
x:
	aL = Fn12033(m, A, g, n)
	a = m.M
	r = aL
f:
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < r {
		goto y
	}
	D = r
z:
	if D == 0 {
		goto A
	}
	if 0 < D {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	if ab != 27 {
		k = ab
		goto c
	}
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	ac = -1
	if f == -1 {
		s = ac
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 2147482 < uint64(ay) {
		s = ac
		goto h
	}
	az = 1000
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a7 = base.I64_div_s(a6, az)
	s = base.I32_wrap_i64(ay*az + a7)
h:
	E = b + 24
	i = 1
	t = E
	u = 1
C:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= ad {
		goto D
	}
	if uint32(u) < uint32(i) {
		goto i
	}
E:
	aR = Fn12033(m, E, i, s)
	a = m.M
	w = aR
j:
	aS = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < w {
		goto F
	}
	H = w
G:
	if H == 0 {
		goto H
	}
	if 0 < H {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	if an == 27 {
		goto B
	}
	k = an
c:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if aU&1 != 0 {
		d = z
		goto a
	}
	ap = 0
	aq = Fn8977(m, k, ap, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9221(m, l0, 0, 2, 1, 54, 8568998, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	Fn9443(m, aq)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	d = z
	goto a
I:
	e = I
	goto s
g:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ != 0 {
		goto J
	}
	ar = 0
K:
	if f != -1 {
		goto L
	}
	as = 0
M:
	I = Fn12025(m, aY, l1, l2, as)
	a = m.M
	if I <= 0 {
		z = I
		goto t
	}
	goto I
u:
	d = 0
	goto a
e:
	o = o + 8
	p = p + 1
	goto v
k:
	if S == T {
		goto x
	}
	h = Fn28044(m, 8)
	a = m.M
	if h != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 48
	r = -1
	goto f
w:
	S = Fn12040(m, R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(g) <= uint32(p) {
		goto k
	}
	if S != T {
		goto k
	}
	goto e
N:
	q = 0
	U = g
O:
	V = q + h
	ax = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int64)(unsafe.Add(a, uint32(V))) = ax
	W = base.I32_wrap_i64(ax)
	if 0 <= W {
		goto P
	}
Q:
	X = U - 1
	if X != 0 {
		q = q + 8
		U = X
		goto O
	}
	aJ = Fn12033(m, h, g, n)
	a = m.M
	B = h + 6
	C = b + 30
	Y = 1
R:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aK)
	Z = 8
	aa = Y - 1
	if aa != 0 {
		B = B + Z
		C = C + Z
		Y = aa
		goto R
	}
	Fn28045(m, h)
	a = m.M
	r = aJ
	goto f
P:
	aI = Fn12040(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = aI
	goto Q
l:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aT)
	k = ao
	goto c
y:
	D = aM
	goto z
A:
	ao = 6
	goto l
i:
	t = t + 8
	u = u + 1
	goto C
m:
	if ae == af {
		goto E
	}
	j = Fn28044(m, 8)
	a = m.M
	if j != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 48
	w = -1
	goto j
D:
	ae = Fn12040(m, ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) <= uint32(u) {
		goto m
	}
	if ae != af {
		goto m
	}
	goto i
S:
	v = 0
	ag = i
T:
	ah = v + j
	aA = *(*int64)(unsafe.Add(a, uint32(E+v)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = aA
	ai = base.I32_wrap_i64(aA)
	if 0 <= ai {
		goto U
	}
V:
	aj = ag - 1
	if aj != 0 {
		v = v + 8
		ag = aj
		goto T
	}
	aP = Fn12033(m, j, i, s)
	a = m.M
	F = j + 6
	G = b + 30
	ak = 1
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aQ)
	al = 8
	am = ak - 1
	if am != 0 {
		F = F + al
		G = G + al
		ak = am
		goto W
	}
	Fn28045(m, j)
	a = m.M
	w = aP
	goto j
U:
	aO = Fn12040(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	goto V
F:
	H = aS
	goto G
H:
	ao = 27
	goto l
b:
	return 0
J:
	ar = 64
	goto K
L:
	as = ar
	goto M
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, d, h, q, i, r, s, J, j, t, u, e, k, K, v int32
	var L, l, w, N, O, P, Q, R, S, f, x, n, y, T, o, U int32
	var z, g, V, A, B, C, b, D, W, E, X, F, Y, G, H, I int32
	var Z, aa, ab, ac, ad int32
	p = 8
	if uint32(l2) <= uint32(p) {
		goto d
	}
	c = l2
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto f
	}
	if uint32(l2) <= 2093056 {
		goto g
	}
	R = Fn9454(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
c:
	x = 0
	if f == x {
		I = x
		goto h
	}
	n = f
i:
	if l3 != 0 {
		goto j
	}
k:
	y = l1 & 2097151
	if y == 0 {
		goto l
	}
	o = l1 & -2097152
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != l0 {
		goto m
	}
	z = int32(uint32(y) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(o|z<<2)+432))
	if g < 0 {
		goto n
	}
	if uint32(g) <= 1073741823 {
		goto o
	}
	if l1&4095 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X - F<<12
	Fn9456(m, l0, o, z, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(G) < uint32(d) {
		goto q
	}
	H = G
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = n
h:
	return I
d:
	c = p
	goto e
p:
	Fn9440(m, 8904480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9440(m, 8904480)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9440(m, 9239617)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9440(m, 8904480)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn9440(m, 8904480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = c - 1
	if uint32(l2) <= 64 {
		goto u
	}
	q = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-q)%32)) - q<<2 + 104
v:
	r = i << 2
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = s + J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if uint32(j) < uint32(d) {
		goto w
	}
	t = j
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = l0 + r + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto y
	}
	N = Fn9452(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto c
u:
	i = int32(uint32(h) >> 3)
	goto v
w:
	t = d
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	n = e
	goto i
z:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = e + s - 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	l = K ^ (L ^ v)
	w = 8
	if k != int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(l, w) {
		goto t
	}
	goto A
a:
	return 0
g:
	P = Fn9453(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto c
j:
	base.MemoryCopy(m, n, l1, l3)
	goto k
l:
	if l1 == 0 {
		goto b
	}
	Fn9455(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = g << 2 & 124
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V - B
	C = l0 + A
	b = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if l1 == b {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	D = l1 + B - 4
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 8
	*(*int32)(unsafe.Add(a, uint32(D))) = W ^ (D ^ (int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(b, E)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = l1
	goto b
q:
	H = d
	goto r
}
func Fn9947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, x, y, z, A, B, f, g, C, D, E, F, h, G, H, i int32
	var j, I, J, K, k, L, N, O, l, n, o, P, Q, p, q, r int32
	var d, R, S, s, c, t, u, T, b, U, v, V, w, W int32
	var X int64
	_, _ = y, Q
	switch l1 - 1 {
	case 0:
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
		if e == 1 {
			x = 1
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
			y = 25637644
			z = *(*int32)(unsafe.Add(a, _consts[51]))
			A = *(*int32)(unsafe.Add(a, uint32(z)+124))
			B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			f = 4
			g = A + B<<(uint(f)%32)
			X = *(*int64)(unsafe.Add(a, uint32(g)))
			C = *(*int32)(unsafe.Add(a, uint32(g)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
			D = *(*int32)(unsafe.Add(a, _consts[51]))
			E = *(*int32)(unsafe.Add(a, uint32(D)+124))
			F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			h = 0
			*(*int32)(unsafe.Add(a, uint32(E+F<<(uint(f)%32))+8)) = h
			*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
			*(*int32)(unsafe.Add(a, uint32(l3)+24)) = h
			*(*int64)(unsafe.Add(a, uint32(l3)+8)) = -1
			return
		}
		G = 512
		*(*uint16)(unsafe.Add(a, uint32(l3)+26)) = uint16(G)
		H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = H
		i = *(*int32)(unsafe.Add(a, _consts[51]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+44))
		*(*int32)(unsafe.Add(a, uint32(i)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j
		I = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
		J = 51
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(J)
		K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
		return
	case 1:
		k = 0
		*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k
		L = 53
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(L)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(N)
		O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = O
		l = *(*int32)(unsafe.Add(a, _consts[51]))
		n = *(*int32)(unsafe.Add(a, uint32(l)+44))
		*(*int32)(unsafe.Add(a, uint32(l)+44)) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = n
		o = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
		*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(o)
		P = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -1
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
		Q = 25637644
		p = *(*int32)(unsafe.Add(a, _consts[51]))
		q = *(*int32)(unsafe.Add(a, uint32(p)+44))
		r = 1
		*(*int32)(unsafe.Add(a, uint32(p)+44)) = q + r
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = q
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(d)
		R = 56
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(R)
		S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
		s = *(*int32)(unsafe.Add(a, _consts[51]))
		c = *(*int32)(unsafe.Add(a, uint32(s)+44))
		*(*int32)(unsafe.Add(a, uint32(s)+44)) = c + r
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
		t = l1<<(uint(d)%32) + 12
		if 32 <= uint32(t) {
			u = *(*int32)(unsafe.Add(a, _consts[51]))
			T = *(*int32)(unsafe.Add(a, uint32(u)+44))
			*(*int32)(unsafe.Add(a, uint32(u)+44)) = T + int32(uint32(t)>>4) - 1
		} else {
		}
		if l2 != l3 {
			b = l3 - 24
			for {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
				switch U - 54 {
				case 0:
					w = b + 8
					W = *(*int32)(unsafe.Add(a, uint32(w)))
					if W != -1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(w))) = c
					}
				case 1:
					v = b + 8
					V = *(*int32)(unsafe.Add(a, uint32(v)))
					if V != -1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int32)(unsafe.Add(a, uint32(v))) = c
					}
				default:
				}
				if b-4 != l2 {
					b = b - 28
					continue
				}
				break
				break
			}
		} else {
		}
		return
	}
}
func Fn10128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, p, d, K, L, h, N, O, q, i, r, e, j, P, Q, k int32
	var R, S, s, t, u, v, l, T, w, U, V, x, n, W, o, X int32
	var Y, b, y, z, Z, aa, ab, ac, A, B, ad, ae, af, C, ag, g int32
	var ah, D, f, ai, aj, E, ak, al, am, an, ao, ap, c, F, aq, G int32
	var H, ar, as, at, I, au, av, aw, ax int32
	var ay int64
	_, _, _ = ap, ar, av
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == 0 {
		goto f
	}
g:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p == 0 {
		goto b
	}
	d = p
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if K == 8 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q != 0 {
		d = q
		goto h
	}
b:
	i = 0
l:
	if i != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	if r == 0 {
		goto c
	}
	e = r
n:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if P == 8 {
		goto o
	}
	if j != 0 {
		t = j
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s != 0 {
		e = s
		goto n
	}
c:
	t = 0
p:
	u = t
s:
	v = u
	l = 1245184
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = T + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U != 1 {
		goto u
	}
	x = w
v:
	n = x << 4
	W = *(*int32)(unsafe.Add(a, _consts[52]))
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(W-o) < uint32(n) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = o + n
	b = o
	y = l
x:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	if Z == z {
		goto y
	}
	aa = Fn10057(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	A = aa
	B = ac
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ae != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C != 0 {
		f = C
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = Fn9490(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D == 0 {
		f = g
		goto d
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
d:
	if f&1 != 0 {
		goto C
	}
	E = f
D:
	*(*int32)(unsafe.Add(a, _consts[48])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	if ak != -1 {
		goto E
	}
F:
	am = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[am].(func(*base.Module, int32))(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ao&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = L
	goto l
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N != 1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != 0 {
		goto b
	}
	goto k
m:
	v = i
	l = 1245960
	goto t
o:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Q
	goto s
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R != 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S != 0 {
		goto c
	}
	goto r
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	x = V + w
	goto v
w:
	X = Fn10060(m, n)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		b = X
		y = l | 262144
		goto x
	}
a:
	return
y:
	A = 25638224
	B = 0
	goto z
A:
	Fn10058(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+f)))
	E = aj
	goto D
E:
	Fn11612(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto F
G:
	ap = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = F
	ay = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, _consts[53])) = ay
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aq - c
	if G == 16384 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if 31 < uint32(I) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[58]))
	if G != au {
		goto e
	}
	av = 25639492
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[57])) = I + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	return
H:
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(H) <= 31 {
		goto I
	}
	Fn9443(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
I:
	ar = 25639500
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, _consts[60])) = H + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	return
e:
	Fn9443(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
}
func Fn10351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, p, G, H, I, q, J, r, s, t, u, K, L, h, N int32
	var v, O, w, P, Q, R, S, T, c, x, U, g, y, V, i, W int32
	var X, j, Y, z, Z, A, aa, ab, ac, ad, k, ae, af, ag, ah, ai int32
	var B, aj, l, ak, f, al, d, am, n, an, ao, o, C, ap, e, aq int32
	var D, ar, as, at, au, E int32
	var av int64
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G != 1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch H {
	case 0:
		goto j
	case 1:
		goto e
	default:
	}
d:
	t = b + 12
	u = Fn10103(m, t, p, 1, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		c = u
		x = t
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if N == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = T
m:
	m.G0 = b + 16
	return E
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + U
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if V&33554431 != 0 {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		f = c
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad == 10 {
		goto o
	}
	l = c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	f = l
h:
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(f))) = av
	d = f
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if C&65280 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&-1008 != 0 {
		goto c
	}
	Fn11215(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = au + 56
	goto m
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = J + p
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto d
	}
	c = s
	x = r + 8
	goto f
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 1
	if uint32(q) < uint32(I&15-q) {
		goto d
	}
	goto e
a:
	return 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto l
n:
	i = Fn10323(m, y, c, g, b+8, 1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		d = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		d = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = i
	goto b
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ae != 0 {
		goto r
	}
	B = k + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if aj == 0 {
		f = B
		goto h
	}
	l = B
	goto p
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = Fn10107(m, c, g, 2, int32(uint32(ag)>>31), b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto b
q:
	Fn11804(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, J, c, t, u, K, L, N, v, O, P, d, e, Q, R int32
	var i, S, w, j, k, l, x, y, z, n, A, o, T, U, V, g int32
	var h, p, W, B, X, C, Y, Z, aa, ab, D, ac, ad, E, F, ae int32
	var af, ag, ah, G, ai, aj, H, I, ak, al, am, an, q int32
	var ao, ap, aq, ar, r, s float64
	_, _ = ac, ai
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + J
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 4 {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 4 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != N {
		goto c
	}
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 34 {
		goto l
	}
	ai = 25493620
	aj = *(*int32)(unsafe.Add(a, _consts[62]))
	H = aj - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if H == 0 {
		goto m
	}
n:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if ak != 1 {
		q = I
		goto d
	}
	al = Fn10127(m, l0, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
d:
	return q
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D != 34 {
		goto o
	}
	return l1 + 56
b:
	aa = Fn10451(m, l0, l1, c, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto d
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if Q <= 57 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != S {
		goto t
	}
	w = 16
	j = 0
	if i == j {
		o = j
		goto h
	}
	k = d + w
	l = e + w
	x = i
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == z {
		goto v
	}
	o = y - z
h:
	g = base.B2i32(o == 0)
	h = f
e:
	p = l0 + h
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if W == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	C = X - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	if g != 0 {
		goto g
	}
	goto c
f:
	if base.F64_eq(s, r) != 0 {
		goto g
	}
	goto c
w:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 5 {
		goto x
	}
	aq = *(*float64)(unsafe.Add(a, uint32(c)))
	ar = *(*float64)(unsafe.Add(a, uint32(b)))
	r = aq
	s = ar
	goto f
j:
	switch t - 5 {
	case 0:
		goto w
	case 1:
		goto p
	default:
		goto b
	}
k:
	if u != 5 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	r = base.F64_convert_i32_s(K)
	s = ao
	goto f
x:
	if v != 4 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ap
	s = base.F64_convert_i32_s(O)
	goto f
q:
	g = 1
	h = f
	goto e
y:
	T = Fn11716(m, d, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
	h = V
	goto e
r:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if R < 58 {
		goto y
	}
	goto s
t:
	g = 0
	h = f
	goto e
v:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto u
	}
	o = j
	goto h
a:
	return 0
o:
	if D != 18 {
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 2
		return l1 + 28
	}
	ac = 25493620
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	E = ad - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if E == 0 {
		goto z
	}
A:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if ae != 1 {
		q = F
		goto d
	}
	af = Fn10127(m, l0, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return af
z:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+an)+8)) = 3
	return l1 + 28
l:
	if G != 18 {
		goto B
	}
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, c, as, L, at, s, au, d, h, N, av, e, t, k, aw, u int32
	var v, i, O, w, P, x, Q, y, R, S, T, z, ax, U, A, V int32
	var W, l, ay, g, az, aA, aB, aC, aD, aE, b, X, aF, aG, B, C int32
	var aH, Y, D, Z, n, o, aI, aa, aJ, aK, ab, E, ac, F, p, aL int32
	var j, aM, aN, aO, ad, aP, ae, aQ, af, ag, q, aR, aS, ah, G, aT int32
	var H, aU, f, ai, aj, ak, aV, I, al, aW, r, aX, am, aY, aZ, J int32
	var a0, an, a1, ao, a2, a3, a4, K, a5, ap, a6, aq, a7, a8, a9 int32
	var ba int64
	_ = aF
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if au == 7 {
		goto n
	}
	Fn10591(m, s, L, l1, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if a0 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11804(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a5 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11804(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return a9 + 28
c:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai&65280 == 0 {
		r = f
		goto i
	}
	if ai&255 == 10 {
		goto p
	}
	I = f
q:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
	r = I
i:
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(am))) = ba
	goto o
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM&4 != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(aQ|j)<<2)))
	if af != -1 {
		goto s
	}
t:
	G = 0
u:
	if G != 0 {
		f = G
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aT
j:
	Fn10088(m, H)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = 25638056
	goto c
k:
	f = 25638056
	goto c
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto v
	}
	B = X
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C+(aH|B)<<2)))
	if Y == -1 {
		goto x
	}
	D = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == b {
		F = D
		goto l
	}
	n = D
	o = Z
y:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aI != B {
		goto f
	}
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != aJ {
		goto f
	}
	aK = Fn28009(m, o+16, b+16, aa)
	a = m.M
	if aK == 0 {
		F = n
		goto l
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == -1 {
		goto z
	}
	E = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac != b {
		n = E
		o = ac
		goto y
	}
	F = E
l:
	p = F
m:
	if p != 0 {
		f = p
		goto c
	}
	Fn10090(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
n:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	h = L
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if N != 4 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	goto e
C:
	aA = Fn10097(m, d, h, c, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch aA - 4 {
	case 0:
		goto D
	default:
		goto k
	case 2:
		goto E
	}
F:
	goto C
G:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	h = az + 8
	goto A
H:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < t {
		b = e
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t <= 47 {
		goto I
	}
J:
	u = e + 16
	v = c + 12
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(O == 45)
	P = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		g = i
		goto b
	}
	Q = k - w
	if 10 < Q {
		g = i
		goto b
	}
	if base.B2i32(Q == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto b
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if O == 45 {
		goto K
	}
	R = 1
L:
	if k != R {
		goto M
	}
	l = y
N:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ay == 45 {
		goto O
	}
	if l < 0 {
		g = i
		goto b
	}
P:
	g = 1
b:
	if g != 0 {
		goto e
	}
	b = e
	goto d
B:
	switch N - 6 {
	case 0:
		goto H
	default:
		goto F
	case 4:
		goto G
	}
I:
	if t != 45 {
		b = e
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((aw-58)&255) < 246 {
		b = e
		goto d
	}
	goto J
K:
	R = 2
	goto L
M:
	S = w ^ -1 + k
	T = y
	z = P + 1
Q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	U = (ax - 48) & 255
	if 9 < uint32(U) {
		g = i
		goto b
	}
	A = T*10 + U
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	V = 1
	W = S - V
	if W != 0 {
		S = W
		T = A
		z = z + V
		goto Q
	}
	l = A
	goto N
O:
	if l-1 < 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - l
	goto P
D:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	goto e
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aC
	goto d
a:
	return 0
v:
	aF = Fn11774(m, b)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aG
	goto w
x:
	p = 0
	goto m
z:
	p = 0
	goto m
r:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aN) <= uint32(j) {
		H = j
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = aO + j<<4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if aP == 0 {
		H = j
		goto j
	}
	f = ad
	goto c
s:
	ag = af
R:
	q = ag + ae
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != j {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aS == 0 {
		G = q
		goto u
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah != -1 {
		ag = ah
		goto R
	}
	goto t
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = aj + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if aV == 0 {
		r = ak
		goto i
	}
	I = ak
	goto q
}
func Fn10602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, J, f, K, n, o, L, N, p, O, P, q, r, s, t int32
	var Q, R, g, u, S, h, T, U, c, v, w, V, W, X, b, Y int32
	var Z, aa, x, ab, ac, y, z, A, ad, i, B, ae, e, af, C, ag int32
	var ah, d, D, ai, aj, j, k, ak, E, al, am, l, an, F, ao, G int32
	var ap, aq, ar, as int32
	var at, au int64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 8 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t == 0 {
		goto i
	}
	g = s
	u = t
j:
	if u&255 == 6 {
		goto k
	}
	h = Fn11650(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h != 0 {
		c = h
		v = h
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if L != 0 {
		goto l
	}
	Fn10105(m, n, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 25638056
m:
	Fn9523(m, f, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto b
l:
	p = o
	goto m
a:
	return 0
i:
	Fn10105(m, r, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	g = 25638056
	u = R
	goto j
d:
	w = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	b = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, w, w, l0+V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ac != b {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ah != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if E&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	v = S
	goto d
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y&65280 == 0 {
		e = b
		goto f
	}
	if y&255 == 10 {
		goto p
	}
	i = b
q:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	e = i
f:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(C))) = at
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ad == 0 {
		e = A
		goto f
	}
	i = A
	goto q
o:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9486(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, e, g, n, o, p, q, r, s, Q, t, u, R, S int32
	var v, T, U, w, x, y, z, A, V, W, h, B, X, i, Y, Z int32
	var c, C, D, aa, ab, ac, b, ad, ae, af, E, ag, ah, F, G, H int32
	var ai, j, I, aj, f, ak, J, al, am, d, K, an, ao, k, l, ap int32
	var L, aq, ar, as int32
	var at, au int64
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 8 {
		w = e
		goto d
	}
	if g == 10 {
		goto h
	}
	r = g
	s = e
i:
	if r == 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto l
	}
	Fn10105(m, t, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 25638056
m:
	Fn9523(m, s, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if A == 0 {
		goto n
	}
	h = z
	B = A
o:
	if B&255 == 6 {
		goto p
	}
	i = Fn11650(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		c = i
		C = i
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = 8
	p = n + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if q == o {
		w = p
		goto d
	}
	r = q
	s = p
	goto i
j:
	Fn10099(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto k
	}
a:
	return 0
l:
	v = u
	goto m
n:
	Fn10105(m, y, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	h = 25638056
	B = W
	goto o
e:
	D = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	b = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, x, C, D, D, l0+aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	E = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ah != b {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if L&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	C = X
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F&65280 == 0 {
		f = b
		goto f
	}
	if F&255 == 10 {
		goto s
	}
	j = b
t:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
	f = j
f:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(J))) = at
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = G + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ai == 0 {
		f = H
		goto f
	}
	j = H
	goto t
r:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9486(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, k, E, F, g, r, s, G, H, h, I, b, t, u int32
	var J, v, i, K, L, w, N, d, l, O, P, n, Q, R, S, e int32
	var T, U, j, V, W, X, Y, Z, x, aa, ab, y, ac, ad, z, ae int32
	var o, af, A, ag, f, ah, p, q, ai, B, aj, ak, al int32
	var am int64
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E == 12 {
		goto g
	}
	g = k
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto i
	}
	h = s
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + I
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if t != 8 {
		goto k
	}
	v = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 6 {
		goto m
	}
	w = Fn11655(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = w
	l = w
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	n = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 5, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch Z {
	case 0:
		goto p
	default:
		x = n
	case 15:
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = x
b:
	if d == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if ae == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if A != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah != 12 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if B&65280 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
e:
	Fn11804(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return al + 28
g:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	g = F
	goto h
i:
	Fn10105(m, r, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = 25638056
		goto j
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
k:
	if t != 10 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if J != 8 {
		goto f
	}
	v = u + 8
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	l = L
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	e = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 5, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == e {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	if Y == 0 {
		x = e
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	Fn9486(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, R, S, T, U, v, w, V, W, k, X, Y, Z, aa, b, ab int32
	var l, x, y, ac, n, z, A, ad, ae, af, ag, ah, B, ai, aj, ak int32
	var al, c, am, an, ao, ap, aq, o, ar, as, C, at, au, av, D, E int32
	var f, aw, F, ax, p, q, G, H, I, g, J, h, K, ay, r, i int32
	var j, az, L, aA, aB, N, O, P, s, aC, t, aD, aE, d, Q, aF int32
	var aG, aH, e, aI int32
	u = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(T+U)))
	if v == 0 {
		goto i
	}
	b = v
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ab
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 6 {
		goto k
	}
	n = l
l:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if A == 0 {
		goto m
	}
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
n:
	if c == 0 {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto p
	}
	C = o
q:
	if C != 0 {
		goto e
	}
	Fn10117(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&16 != 0 {
		r = b
		i = u
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != 8 {
		goto g
	}
	D = 776
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b == f {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aw&1 != 0 {
		goto s
	}
	I = f
t:
	g = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(g == b)
	if g == b {
		h = J
		goto c
	}
	if g != 0 {
		I = g
		goto t
	}
	h = J
c:
	K = h
u:
	if K == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = ay
	i = D
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = j + az + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 1 {
		goto v
	}
	P = L
w:
	s = P << 4
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aC-t) < uint32(s) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = t + s
	d = t
	Q = i
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	e = l1 + 28
b:
	aI = m.G0
	m.G0 = aI + 32
	return e
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+16))
	k = Fn10055(m, V, W, 512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Z+aa))) = k
	b = k
	goto j
a:
	return 0
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Y
	goto b
m:
	ak = Fn11584(m, b, z, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto n
d:
	B = 0
	Fn11878(m, B, 8758102, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aj
	goto b
A:
	Fn10101(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ah
	goto b
k:
	switch x {
	case 0:
		goto A
	default:
		goto d
	case 10:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if ac != 6 {
		goto d
	}
	n = y + 8
	goto l
o:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	if am == 0 {
		goto B
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
	goto b
B:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10091(m, b, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
p:
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+o)))
	C = as
	goto q
g:
	Fn10092(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aH
	goto b
r:
	r = E
	i = D
	goto f
s:
	F = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if F == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+288))
	p = ax
	q = F - 1
E:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = base.B2i32(G == b)
	if G == b {
		h = H
		goto c
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto E
	}
	h = H
	goto c
D:
	K = 0
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(N) < uint32(j) {
		goto F
	}
	O = j
G:
	P = aB + L - O
	goto w
F:
	O = N
	goto G
x:
	aD = Fn10060(m, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	Q = i | 262144
	goto y
}
func Fn10792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, Q, R, S, b, T, U, V, n, u, v, W, o, w, x, X int32
	var Y, Z, aa, ab, y, ac, ad, ae, af, c, ag, ah, ai, aj, ak, p int32
	var al, am, z, an, ao, ap, A, B, i, aq, C, ar, q, r, D, E int32
	var F, j, G, k, H, as, at, au, av, I, J, aw, ax, g, e, l int32
	var ay, K, az, aA, L, N, O, s, aB, t, aC, aD, d, P, aE, f int32
	var aF int32
	h = 0
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn10051(m, 0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + V
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if u != 6 {
		goto i
	}
	o = n
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if x == 0 {
		goto k
	}
	X = m.T0[x].(func(*base.Module, int32, int32) int32)(m, b, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
l:
	if c == 0 {
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto n
	}
	z = p
o:
	if z != 0 {
		goto f
	}
	Fn10117(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&16 == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(av&15-I) {
		g = b
		e = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw != 8 {
		g = J
		e = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ax
	e = h
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = l + ay + 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az != 1 {
		goto q
	}
	O = K
r:
	s = O << 4
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aB-t) < uint32(s) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = t + s
	d = t
	P = e
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	f = l1 + 28
b:
	aF = m.G0
	m.G0 = aF + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = U
	goto b
k:
	ae = Fn11584(m, b, w, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
	goto l
d:
	y = 0
	Fn11878(m, y, 8758102, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ad
	goto b
u:
	Fn10101(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ab
	goto b
i:
	switch u {
	case 0:
		goto u
	default:
		goto d
	case 10:
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if W != 6 {
		goto d
	}
	o = v + 8
	goto j
m:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag == 0 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10091(m, b, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto w
n:
	al = *(*int32)(unsafe.Add(a, _consts[46]))
	am = *(*int32)(unsafe.Add(a, uint32(al+p)))
	z = am
	goto o
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ap != 8 {
		goto x
	}
	A = 776
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b == i {
		goto y
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq&1 != 0 {
		goto z
	}
	F = i
A:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == b)
	if j == b {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto A
	}
	k = G
e:
	H = k
B:
	if H != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = as
		e = A
		goto c
	}
x:
	Fn10092(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto b
y:
	g = B
	e = A
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if C == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ar
	r = C - 1
D:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = base.B2i32(D == b)
	if D == b {
		k = E
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto D
	}
	k = E
	goto e
C:
	H = 0
	goto B
q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(l) {
		goto E
	}
	N = l
F:
	O = aA + K - N
	goto r
E:
	N = L
	goto F
s:
	aC = Fn10060(m, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	P = e | 262144
	goto t
}
func Fn10834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, F, G, i, aq, b, ar, as, H, v, I, J, f, at, au, av int32
	var aw, ax, ay, j, az, aA, K, aB, L, N, aC, O, aD, c, aE, k int32
	var aF, P, aG, w, x, Q, R, S, l, T, n, U, V, o, aH, aI int32
	var W, aJ, X, Y, aK, Z, aL, d, aM, p, aN, aa, aO, y, z, ab int32
	var ac, ad, q, ae, r, af, A, g, aP, aQ, aR, ag, h, B, aS, aT int32
	var C, aU, aV, ah, ai, e, aW, s, aX, aj, aY, D, E, ak, al, am int32
	var t, an, u, ao, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	G = F - 12
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(i)>>(uint(ar)%32))&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if i&29360128 == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as != 8 {
		goto c
	}
	H = F - 16
	if i&4194304 != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aH&32 != 0 {
		goto n
	}
	Z = Fn10051(m, o, 388)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Z == 0 {
		goto c
	}
	d = Z
j:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if p == d {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aN&1 != 0 {
		goto o
	}
	ad = p
p:
	q = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(q == d)
	if q == d {
		r = ae
		goto d
	}
	if q != 0 {
		ad = q
		goto p
	}
	r = ae
d:
	af = r
q:
	if af != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(G)))
	if A&4096 != 0 {
		goto r
	}
s:
	if A&32768 == 0 {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR != 8 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[48]))
	if ag == 0 {
		goto f
	}
	h = ag
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aS == 8 {
		goto u
	}
	if B != 0 {
		ai = B
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != 0 {
		goto w
	}
x:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ah != 0 {
		h = ah
		goto t
	}
f:
	ai = 0
v:
	e = ai
y:
	if e == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if s == e {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aX&1 != 0 {
		goto z
	}
	am = s
A:
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == e)
	if t == e {
		u = an
		goto g
	}
	if t != 0 {
		am = t
		goto A
	}
	u = an
g:
	ao = u
B:
	if ao != 0 {
		goto a
	}
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[48]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = Fn10064(m, A, b, int32(uint32(a1)>>31), 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto a
	}
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10078(m, a8, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ba
l:
	return l1 + 28
a:
	return l1 + 28
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = Fn10076(m, v, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto C
	}
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	if i&524288 != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if I == 0 {
		goto c
	}
	J = v + 4
	f = J
E:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if at&8 != 0 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&32 != 0 {
		goto G
	}
	O = Fn10051(m, j, 388)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if O == 0 {
		goto h
	}
	c = O
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if k == c {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aF&1 != 0 {
		goto H
	}
	S = k
I:
	l = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(l == c)
	if l == c {
		n = T
		goto i
	}
	if l != 0 {
		S = l
		goto I
	}
	n = T
i:
	U = n
J:
	if U != 0 {
		goto a
	}
h:
	V = f + 8
	if uint32(V) < uint32(J+I<<3) {
		f = V
		goto E
	}
	goto c
F:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = Fn10076(m, au, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto h
	}
	goto a
b:
	return 0
G:
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(K-1)>>2)) < uint32(aA) {
		goto K
	}
L:
	N = Fn10043(m, j, 0, 128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if N != 0 {
		c = N
		goto k
	}
	goto h
K:
	aB = *(*int32)(unsafe.Add(a, _consts[46]))
	L = *(*int32)(unsafe.Add(a, uint32(aB+K)))
	if L != 0 {
		c = L
		goto k
	}
	goto L
H:
	P = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if P == 0 {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+288))
	w = aG
	x = P - 1
N:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = base.B2i32(Q == c)
	if Q == c {
		n = R
		goto i
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto N
	}
	n = R
	goto i
M:
	U = 0
	goto J
n:
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(W-1)>>2)) < uint32(aI) {
		goto O
	}
P:
	Y = Fn10043(m, o, 0, 128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if Y != 0 {
		d = Y
		goto j
	}
	goto c
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	X = *(*int32)(unsafe.Add(a, uint32(aJ+W)))
	if X != 0 {
		d = X
		goto j
	}
	goto P
o:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if aa == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+288))
	y = aO
	z = aa - 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = base.B2i32(ab == d)
	if ab == d {
		r = ac
		goto d
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto R
	}
	r = ac
	goto d
Q:
	af = 0
	goto q
r:
	g = 0
	aP = Fn9632(m, b, g, g, g, g, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto a
	}
	goto s
u:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	e = aT
	goto y
w:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU != 1 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aV != 0 {
		goto f
	}
	goto x
z:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if aj == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+288))
	D = aY
	E = aj - 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(ak == e)
	if ak == e {
		u = al
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto T
	}
	u = al
	goto g
S:
	ao = 0
	goto B
}
func Fn10949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, l, c, f, C, D, n, E, F, d, G int32
	var H, o, I, J, e, p, g, h, K, q, L, N, O, r, P, Q int32
	var i, j, R, s, S, T, k, U, t, V, u, W, X, Y, v, Z int32
	var aa, ab, w int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if x&2 != 0 {
		goto e
	}
	Fn11805(m, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if D&16 != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	e = c
	p = f
h:
	if p&255 == 10 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	if s&65280 != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if Y != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v <= Z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	y = Fn10932(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
f:
	switch f {
	case 0:
		goto n
	default:
	case 10:
		goto o
	}
p:
	d = Fn9465(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	o = d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto p
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F
	goto q
g:
	Fn10105(m, l, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	e = 25638056
	p = J
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if q&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	goto m
}
func Fn11057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, g, h, x, y, z, A, i, B, j, C, D, E, F, k int32
	var G, H, I, J, e, K, L, l, N, n, O, P, o, d, Q, p int32
	var R, S, T, q, f, U, r, V, W, X, Y, Z, aa, c, s, ab int32
	var t, u, ac, ad, ae, v, af, ag, ah, ai, aj int32
	var ak int64
	_, _, _ = aa, ac, ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if E&8 != 0 {
		goto f
	}
	k = 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+104))
	Fn11724(m, l0+A, B, j, C, D, b+48, k, G, H, l1+20, w+g&-4, z, g&3, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if J&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	Fn11322(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if O&4 != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o&2097152 != 0 {
		goto j
	}
	if o&4194304 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = q - 48
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q-44)))
	if W&-1008 != 0 {
		goto b
	}
	Fn11215(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if Z&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = b
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aj + 28
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = F
	goto g
a:
	return 0
h:
	Fn11577(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	Fn11600(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	Fn11600(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	aa = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = s
	ak = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[53])) = ak
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = ab - c
	if t == 16384 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	if 31 < uint32(v) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != af {
		goto e
	}
	ag = 25639492
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, _consts[57])) = v + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	goto c
n:
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(u) <= 31 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
o:
	ac = 25639500
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[60])) = u + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	goto c
e:
	Fn9443(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, g, w, x, y, z, h, A, i, B, C, D, E, j, F int32
	var G, H, e, I, J, k, K, l, L, N, n, d, O, o, P, Q int32
	var R, p, f, S, q, T, U, V, W, X, Y, c, r, Z, s, t int32
	var aa, ab, ac, u, ad, ae, af, ag, ah int32
	var ai int64
	_, _, _ = Y, aa, ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if D&8 != 0 {
		goto f
	}
	j = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)+104))
	Fn11724(m, l0+z, A, i, B, C, b+48, j, 0, F, l1+20, v+g&-4, y, g&3, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if H&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	k = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	Fn11322(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if L&4 != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n&2097152 != 0 {
		goto j
	}
	if n&4194304 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = p - 48
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if U&-1008 != 0 {
		goto b
	}
	Fn11215(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if X&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = b
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ah + 28
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = E
	goto g
a:
	return 0
h:
	Fn11577(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
	Fn11600(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	Fn11600(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	Y = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = r
	ai = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, _consts[53])) = ai
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Z - c
	if s == 16384 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	if 31 < uint32(u) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	if s != ad {
		goto e
	}
	ae = 25639492
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, _consts[57])) = u + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	goto c
n:
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(t) <= 31 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
o:
	aa = 25639500
	ab = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, _consts[60])) = t + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	goto c
e:
	Fn9443(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, N, O, q, P, Q, g, r, R, s, h, t, d, e int32
	var S, i, T, j, k, l, u, v, w, n, x, o, y, p, z, b int32
	var A, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, B, C int32
	var ah, D, E, c, F, ai, G, aj, ak, al, am, H, I, f, an int32
	_, _, _ = P, Y, ac
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&12 != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g+(r|R)<<2)))
	if s == -1 {
		goto a
	}
	h = s + g
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == l1 {
		b = h
		goto e
	}
	d = h
	e = t
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if S != r {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != T {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = e + 16
	l = l1 + 16
	u = i
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto m
	}
	o = v - w
f:
	if o == 0 {
		b = d
		goto e
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == -1 {
		goto a
	}
	p = y + g
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z != l1 {
		d = p
		e = z
		goto k
	}
	b = p
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	H = V
	I = W
	f = b
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	an = m.G0
	m.G0 = an + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = Fn11775(m, l1+16, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto i
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ae&64 == 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + C
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = B * 24
	c = D + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = D + (F|ai)<<2
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	H = ak
	I = al
	f = c
	goto p
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto c
	}
	ac = Fn11295(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	goto c
s:
	Y = Fn11274(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto a
j:
	if q&8 == 0 {
		goto s
	}
	P = Fn11273(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
d:
	return 0
m:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto l
	}
	o = j
	goto f
n:
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto o
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag & -17
	goto r
}
func Fn11486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, i, b, d, j, w, x, e, y, z, c, A, B, p, q, C int32
	var D, k, f, l, E, g, F, G, H, I, r, J, K, L, N, O int32
	var P, n, s, Q, t, R, S, T, h, U, V, u, W, X, Y, Z int32
	var aa int32
	var o int64
	v = m.G0
	i = v - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = d + 32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		goto b
	}
	e = Fn9495(m, b, 1, j, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z & -513
	k = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = k + d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(l)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, _consts[49])) = l
	*(*int32)(unsafe.Add(a, _consts[66])) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E + 16
	F = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if F == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = d
	*(*int32)(unsafe.Add(a, _consts[77])) = g
	G = Fn11539(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11478(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	if r != 0 {
		goto f
	}
	n = g
	s = d
g:
	*(*int32)(unsafe.Add(a, _consts[68])) = n
	*(*int32)(unsafe.Add(a, _consts[69])) = n + s
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	if Q != 0 {
		goto h
	}
	t = n
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = t
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[70])) = l1
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	if h != 0 {
		goto l
	}
m:
	m.G0 = i + 16
	return
b:
	c = Fn9490(m, j&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = B + 1
	if p != 0 {
		goto n
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		k = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D - 1
	k = c
	goto c
a:
	return
n:
	q = 16
	base.MemoryCopy(m, c+q, b+q, p)
	goto o
p:
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = Fn11534(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	Fn11874(m, 64, 8763273, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	*(*int32)(unsafe.Add(a, _consts[69])) = g + d
	t = g
	goto i
f:
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	L = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25642828, 25642832, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	n = P
	s = O
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	goto k
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	goto m
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, g, x, e, Q, aF, aG, y, z, aH, R, A, S, l, n, aI int32
	var T, aJ, aK, U, B, V, C, o, aL, W, aM, c, aN, X, D, E int32
	var F, aO, Y, f, aP, aQ, Z, aa, G, H, ab, I, ac, aR, ad, h int32
	var aS, aT, J, aU, aV, ae, p, i, aW, af, aX, K, L, ag, ah, ai int32
	var q, aj, r, ak, aY, al, aZ, am, an, ao, a0, a1, a2, ap, j, a3 int32
	var a4, N, a5, a6, aq, s, k, a7, ar, a8, O, P, as, at, au, t int32
	var av, u, aw, a9, ax, ba, ay, az, aA, bb, b, bc, bd, aB, be, bf int32
	var bg, bh, bi, v, bj, w, bk, bl, aC, bm, aD, bn, d int32
	_ = aF
	aE = m.G0
	g = aE - 16
	m.G0 = g
	x = l0 + 44
	if l2 != 0 {
		goto s
	}
	W = Fn11259(m, x, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	c = W
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&1 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if X != 0 {
		goto u
	}
v:
	f = 0
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == aP {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ&4 != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != 0 {
		goto w
	}
	aa = c
x:
	G = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if G != 0 {
		goto y
	}
z:
	if f == 0 {
		goto n
	}
	I = f
A:
	if I == G {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ac != 0 {
		I = ac
		goto A
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aR == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	if ad == 0 {
		goto e
	}
	h = ad
B:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aS == 8 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if J != 0 {
		goto D
	}
E:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ae != 0 {
		h = ae
		goto B
	}
e:
	p = 0
F:
	if p == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if l0 != i {
		goto G
	}
	al = i
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+216))
	an = aZ
I:
	ao = Fn11576(m, an, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ao != 0 {
		b = ao
		goto f
	}
J:
	Fn11581(m, c, l1, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = g + 16
	return d
f:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bc&64 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if be&2 == 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	Fn11872(m, 8192, 8476963, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	if bi != 0 {
		goto o
	}
	d = b
	goto b
c:
	b = c
	goto f
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a2 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	if ap == 0 {
		goto h
	}
	j = ap
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a3 == 8 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N != 0 {
		goto O
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aq != 0 {
		j = aq
		goto M
	}
h:
	s = 0
Q:
	if s == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l0 != k {
		goto R
	}
	ax = k
S:
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+216))
	az = ba
T:
	aA = Fn11576(m, az, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aA != 0 {
		b = aA
		goto f
	}
	d = 0
	goto b
s:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == 0 {
		goto U
	}
	y = Q
V:
	z = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if R == -1 {
		goto W
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == e {
		C = A
		goto p
	}
	l = A
	n = S
X:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aI != y {
		goto i
	}
	if n == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != aJ {
		goto i
	}
	aK = Fn28009(m, n+16, e+16, T)
	a = m.M
	if aK == 0 {
		C = l
		goto p
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto Y
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != e {
		l = B
		n = V
		goto X
	}
	C = B
p:
	o = C
q:
	if o == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aL
	goto t
U:
	aF = Fn11774(m, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto V
W:
	o = 0
	goto q
Y:
	o = 0
	goto q
a:
	return 0
u:
	D = X
Z:
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if Y != 0 {
		D = Y
		goto Z
	}
	goto v
aa:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 1 {
		f = F
		goto m
	}
	if F != 0 {
		f = F
		goto m
	}
	goto ab
w:
	aa = Z
	goto x
y:
	H = G
ac:
	if H == f {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ab != 0 {
		H = ab
		goto ac
	}
	goto z
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if am == 0 {
		goto J
	}
	an = am
	goto I
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = aT
	goto F
D:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 1 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aV != 0 {
		goto e
	}
	goto E
G:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aW&1 != 0 {
		goto ad
	}
	ai = i
ae:
	q = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(q == l0)
	if q == l0 {
		r = aj
		goto j
	}
	if q != 0 {
		ai = q
		goto ae
	}
	r = aj
j:
	ak = r
af:
	if ak == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	al = aY
	goto H
ad:
	af = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if af == 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+288))
	K = aX
	L = af - 1
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	ah = base.B2i32(ag == l0)
	if ag == l0 {
		r = ah
		goto j
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto ah
	}
	r = ah
	goto j
ag:
	ak = 0
	goto af
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ay != 0 {
		az = ay
		goto T
	}
	d = 0
	goto b
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = a4
	goto Q
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a5 != 1 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if a6 != 0 {
		goto h
	}
	goto P
R:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a7&1 != 0 {
		goto ai
	}
	au = k
aj:
	t = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(t == l0)
	if t == l0 {
		u = av
		goto k
	}
	if t != 0 {
		au = t
		goto aj
	}
	u = av
k:
	aw = u
ak:
	if aw == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ax = a9
	goto S
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if ar == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+288))
	O = a8
	P = ar - 1
am:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	at = base.B2i32(as == l0)
	if as == l0 {
		u = at
		goto k
	}
	if P != 0 {
		O = O + 4
		P = P - 1
		goto am
	}
	u = at
	goto k
al:
	aw = 0
	goto ak
o:
	v = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if bj&4 == v {
		d = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bk&64 != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = bl - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto r
	}
	Fn9443(m, w)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
r:
	if b == 25639048 {
		goto an
	}
	Fn9443(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = v
	goto b
K:
	Fn11582(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto o
L:
	d = b
	goto b
an:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aD
	*(*int32)(unsafe.Add(a, _consts[82])) = aD
	d = v
	goto b
}
func Fn12139(m *base.Module, l0 int32) int64 {
	a := m.M
	var X, b, Y, w, Z, aa, ab, x, y, ac, z, ad, ae, c, af, h int32
	var A, ag, ah, ai, B, aj, C, ak, D, E, i, al, am, F, p, d int32
	var e, j, G, an, ao, ap, H, aq, I, ar, J, K, k, as, at, L int32
	var q, l, N, au, O, av, n, aw, r, P, ax, ay, s, Q, az, f int32
	var aA, R, aB, t, aC, S, aD, aE, g, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, T, o, aO, u, U, aP, aQ, v, V, W int32
	var aR int64
	_, _, _ = aD, aG, aM
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	if Y == 0 {
		goto i
	}
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab != 8 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	if x != 0 {
		goto k
	}
	y = Fn9467(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = y
	z = 0
	Fn11260(m, y, 8, z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
	c = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(af)+8))
	A = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag&4 != 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+(ak|h)<<2)))
	if D == -1 {
		p = A
		goto c
	}
	E = D
n:
	i = E + C
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al != h {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am != 0 {
		goto e
	}
	d = i
f:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&4 != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+(ar|j)<<2)))
	if J == -1 {
		q = G
		goto d
	}
	K = J
p:
	k = K + I
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if as != j {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if at != 0 {
		goto g
	}
	l = k
h:
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = au + 1
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	if n == aw {
		goto q
	}
	s = n
	Q = O
r:
	*(*int32)(unsafe.Add(a, _consts[86])) = s + 1
	*(*int32)(unsafe.Add(a, uint32(Q+s<<2))) = av
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	W = az
s:
	aR = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	m.G0 = b + 16
	return base.I64_extend_i32_u(W) | aR<<32
i:
	w = Fn9467(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = w
	Fn11260(m, w, 8, 8746, 0)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto j
	}
a:
	return 0
b:
	f = Fn9464(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if R&65280 != 0 {
		goto t
	}
u:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	aD = 25697032
	aE = *(*int32)(unsafe.Add(a, _consts[89]))
	g = aE + S
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	aF = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aG = Fn11307(m, aF, g, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aI == 8 {
		goto v
	}
w:
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	aO = *(*int32)(unsafe.Add(a, _consts[87]))
	if o == aO {
		goto x
	}
	v = o
	V = T
y:
	*(*int32)(unsafe.Add(a, _consts[86])) = v + 1
	*(*int32)(unsafe.Add(a, uint32(V+v<<2))) = g
	W = g
	goto s
k:
	c = x
	goto l
c:
	d = p
	goto f
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) < uint32(ah) {
		goto z
	}
A:
	d = 0
	goto f
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ai + h<<4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aj != 0 {
		p = B
		goto c
	}
	goto A
B:
	p = A
	goto c
e:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != -1 {
		E = F
		goto n
	}
	goto B
d:
	l = q
	goto h
o:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) < uint32(ao) {
		goto C
	}
D:
	l = 0
	goto h
C:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = ap + j<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aq != 0 {
		q = H
		goto d
	}
	goto D
E:
	q = G
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != -1 {
		K = L
		goto p
	}
	goto E
q:
	if n != 0 {
		goto F
	}
	r = 16
G:
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	P = Fn9495(m, O, r, 4, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	s = ay
	Q = P
	goto r
F:
	r = n << 1
	goto G
t:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aM = Fn11310(m, aJ, aL, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
x:
	if o != 0 {
		goto H
	}
	u = 16
I:
	*(*int32)(unsafe.Add(a, _consts[87])) = u
	U = Fn9495(m, T, u, 4, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = U
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	v = aQ
	V = U
	goto y
H:
	u = o << 1
	goto I
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, g, Q, R, S, T, U, V, W, X, j, k, Y, l, n int32
	var Z, aa, ab, ac, ad, ae, o, h, p, q, r, af, ag, s, t, u int32
	var ah, ai, aj, v, w, x, y, f, z, A, b, c, ak, al, am, an int32
	var ao, i, B, C, ap, aq, D, E, F, ar, as, at, G, H, I, J int32
	var K, L, d, e, N, au, av, aw int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto i
	}
	if l0 == g {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = Fn28015(m, S, T)
	a = m.M
	if U != 0 {
		goto d
	}
c:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != W {
		goto a
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(X)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 0 {
		goto j
	}
	if l2 == j {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aa + 1
e:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(ab)
l:
	aw = m.G0
	m.G0 = aw + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto l
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(ae)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = h >> 8
	q = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if h&1 != 0 {
		goto m
	}
	s = p
n:
	t = 2
	if h&t != 0 {
		goto o
	}
	u = t
p:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, r, l1, l2, s+l3, u, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	w = v | ad
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	y = x | ac
	if uint32(o) < 2 {
		d = y
		e = w
		goto b
	}
	f = l0 + 24
	z = v
	A = x
	b = y
	c = w
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if ak != 0 {
		d = b
		e = c
		goto b
	}
	if z&1 != 0 {
		goto r
	}
	if A&1 == 0 {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if an&1 == 0 {
		d = b
		e = c
		goto b
	}
g:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(ao)
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = i >> 8
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if i&1 != 0 {
		goto s
	}
	D = B
t:
	E = 2
	if i&E != 0 {
		goto u
	}
	F = E
v:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, l1, l2, D+l3, F, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	H = 1
	I = (G | b) & H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	K = (J | c) & H
	L = f + 8
	if uint32(L) < uint32(q+o<<3) {
		f = L
		z = J
		A = G
		b = I
		c = K
		goto q
	}
	d = I
	e = K
b:
	N = 1
	au = d & N
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(au)
	av = e & N
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(av)
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q == R {
		goto c
	}
	goto d
j:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != k {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Y == 1 {
		goto e
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l == 2 {
		goto w
	}
	n = l
x:
	if n != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Z == 1 {
		goto e
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	n = l4
	goto x
m:
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+p)))
	s = ag
	goto n
o:
	u = l4
	goto p
f:
	return
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if al == 1 {
		d = b
		e = c
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&2 != 0 {
		goto g
	}
	d = b
	e = c
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+B)))
	D = aq
	goto t
u:
	F = l4
	goto v
}
func Fn12331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, L, f, c, N, O, y, o, z, p, q, A, B, r, C, s int32
	var D, E, h, g, i, F, t, G, j, u, H, I, J, P, v, w int32
	var x, K, Q, R, a, k, l, S, n, T, d int32
	e = 0
	L = m.G0
	f = L - 32
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == e {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if N != 38 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if O != 35 {
		goto f
	}
	y = c + 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if o == 59 {
		goto i
	}
	if o != 120 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if E == 59 {
		goto k
	}
	h = e
	g = E
	i = c + 3
l:
	F = 255
	t = g & F
	G = 48
	if uint32((g-G)&F) <= 9 {
		j = t + h<<4 - G
		goto g
	}
	if uint32((g-97)&255) <= 5 {
		j = h<<4 + t - 87
		goto g
	}
	if 5 < uint32((g-65)&255) {
		goto m
	}
	j = h<<4 + t - 55
g:
	if 1114112 <= j {
		goto n
	}
	u = j
o:
	H = i + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if I != 59 {
		h = u
		g = I
		i = H
		goto l
	}
	a = u
	k = i + 2
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	if 1114112 <= a {
		goto p
	}
	if a <= 255 {
		goto q
	}
	if uint32(a-65536) < 4294957056 {
		goto r
	}
	if 8190 <= uint32(a-57344) {
		goto d
	}
	d = a
a:
	m.G0 = f + 32
	return d
h:
	d = e
	goto a
f:
	Fn12396(m, l0, 8, 0)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = e
	goto a
m:
	K = 0
	Fn12396(m, l0, 6, K)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	a = K
	k = i
	goto c
e:
	a = v
	k = w + x
	goto c
i:
	v = e
	w = 1
	x = y
	goto e
s:
	J = 0
	Fn12396(m, l0, 7, J)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	v = J
	w = 0
	x = q
	goto e
j:
	z = e
	p = o
	q = y
t:
	if 9 < uint32((p-48)&255) {
		goto s
	}
	A = 1114112
	B = z*10 + p&255 - 48
	if A <= B {
		goto u
	}
	r = B
v:
	C = 1
	s = q + C
	D = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if D != 59 {
		z = r
		p = D
		q = s
		goto t
	}
	v = r
	w = C
	x = s
	goto e
u:
	r = A
	goto v
k:
	a = e
	k = c + 4
	goto c
n:
	u = 1114112
	goto o
b:
	return 0
p:
	*(*int32)(unsafe.Add(b, uint32(f))) = a
	l = 0
	Fn12393(m, l0, 1, 9, 3, l, l, l, a, 9309298, f)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	d = l
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = a
	n = 0
	Fn12393(m, l0, 1, 9, 3, n, n, n, a, 9326600, f+16)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = n
	goto a
q:
	if 31 < a {
		goto w
	}
	if 13 < uint32(a) {
		goto d
	}
	if int32(1)<<(uint(a)%32)&9728 == 0 {
		goto d
	}
	d = a
	goto a
w:
	d = a
	goto a
r:
	d = a
	goto a
}
func Fn12753(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, i, w, j, x, f, y, k, l, c, z, g, n int32
	var A, o, B, C, p, D, E, q, F, d, G, h, H int32
	var e, r, s int64
	Fn12462(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, 520)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	base.MemoryFill(m, b, int32(0), int32(520))
	i = Fn12218(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto f
	}
	k = j
g:
	l = 0
	base.MemoryFill(m, k, l, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == l {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8804
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8809
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8825
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8821
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8819
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8818
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8817
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8816
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8815
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967296
	n = 8802
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8801
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8823
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8822
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8834
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	A = *(*int32)(unsafe.Add(a, _consts[90]))
	o = m.T0[A].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = r
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	p = m.T0[C].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	q = m.T0[E].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 10
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8799
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8800
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b
	h = b + 72
	if h != 0 {
		goto h
	}
i:
	return b
b:
	Fn12422(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	f = m.T0[x].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	k = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
}
func Fn12983(m *base.Module, l0 int32) {
	a := m.M
	var f, u, v, g, w, h, x, i, y, j, z, k, A, l, B, n int32
	var C, o, D, b, E, c, p, F, G, H, q, I, r, J, K, L int32
	var N, d, s, O, P, e, t, Q, R, S, T, U, V, W int32
	f = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < f {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	W = m.G0
	m.G0 = W + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		goto q
	}
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n != 0 {
		goto s
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto u
	}
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b != 0 {
		goto w
	}
x:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = s
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto y
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn12220(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
g:
	Fn12287(m, g, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	return
i:
	Fn12287(m, h, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	Fn12287(m, i, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
m:
	Fn12287(m, j, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto n
o:
	Fn12287(m, k, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	Fn12287(m, l, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto r
s:
	Fn12287(m, n, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto t
u:
	Fn12287(m, o, 8902)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto v
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < E {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto B
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto x
z:
	c = 0
	p = f
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+c)))
	Fn12985(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = p + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q < I {
		c = c + 4
		p = q
		goto C
	}
	goto A
B:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[J].(func(*base.Module, int32))(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12985(m *base.Module, l0 int32) {
	a := m.M
	var e, n, b, f, o, p, q, r, g, s, c, h, t, u, v, w int32
	var i, d, j, x, y, z, k, A, B, l, C, D, E int32
	if l0 != 0 {
		goto g
	}
h:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto b
	}
	Fn12986(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto c
	}
	Fn12986(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto m
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto e
	}
	Fn12484(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto f
	}
	Fn12983(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto h
	}
a:
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto l
m:
	d = i
n:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto n
	}
	goto d
	goto d
}
func Fn13603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, S, d, u, b, T, U, V, v, W, X, w, e, j, f, k int32
	var x, y, Y, z, g, Z, A, aa, ab, B, C, D, h, l, E, ac int32
	var ad, F, G, ae, n, H, c, o, I, J, K, L, af, p, ag, N int32
	var ah, O, ai, q, r, i, P, Q, aj, ak, s, al, R, am, an, ao int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(t)+608))
	if S != 0 {
		goto d
	}
e:
	return 1
d:
	d = Fn28022(m, l0)
	a = m.M
	u = d + (l3+l5)<<1 + 3
	b = Fn15905(m, u, 8988676, 7278)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
h:
	X = 32
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(X)
	w = l3 & 62
	e = l2
	j = d
i:
	f = j + b
	k = 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	y = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&y)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(Y)
	z = 1
	g = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32)))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A&y)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32)))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(ab)
	B = j + g
	C = e + k
	D = w - k
	if D != 0 {
		w = D
		e = C
		j = B
		goto i
	}
	h = B + b
	l = h + 1
	if l3&1 == 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(ad)
	F = l
	G = h + 3
k:
	ae = 32
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
	n = F + 3
	if l5 == 0 {
		s = n
		goto b
	}
	H = 0
	if l5 != 1 {
		goto l
	}
	i = n
	P = H
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+l4))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q&15)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>4))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ak)
	s = i + 2
b:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(al)
	R = *(*int32)(unsafe.Add(a, uint32(t)+608))
	if R != 0 {
		goto n
	}
c:
	Fn15910(m, b, u, 8988676, 7301)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto e
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8988676, 7279, 8459182)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l1, 80, 524303, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
g:
	base.MemoryCopy(m, b, l0, d)
	goto h
j:
	F = h - 1
	G = l
	goto k
l:
	c = n
	o = H
o:
	I = 1
	J = o + l4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(K&L)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c+I))) = uint8(af)
	p = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32)))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(N&L)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(ah)
	O = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(p)%32)))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(ai)
	q = c + p
	r = o + O
	if l5&-2 != r {
		c = q
		o = r
		goto o
	}
	if l5&1 == 0 {
		s = q
		goto b
	}
	i = q
	P = r
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.T0[R].(func(*base.Module, int32, int32))(m, am, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, G, H, i, I, J, j, K, u, L, k, N, O, e, P int32
	var c, v, l, f, Q, R, w, S, x, y, b, g, n, o, T, U int32
	var z, V, W, A, B, C, h, p, d, D, E, X, Y, Z, F, aa int32
	var ab, ac int32
	var q, r int64
	s = 0
	if uint32(l1) < 2 {
		goto h
	}
	t = s
i:
	if t != 0 {
		c = s
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto j
	}
	i = 12
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = G + (i + I) + base.B2i32(J == 772)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if K&2 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if u == 0 {
		e = j + 1104
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	k = 0
	N = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, 15, k, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	e = j + 1104
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if P&8 != 0 {
		c = e
		goto c
	}
	c = e + i + 80
c:
	v = 0
	if l1 == v {
		h = v
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 != 0 {
		goto l
	}
	f = c
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != Q {
		goto n
	}
	if l != 0 {
		x = l
		goto o
	}
p:
	w = Fn15905(m, f, 8980751, 196)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	x = w
o:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	y = 1
	if l1 == y {
		h = y
		goto b
	}
	b = l0 + 96
	g = 1
q:
	n = b - 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != T {
		goto r
	}
	if o != 0 {
		A = o
		goto g
	}
s:
	z = Fn15905(m, c, 8980751, 196)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		A = z
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(g) <= uint32(W) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = g
f:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8980751, 205, 8609522)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 524303)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
h:
	t = l2
	goto i
j:
	i = 21
	goto k
d:
	e = j + 80
	goto e
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(h) < uint32(p) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = l1
	return 1
l:
	f = l2
	goto m
n:
	Fn15908(m, l, 8980751, 190)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto p
v:
	h = l1
	goto b
g:
	B = 4
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b-B))) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int64)(unsafe.Add(a, uint32(b+B))) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	C = g + 1
	if l1 != C {
		b = b + 28
		g = C
		goto q
	}
	goto v
r:
	Fn15908(m, o, 8980751, 190)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto s
t:
	d = p*28 + l0 + 32
	D = p
w:
	E = d + 20
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn15908(m, Y, 8980751, 136)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = D - 1
	if uint32(h) < uint32(F) {
		d = d - 28
		D = F
		goto w
	}
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto y
}
func Fn13945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, d, u, e, O, P, f, Q, v, R, S, k, T, U, V, w int32
	var b, W, X, l, Y, h, Z, x, aa, ab, y, ac, ad, n, ae, o int32
	var af, ag, ah, z, ai, aj, ak, A, B, al, am, an, ao, C, ap, aq int32
	var ar, D, as, E, p, at, i, au, g, j, F, G, av, H, aw, I int32
	var ax, ay, q, r, s, J, az, aA, K, L, t, c int32
	N = m.G0
	d = N - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f = O<<8 | P
	if u-2 != f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	v = e + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + f
	if f != 0 {
		goto g
	}
d:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8979220, 121, 8824876)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 50, 110, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = k
b:
	m.G0 = d + 16
	return c
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != 0 {
		goto e
	}
	if uint32(f) < 3 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	b = V | w<<8
	if f-3 == b {
		goto h
	}
e:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8979220, 139, 8824876)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 50, 110, l, l)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = l
		goto b
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	h = e + 5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Z != 0 {
		goto i
	}
j:
	if w != 0 {
		goto k
	}
	o = 0
	af = Fn28008(m, h, o, b)
	a = m.M
	if af != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	Fn15908(m, aj, 8979220, 162)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = 0
	A = d + 4
	B = l0 + 2092
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn15908(m, al, 8745505, 516)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = Fn15920(m, an, ao, 8745505, 519)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto m
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = E
	c = E
	goto b
c:
	p = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	i = *(*int32)(unsafe.Add(a, uint32(at)+736))
	if i == p {
		t = p
		goto f
	}
	au = Fn28022(m, i)
	a = m.M
	if au != b {
		t = p
		goto f
	}
	g = 0
	if b == g {
		goto n
	}
	if b != 1 {
		goto o
	}
	s = g
	J = g
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i+s))))
	K = J | (az ^ aA)
q:
	L = K
r:
	t = base.B2i32(L == 0)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = t
	c = 1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+116))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+40)))
	if ab&8 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 772 {
		goto c
	}
	if y == 65536 {
		goto c
	}
	goto j
k:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8979220, 149, 8824876)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 112, 110, n, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = n
	goto b
l:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8979220, 154, 8824876)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 112, 110, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = o
	goto b
m:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8979220, 165, 8824876)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = o
	goto b
n:
	L = 0
	goto r
o:
	j = g
	F = g
s:
	G = h + j
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = i + j
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G+I))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	q = F | (av ^ aw) | (ax ^ ay)
	r = j + 2
	if b&-2 != r {
		j = r
		F = q
		goto s
	}
	if b&1 == 0 {
		K = q
		goto q
	}
	s = r
	J = q
	goto p
}
func Fn14293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, T, b, g, q, y, z, r, c, A, B, C, D, U, k, E int32
	var s, t, u, F, v, V, f, h, W, G, X, Y, w, H, i, I int32
	var Z, aa, l, j, n, J, K, L, ab, N, O, o, P, d, ac, Q int32
	var x, ad, R, S, p int32
	_ = X
	e = 0
	T = m.G0
	b = T - 336
	m.G0 = b
	if e < l3 {
		goto d
	}
	g = e
e:
	if 64 <= g {
		goto f
	}
	q = g
g:
	y = 6
	if y <= g {
		goto h
	}
	z = g
i:
	r = q - z + 3
	c = 16 - int32(uint32(r)>>2)
	A = base.I32_div_s(l2, c)
	B = A + base.B2i32(A*c < l2)
	if B <= 0 {
		p = e
		goto a
	}
	C = 1
	if c <= C {
		goto j
	}
	D = c
k:
	U = base.B2i32(63 < uint32(r))
	k = l1
	E = e
	s = 1
	t = e
	u = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	F = c * t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	v = Fn14337(m, b+32, 289, 9299358, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v < 0 {
		goto m
	}
	if U == 0 {
		goto n
	}
	i = v
o:
	if uint32(i-290) <= 4294967292 {
		goto p
	}
	l = i
q:
	if 63 < uint32(r) {
		d = l
		goto c
	}
	if l2 <= F {
		d = l
		goto c
	}
	j = l
	n = 0
r:
	if j&-2 != 288 {
		goto s
	}
	o = j
t:
	P = n + 1
	if c <= P {
		d = o
		goto c
	}
	if n+s < l2 {
		j = o
		n = P
		goto r
	}
	d = o
c:
	if d&-2 != 288 {
		goto u
	}
	Q = d
v:
	x = Fn14294(m, b+32, Q, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if x < 0 {
		goto w
	}
	R = x + E
	S = t + 1
	if S != B {
		k = k + c
		E = R
		s = c + s
		t = S
		u = c + u
		goto l
	}
	p = R
a:
	m.G0 = b + 336
	return p
d:
	g = l3
	goto e
f:
	q = 64
	goto g
h:
	z = y
	goto i
j:
	D = C
	goto k
b:
	return 0
m:
	p = -1
	goto a
n:
	f = v
	h = 0
x:
	if uint32(f-290) <= 4294967291 {
		goto y
	}
	w = f
z:
	H = h + 1
	if D != H {
		f = w
		h = H
		goto x
	}
	i = w
	goto o
y:
	if l2 <= h+u {
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	if h == 7 {
		goto B
	}
	G = 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = Fn14337(m, b+32+f, 4, 8990515, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
D:
	w = f + 3
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b+32+f))) = 2105376
	goto D
B:
	G = 45
	goto C
p:
	I = b + 32 + i
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aa)
	l = i + 2
	goto q
s:
	J = j + 1
	K = 32
	L = b + K
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(ab)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if 95 <= uint32((N-K)&255) {
		goto E
	}
	O = N
F:
	*(*uint8)(unsafe.Add(a, uint32(L+j))) = uint8(O)
	o = J
	goto t
E:
	O = 46
	goto F
u:
	ac = 10
	*(*uint16)(unsafe.Add(a, uint32(b+32+d))) = uint16(ac)
	Q = d + 1
	goto v
w:
	p = x
	goto a
}
func Fn14401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, O, b, P, Q, h, i, j, z, e, k, l, A, R, n, S int32
	var o, B, C, D, T, E, f, g, p, q, r, s, F, t, d, u int32
	var v, c, w, G, H, U, V, W, X, x, I, J, K, Y, L, N int32
	y = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	P = Fn14412(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	if P != 0 {
		h = int32(1) << (uint(l4) % 32)
		if uint32(l4) <= 3 {
			if l1 <= 0 {
			} else {
				i = l2
				j = y
				for {
					z = 0
					e = i
					k = l3
					l = z
					A = z
					for {
						R = *(*int32)(unsafe.Add(a, uint32(e)))
						if k != 0 {
							n = 0
						} else {
							n = -1
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
						S = *(*int32)(unsafe.Add(a, uint32(e+4)))
						if l|1 == l3 {
							o = -1
						} else {
							o = 0
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
						B = S&o | (R&n | A)
						C = 2
						D = l + C
						if D != h {
							e = e + 8
							k = k - C
							l = D
							A = B
							continue
						}
						break
						break
					}
					T = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(T+j<<2))) = B
					E = j + 1
					if E != l1 {
						i = i + h<<2
						j = E
						continue
					}
					break
					break
				}
			}
		} else {
			if l1 <= 0 {
			} else {
				f = l4 - 2
				g = l3 >> (uint(f) % 32)
				if g != 0 {
					p = 0
				} else {
					p = -1
				}
				if g == 3 {
					q = -1
				} else {
					q = 0
				}
				if g == 2 {
					r = -1
				} else {
					r = 0
				}
				if g == 1 {
					s = -1
				} else {
					s = 0
				}
				F = 1
				t = F << (uint(f) % 32)
				d = 2
				u = l2
				v = y
				for {
					c = u
					w = (t - F) & l3
					G = 0
					H = t
					for {
						U = *(*int32)(unsafe.Add(a, uint32(c)))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
						V = *(*int32)(unsafe.Add(a, uint32(c+t<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
						W = *(*int32)(unsafe.Add(a, uint32(c+d<<(uint(f)%32)<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
						X = *(*int32)(unsafe.Add(a, uint32(c+int32(3)<<(uint(f)%32)<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
						if w != 0 {
							x = 0
						} else {
							x = -1
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
						I = x&(X&q|(W&r|(s&V|U&p))) | G
						J = 1
						K = H - J
						if K != 0 {
							c = c + 4
							w = w - J
							G = I
							H = K
							continue
						}
						break
						break
					}
					Y = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(Y+v<<2))) = I
					L = v + 1
					if L != l1 {
						u = u + h<<(uint(d)%32)
						v = L
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		N = 1
	} else {
		N = 0
	}
	m.G0 = b + 16
	return N
}
func Fn14736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b7, b8, j, b9, g, ca, h, r, s, t, cb, aL, cc, u, k int32
	var aM, aN, aO, v, aP, aQ, w, x, aR, aS, y, z, aT, A, B, aU int32
	var C, D, aV, aW, aX, aY, aZ, a0, a1, a2, cd, E, a3, a4, F, a5 int32
	var G, H, a6, I, J, a7, K, L, a8, a9, N, d, i, O, P, Q int32
	var ce, ba, cf, R, l, bb, bc, bd, S, be, bf, T, U, bg, bh, V int32
	var W, bi, X, Y, bj, Z, aa, bk, bl, bm, bn, bo, bp, bq, br, cg int32
	var ab, bs, bt, ac, bu, ad, ae, bv, af, ag, bw, ah, ai, bx, by, aj int32
	var bz, bA, bB, bC, b, e, ch, ak, ci, al, cj, am, ck, an, cl, ao int32
	var cm, n, cn, co, cp, bD, cq, cr, ap, bE, cs, ct, cu, aq, cv, bF int32
	var cw, bG, cx, bH, cy, bI, cz, bJ, cA, bK, bL, o, f, cB, cC, bM int32
	var cD, cE, ar, bN, cF, cG, cH, as, bO, bP, at, au, av, bQ, bR, bS int32
	var aw, bT, ax, ay, az, aA, bU, bV, bW, aB, bX, aC, bY, c, cI, bZ int32
	var cJ, b0, aD, cK, p, b1, q, aE, aF, b2, b3, cL, cM, aG, aH, aI int32
	var b4, cN, cO, aJ, cP, cQ, b5, b6 int32
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14384(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = s - 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cb&4 != 0 {
		goto o
	}
	if s == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(cd+t<<2)))
	a3 = 0
	a4 = 16
	F = int32(uint32(E) >> (uint(a4) % 32))
	if F != 0 {
		goto q
	}
	a5 = a3
r:
	if F != 0 {
		goto s
	}
	G = E
t:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto u
	}
	a6 = 0
v:
	if H != 0 {
		goto w
	}
	I = G
x:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto y
	}
	a7 = 0
z:
	if J != 0 {
		goto A
	}
	K = I
B:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto C
	}
	a8 = 0
D:
	if L != 0 {
		goto E
	}
	a9 = K
F:
	N = t<<5 | base.B2i32(E != a3) | a5 | a6 | a7 | a8 + base.B2i32(1 < uint32(a9))
d:
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = P - 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ce&4 != 0 {
		goto G
	}
	if P == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(cg+Q<<2)))
	bs = 0
	bt = 16
	ac = int32(uint32(ab) >> (uint(bt) % 32))
	if ac != 0 {
		goto I
	}
	bu = bs
J:
	if ac != 0 {
		goto K
	}
	ad = ab
L:
	ae = int32(uint32(ad) >> 8)
	if ae != 0 {
		goto M
	}
	bv = 0
N:
	if ae != 0 {
		goto O
	}
	af = ad
P:
	ag = int32(uint32(af) >> 4)
	if ag != 0 {
		goto Q
	}
	bw = 0
R:
	if ag != 0 {
		goto S
	}
	ah = af
T:
	ai = int32(uint32(ah) >> 2)
	if ai != 0 {
		goto U
	}
	bx = 0
V:
	if ai != 0 {
		goto W
	}
	by = ah
X:
	aj = Q<<5 | base.B2i32(ab != bs) | bu | bv | bw | bx + base.B2i32(1 < uint32(by))
e:
	bz = 7
	bA = 8
	bB = base.I32_div_s(aj+bz, bA)
	bC = base.I32_div_s(N+bz, bA)
	if bC < bB {
		goto Y
	}
	b = bC
Z:
	e = Fn15810(m, 6, b, 8985967, 3114)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	ak = Fn14386(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ak == 0 {
		c = d
		goto a
	}
	al = Fn14386(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if al == 0 {
		c = d
		goto a
	}
	am = Fn14386(m, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if am == 0 {
		c = d
		goto a
	}
	an = Fn14386(m, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if an == 0 {
		c = d
		goto a
	}
	ao = Fn14386(m, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if ao == 0 {
		c = d
		goto a
	}
	n = Fn14386(m, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	co = Fn14867(m, l0, ak, al, am, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if co == 0 {
		c = d
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bD == 0 {
		c = d
		goto a
	}
	cq = Fn14874(m, l0, bD, an, ao, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if cq == 0 {
		c = d
		goto a
	}
	ap = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE == ap {
		aq = ap
		goto f
	}
	cs = Fn14411(m, n, bE)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if cs == 0 {
		aq = ap
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = base.B2i32(base.B2i32(cu == 0) == 0)
f:
	if aq == 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto aa
	}
	cv = Fn14419(m, ak, e, b, 0, 1)
	a = m.M
	bF = cv
ab:
	if bF <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ac
	}
	cw = Fn14419(m, al, b+e, b, 0, 1)
	a = m.M
	bG = cw
ad:
	if bG <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ae
	}
	cx = Fn14419(m, am, e+b<<1, b, 0, 1)
	a = m.M
	bH = cx
af:
	if bH <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ag
	}
	cy = Fn14419(m, an, e+b*3, b, 0, 1)
	a = m.M
	bI = cy
ah:
	if bI <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ai
	}
	cz = Fn14419(m, ao, e+b<<2, b, 0, 1)
	a = m.M
	bJ = cz
aj:
	if bJ <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ak
	}
	cA = Fn14419(m, n, e+b*5, b, 0, 1)
	a = m.M
	bK = cA
al:
	if bK <= 0 {
		c = d
		goto a
	}
	bL = b * 6
	o = -1312
am:
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != b8 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != cC {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	if base.B2i32(aK <= 0)|base.B2i32(aK == bM) == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cE == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bN == 1 {
		goto an
	}
ao:
	as = base.B2i32(ar|bN == 0)
h:
	if as == 0 {
		goto c
	}
g:
	bO = f + 16
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bP == 0 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if bP != j {
		goto c
	}
	at = 0
	if j == at {
		ax = at
		goto j
	}
	au = bO
	av = b9
	bQ = j
ap:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bR == bS {
		goto aq
	}
	ax = bR - bS
j:
	if ax != 0 {
		goto c
	}
i:
	ay = 0
	if bL == ay {
		aC = ay
		goto k
	}
	az = e
	aA = bO + cD
	bU = bL
ar:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bV == bW {
		goto as
	}
	aC = bV - bW
k:
	if aC == 0 {
		c = bM
		goto a
	}
c:
	bY = o + 16
	if bY != 0 {
		o = bY
		goto am
	}
	c = 0
a:
	Fn15908(m, e, 8985967, 3175)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if l1 != 0 {
		goto at
	}
l:
	return c
b:
	return 0
o:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aL {
		goto au
	}
	a1 = r
av:
	if s != 0 {
		goto aw
	}
	a2 = 0
ax:
	N = a2
	goto d
au:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	u = cc
	k = t
	aM = r
	aN = aL
	aO = r
ay:
	if k != 0 {
		goto az
	}
	v = -1
aA:
	aP = 0
	aQ = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(aQ) % 32))
	if x != 0 {
		goto aB
	}
	aR = aP
aC:
	aS = 0
	if x != 0 {
		goto aD
	}
	y = w
aE:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto aF
	}
	aT = aS
aG:
	if z != 0 {
		goto aH
	}
	A = y
aI:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto aJ
	}
	aU = 0
aK:
	if B != 0 {
		goto aL
	}
	C = A
aM:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto aN
	}
	aV = 0
aO:
	if D != 0 {
		goto aP
	}
	aW = C
aQ:
	if k != 0 {
		goto aR
	}
	aX = aR | base.B2i32(w != aS) | aT | aU | aV + base.B2i32(1 < uint32(aW))
aS:
	aY = (v^-1)&32 + aM + aX
	aZ = 1
	a0 = aN - aZ
	if a0 != 0 {
		u = u + 4
		k = k - aZ
		aM = aY
		aN = a0
		aO = v
		goto ay
	}
	a1 = aY
	goto av
az:
	v = aO
	goto aA
aB:
	aR = aQ
	goto aC
aD:
	y = x
	goto aE
aF:
	aT = 8
	goto aG
aH:
	A = z
	goto aI
aJ:
	aU = 4
	goto aK
aL:
	C = B
	goto aM
aN:
	aV = 2
	goto aO
aP:
	aW = D
	goto aQ
aR:
	aX = aP
	goto aS
aw:
	a2 = a1
	goto ax
p:
	N = 0
	goto d
q:
	a5 = a4
	goto r
s:
	G = F
	goto t
u:
	a6 = 8
	goto v
w:
	I = H
	goto x
y:
	a7 = 4
	goto z
A:
	K = J
	goto B
C:
	a8 = 2
	goto D
E:
	a9 = L
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ba {
		goto aT
	}
	bq = O
aU:
	if P != 0 {
		goto aV
	}
	br = 0
aW:
	aj = br
	goto e
aT:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	R = cf
	l = Q
	bb = O
	bc = ba
	bd = O
aX:
	if l != 0 {
		goto aY
	}
	S = -1
aZ:
	be = 0
	bf = 16
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	U = int32(uint32(T) >> (uint(bf) % 32))
	if U != 0 {
		goto a0
	}
	bg = be
a1:
	bh = 0
	if U != 0 {
		goto a2
	}
	V = T
a3:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto a4
	}
	bi = bh
a5:
	if W != 0 {
		goto a6
	}
	X = V
a7:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto a8
	}
	bj = 0
a9:
	if Y != 0 {
		goto ba
	}
	Z = X
bb:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto bc
	}
	bk = 0
bd:
	if aa != 0 {
		goto be
	}
	bl = Z
bf:
	if l != 0 {
		goto bg
	}
	bm = bg | base.B2i32(T != bh) | bi | bj | bk + base.B2i32(1 < uint32(bl))
bh:
	bn = (S^-1)&32 + bb + bm
	bo = 1
	bp = bc - bo
	if bp != 0 {
		R = R + 4
		l = l - bo
		bb = bn
		bc = bp
		bd = S
		goto aX
	}
	bq = bn
	goto aU
aY:
	S = bd
	goto aZ
a0:
	bg = bf
	goto a1
a2:
	V = U
	goto a3
a4:
	bi = 8
	goto a5
a6:
	X = W
	goto a7
a8:
	bj = 4
	goto a9
ba:
	Z = Y
	goto bb
bc:
	bk = 2
	goto bd
be:
	bl = aa
	goto bf
bg:
	bm = be
	goto bh
aV:
	br = bq
	goto aW
H:
	aj = 0
	goto e
I:
	bu = bt
	goto J
K:
	ad = ac
	goto L
M:
	bv = 8
	goto N
O:
	af = ae
	goto P
Q:
	bw = 4
	goto R
S:
	ah = ag
	goto T
U:
	bx = 2
	goto V
W:
	by = ai
	goto X
Y:
	b = bB
	goto Z
aa:
	bF = -1
	goto ab
ac:
	bG = -1
	goto ad
ae:
	bH = -1
	goto af
ag:
	bI = -1
	goto ah
ai:
	bJ = -1
	goto aj
ak:
	bK = -1
	goto al
bi:
	if ar == 0 {
		goto bj
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = base.B2i32(cH == 0)
	goto h
an:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == ar {
		goto bi
	}
	goto ao
bj:
	as = 1
	goto h
aq:
	aw = 1
	bT = bQ - aw
	if bT != 0 {
		au = au + aw
		av = av + aw
		bQ = bT
		goto ap
	}
	ax = at
	goto j
as:
	aB = 1
	bX = bU - aB
	if bX != 0 {
		az = az + aB
		aA = aA + aB
		bU = bX
		goto ar
	}
	aC = ay
	goto k
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bZ != 0 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b0 = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(cK+b0<<2)))
	if uint32(aD) <= uint32(p) {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = aD - p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b1 - q
	aE = 1
	aF = (b1 - aE) & 15
	if q&aE == 0 {
		aG = q
		aH = aF
		goto n
	}
	b2 = 1
	b3 = q - b2
	if aF != 0 {
		aG = b3
		aH = aF - b2
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM
	aG = b3
	aH = 15
n:
	if aD == p+aE {
		goto m
	}
	aI = aH
	b4 = aG
bl:
	if aI == 0 {
		goto bm
	}
	aJ = aI - 1
bn:
	if aJ != 0 {
		goto bo
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cQ
	b5 = 15
bp:
	b6 = b4 - 2
	if b6 != 0 {
		aI = b5
		b4 = b6
		goto bl
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p
	goto l
bk:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ - 1
	goto l
bm:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cO
	aJ = 15
	goto bn
bo:
	b5 = aJ - 1
	goto bp
}
func Fn14750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aU, cz, d, j, cA, L, N, O, cB, aV, cC, P, u, aW, aX, aY int32
	var Q, aZ, a0, R, S, a1, a2, T, U, a3, V, W, a4, X, Y, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, cD, Z, bd, be, aa, bf, ab, ac, bg int32
	var ad, ae, bh, af, ag, bi, bj, ah, cE, n, cF, ai, bk, b, cG, aj int32
	var cH, cI, cJ, cK, ak, cL, h, cM, bl, bm, v, k, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bn, bo, w, c1, c2, bp int32
	var c3, c4, c5, al, am, an, c6, bq, c7, ao, x, br, bs, bt, ap, bu int32
	var bv, aq, ar, bw, bx, as, at, by, au, av, bz, aw, ax, bA, bB, bC int32
	var bD, bE, bF, bG, bH, c8, ay, bI, bJ, az, bK, aA, aB, bL, aC, aD int32
	var bM, aE, aF, bN, bO, q, y, c9, bP, da, bQ, db, bR, aG, dc, c int32
	var bS, bT, z, A, dd, de, o, p, i, aH, bU, aI, bV, r, s, bW int32
	var bX, aJ, bY, bZ, aK, b0, b1, b2, b3, b4, B, df, b5, aL, b6, aM int32
	var b7, aN, b8, b9, ca, cb, cc, C, cd, dg, D, ce, cf, aO, aP, E int32
	var cg, ch, dh, F, ci, cj, di, G, ck, cl, cm, cn, t, co, dj, H int32
	var cp, aQ, aR, I, cq, cr, dk, J, cs, ct, dl, K, cu, cv, cw, l int32
	var cx, cy, dm, dn, aS, do, dp, dq, aT, dr, e, f, g, ds, dt, du int32
	var dv, dw, dx int32
	aU = 0
	cz = m.G0
	d = cz - 240
	m.G0 = d
	j = Fn15082(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = N - 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cB&4 != 0 {
		goto h
	}
	if N == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(cD+O<<2)))
	bd = 0
	be = 16
	aa = int32(uint32(Z) >> (uint(be) % 32))
	if aa != 0 {
		goto j
	}
	bf = bd
k:
	if aa != 0 {
		goto l
	}
	ab = Z
m:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto n
	}
	bg = 0
o:
	if ac != 0 {
		goto p
	}
	ad = ab
q:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto r
	}
	bh = 0
s:
	if ae != 0 {
		goto t
	}
	af = ad
u:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto v
	}
	bi = 0
w:
	if ag != 0 {
		goto x
	}
	bj = af
y:
	ah = O<<5 | base.B2i32(Z != bd) | bf | bg | bh | bi + base.B2i32(1 < uint32(bj))
e:
	cE = base.I32_div_s(ah+7, int32(8))
	n = cE + 1
	if l5 == 0 {
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	ai = cF
A:
	if j == 0 {
		goto B
	}
	b = Fn15905(m, n, 8987290, 319)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	cH = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cH)
	cI = Fn14419(m, l2, d+16, 96, 0, 1)
	a = m.M
	if cI < 0 {
		goto D
	}
	h = Fn15101(m, ai, 9194721, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if h != 0 {
		goto E
	}
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8987290, 338, 8626678)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 3, 120, aT, aT)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = 0
	f = aT
	g = b
b:
	Fn15083(m, j)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn15079(m, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn15910(m, g, n, 8987290, 390)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn15911(m, d+112, 64)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn15911(m, d+176, 64)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn15911(m, d+16, 96)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		m.G0 = d + 240
		return f
	}
a:
	return 0
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aV {
		goto F
	}
	bb = L
G:
	if N != 0 {
		goto H
	}
	bc = 0
I:
	ah = bc
	goto e
F:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = cC
	u = O
	aW = L
	aX = aV
	aY = L
J:
	if u != 0 {
		goto K
	}
	Q = -1
L:
	aZ = 0
	a0 = 16
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = int32(uint32(R) >> (uint(a0) % 32))
	if S != 0 {
		goto M
	}
	a1 = aZ
N:
	a2 = 0
	if S != 0 {
		goto O
	}
	T = R
P:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto Q
	}
	a3 = a2
R:
	if U != 0 {
		goto S
	}
	V = T
T:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto U
	}
	a4 = 0
V:
	if W != 0 {
		goto W
	}
	X = V
X:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto Y
	}
	a5 = 0
Z:
	if Y != 0 {
		goto aa
	}
	a6 = X
ab:
	if u != 0 {
		goto ac
	}
	a7 = a1 | base.B2i32(R != a2) | a3 | a4 | a5 + base.B2i32(1 < uint32(a6))
ad:
	a8 = (Q^-1)&32 + aW + a7
	a9 = 1
	ba = aX - a9
	if ba != 0 {
		P = P + 4
		u = u - a9
		aW = a8
		aX = ba
		aY = Q
		goto J
	}
	bb = a8
	goto G
K:
	Q = aY
	goto L
M:
	a1 = a0
	goto N
O:
	T = S
	goto P
Q:
	a3 = 8
	goto R
S:
	V = U
	goto T
U:
	a4 = 4
	goto V
W:
	X = W
	goto X
Y:
	a5 = 2
	goto Z
aa:
	a6 = Y
	goto ab
ac:
	a7 = aZ
	goto ad
H:
	bc = bb
	goto I
i:
	ah = 0
	goto e
j:
	bf = be
	goto k
l:
	ab = aa
	goto m
n:
	bg = 8
	goto o
p:
	ad = ac
	goto q
r:
	bh = 4
	goto s
t:
	af = ae
	goto u
v:
	bi = 2
	goto w
x:
	bj = ag
	goto y
z:
	ai = 0
	goto A
B:
	bk = 0
	e = bk
	f = bk
	g = aU
	goto b
C:
	aj = 0
	e = aj
	f = aj
	g = aj
	goto b
D:
	Fn15026(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15027(m, 8987290, 332, 8626678)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 3, 117, ak, ak)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = 0
	f = ak
	g = b
	goto b
E:
	bl = aU
ae:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bm)
	if base.B2i32(uint32(n) < 2) == bm {
		goto af
	}
ag:
	c3 = Fn14416(m, b, n, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c5 | 4
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = am - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if c6&4 != 0 {
		goto ai
	}
	if am == 0 {
		goto aj
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(c8+an<<2)))
	bI = 0
	bJ = 16
	az = int32(uint32(ay) >> (uint(bJ) % 32))
	if az != 0 {
		goto ak
	}
	bK = bI
al:
	if az != 0 {
		goto am
	}
	aA = ay
an:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto ao
	}
	bL = 0
ap:
	if aB != 0 {
		goto aq
	}
	aC = aA
ar:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto as
	}
	bM = 0
at:
	if aD != 0 {
		goto au
	}
	aE = aC
av:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto aw
	}
	bN = 0
ax:
	if aF != 0 {
		goto ay
	}
	bO = aE
az:
	q = an<<5 | base.B2i32(ay != bI) | bK | bL | bM | bN + base.B2i32(1 < uint32(bO))
f:
	if q < 0 {
		goto d
	}
	y = int32(uint32(q) >> 5)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c9 <= y {
		goto d
	}
	bP = q & 31
	if bP == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + 1
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = da + y<<2
	db = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = db & int32(int64(bR<<(uint(bP)%32))^int64(bR))
d:
	aG = 0
	dc = m.G0
	c = dc - 16
	if l1 != 0 {
		goto aB
	}
	bS = aG
aC:
	if bS == 0 {
		goto aD
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dd&4 == 0 {
		goto aE
	}
aF:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto aG
	}
	i = p
aH:
	if i <= 0 {
		C = aG
		goto aI
	}
	aH = A
	bU = aG
	aI = z
	bV = i
aJ:
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = r ^ s
	bX = 31
	aJ = (r - s ^ s | bW ^ r) >> (uint(bX) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	bY = -1
	bZ = aJ ^ bY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	aK = (s ^ (r ^ (s - r) | bW)) >> (uint(bX) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	b0 = aK ^ bY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b0
	b1 = 1
	b2 = b0&(aJ|bU&bZ) | aK&b1
	b3 = 4
	b4 = bV - b1
	if b4 != 0 {
		aH = aH + b3
		bU = b2
		aI = aI + b3
		bV = b4
		goto aJ
	}
	C = b2
aI:
	if o <= p {
		t = C
		goto g
	}
	cd = o - i
	if cd&1 != 0 {
		goto aK
	}
	aO = C
	aP = i
aL:
	if cd == 1 {
		t = aO
		goto g
	}
	E = A + aP<<2
	cg = o - aP
	ch = aO
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if dh != 0 {
		goto aN
	}
	F = -1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	ci = -1
	cj = F ^ ci
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	di = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if di != 0 {
		goto aP
	}
	G = ci
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	ck = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = 1
	cm = ck&cl | G&(cj&cl|ch&F)
	cn = cg - 2
	if cn != 0 {
		E = E + 8
		cg = cn
		ch = cm
		goto aM
	}
	t = cm
g:
	if p <= o {
		l = t
		goto c
	}
	co = p - i
	if co&1 != 0 {
		goto aR
	}
	aQ = t
	aR = i
aS:
	if co == 1 {
		l = aQ
		goto c
	}
	I = z + aR<<2
	cq = p - aR
	cr = aQ
aT:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if dk != 0 {
		goto aU
	}
	J = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	cs = -1
	ct = J ^ cs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	dl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dl != 0 {
		goto aW
	}
	K = cs
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	cu = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	cv = cu | K&(ct|cr&J)
	cw = cq - 2
	if cw != 0 {
		I = I + 8
		cq = cw
		cr = cv
		goto aT
	}
	l = cv
c:
	cx = l
aY:
	if cx < 0 {
		goto aZ
	}
	cy = bl + 1
	if cy != 64 {
		bl = cy
		goto ae
	}
	Fn15026(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn15027(m, 8987290, 385, 8626678)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aS = 0
	Fn15028(m, 3, 786691, aS, aS)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e = h
	f = aS
	g = b
	goto b
af:
	v = 1
a0:
	k = 0
	cN = Fn16356(m, ai, d+176, 64, k)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN <= 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cP = Fn15089(m, j, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cR = Fn15090(m, j, d+15, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cT = Fn15090(m, j, d+16, 96)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cV = Fn15090(m, j, l3, l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cX = Fn15090(m, j, d+176, 64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cZ = Fn15092(m, j, d+112, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	bn = 64
	bo = n - v
	if uint32(bn) <= uint32(bo) {
		goto a1
	}
	w = bo
a2:
	if w != 0 {
		goto a3
	}
a4:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	c2 = c1 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(c2)
	bp = w + v
	if uint32(bp) < uint32(n) {
		v = bp
		goto a0
	}
	goto ag
a1:
	w = bn
	goto a2
a3:
	base.MemoryCopy(m, b+v, d+112, w)
	goto a4
ah:
	e = h
	f = 0
	g = b
	goto b
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bq {
		goto a5
	}
	bG = al
a6:
	if am != 0 {
		goto a7
	}
	bH = 0
a8:
	q = bH
	goto f
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = c7
	x = an
	br = al
	bs = bq
	bt = al
a9:
	if x != 0 {
		goto ba
	}
	ap = -1
bb:
	bu = 0
	bv = 16
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ar = int32(uint32(aq) >> (uint(bv) % 32))
	if ar != 0 {
		goto bc
	}
	bw = bu
bd:
	bx = 0
	if ar != 0 {
		goto be
	}
	as = aq
bf:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto bg
	}
	by = bx
bh:
	if at != 0 {
		goto bi
	}
	au = as
bj:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto bk
	}
	bz = 0
bl:
	if av != 0 {
		goto bm
	}
	aw = au
bn:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto bo
	}
	bA = 0
bp:
	if ax != 0 {
		goto bq
	}
	bB = aw
br:
	if x != 0 {
		goto bs
	}
	bC = bw | base.B2i32(aq != bx) | by | bz | bA + base.B2i32(1 < uint32(bB))
bt:
	bD = (ap^-1)&32 + br + bC
	bE = 1
	bF = bs - bE
	if bF != 0 {
		ao = ao + 4
		x = x - bE
		br = bD
		bs = bF
		bt = ap
		goto a9
	}
	bG = bD
	goto a6
ba:
	ap = bt
	goto bb
bc:
	bw = bv
	goto bd
be:
	as = ar
	goto bf
bg:
	by = 8
	goto bh
bi:
	au = at
	goto bj
bk:
	bz = 4
	goto bl
bm:
	aw = av
	goto bn
bo:
	bA = 2
	goto bp
bq:
	bB = ax
	goto br
bs:
	bC = bu
	goto bt
a7:
	bH = bG
	goto a8
aj:
	q = 0
	goto f
ak:
	bK = bJ
	goto al
am:
	aA = az
	goto an
ao:
	bL = 8
	goto ap
aq:
	aC = aB
	goto ar
as:
	bM = 4
	goto at
au:
	aE = aD
	goto av
aw:
	bN = 2
	goto ax
ay:
	bO = aF
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto d
aB:
	bS = l0
	goto aC
aD:
	bT = 0
	cx = base.B2i32(l1 == bT) - base.B2i32(l0 == bT)
	goto aY
bu:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = B - df
	if b5 != 0 {
		l = b5
		goto c
	}
	aL = 0
	if B <= aL {
		l = aL
		goto c
	}
	b6 = B<<2 - 4
	aM = b6 + z
	b7 = B + 1
	aN = A + b6
bv:
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b8 == b9 {
		goto bw
	}
	if uint32(b9) < uint32(b8) {
		goto bx
	}
	cc = -1
by:
	l = cc
	goto c
aE:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if de&4 == 0 {
		goto bu
	}
	goto aF
aG:
	i = o
	goto aH
bw:
	ca = 4
	cb = b7 - 1
	if 2 <= cb {
		aM = aM - ca
		b7 = cb
		aN = aN - ca
		goto bv
	}
	l = aL
	goto c
bx:
	cc = 1
	goto by
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(A+i<<2)))
	if dg != 0 {
		goto bz
	}
	D = -1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	ce = D ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	cf = 1
	aO = ce&cf | D&C
	aP = i + cf
	goto aL
bz:
	D = 0
	goto bA
aN:
	F = 0
	goto aO
aP:
	G = 0
	goto aQ
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(z+i<<2)))
	if dj != 0 {
		goto bB
	}
	H = -1
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	cp = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	aQ = cp | H&t
	aR = i + 1
	goto aS
bB:
	H = 0
	goto bC
aU:
	J = 0
	goto aV
aW:
	K = 0
	goto aX
aZ:
	e = h
	f = 1
	g = b
	goto b
}
func Fn14806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, D, E, r, h, F, k, G, s, H, I, t, J, l int32
	var K, u, L, N, f, v, w, O, g, P, Q, n, o, R, S, x int32
	var T, U, e, V, W, X, Y, p, y, Z, aa, q, ab, ac, ad, ae int32
	var i, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var d, z, au, A, av, aw, ax, ay, B, az, aA, aB, aC, j int32
	c = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	if l1 == c {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto n
	}
	u = -1
	L = Fn15941(m, b, r, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		j = u
		goto c
	}
	f = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G0
	g = O - 32
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = Q
p:
	o = base.B2i32(n == 0)
	R = Fn15948(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = c
		goto b
	}
	if o == 0 {
		goto q
	}
	e = b
r:
	V = Fn15815(m, e, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	X = Fn15815(m, e, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	p = 0
	if g == p {
		q = p
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		q = p
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z - aa
	q = 1
g:
	if q == 0 {
		goto d
	}
	if n == 0 {
		goto h
	}
	ab = Fn15947(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto h
	}
s:
	Fn15955(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = c
b:
	m.G0 = g + 32
	if d == 0 {
		goto i
	}
	z = b + 28
	if z == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	A = 1
u:
	if A == 0 {
		goto i
	}
	av = Fn15947(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
i:
	Fn14500(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15955(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = b + 32
	return j
m:
	D = Fn15944(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = c
		goto f
	}
	j = -1
	goto c
a:
	return 0
n:
	h = Fn14499(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
x:
	Fn14500(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	goto c
w:
	k = 0
	G = m.G0
	s = G - 16
	m.G0 = s
	if h == k {
		l = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	I = H & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	t = Fn15906(m, 20, 8977998, 110)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		l = k
		goto j
	}
	l = 1
j:
	m.G0 = s + 16
	if l != 0 {
		f = h
		goto f
	}
	goto x
o:
	n = 1
	goto p
q:
	x = g + 4
	T = Fn15944(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		d = c
		goto b
	}
	e = x
	goto r
h:
	ad = Fn15949(m, b, 48, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 65535 < uint32(i) {
		d = c
		goto b
	}
	if 256 <= uint32(i) {
		goto y
	}
	if uint32(i) < 128 {
		goto k
	}
	aj = Fn15949(m, b, 129, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto k
	}
	d = c
	goto b
d:
	if o == 0 {
		goto s
	}
	d = c
	goto b
l:
	if o == 0 {
		goto z
	}
A:
	ar = Fn15939(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = base.B2i32(ar != 0)
	goto b
y:
	af = Fn15949(m, b, 130, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		d = c
		goto b
	}
	ah = Fn15949(m, b, base.I64_extend_i32_u(i), 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto l
	}
	d = c
	goto b
k:
	al = Fn15949(m, b, base.I64_extend_i32_u(i), 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto l
	}
	d = c
	goto b
z:
	an = Fn15815(m, b, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = c
		goto b
	}
	ap = Fn15815(m, b, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		d = c
		goto b
	}
	goto A
v:
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + aB
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = aC
	goto c
t:
	A = 0
	goto u
B:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	Fn14500(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, d, e, A, B, f, C, D, g, E, F, h, G, H, k int64
	var I, J, i, K, L, j, N, O, b, c, l, n, o, p, q, r int64
	var s, t, u, v, w, x int64
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = 144115188075855870
	e = y - z + d
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = A - B + d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	g = C - D + d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	h = E - F + d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	k = G - H + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	I = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	i = I - J + d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	j = K - L + d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	N = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	b = 72057594037927935
	c = 56
	l = g&b + int64(uint64(f)>>(uint(c)%64))
	n = h&b + int64(uint64(g)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(l)>>(uint(c)%64)) + n&b
	o = f&b + int64(uint64(e)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l&b + int64(uint64(o)>>(uint(c)%64))
	p = j&b + int64(uint64(i)>>(uint(c)%64))
	q = O - N + d
	r = int64(uint64(j)>>(uint(c)%64)) + q&b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(p)>>(uint(c)%64)) + r&b
	s = int64(uint64(q) >> (uint(c) % 64))
	t = e&b + s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o&b + int64(uint64(t)>>(uint(c)%64))
	u = int64(uint64(r) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u + t&b
	v = s + k
	w = i&b + int64(uint64(v)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p&b + int64(uint64(w)>>(uint(c)%64))
	x = v&b + int64(uint64(h)>>(uint(c)%64)) + u
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w&b + int64(uint64(x)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x&b + int64(uint64(n)>>(uint(c)%64))
	return
}
func Fn15730(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, j, h, V, W, t, X, g, Y, Z, aa, ab, ac, ad, b, u int32
	var v, w, x, d, k, y, c, l, n, o, ae, z, A, af, ag, ah int32
	var B, C, ai, D, aj, E, ak, al, F, am, an, ao, G, H, I, J int32
	var ap, K, aq, L, p, e, ar, N, O, as, P, q, at, r, au, av int32
	var aw, ax, ay, i, az, aA, Q, R, aB, aC, aD, S, aE, s, aF, aG int32
	var aH, aI, T int32
	var f int64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if U&1 != 0 {
		goto l
	}
	T = 1
m:
	return T
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aH = Fn15724(m, l0, -1, aF, 15, aG, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = aH
	goto m
n:
	if l0 == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	if g&2048 != 0 {
		goto p
	}
q:
	if g&49648 != 0 {
		goto r
	}
s:
	if g&1536 != 0 {
		goto t
	}
u:
	if g&6 != 0 {
		goto v
	}
w:
	if g&12288 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == 0 {
		goto d
	}
c:
	ad = m.G0
	b = ad - 192
	m.G0 = b
	base.MemoryFill(m, b+88, int32(0), int32(104))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	u = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto x
	}
	x = -1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	d = b + 48
	k = 23441936
	y = 0
	c = y
	l = y
z:
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	o = -1
	ae = base.B2i32(n == o)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if ae == base.B2i32(z != o) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if A != -1 {
		goto A
	}
B:
	if n == o {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == n {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != z {
		goto b
	}
g:
	B = k + l*40
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if I == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if J != 0 {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	if K == 0 {
		goto H
	}
	aq = Fn15931(m, I, K)
	a = m.M
	if aq == 0 {
		p = B
		goto e
	}
b:
	L = c + 40
	if 3440 != L {
		c = L
		l = l + 1
		goto z
	}
	e = 0
f:
	if e == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = base.B2i32(ar != 0)
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if N != 0 {
		goto J
	}
	O = 10015
K:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	P = as
	q = O
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	at = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 4, e, b+88)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r <= 0 {
		i = r
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av != 2 {
		i = r
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ax = Fn15721(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	i = ax
h:
	if 0 < i {
		goto M
	}
	Q = i
N:
	R = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if R != 0 {
		goto O
	}
i:
	m.G0 = b + 192
	s = Q
j:
	return s
o:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8988734, 1112, 8459019)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 6, 147, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		s = -2
		goto j
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8988734, 1121, 8459019)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 6, 147, S, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = -2
	goto j
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto c
	}
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z != 0 {
		goto c
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != 0 {
		goto c
	}
	goto u
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != 0 {
		goto c
	}
	goto w
x:
	x = w
	goto y
e:
	e = p
	goto f
H:
	p = k + c
	goto e
A:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af&A == 0 {
		goto b
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if C != ai {
		goto b
	}
	p = B
	goto e
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	switch aj {
	case 0, 2:
	default:
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if E == 0 {
		goto k
	}
	ak = Fn15931(m, D, E)
	a = m.M
	if ak != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = 0
	H = al
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	e = k + c
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if F == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = Fn15931(m, am, F)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = ao
	H = 0
	goto P
E:
	e = 0
	goto f
F:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap != J {
		goto b
	}
	goto G
I:
	P = u
	q = 10015
	goto L
J:
	O = N
	goto K
M:
	az = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 5, e, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = az
	goto N
O:
	Fn15908(m, R, 8986034, 719)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn15745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, b, o, d, p, g, h, q, r, s, t, u, c, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, i, U, V, W, j, k, X, Y, Z, aa int32
	var ab, ac, ad, l, ae, e int32
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 48, 8983849, 52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	d = Fn15834(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = n
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	switch v {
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
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	c = c + 8
	goto c
d:
	return e
a:
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g - h
	if h < g {
		e = f
		goto d
	}
	Fn15908(m, 0, 8983849, 169)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, b, 8983849, 172)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn15908(m, d, 8983849, 169)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15908(m, b, 8983849, 172)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8983849, 116, 8696292)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 193, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	c = c + 8
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	c = c + 8
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	c = c + 8
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	c = c + 8
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	c = c + 8
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	c = c + 8
	goto c
p:
	V = Fn16045(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		e = b
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j - k
	if j <= k {
		goto q
	}
f:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8983849, 122, 8696292)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 134, l, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, X, 8983849, 169)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15908(m, b, 8983849, 172)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn15768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, E, i, F, G, j, H, k, I, J, l, K, n, L, N int32
	var o, O, p, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, q, ag, ah, ai, r, aj, s, ak, al, am, f, t int32
	var u, c, an, g, ao, v, ap, aq, ar, e, as, w, at, au, av, x int32
	var aw, y, ax, ay, az, aA, z, aB, aC, A, aD, B, aE, aF, C, aG int32
	var D, aH, aI, b int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
l:
	if l2 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = Fn15967(m, l1, X, 8418422, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = Fn15967(m, l1, ab, 8599056, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		b = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = af
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = Fn15967(m, l1, q, 8418415, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = 0
	if l2 != 0 {
		goto t
	}
	w = e
u:
	at = Fn15967(m, l1, w, 8623400, ar&1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = 1
	if l2 != 0 {
		goto v
	}
	y = e
w:
	ax = Fn15967(m, l1, y, 8768485, int32(uint32(av)>>(uint(x)%32))&x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		b = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 != 0 {
		goto x
	}
	z = e
y:
	aB = Fn15967(m, l1, z, 8412856, int32(uint32(az)>>2)&1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto B
	}
C:
	b = 1
b:
	return b
e:
	if l2 != 0 {
		goto D
	}
	i = d
E:
	F = Fn15970(m, l1, i, 8632053, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = d
		goto b
	}
	goto f
D:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = E
	goto E
a:
	return 0
g:
	if l2 != 0 {
		goto F
	}
	k = d
G:
	I = Fn15970(m, l1, k, 8624217, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = d
		goto b
	}
	goto h
F:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = H
	goto G
i:
	if l2 != 0 {
		goto H
	}
	n = d
I:
	L = Fn15970(m, l1, n, 8768509, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		b = d
		goto b
	}
	goto j
H:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = K
	goto I
k:
	if l2 != 0 {
		goto J
	}
	p = d
K:
	P = Fn15970(m, l1, p, 8726845, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = d
		goto b
	}
	goto l
J:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = O
	goto K
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = Fn15967(m, l1, 0, 8418422, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		b = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = Fn15967(m, l1, 0, 8599056, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		q = d
		goto n
	}
	b = d
	goto b
o:
	return 0
p:
	if l2 != 0 {
		goto L
	}
	s = d
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = Fn15969(m, l1, s, 8934631, r, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		b = 0
		goto b
	}
	goto q
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s = aj
	goto M
r:
	t = 0
	switch f - 1126 {
	case 0:
		u = 23447360
		goto d
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto R
	case 86:
		goto S
	case 87:
		goto T
	case 88:
		goto U
	case 89:
		goto V
	case 90:
		goto W
	case 91:
		goto X
	default:
	}
	switch f - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
R:
	c = 0
c:
	if c == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	g = an
ac:
	if g == 0 {
		b = t
		goto b
	}
	if l2 != 0 {
		goto ad
	}
	v = 0
ae:
	ap = Fn15968(m, l1, v, 8624902, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		b = t
		goto b
	}
	goto s
d:
	c = u
	goto c
aa:
	u = 23447724
	goto d
Z:
	c = 23447696
	goto c
Y:
	c = 23447668
	goto c
X:
	c = 23447640
	goto c
W:
	c = 23447612
	goto c
V:
	c = 23447584
	goto c
U:
	c = 23447556
	goto c
T:
	c = 23447528
	goto c
S:
	c = 23447500
	goto c
Q:
	c = 23447472
	goto c
P:
	c = 23447444
	goto c
O:
	c = 23447416
	goto c
N:
	c = 23447388
	goto c
ab:
	g = 0
	goto ac
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	v = ao
	goto ae
t:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	w = as
	goto u
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	y = aw
	goto w
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	z = aA
	goto y
z:
	if l2 != 0 {
		goto af
	}
	B = e
ag:
	aE = Fn15968(m, l1, B, 8445663, A)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		b = e
		goto b
	}
	goto A
af:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	B = aD
	goto ag
B:
	if l2 != 0 {
		goto ah
	}
	D = 0
ai:
	aH = Fn15968(m, l1, D, 8549627, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = e
		goto b
	}
	goto C
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	D = aG
	goto ai
}
func Fn15803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, Q, t, R, f, h, u, v, S, w, i, T, j, U int32
	var x, y, V, z, k, l, A, B, b, n, W, X, Y, Z, o, C int32
	var D, E, aa, ab, ac, ad, d, ae, F, af, ag, ah, G, ai, p, H int32
	var c, q, aj, I, ak, al, am, an, ao, ap, aq, ar, J, K, as, r int32
	var at, s, e, au, av, L, aw, g, ax int32
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = base.I32_div_u_s(Q<<8, t)
	if uint32(R) < uint32(P) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) <= uint32(u) {
		goto h
	}
	x = t
	y = u
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 2
	k = V + h<<(uint(z)%32)
	l = k + v<<(uint(z)%32)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == A {
		goto c
	}
	b = B
	n = k
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = base.I32_rem_u_s(W, f)
	if h == X {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	o = n
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		b = C
		n = o
		goto j
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto m
	}
	ac = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = base.I32_rem_u_s(d, ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(F) < uint32(af) {
		goto o
	}
	G = F
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ai + G<<2
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		s = p
		goto d
	}
	c = H
	q = p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj != d {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, ao, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto f
	}
e:
	J = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K != 0 {
		c = K
		q = J
		goto q
	}
	s = J
d:
	e = Fn15905(m, 12, 8984212, 130)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw + 1
	g = L
b:
	ax = m.G0
	m.G0 = ax + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		s = q
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	g = at
	goto b
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = as + 1
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = f << 1
	i = Fn15813(m, S, w, 4, 8984212, 253)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = f << 2
	if j != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = U
	y = 0
	goto i
a:
	return 0
u:
	base.MemoryFill(m, i+j, int32(0), j)
	goto v
k:
	o = b + 4
	goto l
m:
	aa = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = base.I32_rem_u_s(d, ag)
	G = ah
	goto p
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, ak, l1, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	goto f
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av + 1
	g = 0
	goto b
}
func Fn16056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, U, d, h, V, W, X, A, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, b, ai, aj, i, r, s, j, c, ak, al, am, e, an, ao int32
	var ap, aq, B, C, D, ar, E, t, as, F, G, H, I, J, at, f int32
	var K, u, k, v, au, av, aw, w, ax, ay, L, N, O, P, l, x int32
	var n, o, y, az, aA, aB, g, z, aC, Q, aD, aE, R, aF, aG, aH int32
	var S, T, aI, p int32
	_, _ = ab, aF
	q = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	h = Fn15829(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
k:
	Z = Fn15828(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
m:
	if h == 0 {
		goto n
	}
	ad = Fn16055(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		p = q
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag == 1) == 0 {
		p = q
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = Fn16510(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aj
q:
	if i <= 0 {
		goto r
	}
	r = i
	s = i
s:
	j = 0
	c = r - 1
	if b == j {
		e = j
		goto c
	}
	if c < 0 {
		e = j
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak <= c {
		e = j
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+c<<2)))
	e = am
c:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.B2i32(ao == 1) == 0 {
		N = r
		O = j
		P = s
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap&2 != 0 {
		goto t
	}
	if b == 0 {
		goto d
	}
	if c < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t <= c {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = as + c<<2
	if t-1 != c {
		goto u
	}
	I = t
	J = c
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(at != 0) | base.B2i32(I < 3)
d:
	f = s - 1
w:
	if 1 < uint32(r) {
		r = c
		s = f
		goto s
	}
	K = 1
	u = 0
	if f <= u {
		l = u
		x = K
		n = f
		goto e
	}
	k = 0
x:
	v = 0
	if b == v {
		w = v
		goto f
	}
	if k < 0 {
		w = v
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au <= k {
		w = v
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+k<<2)))
	w = aw
f:
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto y
	}
	L = k + 1
	if f != L {
		k = L
		goto x
	}
	l = u
	x = K
	n = f
e:
	if n <= l {
		goto z
	}
	o = l
A:
	y = 0
	if b == y {
		g = y
		goto g
	}
	if o < 0 {
		g = y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az <= o {
		g = y
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+o<<2)))
	g = aB
g:
	z = g + 16
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD <= 0 {
		goto B
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = aH - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	T = o + 1
	if n != T {
		o = T
		goto A
	}
z:
	Fn16515(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = x
b:
	m.G0 = d + 16
	return p
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 15, 786691, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
l:
	ab = Fn15883(m, 64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
n:
	p = 1
	goto b
o:
	p = q
	goto b
h:
	l = N
	x = O
	n = P
	goto e
p:
	i = -1
	goto q
r:
	N = 0
	O = 1
	P = i
	goto h
t:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = 1
	C = aq + B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	D = e + 16
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar + B
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = E
	f = s
	goto w
u:
	G = (t + (c ^ -1)) << 2
	if G != 0 {
		goto C
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = H
	J = H - 1
	goto v
C:
	base.MemoryCopy(m, F, F+4, G)
	goto D
y:
	l = u
	x = 0
	n = f
	goto e
B:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	R = aE + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	*(*int32)(unsafe.Add(a, uint32(d+12))) = R
	aF = Fn16040(m, g, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn16397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, q, g, r, s, t, u, v, w, x, y, z, A, f, B, C int32
	var D, E, k, F, G, H, I, J, K, L, N, O, P, Q, l, R int32
	var S, T, U, V, W, h, X, Y, Z, aa, ab, ac, ad, ae, d, af int32
	var ag, e, ah, ai, n, aj, ak, o, al, am, an, ao, ap, aq, ar, as int32
	var at, au, p, av, aw, ax, ay, az, aA, b, c, aB, i int32
	_, _, _ = af, ap, az
	j = 0
	q = m.G0
	g = q - 16
	m.G0 = g
	r = Fn14316(m, l0, l3, 128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	if l1 != 0 {
		goto f
	}
	if l2 != 0 {
		goto e
	}
	x = Fn14312(m, l0, 9346111)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = base.B2i32(0 < x)
d:
	m.G0 = g + 16
	return i
b:
	Fn14239(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = b
	goto d
c:
	b = 0
	c = j
	goto b
a:
	return 0
e:
	z = Fn14312(m, l0, 9356698)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		goto c
	}
	if l1 != 0 {
		goto g
	}
	f = l3
h:
	B = Fn14316(m, l0, f, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = Fn14312(m, l0, 9297962)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != 0 {
		goto i
	}
	I = Fn14312(m, l0, 9231153)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto c
	}
j:
	K = Fn14312(m, l0, 9356698)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto c
	}
	N = Fn14316(m, l0, f, 128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = Fn14312(m, l0, 9297945)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l != 0 {
		goto k
	}
	ad = Fn14312(m, l0, 9231143)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		goto l
	}
m:
	d = 0
n:
	af = Fn14312(m, l0, 9356698)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	ah = Fn14316(m, l0, f, 128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = e
		c = d
		goto b
	}
	if l1 != 0 {
		goto o
	}
	n = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aj = Fn14335(m, l0, 8421993, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		b = e
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		goto q
	}
	an = Fn14312(m, l0, 9231130)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		b = e
		c = d
		goto b
	}
r:
	ap = Fn14312(m, l0, 9356698)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn14316(m, l0, f, 128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = e
		c = d
		goto b
	}
	at = Fn14312(m, l0, 8422012)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		b = e
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p != 0 {
		goto s
	}
	ax = Fn14312(m, l0, 9231168)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		b = e
		c = d
		goto b
	}
t:
	az = Fn14312(m, l0, 9356698)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = 1
	c = d
	goto b
f:
	if l2 == 0 {
		goto u
	}
	v = Fn14312(m, l0, 9158573)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		goto e
	}
	i = 0
	goto d
u:
	t = Fn14312(m, l0, 9308052)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = base.B2i32(0 < t)
	goto d
g:
	f = l3 + 2
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = Fn14110(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto c
	}
	goto j
l:
	b = 0
	c = j
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = Fn14110(m, l0, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto c
	}
	U = Fn14312(m, l0, 9293814)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = Fn14248(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h != 0 {
		goto v
	}
	ab = Fn14312(m, l0, 9122386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto m
	}
	b = 0
	c = 0
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = Fn14110(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		d = h
		goto n
	}
	b = 0
	c = h
	goto b
o:
	n = 8693690
	goto p
q:
	al = Fn14166(m, l0, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		goto r
	}
	b = e
	c = d
	goto b
s:
	av = Fn14166(m, l0, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto t
	}
	b = e
	c = d
	goto b
}
func Fn17312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, E, c, y, e, f, j, n, k, l, o, p, F, G, H, z int32
	var A, I, t, u, J, K, L, q, d, r, s, h, i, B, C, D int32
	var N, O, P, Q, R, S, T, U, V, W, v, X, Y, Z, aa, ab int32
	var w, ac, ad, ae, af, ag, ah, ai, aj, ak, x, al, am, an, g int32
	b = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l0 == b {
		g = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto c
	}
	e = l1
	f = y
	j = b
	n = b
	k = b
	l = b
	o = b
	p = b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch F - 107 {
	case 0:
		goto j
	default:
		q = j
		d = n
		r = k
		s = l
		h = o
		i = p
	case 8:
		goto k
	case 9:
		goto l
	}
d:
	B = e + 20
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		e = B
		f = C
		j = q
		n = d
		k = r
		l = s
		o = h
		p = i
		goto i
	}
	if d == 0 {
		goto g
	}
	D = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N&D != 0 {
		g = D
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 5 {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976204, 206, 8529294)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 103, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = v
b:
	m.G0 = c + 16
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = -1
	g = 1
	goto b
e:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8965669, u, 8611345)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	goto b
o:
	if l == 0 {
		q = j
		d = e
		r = k
		s = e
		h = o
		i = p
		goto d
	}
	u = 148
	goto e
f:
	q = j
	d = n
	r = k
	s = l
	h = o
	i = p
	goto d
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if z != 97 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if A != 103 {
		goto q
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	t = 0 - I
h:
	if t == 0 {
		goto o
	}
	goto f
k:
	H = Fn28015(m, 8934662, f+1)
	a = m.M
	if H != 0 {
		goto f
	}
	if k == 0 {
		q = j
		d = n
		r = e
		s = l
		h = o
		i = e
		goto d
	}
	u = 137
	goto e
j:
	G = Fn28015(m, 8686215, f+1)
	a = m.M
	if G != 0 {
		goto f
	}
	if j == 0 {
		q = e
		d = n
		r = k
		s = l
		h = e
		i = p
		goto d
	}
	u = 126
	goto e
p:
	t = 97 - z
	goto h
q:
	t = 103 - A
	goto h
a:
	return 0
g:
	if i != 0 {
		goto r
	}
s:
	if h == 0 {
		goto c
	}
	ah = Fn15979(m, h, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != an {
		g = 0
		goto b
	}
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, P, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto g
	}
	goto n
r:
	Y = Fn15979(m, i, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
u:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8976204, 213, 8529294)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 103, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = w
	goto b
t:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8976204, 223, 8529294)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 103, x, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = x
	goto b
}
func Fn17325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, D, E, F, G, o, p, q, H, I, k, J, r, K, c int32
	var w, b, L, N, O, P, Q, R, x, h, s, S, y, T, z, i int32
	var U, t, V, A, W, e, u, X, v, Y, Z, aa, ab, ac, ad, ae int32
	var j, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, ar, g int32
	var l int32
	var B, as, at, C, au, av int64
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15124(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15124(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	o = int32(uint32(l2) >> 1)
	switch o - 16 {
	case 0:
		p = 9129533
		q = 9054071
		goto d
	default:
		l = d
	case 8:
		goto g
	case 16:
		goto h
	}
e:
	return l
a:
	return 0
d:
	H = Fn15145(m, n, p, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = H
	k = Fn15145(m, n, q, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		l = d
		goto e
	}
	if k == 0 {
		l = d
		goto e
	}
	K = m.G0
	c = K - 96
	m.G0 = c
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	b = l0 + w
	if b == 0 {
		g = d
		goto c
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15126(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15554(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15565(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if l1 == x {
		g = d
		goto c
	}
	if r == 0 {
		g = d
		goto c
	}
	if k == 0 {
		g = d
		goto c
	}
	h = c + 32
	s = Fn15175(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 0
	if s == y {
		z = y
		goto i
	}
	T = Fn28022(m, s)
	a = m.M
	z = T
i:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8608060
	i = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8410798
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	as = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = at
	t = c + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(t))) = C
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	au = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = av
	A = Fn15125(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	e = 0
	if A == e {
		f = e
		goto b
	}
	u = Fn15563(m, n, 9130098, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if u == 0 {
		f = e
		goto b
	}
	v = Fn15553(m, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v == 0 {
		f = e
		goto b
	}
	Z = Fn15560(m, v, c+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = Fn15137(m, ab, k, l1+o, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		f = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = Fn15555(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		f = e
		goto b
	}
	ag = Fn15558(m, j, 23609824, 16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto j
	}
f:
	f = j
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15126(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15554(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15554(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15565(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	g = d
c:
	m.G0 = c + 96
	l = g
	goto e
h:
	p = 9129575
	q = 9054113
	goto d
g:
	p = 9129786
	q = 9054163
	goto d
k:
	Fn15554(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934591
	g = 1
	goto c
j:
	ai = Fn15559(m, j, b, c+92, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	goto f
	goto f
}
func Fn17468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, W, X, Y, D, dN, dO, dP, v, Z, aa, ab, ac, E, F, G int32
	var w, H, I, q, d, aU, e, dQ, ad, ae, r, J, aV, K, dR, s int32
	var dS, b, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dT, L, N int32
	var x, O, af, ag, a7, ah, ai, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, f, bl, bm, g, bn, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, i, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, aj, ak, al, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var am, an, ao, bW, bX, bY, bZ, b0, b1, b2, ap, aq, ar, b3, b4, b5 int32
	var b6, b7, b8, as, at, au, b9, ca, cb, cc, t, cd, y, ce, cf, dU int32
	var cg, dV, dW, av, dX, dY, dZ, aw, P, d0, d1, d2, ch, Q, ci, d3 int32
	var cj, ck, ax, ay, az, aA, j, d4, c, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, d5, R, S, z, T, aB, aC, cw, aD, aE, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, k, cK, cL, l, cM int32
	var cN, cO, cP, cQ, cR, cS, n, cT, cU, o, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aF, aG, aH, dd int32
	var de, df, dg, dh, di, dj, dk, aI, aJ, aK, dl, dm, dn, do, dp, dq int32
	var dr, aL, aM, aN, ds, dt, du, dv, dw, dx, aO, aP, aQ, dy, dz, dA int32
	var dB, u, dC, A, dD, dE, d6, dF, d7, d8, aR, d9, ea, eb, aS, U int32
	var ec, ed, ee, dG, ef, dH, eg, dI, B, dJ, dK, eh, dL, ei, ej, dM int32
	var ek, el, em, aT, V, en, eo, ep int32
	var p int64
	_ = dR
	C = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if C == 0 {
		goto e
	}
	if l3 == 0 {
		goto a
	}
	if 63 < uint32(C) {
		goto a
	}
	W = l1
	X = l2
	Y = l3
	D = C
f:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(D+(l0+176)))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	dP = dN ^ dO
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(dP)
	v = 1
	Z = Y - v
	aa = W + v
	ab = D + v
	ac = X + v
	if Y == v {
		E = aa
		F = ac
		G = ab
		w = Z
		goto b
	}
	if uint32(D) < 63 {
		W = aa
		X = ac
		Y = Z
		D = ab
		goto f
	}
	E = aa
	F = ac
	G = ab
	w = Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = G
	if w == 0 {
		goto c
	}
	if G != 64 {
		H = E
		I = F
		q = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	H = E
	I = F
	q = w
d:
	d = l0 + 160
	aU = q & -64
	if aU != 0 {
		goto g
	}
	ax = H
	ay = I
h:
	az = q & 63
	if az == 0 {
		goto c
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = p
	aA = l0 + 176
	j = l0 + 128
	d4 = m.G0
	c = d4 + -64
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aA
	S = aA
	z = 64
	T = d5
i:
	aB = cv
	aC = cu
	cw = T
	aD = ct
	aE = cs
	cx = 1634760805
	cy = cr
	cz = 857760878
	cA = cn
	cB = 2036477234
	cC = cp
	cD = cl
	cE = co
	cF = cq
	cG = cm
	cH = 1797285236
	cI = 22
j:
	cJ = aE + cH
	k = 16
	cK = base.I32_rotl(cD^cJ, k)
	cL = cK + cE
	l = 12
	cM = base.I32_rotl(cL^aE, l)
	cN = cM + cJ
	cO = aB + cx
	cP = base.I32_rotl(cw^cO, k)
	cQ = cP + cy
	cR = base.I32_rotl(cQ^aB, l)
	cS = cR + cO
	n = 8
	cT = base.I32_rotl(cS^cP, n)
	cU = cT + cQ
	o = 7
	cV = base.I32_rotl(cU^cR, o)
	cW = cN + cV
	cX = aD + cB
	cY = base.I32_rotl(cG^cX, k)
	cZ = cY + cC
	c0 = base.I32_rotl(cZ^aD, l)
	c1 = c0 + cX
	c2 = base.I32_rotl(c1^cY, n)
	c3 = base.I32_rotl(cW^c2, k)
	c4 = aC + cz
	c5 = base.I32_rotl(cA^c4, k)
	c6 = c5 + cF
	c7 = base.I32_rotl(c6^aC, l)
	c8 = c7 + c4
	c9 = base.I32_rotl(c8^c5, n)
	da = c9 + c6
	db = c3 + da
	dc = base.I32_rotl(db^cV, l)
	aF = dc + cW
	aG = base.I32_rotl(aF^c3, n)
	aH = aG + db
	dd = base.I32_rotl(aH^dc, o)
	de = base.I32_rotl(cK^cN, n)
	df = de + cL
	dg = base.I32_rotl(df^cM, o)
	dh = dg + c1
	di = base.I32_rotl(dh^c9, k)
	dj = di + cU
	dk = base.I32_rotl(dj^dg, l)
	aI = dk + dh
	aJ = base.I32_rotl(aI^di, n)
	aK = aJ + dj
	dl = base.I32_rotl(aK^dk, o)
	dm = cZ + c2
	dn = base.I32_rotl(dm^c0, o)
	do = dn + c8
	dp = base.I32_rotl(do^cT, k)
	dq = dp + df
	dr = base.I32_rotl(dq^dn, l)
	aL = dr + do
	aM = base.I32_rotl(aL^dp, n)
	aN = aM + dq
	ds = base.I32_rotl(aN^dr, o)
	dt = base.I32_rotl(c7^da, o)
	du = dt + cS
	dv = base.I32_rotl(de^du, k)
	dw = dv + dm
	dx = base.I32_rotl(dw^dt, l)
	aO = dx + du
	aP = base.I32_rotl(aO^dv, n)
	aQ = aP + dw
	dy = base.I32_rotl(aQ^dx, o)
	dz = 2
	dA = cI - dz
	if uint32(dz) < uint32(dA) {
		aB = dd
		aC = dy
		cw = aM
		aD = ds
		aE = dl
		cx = aO
		cy = aK
		cz = aL
		cA = aJ
		cB = aI
		cC = aQ
		cD = aP
		cE = aN
		cF = aH
		cG = aG
		cH = aF
		cI = dA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP + cl
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG + cm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ + cn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM + T
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN + co
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ + cp
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH + cq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aK + cr
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dl + cs
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ds + ct
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dy + cu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd + cv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF + 1797285236
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + 2036477234
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL + 857760878
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1634760805
	dB = 64
	if uint32(dB) <= uint32(z) {
		goto k
	}
	u = z
l:
	dC = 0
	if z != 1 {
		goto m
	}
	U = dC
n:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(U+c))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(S+U))))
	ee = ec ^ ed
	*(*uint8)(unsafe.Add(a, uint32(R+U))) = uint8(ee)
o:
	dG = z - u
	if dG != 0 {
		R = R + u
		S = S + u
		z = dG
		T = T + 1
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dH = ef + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dH
	if dH == 0 {
		goto p
	}
q:
	dI = 0
	if az != 1 {
		goto r
	}
	V = dI
s:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(V+aA))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ay+V))))
	ep = en ^ eo
	*(*uint8)(unsafe.Add(a, uint32(ax+V))) = uint8(ep)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = az
c:
	return 1
e:
	H = l1
	I = l2
	q = l3
	goto d
a:
	E = l1
	F = l2
	G = C
	w = l3
	goto b
g:
	e = l0 + 128
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ad = H
	ae = I
	r = dQ
	J = aU
u:
	aV = 6
	K = r + int32(uint32(J)>>(uint(aV)%32))
	dR = base.B2i32(uint32(K) < uint32(r))
	if uint32(K) < uint32(r) {
		goto v
	}
	s = J
w:
	if s != 0 {
		goto x
	}
y:
	if uint32(K) < uint32(r) {
		goto z
	}
	Q = K
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	ci = J - s
	if Q == 0 {
		goto B
	}
C:
	cj = ad + s
	ck = ae + s
	if ci != 0 {
		ad = cj
		ae = ck
		r = Q
		J = ci
		goto u
	}
	ax = cj
	ay = ck
	goto h
v:
	s = 0 - r<<(uint(aV)%32)
	goto w
x:
	dS = m.G0
	b = dS + -64
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ad
	N = ae
	x = s
	O = dT
D:
	af = a6
	ag = a5
	a7 = O
	ah = a4
	ai = a3
	a8 = 1634760805
	a9 = a2
	ba = 857760878
	bb = aY
	bc = 2036477234
	bd = a0
	be = aW
	bf = aZ
	bg = a1
	bh = aX
	bi = 1797285236
	bj = 22
E:
	bk = ai + bi
	f = 16
	bl = base.I32_rotl(be^bk, f)
	bm = bl + bf
	g = 12
	bn = base.I32_rotl(bm^ai, g)
	bo = bn + bk
	bp = af + a8
	bq = base.I32_rotl(a7^bp, f)
	br = bq + a9
	bs = base.I32_rotl(br^af, g)
	bt = bs + bp
	h = 8
	bu = base.I32_rotl(bt^bq, h)
	bv = bu + br
	i = 7
	bw = base.I32_rotl(bv^bs, i)
	bx = bo + bw
	by = ah + bc
	bz = base.I32_rotl(bh^by, f)
	bA = bz + bd
	bB = base.I32_rotl(bA^ah, g)
	bC = bB + by
	bD = base.I32_rotl(bC^bz, h)
	bE = base.I32_rotl(bx^bD, f)
	bF = ag + ba
	bG = base.I32_rotl(bb^bF, f)
	bH = bG + bg
	bI = base.I32_rotl(bH^ag, g)
	bJ = bI + bF
	bK = base.I32_rotl(bJ^bG, h)
	bL = bK + bH
	bM = bE + bL
	bN = base.I32_rotl(bM^bw, g)
	aj = bN + bx
	ak = base.I32_rotl(aj^bE, h)
	al = ak + bM
	bO = base.I32_rotl(al^bN, i)
	bP = base.I32_rotl(bl^bo, h)
	bQ = bP + bm
	bR = base.I32_rotl(bQ^bn, i)
	bS = bR + bC
	bT = base.I32_rotl(bS^bK, f)
	bU = bT + bv
	bV = base.I32_rotl(bU^bR, g)
	am = bV + bS
	an = base.I32_rotl(am^bT, h)
	ao = an + bU
	bW = base.I32_rotl(ao^bV, i)
	bX = bA + bD
	bY = base.I32_rotl(bX^bB, i)
	bZ = bY + bJ
	b0 = base.I32_rotl(bZ^bu, f)
	b1 = b0 + bQ
	b2 = base.I32_rotl(b1^bY, g)
	ap = b2 + bZ
	aq = base.I32_rotl(ap^b0, h)
	ar = aq + b1
	b3 = base.I32_rotl(ar^b2, i)
	b4 = base.I32_rotl(bI^bL, i)
	b5 = b4 + bt
	b6 = base.I32_rotl(bP^b5, f)
	b7 = b6 + bX
	b8 = base.I32_rotl(b7^b4, g)
	as = b8 + b5
	at = base.I32_rotl(as^b6, h)
	au = at + b7
	b9 = base.I32_rotl(au^b8, i)
	ca = 2
	cb = bj - ca
	if uint32(ca) < uint32(cb) {
		af = bO
		ag = b9
		a7 = aq
		ah = b3
		ai = bW
		a8 = as
		a9 = ao
		ba = ap
		bb = an
		bc = am
		bd = au
		be = at
		bf = ar
		bg = al
		bh = ak
		bi = aj
		bj = cb
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak + aX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au + a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + a1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + a3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b3 + a4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9 + a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO + a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 857760878
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1634760805
	cc = 64
	if uint32(cc) <= uint32(x) {
		goto F
	}
	t = x
G:
	cd = 0
	if x != 1 {
		goto H
	}
	P = cd
I:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(N+P))))
	d2 = d0 ^ d1
	*(*uint8)(unsafe.Add(a, uint32(L+P))) = uint8(d2)
J:
	ch = x - t
	if ch != 0 {
		L = L + t
		N = N + t
		x = ch
		O = O + 1
		goto D
	}
	goto y
F:
	t = cc
	goto G
H:
	y = cd
K:
	ce = L + y
	cf = y + b
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = N + y
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	dW = dU ^ dV
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(dW)
	av = 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cf+av))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cg+av))))
	dZ = dX ^ dY
	*(*uint8)(unsafe.Add(a, uint32(ce+av))) = uint8(dZ)
	aw = y + 2
	if t&126 != aw {
		y = aw
		goto K
	}
	if t&1 == 0 {
		goto J
	}
	P = aw
	goto I
z:
	Q = 0
	goto A
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d3 + 1
	goto C
k:
	u = dB
	goto l
m:
	A = dC
L:
	dD = R + A
	dE = A + c
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dF = S + A
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	d8 = d6 ^ d7
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(d8)
	aR = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE+aR))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aR))))
	eb = d9 ^ ea
	*(*uint8)(unsafe.Add(a, uint32(dD+aR))) = uint8(eb)
	aS = A + 2
	if u&126 != aS {
		A = aS
		goto L
	}
	if u&1 == 0 {
		goto o
	}
	U = aS
	goto n
p:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eg + 1
	goto q
r:
	B = dI
M:
	dJ = ax + B
	dK = l0 + B
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(dK+176))))
	dL = ay + B
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(ej)
	dM = 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(dK+177))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(dL+dM))))
	em = ek ^ el
	*(*uint8)(unsafe.Add(a, uint32(dJ+dM))) = uint8(em)
	aT = B + 2
	if q&62 != aT {
		B = aT
		goto M
	}
	if q&1 == 0 {
		goto t
	}
	V = aT
	goto s
}
func Fn18115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, c, r, s, t, u, g, v, w, h, x, y, z, i, A, B int32
	var C, b, D, E, F, j, G, H, I, J, k, K, L, N, l, O int32
	var P, Q, R, n, S, T, o, U, V, d, W, e, X, Y, p, Z int32
	var aa, ab, q, ac int32
	f = 0
	if uint32(l1) < 16 {
		e = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch r - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = f
	}
c:
	return e
b:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8977702, 247, 8616648)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 9, 116, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
k:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8977702, 184, 8616648)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 9, 120, p, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if x != 2 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= 843141969 {
		goto m
	}
	if base.B2i32(b != 843141970)&base.B2i32(b != 844321604) != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H != 1 {
		goto f
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8977702, 217, 8616648)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 9, 120, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
j:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == 1 {
		goto k
	}
	h = 0
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	if s != 0 {
		h = 1
		goto d
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8977702, 176, 8616648)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 9, 119, g, g)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8977702, 196, 8616648)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 9, 117, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	if b <= 843141969 {
		goto n
	}
	if b == 843141970 {
		goto g
	}
	if b != 844321604 {
		goto b
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		o = 1
		goto h
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8977702, 232, 8616648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 9, 131, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8977702, 223, 8616648)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 9, 116, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
m:
	if base.B2i32(b != 826364754)&base.B2i32(b != 827544388) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if D != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8977702, 209, 8616648)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 9, 119, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
p:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8977702, 240, 8616648)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 9, 132, d, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	return 1
g:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T == 1 {
		goto p
	}
	o = 0
	goto h
n:
	if b == 826364754 {
		goto g
	}
	if b == 827544388 {
		goto o
	}
	goto b
	goto b
}
func Fn19074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, K, k, B, e, g, d, h, l, n, L, N, C, D, O, v int32
	var E, P, F, G, Q, R, S, o, p, i, j, H, I, q, r, s int32
	var T, c, U, w, x, y, V, W, J, z, X, Y, Z, aa, A, ab int32
	var ac, ad, ae, af, t, ag, ah, f, u int32
	b = 0
	K = m.G0
	k = K - 16
	m.G0 = k
	if l0 == b {
		u = b
		goto d
	}
	if l2 == 0 {
		q = b
		r = b
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		q = b
		r = b
		goto g
	}
	e = l2
	g = b
	d = B
	h = b
	l = b
	n = b
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L != 112 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch N - 114 {
	case 0:
		goto l
	default:
		o = g
		p = h
		i = l
		j = n
	case 3:
		goto m
	}
f:
	H = e + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		e = H
		g = o
		d = I
		h = p
		l = i
		n = j
		goto k
	}
	q = i
	r = j
g:
	if l1&3 == 0 {
		u = b
		goto d
	}
	s = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l0 == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = w << 2
	y = int32(uint32(x) >> 1)
	if q == 0 {
		A = w
		goto h
	}
	if l1&1 == 0 {
		A = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	V = Fn15993(m, q, c+8, x, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = s
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == J {
		goto n
	}
	if J != y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = aa
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + A<<1
	if r == 0 {
		goto c
	}
	ab = Fn15993(m, r, c+8, y, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != y {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ae
	f = 1
b:
	m.G0 = c + 16
	u = f
d:
	m.G0 = k + 16
	return u
e:
	o = g
	p = h
	i = l
	j = n
	goto f
i:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8966121, G, 8611192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	Fn15028(m, 57, 252, 8909657, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = b
	goto d
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 98 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	F = P
p:
	if F != 0 {
		goto e
	}
	if h == 0 {
		o = g
		p = e
		i = l
		j = e
		goto f
	}
	G = 59
	goto i
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if C != 105 {
		goto q
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if D != 118 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	v = O
j:
	if v != 0 {
		goto e
	}
	if g == 0 {
		o = e
		p = h
		i = e
		j = n
		goto f
	}
	G = 48
	goto i
q:
	v = 105 - C
	goto j
r:
	v = 118 - D
	goto j
o:
	F = 98 - E
	goto p
a:
	return 0
c:
	Fn15911(m, l0, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ag == t {
		f = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	Fn15911(m, l0, 128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = t
	goto b
n:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l0 + Y<<(uint(z)%32)
	f = z
	goto b
}
func Fn20242(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var u, R, b, S, T, g, U, V, W, v, X, h, w, Y, Z, aa int32
	var e, ab, ac, x, ad, i, ae, af, y, ag, j, d, ah, k, ai, aj int32
	var z, ak, A, B, C, l, D, E, n, f, F, al, am, an, ao, o int32
	var p, G, H, I, q, J, ap, K, L, N, O, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, r, s, c int32
	var P, t, Q, aB, aC, aD int64
	_, _ = av, ax
	u = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	g = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if P < 16 {
		c = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = m.T0[W].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 4, P-16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if v != 0 {
		c = v
		goto a
	}
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = w | (Y<<16 | Z<<24 | aa<<8)
	t = base.I64_extend_i32_u(e)
	if uint64(l1) <= uint64(t) {
		c = h
		goto a
	}
	if e == 0 {
		c = h
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if Q-16 < t {
		c = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	x = m.T0[ac].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 4, Q-12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	y = m.T0[af].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 8, aB-8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if y != 0 {
		c = y
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	if aC != -2926318169871755815 {
		c = 0
		goto a
	}
	j = e + 6
	d = Fn19930(m, base.I64_extend_i32_u(j))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	k = d + 4
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	z = m.T0[aj].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, k, e, aD-t-16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	A = 8
	B = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(A)%32)) ^ base.I32_rotr(i, A)
	C = 3
	l = w & C
	D = 0
	if uint32(C) <= uint32(e-1) {
		goto h
	}
	G = B
	H = D
i:
	I = G
	q = H + d + 4
	J = l
j:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = I - ap
	L = 1
	N = J - L
	if N != 0 {
		I = K
		q = q + L
		J = N
		goto j
	}
	O = K
k:
	if O != 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq == 0 {
		goto c
	}
	r = 0
	s = k
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	c = r
a:
	m.G0 = b + 16
	return c
b:
	return 0
e:
	r = 7
	s = u
	goto d
f:
	base.MemoryFill(m, d, int32(0), j)
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	if ar != 0 {
		goto l
	}
m:
	az = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[az].(func(*base.Module, int32))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	r = z
	s = 0
	goto d
h:
	E = B
	n = D
n:
	f = n + d
	F = 4
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	o = E - (al + am + an + ao)
	p = n + F
	if e-l != p {
		E = o
		n = p
		goto n
	}
	if l == 0 {
		O = o
		goto k
	}
	G = o
	H = p
	goto i
l:
	as = *(*int32)(unsafe.Add(a, _consts[106]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = 25704416
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aw - at
	ax = 25704452
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ay - 1
	goto m
}
func Fn20366(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, D, E, l, n, d, F, o, G, p, q, H, r, I, h int32
	var J, K, i, e, s, t, L, f, N, O, j, u, P, v, w, Q int32
	var R, k, x, S, y, T, g, z, A, U, B, V, c int32
	C = m.G0
	b = C - 96
	m.G0 = b
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	d = l + n
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	o = 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	p = 1
	q = (F<<(uint(o)%32) | G - p) & 65535
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	r = q + H + p
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(I)+40))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	i = J | K<<(uint(o)%32)
	if i == 0 {
		g = r
		goto c
	}
	if uint32(i) <= uint32(q) {
		goto e
	}
	e = i
	s = r
f:
	if h-4 < e {
		goto g
	}
	f = e + l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	j = N<<8 | O
	if uint32(j) <= 3 {
		goto h
	}
	v = e + j
	w = s + j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = Q | R<<8
	if uint32(v+4) <= uint32(k) {
		e = k
		s = w
		goto f
	}
	if k != 0 {
		goto i
	}
	if uint32(v) <= uint32(h) {
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75380
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	y = 11
	Fn19918(m, y, 9006668, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = y
a:
	m.G0 = b + 96
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 75357
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8646157
	B = 11
	Fn19918(m, B, 9006668, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = B
	goto a
c:
	if g <= h {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75392
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	A = 11
	Fn19918(m, A, 9006668, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = A
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75362
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	t = 11
	Fn19918(m, t, 9006668, b+16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = t
		goto a
	}
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	u = 11
	Fn19918(m, u, 9006668, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = u
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 75376
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	x = 11
	Fn19918(m, x, 9006668, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = x
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (g - z) & 65535
	c = 0
	goto a
j:
	z = E + n + D<<1 + 8
	if z <= g {
		goto k
	}
	goto d
	goto d
}
func Fn20610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = r, t, I, K, aa, ac
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(g) <= uint32(b) {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(i) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c != 0 {
		goto m
	}
n:
	if l0 == 0 {
		goto g
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(P) <= uint32(l1) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(Q) <= uint32(l1) {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(S) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
d:
	ag = m.G0
	m.G0 = ag + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	if n != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if k == 0 {
		goto e
	}
	Fn19923(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
p:
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = u - 1
	goto q
g:
	W = *(*int32)(unsafe.Add(a, _consts[104]))
	if W != 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[ae].(func(*base.Module, int32))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
m:
	if l0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(c) {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(y) <= uint32(c) {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(A) {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto c
i:
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	if E != 0 {
		goto u
	}
v:
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if C == 0 {
		goto i
	}
	Fn19923(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
u:
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25704416
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = J - G
	K = 25704452
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = L - 1
	goto v
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if U == 0 {
		goto g
	}
	Fn19923(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto d
r:
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 25704416
	ab = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = ab - Y
	ac = 25704452
	ad = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ad - 1
	goto s
}
func Fn20827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, f, k, l, n, o, p, q, r, s, t, u, v, j, w int32
	var g, c, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, h, b, T, U, V, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _ = p, r, L, O, ae, ag
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e&17408 == 0 {
		goto b
	}
	if e&1024 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if i&1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		goto j
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	w = j & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(w)
	return
b:
	return
e:
	if e&16384 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c != 0 {
		goto l
	}
	h = g
m:
	if l0 == 0 {
		d = h
		goto f
	}
	b = h
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(T) <= uint32(b) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(U) <= uint32(b) {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(W) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto b
j:
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	if k != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	j = v
	goto k
o:
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 25704416
		q = *(*int32)(unsafe.Add(a, _consts[107]))
		*(*int32)(unsafe.Add(a, _consts[107])) = q - n
		r = 25704452
		s = *(*int32)(unsafe.Add(a, _consts[108]))
		*(*int32)(unsafe.Add(a, _consts[108])) = s - 1
		goto p
	}
a:
	return
f:
	if d == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[104]))
	if aa != 0 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
l:
	if l0 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(c) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(y) <= uint32(c) {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(B) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = D
	goto d
h:
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	if H != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = S
	goto m
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E == 0 {
		goto h
	}
	Fn19923(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = G
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = A
	goto d
t:
	I = *(*int32)(unsafe.Add(a, _consts[106]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = P - 1
	goto u
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Y == 0 {
		d = b
		goto f
	}
	Fn19923(m, l0, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25704416
	af = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = af - ac
	ag = 25704452
	ah = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ah - 1
	goto r
}
func Fn20967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, I, J, K, L, N, n, O, o, p, P, q, r, Q, s int32
	var i, t, j, u, v, w, x, R, y, S, T, k, l, g, z, A int32
	var c, B, U, d, V, C, W, X, Y, Z, D, h, E, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, F, al int32
	var G, e, H int64
	f = m.G0
	a = f + -64
	m.G0 = a
	I = Fn20964(m, l0, l1, l2, f+-48)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+57)))
	if K != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a)+56)))
	if N == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+16))
	if 464269060800000 <= uint64(G) {
		goto e
	}
	H = base.I64_div_u_s(G+43200000, int64(86400000))
	p = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(H), float64(32044.75)), float64(36524.25)))
	P = base.I32_div_s(p+48, int32(-4))
	q = base.I32_wrap_i64(H) + p + P + 1498
	r = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(q), float64(-122.1)), float64(365.25)))
	Q = base.I32_div_u_s(r&32767*36525, int32(100))
	s = q - Q
	i = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(s), float64(30.6001)))
	if i < 14 {
		goto f
	}
	t = -13
g:
	j = t + i
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = j
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = s - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(i), float64(30.6001)))
	if 2 < j {
		goto h
	}
	u = -4715
i:
	v = j
	w = u + r
	x = f + -40
j:
	*(*int32)(unsafe.Add(b, uint32(x))) = w
	R = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+57)) = uint8(R)
	y = v
k:
	S = *(*int32)(unsafe.Add(b, uint32(a)+32))
	T = *(*int32)(unsafe.Add(b, uint32(a)+24))
	k = y
	l = S
	g = T
l:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+11)) = uint8(z)
	A = 45
	*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(A)
	c = 10
	B = base.I32_div_s(l, c)
	U = base.I32_rem_s(B, c)
	d = 48
	V = U + d
	*(*uint8)(unsafe.Add(b, uint32(a)+9)) = uint8(V)
	C = base.I32_div_s(k, c)
	W = base.I32_rem_s(C, c)
	X = W + d
	*(*uint8)(unsafe.Add(b, uint32(a)+6)) = uint8(X)
	Y = l - B*c + d
	*(*uint8)(unsafe.Add(b, uint32(a)+10)) = uint8(Y)
	Z = k - C*c + d
	*(*uint8)(unsafe.Add(b, uint32(a)+7)) = uint8(Z)
	D = g >> 31
	h = g ^ D - D
	E = base.I32_div_u_s(h, c)
	aa = base.I32_rem_u_s(E, c)
	ab = aa | d
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(ab)
	ac = base.I32_div_u_s(h, int32(100))
	ad = base.I32_rem_u_s(ac, c)
	ae = ad | d
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(ae)
	af = base.I32_div_u_s(h, int32(1000))
	ag = base.I32_rem_u_s(af, c)
	ah = ag | d
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(ah)
	ai = h - E*c | d
	*(*uint8)(unsafe.Add(b, uint32(a)+4)) = uint8(ai)
	if g < z {
		goto m
	}
	F = 1
	Fn20062(m, l0, a|F, 10, F, -1)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = a - -64
	return
a:
	return
c:
	L = *(*int32)(unsafe.Add(b, uint32(a)+28))
	y = L
	goto k
d:
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 4294969296
	n = 1
	v = n
	w = n
	x = f + -32
	goto j
e:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	O = 2
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(O)
	o = 0
	k = o
	l = 0
	g = o
	goto l
f:
	t = -1
	goto g
h:
	u = -4716
	goto i
m:
	aj = 45
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(aj)
	Fn20062(m, l0, a, 11, 1, -1)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, k, b, a4, S, T, B, U, V, W, e, C, X, Y, Z, D int32
	var aa, l, ab, r, ac, E, ad, ae, F, s, af, ag, ah, ai, aj, ak int32
	var a5, al, f, a6, t, n, c, a7, am, G, a8, a9, ba, an, ao, ap int32
	var g, H, aq, ar, as, I, at, o, au, u, av, J, aw, ax, K, v int32
	var ay, az, aA, aB, aC, aD, bb, aE, h, bc, w, p, aF, aG, d, L int32
	var aH, N, aI, aJ, aK, i, O, aL, aM, aN, P, aO, q, aP, x, aQ int32
	var Q, aR, aS, R, y, aT, aU, aV, aW, aX, aY, bd, aZ, j, be, z int32
	var A, a0, a1, a2 int32
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= uint32(b) {
		S = -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = S
		a2 = S
	} else {
		T = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		B = T & 255
		if 0 <= T {
			t = 1
			n = B
		} else {
			U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
			V = U & 255
			if 0 <= U {
				t = 2
				n = B<<7&16256 | V
			} else {
				W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
				if 0 <= W {
					t = 3
					n = V<<7&16256 | B<<14&2080768 | W
				} else {
					e = k + 8
					C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
					if 0 <= C {
						*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C) & 255
						f = 1
					} else {
						X = 255
						Y = C & X
						Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
						D = Z & X
						if 0 <= Z {
							*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Y<<7&16256 | D)
							f = 2
						} else {
							aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
							l = (aa&127 | Y<<14) & 2080895
							if 0 <= aa {
								*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | D<<7&16256)
								f = 3
							} else {
								ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
								r = (D<<14 | ab&127) & 2080895
								if 0 <= ab {
									*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | l<<7)
									f = 4
								} else {
									ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
									E = ac | l<<14
									ad = base.I32_extend8_s(ac)
									if 0 <= ad {
										*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E|r<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
										f = 5
									} else {
										ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
										F = ae&255 | r<<14
										s = r | l<<7
										if 0 <= ae {
											*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
											f = 6
										} else {
											af = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
											ag = af&255 | E<<14
											if 0 <= af {
												ah = 7
												*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ag&-266354561|F<<(uint(ah)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
												f = ah
											} else {
												ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
												aj = ai&255 | F<<14
												ak = ag & 2080895
												if 0 <= ai {
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|ak<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
													f = 8
												} else {
													a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
													al = 15
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj<<8&532709120|(a5|ak<<(uint(al)%32))) | base.I64_extend_i32_u(int32(uint32(ad)>>3)&al|s<<4)<<32
													f = 9
												}
											}
										}
									}
								}
							}
						}
					}
					a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
					t = f
					n = a6 & 2147483647
				}
			}
		}
		c = t + b
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if n != 1 {
			a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
			a0 = n
			a1 = a7
		} else {
			am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			G = am & 255
			a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
			ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
			if 0 <= am {
				w = 1
				p = G
			} else {
				an = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
				ao = an & 255
				if 0 <= an {
					w = 2
					p = G<<7&16256 | ao
				} else {
					ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
					if 0 <= ap {
						w = 3
						p = ao<<7&16256 | G<<14&2080768 | ap
					} else {
						g = k + 8
						H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H) & 255
							h = 1
						} else {
							aq = 255
							ar = H & aq
							as = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
							I = as & aq
							if 0 <= as {
								*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ar<<7&16256 | I)
								h = 2
							} else {
								at = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
								o = (at&127 | ar<<14) & 2080895
								if 0 <= at {
									*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | I<<7&16256)
									h = 3
								} else {
									au = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
									u = (I<<14 | au&127) & 2080895
									if 0 <= au {
										*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(u | o<<7)
										h = 4
									} else {
										av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
										J = av | o<<14
										aw = base.I32_extend8_s(av)
										if 0 <= aw {
											*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|u<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
											h = 5
										} else {
											ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
											K = ax&255 | u<<14
											v = u | o<<7
											if 0 <= ax {
												*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
												h = 6
											} else {
												ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
												az = ay&255 | J<<14
												if 0 <= ay {
													aA = 7
													*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(az&-266354561|K<<(uint(aA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
													h = aA
												} else {
													aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
													aC = aB&255 | K<<14
													aD = az & 2080895
													if 0 <= aB {
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC&-266354561|aD<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
														h = 8
													} else {
														bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
														aE = 15
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC<<8&532709120|(bb|aD<<(uint(aE)%32))) | base.I64_extend_i32_u(int32(uint32(aw)>>3)&aE|v<<4)<<32
														h = 9
													}
												}
											}
										}
									}
								}
							}
						}
						bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
						w = h
						p = bc & 2147483647
					}
				}
			}
			aF = ba - 1
			if p < aF {
				aG = p
			} else {
				aG = aF
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aG
			d = w + c
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			L = 0
			*(*int32)(unsafe.Add(a, uint32(l3))) = L
			aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
			N = aH & 255
			if L <= aH {
				z = 1
				A = N
			} else {
				aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
				aJ = aI & 255
				if 0 <= aI {
					z = 2
					A = N<<7&16256 | aJ
				} else {
					aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
					if 0 <= aK {
						z = 3
						A = aJ<<7&16256 | N<<14&2080768 | aK
					} else {
						i = k + 8
						O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
						if 0 <= O {
							*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O) & 255
							j = 1
						} else {
							aL = 255
							aM = O & aL
							aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
							P = aN & aL
							if 0 <= aN {
								*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | P)
								j = 2
							} else {
								aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
								q = (aO&127 | aM<<14) & 2080895
								if 0 <= aO {
									*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(q | P<<7&16256)
									j = 3
								} else {
									aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
									x = (P<<14 | aP&127) & 2080895
									if 0 <= aP {
										*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | q<<7)
										j = 4
									} else {
										aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
										Q = aQ | q<<14
										aR = base.I32_extend8_s(aQ)
										if 0 <= aR {
											*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(Q|x<<7) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
											j = 5
										} else {
											aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
											R = aS&255 | x<<14
											y = x | q<<7
											if 0 <= aS {
												*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|Q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
												j = 6
											} else {
												aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
												aU = aT&255 | Q<<14
												if 0 <= aT {
													aV = 7
													*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|R<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
													j = aV
												} else {
													aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
													aX = aW&255 | R<<14
													aY = aU & 2080895
													if 0 <= aW {
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
														j = 8
													} else {
														bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
														aZ = 15
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(bd|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|y<<4)<<32
														j = 9
													}
												}
											}
										}
									}
								}
							}
						}
						be = *(*int32)(unsafe.Add(a, uint32(k)+8))
						z = j
						A = be & 2147483647
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = z + d
			a0 = A
			a1 = L
		}
		a2 = a0 + a1 - 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	m.G0 = k + 16
	return
}
func Fn21265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Z, s, t, e, i, aa, u, v, w, n, f, o, x, y, z int32
	var A, B, j, ab, C, D, g, E, F, p, h, ac, G, H, q, k int32
	var ad, I, J, K, L, N, d, l, O, P, Q, R, S, T, U, V int32
	var r, ae, W, X, Y, b int32
	c = 0
	if l1 <= c {
		goto i
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = Z - 97
	if int32(1)<<(uint(s)%32)&1065233 != 0 {
		goto j
	}
	t = 0
k:
	if t != 0 {
		n = c
		goto b
	}
	e = 1
	if l1 == e {
		f = e
		o = e
		goto d
	}
	i = e
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	u = aa - 97
	if int32(1)<<(uint(u)%32)&17842449 != 0 {
		goto m
	}
	v = 0
n:
	if v != 0 {
		n = i
		goto b
	}
	w = i + 1
	if l1 != w {
		i = w
		goto l
	}
	f = l1
	o = e
d:
	x = f + 1
	if l1 <= x {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x))))
	z = y - 97
	if int32(1)<<(uint(z)%32)&1065233 != 0 {
		goto o
	}
	A = 0
p:
	if A == 0 {
		goto q
	}
r:
	B = f + 2
	if B == l1 {
		b = c
		goto a
	}
	j = B
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	C = ab - 97
	if 20 < uint32(C) {
		goto e
	}
	if int32(1)<<(uint(C)%32)&1065233 == 0 {
		goto e
	}
	D = j + 1
	if l1 != D {
		j = D
		goto s
	}
	b = c
a:
	return b
b:
	f = n
	o = 0
	goto d
i:
	n = c
	goto b
j:
	t = base.B2i32(uint32(s) <= 20)
	goto k
m:
	v = base.B2i32(uint32(u) <= 24)
	goto n
f:
	E = g + 2
	F = l0 + E
	p = 0
	h = l1 - E
	if h <= p {
		d = p
		l = 1
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = ac - 97
	if int32(1)<<(uint(G)%32)&17842449 != 0 {
		goto t
	}
	H = 0
u:
	if H == 0 {
		goto v
	}
	N = p
w:
	d = N
	l = 0
c:
	O = d + 1
	if h <= O {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(F+O))))
	Q = P - 97
	if int32(1)<<(uint(Q)%32)&1065233 != 0 {
		goto x
	}
	R = 0
y:
	if R == 0 {
		goto z
	}
h:
	if d+2 == h {
		goto g
	}
	T = d + g + 4
	U = 1
	V = T - l1
	r = l0 + T
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	W = ae - 97
	if 20 < uint32(W) {
		b = U
		goto a
	}
	if int32(1)<<(uint(W)%32)&1065233 == 0 {
		b = U
		goto a
	}
	X = 1
	Y = V + X
	if Y != 0 {
		V = Y
		r = r + X
		goto A
	}
g:
	b = 0
	goto a
o:
	A = base.B2i32(uint32(z) <= 20)
	goto p
q:
	if o^1|base.B2i32(y != 121) != 0 {
		g = f
		goto f
	}
	goto r
B:
	g = j - 1
	goto f
e:
	goto B
t:
	H = base.B2i32(uint32(G) <= 24)
	goto u
v:
	q = 1
	if h == q {
		d = q
		l = q
		goto c
	}
	k = 3
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+g)))))
	I = ad - 97
	if int32(1)<<(uint(I)%32)&17842449 != 0 {
		goto D
	}
	J = 0
E:
	if J != 0 {
		goto F
	}
	K = 1
	L = k + K
	if l1-g != L {
		k = L
		goto C
	}
	d = h
	l = K
	goto c
F:
	N = k - 2
	goto w
D:
	J = base.B2i32(uint32(I) <= 24)
	goto E
x:
	R = base.B2i32(uint32(Q) <= 20)
	goto y
z:
	S = 1
	if l^S|base.B2i32(P != 121) != 0 {
		b = S
		goto a
	}
	goto h
	goto h
}
func Fn21731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, ap, aq, ar, as, q, at, g, au, av, aw, ax, ay, O, P, Q int32
	var az, aA, aB, R, S, T, aC, aD, U, aE, V, W, X, aF, aG, Y int32
	var aH, x, y, Z, aI, z, A, aa, B, c, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, r, ab, ac, ad, ae, af, aY int32
	var ag, ah, h, aZ, i, a0, C, d, D, j, a1, a2, s, a3, k, a4 int32
	var a5, t, a6, b, a7, a8, a9, ba, E, F, bb, G, H, bc, bd, p int32
	var e, I, J, l, be, bf, u, bg, n, bh, bi, v, bj, o, bk, bl int32
	var bm, bn, K, bo, w, bp, bq, br, bs, bt, bu, ai, bv, bw, bx, by int32
	var bz int32
	var bA, bB, aj, bC, bD, L, bE, bF, N, bG, bH, ak, al, f, am, bI int64
	var bJ, bK, bL, an, bM, bN, bO int64
	_ = ax
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < 0 {
		goto o
	}
	if uint32(l1) <= 9 {
		goto p
	}
q:
	q = l0 + 1056
	at = m.G0
	g = at - 32
	m.G0 = g
	au = Fn27772(m, 24459136, g+16)
	a = m.M
	if au == 0 {
		goto r
	}
	ax = Fn27771(m, g)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = bB
	O = ay
s:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(q))) = aj
	m.G0 = g + 32
	P = l0 + 1072
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	bD = *(*int64)(unsafe.Add(a, uint32(P)))
	L = bC - bD
	if 9223372036853 < L {
		goto t
	}
	if L < -9223372036853 {
		goto u
	}
	bE = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(P)+8)))
	N = bE + L*1000000 - bF
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1360)) = N
	if l0 == 0 {
		goto d
	}
	if 12 < uint32(l1) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q)+280))
	if az == 0 {
		goto d
	}
	Fn21743(m, l0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = aB + 36
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(uint32(S) >> 6)
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(T) < uint32(aC) {
		goto v
	}
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = aE + 60
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(uint32(W) >> 6)
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(X) < uint32(aF) {
		goto x
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = aH + 36
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(Z) <= uint32(y) {
		B = 1
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	z = aI + y<<3
	A = y ^ -1 + Z
z:
	ak = *(*int64)(unsafe.Add(a, uint32(z)))
	al = 0
	aa = base.B2i32(ak == al)
	if ak != al {
		B = aa
		goto l
	}
	if A != 0 {
		z = z + 8
		A = A - 1
		goto z
	}
	B = aa
l:
	if B != 0 {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+444))
	if ab == 0 {
		goto e
	}
	ac = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r)+444)) = ac
	if ac != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
e:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae == ad {
		goto a
	}
	af = ae + 208
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	ag = aY & 1
	if ag != 0 {
		goto C
	}
D:
	if ag == 0 {
		goto a
	}
	br = 12
	*(*uint8)(unsafe.Add(a, uint32(l0)+1868)) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	bt = bs & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+1756)) = uint8(bt)
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if bO < 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bu&8 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ai != 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, _consts[109]))
	if bx <= 0 {
		goto a
	}
F:
	Fn21522(m, l0, 8920079, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
a:
	bz = m.G0
	m.G0 = bz + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn21769(m, l0, 7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn21769(m, l0, 9)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn21769(m, l0, 8)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto q
	}
b:
	return
r:
	bA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aw = base.I32_div_s(av, int32(1000))
	aj = bA
	O = aw
	goto s
t:
	N = 9223372036854775807
	goto k
u:
	N = int64(-9223372036854775807 - 1)
	goto k
v:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	U = aD + T<<3
	bG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = bG & base.I64_rotl(int64(-2), base.I64_extend_i32_u(S))
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	Y = aG + X<<3
	bH = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bH & base.I64_rotl(int64(-2), base.I64_extend_i32_u(W))
	goto y
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aK = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aK].(func(*base.Module, int32))(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 0
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aN = aM & 65503
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(c)+240))
	aP = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aP].(func(*base.Module, int32))(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aS = aR & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+248))
	aU = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aU].(func(*base.Module, int32))(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aX = aW & 65407
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aX)
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	h = l0 + 1728
	aZ = m.G0
	i = aZ - 32
	m.G0 = i
	if ah == 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if a0&1 == 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	C = i
	d = ah
	D = i
m:
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if f < am {
		goto G
	}
	if f <= am {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if f <= bJ {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a5 == 0 {
		b = k
		goto g
	}
	t = k
I:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	a6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	C = t
	d = a6
	goto m
c:
	m.G0 = i + 32
	goto D
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bK != f {
		goto c
	}
	if b != h {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto L
	}
	if H != 0 {
		goto M
	}
	K = 0
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bo
	w = K
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	bq = bp & 254
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	goto c
O:
	b = d
	goto g
f:
	goto O
G:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if bI <= f {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		b = j
		goto g
	}
	s = j
Q:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	d = a3
	D = s
	goto m
P:
	s = d
	goto Q
H:
	t = d
	goto I
J:
	E = b
R:
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F == 0 {
		goto c
	}
	if F != h {
		E = F
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	w = b
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bL
	w = G
	goto h
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = bc
	goto h
M:
	bd = m.G0
	p = bd - 32
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	e = H
	I = p
	J = p
n:
	an = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if f < an {
		goto S
	}
	if f <= an {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto i
	}
	bN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if f <= bN {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bi == 0 {
		o = n
		goto j
	}
	v = n
U:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = v
	bj = *(*int32)(unsafe.Add(a, uint32(v+4)))
	e = bj
	I = v
	goto n
j:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bn
	K = o
	goto N
V:
	o = e
	goto j
i:
	goto V
S:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto i
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if bM <= f {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf == 0 {
		o = l
		goto j
	}
	u = l
X:
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	e = bg
	J = u
	goto n
W:
	u = e
	goto X
T:
	v = e
	goto U
E:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bv <= 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < bw {
		goto F
	}
	goto a
	goto a
}
func Fn22024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, c, v, d, w, x, y, e, f, z, g, h, A, i, B int32
	var j, C, D, E, k, l, F, n, o, G, H, p, I, J, K, q int32
	var r, L, s, t, N int32
	var O, P int64
	u = m.G0
	b = u - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch c {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c < i {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if H&8 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[111]))
	if K <= 0 {
		goto a
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = q & 15
	if uint32(r) <= 10 {
		goto g
	}
	s = 9139163
h:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = P
	*(*int64)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	if 0 <= base.I32_extend8_s(q) {
		goto i
	}
	t = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Fn21528(m, l1, 9007329, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return
c:
	if l1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if v&8 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if d != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[111]))
	if y <= 0 {
		goto a
	}
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = e & 15
	if uint32(f) <= 10 {
		goto m
	}
	g = 9139163
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	if 0 <= base.I32_extend8_s(e) {
		goto o
	}
	h = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	Fn21528(m, l1, 9006693, b - -64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w <= 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	if 0 < x {
		goto l
	}
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[112])))
	g = z
	goto n
o:
	h = 9085355
	goto p
b:
	return
d:
	if l1 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if B&8 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	if E <= 0 {
		goto a
	}
r:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = k & 15
	if uint32(l) <= 10 {
		goto s
	}
	n = 9139163
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if 0 <= base.I32_extend8_s(k) {
		goto u
	}
	o = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	Fn21528(m, l1, 9242107, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C <= 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	if 0 < D {
		goto r
	}
	goto a
s:
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[112])))
	n = F
	goto t
u:
	o = 9085355
	goto v
e:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I <= 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	if 0 < J {
		goto f
	}
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[112])))
	s = L
	goto h
i:
	t = 9085355
	goto j
}
func Fn22057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, d, D, p, f, E, q, r, F, G, H, I, J, c, K int32
	var g, L, N, k, s, h, O, P, t, Q, u, v, e, l, i, n int32
	var R, S, T, o, U, V, W, w, j, X, Y, Z, aa, ab, ac, x int32
	var y, ad, z, ae, af, ag, ah, ai, aj, A, ak, B, al int32
	var am, an int64
	C = m.G0
	b = C - 304
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&8 == 0 {
		goto d
	}
	f = d + 128
h:
	if d == 0 {
		goto e
	}
	if f != d+128 {
		goto e
	}
	Fn21498(m, l0, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	if l1&3 == 0 {
		goto b
	}
	q = b + 24
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = Fn28022(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	G = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, _consts[113]))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 1, I+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	s = 0
	h = Fn22055(m, l0, c, l1, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto c
	}
	if f != B+128 {
		goto c
	}
	Fn21500(m, l0, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	m.G0 = b + 304
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto c
	}
	f = p + 164
	goto h
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(L)
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, c+37, N, g)
f:
	k = l0 + 1056
	Fn22200(m, k)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	goto j
l:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+28))
	x = 1
	y = ac + x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y - x
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[114]))
	if ag <= 0 {
		goto b
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(l1) <= 7 {
		goto o
	}
	A = 9139163
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	Fn21525(m, l0, 8560462, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(P)
	t = b + 36 | 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = 254
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) <= uint32(v) {
		goto q
	}
	e = v
r:
	if e == 0 {
		goto g
	}
	l = t
	i = Q
	n = e - 1
s:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		goto g
	}
	o = 1
	if n != 0 {
		l = l + o
		i = i + o
		n = n - o
		goto s
	}
g:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = Fn21683(m, e+t, 7, 8431268, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = V + e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = w
	j = Fn21549(m, f, b+36, w, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn21426(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aa].(func(*base.Module, int32))(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	e = u
	goto r
m:
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ae <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	if 0 < af {
		goto n
	}
	goto b
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[116])))
	A = aj
	goto p
}
func Fn22423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, N, f, o, O, P, b, d, p, q, r, s, t, u, g, h int32
	var i, j, v, w, x, y, z, A, B, c, k, e, C, D, l, E int32
	var F, G, Q, H, n, R, I, S, T, U, J, K, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(o<<(uint(O+(P^o))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
		goto b
	}
	p = d & 3
	if p != 0 {
		goto e
	}
	x = l2
	y = f
	z = l4
	A = d
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	B = y
	c = z + 16
	k = 0
g:
	e = x + k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = D - C
	l = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*int32)(unsafe.Add(a, uint32(c-l))) = E - D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+l))))
	*(*int32)(unsafe.Add(a, uint32(c))) = F - E
	G = k + l
	if A != G {
		B = F
		c = c + 16
		k = G
		goto g
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if Q == 0 {
		goto c
	}
	H = b + l1<<2
	n = H + 52
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	I = R - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	U = base.I32_div_u_s(S, T)
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	*(*int32)(unsafe.Add(a, uint32(H+12))) = 15033
a:
	ae = m.G0
	m.G0 = ae + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = l2
	r = f
	s = l4
	t = p
	u = d
h:
	g = s + 4
	h = 1
	i = q + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(g))) = j - r
	v = u - h
	w = t - h
	if w != 0 {
		q = i
		r = j
		s = g
		t = w
		u = v
		goto h
	}
	x = i
	y = j
	z = g
	A = v
	goto f
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch J - 1 {
	case 0:
		goto i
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
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15040
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15039
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15038
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15037
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15036
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15035
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15034
	goto a
p:
	return
}
func Fn22434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, f, l, Q, R, b, e, n, o, p, q, r, s, g, h int32
	var i, t, u, v, w, x, y, z, d, A, c, B, C, D, j, E int32
	var F, G, H, I, S, J, k, T, K, U, V, W, L, N, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto d
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	l = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(l<<(uint(Q+(R^l))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
		goto b
	}
	n = e & 3
	if n != 0 {
		goto e
	}
	w = l2
	x = f
	y = l4
	z = e
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	d = w
	A = x
	c = y + 16
	B = z
g:
	C = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - A
	D = 8
	j = 4
	E = int32(*(*int16)(unsafe.Add(a, uint32(d+j))))
	*(*int32)(unsafe.Add(a, uint32(c-D))) = E - C
	F = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = F - E
	G = d + D
	H = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - F
	I = B - j
	if I != 0 {
		d = G
		A = H
		c = c + 16
		B = I
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if S == 0 {
		goto c
	}
	J = b + l1<<2
	k = J + 52
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	K = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	W = base.I32_div_u_s(U, V)
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(J+12))) = 15044
a:
	ag = m.G0
	m.G0 = ag + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = l2
	p = f
	q = l4
	r = n
	s = e
h:
	g = q + 4
	h = o + 2
	i = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - p
	t = 1
	u = s - t
	v = r - t
	if v != 0 {
		o = h
		p = i
		q = g
		r = v
		s = u
		goto h
	}
	w = h
	x = i
	y = g
	z = u
	goto f
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch L - 1 {
	case 0:
		goto i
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
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[ae].(func(*base.Module, int32))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15051
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15050
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15049
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15048
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15047
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15046
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15045
	goto a
p:
	return
}
func Fn22444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, f, l, Q, R, b, e, n, o, p, q, r, s, g, h int32
	var i, t, u, v, w, x, y, z, d, A, c, B, C, D, j, E int32
	var F, G, H, I, S, J, k, T, K, U, V, W, L, N, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	l = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(l<<(uint(Q+(R^l))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
		goto b
	}
	n = e & 3
	if n != 0 {
		goto e
	}
	w = l2
	x = f
	y = l4
	z = e
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	d = w
	A = x
	c = y + 16
	B = z
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - A
	D = 8
	j = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+j))))
	*(*int32)(unsafe.Add(a, uint32(c-D))) = E - C
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = F - E
	G = d + D
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - F
	I = B - j
	if I != 0 {
		d = G
		A = H
		c = c + 16
		B = I
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if S == 0 {
		goto c
	}
	J = b + l1<<2
	k = J + 52
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	K = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	W = base.I32_div_u_s(U, V)
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(J+12))) = 15055
a:
	ag = m.G0
	m.G0 = ag + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = l2
	p = f
	q = l4
	r = n
	s = e
h:
	g = q + 4
	h = o + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - p
	t = 1
	u = s - t
	v = r - t
	if v != 0 {
		o = h
		p = i
		q = g
		r = v
		s = u
		goto h
	}
	w = h
	x = i
	y = g
	z = u
	goto f
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch L - 1 {
	case 0:
		goto i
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
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[ae].(func(*base.Module, int32))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15062
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15061
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15060
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15059
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15058
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15057
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15056
	goto a
p:
	return
}
func Fn23356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, Y, o, Z, c, aa, x, y, z, A, ab, j, k, B, C int32
	var ac, l, n, d, ad, ae, af, ag, ah, ai, aj int32
	var D, p, f, E, F, G, H, g, q, r, I, J, K, L, s, t int64
	var N, O, h, P, Q, R, S, i, u, v, T, U, V, W, w, e int64
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		goto c
	}
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto f
	}
	Fn22907(m, l0, l1, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
f:
	o = Fn22890(m, l0, 2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Fn22890(m, l0, 1, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	D = base.I64_extend_i32_s(o)
	if 0 < l2 {
		goto g
	}
	t = D + base.I64_extend_i32_s(l2)
	if t <= -235 {
		goto h
	}
	l = c
	h = t
i:
	P = base.I64_extend_i32_s(l)
	if o < 6 {
		i = h
		goto d
	}
	if 5 < h {
		i = h
		goto d
	}
	Q = 12
	R = base.I64_rem_s(P*Q+17, int64(19))
	if R < 0 {
		goto j
	}
	S = Q
k:
	i = h - base.I64_extend_i32_u(base.B2i32(R < S))
d:
	if 0 <= i {
		d = l
		e = i
		goto b
	}
	n = l - 1
	u = i
	v = P*12 + 5
l:
	T = u + 13
	if 18446744073709551608 < uint64(u) {
		goto m
	}
	U = base.I64_rem_s(v, int64(19))
	V = 12
	if U < 0 {
		goto n
	}
	W = V
o:
	w = T - base.I64_extend_i32_u(base.B2i32(U < W))
	if w < 0 {
		n = n - 1
		u = w
		v = v - V
		goto l
	}
	d = n
	e = w
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn22892(m, l0, 2, base.I32_wrap_i64(e))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22892(m, l0, 1, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto c
	}
a:
	return
g:
	p = D + base.I64_extend_i32_u(l2)
	if 235 <= p {
		goto p
	}
	j = c
	f = p
q:
	E = base.I64_extend_i32_s(j)
	if 4 < o {
		g = f
		goto e
	}
	if f < 5 {
		g = f
		goto e
	}
	F = 12
	G = base.I64_rem_s(E*F+17, int64(19))
	if G < 0 {
		goto r
	}
	H = F
s:
	g = f + base.I64_extend_i32_u(base.B2i32(G < H))
e:
	if g < 13 {
		d = j
		e = g
		goto b
	}
	k = j + 1
	q = g
	r = E*12 + 29
t:
	I = q - 13
	if q < 18 {
		goto u
	}
	J = base.I64_rem_s(r, int64(19))
	K = 12
	if J < 0 {
		goto v
	}
	L = K
w:
	s = I + base.I64_extend_i32_u(base.B2i32(J < L))
	if 13 <= uint64(s) {
		k = k + 1
		q = s
		r = r + K
		goto t
	}
	d = k
	e = s
	goto b
p:
	x = base.I32_wrap_i64(p)
	y = base.I32_div_u_s(x, int32(235))
	z = y * 19
	A = c + z
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if base.B2i32(z < 0)^base.B2i32(A < c) == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = ab
		f = base.I64_extend_i32_u(x - y*235)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
r:
	H = -7
	goto s
u:
	d = k
	e = I
	goto b
v:
	L = -7
	goto w
h:
	N = 0 - t
	O = base.I64_div_u_s(N, int64(235))
	B = base.I32_wrap_i64(O) * -19
	C = c + B
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	if base.B2i32(B < 0)^base.B2i32(C < c) == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
		l = ac
		h = O*235 - N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
j:
	S = -7
	goto k
m:
	d = n
	e = T
	goto b
n:
	W = -7
	goto o
}
func Fn23687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, aO, aP, w, W, g, aQ, X, h, Y int32
	var x, aR, aS, p, aT, Z, y, aU, aV, i, q, aa, z, ab, aW, ac int32
	var aX, aY, ad, ae, c, af, aZ, a0, a1, a2, r, A, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, f, ag, ah, ai, aj, s, ak, B, C, al, D, bb int32
	var bc, am, E, an, F, G, ao, bd, H, I, J, t, K, be, bf, ap int32
	var aq, L, N, O, P, ar, Q, as, bg, at, bh, bi, au, j, bj, bk int32
	var bl, bm, av, bn, bo, bp, bq, br, bs, aw, ax, ay, d, bt, e, bu int32
	var bv, bw, az, aA, aB, bx, k, by, bz, bA, bB, bC, bD, l, R, bE int32
	var aC, n, aD, S, bF, bG, u, bH, T, bI, bJ, o, v, aE, U, aF int32
	var bK, aG, bL, bM, aH, V, bN, bO, bP, bQ, bR int32
	var bS int64
	_ = bQ
	aI = m.G0
	b = aI - 144
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	m.T0[aK].(func(*base.Module, int32, int32, int32))(m, b+120, l2, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aM {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aN < aO+aP {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	g = b + 120
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aQ <= w {
		ae = w
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = 0
	y = *(*int32)(unsafe.Add(a, uint32(aT+Z)))
	if Z <= y {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = p
	q = aV + y&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = q
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aa != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+0)))
	ad = aY
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ad
	ae = 1
k:
	if ae == 0 {
		goto b
	}
	c = 1
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aZ = Fn28015(m, af, 8700306)
	a = m.M
	if aZ != 0 {
		goto q
	}
r:
	l = b + 120
	R = 0
	if c < R {
		V = R
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bE <= c {
		V = R
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if aC != 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bH+c<<2)))
	if 0 <= T {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = u
	v = bJ + T&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = v
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aE != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+c<<2)))
	aH = bM
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aH
	V = 1
h:
	if V != 0 {
		c = c + 1
		goto p
	}
b:
	bQ = Fn23438(m, b+104)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
g:
	m.G0 = b + 144
	return
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto g
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(X+0))))
	if !(x < Y) {
		aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		q = aS + x - Y
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	q = aR + x
	goto e
m:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = p
	q = aU + y
	goto e
n:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aa+0))))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ab <= z {
		goto w
	}
	ac = z
x:
	ad = ac | 1610612736
	goto o
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ac = aW + (z - ab)
	goto x
y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bN == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(a0+a1<<2))) = af
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = b + 92
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	if A == 0 {
		goto z
	}
	a3 = Fn28022(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a3
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	Fn25431(m, a2, b, a4+a5, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, b+68, l2, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ba {
		goto b
	}
	f = b + 68
	ag = 8485724
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao <= 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = ao
	J = ah
D:
	t = int32(uint32(I+J) >> 1)
	K = *(*int32)(unsafe.Add(a, uint32(bd+t<<2)))
	if 0 <= K {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = bf + K&2147483647
F:
	aq = Fn28015(m, ag, ap)
	a = m.M
	if aq < 0 {
		goto G
	}
	if aq == 0 {
		O = t
		P = H
		goto i
	}
	L = I
	N = t + 1
H:
	if N < L {
		I = L
		J = N
		goto D
	}
	j = 0
c:
	if j == 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l2, b - -64, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(av)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25471(m, b+8, bl, bn, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = Fn25427(m, b+104, br, bs)
	a = m.M
	if aw <= 1 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = 1
	d = ax + ay
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	e = int32(uint32(bt) >> (uint(ay) % 32))
	if e <= 80 {
		goto K
	}
	if uint32(e) <= 107 {
		goto L
	}
	if uint32(e) <= 125 {
		goto M
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 126 {
		goto N
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	k = bx | (aA<<16 | aB<<24 | az<<8)
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(by+bz<<2))) = k
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA + 1
O:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bB != 0 {
		goto P
	}
Q:
	if aw < 2 {
		goto b
	}
	goto r
z:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto A
i:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ar != 0 {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+O<<2)))
	au = bi
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = au
	j = 1
	goto c
B:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj <= 0 {
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	B = aj
	C = ah
U:
	al = B + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ai+al&-2))))
	if D < ak {
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	am = bc + D + (0 - ak)
W:
	E = int32(uint32(al) >> 1)
	an = Fn28015(m, ag, am)
	a = m.M
	if an < 0 {
		goto X
	}
	if an == 0 {
		O = E
		P = s
		goto i
	}
	F = B
	G = E + 1
Y:
	if G < F {
		B = F
		C = G
		goto U
	}
	j = 0
	goto c
T:
	j = 0
	goto c
V:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = bb + D
	goto W
X:
	F = E
	G = C
	goto Y
C:
	j = 0
	goto c
E:
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ap = be + K
	goto F
G:
	L = t
	N = J
	goto H
R:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(ar+O<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if as <= Q {
		goto Z
	}
	at = Q
aa:
	au = at | 1610612736
	goto S
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(P)+28))
	at = bg + (Q - as)
	goto aa
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto O
K:
	k = e - 16
	goto d
L:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = bu | e<<8 - 20736
	goto d
M:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = bv | (e<<16 | bw<<8) - 7077888
	goto d
N:
	k = aA<<8 | aB<<16 | az
	goto d
P:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Q
s:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aC+c<<1))))
	if !(S < aD) {
		bG = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		v = bG + S - aD
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	v = bF + S
	goto f
t:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = u
	v = bI + T
	goto f
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aE+c<<1))))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aF <= U {
		goto ab
	}
	aG = U
ac:
	aH = aG | 1610612736
	goto v
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aG = bK + (U - aF)
	goto ac
}
func Fn24286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aA, c, aB, J, K, L, aC, aD, aE, aF, aG, N, j, b, aH int32
	var O, k, P, Q, aI, r, R, s, S, aJ, t, l, u, T, U, V int32
	var g, aK, W, v, aL, X, Y, Z, aa, aM, w, n, aN, ab, ac, x int32
	var aO, y, ad, z, ae, aP, A, o, B, af, ag, ah, h, aQ, ai, C int32
	var aR, aj, ak, al, am, aS, D, p, aT, an, ao, aU, E, aV, e, aW int32
	var f, aX, ap, aY, aq, aZ, ar, i, as, at, au, a0, av, aw, ax, ay int32
	var a1, az, a2, a3, a4, F, G, a5, a6, q, a7, a8, a9, H, ba, bb int32
	var bc, d int32
	I = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if J < I {
		goto n
	}
	K = J >> 5
o:
	if K == 0 {
		d = I
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+100))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	j = base.I32_extend16_s(N)
	if j < 0 {
		goto p
	}
	b = j >> 5
q:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	O = 1
	k = aH & O
	P = N & O
	if aE != 0 {
		goto r
	}
	if P != 0 {
		goto s
	}
	if k != 0 {
		goto t
	}
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto u
	}
	y = aO
v:
	ad = 0
	if ad < b {
		goto w
	}
	z = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ae&1 != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = base.I32_extend16_s(ae)
	if A < 0 {
		goto z
	}
	o = A >> 5
A:
	if x < o {
		goto B
	}
	B = o
C:
	af = o - B
	if b < af {
		goto D
	}
	ag = af
E:
	ah = 0
	if ah <= b {
		goto F
	}
	h = ah
G:
	if y == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = b & (b >> 31) << 1
	C = y + ai
	if z < 0 {
		goto I
	}
	aj = z
J:
	if aj != h {
		goto K
	}
	ak = 1
	if h == 0 {
		D = ak
		goto h
	}
	if A&2 != 0 {
		goto L
	}
	al = aQ
M:
	am = B<<1 + al
	if am == C {
		D = ak
		goto h
	}
	aS = Fn26970(m, am, C, h)
	a = m.M
	D = base.B2i32(aS == 0)
h:
	p = D
d:
	if p == 0 {
		d = x
		goto b
	}
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if an < 0 {
		goto O
	}
	ao = an >> 5
P:
	d = ao
b:
	m.G0 = c + 16
	return d
n:
	K = aB
	goto o
a:
	return 0
p:
	b = aG
	goto q
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = Fn24505(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if E == 0 {
		goto Q
	}
	e = Fn24611(m, E, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = Fn24611(m, E, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ap = Fn24265(m, e, c+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aq = Fn24265(m, f, c+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aq == -1 {
		G = ap
		goto f
	}
	ar = aq
	i = ap
j:
	as = int32(uint32(i) >> 16)
	if as != 0 {
		goto R
	}
	a3 = Fn24265(m, e, c+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	i = a3
	goto j
r:
	if P != 0 {
		goto S
	}
	if k != 0 {
		goto e
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto T
	}
	r = aI
U:
	R = 0
	if R < b {
		goto V
	}
	s = R
W:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if S&1 != 0 {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(S)
	if t < 0 {
		goto Y
	}
	l = t >> 5
Z:
	if Q < l {
		goto aa
	}
	u = l
ab:
	T = l - u
	if b < T {
		goto ac
	}
	U = T
ad:
	V = 0
	if V <= b {
		goto ae
	}
	g = V
af:
	if r == 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = b & (b >> 31) << 1
	v = r + W
	if s < 0 {
		goto ah
	}
	X = s
ai:
	if X != g {
		goto aj
	}
	Y = 1
	if g == 0 {
		w = Y
		goto k
	}
	if t&2 != 0 {
		goto ak
	}
	Z = aK
al:
	aa = u<<1 + Z
	if aa == v {
		w = Y
		goto k
	}
	aM = Fn26970(m, aa, v, g)
	a = m.M
	w = base.B2i32(aM == 0)
k:
	n = w
g:
	if n == 0 {
		goto e
	}
am:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ab < 0 {
		goto an
	}
	ac = ab >> 5
ao:
	d = ac
	goto b
S:
	if k != 0 {
		goto am
	}
	goto e
T:
	r = l2 + 6
	goto U
V:
	s = b
	goto W
X:
	n = 0
	goto g
Y:
	l = aJ
	goto Z
aa:
	u = Q
	goto ab
ac:
	U = b
	goto ad
ae:
	g = U
	goto af
ag:
	n = base.B2i32(g == 0)
	goto g
ah:
	aL = Fn26959(m, v+W)
	a = m.M
	X = aL
	goto ai
aj:
	n = 0
	goto g
ak:
	Z = l1 + 6
	goto al
an:
	ac = aN
	goto ao
s:
	if k != 0 {
		goto N
	}
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	y = l2 + 6
	goto v
w:
	z = b
	goto x
y:
	p = 0
	goto d
z:
	o = aP
	goto A
B:
	B = x
	goto C
D:
	ag = b
	goto E
F:
	h = ag
	goto G
H:
	p = base.B2i32(h == 0)
	goto d
I:
	aR = Fn26959(m, C+ai)
	a = m.M
	aj = aR
	goto J
K:
	p = 0
	goto d
L:
	al = l1 + 6
	goto M
O:
	ao = aT
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d = 0
	goto b
l:
	if e == 0 {
		d = H
		goto b
	}
	ba = Fn24262(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn24939(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = H
	goto b
c:
	a7 = Fn24262(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn24939(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = q
	goto l
f:
	a5 = Fn24264(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = a5 - base.B2i32(G != -1)
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	F = 0
	if f == F {
		H = F
		goto l
	}
	q = F
	goto c
R:
	at = int32(uint32(ar) >> 16)
	if at == 0 {
		goto m
	}
	aw = at
ap:
	ax = 0
	if i == -1 {
		q = ax
		goto c
	}
	if aw != as {
		q = ax
		goto c
	}
	ay = Fn24265(m, e, c+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	az = Fn24265(m, f, c+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if az != -1 {
		ar = az
		i = ay
		goto j
	}
	G = ay
	goto f
m:
	au = Fn24265(m, f, c+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	av = int32(uint32(au) >> 16)
	if av == 0 {
		goto m
	}
	if au == -1 {
		G = i
		goto f
	}
	aw = av
	goto ap
}
func Fn24575(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, q, l, n, g, J, ak, K, r, L, N, d, O, e, al, P int32
	var am, an, ao, s, t, Q, u, v, R, w, S, ap, T, U, V, h int32
	var aq, ar, i, as, at, b, W, au, av, aw, X, ax, ay, Y, az, aA int32
	var aB, Z, o, aC, aa, aD, ab, x, aE, aF, aG, aH, y, z, aI, aJ int32
	var aK, aL, A, ac, B, c, aM, f, aN, aO, aP, aQ, ad, aR, aS, aT int32
	var ae, aU, aV, j, aW, af, p, aX, ag, aY, ah, C, aZ, a0, a1, a2 int32
	var D, E, a3, a4, a5, a6, F, ai, G, a7, a8, H, a9, ba, bb, I int32
	var aj int64
	_ = a7
	k = 0
	q = m.G0
	l = q + -64
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(n)+44))
	J = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J&12 != 0 {
		goto i
	}
	K = k
j:
	r = g ^ (J<<8 ^ K)
	if g <= 0 {
		h = r
		goto c
	}
	L = g & 3
	N = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 4 <= uint32(g) {
		goto k
	}
	Q = r
	u = k
l:
	v = N + u<<2
	R = Q
	w = u
	S = L
m:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	T = int32(int64(ap<<(uint(w)%32)) ^ int64(R))
	U = 1
	V = S - U
	if V != 0 {
		v = v + 4
		R = T
		w = w + U
		S = V
		goto m
	}
	h = T
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if ar == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 0
	i = Fn24574(m, l0, q+-4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if at <= 0 {
		goto o
	}
	H = k
p:
	if i == 0 {
		I = H
		goto d
	}
	a9 = Fn26607(m, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn24939(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	I = H
d:
	m.G0 = l - -64
	return I
i:
	K = ak
	goto j
k:
	d = N
	O = r
	e = k
q:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 4
	am = *(*int32)(unsafe.Add(a, uint32(d+P)))
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = int32(int64(int32(int64(int32(int64(int32(int64(al<<(uint(e)%32))^int64(O)))^int64(am<<(uint(e+1)%32))))^int64(an<<(uint(e+2)%32)))) ^ int64(ao<<(uint(e+3)%32)))
	t = e + P
	if t != g&2147483644 {
		d = d + 16
		O = s
		e = t
		goto q
	}
	if L == 0 {
		h = s
		goto c
	}
	Q = s
	u = t
	goto l
n:
	I = h
	goto d
a:
	return 0
o:
	b = q + -52
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if i == W {
		goto r
	}
	au = Fn26614(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = Fn26594(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax < X {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	az = Fn26616(m, ay, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = Fn26615(m, aA, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
e:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o <= aC {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa < aD {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI <= z {
		ac = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = Fn27076(m, aK, z)
	a = m.M
	A = aL
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ac = 1
u:
	if ac == 0 {
		goto v
	}
	B = h
w:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < 0 {
		G = B
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(c) <= 55295 {
		goto x
	}
	if uint32(c) <= 65535 {
		goto y
	}
	if 1114111 < uint32(c) {
		j = 128
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aS <= c {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>10)&4194302)+uint32(_consts[117]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)&126+aU<<1))))
	j = c&31 + aV<<2
b:
	aW = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	af = B ^ aW
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p <= aX {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < aY {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3 <= E {
		ai = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = Fn27076(m, a5, E)
	a = m.M
	F = a6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	ai = 1
C:
	if ai != 0 {
		B = af
		goto w
	}
	G = af
g:
	a7 = Fn26917(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	H = G
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aj = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 1
	A = 0
	goto f
t:
	ab = 1
	x = aa + ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = Fn26616(m, aE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = Fn26615(m, aG, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + ab
	A = 0
	goto f
v:
	G = h
	goto g
x:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aP<<2
	goto b
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c) < 56320 {
		goto D
	}
	ad = 0
E:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+ad+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aR<<2
	goto b
D:
	ad = 640
	goto E
z:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	j = aT
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 1
	F = 0
	goto h
B:
	ah = 1
	C = ag + ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = Fn26616(m, aZ, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = Fn26615(m, a1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + ah
	F = 0
	goto h
}
func Fn24580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, G, j, H, I, k, l, n, J, K, f, L, N, o, d int32
	var O, e, P, c, Q, R, p, S, g, T, U, V, b, q, W, X int32
	var Y, Z, r, aa, ab, ac, h, ad, ae, s, i, t, af, ag, ah, ai int32
	var u, v, aj, ak, al, am, w, an, ao, ap, x, y, z, A, B, aq int32
	var ar, as, at, C, au, av, aw, D, ax, ay int32
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto i
	}
	switch l1 {
	case 0:
		f = 2048
		goto d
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
		d = 16
		goto b
	case 7:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
i:
	return
b:
	if l2 == d {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if l2 != -1 {
		goto l
	}
	if e != c {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Q & base.I32_rotl(int32(-2), l1)
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if N&f != 0 {
		goto u
	}
	o = 16
v:
	d = o
	goto b
o:
	f = 1024
	goto d
r:
	f = 2
	goto d
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d = K >> 12
	goto b
p:
	f = 1
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	k = I & 768
	if k == 512 {
		goto w
	}
	l = 25
x:
	if k != 0 {
		goto y
	}
	n = 16
z:
	d = n
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if G&12 != 0 {
		goto A
	}
	j = 21
B:
	d = j
	goto b
A:
	j = 20
	goto B
w:
	l = 24
	goto x
y:
	n = l
	goto z
u:
	o = 17
	goto v
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = int32(int64(O) | int64(int32(1)<<(uint(l1)%32)))
	return
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R < 2 {
		goto C
	}
	p = Fn25472(m, 824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	if p == 0 {
		goto s
	}
	g = Fn24348(m, p, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	Fn26018(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V + 1
	b = g
D:
	switch l1 - 1 {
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
	default:
	}
	q = 2048
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X <= 0 {
		goto L
	}
a:
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = Fn24366(m, av, b, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	D = int32(1) << (uint(l1) % 32)
	if l2 == -1 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = int32(int64(ay) | int64(D))
	goto i
C:
	b = e
	goto D
j:
	return
K:
	B = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar <= 0 {
		goto N
	}
e:
	goto a
J:
	y = 1
	z = l2 + y
	if y<<(uint(z)%32)&393217 != 0 {
		goto O
	}
	A = 0
P:
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao <= 0 {
		goto Q
	}
k:
	goto a
H:
	v = 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak <= 0 {
		goto R
	}
f:
	goto a
G:
	t = 1024
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag <= 0 {
		goto S
	}
g:
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae <= 0 {
		goto T
	}
c:
	goto a
E:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab <= 0 {
		goto U
	}
h:
	goto a
L:
	switch l2 + 1 {
	case 0:
		goto V
	default:
	case 17:
		goto W
	case 18:
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
V:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (W^r)&q ^ r
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z & -2049
	goto a
X:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y | q
	goto a
U:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = ac & -13
	switch l2 + 1 {
	case 0:
		goto Y
	default:
	case 21:
		goto Z
	case 22:
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h | aa&12
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h | 4
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	goto h
T:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = s & -769
	switch l2 + 1 {
	case 0:
		goto ab
	default:
	case 17:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i | ad&768
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s | 768
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i | 512
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto c
S:
	switch l2 + 1 {
	case 0:
		goto af
	default:
	case 17:
		goto ag
	case 18:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
af:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (af^u)&t ^ u
	goto g
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai & -1025
	goto g
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah | t
	goto g
R:
	switch l2 + 1 {
	case 0:
		goto ai
	default:
	case 17:
		goto aj
	case 18:
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
ai:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (aj^w)&v ^ w
	goto f
aj:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am & -2
	goto f
ak:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al | v
	goto f
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = ap & -61441
	switch l2 + 1 {
	case 0:
		goto al
	case 1, 2, 3, 4, 16:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | an&61440
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | l2<<12
	goto k
O:
	A = base.B2i32(uint32(z) <= 18)
	goto P
N:
	switch l2 + 1 {
	case 0:
		goto an
	default:
	case 17:
		goto ao
	case 18:
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
an:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (aq^C)&B ^ C
	goto e
ao:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at & -3
	goto e
ap:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as | B
	goto e
M:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ax & int32(int64(D)^int64(int32(-1)))
	return
}
func Fn24591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, q, r, f, B, C, D, E, F, s, t, u, j, G, b int32
	var g, H, I, J, K, L, v, w, x, k, N, c, y, z, O, h int32
	var l, P, d, Q, i, n, R, e, A int32
	o = 8
	p = 20
	q = l2 + p
	r = l1 + p
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 <= f {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	b = E
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= g {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	c = K
f:
	if c == b {
		goto k
	}
	z = -2
	if b < 0 {
		d = z
		goto a
	}
	if b == 65534 {
		d = -1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 <= O {
		goto l
	}
	h = Fn25759(m, l0, b, l1+o, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if l&64512 != 55296 {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	d = P + l<<10 - 56613888
a:
	if c < 0 {
		e = z
		goto b
	}
	if c == 65534 {
		e = -1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= Q {
		goto m
	}
	i = Fn25759(m, l0, c, l2+o, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	if i == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if n&64512 != 55296 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 2
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	e = R + n<<10 - 56613888
b:
	if d < e {
		goto n
	}
	if d <= e {
		goto c
	}
	A = 1
o:
	return A
p:
	s = 1
	t = f + s
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<(uint(s)%32)))))
	if j&64512 != 55296 {
		b = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u+t<<1))))
	b = G + j<<10 - 56613888
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if f != B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = -1
	goto h
d:
	return 0
q:
	v = 1
	w = g + v
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x+g<<(uint(v)%32)))))
	if k&64512 != 55296 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g + 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x+w<<1))))
	c = N + k<<10 - 56613888
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if g != H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = -1
	goto j
k:
	y = 0
	if y <= b {
		goto c
	}
	A = y
	goto o
l:
	d = b
	goto a
m:
	e = c
	goto b
n:
	return -1
}
func Fn25031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, ap, c, aq, J, ar, as, at, au, K, av, b, aw, C, d, ax int32
	var ay, L, i, az, aA, aB, aC, aD, aE, aF, w, s, aG, D, aH, j int32
	var aI, aJ, N, k, aK, aL, l, aM, aN, aO, aP, aQ, aR, x, aS, g int32
	var O, P, aT, aU, aV, aW, Q, R, S, T, U, aX, t, n, V, y int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, W, a7, e, f, a8, a9, X int32
	var o, ba, bb, bc, bd, be, bf, bg, z, u, bh, E, bi, p, bj, bk int32
	var Y, q, bl, bm, r, bn, bo, bp, bq, br, bs, A, bt, h, Z, aa int32
	var bu, bv, bw, bx, ab, ac, ad, ae, af, by, v, F, bz, bA, bB, bC int32
	var bD, bE, ag, bF, bG, bH, bI, ah, ai, bJ, aj, ak, G, bK, al, H int32
	var bL, am, an, bM, bN, bO, I, bP, bQ, ao int32
	_, _, _, _, _, _, _ = aZ, a2, a4, bA, bC, bN, bP
	B = 0
	ap = m.G0
	c = ap + -64
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq <= B {
		goto s
	}
	ao = B
t:
	m.G0 = c - -64
	return ao
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, J, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = as
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	K = B
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	b = Fn26470(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if b < 0 {
		goto l
	}
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(b) < uint32(ax) {
		y = C
		goto f
	}
	if uint32(b) <= 65535 {
		goto v
	}
w:
	if b&-1024 != 55296 {
		goto x
	}
	D = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(D) < uint32(aH) {
		g = D
		goto d
	}
	j = D
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(aI) <= uint32(j) {
		t = 0
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(aJ) <= uint32(j) {
		g = j
		goto d
	}
	N = j & 6
	if 3 <= uint32(N) {
		goto z
	}
	n = int32(uint32(N) >> 1)
m:
	V = int32(uint32(n) >> 8)
	if V != 0 {
		goto A
	}
	y = n
f:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(aY) <= 31 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a2 = Fn26471(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if al < 0 {
		goto C
	}
	H = al >> 5
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = H + bL
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bM = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, an, 0-H, am)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	I = am
n:
	bP = Fn26714(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		ao = I
		goto t
	}
a:
	return 0
o:
	if G&255 != 0 {
		K = G
		goto u
	}
	goto l
A:
	a4 = Fn26725(m, c, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if uint32(V) < uint32(K&255) {
		goto p
	}
	switch n - 33154 {
	case 0, 2:
		goto p
	default:
		G = n
		goto o
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+40))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>8)))))
	if L == 0 {
		y = C
		goto f
	}
	if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&L == 0 {
		y = C
		goto f
	}
	goto w
b:
	n = t
	goto m
d:
	O = 0
	P = g & 65535
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(P) <= uint32(aT) {
		t = O
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if P == aU|1 {
		t = O
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(g&65535) < uint32(Q) {
		goto E
	}
	R = aW + (g - Q)
F:
	S = aV + R&65534
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	U = int32(uint32(T) >> 8)
	if T&128 == 0 {
		t = U
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	t = aX<<8 | U
	goto b
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b) <= 65535 {
		goto G
	}
	if uint32(b) <= 1114111 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = aF - 1
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(az+w<<1))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(s) < uint32(aG) {
		g = s
		goto d
	}
	if uint32(s) < 64512 {
		j = s
		goto y
	}
	n = int32(uint32(s)>>1) & 255 * 257
	goto m
G:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+int32(uint32(b)>>5)&134217726))))
	w = aB + b&63
	goto g
H:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if !(aC <= b) {
		aE = Fn26383(m, i, b)
		a = m.M
		w = aE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = aD - 2
	goto g
z:
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	l = b + int32(uint32(j)>>3) - aL
	if uint32(l) <= 65535 {
		goto I
	}
	if uint32(l) <= 1114111 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = aR - 1
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aK+x<<1))))
	g = aS
	goto d
I:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM+int32(uint32(l)>>5)&134217726))))
	x = aN + l&63
	goto h
J:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if !(aO <= l) {
		aQ = Fn26383(m, k, l)
		a = m.M
		x = aQ
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = aP - 2
	goto h
E:
	R = g
	goto F
B:
	aZ = Fn26725(m, c, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = y
	goto o
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	W = Fn26470(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if W < 0 {
		goto q
	}
	e = W
K:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(e) < uint32(a8) {
		goto i
	}
	if uint32(e) <= 65535 {
		goto L
	}
M:
	if e&-1024 != 55296 {
		goto N
	}
	E = 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(E) < uint32(bi) {
		h = E
		goto e
	}
	p = E
O:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(bj) <= uint32(p) {
		v = 0
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(bk) <= uint32(p) {
		h = p
		goto e
	}
	Y = p & 6
	if 3 <= uint32(Y) {
		goto P
	}
	F = int32(uint32(Y) >> 1)
r:
	if 255 < uint32(F) {
		goto Q
	}
i:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bA = Fn26471(m, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
q:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	Fn25752(m, bG, c, l0+400, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bI {
		I = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 3
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = ah
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aj < ai {
		goto R
	}
	ak = aj >> 5
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ah + ak
	I = 1
	goto n
Q:
	bC = Fn26725(m, c, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ag = Fn26470(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 <= ag {
		e = ag
		goto K
	}
	goto q
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(e)>>8)))))
	if X == 0 {
		goto i
	}
	if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&X == 0 {
		goto i
	}
	goto M
c:
	F = v
	goto r
e:
	Z = 0
	aa = h & 65535
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(aa) <= uint32(bu) {
		v = Z
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if aa == bv|1 {
		v = Z
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(h&65535) < uint32(ab) {
		goto T
	}
	ac = bx + (h - ab)
U:
	ad = bw + ac&65534
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = int32(uint32(ae) >> 8)
	if ae&128 == 0 {
		v = af
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	v = by<<8 | af
	goto c
N:
	o = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(e) <= 65535 {
		goto V
	}
	if uint32(e) <= 1114111 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = bg - 1
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ba+z<<1))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(u) < uint32(bh) {
		h = u
		goto e
	}
	if uint32(u) < 64512 {
		p = u
		goto O
	}
	F = int32(uint32(u)>>1) & 255 * 257
	goto r
V:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+int32(uint32(e)>>5)&134217726))))
	z = bc + e&63
	goto j
W:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(bd <= e) {
		bf = Fn26383(m, o, e)
		a = m.M
		z = bf
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = be - 2
	goto j
P:
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	r = e + int32(uint32(p)>>3) - bm
	if uint32(r) <= 65535 {
		goto X
	}
	if uint32(r) <= 1114111 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = bs - 1
k:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bl+A<<1))))
	h = bt
	goto e
X:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+int32(uint32(r)>>5)&134217726))))
	A = bo + r&63
	goto k
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(bp <= r) {
		br = Fn26383(m, q, r)
		a = m.M
		A = br
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = bq - 2
	goto k
T:
	ac = h
	goto U
R:
	ak = bJ
	goto S
C:
	H = bK
	goto D
}
func Fn25033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, h, r, O, b, P, s, Q, t, R, i, S, u, T, v int32
	var U, V, W, X, Y, w, Z, j, aa, x, ab, ac, ad, ae, af, ag int32
	var y, ah, z, ai, e, aj, A, B, k, ak, l, n, al, o, C, c int32
	var D, E, F, d, p, G, am, H, an, q, ao, ap, I, J, aq, ar int32
	var as, at, au, av, K, g, f, aw int32
	_, _, _ = V, ac, at
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto i
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch h {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if h < 3 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if A < 0 {
		goto l
	}
	B = A >> 5
m:
	if e == B {
		goto g
	}
	k = l0 + 400
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if l < 0 {
		goto n
	}
	n = l >> 5
o:
	if uint32(n) <= uint32(e) {
		d = 65535
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l&2 != 0 {
		goto p
	}
	o = al
q:
	C = o + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto r
	}
	if e <= 0 {
		d = c
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if F&64512 != 55296 {
		d = c
		goto b
	}
	d = c + F<<10 - 56613888
b:
	p = d
s:
	if uint32(p) < 65536 {
		goto t
	}
	G = 2
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = G + am
	f = p
d:
	aw = m.G0
	m.G0 = aw + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = g
	goto d
v:
	g = b<<10 + j - 56613888
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = K
	goto f
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if ae == af {
		K = 0
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	y = Fn26470(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if uint32(y) < 65536 {
		goto w
	}
	z = 2
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = z + ai
	f = y
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	O = *(*int32)(unsafe.Add(a, uint32(r)+44))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b < 0 {
		g = b
		goto e
	}
	if uint32(b) < 192 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[118]))))
	if s == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[119])))
	if int32(uint32(Q)>>(uint(b)%32))&1 == 0 {
		goto c
	}
	if b&2096897 != 3841 {
		goto y
	}
z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	U = *(*int32)(unsafe.Add(a, uint32(v)+48))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn25031(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	f = -1
	goto d
a:
	return 0
c:
	if b&2147482624 != 55296 {
		g = b
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+44))
	j = m.T0[Z].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j&-1024 == 56320 {
		goto v
	}
	if j < 0 {
		g = b
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+48))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = b
	goto d
y:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	R = *(*int32)(unsafe.Add(a, uint32(t)+40))
	i = m.T0[R].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i < 768 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>5))+uint32(_consts[120]))))
	if u == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[121])))
	if int32(uint32(T)>>(uint(i)%32))&1 == 0 {
		goto c
	}
	goto z
w:
	z = 1
	goto x
g:
	switch h - 1 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = av
	K = 0
	goto h
l:
	B = aj
	goto m
n:
	n = ak
	goto o
p:
	o = l0 + 406
	goto q
r:
	D = e + 1
	if D == n {
		d = c
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o+D<<1))))
	if E&64512 != 56320 {
		d = c
		goto b
	}
	p = c<<10 + E - 56613888
	goto s
t:
	G = 1
	goto u
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	as = *(*int32)(unsafe.Add(a, uint32(J)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, J, aq-ar, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto C
A:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	an = *(*int32)(unsafe.Add(a, uint32(H)+24))
	q = m.T0[an].(func(*base.Module, int32, int32) int32)(m, H, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if q != ap {
		goto D
	}
	I = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = I
	goto f
D:
	I = 2
	goto E
}
func Fn25214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, W, b, d, X, h, r, Y, s, e, t, i, j, Z, aa, k int32
	var u, ab, v, ac, w, x, l, ad, y, z, ae, af, ag, ah, ai, aj int32
	var ak, A, al, B, C, am, f, an, D, ao, E, F, n, G, ap, aq int32
	var H, I, o, ar, J, K, as, at, au, av, aw, L, ax, ay, N, az int32
	var aA, g, O, aB, p, P, aC, Q, R, S, T, U, V, c int32
	q = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d <= l3 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if s < 0 {
		goto f
	}
	e = s >> 5
g:
	if 0 < e {
		goto h
	}
	f = d
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 0 <= an {
		V = f
		goto j
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f + D
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = f
	U = ao + D
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	V = T
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	c = 2
a:
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	T = Q
	U = R
	goto k
l:
	E = d
	F = h
	n = q
	G = q
m:
	if l4 == 0 {
		goto d
	}
	if l3 != E {
		goto d
	}
	c = 1
	goto a
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if h < 0 {
		goto n
	}
	r = h >> 5
o:
	if 0 < r {
		goto l
	}
	Q = d
	R = d
	S = d
	goto c
n:
	r = X
	goto o
f:
	e = Y
	goto g
h:
	t = 1
	i = e + t
	j = e<<(uint(t)%32) - 2
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if k < 0 {
		goto q
	}
	u = k >> 5
r:
	if uint32(i-2) < uint32(u) {
		goto s
	}
	w = 65535
t:
	x = w & 65535
	l = Fn25190(m, Z, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if l == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	A = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, l1, b+12, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if A != 2 {
		c = A
		goto a
	}
v:
	B = 1
	C = i - B
	if uint32(B) < uint32(C) {
		i = C
		j = j - 2
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = am
	goto i
q:
	u = aa
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&2 != 0 {
		goto w
	}
	v = ab
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v+j))))
	w = ac
	goto t
w:
	v = l0 + 18
	goto x
b:
	return 0
u:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= l3 {
		c = y
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l1, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != x {
		c = y
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai - 1
	goto v
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = g
	R = g
	S = aC
	goto c
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F&2 != 0 {
		goto z
	}
	H = aq
A:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
	o = Fn25190(m, ap, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if o == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	N = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, l1, b+12, l3, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if N != 2 {
		c = N
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = aA
C:
	O = G + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if p < 0 {
		goto D
	}
	P = p >> 5
E:
	if O < P {
		E = g
		F = p
		n = n + 2
		G = O
		goto m
	}
	goto y
z:
	H = l0 + 18
	goto A
B:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l3 <= K {
		c = J
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l1, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != I {
		c = J
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	g = L
	goto C
D:
	P = aB
	goto E
}
func Fn25486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, s, O, i, j, t, P, b, u, k, v, w, c, x, e, f int32
	var Q, l, y, z, R, S, A, B, n, C, T, D, o, E, F, d int32
	var G, H, g, h, U, p, I, J, V, W, K, q, L, r, X, Y int32
	if l1 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < N {
		goto b
	}
	if l1 < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= 0 {
		b = l1
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O + s<<1 - 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 4094 < uint32(j) {
		b = l1
		goto d
	}
	t = j ^ 4095
	if uint32(l1) <= uint32(t) {
		goto f
	}
	P = 4095
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	b = l1 - t
d:
	if 4096 <= uint32(b) {
		goto g
	}
	o = b
h:
	if o <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= F {
		goto i
	}
	q = F
	L = E
j:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + r
	X = o - r
	*(*uint16)(unsafe.Add(a, uint32(L+q<<(uint(r)%32)))) = uint16(X)
b:
	return
f:
	Y = l1 + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
g:
	u = l0 + 24
	k = b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= w {
		goto l
	}
	B = v
	n = w
m:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + C
	T = 4095
	*(*uint16)(unsafe.Add(a, uint32(B+n<<(uint(C)%32)))) = uint16(T)
c:
	D = k - 4096
	if 8191 < k {
		k = D
		goto k
	}
	o = D
	goto h
l:
	if v == u {
		goto n
	}
	if c == 2147483647 {
		goto o
	}
	if 1073741822 < c {
		goto p
	}
	x = c << 1
q:
	e = x
r:
	if e-c <= 4 {
		goto s
	}
	f = Fn25472(m, e<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = y << 1
	if z != 0 {
		goto u
	}
v:
	if l != u {
		goto w
	}
	A = y
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = f
	n = A
	goto m
n:
	e = 2000
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto c
p:
	x = 2147483647
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto c
a:
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	goto c
u:
	base.MemoryCopy(m, f, l, z)
	goto v
w:
	Fn25474(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = S
	goto x
i:
	G = l0 + 24
	if G == E {
		goto y
	}
	if d == 2147483647 {
		goto z
	}
	if 1073741822 < d {
		goto A
	}
	H = d << 1
B:
	g = H
C:
	if g-d <= 4 {
		goto D
	}
	h = Fn25472(m, g<<1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = I << 1
	if J != 0 {
		goto F
	}
G:
	if p != G {
		goto H
	}
	K = I
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = K
	L = h
	goto j
y:
	g = 2000
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
A:
	H = 2147483647
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	return
F:
	base.MemoryCopy(m, h, p, J)
	goto G
H:
	Fn25474(m, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = W
	goto I
}
func Fn26211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, v, b, w, x, y, z, A, B, C, D, E, c, F, G int32
	var d, H, I, J, K, L, N, e, O, P, Q, R, f, S, g, T int32
	var h, U, i, j, V, k, W, l, X, n, Y, o, Z, p, aa, q int32
	var ab, r, ac, s, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v <= 0 {
		goto g
	}
h:
	aq = m.G0
	m.G0 = aq + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	switch w - 99 {
	case 0, 23:
		goto i
	default:
	case 7:
		goto j
	case 8:
		goto k
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q != 0 {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r != 0 {
		goto B
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto D
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[af].(func(*base.Module, int32, int32))(m, ae, 14)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[ai].(func(*base.Module, int32, int32))(m, ah, 15)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[al].(func(*base.Module, int32, int32))(m, ak, 27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[ao].(func(*base.Module, int32, int32, int32))(m, an, 128, 159)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, K, 0, 127)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, x, 165)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[B].(func(*base.Module, int32, int32))(m, A, 8254)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(E) < 2 {
		goto E
	}
	c = 255
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d == 3 {
		goto d
	}
	if l2 == 1 {
		goto d
	}
	if d != 4 {
		goto b
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, H, 65377, 65439)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
E:
	c = 127
	goto F
l:
	Fn26351(m, f, l1, l2, 0, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	Fn26351(m, g, l1, l2, 0, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto o
p:
	Fn26351(m, h, l1, l2, 0, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if base.B2i32(j != 122)&base.B2i32(j != 99) != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V != 0 {
		goto e
	}
	k = 2
G:
	Fn26351(m, i, l1, l2, k, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
e:
	k = 0
	goto G
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if X == 106 {
		goto H
	}
	n = 0
I:
	Fn26351(m, l, l1, l2, n, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
H:
	n = 3
	goto I
v:
	Fn26351(m, o, l1, l2, 0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto w
x:
	Fn26351(m, p, l1, l2, 0, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto y
z:
	Fn26351(m, q, l1, l2, 4, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto A
B:
	Fn26351(m, r, l1, l2, 0, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto C
D:
	Fn26351(m, s, l1, l2, 0, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, E, F, ak, G, g, H, c, r, b, al, I, h, J, s, K int32
	var t, L, u, am, N, i, O, d, P, Q, R, e, v, f, j, S int32
	var an, w, k, T, U, l, x, ao, y, n, ap, z, aq, o, V, W int32
	var A, X, Y, Z, aa, p, ar, ab, ac, as, ad, q, ae, af, B, ag int32
	var ah, ai, aj, at, au, C int32
	_ = at
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&1 != 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if E&1 != 0 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if F&1 != 0 {
		goto a
	}
	if l3 < 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto b
	}
	g = G >> 5
c:
	H = 0
	if g <= H {
		goto d
	}
	c = H
e:
	r = g - c
	if l3 < r {
		goto f
	}
	b = r
g:
	if b == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.I32_extend16_s(D)
	if I < 0 {
		goto h
	}
	h = I >> 5
i:
	J = 0
	if h <= J {
		goto j
	}
	s = J
k:
	K = h - s
	if l1 < K {
		goto l
	}
	t = K
m:
	L = 0
	if L <= l1 {
		goto n
	}
	u = L
o:
	if u <= 0 {
		goto a
	}
	if u < b {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	N = base.I32_extend16_s(F)
	if N < 0 {
		goto p
	}
	i = N >> 5
q:
	O = 0
	if i <= O {
		goto r
	}
	d = O
s:
	P = i - d
	if l5 < P {
		goto t
	}
	Q = P
u:
	R = 0
	if R <= l5 {
		goto v
	}
	e = R
w:
	v = 6
	f = s
	j = t
x:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if S&1 != 0 {
		goto a
	}
	if r < 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = base.I32_extend16_s(S)
	if w < 0 {
		goto y
	}
	k = w >> 5
z:
	if c < k {
		goto A
	}
	T = k
B:
	U = 0
	if U <= c {
		goto C
	}
	l = U
D:
	x = k - l
	if x <= 0 {
		goto a
	}
	if l < 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if w&2 != 0 {
		goto E
	}
	y = ao
F:
	if y == 0 {
		goto a
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto G
	}
	z = ap
H:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 0 {
		goto I
	}
	o = n >> 5
J:
	if f < o {
		goto K
	}
	V = o
L:
	W = 0
	if W <= f {
		goto M
	}
	A = W
N:
	X = o - A
	if j < X {
		goto O
	}
	Y = X
P:
	if b < x {
		goto Q
	}
	Z = x
R:
	aa = Fn26957(m, z+A<<1, Y, y+l<<1, Z)
	a = m.M
	if aa == 0 {
		goto a
	}
	p = (aa - z) >> 1
	if p < 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if ab&2 != 0 {
		goto S
	}
	ac = ar
T:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ad = base.I32_extend16_s(ab)
	if ad < 0 {
		goto U
	}
	q = ad >> 5
V:
	if d < q {
		goto W
	}
	ae = q
X:
	af = 0
	if af <= d {
		goto Y
	}
	B = af
Z:
	ag = q - B
	if e < ag {
		goto aa
	}
	ah = ag
ab:
	ai = 0
	if ai <= e {
		goto ac
	}
	aj = ai
ad:
	at = Fn26711(m, l0, p, b, ac, B, aj)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto ae
	}
	C = f + j - (b + p)
	if C <= 0 {
		goto a
	}
	if b <= C {
		f = e + p
		j = C
		goto x
	}
a:
	return
b:
	g = ak
	goto c
d:
	c = g
	goto e
f:
	b = l3
	goto g
h:
	h = al
	goto i
j:
	s = h
	goto k
l:
	t = l1
	goto m
n:
	u = t
	goto o
p:
	i = am
	goto q
r:
	d = i
	goto s
t:
	Q = l5
	goto u
v:
	e = Q
	goto w
y:
	k = an
	goto z
A:
	T = c
	goto B
C:
	l = T
	goto D
E:
	y = l2 + v
	goto F
G:
	z = l0 + v
	goto H
I:
	o = aq
	goto J
K:
	V = f
	goto L
M:
	A = V
	goto N
O:
	Y = j
	goto P
Q:
	Z = b
	goto R
S:
	ac = l4 + v
	goto T
U:
	q = as
	goto V
W:
	ae = d
	goto X
Y:
	B = ae
	goto Z
aa:
	ah = e
	goto ab
ac:
	aj = ah
	goto ad
ae:
	return
}
func Fn27409(m *base.Module, l0 int32) int32 {
	var h, f, c, i, a, j, k, b, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, e, z, A, B, C, D, E, g, F, G int32
	var H, I, J, K, L, M, N, O, P, Q, R, S, T, U int32
	h = 24
	f = int32(uint32(l0) >> (uint(h) % 32))
	c = 1
	i = f << (uint(c) % 32)
	a = 27
	j = i ^ l0>>31&a
	k = j ^ f
	b = 7
	l = k << (uint(c) % 32)
	n = int32(uint32(base.I32_extend8_s(k))>>(uint(b)%32))&a ^ l
	o = 16
	d = int32(uint32(l0) >> (uint(o) % 32))
	p = d << (uint(c) % 32)
	q = int32(uint32(base.I32_extend8_s(d))>>(uint(b)%32))&a ^ p
	r = q << (uint(c) % 32)
	s = r ^ int32(uint32(base.I32_extend8_s(p))>>(uint(b)%32))&a
	t = s ^ d
	u = l0 << (uint(c) % 32)
	v = u ^ int32(uint32(base.I32_extend8_s(l0))>>(uint(b)%32))&a
	w = v << (uint(c) % 32)
	x = w ^ int32(uint32(base.I32_extend8_s(u))>>(uint(b)%32))&a
	y = 8
	e = int32(uint32(l0) >> (uint(y) % 32))
	z = e << (uint(c) % 32)
	A = int32(uint32(base.I32_extend8_s(e))>>(uint(b)%32))&a ^ z
	B = A ^ e
	C = B << (uint(c) % 32)
	D = int32(uint32(base.I32_extend8_s(B))>>(uint(b)%32))&a ^ C
	E = D ^ e
	g = 255
	F = l0 ^ v
	G = F << (uint(c) % 32)
	H = int32(uint32(base.I32_extend8_s(F))>>(uint(b)%32))&a ^ G
	I = H ^ l0
	J = A << (uint(c) % 32)
	K = J ^ int32(uint32(base.I32_extend8_s(z))>>(uint(b)%32))&a
	L = K ^ e
	M = d ^ q
	N = M << (uint(c) % 32)
	O = int32(uint32(base.I32_extend8_s(M))>>(uint(b)%32))&a ^ N
	P = j << (uint(c) % 32)
	Q = P ^ int32(uint32(base.I32_extend8_s(i))>>(uint(b)%32))&a
	R = f ^ Q
	S = d ^ O
	T = l0 ^ x
	U = f ^ n
	return ((n^t)<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(l))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(w))>>(uint(b)%32))&a^x<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(t))>>(uint(b)%32))&a^E<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(E))>>(uint(b)%32))&a^l0^f^d)&g<<(uint(y)%32) | ((I^(L^O))<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(N))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(P))>>(uint(b)%32))&a^Q<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(L))>>(uint(b)%32))&a^int32(uint32(base.I32_extend8_s(I))>>(uint(b)%32))&a^f^d^e)&g | (int32(uint32(base.I32_extend8_s(J))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(G))>>(uint(b)%32))&a^R<<(uint(c)%32))^K<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(R))>>(uint(b)%32))&a^(H^S)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(S))>>(uint(b)%32))&a^l0^f^e)&g<<(uint(o)%32) | (int32(uint32(base.I32_extend8_s(C))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(r))>>(uint(b)%32))&a^(s^T)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(T))>>(uint(b)%32))&a)^(U^D)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(U))>>(uint(b)%32))&a^l0^d^e)<<(uint(h)%32)
}
func Fn27465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, aT, aU, P, y, e, aV, Q, R, o, z, S, f, A int32
	var T, aW, aX, U, aY, V, W, X, B, g, aZ, Y, Z, p, C, aa int32
	var h, D, ab, a0, a1, ac, a2, ad, ae, a3, a4, af, a5, a6, ag, E int32
	var i, a7, ah, ai, q, F, aj, j, G, ak, a8, a9, al, ba, am, an int32
	var ao, H, k, bb, ap, aq, r, I, ar, l, J, as, bc, bd, at, be int32
	var au, av, bf, bg, aw, ax, K, c, ay, az, bh, bi, aA, aB, L, aC int32
	var s, aD, bj, bk, bl, n, d, bm, t, bn, bo, bp, aE int32
	var u, aF, aG, bq, aH, aI, v, aJ, aK, br, aL, w, aM, aN, bs, aO int64
	var aP, x, aQ, aR, bt, aS, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	_ = a3
	N = m.G0
	b = (N - 576) & -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	if uint32(l1) <= 64 {
		goto c
	}
	af = 0
	a5 = Fn27418(m, b+192, af, af, 64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 < 0 {
		goto a
	}
	ag = b + 192
	E = b + 288
	i = b + 544
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = ag - -64
	ai = b + 264
	q = b + 188
	w = 4
	F = a7
d:
	aj = E + F
	j = 256 - F
	aM = base.I64_extend_i32_u(j)
	if uint64(w) <= uint64(aM) {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a9 + j
	aN = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = aN + 128
	bs = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bs + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aN)))
	Fn27415(m, ag, E)
	a = m.M
	al = 128
	base.MemoryCopy(m, E, b+416, al)
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	am = ba - al
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	aO = w - aM
	if aO != 0 {
		q = q + j
		w = aO
		F = am
		goto d
	}
	an = 0
h:
	if an < 0 {
		goto a
	}
	ao = b + 192
	aP = base.I64_extend_i32_u(l3)
	if aP != 0 {
		goto i
	}
j:
	av = 0
k:
	if av < 0 {
		goto a
	}
	bf = Fn27420(m, b+192, b+112, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf < 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	aw = 32
	ax = l0 + aw
	K = l1 - aw
	if 65 <= uint32(K) {
		goto l
	}
	aC = ax
	s = K
m:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	aD = 0
	bj = Fn27417(m, b+112, s, b+48, 64, aD, aD)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj < 0 {
		goto a
	}
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, aC, b+112, s)
a:
	bl = m.G0
	n = bl - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 192
	d = 0
n:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+d))) = uint8(t)
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bn+d+1))) = uint8(t)
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bo+d+2))) = uint8(t)
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bp+d+3))) = uint8(t)
	aE = d + 4
	if 384 != aE {
		d = aE
		goto n
	}
	m.G0 = N
	return
c:
	O = 0
	aT = Fn27418(m, b+192, O, O, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT < 0 {
		goto a
	}
	P = b + 192
	y = b + 288
	e = b + 544
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P - -64
	R = b + 264
	o = b + 188
	u = 4
	z = aV
o:
	S = y + z
	f = 256 - z
	aF = base.I64_extend_i32_u(f)
	if uint64(u) <= uint64(aF) {
		goto p
	}
	if f != 0 {
		goto q
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + f
	aG = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aG + 128
	bq = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = bq + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aG)))
	Fn27415(m, P, y)
	a = m.M
	U = 128
	base.MemoryCopy(m, y, b+416, U)
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aY - U
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	aH = u - aF
	if aH != 0 {
		o = o + f
		u = aH
		z = V
		goto o
	}
	W = 0
s:
	if W < 0 {
		goto a
	}
	X = b + 192
	aI = base.I64_extend_i32_u(l3)
	if aI != 0 {
		goto t
	}
u:
	ae = 0
v:
	if ae < 0 {
		goto a
	}
	a3 = Fn27420(m, b+192, l0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		goto a
	}
b:
	return
p:
	A = base.I32_wrap_i64(u)
	if A != 0 {
		goto w
	}
x:
	T = b + 544
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + A
	W = 0
	goto s
w:
	base.MemoryCopy(m, S, o, A)
	goto x
q:
	base.MemoryCopy(m, S, o, f)
	goto r
t:
	B = b + 288
	g = b + 544
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = X - -64
	Z = b + 264
	p = l2
	v = aI
	C = aZ
y:
	aa = B + C
	h = 256 - C
	aJ = base.I64_extend_i32_u(h)
	if uint64(v) <= uint64(aJ) {
		goto z
	}
	if h != 0 {
		goto A
	}
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + h
	aK = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = aK + 128
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = br + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aK)))
	Fn27415(m, X, B)
	a = m.M
	ac = 128
	base.MemoryCopy(m, B, b+416, ac)
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = a2 - ac
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	aL = v - aJ
	if aL != 0 {
		p = p + h
		v = aL
		C = ad
		goto y
	}
	goto u
z:
	D = base.I32_wrap_i64(v)
	if D != 0 {
		goto C
	}
D:
	ab = b + 544
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + D
	ae = 0
	goto v
C:
	base.MemoryCopy(m, aa, p, D)
	goto D
A:
	base.MemoryCopy(m, aa, p, h)
	goto B
e:
	G = base.I32_wrap_i64(w)
	if G != 0 {
		goto E
	}
F:
	ak = b + 544
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8 + G
	an = 0
	goto h
E:
	base.MemoryCopy(m, aj, q, G)
	goto F
f:
	base.MemoryCopy(m, aj, q, j)
	goto g
i:
	H = b + 288
	k = b + 544
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = ao - -64
	aq = b + 264
	r = l2
	x = aP
	I = bb
G:
	ar = H + I
	l = 256 - I
	aQ = base.I64_extend_i32_u(l)
	if uint64(x) <= uint64(aQ) {
		goto H
	}
	if l != 0 {
		goto I
	}
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + l
	aR = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = aR + 128
	bt = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = bt + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aR)))
	Fn27415(m, ao, H)
	a = m.M
	at = 128
	base.MemoryCopy(m, H, b+416, at)
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	au = be - at
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	aS = x - aQ
	if aS != 0 {
		r = r + l
		x = aS
		I = au
		goto G
	}
	goto j
H:
	J = base.I32_wrap_i64(x)
	if J != 0 {
		goto K
	}
L:
	as = b + 544
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + J
	av = 0
	goto k
K:
	base.MemoryCopy(m, ar, r, J)
	goto L
I:
	base.MemoryCopy(m, ar, r, l)
	goto J
l:
	c = ax
	ay = K
M:
	by = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	az = 0
	bh = Fn27417(m, b+112, 64, b+48, 64, az, az)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh < 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = bJ
	aA = 32
	aB = c + aA
	L = ay - aA
	if 64 < uint32(L) {
		c = aB
		ay = L
		goto M
	}
	aC = aB
	s = L
	goto m
}
func Fn27508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, p, q, L, r, aC, N, aD, O, aE, P, aF, Q, aG, aH int32
	var B, aI, aJ, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, C, al, am, an, s, ao, D, ap, t int32
	var aq, E, ar, u, as, v, at, au, F, w, c, d, e, x, aK, G int32
	var aL, y, f, av, aM, z, aN, g, aO, h, H, aP, aw, aQ, ax, aR int32
	var ay, i, aS, I, aT, J, aU, az, j, K, aV, aW, aX, k, aY, aZ int32
	var a0, l, a1, a2, a3, n, a4, aA, a5, a6, o, a7, a8, a9, A, ba int32
	var bb, bc, bd int32
	aB = m.G0
	b = aB - 304
	m.G0 = b
	p = -32
	for {
		q = l0 + p
		L = 32
		r = l1 + p
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
		*(*uint8)(unsafe.Add(a, uint32(q+L))) = uint8(aC)
		N = 33
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(r+N))))
		*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(aD)
		O = 34
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(r+O))))
		*(*uint8)(unsafe.Add(a, uint32(q+O))) = uint8(aE)
		P = 35
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(r+P))))
		*(*uint8)(unsafe.Add(a, uint32(q+P))) = uint8(aF)
		Q = p + 4
		if Q != 0 {
			p = Q
			continue
		}
		break
		break
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aH = aG & 248
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	B = l0 + 31
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aJ = aI&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aJ)
	Fn27495(m, b+48, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aj + ak
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ah + ai
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = af + ag
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ab + ac
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z + aa
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X + Y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = V + W
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = U + T
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = R + S
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ak - aj
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ah - ai
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af - ag
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad - ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ab - ac
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z - aa
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X - Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V - W
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T - U
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R - S
	C = b + 208
	Fn27481(m, C, C)
	a = m.M
	Fn27483(m, b, b+256, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b+32)))
	am = 28
	an = *(*int32)(unsafe.Add(a, uint32(b+am)))
	s = 24
	ao = *(*int32)(unsafe.Add(a, uint32(b+s)))
	D = 20
	ap = *(*int32)(unsafe.Add(a, uint32(b+D)))
	t = 16
	aq = *(*int32)(unsafe.Add(a, uint32(b+t)))
	E = 12
	ar = *(*int32)(unsafe.Add(a, uint32(b+E)))
	u = 8
	as = *(*int32)(unsafe.Add(a, uint32(b+u)))
	v = 4
	at = *(*int32)(unsafe.Add(a, uint32(b+v)))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b+36)))
	w = 19
	c = 25
	d = 26
	e = ((al+(an+(ao+(ap+(aq+(ar+(as+(at+(au+int32(uint32(F*w+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+F)>>(uint(c)%32)*w + au
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	x = 2
	aK = int32(uint32(e) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(aK)
	G = 1
	aL = int32(uint32(e) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+G))) = uint8(aL)
	y = 5
	f = at + e>>(uint(d)%32)
	av = 14
	aM = int32(uint32(f) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+y))) = uint8(aM)
	z = 6
	aN = int32(uint32(f) >> (uint(z) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(aN)
	g = 3
	aO = int32(uint32(e)>>(uint(s)%32))&g | f<<(uint(x)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(aO)
	h = as + f>>(uint(c)%32)
	H = 13
	aP = int32(uint32(h) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(aP)
	aw = 7
	aQ = int32(uint32(h) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aw))) = uint8(aQ)
	ax = 22
	aR = h<<(uint(g)%32) | int32(uint32(f&29360128)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+z))) = uint8(aR)
	ay = 11
	i = ar + h>>(uint(d)%32)
	aS = int32(uint32(i) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+ay))) = uint8(aS)
	I = 10
	aT = int32(uint32(i) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(aT)
	J = 21
	aU = i<<(uint(y)%32) | int32(uint32(h&65011712)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(aU)
	az = 15
	j = aq + i>>(uint(c)%32)
	K = 18
	aV = int32(uint32(j) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+az))) = uint8(aV)
	aW = int32(uint32(j) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+av))) = uint8(aW)
	aX = int32(uint32(j) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+H))) = uint8(aX)
	k = ap + j>>(uint(d)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(k)
	aY = j<<(uint(z)%32) | int32(uint32(i&33030144)>>(uint(w)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+E))) = uint8(aY)
	aZ = int32(uint32(k) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+K))) = uint8(aZ)
	a0 = int32(uint32(k) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(a0)
	l = ao + k>>(uint(c)%32)
	a1 = int32(uint32(l) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(a1)
	a2 = int32(uint32(l) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(a2)
	a3 = int32(uint32(k)>>(uint(s)%32))&G | l<<(uint(G)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+w))) = uint8(a3)
	n = an + l>>(uint(d)%32)
	a4 = int32(uint32(n) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(a4)
	aA = 23
	a5 = int32(uint32(n) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aA))) = uint8(a5)
	a6 = n<<(uint(g)%32) | int32(uint32(l&58720256)>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+ax))) = uint8(a6)
	o = al + n>>(uint(c)%32)
	a7 = int32(uint32(o) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+27))) = uint8(a7)
	a8 = int32(uint32(o) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(a8)
	a9 = o<<(uint(v)%32) | int32(uint32(n&31457280)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(a9)
	A = F + o>>(uint(d)%32)
	ba = int32(uint32(A) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(ba)
	bb = int32(uint32(A) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(bb)
	bc = int32(uint32(A&33292288) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bc)
	bd = A<<(uint(z)%32) | int32(uint32(o&66060288)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+am))) = uint8(bd)
	m.G0 = b + 304
	return 0
}
func Fn27913(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var j, b, k, l, e, z, A, n, o, p, B, C, D, E, F, G float64
	var H, I, J, q, K, r, s, L, N, O, c, t, u, v, f, P float64
	var Q, R, S, T, U, V, w float64
	var x, y, g int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606800540372828160) <= 581272283906047 {
		goto a
	}
	x = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(x-32752) <= 4294934559 {
		goto b
	}
	h = d
c:
	i = h - 4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[122]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[138]))
	Q = *(*float64)(unsafe.Add(a, _consts[139]))
	R = *(*float64)(unsafe.Add(a, _consts[140]))
	S = *(*float64)(unsafe.Add(a, _consts[141]))
	T = *(*float64)(unsafe.Add(a, _consts[142]))
	U = *(*float64)(unsafe.Add(a, _consts[143]))
	V = *(*float64)(unsafe.Add(a, _consts[133]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[122]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[123]))
	A = *(*float64)(unsafe.Add(a, _consts[124]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[125]))
	C = *(*float64)(unsafe.Add(a, _consts[126]))
	D = *(*float64)(unsafe.Add(a, _consts[127]))
	E = *(*float64)(unsafe.Add(a, _consts[128]))
	F = *(*float64)(unsafe.Add(a, _consts[129]))
	G = *(*float64)(unsafe.Add(a, _consts[130]))
	H = *(*float64)(unsafe.Add(a, _consts[131]))
	I = *(*float64)(unsafe.Add(a, _consts[132]))
	J = *(*float64)(unsafe.Add(a, _consts[133]))
	return base.F64_add(o, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C)), base.F64_add(base.F64_mul(b, D), E))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, F), G)), base.F64_add(base.F64_mul(b, H), I)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, k), j), base.F64_mul(b, J)), base.F64_add(n, base.F64_sub(l, o)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		w = l0
		goto d
	}
	y = 32752
	if base.B2i32(x&y != y)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn27941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ak, o, al, D, E, p, F, am, G, H, an, I, J, K, L int32
	var k, ao, q, f, u, g, v, N, r, ap, O, s, l, P, Q, aq int32
	var R, j, ar, d, h, S, T, U, V, i, t, w, W, b, x, y int32
	var X, Y, Z, as, aa, z, ab, ac, ad, A, at, ae, af, ag, au, ah int32
	var n, c, av, ai, aw, aj, B, e int32
	_ = av
	C = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if l1 != 0 {
		goto k
	}
l:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	e = D
a:
	m.G0 = o + 16
	return e
m:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p - 63 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		i = l0
		t = p
		w = C
		goto i
	case 28:
		goto o
	case 29:
		goto p
	default:
	}
	if p == 42 {
		e = -5
		goto a
	}
	i = l0
	t = p
	w = C
i:
	if 0 <= base.I32_extend8_s(t) {
		B = t
		goto g
	}
	W = 0
	b = o + 12
	if i == W {
		goto q
	}
	if l1 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = base.I32_extend8_s(x)
	if 0 <= y {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, _consts[144]))
	if X != 0 {
		goto s
	}
	Y = 25711880
	*(*int32)(unsafe.Add(a, _consts[144])) = Y
	Z = Y
t:
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if as == 0 {
		goto u
	}
	aa = x - 194
	if 50 < uint32(aa) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[145])))
	if uint32(l1) <= 3 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ad = int32(uint32(ac) >> 3)
	if 7 < uint32(ad-16|(ad+z>>26)) {
		goto b
	}
	A = ac - 128 | z<<6
	if 0 <= A {
		goto x
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = at - 128
	if 63 < uint32(ae) {
		goto b
	}
	af = A << 6
	ag = ae | af
	if 0 <= af {
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	ah = au - 128
	if 63 < uint32(ah) {
		goto b
	}
	if b == 0 {
		n = 4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | ag<<6
	c = 4
c:
	av = base.B2i32(c < 0)
	if c < 0 {
		goto z
	}
	ai = c + w
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c < 0 {
		goto B
	}
	aj = aw
C:
	e = aj
	goto a
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto m
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 91
	goto a
g:
	e = B & 255
	goto a
n:
	e = -4
	goto a
o:
	if l1 != 1 {
		goto D
	}
	k = E
E:
	if uint32(k) < uint32(l1) {
		goto F
	}
	q = k
G:
	if uint32(l1) <= uint32(q) {
		h = q
		goto f
	}
	f = q
H:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if u == 0 {
		h = f
		goto f
	}
	if u == 93 {
		h = f
		goto f
	}
	g = f + 1
	if uint32(l1) <= uint32(g) {
		d = g
		goto d
	}
	if u != 91 {
		d = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if v == 0 {
		d = g
		goto d
	}
	N = v - 46
	if 15 < uint32(N) {
		d = g
		goto d
	}
	if int32(1)<<(uint(N)%32)&36865 == 0 {
		d = g
		goto d
	}
	r = f + 2
	if uint32(r) < uint32(l1) {
		goto I
	}
	s = r
J:
	if uint32(l1) <= uint32(s) {
		j = s
		goto h
	}
	l = s
K:
	P = l0 + l
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 0 {
		j = l
		goto h
	}
	if Q == 93 {
		goto L
	}
M:
	R = l + 1
	if l1 != R {
		l = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 91
	goto a
p:
	F = 92
	if l3&2 != 0 {
		B = F
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am == 0 {
		B = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	G = 1
	H = l0 + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	i = H
	t = an
	w = G
	goto i
D:
	I = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if J == 33 {
		goto N
	}
	K = 1
O:
	if J == 94 {
		goto P
	}
	L = K
Q:
	k = L
	goto E
N:
	K = I
	goto O
P:
	L = I
	goto Q
F:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	q = k + base.B2i32(ao == 93)
	goto G
f:
	if l1 == h {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if S != 0 {
		goto R
	}
	T = 91
S:
	U = 1
	if S != 0 {
		goto T
	}
	V = U
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	e = T
	goto a
V:
	h = d
	goto f
d:
	if uint32(d) < uint32(l1) {
		f = d
		goto H
	}
	goto V
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	if ap != 0 {
		goto W
	}
	O = r
X:
	s = O
	goto J
W:
	O = f + 3
	goto X
h:
	if l1 == j {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	if ar == 0 {
		h = j
		goto f
	}
	d = j + 1
	goto d
L:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P-1))))
	if aq == v {
		j = l
		goto h
	}
	goto M
R:
	T = -3
	goto S
T:
	V = h + U
	goto U
q:
	c = 0
	goto c
e:
	c = n
	goto c
b:
	*(*int32)(unsafe.Add(a, _consts[20])) = 25
	n = -1
	goto e
r:
	if b != 0 {
		goto Y
	}
Z:
	c = base.B2i32(y != 0)
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto Z
s:
	Z = X
	goto t
u:
	if b == 0 {
		n = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y & 57343
	c = 1
	goto c
v:
	ab = 6
	if z<<(uint(l1*ab-ab)%32) < 0 {
		goto b
	}
	goto w
x:
	if b == 0 {
		n = 2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	c = 2
	goto c
y:
	if b == 0 {
		n = 3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	c = 3
	goto c
z:
	ai = W
	goto A
B:
	aj = -2
	goto C
}
