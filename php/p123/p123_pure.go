//go:build !arm64 && !amd64

package p123

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p122"
	"math"
	"unsafe"
)

func Fn211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, aG, c, U, l, V, aH, n, aI, aJ, W, X, aK, Y, o, aL int32
	var aM, Z, aN, aO, p, aP, aQ, aa, aR, aS, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, aT, ak, q, al, r, d, s, t, u, v, w, am, aU int32
	var an, aV, ao, x, ap, y, z, A, B, C, D, E, aq, aW, ar, aX int32
	var as, F, at, G, au, H, av, I, aw, ax, e, j, J, K, L, N int32
	var O, ay, aY, az, aZ, aA, P, aB, Q, R, aC, aD, b, a0, a1, a2 int32
	var aE, a3, a4, a5, S, g, a6, f, h, i, a7, aF, a8 int32
	var k, a9, ba, bb, bc float32
	T = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	U = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto o
	}
	n = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto p
	}
	W = 1
	X = Fn9547(m, n, W)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if X != 0 {
		Y = X
		goto e
	}
	ad = n
	ae = W
	af = 4
q:
	ag = 9
	ah = ad
	ai = af
	aj = ae
r:
	Fn9530(m, ag, aj, 0, ai, ah)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = 9387552
	r = 8963371
	d = Y + 16
	s = Fn28022(m, r)
	a = m.M
	t = Fn28022(m, d)
	a = m.M
	if r == d {
		goto s
	}
	if uint32(s) < uint32(t) {
		goto t
	}
	u = t
u:
	if u == 0 {
		goto g
	}
	v = r
	w = d
	am = u
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[0]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[0]))))
	if an == ao {
		goto w
	}
	y = an - ao
h:
	if y == 0 {
		g = al
		goto b
	}
	z = 8471428
	A = Fn28022(m, z)
	a = m.M
	B = Fn28022(m, d)
	a = m.M
	if z == d {
		goto x
	}
	if uint32(A) < uint32(B) {
		goto y
	}
	C = B
z:
	if C == 0 {
		goto i
	}
	D = z
	E = d
	aq = C
A:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[0]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[0]))))
	if ar == as {
		goto B
	}
	G = ar - as
j:
	if G == 0 {
		g = al
		goto b
	}
	k = base.F32_convert_i32_s(ak)
	au = 0
	H = au
	av = 9367472
	I = au
	aw = 8487911
	ax = 1
C:
	e = av + 16
	j = aw
D:
	J = Fn28022(m, d)
	a = m.M
	K = Fn28022(m, j)
	a = m.M
	if d == j {
		goto E
	}
	if uint32(J) < uint32(K) {
		goto F
	}
	L = K
G:
	if L == 0 {
		goto k
	}
	N = d
	O = j
	ay = L
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[0]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0]))))
	if az == aA {
		goto I
	}
	Q = az - aA
l:
	if Q == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD != 0 {
		e = e + 16
		j = aD
		goto D
	}
	if ax == 0 {
		S = H
		goto m
	}
	b = 9387568
K:
	ba = *(*float32)(unsafe.Add(a, uint32(b+8)))
	if base.F32_eq(k, ba) != 0 {
		goto L
	}
M:
	bb = *(*float32)(unsafe.Add(a, uint32(b+24)))
	if base.F32_eq(k, bb) != 0 {
		goto N
	}
O:
	bc = *(*float32)(unsafe.Add(a, uint32(b+40)))
	if base.F32_eq(k, bc) != 0 {
		goto P
	}
Q:
	aE = b + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if a3 != 0 {
		b = aE
		goto K
	}
	f = 0
d:
	if f != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
o:
	V = 1
	Fn9529(m, V, 3)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		ag = V
		ah = T
		ai = 0
		aj = T
		goto r
	}
a:
	return
e:
	if l == 1 {
		goto c
	}
	o = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 4 {
		goto S
	}
	Z = 2
	aN = Fn9553(m, o, c+12, Z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		ab = o
		ac = Z
		goto T
	}
U:
	if l != 3 {
		goto c
	}
	p = l0 + 80
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aP == 4 {
		goto V
	}
	aa = 3
	aR = Fn9553(m, p, c+8, aa)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto c
	}
	ab = p
	ac = aa
T:
	ad = ab
	ae = ac
	af = 0
	goto q
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = aJ
	goto e
S:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	goto U
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	goto c
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = a6
	goto d
s:
	y = 0
	goto h
g:
	y = s - t
	goto h
t:
	u = s
	goto u
w:
	x = 1
	ap = am - x
	if ap != 0 {
		v = v + x
		w = w + x
		am = ap
		goto v
	}
	goto g
x:
	G = 0
	goto j
i:
	G = A - B
	goto j
y:
	C = A
	goto z
B:
	F = 1
	at = aq - F
	if at != 0 {
		D = D + F
		E = E + F
		aq = at
		goto A
	}
	goto i
m:
	if S != 0 {
		g = S
		goto b
	}
	f = 0
	goto d
n:
	g = e - 16
	goto b
E:
	Q = 0
	goto l
k:
	Q = J - K
	goto l
F:
	L = J
	goto G
I:
	P = 1
	aB = ay - P
	if aB != 0 {
		N = N + P
		O = O + P
		ay = aB
		goto H
	}
	goto k
J:
	if base.B2i32(ak == -1)&(I^1) != 0 {
		goto n
	}
	a9 = *(*float32)(unsafe.Add(a, uint32(e-8)))
	if base.F32_eq(a9, k) != 0 {
		goto n
	}
	if I&1 != 0 {
		goto W
	}
	R = e - 16
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC != 0 {
		H = R
		av = e
		I = 1
		aw = aC
		ax = 0
		goto C
	}
	S = R
	goto m
W:
	R = H
	goto X
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+16)+12))
	f = a5
	goto d
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+32)+12))
	f = a4
	goto d
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a0 == q {
		g = b
		goto b
	}
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if a1 == q {
		goto Y
	}
	goto O
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if a2 == q {
		goto Z
	}
	goto Q
R:
	h = Fn28022(m, f)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aF = i + 16
	if h != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aF))) = uint8(a8)
	goto f
aa:
	base.MemoryCopy(m, aF, f, h)
	goto ab
}
func Fn716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, x, b, e, y, z, A, B, l, C, D, E, c, F, G, H int32
	var I, J, K, f, L, N, O, n, P, o, p, g, Q, h, R, S int32
	var q, T, r, s, i, U, j, V, W, t, X, Y, Z, aa, u int32
	var d, v, ab, ac, w int64
	k = 0
	d = 0
	x = m.G0
	b = x - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	z = Fn9565(m, y, 8702602, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto b
	}
	c = Fn9498(m, 1, 76)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e - 36
	G = *(*int32)(unsafe.Add(a, uint32(e-68)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = Fn20162(m, G, H+16, I, 1, c, 0, 365, 366)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Fn9628(m, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9628(m, b+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.G0 = b + 192
	return
a:
	return
c:
	l = 0
	Fn11878(m, l, 8916504, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+188))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	if base.I32_wrap_i64(v) == 25639048 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ac
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	if base.I32_wrap_i64(w) == 25639048 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if i != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j != 0 {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	t = e + -64
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	u = 3
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto g
h:
	n = Fn9474(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = c + 32
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, n, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto m
n:
	q = Fn9474(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = c + 52
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, q, s, int32(156))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	goto s
}
func Fn872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, w, x, af, e, y, n, g, i, ag, z, ah, o, p int32
	var A, B, C, j, D, k, E, ai, aj, F, G, H, ak, I, al, am int32
	var an, ao, J, K, ap, L, N, aq, ar, as, O, c, at, au, f, P int32
	var q, Q, R, av, S, aw, ax, l, T, r, ay, az, U, aA, aB, V int32
	var aC, aD, aE, aF, aG, W, aH, X, aI, aJ, aK, Y, Z, aa, ab, ac int32
	var aL, ad, ae, aM, aN, s, t, u, v, aO int32
	h = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto k
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto l
	}
	F = y
m:
	G = F & 255
	if G != 6 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
o:
	f = 0
c:
	P = 1
	if w == P {
		l = P
		goto d
	}
	q = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 4 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	l = 0
d:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	if f != 0 {
		goto q
	}
	if r == 0 {
		goto r
	}
	V = r + 16
	aC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aD = Fn910(m, d+-20, V, V+aC, 0, d+-4, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = aG
t:
	if 0 <= W {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9538(m, 1, 8959838, d+-48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
i:
	if f != 0 {
		goto e
	}
	Fn895(m, d+-20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
e:
	m.G0 = b - -64
	return
f:
	Fn9530(m, v, t, 0, u, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto e
k:
	x = 1
	Fn9529(m, x, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		s = h
		t = h
		u = 0
		v = x
		goto f
	}
b:
	return
l:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == 0 {
		f = n
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == g {
		f = n
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ag&1 != 0 {
		goto u
	}
	C = i
v:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == g)
	if j == g {
		k = D
		goto g
	}
	if j != 0 {
		C = j
		goto v
	}
	k = D
g:
	E = k
w:
	if E != 0 {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	F = aj
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if z == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+288))
	o = ah
	p = z - 1
z:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == g)
	if A == g {
		k = B
		goto g
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto z
	}
	k = B
	goto g
y:
	E = 0
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ai
	goto c
n:
	if G == 4 {
		goto A
	}
	I = 1
	al = Fn9560(m, e, d+-8, d+-12, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 10 {
		goto B
	}
	L = e
	N = J
C:
	switch N&255 - 2 {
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
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8, 9, 13, 15:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 14:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	default:
		O = 8710982
	}
S:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9537(m, 1, 8682040, d+-32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	s = e
	t = 1
	u = 0
	v = I
	goto f
A:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	f = H
	goto c
Q:
	O = 8705109
	goto S
E:
	c = 8780740
	goto a
D:
	c = 8800673
	goto a
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493992
	goto a
P:
	c = 8896023
	goto a
O:
	c = 8891287
	goto a
I:
	c = 8414685
	goto a
N:
	c = 8839066
	goto a
M:
	c = 8839331
	goto a
K:
	c = 8869551
	goto a
H:
	c = 8758555
	goto a
G:
	c = 8494133
	goto a
F:
	c = 8459864
	goto a
J:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c = as + 16
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ap
	goto C
T:
	S = 2
	aw = Fn9553(m, q, d+-16, S)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		s = q
		t = S
		u = R
		v = 9
		goto f
	}
	l = 0
	goto d
p:
	R = 1
	if Q != R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l = 1
	goto d
U:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	if l != 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = X
	ae = aL
W:
	aM = Fn881(m, Y, ae, ad, 1)
	a = m.M
	if f == 0 {
		goto X
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	goto e
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 2, 8959838, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto i
q:
	az = *(*int32)(unsafe.Add(a, uint32(f-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	U = *(*int32)(unsafe.Add(a, uint32(f-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	W = U
	goto t
r:
	aA = Fn892(m, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	goto h
s:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto i
V:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(ab) < uint32(Z) {
		goto Y
	}
	ac = ab
Z:
	ad = ac
	ae = aa
	goto W
Y:
	ac = Z
	goto Z
X:
	Fn895(m, d+-20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, bY, b, ar, ab, y, z, as, at, au, av, A, aw, ax, bZ, ay int32
	var az, aA, aB, aC, aD, ac, B, b0, b1, aE, b2, aF, b3, b4, C, D int32
	var o, d, aG, aH, aI, aJ, p, e, aK, ad, aL, aM, aN, ae, E, F int32
	var aO, aP, aQ, aR, G, aS, aT, b5, aU, aV, aW, aX, aY, aZ, af, H int32
	var b6, b7, a0, b8, a1, b9, ca, I, J, q, f, a2, a3, a4, a5, r int32
	var g, a6, ag, a7, K, cb, cc, a8, a9, ba, cd, s, h, ah, bb, bc int32
	var bd, be, i, t, bf, ai, aj, bg, bh, bi, ak, L, N, bj, bk, bl int32
	var bm, O, bn, bo, ce, bp, bq, br, bs, bt, bu, al, P, cf, cg, bv int32
	var ch, bw, ci, cj, Q, R, u, j, bx, by, bz, bA, v, k, bB, am int32
	var bC, ck, S, an, bD, bE, ao, T, U, bF, bG, bH, bI, V, bJ, bK int32
	var cl, bL, bM, bN, bO, bP, bQ, ap, W, cm, cn, bR, co, bS, cp, cq int32
	var X, Y, w, l, bT, bU, bV, bW, x, n, bX, aq, cr, cs, ct, cu int32
	var cv, cw, cx, c, Z int32
	aa = 0
	bY = m.G0
	b = bY - 32
	m.G0 = b
	if uint32(l0-2147483646) < 2147483651 {
		Z = aa
		goto b
	}
	if uint32(l2-31) < 4294967266 {
		Z = aa
		goto b
	}
	switch l1 - 1 {
	case 0, 1:
		goto v
	case 2:
		goto w
	case 3, 4, 5:
		goto x
	default:
	}
	bD = 1
	bE = b + 28
	ao = b + 24
	T = b + 16
	U = b + 12
	bF = 0
	bG = l0 + bD - bD
	bH = 19
	bI = base.I32_div_u_s(bG, bH)
	*(*int32)(unsafe.Add(a, uint32(bE))) = bI
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG - bI*bH
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 46713 < V {
		goto y
	}
	bJ = V*45971 + 31524
	bK = int32(uint32(bJ) >> 16)
	cl = base.I32_div_u_s(bK^2147483640, int32(2744))
	if uint32(cl) < uint32(V) {
		ap = bF
		W = 0
		goto h
	}
	bL = bK + V*2744
	bM = 25920
	bN = base.I32_div_u_s(bL, bM)
	bO = 16
	bP = bJ&65535 | (bN*39616+bL)<<(uint(bO)%32)
	bQ = base.I32_div_u_s(bP, bM)
	ap = bQ | bN<<(uint(bO)%32)
	W = bQ*-25920 + bP
h:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[2])))
	bR = cn*765433 + W
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	bS = 25920
	cp = base.I32_div_s(bR, bS)
	*(*int32)(unsafe.Add(a, uint32(T))) = co + cp
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	X = base.I32_rem_s(cq, bS)
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	l = base.I32_rem_s(w, int32(7))
	if X <= 19439 {
		goto z
	}
	bU = 1
	bV = w + bU
	bW = l + bU
	if bW == 7 {
		bX = bV
		goto A
	}
	x = bW
	n = bV
c:
	if 5 < uint32(x) {
		aq = n
		goto i
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		aq = n
		goto i
	}
	bX = n
A:
	aq = bX + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	switch l1 - 7 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
		Z = aa
	}
b:
	m.G0 = b + 32
	return Z
a:
	Z = c + 347997
	goto b
x:
	bh = 1
	bi = b + 28
	ak = b + 24
	L = b + 16
	N = b + 12
	bj = 0
	bk = l0 + bh - bh
	bl = 19
	bm = base.I32_div_u_s(bk, bl)
	*(*int32)(unsafe.Add(a, uint32(bi))) = bm
	*(*int32)(unsafe.Add(a, uint32(ak))) = bk - bm*bl
	O = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 46713 < O {
		goto I
	}
	bn = O*45971 + 31524
	bo = int32(uint32(bn) >> 16)
	ce = base.I32_div_u_s(bo^2147483640, int32(2744))
	if uint32(ce) < uint32(O) {
		al = bj
		P = 0
		goto j
	}
	bp = bo + O*2744
	bq = 25920
	br = base.I32_div_u_s(bp, bq)
	bs = 16
	bt = bn&65535 | (br*39616+bp)<<(uint(bs)%32)
	bu = base.I32_div_u_s(bt, bq)
	al = bu | br<<(uint(bs)%32)
	P = bu*-25920 + bt
j:
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[2])))
	bv = cg*765433 + P
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	bw = 25920
	ci = base.I32_div_s(bv, bw)
	*(*int32)(unsafe.Add(a, uint32(L))) = ch + ci
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = base.I32_rem_s(cj, bw)
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	j = base.I32_rem_s(u, int32(7))
	if Q <= 19439 {
		goto J
	}
	by = 1
	bz = u + by
	bA = j + by
	if bA == 7 {
		bB = bz
		goto K
	}
	v = bA
	k = bz
d:
	if 5 < uint32(v) {
		am = k
		goto k
	}
	if int32(1)<<(uint(v)%32)&41 == 0 {
		am = k
		goto k
	}
	bB = k
K:
	am = bB + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = am
	bC = 1
	ck = base.I32_rem_u_s(l0-bC, int32(19))
	if bC<<(uint(ck)%32)&187227 != 0 {
		goto L
	}
	S = -59
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch l1 - 4 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	c = S + l2 + an - 178
	goto a
w:
	aN = b + 28
	ae = b + 24
	E = b + 16
	F = b + 12
	aO = 0
	aP = l0 - 1
	aQ = 19
	aR = base.I32_div_u_s(aP, aQ)
	*(*int32)(unsafe.Add(a, uint32(aN))) = aR
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP - aR*aQ
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 46713 < G {
		goto P
	}
	aS = G*45971 + 31524
	aT = int32(uint32(aS) >> 16)
	b5 = base.I32_div_u_s(aT^2147483640, int32(2744))
	if uint32(b5) < uint32(G) {
		af = aO
		H = 0
		goto l
	}
	aU = aT + G*2744
	aV = 25920
	aW = base.I32_div_u_s(aU, aV)
	aX = 16
	aY = aS&65535 | (aW*39616+aU)<<(uint(aX)%32)
	aZ = base.I32_div_u_s(aY, aV)
	af = aZ | aW<<(uint(aX)%32)
	H = aZ*-25920 + aY
l:
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<2)+uint32(_consts[2])))
	a0 = b7*765433 + H
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = 25920
	b9 = base.I32_div_s(a0, a1)
	*(*int32)(unsafe.Add(a, uint32(E))) = b8 + b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	I = base.I32_rem_s(ca, a1)
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	f = base.I32_rem_s(q, int32(7))
	if I <= 19439 {
		goto Q
	}
	a3 = 1
	a4 = q + a3
	a5 = f + a3
	if a5 == 7 {
		a6 = a4
		goto R
	}
	r = a5
	g = a4
e:
	if 5 < uint32(r) {
		ag = g
		goto m
	}
	if int32(1)<<(uint(r)%32)&41 == 0 {
		ag = g
		goto m
	}
	a6 = g
R:
	ag = a6 + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = base.I32_rem_s(a7+1, int32(19))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[3])))
	a8 = cb + cc*765433
	a9 = 25920
	ba = base.I32_div_s(a8, a9)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ba + cd
	h = base.I32_rem_s(s, int32(7))
	ah = a8 - ba*a9
	if ah <= 19439 {
		goto S
	}
	bc = 1
	bd = s + bc
	be = h + bc
	if be == 7 {
		bf = bd
		goto T
	}
	i = bd
	t = be
f:
	if 5 < uint32(t) {
		ai = i
		goto n
	}
	if int32(1)<<(uint(t)%32)&41 == 0 {
		ai = i
		goto n
	}
	bf = i
T:
	ai = bf + 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = ai - aj
	if base.B2i32(bg != 385)&base.B2i32(bg != 355) == 0 {
		goto U
	}
	c = l2 + aj + 58
	goto a
v:
	ar = b + 28
	ab = b + 24
	y = b + 16
	z = b + 12
	as = 0
	at = l0 - 1
	au = 19
	av = base.I32_div_u_s(at, au)
	*(*int32)(unsafe.Add(a, uint32(ar))) = av
	*(*int32)(unsafe.Add(a, uint32(ab))) = at - av*au
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 46713 < A {
		goto V
	}
	aw = A*45971 + 31524
	ax = int32(uint32(aw) >> 16)
	bZ = base.I32_div_u_s(ax^2147483640, int32(2744))
	if uint32(bZ) < uint32(A) {
		ac = as
		B = 0
		goto o
	}
	ay = ax + A*2744
	az = 25920
	aA = base.I32_div_u_s(ay, az)
	aB = 16
	aC = aw&65535 | (aA*39616+ay)<<(uint(aB)%32)
	aD = base.I32_div_u_s(aC, az)
	ac = aD | aA<<(uint(aB)%32)
	B = aD*-25920 + aC
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[2])))
	aE = b1*765433 + B
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = 25920
	b3 = base.I32_div_s(aE, aF)
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	C = base.I32_rem_s(b4, aF)
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	d = base.I32_rem_s(o, int32(7))
	if C <= 19439 {
		goto W
	}
	aH = 1
	aI = o + aH
	aJ = d + aH
	if aJ == 7 {
		aK = aI
		goto X
	}
	p = aJ
	e = aI
g:
	if 5 < uint32(p) {
		ad = e
		goto p
	}
	if int32(1)<<(uint(p)%32)&41 == 0 {
		ad = e
		goto p
	}
	aK = e
X:
	ad = aK + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ad
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = 1
	if l1 == aM {
		c = aL + l2 - aM
		goto a
	}
	c = aL + l2 + 29
	goto a
V:
	ac = as
	B = 0
	goto o
W:
	if C < 9924 {
		goto q
	}
	if d != 2 {
		goto q
	}
	if (int32(base.Ui32(int32(187227))>>(uint(D)%32))|base.B2i32(18 < uint32(D)))&1 != 0 {
		goto Y
	}
q:
	if C < 16789 {
		p = d
		e = o
		goto g
	}
	if int32(base.Ui32(int32(149833))>>(uint(D)%32))&base.B2i32(uint32(D) < 18)&base.B2i32(d == 1) == 0 {
		p = d
		e = o
		goto g
	}
Y:
	aG = 1
	p = d + aG
	e = o + aG
	goto g
P:
	af = aO
	H = 0
	goto l
Q:
	if I < 9924 {
		goto r
	}
	if f != 2 {
		goto r
	}
	if (int32(base.Ui32(int32(187227))>>(uint(J)%32))|base.B2i32(18 < uint32(J)))&1 != 0 {
		goto Z
	}
r:
	if I < 16789 {
		r = f
		g = q
		goto e
	}
	if int32(base.Ui32(int32(149833))>>(uint(J)%32))&base.B2i32(uint32(J) < 18)&base.B2i32(f == 1) == 0 {
		r = f
		g = q
		goto e
	}
Z:
	a2 = 1
	r = f + a2
	g = q + a2
	goto e
S:
	if ah < 9924 {
		goto s
	}
	if h != 2 {
		goto s
	}
	if (int32(base.Ui32(int32(187227))>>(uint(K)%32))|base.B2i32(K < 0))&1 != 0 {
		goto aa
	}
s:
	if ah < 16789 {
		i = s
		t = h
		goto f
	}
	if int32(base.Ui32(int32(149833))>>(uint(K)%32))&base.B2i32(uint32(K) < 18)&base.B2i32(h == 1) == 0 {
		i = s
		t = h
		goto f
	}
aa:
	bb = 1
	i = s + bb
	t = h + bb
	goto f
U:
	c = l2 + aj + 59
	goto a
I:
	al = bj
	P = 0
	goto j
J:
	if Q < 9924 {
		goto t
	}
	if j != 2 {
		goto t
	}
	if (int32(base.Ui32(int32(187227))>>(uint(R)%32))|base.B2i32(18 < uint32(R)))&1 != 0 {
		goto ab
	}
t:
	if Q < 16789 {
		v = j
		k = u
		goto d
	}
	if int32(base.Ui32(int32(149833))>>(uint(R)%32))&base.B2i32(uint32(R) < 18)&base.B2i32(j == 1) == 0 {
		v = j
		k = u
		goto d
	}
ab:
	bx = 1
	v = j + bx
	k = u + bx
	goto d
L:
	S = -29
	goto M
O:
	c = S + l2 + an - 208
	goto a
N:
	c = S + l2 + an - 237
	goto a
y:
	ap = bF
	W = 0
	goto h
z:
	if X < 9924 {
		goto u
	}
	if l != 2 {
		goto u
	}
	if (int32(base.Ui32(int32(187227))>>(uint(Y)%32))|base.B2i32(18 < uint32(Y)))&1 != 0 {
		goto ac
	}
u:
	if X < 16789 {
		x = l
		n = w
		goto c
	}
	if int32(base.Ui32(int32(149833))>>(uint(Y)%32))&base.B2i32(uint32(Y) < 18)&base.B2i32(l == 1) == 0 {
		x = l
		n = w
		goto c
	}
ac:
	bT = 1
	x = l + bT
	n = w + bT
	goto c
H:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cx - 30
	goto a
G:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cw - 60
	goto a
F:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cv - 89
	goto a
E:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cu - 119
	goto a
D:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + ct - 148
	goto a
C:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cs - 178
	goto a
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cr - 207
	goto a
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, O, d, P, Q, R, l, u, S, T, U, g, V, v, w, W int32
	var x, y, z, A, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah int32
	var ai, B, aj, o, h, C, b, ak, al, i, j, am, an, c, ao, ap int32
	var D, E, p, aq, F, ar, G, H, I, J, K, as, at, q, r, au int32
	var s, k, L, av, aw, ax, ay, N, az, aA, t, aB, aC int32
	var e int64
	_, _, _, _, _ = aa, ac, ae, ag, ai
	f = 0
	O = m.G0
	d = O - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 44
	Q = Fn9565(m, P, 8580701, d+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if u == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = V - 5
	if uint32(v) <= 13 {
		goto g
	}
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)+32))
	x = base.B2i32(W == 0)
i:
	if x != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if Z != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 48
	return
a:
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	Fn11878(m, 0, 9036108, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	w = 1
	if int32(base.Ui32(int32(16035))>>(uint(v)%32))&w != 0 {
		x = w
		goto i
	}
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if y != 0 {
		goto m
	}
n:
	A = 9909848
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1206(m, 7, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto o
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	aa = 25697564
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	ac = 25697552
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = n
	ae = 25697568
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	ag = 25697572
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	ai = 25697560
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = d + 36
	if h != 0 {
		goto q
	}
r:
	if o == 0 {
		t = 115
		goto d
	}
	C = 0
	b = Fn12424(m, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		t = 2
		goto d
	}
	Fn12352(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	if b == i {
		s = i
		goto c
	}
	if o == 0 {
		s = i
		goto c
	}
	j = Fn12678(m, o, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if E != 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aq == -554844497 {
		goto v
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+88))
	G = 0
	H = ar
x:
	I = G
	J = H
	K = 4
y:
	as = *(*int32)(unsafe.Add(a, uint32(b+K)))
	Fn12269(m, I, J, as, 1, b+384)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
z:
	if k != 0 {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = ay
C:
	Fn12410(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn12422(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = N
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = ab
	*(*int32)(unsafe.Add(a, _consts[5])) = ad
	*(*int32)(unsafe.Add(a, _consts[6])) = af
	*(*int32)(unsafe.Add(a, _consts[7])) = ah
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	if B == 0 {
		goto D
	}
E:
	if t != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Fn12513(m, g, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto r
c:
	k = s
	goto z
F:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if q == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + au
e:
	s = c
	goto c
s:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	c = m.T0[an].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c != 0 {
		goto F
	}
	Fn12661(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
u:
	I = E
	J = f
	K = 500
	goto y
v:
	F = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if F != 0 {
		G = F
		H = f
		goto x
	}
	goto w
A:
	L = Fn12355(m, b, k, 0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	Fn12482(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		N = 0
		goto C
	}
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	goto H
D:
	*(*int32)(unsafe.Add(a, _consts[10])) = 1
	goto E
}
func Fn1282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, aq, b, ar, I, as, o, J, K, L, at, au, c, p, av, aw int32
	var N, O, ax, q, r, s, t, ay, P, u, Q, R, az, aA, aB, d int32
	var S, T, aC, aD, aE, aF, aG, aH, U, V, W, aI, aJ, e, v, f int32
	var w, X, aK, aL, Y, aM, g, h, aN, x, aO, aP, y, Z, z, A int32
	var aa, aQ, ab, i, B, ac, C, D, ad, aR, ae, j, aS, E, aT, af int32
	var aU, aV, F, ag, ah, ai, aj, aW, aX, aY, aZ, G, ak, k, al, l int32
	var a0, am, an, H, ao, a1, a2, a3, a4, a5, a6, ap, a7, a8, a9, ba int32
	var bb, bc, bd, be int32
	var bf, bg, bh, bi int64
	n = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto n
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	c = au
g:
	p = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto p
	}
	N = 2
	O = Fn9547(m, p, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto h
	}
	q = p
	r = 4
	s = N
	t = 9
i:
	Fn9530(m, t, s, 0, r, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = u - 16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = Fn1554(m, c, P, b+12, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE == 2 {
		goto s
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if f == e {
		g = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if v == w {
		goto t
	}
	if w&1 != 0 {
		goto u
	}
	X = w
v:
	if X != 0 {
		g = e
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = Fn12692(m, aK, v)
	a = m.M
	if aL == 0 {
		g = e
		goto d
	}
	Y = 1
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aM != 0 {
		g = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	g = Y
d:
	h = g
w:
	if c == 0 {
		x = e
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 28 {
		x = e
		goto k
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(c+24)))
	bh = *(*int64)(unsafe.Add(a, uint32(c+32)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(c+40))))
	x = base.B2i32(bf^8588134942460114024|(bg^8245860241316411255)|(bh^8660203526392196967|(bi^1819112552)) == 0)
k:
	if h != x {
		goto x
	}
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = 8791648
	if y == Z {
		goto y
	}
	if y == 0 {
		goto z
	}
	z = y
	A = Z
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa != aQ {
		goto B
	}
	ab = 1
	if aa != 0 {
		z = z + ab
		A = A + ab
		goto A
	}
	i = 1
e:
	if i == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = 8791648
	if B == ac {
		goto C
	}
	if B == 0 {
		goto D
	}
	C = B
	D = ac
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != aR {
		goto F
	}
	ae = 1
	if ad != 0 {
		C = C + ae
		D = D + ae
		goto E
	}
	j = 1
f:
	if j != 0 {
		goto c
	}
	Fn1205(m, 13, 8466490, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[ba].(func(*base.Module, int32))(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[bd].(func(*base.Module, int32))(m, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
n:
	I = 2
	Fn9529(m, I, I)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		q = 0
		r = n
		s = n
		t = 1
		goto i
	}
a:
	return
o:
	K = 1
	if J == K {
		c = n
		goto g
	}
	L = Fn9547(m, o, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto g
	}
	q = o
	r = 5
	s = K
	t = 9
	goto i
p:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	P = aw
	goto h
q:
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	Fn11878(m, 0, 9036108, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
r:
	Fn1206(m, T, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if E == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	af = aT + 1
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
l:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto G
	}
	ag = Fn28022(m, F)
	a = m.M
	ah = 0
	if ah < ag {
		goto H
	}
	ai = ah
I:
	aj = ai
J:
	aW = Fn1350(m, aV+8, F, aj, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aW
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+80))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = -1
	if G == 0 {
		H = ak
		goto m
	}
	k = aZ
K:
	if k == 0 {
		H = ak
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != 0 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an != 0 {
		k = an
		goto K
	}
	H = 0
m:
	ao = H
N:
	if ao != 1 {
		goto O
	}
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = Fn12225(m, a5, a6, -1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ap != 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto R
	}
	V = 0
S:
	W = Fn12550(m, aF, aG, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	if d == W {
		goto c
	}
	Fn1205(m, 13, 8500530, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aH != 0 {
		goto T
	}
	U = 0
U:
	V = U
	goto S
T:
	U = c + 16
	goto U
t:
	h = 1
	goto w
u:
	X = 0
	goto v
x:
	if h != 0 {
		goto V
	}
	Fn1205(m, 13, 8513113, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
V:
	Fn1205(m, 13, 8513235, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	i = 1
	goto e
z:
	i = 0
	goto e
B:
	i = 0
	goto e
C:
	j = 1
	goto f
D:
	j = 0
	goto f
F:
	j = 0
	goto f
G:
	aj = 0
	goto J
H:
	ai = ag
	goto I
L:
	l = al
W:
	if uint32(G) < uint32(l+20) {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(a0) < uint32(G)) {
		ao = 1
		goto N
	}
X:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am != 0 {
		l = am
		goto W
	}
	goto M
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[a2].(func(*base.Module, int32))(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	goto b
}
func Fn1324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, au, bh, b, bi, av, y, bj, aw, d, O, z, i, P, ax, bk int32
	var bl, ay, bm, j, az, Q, aA, R, S, aB, bn, aC, A, aD, g, bo int32
	var T, B, k, U, aE, bp, bq, aF, br, l, aG, V, aH, W, X, aI int32
	var bs, aJ, C, aK, aL, bt, bu, bv, c, bw, bx, by, bz, Y, bA, bB int32
	var bC, aM, bD, D, f, bE, bF, Z, aa, bG, bH, bI, bJ, bK, bL, ab int32
	var E, n, ac, aN, bM, bN, aO, bO, o, aP, aQ, e, bP, ad, F, p int32
	var ae, aR, bQ, bR, aS, bS, q, aT, af, aU, ag, ah, aV, bT, aW, G int32
	var bU, aX, ai, aY, aZ, r, a0, H, bV, a1, s, aj, I, t, ak, a2 int32
	var bW, bX, a3, bY, u, a4, al, a5, am, an, a6, bZ, a7, J, a8, h int32
	var b0, ao, K, v, ap, a9, b1, b2, ba, b3, w, bb, aq, bc, ar, as int32
	var bd, b4, be, L, b5, b6, b7, b8, at, b9, ca, bf, cb, cc, N, cd int32
	var ce, cf, cg, ch, ci, bg int32
	var cj, ck, cl int64
	_, _, _ = bK, cb, ch
	x = 0
	if l0 == x {
		b = x
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		b = x
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	b = bh
r:
	if b == 0 {
		goto z
	}
	if b == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av == 0 {
		goto s
	}
	y = av
A:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bj == 1 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aw != 0 {
		y = aw
		goto A
	}
s:
	d = 0
C:
	if d == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	z = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i == z {
		j = z
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if O == P {
		goto D
	}
	if P&1 != 0 {
		goto E
	}
	ax = P
F:
	if ax != 0 {
		j = z
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = Fn12692(m, bk, O)
	a = m.M
	if bl == 0 {
		j = z
		goto c
	}
	ay = 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bm != 0 {
		j = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	j = ay
c:
	az = j
G:
	if az == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = 8745688
	if Q == aA {
		goto H
	}
	if Q == 0 {
		goto I
	}
	R = Q
	S = aA
J:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aB != bn {
		goto K
	}
	aC = 1
	if aB != 0 {
		R = R + aC
		S = S + aC
		goto J
	}
	A = 1
j:
	if A == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD != 0 {
		goto L
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if bt == 0 {
		D = aL
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	c = Fn9467(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 111669149696
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(bx)
	cj = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	by = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = Fn1348(m, bv+8, bz, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bB&64 != 0 {
		D = Y
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		D = Y
		goto k
	}
	Fn9443(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	D = Y
k:
	f = Fn12496(m, b, D, 8830037, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if f == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
P:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aa = f
Q:
	Fn1560(m, aa)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = Fn12486(m, b, bH+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn12514(m, aa, bI)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return 0
z:
	Fn1206(m, 11, 1)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		return -1
	}
a:
	return 0
u:
	return bg
i:
	bg = 0
	goto u
B:
	d = y
	goto C
t:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	E = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n == E {
		o = E
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab == ac {
		goto R
	}
	if ac&1 != 0 {
		goto S
	}
	aN = ac
T:
	if aN != 0 {
		o = E
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bN = Fn12692(m, bM, ab)
	a = m.M
	if bN == 0 {
		o = E
		goto d
	}
	aO = 1
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bO != 0 {
		o = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ab
	o = aO
d:
	aP = o
U:
	if aP == 0 {
		bg = x
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ != 0 {
		goto V
	}
W:
	r = 0
X:
	if b == 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a0 == 0 {
		goto v
	}
	H = a0
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bV == 1 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a1 != 0 {
		H = a1
		goto Y
	}
v:
	s = 0
aa:
	if s == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	I = 0
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if t == I {
		u = I
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj == ak {
		goto ab
	}
	if ak&1 != 0 {
		goto ac
	}
	a2 = ak
ad:
	if a2 != 0 {
		u = I
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bX = Fn12692(m, bW, aj)
	a = m.M
	if bX == 0 {
		u = I
		goto e
	}
	a3 = 1
	bY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bY != 0 {
		u = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aj
	u = a3
e:
	a4 = u
ae:
	if a4 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a5 = 8709582
	if al == a5 {
		goto af
	}
	if al == 0 {
		goto ag
	}
	am = al
	an = a5
ah:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a6 != bZ {
		goto ai
	}
	a7 = 1
	if a6 != 0 {
		am = am + a7
		an = an + a7
		goto ah
	}
	J = 1
l:
	if J == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a8 == 0 {
		goto b
	}
	h = a8
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b0 != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	K = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if v == K {
		w = K
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ao == ap {
		goto ak
	}
	if ap&1 != 0 {
		goto al
	}
	a9 = ap
am:
	if a9 != 0 {
		w = K
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b2 = Fn12692(m, b1, ao)
	a = m.M
	if b2 == 0 {
		w = K
		goto f
	}
	ba = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b3 != 0 {
		w = ba
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ao
	w = ba
f:
	bb = w
an:
	if bb == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = 8949749
	if aq == bc {
		goto ao
	}
	if aq == 0 {
		goto ap
	}
	ar = aq
	as = bc
aq:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bd != b4 {
		goto ar
	}
	be = 1
	if bd != 0 {
		ar = ar + be
		as = as + be
		goto aq
	}
	L = 1
n:
	if L == 0 {
		goto m
	}
	if r != 0 {
		N = r
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = Fn1347(m, b6+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	at = Fn12496(m, b, b7, 8830037, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if at != 0 {
		goto as
	}
	Fn1206(m, 11, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return -1
D:
	az = 1
	goto G
E:
	ax = 0
	goto F
H:
	A = 1
	goto j
I:
	A = 0
	goto j
K:
	A = 0
	goto j
L:
	g = aD
at:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bo != 1 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if k == B {
		l = B
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T == U {
		goto au
	}
	if U&1 != 0 {
		goto av
	}
	aE = U
aw:
	if aE != 0 {
		l = B
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = Fn12692(m, bp, T)
	a = m.M
	if bq == 0 {
		l = B
		goto g
	}
	aF = 1
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if br != 0 {
		l = aF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	l = aF
g:
	aG = l
ax:
	if aG == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8830037
	if V == aH {
		goto ay
	}
	if V == 0 {
		goto az
	}
	W = V
	X = aH
aA:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aI != bs {
		goto aB
	}
	aJ = 1
	if aI != 0 {
		W = W + aJ
		X = X + aJ
		goto aA
	}
	C = 1
p:
	if C != 0 {
		aa = g
		goto Q
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aK != 0 {
		g = aK
		goto at
	}
	goto M
au:
	aG = 1
	goto ax
av:
	aE = 0
	goto aw
ay:
	C = 1
	goto p
az:
	C = 0
	goto p
aB:
	C = 0
	goto p
N:
	Fn1206(m, 11, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	return -1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	goto P
R:
	aP = 1
	goto U
S:
	aN = 0
	goto T
V:
	e = aQ
x:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bP != 1 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == F {
		q = F
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ad == ae {
		goto aC
	}
	if ae&1 != 0 {
		goto aD
	}
	aR = ae
aE:
	if aR != 0 {
		q = F
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = Fn12692(m, bQ, ad)
	a = m.M
	if bR == 0 {
		q = F
		goto h
	}
	aS = 1
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bS != 0 {
		q = aS
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	q = aS
h:
	aT = q
aF:
	if aT != 0 {
		goto aG
	}
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU != 1 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aX != 0 {
		e = aX
		goto x
	}
y:
	ai = e
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if aY != 0 {
		e = aY
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if aZ != 0 {
		ai = aZ
		goto aI
	}
	goto W
aC:
	aT = 1
	goto aF
aD:
	aR = 0
	goto aE
aG:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = 8830037
	if af == aU {
		goto aJ
	}
	if af == 0 {
		goto aK
	}
	ag = af
	ah = aU
aL:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aV != bT {
		goto aM
	}
	aW = 1
	if aV != 0 {
		ag = ag + aW
		ah = ah + aW
		goto aL
	}
	G = 1
q:
	if G != 0 {
		r = e
		goto X
	}
	goto aH
aJ:
	G = 1
	goto q
aK:
	G = 0
	goto q
aM:
	G = 0
	goto q
o:
	Fn1560(m, N)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = Fn12486(m, b, ce+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn12514(m, N, cf)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
as:
	cb = Fn12514(m, h, at)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = at
	goto o
b:
	if r != 0 {
		N = r
		goto o
	}
	goto i
Z:
	s = H
	goto aa
ab:
	a4 = 1
	goto ae
ac:
	a2 = 0
	goto ad
af:
	J = 1
	goto l
ag:
	J = 0
	goto l
ai:
	J = 0
	goto l
m:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bf != 0 {
		h = bf
		goto aj
	}
	goto b
ak:
	bb = 1
	goto an
al:
	a9 = 0
	goto am
ao:
	L = 1
	goto n
ap:
	L = 0
	goto n
ar:
	L = 0
	goto n
}
func Fn1701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, C, b, j, D, k, E, r, s, e, l, f, o, F, G, H int32
	var I, t, J, K, L, N, O, u, v, P, w, Q, R, x, p, S int32
	var q, T, U, V, W, X, Y, y, c, Z, d, aa, ab, z, ac, A int32
	var B, ad, ae, af, ag, g, ah, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq, i, ar, as, at, au, av, aw int32
	_ = W
	n = 0
	C = m.G0
	b = C - 384
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto j
	}
	if j == 1 {
		e = n
		l = n
		f = 0
		goto e
	}
	r = l0 - -64
	if uint32(j) < 3 {
		e = r
		l = n
		f = 0
		goto e
	}
	if j == 4 {
		goto k
	}
	s = 0
l:
	e = r
	l = s
	f = l0 + 80
e:
	o = l0 + 48
	base.MemoryFill(m, b, int32(0), int32(384))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F - 6 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	N = Fn11649(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto o
	}
	w = u + 16
	Q = Fn28022(m, w)
	a = m.M
	if Q != v {
		goto p
	}
	x = 0
	p = Fn9269(m, w, 8992232, 16, x, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		goto q
	}
	U = Fn1690(m, b, p, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9235(m, p, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
g:
	Fn1692(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 384
	return
j:
	Fn9529(m, 1, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
k:
	s = l0 + 96
	goto l
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y != 0 {
		goto r
	}
s:
	Fn1692(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, _consts[19]))
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	t = Fn11509(m, G, 8702188, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	K = Fn1690(m, b, t, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto g
	}
	goto f
o:
	Fn9543(m, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 1, 8540610, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
q:
	q = 0
	Fn1691(m, q, q, 2, 8833052, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
t:
	d = Fn9504(m, c, 1, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto v
	}
w:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(ac)
	A = d
	B = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if e|f == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ad != 0 {
		goto y
	}
z:
	af = Fn1695(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
h:
	if e == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ah != 0 {
		goto A
	}
	Fn11806(m, g+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
i:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if am != 0 {
		goto B
	}
	Fn11806(m, h+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
c:
	if l == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ar != 0 {
		goto C
	}
	Fn11806(m, i+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
d:
	Fn1692(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
r:
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c != 0 {
		goto t
	}
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	A = ab
	B = 6
	goto x
v:
	base.MemoryCopy(m, z, y, c)
	goto w
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae != 0 {
		goto h
	}
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn9640(m, g, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn9640(m, h, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9640(m, i, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, d, aP, V, aQ, o, aR, p, c, aS, aT, q, aU, W, aV, y int32
	var z, X, Y, Z, r, aa, s, ab, aW, A, aX, B, aY, aZ, a0, a1 int32
	var ac, a2, a3, a4, C, a5, ad, a6, a7, ae, a8, a9, f, D, ba, b int32
	var af, bb, ag, bc, E, ah, t, u, g, bd, be, F, v, bf, bg, bh int32
	var bi, h, ai, aj, ak, al, am, G, i, an, ao, H, j, ap, aq, I int32
	var k, ar, bj, l, J, K, bk, as, L, n, at, N, O, bl, au, e int32
	var P, Q, w, R, bm, bn, av, bo, aw, bp, ax, bq, ay, az, aA, aB int32
	var aC, aD, S, aE, aF, T, aG, aH, aI, br, aJ, U, aK, aL, x, aM int32
	var aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP != 3 {
		goto h
	}
	p = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 8 {
		goto i
	}
	A = c
j:
	if A != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
h:
	V = 3
	Fn9529(m, V, V)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	return
f:
	C = l0 + 80
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a5 == 4 {
		goto l
	}
	a6 = Fn9553(m, C, d+12, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = a9
n:
	D = 0
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	b = *(*int32)(unsafe.Add(a, uint32(ba-8)))
	if b == D {
		x = D
		goto c
	}
	if uint32(f-256) < 4294966785 {
		x = D
		goto c
	}
	if f == 0 {
		aM = 1
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af <= 0 {
		x = 1
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if bb != 0 {
		goto p
	}
	ag = 1343
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = bc
	ah = af
	t = 0
r:
	if 0 < E {
		goto s
	}
	aJ = E
	U = ah
t:
	aK = 1
	aL = t + aK
	if aL < U {
		E = aJ
		ah = U
		t = aL
		goto r
	}
	x = aK
c:
	aM = x
o:
	if aM == 1 {
		goto u
	}
	aN = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto b
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 3, 1, a3+16, 0, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
d:
	B = l0 - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 4 {
		goto w
	}
	a0 = Fn9553(m, B, d+8, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto f
	}
	ac = 0
	Fn9530(m, 9, 2, ac, ac, B)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if q == c {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aU&1 != 0 {
		goto x
	}
	Z = q
y:
	r = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(r == c)
	if r == c {
		s = aa
		goto e
	}
	if r != 0 {
		Z = r
		goto y
	}
	s = aa
e:
	ab = s
z:
	if ab != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	A = aW
	goto j
x:
	W = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if W == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+288))
	y = aV
	z = W - 1
B:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == c)
	if X == c {
		s = Y
		goto e
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto B
	}
	s = Y
	goto e
A:
	ab = 0
	goto z
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	goto f
l:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	f = ad
	goto n
m:
	ae = 0
	Fn9530(m, 9, 3, ae, ae, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	ag = 1342
	goto q
s:
	u = 0
C:
	g = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, b, u, t)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if be != 0 {
		goto D
	}
	v = g << 2
	bf = *(*int32)(unsafe.Add(a, uint32(b+6200+v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v+(b+2064))))
	bh = *(*int32)(unsafe.Add(a, uint32(v+(b+1040))))
	bi = *(*int32)(unsafe.Add(a, uint32(v+(b+16))))
	h = bf
	ai = bg
	aj = bh
	ak = bi
E:
	al = ak + f
	am = 0
	if am < al {
		goto F
	}
	G = am
G:
	if 255 <= G {
		goto H
	}
	i = G
I:
	an = f + aj
	ao = 0
	if ao < an {
		goto J
	}
	H = ao
K:
	if 255 <= H {
		goto L
	}
	j = H
M:
	ap = f + ai
	aq = 0
	if aq < ap {
		goto N
	}
	I = aq
O:
	if 255 <= I {
		goto P
	}
	k = I
Q:
	ar = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if bj == ar {
		goto R
	}
	N = j<<8 + i<<16 + k + h<<24
S:
	if N == -1 {
		goto T
	}
	aG = N
U:
	Fn2120(m, b, u, t, aG)
	a = m.M
	aH = u + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH < aI {
		u = aH
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = aI
	U = br
	goto t
D:
	F = 255
	h = int32(uint32(g)>>24) & 127
	ai = g & F
	aj = int32(uint32(g)>>8) & F
	ak = int32(uint32(g)>>16) & F
	goto E
F:
	G = al
	goto G
H:
	i = 255
	goto I
J:
	H = an
	goto K
L:
	j = 255
	goto M
N:
	I = ap
	goto O
P:
	k = 255
	goto Q
R:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < l {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 1
	L = l
X:
	n = b + L<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = j
	*(*int32)(unsafe.Add(a, uint32(n+16))) = i
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = h
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	at = L
Y:
	N = at
	goto S
V:
	J = b + 3088
	K = ar
Z:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk != 0 {
		goto aa
	}
	as = K + 1
	if l != as {
		J = J + 4
		K = as
		goto Z
	}
	if l == 256 {
		at = -1
		goto Y
	}
	goto W
aa:
	L = K
	goto X
T:
	O = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if bl == O {
		goto ab
	}
	T = j<<8 + i<<16 + k + h<<24
g:
	aG = T
	goto U
ac:
	e = b + 6200
	P = 1
	Q = -1
	w = O
	R = O
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if bm == 0 {
		goto ae
	}
	aD = P
	S = Q
	aE = w
af:
	aF = R + 1
	if au != aF {
		e = e + 4
		P = aD
		Q = S
		w = aE
		R = aF
		goto ad
	}
	T = S
	goto g
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < au {
		goto ac
	}
	T = -1
	goto g
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	av = bn - j
	bo = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	aw = bo - i
	bp = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	ax = bp - k
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bq - h
	az = av*av + aw*aw + ax*ax + ay*ay
	aA = P | base.B2i32(az < w)
	if aA != 0 {
		goto ag
	}
	aB = w
ah:
	if aA != 0 {
		goto ai
	}
	aC = Q
aj:
	aD = 0
	S = aC
	aE = aB
	goto af
ag:
	aB = az
	goto ah
ai:
	aC = R
	goto aj
u:
	aN = 3
	goto v
}
func Fn2359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, i, ag, ah, ai, j, k, aj, aU, ak, aV, al int32
	var l, am, n, an, aW, o, p, ao, ap, q, r, aq, aX, ar, aY, as int32
	var s, at, t, au, aZ, u, v, av, aw, w, x, ax, a0, ay, a1, az int32
	var y, aA, z, aB, a2, aC, aD, aE, aF, A, B, aG, a3, aH, a4, aI int32
	var C, aJ, D, E, a5, F, a6, G, a7, H, I, c, d, a8, aK, a9 int32
	var ba, bb, J, bc, K, bd, L, be, N, aL, bf, O, bg, P, bh, Q int32
	var bi, R, aM, bj, S, bk, T, bl, U, bm, V, aN, bn, W, bo, X int32
	var bp, Y, bq, Z, aa, e, f, br, aO, bs, ab, bt, ac, bu, ad, bv int32
	var ae, af, g, h, bw, aP, bx int32
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aS = Fn9565(m, aR, 9031678, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 3 {
		goto o
	}
	o = i
	p = ag
p:
	if p == 14 {
		goto q
	}
	u = o
	v = p
r:
	if v == 15 {
		goto s
	}
	aC = u
	aD = v
t:
	if aD != 17 {
		goto d
	}
	aE = aC + 16
	aF = 8762757
	if aE == aF {
		goto u
	}
	A = aE
	B = aF
	aG = 17
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[24]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[24]))))
	if aH == aI {
		goto w
	}
	D = aH - aI
e:
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	if E != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if F != 0 {
		goto z
	}
A:
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	if G != 0 {
		goto B
	}
C:
	H = 9165880
f:
	I = H
D:
	c = Fn28022(m, I)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aK = d + 16
	if c != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aK))) = uint8(a9)
b:
	m.G0 = b + 16
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	if ab != 0 {
		goto H
	}
I:
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	if ad != 0 {
		goto L
	}
M:
	ae = 9165880
g:
	af = ae
N:
	g = Fn28022(m, af)
	a = m.M
	h = Fn9490(m, g&-8+24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aP = h + 16
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(g+aP))) = uint8(bx)
	goto b
Q:
	W = *(*int32)(unsafe.Add(a, _consts[30]))
	if W != 0 {
		goto R
	}
S:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto T
	}
U:
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if Y != 0 {
		goto V
	}
W:
	Z = 9165880
h:
	aa = Z
X:
	e = Fn28022(m, aa)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aO = f + 16
	if e != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aO))) = uint8(bs)
	goto b
c:
	ba = Fn11261(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	if J != 0 {
		goto aa
	}
ab:
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	if K != 0 {
		goto ac
	}
ad:
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	if L != 0 {
		goto ae
	}
af:
	N = 9165880
i:
	aL = N
ag:
	Fn9582(m, l1, 8762446, 14, aL)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	if O != 0 {
		goto ah
	}
ai:
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	if P != 0 {
		goto aj
	}
ak:
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q != 0 {
		goto al
	}
am:
	R = 9165880
j:
	aM = R
an:
	Fn9582(m, l1, 8762424, 15, aM)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	if S != 0 {
		goto ao
	}
ap:
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	if T != 0 {
		goto aq
	}
ar:
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	if U != 0 {
		goto as
	}
at:
	V = 9165880
k:
	aN = V
au:
	Fn9582(m, l1, 8762757, 17, aN)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	ah = i + 16
	ai = 8713214
	if ah == ai {
		goto av
	}
	j = ah
	k = ai
	aj = 3
aw:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[24]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[24]))))
	if ak == al {
		goto ax
	}
	n = ak - al
l:
	if n == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)+12))
	o = an
	p = aW
	goto p
av:
	n = 0
	goto l
ay:
	n = 0
	goto l
ax:
	l = 1
	am = aj - l
	if am != 0 {
		j = j + l
		k = k + l
		aj = am
		goto aw
	}
	goto ay
q:
	ao = o + 16
	ap = 8762446
	if ao == ap {
		goto az
	}
	q = ao
	r = ap
	aq = 14
aA:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[24]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[24]))))
	if ar == as {
		goto aB
	}
	t = ar - as
m:
	if t == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	u = au
	v = aZ
	goto r
az:
	t = 0
	goto m
aC:
	t = 0
	goto m
aB:
	s = 1
	at = aq - s
	if at != 0 {
		q = q + s
		r = r + s
		aq = at
		goto aA
	}
	goto aC
s:
	av = u + 16
	aw = 8762424
	if av == aw {
		goto aD
	}
	w = av
	x = aw
	ax = 15
aE:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[24]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[24]))))
	if ay == az {
		goto aF
	}
	z = ay - az
n:
	if z == 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = a2
	goto t
aD:
	z = 0
	goto n
aG:
	z = 0
	goto n
aF:
	y = 1
	aA = ax - y
	if aA != 0 {
		w = w + y
		x = x + y
		ax = aA
		goto aE
	}
	goto aG
u:
	D = 0
	goto e
aH:
	D = 0
	goto e
w:
	C = 1
	aJ = aG - C
	if aJ != 0 {
		A = A + C
		B = B + C
		aG = aJ
		goto v
	}
	goto aH
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 != 0 {
		I = E
		goto D
	}
	goto y
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a6 != 0 {
		H = F
		goto f
	}
	goto A
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 0 {
		H = G
		goto f
	}
	goto C
E:
	base.MemoryCopy(m, aK, I, c)
	goto F
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bc != 0 {
		aL = J
		goto ag
	}
	goto ab
ac:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		N = K
		goto i
	}
	goto ad
ae:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if be != 0 {
		N = L
		goto i
	}
	goto af
ah:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bg != 0 {
		aM = O
		goto an
	}
	goto ai
aj:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bh != 0 {
		R = P
		goto j
	}
	goto ak
al:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bi != 0 {
		R = Q
		goto j
	}
	goto am
ao:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bk != 0 {
		aN = S
		goto au
	}
	goto ap
aq:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bl != 0 {
		V = T
		goto k
	}
	goto ar
as:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm != 0 {
		V = U
		goto k
	}
	goto at
R:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bo != 0 {
		aa = W
		goto X
	}
	goto S
T:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bp != 0 {
		Z = X
		goto h
	}
	goto U
V:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bq != 0 {
		Z = Y
		goto h
	}
	goto W
Y:
	base.MemoryCopy(m, aO, aa, e)
	goto Z
H:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bt != 0 {
		af = ab
		goto N
	}
	goto I
J:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bu != 0 {
		ae = ac
		goto g
	}
	goto K
L:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bv != 0 {
		ae = ad
		goto g
	}
	goto M
O:
	base.MemoryCopy(m, aP, af, g)
	goto P
}
func Fn2507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, A, b, B, C, D, E, s, F, G, H, g, c, I, l, J int32
	var t, K, o, L, e, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, u, ab, f, ac, ad, ae, v, af, h, w, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, x, d, p, ar, y, i, as, at int32
	var au, av, q, aw, ax, j, n, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, z, aH, r float64
	_ = au
	k = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn2376(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if D == 8 {
		goto f
	}
	s = 0
g:
	F = Fn9566(m, C, s, 8389927, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	c = g - 32
	Fn2376(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = g - 24
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if L == 7 {
		goto i
	}
	aH = Fn2446(m, o, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g-28)))
	if ap <= 0 {
		r = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
f:
	s = l0 + 16
	goto g
h:
	t = 0
	Fn11878(m, t, 8598238, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	x = 0
	d = g - 28
	p = Fn25010(m, aq, r, x, x, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 15 {
		j = 0
		n = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = Fn9490(m, p<<1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = Fn25010(m, at, r, i, p, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto j
	}
	if q <= 0 {
		j = i
		n = q
		goto c
	}
	Fn9443(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i
	n = ax
c:
	*(*int32)(unsafe.Add(a, _consts[33])) = n
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ay {
		goto k
	}
	aA = Fn2370(m, j, p, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[33])) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aE {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	O = Fn2508(m, e, 8621733, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn2508(m, e, 8644957, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn2508(m, e, 8580805, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn2508(m, e, 8674545, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn2508(m, e, 8971875, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn2508(m, e, 8415228, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	u = Fn25013(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = g - 28
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		h = k
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.T0[ae].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v != 0 {
		h = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	h = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah <= 0 {
		goto q
	}
r:
	aG = Fn24989(m, h, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn23998(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = aG
s:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[33])) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am <= 0 {
		r = z
		goto d
	}
	Fn2384(m, c, 8926870)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N != 0 {
		goto o
	}
	goto n
p:
	Fn2382(m, c, w, 8622311)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = float64(0)
	goto s
q:
	Fn22895(m, h, O+1900, Q, Y, S, U, W)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
j:
	j = 0
	n = q
	goto c
k:
	Fn2384(m, c, 8926893)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn2384(m, c, 9165533)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, r, s, F, G, H, i, I, J, K, t, L, N, c, O int32
	var P, Q, u, j, k, v, g, R, w, S, l, x, y, T, U, V int32
	var W, z, X, Y, Z, n, aa, ab, ac, A, ad, ae, d, af, ag, ah int32
	var B, o, p, C, h, ai, q, aj, b, ak int32
	var al, e, am, f int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r - 33 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28:
		goto c
	case 12:
		goto f
	case 29:
		goto g
	default:
	}
	if r == 0 {
		goto h
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(B) < uint32(o+2) {
		goto i
	}
	q = o
j:
	aj = 11565
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q + 2
	b = l1
a:
	ak = m.G0
	m.G0 = ak + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if T != 1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, U, V, 13)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = am
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if X&16 == 0 {
		goto k
	}
	n = z
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if aa&1 != 0 {
		goto m
	}
	A = n
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto o
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	b = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u) < uint32(j+1) {
		goto q
	}
	l = j
	x = 45
r:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(x)
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + y
	b = l1 + y
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2522
	b = l1 + 1
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto s
	}
	i = s
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if I&1 != 0 {
		goto u
	}
	t = i
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto w
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	b = l1 + 1
	goto a
s:
	Fn3370(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		i = H
		goto t
	}
b:
	return 0
u:
	Fn3371(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = K
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto a
	}
	b = l2
	goto a
q:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = u - k + 4097
	g = Fn3535(m, k, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + v
	w = g + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = w
	x = S
	goto r
k:
	Fn3370(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Z
	goto l
m:
	Fn3371(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = ac
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto a
	}
	b = l2
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = B - p + 4098
	h = Fn3535(m, p, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + C
	q = h + (o - p)
	goto j
}
func Fn3516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, c, g, N, h, r, s, O, P, Q, t, u, v, R, S, k int32
	var l, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, w, x, d, al, n, y, am, an, z, A, B, ao, ap int32
	var aq, ar, as, at, C, au, av, e, o, D, E, f, p, q, F, G int32
	var aw, i, j, H, ax, I, ay, az, J, aA, aB, aC, aD, aE, aF, K int32
	var aG, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto j
	}
	switch g - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto d
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	switch g - 88 {
	case 0:
		goto o
	case 1:
		goto p
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto d
	case 13:
		goto q
	default:
	}
	if g == 138 {
		goto r
	}
d:
	Fn3472(m, l0, l1, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
c:
	b = 1
a:
	m.G0 = c + 16
	return b
e:
	Fn3472(m, l0, l1, 11)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	b = d
	goto a
f:
	K = n - 168
	if 28 < uint32(K) {
		goto e
	}
	if int32(1)<<(uint(K)%32)&272629761 != 0 {
		b = d
		goto a
	}
	goto e
r:
	aE = Fn3518(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	b = aE
	goto a
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aB == 0 {
		goto s
	}
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+144)) = 3
	b = 1
	goto a
j:
	if g == 89 {
		goto u
	}
	Fn3472(m, l0, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != 0 {
		goto v
	}
w:
	Fn3472(m, l0, l1, 22)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto c
x:
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if t == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t - 1
y:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v != 0 {
		goto z
	}
	k = 0
A:
	l = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		b = l
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U == 89 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2626
	b = l
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(s+r<<2-4)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if O != P {
		goto x
	}
	goto w
b:
	return 0
z:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R+v<<2-4)))
	k = S
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 2 {
		b = l
		goto a
	}
	goto C
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+88))
	C = Fn3359(m, l1, c+8, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = C
	if C != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 8
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == o {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o
	p = o
	q = D
E:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	G = F - 9
	if 23 < uint32(G) {
		i = f
		j = q
		goto h
	}
	if int32(1)<<(uint(G)%32)&8388635 == 0 {
		i = f
		j = q
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(F)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = f + 1
	j = aw
h:
	H = p + 1
	if uint32(H) < uint32(j) {
		f = i
		p = H
		q = j
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto G
	}
	J = 0
H:
	if J != av {
		goto d
	}
	goto c
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(B+A<<2-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao == ap {
		goto i
	}
	Fn3472(m, l0, l1, 22)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
o:
	aj = Fn3475(m, l0, l1, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = 3
	b = 1
	goto a
p:
	af = Fn3475(m, l0, l1, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = 3
	b = 1
	goto a
q:
	ad = Fn3510(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = ad
	goto a
n:
	Fn3472(m, l0, l1, 33)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
m:
	X = Fn3481(m, l0, l1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z == 0 {
		goto J
	}
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+144)) = 3
	b = 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto K
I:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x - 1
L:
	d = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if al&2 == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch n - 18 {
	case 0, 5, 14, 22, 37:
		b = d
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto e
	default:
	}
	y = n - 100
	if 24 < uint32(y) {
		goto f
	}
	if int32(1)<<(uint(y)%32)&16810081 == 0 {
		goto f
	}
	b = d
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto F
G:
	I = Fn3480(m, l0, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = az
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto t
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, C, D, E, F, G, H, s, aH, aI, I, J, aJ, K, L int32
	var N, O, P, Q, t, d, b, c, q, f, R, S, T, U, V, W int32
	var X, u, aK, aL, Y, Z, v, aa, aM, w, ab, ac, ad, ae, af, ag int32
	var x, aN, aO, ah, ai, r, aj, aP, aQ, e, g, y, z, ak, al, am int32
	var an, ao, ap, A, aR, aS, aq, ar, j, as, aT, B, at, au, av, aw int32
	var ax, ay, az, aA, k, l, n, aB, aC, aD, aE, aF, aG, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h-i) < uint32(l1) {
		goto d
	}
	K = l2 + 8
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l1 == 0 {
		aD = i
		aE = h
		aF = L
		aG = K
		goto e
	}
	N = i
	O = h
	P = L
	Q = K
f:
	t = l0
	d = l1 + 1
	b = N
	c = O
	q = P
g:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	switch f {
	case 0:
		goto h
	default:
	case 10:
		goto i
	case 13:
		k = b
		l = c
		n = q
		goto c
	}
	if 72 <= uint32(q) {
		goto j
	}
	e = b
	g = c
	y = q
k:
	if base.B2i32(f != 61)&base.B2i32(uint32(f) <= 127) == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	ay = e
	az = g
	aA = y + 1
m:
	k = ay + 1
	l = az
	n = aA
c:
	aB = 1
	aC = d - aB
	if aC != aB {
		t = t + 4
		d = aC
		b = k
		c = l
		q = n
		goto g
	}
	aD = k
	aE = l
	aF = n
	aG = Q
e:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	o = aD
	p = aE
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = 1
	E = h - C - 16
	F = int32(uint32(E) >> (uint(D) % 32))
	if uint32(l1) < uint32(F) {
		goto n
	}
	G = l1
o:
	H = G + E
	s = Fn9507(m, C, D, H, 17)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if s == 0 {
		o = i
		p = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	I = 16
	J = s + I
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = J + (i - aI) - I
	O = J + H
	P = aJ
	Q = l2 + 8
	goto f
n:
	G = F
	goto o
b:
	return
i:
	if uint32(c-b) < uint32(d) {
		goto p
	}
	v = b
	aa = c
q:
	aM = 2573
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aM)
	k = v + 2
	l = aa
	n = 0
	goto c
h:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	ay = b
	az = c
	aA = R
	goto m
p:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = c - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(d) < uint32(V) {
		goto r
	}
	W = d
s:
	X = W + U
	u = Fn9507(m, S, T, X, 17)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if u == 0 {
		o = b
		p = c
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	Y = 16
	Z = u + Y
	v = Z + (b - aL) - Y
	aa = Z + X
	goto q
r:
	W = V
	goto s
j:
	w = d + 2
	if uint32(c-b) < uint32(w) {
		goto t
	}
	r = b
	aj = c
u:
	aP = 10
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aP)
	aQ = 3389
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aQ)
	e = r + 3
	g = aj
	y = 0
	goto k
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ac = 1
	ad = c - ab - 16
	ae = int32(uint32(ad) >> (uint(ac) % 32))
	if uint32(w) < uint32(ae) {
		goto v
	}
	af = w
w:
	ag = af + ad
	x = Fn9507(m, ab, ac, ag, 17)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if x == 0 {
		o = b
		p = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	ah = 16
	ai = x + ah
	r = ai + (b - aO) - ah
	aj = ai + ag
	goto u
v:
	af = ae
	goto w
l:
	z = d + 1
	if uint32(g-e) < uint32(z) {
		goto x
	}
	j = e
	as = g
y:
	aT = 61
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	B = f & 15
	if uint32(B) < 10 {
		goto z
	}
	at = B + 55
A:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(at)
	au = f & 255
	av = int32(uint32(au) >> 4)
	if uint32(au) < 160 {
		goto B
	}
	aw = av + 55
C:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aw)
	ax = 3
	k = j + ax
	l = as
	n = y + ax
	goto c
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	al = 1
	am = g - ak - 16
	an = int32(uint32(am) >> (uint(al) % 32))
	if uint32(z) < uint32(an) {
		goto D
	}
	ao = z
E:
	ap = ao + am
	A = Fn9507(m, ak, al, ap, 17)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if A == 0 {
		o = e
		p = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = A
	aq = 16
	ar = A + aq
	j = e - aS + ar - aq
	as = ar + ap
	goto y
D:
	ao = an
	goto E
z:
	at = B | 48
	goto A
B:
	aw = av | 48
	goto C
}
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, F, b, e, G, f, s, H, t, I, J, K, h, i, L, N int32
	var u, O, P, j, Q, R, v, S, T, U, w, d, g, V, W, X int32
	var Y, Z, x, aa, ab, y, ac, ad, z, A, B, ae, k, af, C, ag int32
	var l, ah, ai, aj, ak, al, am, an, ao, D, E, n, o, p, q, ap int32
	var c int64
	r = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967291 {
		goto i
	}
	f = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
e:
	h = 0
	if e == 2 {
		d = h
		goto c
	}
	i = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto k
	}
	u = 3
	O = Fn9553(m, i, b+12, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		D = i
		E = u
		goto f
	}
l:
	if uint32(e) < 4 {
		d = h
		goto c
	}
	j = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto m
	}
	v = 4
	S = Fn9553(m, j, b+56, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		D = j
		E = v
		goto f
	}
n:
	if e != 5 {
		d = h
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U != 1 {
		goto o
	}
	w = 0
p:
	d = w
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if V == 0 {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g-74))))
	if Z&16 != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z <= 0 {
		goto t
	}
	A = z - 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if d == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if B&65280 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if C&65280 != 0 {
		goto v
	}
w:
	ai = Fn4365(m, b+16, g-88, base.B2i32(l2 != 0))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	Fn9530(m, o, p, 0, q, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn9529(m, 2, 5)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		o = 1
		p = r
		q = 0
		goto d
	}
a:
	return
j:
	if s == 4 {
		goto y
	}
	t = 1
	I = Fn9560(m, f, b+52, b+48, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	n = f
	o = 9
	p = t
	q = 28
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto e
f:
	n = D
	o = 9
	p = E
	q = 0
	goto d
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto n
o:
	w = l0 + 112
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
r:
	x = 0
	Fn11878(m, x, 8760074, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
t:
	Fn9538(m, 1, 9207156, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ac != 0 {
		A = -1
		goto u
	}
	Fn9543(m, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	goto w
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ak != 0 {
		goto z
	}
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if am != 0 {
		goto B
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	Fn11805(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto A
B:
	Fn11805(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, P, b, g, Q, h, R, S, s, t, T, e, u, U, V, v int32
	var w, x, y, i, W, X, z, Y, Z, j, aa, ab, A, ac, ad, B int32
	var C, D, E, F, k, l, n, o, ae, af, G, H, ag, ah, ai, aj int32
	var p, c, ak, al, am, an, I, ao, ap, aq, ar, as, J, at, K, L int32
	var q, au, r, av, aw, ax, ay, az, N int32
	var d, O, aA int64
	f = 0
	d = 0
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if uint32(g-5) <= 4294967292 {
		goto f
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	s = 1
	t = Fn9547(m, h, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	D = h
	E = s
	F = 4
h:
	k = 9
	l = D
	n = F
	o = E
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9530(m, k, o, ae, n, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	Fn9628(m, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	m.G0 = b + 96
	return
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ag == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = Fn9498(m, 1, 72)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	ao = Fn20162(m, al, e+16, am, an|1, c, 3413, I, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
f:
	Fn9529(m, 2, 4)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		k = 1
		l = 0
		n = f
		o = f
		goto d
	}
a:
	return
c:
	u = l0 - -64
	U = Fn9633(m, u, b+48, b+24, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	if g == 2 {
		goto b
	}
	i = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto m
	}
	z = 3
	Y = Fn9553(m, i, b+20, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		B = i
		C = z
		goto n
	}
o:
	if g != 4 {
		goto b
	}
	j = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == 4 {
		goto p
	}
	A = 4
	ac = Fn9553(m, j, b+16, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	B = j
	C = A
n:
	D = B
	E = C
	F = 0
	goto h
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	e = S
	goto c
l:
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto q
	}
	x = 9
r:
	if w != 0 {
		goto s
	}
	y = 12
t:
	k = x
	l = u
	n = y
	o = v
	goto d
q:
	x = v
	goto r
s:
	y = 0
	goto t
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = O
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aA
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if base.I32_wrap_i64(O) == 25639048 {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	N = 3
	goto i
u:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	goto v
w:
	J = Fn9474(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = c + 12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	base.MemoryCopy(m, J, L, int32(156))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	goto z
A:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	goto B
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, Q, R, S, T, U, V, W, X, p, q, Y, f, Z, g int32
	var r, aa, h, i, s, ab, ac, ad, ae, t, u, v, e, af, w, ag int32
	var ah, ai, aj, ak, x, y, al, j, z, k, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, A, B, ax, d, C, ay, az, D, aA, E, aB int32
	var aC, aD, l, aE, F, aF, aG, G, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, H, aQ, aR, aS, I, J, aT, n, K, L, aU, aV, aW, aX, aY int32
	var aZ, N, O, a0, P, a1, a2, a3, a4, a5, c int32
	_ = T
	o = 1
	if l2 != 2 {
		c = o
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if Q&1 == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R&2 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn19974(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = V | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if X == 0 {
		c = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if p == -1 {
		goto h
	}
	e = p
i:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	switch af {
	case 0:
		goto j
	case 1, 5:
		goto k
	default:
	case 3:
		goto l
	case 4:
		c = 0
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I == 10 {
		goto m
	}
	n = l1
	K = I
n:
	switch K&255 - 1 {
	case 0:
		goto o
	default:
	case 5:
		N = e
		goto p
	}
	aX = Fn11649(m, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = aZ
p:
	O = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a2 = Fn20097(m, a0, N+O, P+16, a1, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		c = O
		goto b
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, a4, l0, 8977132, 192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
c:
	c = 0
b:
	return c
a:
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = Y + 16
	if f == 0 {
		goto d
	}
	Z = Fn28022(m, f)
	a = m.M
	if q == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if g == 0 {
		goto d
	}
	r = Z & 1073741823
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = 2
r:
	i = g + h<<2
	s = i + 8
	ab = Fn28025(m, s, f, r)
	a = m.M
	if ab != 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	if ac != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ad
s:
	v = u - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v
	e = v
	goto i
d:
	u = 0
	goto s
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	t = ae + h
	if t < aa {
		h = t
		goto r
	}
	goto d
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 10 {
		goto t
	}
	d = l1
	C = A
u:
	switch C&255 - 1 {
	case 0:
		goto v
	default:
	case 5:
		goto g
	case 8:
		goto w
	}
	aM = Fn11649(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = 0
		goto b
	}
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aR = Fn20091(m, aO, aP+1, H+16, aQ, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return base.B2i32(aR == 0)
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 10 {
		goto x
	}
	j = l1
	z = x
y:
	k = 1
	if z == k {
		goto z
	}
	Fn11641(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = Fn20094(m, aq, ar+1, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = k
		goto b
	}
A:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, av, l0, 8977132, 130)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
j:
	w = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = Fn20096(m, ag, e+w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = w
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, aj, l0, 8977132, 104)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	j = y + 8
	z = al
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = Fn20096(m, am, e+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto A
	}
	c = k
	goto b
v:
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = Fn20096(m, aH, e+G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = G
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, aK, l0, 8977132, 154)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	az = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn11512(m, d, 8702188, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if D != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, aF, l0, 9178067, 8869413)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	d = B + 8
	C = ax
	goto u
B:
	E = Fn9257(m, D, -1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn11805(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	if E != 0 {
		goto C
	}
	l = aD
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aE&64 != 0 {
		goto E
	}
	F = 262
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	goto g
C:
	l = E
	goto D
E:
	F = 6
	goto F
o:
	L = 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = Fn20096(m, aU, e+L)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto q
	}
	c = L
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	n = J + 8
	K = aT
	goto n
}
func Fn4587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, f, u, k, Y, Z, v, aa, ab, g, c, ac, ad, h, ae, w int32
	var af, l, n, x, y, z, i, A, j, B, ag, o, ah, ai, aj, p int32
	var ak, al, C, am, an, ao, D, ap, E, F, aq, G, H, I, ar, as int32
	var J, b, at, au, K, L, av, N, aw, O, ax, P, ay, q, az, aA int32
	var aB, Q, aC, aD, aE, aF, d, aG, R, S, aH, aI, T, r, aJ, aK int32
	var s, e, aL, aM, U, aN, V, aO, aP, aQ, aR, aS, t, aT, W, aU int32
	_ = aR
	X = m.G0
	f = X - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto m
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto n
	}
	o = c
o:
	if o == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, ai+16, 0, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
q:
	W = 0
	Fn8929(m, W, 8, 8854391, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if d != 0 {
		goto r
	}
	Fn27143(m, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if 7 < uint32(r) {
		goto f
	}
	if int32(1)<<(uint(r)%32)&225 == 0 {
		goto f
	}
	if b == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+724))
	s = aK
h:
	e = Fn4572(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8929(m, 0, 2, 8576053, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto c
	}
	if U&128 != 0 {
		goto u
	}
	Fn9443(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	Fn27143(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	if b == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	T = aI
x:
	r = T
	goto g
y:
	S = 0
	Fn11878(m, S, 8479709, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	at = Fn27191(m, b, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto q
	}
	K = J + 16
	L = Fn27163(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if L != 0 {
		goto z
	}
A:
	q = Fn27164(m, b, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aA&2 == 0 {
		d = q
		goto j
	}
	if b == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q = aB
C:
	if Q == 0 {
		d = q
		goto j
	}
	Fn27143(m, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn27129(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn27164(m, b, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
j:
	if d == 0 {
		goto v
	}
	if d == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	R = aG
E:
	r = R
	goto g
k:
	H = *(*int32)(unsafe.Add(a, _consts[36]))
	I = 0
	Fn8929(m, I, 8192, 8911708, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(H-16)))
	J = G
	b = as
	goto i
l:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	if E != 0 {
		J = D
		b = E
		goto i
	}
	F = 0
	Fn11878(m, F, 8916859, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
F:
	Fn9529(m, 1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	if u != 1 {
		goto F
	}
	k = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto G
	}
	v = Fn9547(m, k, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v != 0 {
		G = v
		goto k
	}
	Fn9530(m, 9, 1, 0, 4, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
G:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	G = Z
	goto k
a:
	return
d:
	p = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 6 {
		goto H
	}
	C = Fn9547(m, p, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto l
	}
	Fn9530(m, 9, 2, 0, 4, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if h == c {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ae&1 != 0 {
		goto I
	}
	z = h
J:
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == c)
	if i == c {
		j = A
		goto e
	}
	if i != 0 {
		z = i
		goto J
	}
	j = A
e:
	B = j
K:
	if B != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[34]))
	o = ag
	goto o
I:
	w = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if w == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = af
	n = w - 1
M:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = base.B2i32(x == c)
	if x == c {
		j = y
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto M
	}
	j = y
	goto e
L:
	B = 0
	goto K
p:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
H:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	D = al
	goto l
z:
	N = L
N:
	Fn27143(m, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = Fn27163(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		N = O
		goto N
	}
	P = 0
	Fn8929(m, P, 8, 8438384, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto A
B:
	Q = 1
	goto C
D:
	R = 7
	goto E
w:
	T = 1
	goto x
s:
	s = 9328803
	goto h
t:
	s = 9303208
	goto h
u:
	Fn28045(m, e)
	a = m.M
	goto c
r:
	aQ = *(*int32)(unsafe.Add(a, _consts[37]))
	aR = Fn9574(m, l1, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(t-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(t-12))) = d
	*(*int32)(unsafe.Add(a, uint32(t-16))) = b
	goto b
}
func Fn4784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, K, c, L, N, u, O, P, e, f, Q, v, R, S, w, x int32
	var g, n, y, T, U, V, o, i, W, X, Y, Z, aa, ab, ac, ad int32
	var z, ae, A, B, p, af, q, ag, ah, ai, aj, ak, al, am, j, r int32
	var an, ao, ap, aq, ar, as, C, at, s, D, au, av, E, aw, ax, t int32
	var F, ay, az, d, h, k, b, aA, G, aB, aC, aD, aE, aF, aG, aH int32
	var H, aI, aJ, aK, aL, I, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var J int32
	_, _, _, _, _, _, _, _, _, _ = R, aa, ak, ao, aw, ay, aF, aI, aN, aS
	l = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = u - P
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+228)))
	if w&96 != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if w&8 == 0 {
		goto j
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 0
	D = Fn9269(m, at+16, 8992232, s, s, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if D != 0 {
		t = D
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	E = 0
	aw = Fn10008(m, av, E, 8991014, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
g:
	Fn9528(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
h:
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	v = 0
	R = Fn10008(m, Q, v, 8490653, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	b = Fn9490(m, d&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	G = b + 16
	aB = Fn9240(m, h, G, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != d {
		goto l
	}
	if k != 0 {
		goto m
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+180))
	if aR != h {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aV&64 != 0 {
		goto q
	}
	J = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto b
i:
	x = Fn11258(m, f+36, 8629929, 14)
	a = m.M
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		ar = *(*int32)(unsafe.Add(a, _consts[18]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = ar
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if y == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+228)))
	if T&8 != 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if U&240 != 0 {
		goto c
	}
	j = y
	r = l
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ao = Fn9253(m, j, an, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aq
	h = j
	k = r
	goto e
c:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	i = Fn9269(m, V+16, 8992232, o, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ac&240 == 0 {
		j = i
		r = l
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if ad&2 != 0 {
		goto t
	}
	z = 16
u:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+z))))
	A = ae & 61440
	if A == 8192 {
		goto v
	}
	B = 0
w:
	if A == 4096 {
		goto x
	}
	p = B
y:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	q = Fn9154(m, p, 0, af&1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		goto z
	}
	Fn9160(m, i+8, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = i
	r = q
	goto f
s:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	aa = Fn10008(m, Z, 0, 9285124, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
t:
	z = 20
	goto u
v:
	B = 8509916
	goto w
x:
	p = 8791716
	goto y
z:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = Fn10008(m, aj, 0, 9235721, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
d:
	F = 0
	ay = Fn9253(m, t, F, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = as
	h = t
	k = l
	goto e
j:
	C = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if C != 0 {
		t = C
		goto d
	}
	goto k
l:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+180))
	if aE != h {
		goto A
	}
B:
	aH = *(*int32)(unsafe.Add(a, _consts[39]))
	H = 0
	aI = Fn10008(m, aH, H, 8991014, H)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	I = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
A:
	aF = Fn9235(m, h, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
m:
	aN = Fn9161(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9162(m, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto n
o:
	aS = Fn9235(m, h, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
q:
	J = 6
	goto r
}
func Fn4843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, v, b, c, h, w, x, e, y, z, A, B, j, C, D, E int32
	var F, G, H, I, J, K, L, k, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, l, ab, ac, ad, n, ae, o, p, af, q int32
	var r, ag, ah, ai, aj, ak, al, am, an, ao, s, ap, aq, ar, as, f int32
	var t, at, au, av, u, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, i, aJ, aK, d int32
	var aL int64
	_, _, _, _, _, _, _, _, _ = C, F, N, U, ab, ap, au, aB, aJ
	g = 0
	v = m.G0
	b = v - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 <= g {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if w&128 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn4877(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = Fn9253(m, e, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9240(m, e, b+96, 30)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 30 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	if P&8 != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	if r != ag {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+110))
	if ah != ai {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+118))
	if aj != ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+114))
	if al == am {
		goto j
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + s
	ap = Fn11852(m, l2, 0, 9228320, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 128
	return d
c:
	if l3 == 1 {
		d = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = Fn9253(m, h, at, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn7364(m, b+96, h, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = Fn9253(m, h, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if ay != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD^l1 != -1 {
		goto e
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	aF = aE | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(aF)
	d = 0
	goto b
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + j
	*(*int32)(unsafe.Add(a, uint32(b))) = A + j
	C = Fn11852(m, l2, 0, 9281499, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K + k
	N = Fn11852(m, l2, 0, 9259496, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = -1
	goto b
h:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	U = Fn9253(m, e, Q+(R+(S+T))+30, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9240(m, e, b+80, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 16 {
		goto k
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ad == 75 {
		goto l
	}
	n = 0
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ae == 80 {
		goto n
	}
	o = 0
o:
	p = b + 80 + o
	aL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = aL
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+118)) = af
	goto i
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + l
	ab = Fn11852(m, l2, 0, 9259391, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = -1
	goto b
l:
	n = 4
	goto m
n:
	o = n
	goto o
j:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	f = ar + (r + as) + 30
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto c
	}
	if f == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + i
	aJ = Fn11852(m, l2, 0, 9259682, b+i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = u
	goto b
}
func Fn4901(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, a, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, b, F, G, H, I int32
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an, ap
	_, _, _, _, _, _, _, _, _, _, _ = ar, at, av, ax, az, aB, aD, aF, aH, aJ, aL
	e = Fn9955(m, 9086923, 10, 0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = 1
	g = Fn9955(m, 9086745, 10, a, a, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn9955(m, 9086766, 10, 2, 1, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9955(m, 9086793, 10, 4, 1, l1)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9955(m, 9099484, 13, 32768, 1, l1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn9955(m, 9059005, 13, 8192, 1, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9955(m, 9087348, 13, 24576, 1, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9955(m, 9069054, 13, 4096, 1, l1)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9955(m, 9087692, 14, 49152, 1, l1)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9955(m, 9053065, 15, 9, 1, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9955(m, 9108460, 17, 4, 1, l1)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9018764, 16, 0, 1, l1)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9955(m, 9133692, 17, 2, 1, l1)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = 1
	F = Fn9955(m, 9102686, 18, b, b, l1)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9045795, 18, 10, 1, l1)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9087720, 20, 8, 1, l1)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9104882, 21, 12, 1, l1)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn9955(m, 9118103, 17, 13, 1, l1)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9955(m, 9113638, 19, 7, 1, l1)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9955(m, 9127728, 18, 6, 1, l1)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9955(m, 9040117, 16, 5, 1, l1)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9955(m, 9068247, 19, 14, 1, l1)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9955(m, 9110954, 19, 15, 1, l1)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9955(m, 9098782, 23, 11, 1, l1)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9955(m, 9088024, 18, 3, 1, l1)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9955(m, 9008810, 21, -1, 1, l1)
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9955(m, 9015950, 16, 0, 1, l1)
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 1
	ah = Fn9955(m, 9015985, 18, c, c, l1)
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9955(m, 9087662, 16, 2, 1, l1)
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9955(m, 9102744, 17, 30, 1, l1)
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9955(m, 9100773, 25, 83, 1, l1)
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9955(m, 9074184, 25, 84, 1, l1)
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9955(m, 9015893, 17, 0, 1, l1)
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 1
	at = Fn9955(m, 9070378, 18, d, d, l1)
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9955(m, 9019757, 18, 2, 1, l1)
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9955(m, 9015967, 17, 3, 1, l1)
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9955(m, 9015932, 17, 4, 1, l1)
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9955(m, 9100342, 17, 5, 1, l1)
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9955(m, 9123569, 25, 6, 1, l1)
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9955(m, 9127934, 17, 7, 1, l1)
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn9955(m, 9074660, 23, 18, 1, l1)
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9955(m, 9015911, 20, 19, 1, l1)
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9955(m, 9015847, 17, 4, 1, l1)
	aM = m.ExcPending
	if aM == 0 {
		return 0
	}
a:
	return 0
}
func Fn4971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, U, c, n, o, V, p, e, q, r, s, W, X, t int32
	var u, v, w, Y, Z, aa, ab, ac, ad, ae, d, x, af, ag, ah int32
	var y, z, A, B, f, C, g, h, D, i, j, E, k, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S int64
	_ = ac
	l = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(U-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto g
	}
	if n == 0 {
		goto d
	}
	e = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	d = r
i:
	if d != 0 {
		goto j
	}
	x = b + 40
k:
	f = int64(*(*int32)(unsafe.Add(a, uint32(x))))
	C = f + 8709371129873690708
	g = 30
	h = -4658895280553007687
	D = (int64(uint64(C)>>(uint(g)%64)) ^ C) * h
	i = 27
	j = -7723592293110705685
	E = (int64(uint64(D)>>(uint(i)%64)) ^ D) * j
	k = 31
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(E)>>(uint(k)%64)) ^ E
	F = f - 2691343689449507777
	G = (int64(uint64(F)>>(uint(g)%64)) ^ F) * h
	H = (int64(uint64(G)>>(uint(i)%64)) ^ G) * j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = int64(uint64(H)>>(uint(k)%64)) ^ H
	I = f + 4354685564936845354
	J = (int64(uint64(I)>>(uint(g)%64)) ^ I) * h
	K = (int64(uint64(J)>>(uint(i)%64)) ^ J) * j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(K)>>(uint(k)%64)) ^ K
	L = f - 7046029254386353131
	N = (int64(uint64(L)>>(uint(g)%64)) ^ L) * h
	O = (int64(uint64(N)>>(uint(i)%64)) ^ N) * j
	*(*int64)(unsafe.Add(a, uint32(c))) = int64(uint64(O)>>(uint(k)%64)) ^ O
a:
	m.G0 = b + 48
	return
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 32 {
		goto l
	}
	Fn9538(m, 1, 8758527, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = ae
	goto i
d:
	Z = Fn4941(m, b, 32, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto n
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto e
	}
	if z != 0 {
		goto e
	}
	if y == 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	goto a
f:
	Fn9530(m, t, v, 0, w, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	o = 1
	Fn9529(m, 0, o)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		p = 0
		t = o
		u = p
		v = l
		w = p
		goto f
	}
b:
	return
o:
	s = 1
	W = Fn9560(m, e, b+44, b+40, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto m
	}
	t = 9
	u = e
	v = s
	w = 29
	goto f
h:
	switch q - 1 {
	case 0:
		goto d
	default:
		goto o
	case 3:
		x = e
		goto k
	}
n:
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = Fn9987(m, ab, 8934418, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
l:
	P = *(*int64)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	R = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto c
	}
	if P != 0 {
		goto c
	}
	Fn9538(m, 1, 8541896, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	goto a
}
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, ab, b, B, ac, t, ad, ae, C, D, af, E, F, ag, u, v int32
	var w, x, ah, j, ai, aj, l, n, ak, al, G, am, y, H, an, ao int32
	var I, f, J, z, A, ap, o, K, L, N, p, q, O, P, aq, ar int32
	var d, e, k, g, as, Q, at, au, R, av, aw, ax, ay, az, aA, aB int32
	var S, aC, T, U, V, h, r, aD, aE, aF, s, W, X, Y, aG, aH int32
	var aI, Z, aJ, aK, aa, aL, i int32
	c = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto k
	}
	t = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto l
	}
	C = 1
	D = Fn9547(m, t, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D != 0 {
		E = D
		goto e
	}
	u = t
	v = 4
	w = C
	x = 9
f:
	Fn9530(m, x, w, 0, v, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = b + 16
	return i
m:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if B != 2 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aj == 0 {
		goto g
	}
	d = c
	e = -1
	k = j + 24
c:
	g = Fn5361(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto p
	}
	R = 3
q:
	Fn5445(m, b, au+(int32(uint32(e^-1)>>31)+R), 9014822, 6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn5486(m, b, E, l1, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	Fn5484(m, b, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e < 0 {
		goto h
	}
	Fn5481(m, b, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	Fn5446(m, b, 9052334, 6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5481(m, b, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if S != 0 {
		goto r
	}
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	i = 0
	goto b
k:
	Fn9529(m, 2, 3)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		u = c
		v = 0
		w = c
		x = 1
		goto f
	}
a:
	return 0
e:
	F = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 7 {
		goto m
	}
	u = F
	v = 6
	w = 2
	x = 9
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	E = ae
	goto e
g:
	aa = 0
	Fn8929(m, aa, 2, 8889047, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = -1
	goto b
t:
	l = j + 24
	n = -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 1 {
		d = c
		e = n
		k = l
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch al - 6 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	G = 0
	Fn8929(m, G, 2, 8536373, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = -1
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ai != 0 {
		goto t
	}
	goto g
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = ar
	e = n
	k = l
	goto c
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if H == 0 {
		d = c
		e = n
		k = l
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+16))
	I = H
	f = ao
	J = 0
	z = c
	A = n
w:
	if an&4 != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = ap
	K = f + 24
y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L == 0 {
		p = z
		q = A
		goto i
	}
	if o == 0 {
		p = z
		q = A
		goto i
	}
	if L != 4 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N < 0 {
		goto j
	}
	p = o
	q = N
i:
	O = I - 1
	if O != 0 {
		I = O
		f = K
		J = o
		z = p
		A = q
		goto w
	}
	d = p
	e = q
	k = l
	goto c
z:
	P = 0
	Fn8929(m, P, 2, 9213642, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = -1
	goto b
x:
	o = J
	K = f + 16
	goto y
j:
	goto z
o:
	Q = 0
	Fn8929(m, Q, 2, 8838109, Q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = -1
	goto b
p:
	R = 4
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = 0
	U = T
	V = S
	h = aC
	r = T
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aD&4 != 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = aE
	W = aF
	X = r
	Y = h + 24
C:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aG == 0 {
		goto d
	}
	if s != 0 {
		goto D
	}
	Fn5481(m, b, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	Z = V - 1
	if Z != 0 {
		U = s
		V = Z
		h = Y
		r = X
		goto A
	}
	goto s
B:
	s = U
	W = r
	X = r + 1
	Y = h + 16
	goto C
D:
	Fn5484(m, b, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, V, w, W, X, Y, Z, aa, ab, ac, ad, x, n int32
	var e, f, ae, y, af, ag, ah, g, ai, z, d, aj, A, B, C, o int32
	var p, D, ak, E, al, F, q, G, r, am, j, s, H, I, t, J int32
	var u, h, i, v, an, ao, K, L, N, k, l, ap, aq, ar, O, as int32
	var at, P, au, Q, av, aw, ax, ay, az, aA, aB, aC, c, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, R, aL, aM int32
	var aN, aO int64
	_, _, _, _ = X, ab, aB, aH
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 60
	U = Fn9565(m, T, 9291202, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if W == 2 {
		goto k
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aa != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8829853
	ab = Fn9116(m, b - -64, 256, 8462247, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn6320(m, b - -64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 320
	return
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	if x == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	if n == 0 {
		goto e
	}
	e = Fn28022(m, n)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	y = f + 16
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = ag
o:
	if g == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == aj {
		goto p
	}
	j = g
q:
	s = -128
r:
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	if H != 0 {
		goto s
	}
t:
	O = s + 4
	if O != 0 {
		s = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8929(m, 0, 2, 8882648, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if at == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = au - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8829853
	X = Fn9116(m, b - -64, 256, 8776953, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn6322(m, 2, b - -64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	g = w
	goto o
m:
	base.MemoryCopy(m, y, n, e)
	goto n
u:
	Fn9538(m, 1, 9283557, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
p:
	A = 16
	B = g + A
	C = z + A
	if B == C {
		goto v
	}
	if d == 0 {
		goto g
	}
	o = B
	p = C
	D = d
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[24]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))))
	if E == F {
		goto x
	}
	r = E - F
h:
	if r == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = am
	goto q
v:
	r = 0
	goto h
g:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto h
x:
	q = 1
	G = D - q
	if G != 0 {
		o = o + q
		p = p + q
		D = G
		goto w
	}
	goto g
y:
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	if ax == 0 {
		goto z
	}
i:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	c = Fn9466(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aE)
	aN = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO
	aF = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = Fn11415(m, c, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if J == t {
		k = I
		l = t
		goto c
	}
	u = j + 17
	h = I
	i = J
B:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == 0 {
		goto C
	}
	if i == v {
		goto j
	}
	an = Fn27873(m, i)
	a = m.M
	ao = Fn27873(m, v)
	a = m.M
	if an == ao {
		goto j
	}
	k = h
	l = i
c:
	ap = Fn27873(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar == 0 {
		goto y
	}
	goto t
D:
	k = L
	l = t
	goto c
C:
	k = h
	l = i
	goto c
j:
	K = 1
	L = h + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N != 0 {
		u = u + K
		h = L
		i = N
		goto B
	}
	goto D
z:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if ay&1 == 0 {
		goto A
	}
	goto i
	goto i
}
func Fn6574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ez, k, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aq, eL, aG int32
	var aH, aI, eM, b, bp, aJ, bq, a1, eN, br, eO, bs, aK, bt, eP, eQ int32
	var bu, bv, bw, bx, eR, by, bz, a2, C, bA, a3, bB, D, bC, a4, bD int32
	var a5, bE, bF, bG, bH, bI, a6, bJ, bK, bL, bM, bN, bO, bP, bQ, a7 int32
	var a8, bR, bS, bT, aL, bU, a9, eS, bV, eT, bW, bX, bY, eU, eV, bZ int32
	var b0, b1, b2, eW, b3, b4, ba, E, b5, bb, b6, F, b7, bc, b8, bd int32
	var b9, ca, cb, cc, cd, be, ce, cf, cg, ch, ci, cj, ck, cl, bf, bg int32
	var cm, cn, eX, ar, I, eY, aM, eZ, e0, e1, co, e2 int32
	var G, e3, e4, e5, e6, e7, e8, e9, fa, J, l, fb, fc, y, bh, cp int64
	var e, cq, c, K, fd, L, g, N, n, fe, A, ff, O, P, o, fg int64
	var fh, Q, p, fi, aN, R, q, fj, fk, as, S, r, cr, cs, i, fl int64
	var fm, ct, cu, cv, cw, cx, cy, fn, fo, at, cz, cA, cB, cC, T, fp int64
	var fq, cD, cE, cF, cG, U, cH, cI, cJ, cK, fr, fs, cL, cM, cN, cO int64
	var V, W, cP, cQ, cR, cS, ft, fu, fv, cT, cU, X, cV, cW, cX, cY int64
	var cZ, c0, Y, fw, fx, fy, c1, c2, c3, c4, fz, fA, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, bi, Z, aO, fB, au int64
	var dk, fC, fD, dl, bj, fE, aP, fF, dm, dn, fG, av, do, fH, fI, dp int64
	var dq, fJ, aw, fK, dr, fL, ds, fM, aQ, fN, fO, ax, fP, fQ, fR, aR int64
	var fS, fT, aS, fU, fV, ay, fW, fX, fY, aT, fZ, f0, dt, bk, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, H, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, aa, s, gl, gm, z, bl, du, f, dv, d, ab, gn, ac int64
	var h, ad, t, gp, B, gq, ae, af, u, gr, gs, ag, v, gt, aU, ah int64
	var w, gu, gv, az, ai, x, dw, dx, j, gw, gx, dy, dz, dA, dB, dC int64
	var dD, gy, gz, aA, dE, dF, dG, dH, aj, gA, gB, dI, dJ, dK, dL, ak int64
	var dM, dN, dO, dP, gC, gD, dQ, dR, dS, dT, al, am, dU, dV, dW, dX int64
	var gE, gF, gG, dY, dZ, an, d0, d1, d2, d3, d4, d5, ao, gH, gI, gJ int64
	var d6, d7, d8, d9, gK, gL, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, bm, ap, aV, gM, aB, ep, gN, gO, eq, bn, gP int64
	var aW, gQ, er, es, gR, aC, et, gS, gT, eu, ev, gU, aD, gV, ew, gW int64
	var ex, gX, aX, gY, gZ, aE, g0, g1, g2, aY, g3, g4, aZ, g5, g6, aF int64
	var g7, g8, g9, a0, ha, hb, ey, bo, hc, hd, he, hf, hg, hh, hi, hj int64
	ez = m.G0
	k = ez - 32
	m.G0 = k
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 24
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 20
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 28
	eB = Fn9565(m, eA, 8514543, k)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == -1 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if eF != 32 {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if eI != 32 {
		goto e
	}
	aq = Fn9468(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	aG = aq + 16
	aH = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eM = m.G0
	b = eM - 192
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	e3 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fa
	bp = 0
	aJ = bp
	bq = bp
f:
	a1 = b + 128 + aJ
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	br = b - -64 + aJ
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = eN - (bq + eO)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(bs)
	aK = 1
	bt = a1 + aK
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(br+aK))))
	bu = 8
	bv = eP - (eQ + int32(uint32(bs)>>(uint(bu)%32))&aK)
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bv)
	bw = aJ + 2
	if bw != 64 {
		aJ = bw
		bq = int32(uint32(bv)>>(uint(bu)%32)) & aK
		goto f
	}
	bx = b + 128
	eR = *(*int32)(unsafe.Add(a, uint32(b+188)))
	J = base.I64_extend_i32_u(int32(uint32(eR) >> 3))
	l = -683901
	fb = int64(*(*uint16)(unsafe.Add(a, uint32(b+170))))
	by = b + 172
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(by))))
	y = 16
	bh = 2031616
	cp = J*l + (fb | fc<<(uint(y)%64)&bh)
	e = -1048576
	cq = cp - e
	c = 21
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	a2 = 5
	C = 2097151
	K = cq>>(uint(c)%64) + base.I64_extend_i32_u(int32(uint32(bz)>>(uint(a2)%32))&C)
	bA = b + 177
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(bA))))
	L = 7
	g = 2097151
	N = int64(uint64(fd)>>(uint(L)%64)) & g
	n = -997805
	a3 = b + 151
	bB = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = 24
	bC = b + 155
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(bC))))
	A = 8
	a4 = b + 156
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(a4))))
	O = 2
	bD = *(*int32)(unsafe.Add(a, uint32(b+180)))
	a5 = 4
	P = base.I64_extend_i32_u(int32(uint32(bD)>>(uint(a5)%32)) & C)
	o = 654183
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(b+176))))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(bA))))
	Q = int64(uint64(base.I64_extend_i32_u(int32(uint32(bz)>>(uint(D)%32)))|fg<<(uint(A)%64)|fh<<(uint(y)%64))>>(uint(O)%64)) & g
	p = 136657
	bE = b + 185
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(bE))))
	aN = 6
	R = int64(uint64(fi)>>(uint(aN)%64)) & g
	q = 666643
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(b+184))))
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(bE))))
	as = 1
	S = int64(uint64(base.I64_extend_i32_u(int32(uint32(bD)>>(uint(D)%32)))|fj<<(uint(A)%64)|fk<<(uint(y)%64))>>(uint(as)%64)) & g
	r = 470296
	cr = N*n + int64(uint64(base.I64_extend_i32_u(int32(uint32(bB)>>(uint(D)%32)))|fe<<(uint(A)%64)|ff<<(uint(y)%64))>>(uint(O)%64))&g + P*o + Q*p + R*q + S*r
	cs = cr - e
	i = -2097152
	bF = b + 149
	fl = int64(*(*uint16)(unsafe.Add(a, uint32(bF))))
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ct = N*r + (fl | fm<<(uint(y)%64)&bh) + P*q + Q*o
	cu = ct - e
	cv = base.I64_extend_i32_u(int32(uint32(bB)>>(uint(a2)%32))&C) + N*o + P*r + Q*n + S*q + int64(uint64(cu)>>(uint(c)%64))
	cw = cv - e
	cx = K*l + cr - cs&i + cw>>(uint(c)%64)
	cy = cx - e
	bG = b + 164
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(b+168))))
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(b+169))))
	at = 3
	bI = 6
	cz = base.I64_extend_i32_u(int32(uint32(bH)>>(uint(bI)%32))&C) + J*n + R*p + S*l
	cA = cz - e
	cB = J*p + int64(uint64(base.I64_extend_i32_u(int32(uint32(bH)>>(uint(D)%32)))|fn<<(uint(A)%64)|fo<<(uint(y)%64))>>(uint(at)%64)) + R*l + cA>>(uint(c)%64)
	cC = cB - e
	T = cp - cq&i + cC>>(uint(c)%64)
	a6 = b + 143
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	bK = b + 147
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + 148
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(bL))))
	cD = base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(bI)%32))&C) + Q*q
	cE = cD - e
	cF = N*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(D)%32)))|fp<<(uint(A)%64)|fq<<(uint(y)%64))>>(uint(at)%64)) + Q*r + int64(uint64(cE)>>(uint(c)%64))
	cG = cF - e
	U = cB - cC&i
	cH = ct - cu&17592183947264 + int64(uint64(cG)>>(uint(c)%64)) + K*n + T*p + U*l
	cI = cH - e
	cJ = cv + K*p - cw&i + T*l + cI>>(uint(c)%64)
	cK = cJ - e
	bM = b + 159
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(b+163))))
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(bG))))
	cL = base.I64_extend_i32_u(int32(uint32(bN)>>(uint(a5)%32))&C) + N*l + P*p + J*r + R*o + S*n
	cM = cL - e
	cN = P*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(bN)>>(uint(D)%32)))|fr<<(uint(A)%64)|fs<<(uint(y)%64))>>(uint(as)%64))&g + J*o + R*n + S*p + cM>>(uint(c)%64)
	cO = cN - e
	V = cz - cA&i + cO>>(uint(c)%64)
	W = cN - cO&i
	cP = cD - cE&8796090925056 + K*r + T*o + U*n + V*p + W*l
	cQ = cP - e
	cR = cF - cG&9223372036852678656 + K*o + T*n + U*p + V*l + cQ>>(uint(c)%64)
	cS = cR - e
	bO = b + 138
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = b + 142
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(a4))))
	cT = N*p + int64(uint64(fv)>>(uint(L)%64))&g + P*n + Q*l + J*q + R*r + S*o + cs>>(uint(c)%64)
	cU = cT - e
	X = cL - cM&i + cU>>(uint(c)%64)
	cV = base.I64_extend_i32_u(int32(uint32(bP)>>(uint(a5)%32))&C) + T*q + U*r + V*o + W*n + X*p
	cW = cV - e
	cX = K*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bP)>>(uint(D)%32)))|ft<<(uint(A)%64)|fu<<(uint(y)%64))>>(uint(as)%64))&g + T*r + U*o + V*n + W*p + X*l + cW>>(uint(c)%64)
	cY = cX - e
	cZ = cT - cU&i + cy>>(uint(c)%64)
	c0 = cZ - e
	Y = c0 >> (uint(c) % 64)
	a7 = b + 135
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(a7))))
	a8 = b + 130
	bR = *(*int32)(unsafe.Add(a, uint32(a8)))
	bS = b + 134
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(bS))))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c1 = V*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bR)>>(uint(D)%32)))|fx<<(uint(A)%64)|fy<<(uint(y)%64))>>(uint(O)%64))&g + W*r + X*o
	c2 = c1 - e
	c3 = U*q + int64(uint64(fw)>>(uint(L)%64))&g + V*r + W*o + X*n + c2>>(uint(c)%64)
	c4 = c3 - e
	fz = int64(*(*uint16)(unsafe.Add(a, uint32(bx))))
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(a8))))
	c5 = X*q + (fz | fA<<(uint(y)%64)&bh)
	c6 = c5 - e
	c7 = base.I64_extend_i32_u(int32(uint32(bR)>>(uint(a2)%32))&C) + W*q + X*r + c6>>(uint(c)%64)
	c8 = c7 - e
	c9 = c5 - c6&i + Y*q
	da = Y*r + c7 - c8&i + c9>>(uint(c)%64)
	db = Y*o + c1 - c2&i + c8>>(uint(c)%64) + da>>(uint(c)%64)
	dc = c3 + Y*n - c4&i + db>>(uint(c)%64)
	dd = Y*p + cV - cW&i + c4>>(uint(c)%64) + dc>>(uint(c)%64)
	de = cX + Y*l - cY&i + dd>>(uint(c)%64)
	df = cP - cQ&i + cY>>(uint(c)%64) + de>>(uint(c)%64)
	dg = cR - cS&i + df>>(uint(c)%64)
	dh = cH - cI&i + cS>>(uint(c)%64) + dg>>(uint(c)%64)
	di = cJ - cK&i + dh>>(uint(c)%64)
	dj = cx - cy&i + cK>>(uint(c)%64) + di>>(uint(c)%64)
	bi = dj>>(uint(c)%64) + (cZ - c0&i)
	Z = bi >> (uint(c) % 64)
	aO = Z*q + c9&g
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(aO)
	fB = int64(uint64(aO) >> (uint(A) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+129))) = uint8(fB)
	au = Z*r + da&g + aO>>(uint(c)%64)
	dk = 11
	fC = int64(uint64(au) >> (uint(dk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+132))) = uint8(fC)
	fD = int64(uint64(au) >> (uint(at) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(fD)
	dl = 31
	bj = 5
	fE = int64(uint64(aO)>>(uint(y)%64))&dl | au<<(uint(bj)%64)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fE)
	aP = Z*o + db&g + au>>(uint(c)%64)
	fF = int64(uint64(aP) >> (uint(aN) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(fF)
	dm = 1572864
	dn = 19
	fG = aP<<(uint(O)%64) | int64(uint64(au&dm)>>(uint(dn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+133))) = uint8(fG)
	av = Z*n + dc&g + aP>>(uint(c)%64)
	do = 9
	fH = int64(uint64(av) >> (uint(do) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+137))) = uint8(fH)
	fI = int64(uint64(av) >> (uint(as) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+136))) = uint8(fI)
	dp = 2080768
	dq = 14
	fJ = av<<(uint(L)%64) | int64(uint64(aP&dp)>>(uint(dq)%64))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(fJ)
	aw = Z*p + dd&g + av>>(uint(c)%64)
	fK = int64(uint64(aw) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(fK)
	dr = 4
	fL = int64(uint64(aw) >> (uint(dr) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+139))) = uint8(fL)
	ds = 17
	fM = aw<<(uint(dr)%64) | int64(uint64(av&1966080)>>(uint(ds)%64))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fM)
	aQ = Z*l + de&g + aw>>(uint(c)%64)
	fN = int64(uint64(aQ) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(fN)
	fO = aQ<<(uint(as)%64) | int64(uint64(aw&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+141))) = uint8(fO)
	ax = df&g + aQ>>(uint(c)%64)
	fP = int64(uint64(ax) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(fP)
	fQ = int64(uint64(ax) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(fQ)
	fR = ax<<(uint(aN)%64) | int64(uint64(aQ&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(fR)
	aR = dg&g + ax>>(uint(c)%64)
	fS = int64(uint64(aR) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(fS)
	fT = int64(uint64(aR) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(fT)
	aS = dh&g + aR>>(uint(c)%64)
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(aS)
	fU = aR<<(uint(at)%64) | int64(uint64(ax&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+146))) = uint8(fU)
	fV = int64(uint64(aS) >> (uint(A) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+150))) = uint8(fV)
	ay = di&g + aS>>(uint(c)%64)
	fW = int64(uint64(ay) >> (uint(dk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+153))) = uint8(fW)
	fX = int64(uint64(ay) >> (uint(at) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+152))) = uint8(fX)
	fY = int64(uint64(aS)>>(uint(y)%64))&dl | ay<<(uint(bj)%64)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fY)
	aT = dj&g + ay>>(uint(c)%64)
	fZ = int64(uint64(aT) >> (uint(aN) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fZ)
	f0 = aT<<(uint(O)%64) | int64(uint64(ay&dm)>>(uint(dn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+154))) = uint8(f0)
	dt = aT >> (uint(c) % 64)
	bk = dt + bi&g
	f1 = int64(uint64(bk) >> (uint(ds) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(f1)
	f2 = int64(uint64(bk) >> (uint(do) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+158))) = uint8(f2)
	f3 = bk<<(uint(L)%64) | int64(uint64(aT&dp)>>(uint(dq)%64))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(f3)
	f4 = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(dt)+base.I32_wrap_i64(bi)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+157))) = uint8(f4)
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = f8
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	f9 = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	bT = 0
	aL = bT
	bU = bT
g:
	a9 = b - -64 + aL
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bV = b + aL
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = bU + eS + eT
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bW)
	bX = 1
	bY = a9 + bX
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bV+bX))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = 8
	b0 = eU + (eV + int32(uint32(bW)>>(uint(bZ)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(b0)
	b1 = aL + 2
	if 32 != b1 {
		aL = b1
		bU = int32(uint32(b0) >> (uint(bZ) % 32))
		goto g
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gk
	b2 = b + 128
	eW = *(*int32)(unsafe.Add(a, uint32(b+188)))
	aa = base.I64_extend_i32_u(int32(uint32(eW) >> 3))
	s = -683901
	gl = int64(*(*uint16)(unsafe.Add(a, uint32(b+170))))
	b3 = b + 172
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(b3))))
	z = 16
	bl = 2031616
	du = aa*s + (gl | gm<<(uint(z)%64)&bl)
	f = -1048576
	dv = du - f
	d = 21
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ba = 5
	E = 2097151
	ab = dv>>(uint(d)%64) + base.I64_extend_i32_u(int32(uint32(b4)>>(uint(ba)%32))&E)
	b5 = b + 177
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	ac = 7
	h = 2097151
	ad = int64(uint64(gn)>>(uint(ac)%64)) & h
	t = -997805
	bb = b + 151
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	F = 24
	b7 = b + 155
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(b7))))
	B = 8
	bc = b + 156
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ae = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(b+180)))
	bd = 4
	af = base.I64_extend_i32_u(int32(uint32(b8)>>(uint(bd)%32)) & E)
	u = 654183
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(b+176))))
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ag = int64(uint64(base.I64_extend_i32_u(int32(uint32(b4)>>(uint(F)%32)))|gr<<(uint(B)%64)|gs<<(uint(z)%64))>>(uint(ae)%64)) & h
	v = 136657
	b9 = b + 185
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	aU = 6
	ah = int64(uint64(gt)>>(uint(aU)%64)) & h
	w = 666643
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(b+184))))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(b9))))
	az = 1
	ai = int64(uint64(base.I64_extend_i32_u(int32(uint32(b8)>>(uint(F)%32)))|gu<<(uint(B)%64)|gv<<(uint(z)%64))>>(uint(az)%64)) & h
	x = 470296
	dw = ad*t + int64(uint64(base.I64_extend_i32_u(int32(uint32(b6)>>(uint(F)%32)))|gp<<(uint(B)%64)|gq<<(uint(z)%64))>>(uint(ae)%64))&h + af*u + ag*v + ah*w + ai*x
	dx = dw - f
	j = -2097152
	ca = b + 149
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(ca))))
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dy = ad*x + (gw | gx<<(uint(z)%64)&bl) + af*w + ag*u
	dz = dy - f
	dA = base.I64_extend_i32_u(int32(uint32(b6)>>(uint(ba)%32))&E) + ad*u + af*x + ag*t + ai*w + int64(uint64(dz)>>(uint(d)%64))
	dB = dA - f
	dC = ab*s + dw - dx&j + dB>>(uint(d)%64)
	dD = dC - f
	cb = b + 164
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(b+168))))
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(b+169))))
	aA = 3
	cd = 6
	dE = base.I64_extend_i32_u(int32(uint32(cc)>>(uint(cd)%32))&E) + aa*t + ah*v + ai*s
	dF = dE - f
	dG = aa*v + int64(uint64(base.I64_extend_i32_u(int32(uint32(cc)>>(uint(F)%32)))|gy<<(uint(B)%64)|gz<<(uint(z)%64))>>(uint(aA)%64)) + ah*s + dF>>(uint(d)%64)
	dH = dG - f
	aj = du - dv&j + dH>>(uint(d)%64)
	be = b + 143
	ce = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = b + 147
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = b + 148
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(cg))))
	dI = base.I64_extend_i32_u(int32(uint32(ce)>>(uint(cd)%32))&E) + ag*w
	dJ = dI - f
	dK = ad*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(ce)>>(uint(F)%32)))|gA<<(uint(B)%64)|gB<<(uint(z)%64))>>(uint(aA)%64)) + ag*x + int64(uint64(dJ)>>(uint(d)%64))
	dL = dK - f
	ak = dG - dH&j
	dM = dy - dz&17592183947264 + int64(uint64(dL)>>(uint(d)%64)) + ab*t + aj*v + ak*s
	dN = dM - f
	dO = dA + ab*v - dB&j + aj*s + dN>>(uint(d)%64)
	dP = dO - f
	ch = b + 159
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(b+163))))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dQ = base.I64_extend_i32_u(int32(uint32(ci)>>(uint(bd)%32))&E) + ad*s + af*v + aa*x + ah*u + ai*t
	dR = dQ - f
	dS = af*s + int64(uint64(base.I64_extend_i32_u(int32(uint32(ci)>>(uint(F)%32)))|gC<<(uint(B)%64)|gD<<(uint(z)%64))>>(uint(az)%64))&h + aa*u + ah*t + ai*v + dR>>(uint(d)%64)
	dT = dS - f
	al = dE - dF&j + dT>>(uint(d)%64)
	am = dS - dT&j
	dU = dI - dJ&8796090925056 + ab*x + aj*u + ak*t + al*v + am*s
	dV = dU - f
	dW = dK - dL&9223372036852678656 + ab*u + aj*t + ak*v + al*s + dV>>(uint(d)%64)
	dX = dW - f
	cj = b + 138
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = b + 142
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(cl))))
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(be))))
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(bc))))
	dY = ad*v + int64(uint64(gG)>>(uint(ac)%64))&h + af*t + ag*s + aa*w + ah*x + ai*u + dx>>(uint(d)%64)
	dZ = dY - f
	an = dQ - dR&j + dZ>>(uint(d)%64)
	d0 = base.I64_extend_i32_u(int32(uint32(ck)>>(uint(bd)%32))&E) + aj*w + ak*x + al*u + am*t + an*v
	d1 = d0 - f
	d2 = ab*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(ck)>>(uint(F)%32)))|gE<<(uint(B)%64)|gF<<(uint(z)%64))>>(uint(az)%64))&h + aj*x + ak*u + al*t + am*v + an*s + d1>>(uint(d)%64)
	d3 = d2 - f
	d4 = dY - dZ&j + dD>>(uint(d)%64)
	d5 = d4 - f
	ao = d5 >> (uint(d) % 64)
	bf = b + 135
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(bf))))
	bg = b + 130
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	cn = b + 134
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(bf))))
	d6 = al*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(cm)>>(uint(F)%32)))|gI<<(uint(B)%64)|gJ<<(uint(z)%64))>>(uint(ae)%64))&h + am*x + an*u
	d7 = d6 - f
	d8 = ak*w + int64(uint64(gH)>>(uint(ac)%64))&h + al*x + am*u + an*t + d7>>(uint(d)%64)
	d9 = d8 - f
	gK = int64(*(*uint16)(unsafe.Add(a, uint32(b2))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ea = an*w + (gK | gL<<(uint(z)%64)&bl)
	eb = ea - f
	ec = base.I64_extend_i32_u(int32(uint32(cm)>>(uint(ba)%32))&E) + am*w + an*x + eb>>(uint(d)%64)
	ed = ec - f
	ee = ea - eb&j + ao*w
	ef = ao*x + ec - ed&j + ee>>(uint(d)%64)
	eg = ao*u + d6 - d7&j + ed>>(uint(d)%64) + ef>>(uint(d)%64)
	eh = d8 + ao*t - d9&j + eg>>(uint(d)%64)
	ei = ao*v + d0 - d1&j + d9>>(uint(d)%64) + eh>>(uint(d)%64)
	ej = d2 + ao*s - d3&j + ei>>(uint(d)%64)
	ek = dU - dV&j + d3>>(uint(d)%64) + ej>>(uint(d)%64)
	el = dW - dX&j + ek>>(uint(d)%64)
	em = dM - dN&j + dX>>(uint(d)%64) + el>>(uint(d)%64)
	en = dO - dP&j + em>>(uint(d)%64)
	eo = dC - dD&j + dP>>(uint(d)%64) + en>>(uint(d)%64)
	bm = eo>>(uint(d)%64) + (d4 - d5&j)
	ap = bm >> (uint(d) % 64)
	aV = ap*w + ee&h
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(aV)
	gM = int64(uint64(aV) >> (uint(B) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+129))) = uint8(gM)
	aB = ap*x + ef&h + aV>>(uint(d)%64)
	ep = 11
	gN = int64(uint64(aB) >> (uint(ep) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+132))) = uint8(gN)
	gO = int64(uint64(aB) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(gO)
	eq = 31
	bn = 5
	gP = int64(uint64(aV)>>(uint(z)%64))&eq | aB<<(uint(bn)%64)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gP)
	aW = ap*u + eg&h + aB>>(uint(d)%64)
	gQ = int64(uint64(aW) >> (uint(aU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(gQ)
	er = 1572864
	es = 19
	gR = aW<<(uint(ae)%64) | int64(uint64(aB&er)>>(uint(es)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+133))) = uint8(gR)
	aC = ap*t + eh&h + aW>>(uint(d)%64)
	et = 9
	gS = int64(uint64(aC) >> (uint(et) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+137))) = uint8(gS)
	gT = int64(uint64(aC) >> (uint(az) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+136))) = uint8(gT)
	eu = 2080768
	ev = 14
	gU = aC<<(uint(ac)%64) | int64(uint64(aW&eu)>>(uint(ev)%64))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(gU)
	aD = ap*v + ei&h + aC>>(uint(d)%64)
	gV = int64(uint64(aD) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(gV)
	ew = 4
	gW = int64(uint64(aD) >> (uint(ew) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+139))) = uint8(gW)
	ex = 17
	gX = aD<<(uint(ew)%64) | int64(uint64(aC&1966080)>>(uint(ex)%64))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(gX)
	aX = ap*s + ej&h + aD>>(uint(d)%64)
	gY = int64(uint64(aX) >> (uint(ac) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(gY)
	gZ = aX<<(uint(az)%64) | int64(uint64(aD&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+141))) = uint8(gZ)
	aE = ek&h + aX>>(uint(d)%64)
	g0 = int64(uint64(aE) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(g0)
	g1 = int64(uint64(aE) >> (uint(ae) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(g1)
	g2 = aE<<(uint(aU)%64) | int64(uint64(aX&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(g2)
	aY = el&h + aE>>(uint(d)%64)
	g3 = int64(uint64(aY) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(g3)
	g4 = int64(uint64(aY) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(g4)
	aZ = em&h + aY>>(uint(d)%64)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(aZ)
	g5 = aY<<(uint(aA)%64) | int64(uint64(aE&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+146))) = uint8(g5)
	g6 = int64(uint64(aZ) >> (uint(B) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+150))) = uint8(g6)
	aF = en&h + aZ>>(uint(d)%64)
	g7 = int64(uint64(aF) >> (uint(ep) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+153))) = uint8(g7)
	g8 = int64(uint64(aF) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+152))) = uint8(g8)
	g9 = int64(uint64(aZ)>>(uint(z)%64))&eq | aF<<(uint(bn)%64)
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(g9)
	a0 = eo&h + aF>>(uint(d)%64)
	ha = int64(uint64(a0) >> (uint(aU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ha)
	hb = a0<<(uint(ae)%64) | int64(uint64(aF&er)>>(uint(es)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+154))) = uint8(hb)
	ey = a0 >> (uint(d) % 64)
	bo = ey + bm&h
	hc = int64(uint64(bo) >> (uint(ex) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hc)
	hd = int64(uint64(bo) >> (uint(et) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+158))) = uint8(hd)
	he = bo<<(uint(ac)%64) | int64(uint64(a0&eu)>>(uint(ev)%64))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(he)
	hf = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ey)+base.I32_wrap_i64(bm)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+157))) = uint8(hf)
	hg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hj
	eX = m.G0
	ar = eX - 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b + 128
	I = 0
h:
	eY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(eY+I))) = uint8(aM)
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(eZ+I+1))) = uint8(aM)
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(e0+I+2))) = uint8(aM)
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(e1+I+3))) = uint8(aM)
	co = I + 4
	if 64 != co {
		I = co
		goto h
	}
	m.G0 = b + 192
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+48)) = uint8(e2)
b:
	m.G0 = k + 32
	return
a:
	return
c:
	eD = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
d:
	eG = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9541(m, eG, 1, 8749546, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto b
e:
	eJ = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9541(m, eJ, 2, 8749546, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bO, c, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0, ax int32
	var ay, b1, b2, b, Z, aa, b3, d, b4, ab, y, az, ac, aA, aB, z int32
	var b5, aC, aD, b6, b7, b8, b9, ca, q, g, cb, A, cc, cd, ce, aE int32
	var cf, r, h, cg, B, ch, ci, cj, aF, aG, ck, aH, cl, cm, cn, ad int32
	var aI, co, aJ, ae, C, cp, aK, af, D, aL, aM, cq, ag, aN, aO, aP int32
	var E, cr, aQ, aR, ah, aS, cs, aT, ai, F, ct, aU, aj, G, aV, aW int32
	var cu, ak, aX, aY, aZ, H, cv, a0, a1, al, a2, cw, a3, am, I, cx int32
	var a4, an, J, a5, a6, cy, ao, a7, a8, a9, K, cz, ba, bb, ap, bc int32
	var cA, bd, aq, L, cB, be, ar, N, bf, bg, cC, as, bh, bi, bj, O int32
	var cD, bk, bl, at, bm, cE, bn, au, P, cF, bo, av, Q, bp, bq, cG int32
	var aw, br, bs, bt, R, cH, bu, bv, i, cI, e, cJ, bw, bx, by, bz int32
	var bA, cK, S, bB, cL, cM, bC, cN, cO, bD, bE, cP, cQ, cR, s, j int32
	var cS, T, cT, cU, cV, bF, cW, t, k, cX, U, cY, cZ, c0, bG, bH int32
	var bI, c1, u, l, c2, V, c3, c4, c5, bJ, bK, c6, v, n, c7, W int32
	var c8, c9, da, bL, db, w, o, dc, X, dd, de, df, bM, dg, x, p int32
	var dh, Y, di, dj, dk, bN, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	_, _, _, _ = b6, b7, b8, dn
	bO = m.G0
	c = bO - 32
	m.G0 = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	bQ = Fn9565(m, bP, 8514543, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == -1 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bU != 1120 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bX != 32 {
		goto e
	}
	f = Fn9468(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ax = f + 16
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b2 = m.G0
	b = b2 - 4000
	m.G0 = b
	Z = 0
	aa = base.I32_wrap_i64(int64(32))
	b3 = m.G0
	d = b3 - 240
	m.G0 = d
	Fn2148(m, d)
	a = m.M
	b4 = 7936
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = Z
	if aa != 0 {
		goto f
	}
g:
	b6 = Fn27537(m, d, b+3744, 96)
	a = m.M
	m.G0 = d + 240
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	b7 = Fn27444(m, b+2496, b+96, b+3680)
	a = m.M
	b8 = Fn27510(m, b - -64, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = m.G0
	q = ca - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 3744
	g = 0
h:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+g))) = uint8(A)
	cc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cc+g+1))) = uint8(A)
	cd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cd+g+2))) = uint8(A)
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(ce+g+3))) = uint8(A)
	aE = g + 4
	if 96 != aE {
		g = aE
		goto h
	}
	cf = m.G0
	r = cf - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 3680
	h = 0
i:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+h))) = uint8(B)
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(ch+h+1))) = uint8(B)
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(ci+h+2))) = uint8(B)
	cj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cj+h+3))) = uint8(B)
	aF = h + 4
	if 64 != aF {
		h = aF
		goto i
	}
	aG = -1
	ck = Fn27452(m, b+3680, ay, b+96)
	a = m.M
	if ck == 0 {
		goto j
	}
	bK = aG
k:
	c6 = m.G0
	v = c6 - 16
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 96
	n = 0
l:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+n))) = uint8(W)
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(c8+n+1))) = uint8(W)
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(c9+n+2))) = uint8(W)
	da = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(da+n+3))) = uint8(W)
	bL = n + 4
	if 2400 != bL {
		n = bL
		goto l
	}
	db = m.G0
	w = db - 16
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b + 32
	o = 0
m:
	dc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(dc+o))) = uint8(X)
	dd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(dd+o+1))) = uint8(X)
	de = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(de+o+2))) = uint8(X)
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(df+o+3))) = uint8(X)
	bM = o + 4
	if 32 != bM {
		o = bM
		goto m
	}
	m.G0 = b + 4000
	if bK != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(dp)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	bS = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
d:
	bV = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9541(m, bV, 1, 8748800, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
e:
	bY = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9541(m, bY, 2, 8748418, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
f:
	ab = Z
	y = Z
o:
	if ab == 136 {
		goto p
	}
	ac = ab
q:
	aA = 136 - ac
	aB = aa - y
	if uint32(aA) < uint32(aB) {
		goto r
	}
	z = aB
s:
	Fn27436(m, d, b1+y, ac, z)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	aC = b5 + z
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aC
	aD = z + y
	if uint32(aD) < uint32(aa) {
		ab = aC
		y = aD
		goto o
	}
	goto g
p:
	Fn27435(m, d)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = az
	ac = az
	goto q
r:
	z = aA
	goto s
j:
	aH = ay + 1088
	cl = Fn27509(m, b, b+32, aH)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto t
	}
	Fn2148(m, b+3744)
	a = m.M
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3980))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b+3976))) = 32
	*(*int64)(unsafe.Add(a, uint32(b+3968))) = 584115552256
	ad = b + 3744
	aI = b + 3980
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if co != 0 {
		goto u
	}
v:
	ae = base.I32_wrap_i64(int64(32))
	if ae != 0 {
		goto w
	}
x:
	ah = b + 3744
	aS = b + 3980
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cs != 0 {
		goto y
	}
z:
	ai = base.I32_wrap_i64(int64(32))
	if ai != 0 {
		goto A
	}
B:
	al = b + 3744
	a2 = b + 3980
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cw != 0 {
		goto C
	}
D:
	am = base.I32_wrap_i64(int64(32))
	if am != 0 {
		goto E
	}
F:
	ap = b + 3744
	bc = b + 3980
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cA != 0 {
		goto G
	}
H:
	aq = base.I32_wrap_i64(int64(32))
	if aq != 0 {
		goto I
	}
J:
	at = b + 3744
	bm = b + 3980
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cE != 0 {
		goto K
	}
L:
	au = base.I32_wrap_i64(int64(6))
	if au != 0 {
		goto M
	}
N:
	i = b + 3744
	cI = m.G0
	e = cI - 16
	m.G0 = e
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+3980))))
	if cJ != 0 {
		goto O
	}
	bw = b + 3968
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = b + 3972
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bx == bz {
		goto P
	}
	S = bx
	bB = bz
Q:
	if bB-1 == S {
		goto R
	}
	cM = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cM)
	bC = 1
	Fn27436(m, i, e+15, S, bC)
	a = m.M
	cN = 128
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(b+3972)))
	bD = cO - bC
S:
	Fn27436(m, i, e+15, bD, 1)
	a = m.M
	Fn27435(m, i)
	a = m.M
T:
	bE = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b+3976)))
	Fn27437(m, i, ax, bE, cP)
	a = m.M
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b+3980))) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bE
	m.G0 = e + 16
	cR = m.G0
	s = cR - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 3744
	j = 0
U:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+j))) = uint8(T)
	cT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cT+j+1))) = uint8(T)
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cU+j+2))) = uint8(T)
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cV+j+3))) = uint8(T)
	bF = j + 4
	if 256 != bF {
		j = bF
		goto U
	}
	cW = m.G0
	t = cW - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 3680
	k = 0
V:
	cX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(cX+k))) = uint8(U)
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cY+k+1))) = uint8(U)
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cZ+k+2))) = uint8(U)
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(c0+k+3))) = uint8(U)
	bG = k + 4
	if 32 != bG {
		k = bG
		goto V
	}
	bH = 0
	bI = b
W:
	c1 = m.G0
	u = c1 - 16
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bI
	l = 0
X:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c2+l))) = uint8(V)
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c3+l+1))) = uint8(V)
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c4+l+2))) = uint8(V)
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c5+l+3))) = uint8(V)
	bJ = l + 4
	if 32 != bJ {
		l = bJ
		goto X
	}
	bK = bH
	goto k
t:
	bH = aG
	bI = b + 3680
	goto W
u:
	Fn27435(m, ad)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	goto v
w:
	C = b + 3968
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = b + 3972
	af = cp
	D = 0
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == af {
		goto Z
	}
	ag = af
	aN = aL
aa:
	aO = aN - ag
	aP = ae - D
	if uint32(aO) < uint32(aP) {
		goto ab
	}
	E = aP
ac:
	Fn27436(m, ad, b+3680+D, ag, E)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = cr + E
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	aR = E + D
	if uint32(aR) < uint32(ae) {
		af = aQ
		D = aR
		goto Y
	}
	goto x
Z:
	Fn27435(m, ad)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	ag = aM
	aN = cq
	goto aa
ab:
	E = aO
	goto ac
y:
	Fn27435(m, ah)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	goto z
A:
	F = b + 3968
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = b + 3972
	aj = ct
	G = 0
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == aj {
		goto ae
	}
	ak = aj
	aX = aV
af:
	aY = aX - ak
	aZ = ai - G
	if uint32(aY) < uint32(aZ) {
		goto ag
	}
	H = aZ
ah:
	Fn27436(m, ah, b+G, ak, H)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = cv + H
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	a1 = H + G
	if uint32(a1) < uint32(ai) {
		aj = a0
		G = a1
		goto ad
	}
	goto B
ae:
	Fn27435(m, ah)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	ak = aW
	aX = cu
	goto af
ag:
	H = aY
	goto ah
C:
	Fn27435(m, al)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = a3
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	goto D
E:
	I = b + 3968
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = b + 3972
	an = cx
	J = 0
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == an {
		goto aj
	}
	ao = an
	a7 = a5
ak:
	a8 = a7 - ao
	a9 = am - J
	if uint32(a8) < uint32(a9) {
		goto al
	}
	K = a9
am:
	Fn27436(m, al, aH+J, ao, K)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = cz + K
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	bb = K + J
	if uint32(bb) < uint32(am) {
		an = ba
		J = bb
		goto ai
	}
	goto F
aj:
	Fn27435(m, al)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	ao = a6
	a7 = cy
	goto ak
al:
	K = a8
	goto am
G:
	Fn27435(m, ap)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bd
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bd)
	goto H
I:
	L = b + 3968
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	be = b + 3972
	ar = cB
	N = 0
an:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == ar {
		goto ao
	}
	as = ar
	bh = bf
ap:
	bi = bh - as
	bj = aq - N
	if uint32(bi) < uint32(bj) {
		goto aq
	}
	O = bj
ar:
	Fn27436(m, ap, b - -64 + N, as, O)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = cD + O
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	bl = O + N
	if uint32(bl) < uint32(aq) {
		ar = bk
		N = bl
		goto an
	}
	goto J
ao:
	Fn27435(m, ap)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	as = bg
	bh = cC
	goto ap
aq:
	O = bi
	goto ar
K:
	Fn27435(m, at)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bn
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
	goto L
M:
	P = b + 3968
	cF = *(*int32)(unsafe.Add(a, uint32(P)))
	bo = b + 3972
	av = cF
	Q = 0
as:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == av {
		goto at
	}
	aw = av
	br = bp
au:
	bs = br - aw
	bt = au - Q
	if uint32(bs) < uint32(bt) {
		goto av
	}
	R = bt
aw:
	Fn27436(m, at, 24424864+Q, aw, R)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = cH + R
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	bv = R + Q
	if uint32(bv) < uint32(au) {
		av = bu
		Q = bv
		goto as
	}
	goto N
at:
	Fn27435(m, at)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	cG = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = bq
	br = cG
	goto au
av:
	R = bs
	goto aw
O:
	Fn27435(m, i)
	a = m.M
	goto T
P:
	Fn27435(m, i)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = bA
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	S = bA
	bB = cK
	goto Q
R:
	cL = 134
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cL)
	bD = S
	goto S
n:
	dg = m.G0
	x = dg - 16
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ax
	p = 0
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(dh+p))) = uint8(Y)
	di = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(di+p+1))) = uint8(Y)
	dj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(dj+p+2))) = uint8(Y)
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(dk+p+3))) = uint8(Y)
	bN = p + 4
	if 32 != bN {
		p = bN
		goto ax
	}
	Fn9443(m, f)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, _consts[57]))
	dn = Fn9987(m, dm, 8591181, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, aQ, b, aR, A, aS, K, l, B, aT, L, aU, aV, N, n, O int32
	var aW, h, i, P, aX, C, Q, R, aY, S, aZ, T, U, V, o, W int32
	var p, X, Y, Z, aa, ab, ac, c, d, ad, ae, af, ag, ah, ai, aj int32
	var ak, a0, a1, al, am, j, a2, an, a3, D, E, ao, ap, aq, q, ar int32
	var r, as, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, at, au, av, aw int32
	var e, ax, k, ay, be, s, bf, az, aA, bg, t, aB, bh, aC, aD, bi int32
	var u, bj, aE, aF, bk, v, bl, aG, aH, bm, f, aI, bn, bo, F, G int32
	var bp, aJ, H, aK, w, x, bq, aL, br, bs, aM, I, aN, J, y, bt int32
	var z, bu, aO int32
	var g, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	_ = bn
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (aP-int32(uint32(aQ^-1)>>30)&1)<<4+104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	A = b + 56
	Fn11602(m, A, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == K {
		goto c
	}
	B = b + 88
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aT&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, _consts[58]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+L)))
	N = aV
k:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = n + l<<4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aW != 1 {
		goto l
	}
	V = l & 3
	if V != 0 {
		goto m
	}
	ab = B
	ac = n
n:
	if uint32((l-1)&268435455) < 3 {
		goto c
	}
	c = ab
	d = ac
o:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	ad = 24
	bz = *(*int64)(unsafe.Add(a, uint32(d+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bz
	ae = 16
	bA = *(*int64)(unsafe.Add(a, uint32(d+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bA
	af = 40
	bB = *(*int64)(unsafe.Add(a, uint32(d+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bB
	ag = 32
	bC = *(*int64)(unsafe.Add(a, uint32(d+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bC
	ah = 48
	bD = *(*int64)(unsafe.Add(a, uint32(d+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bD
	ai = 56
	bE = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bE
	aj = -64
	ak = d - aj
	if ak != O {
		c = c - aj
		d = ak
		goto o
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	if l1 != 0 {
		goto p
	}
	bc = Fn11261(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
b:
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	if l0 == at {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	if l0 == au {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[61]))
	if l0 == av {
		goto d
	}
	aw = l0
q:
	e = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if e == 0 {
		goto e
	}
	if e == at {
		goto e
	}
	if e == au {
		goto e
	}
	if e != av {
		aw = e
		goto q
	}
e:
	ax = 0
	k = l0 + 44
	ay = Fn11258(m, k, 8485665, 9)
	a = m.M
	if ay != 0 {
		goto r
	}
	s = ax
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bf != e {
		goto t
	}
	az = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = Fn11258(m, k, 8479929, 9)
	a = m.M
	if aA != 0 {
		goto v
	}
	t = ax
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	aB = 0
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh != e {
		goto x
	}
	aC = aB
y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = Fn11258(m, k, 8499765, 12)
	a = m.M
	if aD != 0 {
		goto z
	}
	u = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj != e {
		goto B
	}
	aE = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = Fn11258(m, k, 8480166, 11)
	a = m.M
	if aF != 0 {
		goto D
	}
	v = aB
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bl != e {
		goto F
	}
	aG = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = 0
	bm = *(*int32)(unsafe.Add(a, _consts[45]))
	f = *(*int32)(unsafe.Add(a, uint32(bm)+304))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == aH {
		goto H
	}
	F = aI
I:
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(G+(bp|F)<<2)))
	if aJ == -1 {
		goto J
	}
	H = aJ + G
	aK = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aK == f {
		J = H
		goto i
	}
	w = H
	x = aK
K:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bq != F {
		goto f
	}
	if x == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL != br {
		goto f
	}
	bs = Fn28009(m, x+16, f+16, aL)
	a = m.M
	if bs == 0 {
		J = w
		goto i
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aM == -1 {
		goto L
	}
	I = aM + G
	aN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aN != f {
		w = I
		x = aN
		goto K
	}
	J = I
i:
	y = J
j:
	if y != 0 {
		goto M
	}
	z = aH
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bu = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bu != e {
		goto O
	}
	aO = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	return A
a:
	return 0
h:
	N = l0 + 32
	goto k
l:
	h = B
	i = n
Q:
	P = 4
	aX = *(*int32)(unsafe.Add(a, uint32(i+P)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(h+P))) = aX
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if R&65280 != 0 {
		goto R
	}
S:
	S = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(i+S)))
	*(*int32)(unsafe.Add(a, uint32(h+S))) = aZ
	T = 16
	U = i + T
	if U != O {
		h = h + T
		i = U
		goto Q
	}
	goto c
R:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	goto S
m:
	o = B
	W = V
	p = n
T:
	bv = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bw
	X = 16
	Y = o + X
	Z = p + X
	aa = W - 1
	if aa != 0 {
		o = Y
		W = aa
		p = Z
		goto T
	}
	ab = Y
	ac = Z
	goto n
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	al = *(*int32)(unsafe.Add(a, uint32(l1-32)))
	am = al & 16842751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = am | 33554432
		bb = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bb + 1
		goto b
	}
	if al&16777216 != 0 {
		goto U
	}
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	if j != l0 {
		goto V
	}
W:
	a4 = Fn6640(m, l1-56)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = Fn11286(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba | 33554432
	goto b
V:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a2&1 != 0 {
		goto Y
	}
	aq = l0
Z:
	q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(q == j)
	if q == j {
		r = ar
		goto g
	}
	if q != 0 {
		aq = q
		goto Z
	}
	r = ar
g:
	as = r
aa:
	if as == 0 {
		goto X
	}
	goto W
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if an == 0 {
		goto ab
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	D = a3
	E = an - 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(ao == j)
	if ao == j {
		r = ap
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto ac
	}
	r = ap
	goto g
ab:
	as = 0
	goto aa
r:
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = be
	goto s
t:
	az = s
	goto u
v:
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bg
	goto w
x:
	aC = t
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	u = bi
	goto A
B:
	aE = u
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = bk
	goto E
F:
	aG = v
	goto G
H:
	bn = Fn11774(m, f)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = bo
	goto I
J:
	y = 0
	goto j
L:
	y = 0
	goto j
M:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bt
	goto N
O:
	aO = z
	goto P
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, aV, b, aW, w, aX, N, q, x, aY, O, aZ, a0, P, r, Q int32
	var a1, n, o, R, a2, y, S, T, a3, U, a4, V, W, X, s, Y int32
	var t, Z, aa, ab, ac, ad, ae, c, d, af, ag, ah, ai, aj, ak, al int32
	var am, z, f, j, a5, an, A, ao, ap, aq, ar, as, e, g, at, k int32
	var p, au, av, aw, B, a6, ax, ay, az, aA, a7, C, D, h, i, aB int32
	var a8, E, aC, aD, a9, aE, F, aF, ba, aG, aH, bb, aI, aJ, bc, bd int32
	var aK, be, l, aL, bf, bg, G, H, bh, aM, I, aN, u, v, bi, aO int32
	var bj, bk, aP, J, aQ, K, L, aR, bl, bm, aS int32
	var aT, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	_ = bf
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (aU-int32(uint32(aV^-1)>>30)&1)<<4 - -64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	w = b + 16
	Fn11602(m, w, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = N
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == N {
		goto b
	}
	x = b + 48
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aY&2 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if O == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[58]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+O)))
	P = a0
m:
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = r + q<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a1 != 1 {
		goto n
	}
	X = q & 3
	if X != 0 {
		goto o
	}
	ad = x
	ae = r
p:
	if uint32((q-1)&268435455) < 3 {
		goto b
	}
	c = ad
	d = ae
q:
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	af = 24
	br = *(*int64)(unsafe.Add(a, uint32(d+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = br
	ag = 16
	bs = *(*int64)(unsafe.Add(a, uint32(d+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bs
	ah = 40
	bt = *(*int64)(unsafe.Add(a, uint32(d+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bt
	ai = 32
	bu = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bu
	aj = 48
	bv = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bv
	ak = 56
	bw = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bw
	al = -64
	am = d - al
	if am != Q {
		c = c - al
		d = am
		goto q
	}
b:
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	f = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if z < f {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	if f == 0 {
		goto g
	}
	k = z
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	au = f << 4
	av = 16
	aw = au - av
	if aw&av != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	ay = 16
	az = p + ay
	aA = k + ay
	if ax&65280 == 0 {
		C = aA
		D = az
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	C = aA
	D = az
i:
	if aw == 0 {
		goto g
	}
	h = C
	i = D
t:
	aB = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(i+aB)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = 8
	aD = *(*int32)(unsafe.Add(a, uint32(i+aC)))
	*(*int32)(unsafe.Add(a, uint32(h+aC))) = aD
	*(*int32)(unsafe.Add(a, uint32(h+aB))) = a8
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if aD&65280 != 0 {
		goto u
	}
v:
	aE = 16
	F = *(*int32)(unsafe.Add(a, uint32(i+aE)))
	aF = 20
	ba = *(*int32)(unsafe.Add(a, uint32(i+aF)))
	aG = 24
	aH = *(*int32)(unsafe.Add(a, uint32(i+aG)))
	*(*int32)(unsafe.Add(a, uint32(h+aG))) = aH
	*(*int32)(unsafe.Add(a, uint32(h+aF))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+aE))) = F
	if aH&65280 != 0 {
		goto w
	}
x:
	aI = 32
	aJ = i + aI
	if aJ != p+au {
		h = h + aI
		i = aJ
		goto t
	}
g:
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	if l0 != bc {
		goto j
	}
c:
	return w
a:
	return 0
e:
	P = l0 + 32
	goto m
n:
	n = x
	o = r
y:
	R = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(o+R)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	S = 8
	T = *(*int32)(unsafe.Add(a, uint32(o+S)))
	*(*int32)(unsafe.Add(a, uint32(n+S))) = T
	*(*int32)(unsafe.Add(a, uint32(n+R))) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if T&65280 != 0 {
		goto z
	}
A:
	U = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(o+U)))
	*(*int32)(unsafe.Add(a, uint32(n+U))) = a4
	V = 16
	W = o + V
	if W != Q {
		n = n + V
		o = W
		goto y
	}
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	goto A
o:
	s = x
	Y = X
	t = r
B:
	bn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bo
	Z = 16
	aa = s + Z
	ab = t + Z
	ac = Y - 1
	if ac != 0 {
		s = aa
		Y = ac
		t = ab
		goto B
	}
	ad = aa
	ae = ab
	goto p
j:
	aK = l0 + 44
	be = *(*int32)(unsafe.Add(a, _consts[45]))
	l = *(*int32)(unsafe.Add(a, uint32(be)+304))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aL == 0 {
		goto C
	}
	G = aL
D:
	H = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(H+(bh|G)<<2)))
	if aM == -1 {
		goto E
	}
	I = aM + H
	aN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aN == l {
		K = I
		goto k
	}
	u = I
	v = aN
F:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bi != G {
		goto d
	}
	if v == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO != bj {
		goto d
	}
	bk = Fn28009(m, v+16, l+16, aO)
	a = m.M
	if bk == 0 {
		K = u
		goto k
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aP == -1 {
		goto G
	}
	J = aP + H
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aQ != l {
		u = J
		v = aQ
		goto F
	}
	K = J
k:
	L = K
l:
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bm = *(*int32)(unsafe.Add(a, _consts[62]))
	if bl != bm {
		goto H
	}
	aS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[62]))
	if l0 == bd {
		goto c
	}
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	j = Fn9504(m, f, 16, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	an = f & 7
	if an != 0 {
		goto J
	}
	as = j
K:
	if uint32((f-1)&268435455) < 7 {
		k = j
		goto h
	}
	e = as
L:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e+120))) = g
	*(*int32)(unsafe.Add(a, uint32(e+104))) = g
	*(*int32)(unsafe.Add(a, uint32(e+88))) = g
	*(*int32)(unsafe.Add(a, uint32(e+72))) = g
	*(*int32)(unsafe.Add(a, uint32(e+56))) = g
	*(*int32)(unsafe.Add(a, uint32(e+40))) = g
	*(*int32)(unsafe.Add(a, uint32(e+24))) = g
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	at = e + 128
	if at != j+f<<4 {
		e = at
		goto L
	}
	k = j
	goto h
J:
	A = j
	ao = an
M:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	aq = A + 16
	ar = ao - ap
	if ar != 0 {
		A = aq
		ao = ar
		goto M
	}
	as = aq
	goto K
s:
	C = k
	D = p
	goto i
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bb + 1
	goto x
C:
	bf = Fn11774(m, l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = bg
	goto D
E:
	L = 0
	goto l
G:
	L = 0
	goto l
H:
	aS = aR
	goto I
}
func Fn7787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, O, b, k, P, v, Q, R, l, S, T, U, V, w, x, y int32
	var z, n, A, W, X, B, Y, Z, o, p, aa, ab, C, ac, ad, D int32
	var i, ae, af, ag, g, f, q, ah, d, ai, aj, ak, al, am, c, E int32
	var F, G, H, an, ao, ap, aq, j, ar, I, h, as, at, au, J, av int32
	var K, aw, ax, L, N, r, s, t, u, ay int32
	e = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-5) <= 4294967292 {
		goto h
	}
	v = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 9 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w != 0 {
		goto k
	}
	x = 14
l:
	y = 1
	if w != 0 {
		goto m
	}
	z = 9
n:
	r = v
	s = x
	t = y
	u = z
e:
	Fn9530(m, u, t, 0, s, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	Fn9529(m, 2, 4)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = e
		s = e
		t = e
		u = 1
		goto e
	}
a:
	return
f:
	n = l0 - -64
	A = *(*int32)(unsafe.Add(a, uint32(l)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto o
	}
	B = 2
	Y = Fn9553(m, n, b+8, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		L = n
		N = B
		goto g
	}
p:
	o = 0
	if k == 2 {
		g = o
		f = o
		goto c
	}
	p = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto q
	}
	C = 3
	ac = Fn9553(m, p, b+4, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		L = p
		N = C
		goto g
	}
r:
	if k != 4 {
		g = o
		f = 0
		goto c
	}
	D = l0 + 96
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ae != 0 {
		goto s
	}
	Fn11806(m, i+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	g = D
	f = b + 12
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q <= 0 {
		goto t
	}
	d = Fn9490(m, q&2147483640+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Fn9213(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = m.G0
	c = am - 80
	m.G0 = c
	E = 0
	base.MemoryFill(m, c+12, E, int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	F = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	if f != 0 {
		goto u
	}
	G = E
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(G)
	H = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	an = Fn9243(m, A, H, 0, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto w
	}
	j = -1
x:
	m.G0 = c + 80
	Fn9216(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= j {
		goto y
	}
	Fn9443(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if R == S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if T == U {
		goto f
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	x = 0
	goto l
m:
	z = y
	goto n
g:
	r = L
	s = 0
	t = N
	u = 9
	goto e
o:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	goto r
s:
	Fn9638(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = D
	f = b + 12
	goto c
t:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	G = 2
	goto v
w:
	if f != 0 {
		goto z
	}
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	goto A
y:
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if as != 0 {
		goto B
	}
	Fn11806(m, h+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av&64 != 0 {
		goto C
	}
	K = 262
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(aw)
	goto b
B:
	Fn9643(m, h, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
C:
	K = 6
	goto D
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, u, aF, A, aG, aH, aI, X, aJ, Y, Z, aK, aL, v, w int32
	var x, aM, B, aN, aO, aP, aa, aQ, ab, ac, aR, aS, h, i, aT, ad int32
	var aU, aV, aW, aX, y, j, ae, k, aY, af, r, C, l, c, aZ, a0 int32
	var ag, D, ah, ai, aj, a1, ak, a2, E, s, a3, F, G, H, al, am int32
	var an, I, ao, J, ap, K, a4, d, aq, e, L, f, ar, as, at, n int32
	var N, z, a5, o, au, a6, a7, av, a8, aw, O, P, Q, R, ax, a9 int32
	var S, ay, T, g, t, ba, bb, az, aA, bc, bd, aB, p, U, V, q int32
	var aC, aD, be, W, bf int32
	aE = m.G0
	b = aE - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF == 6 {
		v = l1
		w = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if A&65280 != 0 {
		goto j
	}
	X = A
k:
	if X&255 == 6 {
		goto l
	}
	Y = b + 32
	Z = Fn9559(m, Y, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Z != 0 {
		v = Y
		w = Z
		goto e
	}
	Fn9535(m, 1, 4, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aC = b + 32
	aD = l2
m:
	Fn11805(m, aC)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = aD
n:
	if b+16 == W {
		goto o
	}
h:
	m.G0 = b + 48
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aM == 6 {
		h = l2
		i = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	if B&65280 != 0 {
		goto p
	}
	aa = B
q:
	if aa&255 == 6 {
		goto r
	}
	ab = b + 16
	ac = Fn9559(m, ab, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ac != 0 {
		h = ab
		i = ac
		goto f
	}
	Fn9535(m, 2, 4, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = b + 16
c:
	if v != b+32 {
		W = q
		goto n
	}
	aC = v
	aD = q
	goto m
j:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	X = aI
	goto k
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = b + 32
	w = aJ
	goto e
a:
	return
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aT == 4 {
		goto s
	}
	aU = Fn9554(m, l3, b+12, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = aX
u:
	j = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if y < 0 {
		goto v
	}
	k = y
w:
	if uint32(k) <= uint32(j) {
		goto x
	}
y:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = h
	goto c
p:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	aa = aP
	goto q
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	i = aQ
	goto f
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	y = ad
	goto u
t:
	Fn9535(m, 3, 0, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = h
	goto c
x:
	af = 16
	r = i + af
	C = w + af
	l = C + k
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch c {
	case 0:
		V = l
		goto g
	case 1:
		goto z
	default:
	}
	ag = j - k
	if uint32(ag) < uint32(c) {
		goto d
	}
	D = j + C
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(ag)) == 0 {
		goto A
	}
	K = 0
	a4 = m.G0
	d = a4 - 1024
	m.G0 = d
	aq = c - 1
	if uint32(D-l) <= uint32(aq) {
		goto B
	}
	e = c + 1
	L = -1024
C:
	f = d + L
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	ar = L + 32
	if ar != 0 {
		L = ar
		goto C
	}
	as = 3
	at = c & as
	if uint32(as) <= uint32(aq) {
		goto D
	}
	P = K
E:
	Q = c - P
	R = r + P
	ax = at
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(d+a9<<2))) = Q
	S = 1
	ay = ax - S
	if ay != 0 {
		Q = Q - S
		R = R + S
		ax = ay
		goto F
	}
G:
	T = D - c
	if uint32(T) < uint32(l) {
		goto H
	}
	g = l
I:
	t = 0
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	if ba != bb {
		goto K
	}
	az = t + 1
	if c != az {
		t = az
		goto J
	}
	p = g
b:
	m.G0 = d + 1024
	U = p
L:
	if U != 0 {
		V = U
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	q = h
	goto c
v:
	ae = y + j
	if ae < 0 {
		goto y
	}
	k = ae
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = V - C
	q = h
	goto c
z:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	a0 = Fn28008(m, l, aZ, j-k)
	a = m.M
	U = a0
	goto L
A:
	if j-c < k {
		goto d
	}
	ah = c - 2
	ai = D - c
	aj = 1
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	ak = c - aj
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+ak))))
	E = l
M:
	s = Fn28008(m, E, a1, ai+aj-E)
	a = m.M
	if s == 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	if a3 == a2 {
		goto N
	}
O:
	ap = s + 1
	if uint32(ap) <= uint32(ai) {
		E = ap
		goto M
	}
	goto d
N:
	F = 0
	if ah == F {
		J = F
		goto i
	}
	G = i + 17
	H = s + 1
	al = ah
P:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if am == an {
		goto Q
	}
	J = am - an
i:
	if J == 0 {
		V = s
		goto g
	}
	goto O
Q:
	I = 1
	ao = al - I
	if ao != 0 {
		G = G + I
		H = H + I
		al = ao
		goto P
	}
	J = F
	goto i
B:
	p = K
	goto b
D:
	n = c
	N = K
R:
	z = r + N
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = 2
	*(*int32)(unsafe.Add(a, uint32(d+a5<<(uint(o)%32)))) = n
	au = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+au))))
	*(*int32)(unsafe.Add(a, uint32(d+a6<<(uint(o)%32)))) = n - au
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z+o))))
	*(*int32)(unsafe.Add(a, uint32(d+a7<<(uint(o)%32)))) = n - o
	av = 3
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z+av))))
	*(*int32)(unsafe.Add(a, uint32(d+a8<<(uint(o)%32)))) = n - av
	aw = 4
	O = N + aw
	if c&-4 != O {
		n = n - aw
		N = O
		goto R
	}
	if at == 0 {
		goto G
	}
	P = O
	goto E
H:
	p = 0
	goto b
S:
	p = aA
	goto b
K:
	if c == t {
		goto T
	}
	aA = 0
	if g == T {
		p = aA
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	bd = *(*int32)(unsafe.Add(a, uint32(d+bc<<2)))
	aB = g + bd
	if uint32(aB) <= uint32(T) {
		g = aB
		goto I
	}
	goto S
T:
	p = g
	goto b
o:
	Fn11805(m, W)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, aB, d, aC, H, aD, k, aE, e, aF, I, J, aG, K, aH, aI int32
	var L, aJ, aK, N, O, P, aL, Q, aM, aN, R, l, q, S, r, aO int32
	var T, s, t, u, U, V, W, v, X, w, x, y, Y, aP, aQ, i int32
	var j, f, Z, aa, ab, aR, ac, g, ad, ae, aS, af, aT, aU, n, aV int32
	var aW, ag, ah, aX, ai, aY, aZ, aj, ak, h, z, A, a0, al, B, C int32
	var D, am, an, ao, E, ap, F, aq, ar, a1, as, at, a2, a3, a4, au int32
	var b, a5, o, p, av, aw, ax, a6, ay, az, a7, a8, a9, aA, c, ba int32
	G = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC != 1 {
		goto j
	}
	e = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aF - 4 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aw == 10 {
		goto n
	}
	ay = e
	az = aw
o:
	switch az&255 - 2 {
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
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		aA = 8710982
	}
E:
	c = aA
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn9537(m, 1, 8678084, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
b:
	m.G0 = d + 32
	return
j:
	H = 1
	Fn9529(m, H, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto b
	}
d:
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Y != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = O + 48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+56)))
	switch aL {
	case 0:
		goto H
	default:
		R = P
	case 10:
		goto I
	}
J:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != l {
		goto K
	}
L:
	x = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = I + 32
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	switch aG {
	case 0:
		goto M
	default:
		L = J
	case 10:
		goto N
	}
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == aK {
		goto P
	}
	N = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto b
N:
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	L = aI + 8
	goto O
M:
	K = 0
	Fn11878(m, K, 8657068, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto b
P:
	N = 3
	goto Q
I:
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	R = aN + 8
	goto J
H:
	Q = 0
	Fn11878(m, Q, 8656831, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	goto b
K:
	S = 2
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != aO {
		x = S
		goto f
	}
	T = 16
	s = 0
	if r == s {
		w = s
		goto g
	}
	t = l + T
	u = q + T
	U = r
R:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if V == W {
		goto S
	}
	w = V - W
g:
	if w != 0 {
		x = S
		goto f
	}
	goto L
S:
	v = 1
	X = U - v
	if X != 0 {
		t = t + v
		u = u + v
		U = X
		goto R
	}
	w = s
	goto g
F:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	i = aQ
	j = G
	f = G
	Z = Y
T:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aa {
	case 0:
		o = j
		p = f
		goto e
	default:
		ac = aa
		g = i
	case 10:
		goto U
	}
V:
	switch ac&255 - 4 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 10 {
		goto Y
	}
	as = g
	at = aq
Z:
	switch at&255 - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8, 9, 13, 15:
		goto ai
	case 10:
		goto aj
	case 11:
		goto ak
	case 12:
		goto al
	case 14:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	default:
		au = 8710982
	}
ap:
	b = au
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn9537(m, 1, 8678615, d+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	goto b
e:
	av = Z - 1
	if av != 0 {
		i = i + (aP<<1&8 ^ 24)
		j = o
		f = p
		Z = av
		goto T
	}
	goto G
U:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = aR
	g = ab + 8
	goto V
X:
	if j == 0 {
		goto aq
	}
	h = j
ar:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != h {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
W:
	if f != 0 {
		n = f
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = ad + 32
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	switch aS {
	case 0:
		goto au
	default:
		n = ae
	case 10:
		goto av
	}
h:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV != aW {
		o = j
		p = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
av:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = aU + 8
	goto h
au:
	af = 0
	Fn11878(m, af, 8657068, af)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	goto b
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = ag + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+56)))
	switch aX {
	case 0:
		goto aw
	default:
		aj = ah
	case 10:
		goto ax
	}
ay:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto b
	}
	h = ak
	goto ar
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = aZ + 8
	goto ay
aw:
	ai = 0
	Fn11878(m, ai, 8656831, ai)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	goto b
as:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != a0 {
		o = h
		p = f
		goto e
	}
	al = 16
	B = 0
	if A == B {
		F = B
		goto i
	}
	C = h + al
	D = z + al
	am = A
az:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if an == ao {
		goto aA
	}
	F = an - ao
i:
	if F != 0 {
		o = h
		p = f
		goto e
	}
	goto at
aA:
	E = 1
	ap = am - E
	if ap != 0 {
		C = C + E
		D = D + E
		am = ap
		goto az
	}
	F = B
	goto i
an:
	au = 8705109
	goto ap
ab:
	b = 8780740
	goto c
aa:
	b = 8800673
	goto c
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b = 8493992
	goto c
am:
	b = 8896023
	goto c
al:
	b = 8891287
	goto c
af:
	b = 8414685
	goto c
ak:
	b = 8839066
	goto c
aj:
	b = 8839331
	goto c
ah:
	b = 8869551
	goto c
ae:
	b = 8758555
	goto c
ad:
	b = 8494133
	goto c
ac:
	b = 8459864
	goto c
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	b = a4 + 16
	goto c
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = a1
	goto Z
C:
	aA = 8705109
	goto E
q:
	c = 8780740
	goto a
p:
	c = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493992
	goto a
B:
	c = 8896023
	goto a
A:
	c = 8891287
	goto a
u:
	c = 8414685
	goto a
z:
	c = 8839066
	goto a
y:
	c = 8839331
	goto a
w:
	c = 8869551
	goto a
t:
	c = 8758555
	goto a
s:
	c = 8494133
	goto a
r:
	c = 8459864
	goto a
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	c = a9 + 16
	goto a
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	ay = ax + 8
	az = a6
	goto o
}
func Fn8541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, ac, f, x, y, ad, j, ae, z, A, af, B, ag, k, C, D int32
	var ah, E, F, l, n, G, H, ai, I, J, aj, o, p, q, r, ak int32
	var al, c, e, K, g, am, an, ao, ap, aq, L, d, ar, as, at, au int32
	var N, av, aw, h, O, P, Q, ax, R, i, ay, az, aA, S, T, aB int32
	var U, V, aC, aD, aE, W, b, aF, X, Y, aG, v, Z, aa, aH, aI int32
	var w, aJ, aK int32
	var aL, s, t, ab int64
	u = 0
	ac = m.G0
	f = ac - 160
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto k
	}
	j = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, 12))
	E = 0
	F = ag
m:
	l = 0
	if x == 1 {
		goto n
	}
	n = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto o
	}
	H = 0
	switch G - 1 {
	case 0:
		c = l
		e = H
		goto d
	default:
	case 6:
		goto p
	}
	I = 2
	J = Fn9547(m, n, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J != 0 {
		c = l
		e = J
		goto d
	}
	o = 9
	p = 27
	q = n
	r = I
f:
	Fn9530(m, o, r, 0, p, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	m.G0 = f + 160
	return
d:
	if F == 0 {
		goto q
	}
	K = 16
	g = E + K
	am = Fn9266(m, g, 2, f+K, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if 0 <= am {
		goto h
	}
	ao = Fn9265(m, g, 511, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	c = l
	e = al
	goto d
k:
	y = 1
	Fn9529(m, y, 2)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		o = y
		p = u
		q = u
		r = u
		goto f
	}
b:
	return
g:
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = Fn28022(m, k+C)
	a = m.M
	if D == ah {
		E = k
		F = D
		goto m
	}
	o = 9
	p = C
	q = j
	r = 1
	goto f
l:
	z = 1
	A = Fn9547(m, j, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if A != 0 {
		k = A
		goto g
	}
	o = 9
	p = 16
	q = j
	r = z
	goto f
n:
	c = l
	e = 0
	goto d
p:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ai
	e = H
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aq-32)))
	if L != 0 {
		goto r
	}
s:
	Fn11882(m, 8491047, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
t:
	if e != 0 {
		goto u
	}
	if c != 0 {
		goto v
	}
	if d == 0 {
		goto w
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	s = aL
x:
	if s != -1 {
		goto y
	}
	Y = 0
	Fn8929(m, Y, 2, 8780045, Y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	if d != 0 {
		goto t
	}
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
u:
	as = Fn8542(m, d, g, e+16, -1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = aw
	O = N
A:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch P {
	case 0:
		goto i
	default:
		R = P
		i = h
	case 10:
		goto B
	}
C:
	if R&255 == 6 {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 10 {
		goto E
	}
	U = i
	V = S
F:
	switch V&255 - 2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8, 9, 13, 15:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 14:
		goto S
	case 16:
		goto T
	case 17:
		goto U
	default:
		W = 8710982
	}
V:
	b = W
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	Fn9537(m, 2, 8681370, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	X = O - 1
	if X != 0 {
		h = h + (av<<1&8 ^ 24)
		O = X
		goto A
	}
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = ax
	i = Q + 8
	goto C
D:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = Fn8542(m, d, g, ay+16, -1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
T:
	W = 8705109
	goto V
H:
	b = 8780740
	goto a
G:
	b = 8800673
	goto a
O:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b = 8493992
	goto a
S:
	b = 8896023
	goto a
R:
	b = 8891287
	goto a
L:
	b = 8414685
	goto a
Q:
	b = 8839066
	goto a
P:
	b = 8839331
	goto a
N:
	b = 8869551
	goto a
K:
	b = 8758555
	goto a
J:
	b = 8494133
	goto a
I:
	b = 8459864
	goto a
M:
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b = aE + 16
	goto a
E:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = aB
	goto F
W:
	t = 0
X:
	v = 8
	Z = d + v
	aa = Fn27608(m, d, t, v, Z)
	a = m.M
	if aa == 0 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	aI = Fn27738(m, aH, 0, v, Z)
	a = m.M
	w = aI
Z:
	if w == 0 {
		goto j
	}
	aJ = Fn8542(m, d, g, w, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ == 0 {
		goto j
	}
	ab = t + 1
	if ab != s {
		t = ab
		goto X
	}
	goto e
w:
	s = -1
	goto x
y:
	if s <= 0 {
		goto e
	}
	goto W
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	goto aa
Y:
	w = 0
	goto Z
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, b, c, G, H, I, J, K, L, d, k, f, l, N, g, n int32
	var O, o, p, q, P, Q, R, S, r, h, T, e, U, V, i, W int32
	var X, Y, Z, aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, u int32
	var v, w, x, y, z, ak, al, am, an, ao, ap, aq, ar, A, B, as int32
	var at, au, av, aw, ax, ay, az, j int32
	var C, D, E, aA, aB, aC int64
	_, _, _, _, _, _, _, _ = Q, U, X, ab, ae, ah, au, ay
	F = m.G0
	b = F - 896
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
e:
	if l3 == -1 {
		goto f
	}
	d = l3
g:
	k = 255
	if uint32(k) <= uint32(d) {
		goto h
	}
	f = d
i:
	l = f << 1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(b+384)))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = c & 4
	if q != 0 {
		goto l
	}
m:
	r = c & 1
	if r == 0 {
		goto b
	}
	h = b + 128
	T = m.G0
	e = T - 16
	m.G0 = e
	if h != 0 {
		goto n
	}
o:
	m.G0 = e + 16
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	i = Fn27853(m, b+112, 25712092)
	a = m.M
	if i != 0 {
		goto p
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aa)
b:
	s = c & 16
	if s != 0 {
		goto q
	}
r:
	t = c & 8
	if t != 0 {
		goto s
	}
t:
	if c&32 != 0 {
		goto u
	}
	u = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	if l4 != 0 {
		goto w
	}
	v = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 384
	if t != 0 {
		goto y
	}
	w = 9357320
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if s != 0 {
		goto A
	}
	x = 9357320
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if r != 0 {
		goto C
	}
	y = 9357320
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if q != 0 {
		goto E
	}
	z = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ak = Fn11852(m, b+380, 0, 9309724, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ao = Fn9245(m, am, an, ak)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 0
	B = base.B2i32(ao == A)
	if c&128 == A {
		j = B
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = B
c:
	m.G0 = b + 896
	return j
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		j = 1
		goto c
	}
	goto e
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)+4))
	d = L
	goto g
h:
	f = k
	goto i
j:
	g = b + l + 382
	n = f + 1
G:
	O = 8316
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	o = 1
	p = n - o
	if uint32(o) < uint32(p) {
		g = g - 2
		n = p
		goto G
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = Fn9116(m, b+370, 9, 9296957, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+379)) = uint8(S)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27780(m, 0, 1000, e+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	V = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(V)
	goto o
p:
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aB, int64(32))
	X = Fn9116(m, b+336, 29, 9294824, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(Z)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	ab = Fn9116(m, b+128, 199, 9297388, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(ad)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ae = Fn9116(m, b+122, 5, 9296957, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(ag)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ah = Fn9116(m, b+112, 6, 9296963, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+118)) = uint8(aj)
	u = b + 112
	goto v
w:
	v = l4
	goto x
y:
	w = b + 122
	goto z
A:
	x = b + 128
	goto B
C:
	y = b + 336
	goto D
E:
	z = b + 370
	goto F
}
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, b, j, c, k, d, l, e, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if f != 95 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if g != 95 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch h - 5 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
a:
	return
h:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	P = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if O^7598247067776278367|(P^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = l1
	goto a
i:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	if J^7595168362051952479|(K^8027224784820855397) == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	N = *(*int64)(unsafe.Add(a, uint32(l2+19)))
	if L^7809639168886398815|(N^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	return
k:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	I = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	if H^7598263560467406687|(I^26478) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l1
	return
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if F^8391169743467536223|(G^1667855457) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l1
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if u^1853185887|(v^1952805742) == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if x^1936285535|(y^1952805747) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z | 1073741824
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if s^1633902431|(t^27756) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = l1
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	e = l2 + 20
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l^1701273439|(n^116) == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p^1702059871|(q^116) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r | 1073741824
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d = l2 + 24
	E = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	if D^8462954688753721183|(E^29795) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l1
	return
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	c = l2 + 19
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if B^8247343735774601055|(C^8386676065534439023) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 2097152
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b = l2 + 19
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if i^1818451807|(j^1701736300) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l1
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o | 1073741824
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 1073741824
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A | 1073741824
	return
}
func Fn9750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, f, aa, ab, b, ac, x, ad, ae, af, d, ag, ah, ai, y, aj int32
	var z, ak, e, A, al, am, g, an, c, ao, j, k, l, B, r, C int32
	var s, D, E, ap, h, t, F, aq, ar, G, as, at, H, I, J, K int32
	var L, N, au, O, av, P, n, u, Q, o, i, R, S, v, T, aw int32
	var w, p, U, ax, ay, V, W, X, Y, q, az, aA, aB int32
	var aC int64
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ac&1 == 0 {
		goto c
	}
	x = 0
	Fn11878(m, x, 8816941, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	return
d:
	Fn9528(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af&2 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto a
e:
	d = Fn10026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	Fn11878(m, 0, 8403329, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	if y&128 != 0 {
		goto g
	}
	Fn9443(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
g:
	Fn28045(m, d)
	a = m.M
	goto a
f:
	A = Fn11264(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(am)+20))
	Fn11270(m, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = ao + j<<4
	if uint32(e) <= uint32(g) {
		goto h
	}
	if g != 0 {
		goto i
	}
	K = k
	L = j
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(N)+60))
	O = 4
	av = *(*int32)(unsafe.Add(a, uint32(N)+44))
	P = K
	n = g
	u = L
	Q = b + au<<(uint(O)%32) + av<<(uint(O)%32) + 48
k:
	if uint32(n) < uint32(e) {
		goto l
	}
	q = u
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA + (q - az)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = e
	goto a
h:
	P = k
	n = 0
	u = j
	Q = b + 48
	goto k
i:
	l = 0
	B = g
n:
	r = k + l
	C = l + b
	s = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if s != 0 {
		goto o
	}
	H = 1
p:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = H
	I = l + 16
	J = B - 1
	if J != 0 {
		l = I
		B = J
		goto n
	}
	K = k + I
	L = g + j
	goto j
o:
	D = C + 48
	if s&255 != 10 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = E + 8
	t = ap
r:
	if t&65280 != 0 {
		goto s
	}
	G = t
t:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	*(*int32)(unsafe.Add(a, uint32(r+4))) = as
	H = G
	goto p
q:
	h = D
	t = s
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = ar
	goto t
l:
	o = P
	i = Q
	R = e - n
u:
	S = 8
	v = *(*int32)(unsafe.Add(a, uint32(i+S)))
	if v != 0 {
		goto v
	}
	W = 1
w:
	*(*int32)(unsafe.Add(a, uint32(o+S))) = W
	X = 16
	Y = R - 1
	if Y != 0 {
		o = o + X
		i = i + X
		R = Y
		goto u
	}
	q = u + e - n
	goto m
v:
	if v&255 == 10 {
		goto x
	}
	w = v
	p = i
y:
	if w&65280 != 0 {
		goto z
	}
	V = w
A:
	aC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aC
	W = V
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+16))
	w = aw
	p = T + 8
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	V = ay
	goto A
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, c, t, u, v, k, w, aj int32
	var ak, al, g, l, x, am, y, an, ao, ap, i, z, A, aq, B, ar int32
	var C, d, as, D, at, au, E, n, av, o, aw, F, G, ax, ay, az int32
	var aA, H, I, aB, aC, J, aD, aE, aF, aG, aH, aI, aJ, K, aK, aL int32
	var L, f, N, O, P, p, Q, aM, aN, aO, h, q, R, aP, S, aQ int32
	var aR, aS, j, T, U, aT, V, aU, W, e, aV, aW, aX, aY, X, aZ int32
	var a0, Y, r, a1, s, a2, Z, aa, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc int32
	ab = m.G0
	b = ab - 48
	m.G0 = b
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ac != 64 {
		goto g
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aG == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+260))
	p = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if N == p {
		goto i
	}
	h = N
	q = O
j:
	R = *(*int32)(unsafe.Add(a, uint32(q)+264))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aP == h {
		goto k
	}
	j = h
	T = q
l:
	U = *(*int32)(unsafe.Add(a, uint32(T)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aT != j {
		goto m
	}
	V = 16
	aU = Fn11678(m, f+V, j, U+V, j)
	a = m.M
	if aU != 0 {
		goto n
	}
	W = 3
o:
	e = W
e:
	if e == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if r == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if a1&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	if s == 0 {
		goto q
	}
	if e != 2 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a4&2 != 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a5 == 0 {
		goto r
	}
c:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 | e
b:
	m.G0 = b + 48
	return
r:
	Fn11874(m, 64, 8462955, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11874(m, 64, 8462955, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9882(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(b) <= uint32(ad) {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn9910(m, b+24, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn9911(m, ae, b+24, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ah == 1 {
		goto x
	}
	aE = Fn9866(m, l0, 109, 0, b+24)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(aE)+4)) = l2
		goto b
	}
a:
	return
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ai != 6 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+260))
	k = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if t == k {
		goto y
	}
	g = t
	l = u
z:
	x = *(*int32)(unsafe.Add(a, uint32(l)+264))
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if am == g {
		goto A
	}
	i = g
	z = l
B:
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aq != i {
		goto C
	}
	B = 16
	ar = Fn11678(m, c+B, i, A+B, i)
	a = m.M
	if ar != 0 {
		goto D
	}
	C = 3
E:
	d = C
f:
	if d == 0 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	if n == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if av&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	if o == 0 {
		goto G
	}
	if d != 2 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ay&2 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if az == 0 {
		goto u
	}
d:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	H = l2 | d
	I = 8
H:
	*(*int32)(unsafe.Add(a, uint32(I+l0))) = H
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	w = 16
	aj = Fn11678(m, c+w, k, v+w, k)
	a = m.M
	if aj != 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[45]))
		al = *(*int32)(unsafe.Add(a, uint32(c)+12))
		g = al
		l = ak
		goto z
	}
	d = 1
	goto f
A:
	y = 16
	an = Fn11678(m, c+y, g, x+y, g)
	a = m.M
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[45]))
		ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
		i = ap
		z = ao
		goto B
	}
	d = 2
	goto f
C:
	d = 0
	goto f
D:
	C = 0
	goto E
F:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	D = Fn9884(m, c, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if au&64 != 0 {
		goto I
	}
	E = 262
J:
	H = E
	I = 16
	goto H
I:
	E = 6
	goto J
G:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aw == 0 {
		goto d
	}
	if d == 2 {
		goto K
	}
	F = 8969803
L:
	if d == 1 {
		goto M
	}
	G = F
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn11874(m, 64, 8777424, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	F = 8463135
	goto L
M:
	G = 8771016
	goto N
h:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aI != 6 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = Fn9884(m, aJ, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aL&64 != 0 {
		goto O
	}
	L = 262
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	goto b
O:
	L = 6
	goto P
i:
	Q = 16
	aM = Fn11678(m, f+Q, p, P+Q, p)
	a = m.M
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, _consts[45]))
		aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
		h = aO
		q = aN
		goto j
	}
	e = 1
	goto e
k:
	S = 16
	aQ = Fn11678(m, f+S, h, R+S, h)
	a = m.M
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[45]))
		aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
		j = aS
		T = aR
		goto l
	}
	e = 2
	goto e
m:
	e = 0
	goto e
n:
	W = 0
	goto o
p:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aW != 6 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	X = Fn9884(m, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if a0&64 != 0 {
		goto Q
	}
	Y = 262
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
	goto b
Q:
	Y = 6
	goto R
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a2 == 0 {
		goto c
	}
	if e == 2 {
		goto S
	}
	Z = 8969803
T:
	if e == 1 {
		goto U
	}
	aa = Z
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	Fn11874(m, 64, 8777424, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Z = 8463135
	goto T
U:
	aa = 8771016
	goto V
}
func Fn9964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, ad, o, H, aE, b, aF, e, I, A, aG, ae, j, aH, af, p int32
	var k, aI, ag, ah, aJ, q, aK, aL, aM, aN, aO, ai, aP, aQ, J, B int32
	var aR, aj, r, s, K, L, aS, aT, ak, l, c, N, O, aU, aV, al int32
	var am, aW, an, aX, aY, ao, aZ, P, a0, a1, C, ap, aq, a2, Q, t int32
	var a3, a4, a5, a6, a7, a8, a9, ba, u, bb, bc, bd, be, bf, g, R int32
	var S, v, ar, bg, bh, T, U, bi, as, V, at, D, E, bj, au, bk int32
	var bl, av, W, aw, X, F, f, bm, ax, bn, ay, Y, w, bo, bp, bq int32
	var br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, h, Z, az, aA, bB int32
	var aa, y, bC, bD, bE, bF, bG, bH, bI, bJ, z, bK, bL, bM, bN, bO int32
	var i, ab, G, aB, bP, ac, bQ, d, aC, bR, bS, bT, bU, n int32
	_ = bg
	aD = m.G0
	ad = 16
	o = aD - ad
	m.G0 = o
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aE = base.B2i32(H == 92)
	if H == 92 {
		goto y
	}
	b = l0 + ad
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = aF - aE
	I = 0
	if e == I {
		j = I
		goto j
	}
	A = e
A:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+(b-1)))))
	if 58 != aG {
		goto B
	}
	j = b + A - 1
j:
	if uint32(j) <= uint32(b) {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if aH != 58 {
		goto k
	}
	af = b ^ -1 + j
	p = e - af - 2
	k = Fn9490(m, p&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if p != 0 {
		goto C
	}
D:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ag))) = uint8(ah)
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	q = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, af, ah)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9963(m, q, k, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aN&64 != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto l
	}
	Fn9443(m, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	Fn9443(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = aL
f:
	m.G0 = o + 16
	return n
k:
	J = 0
	if e == J {
		r = J
		goto m
	}
	B = e
E:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B+(b-1)))))
	if 92 != aR {
		goto F
	}
	r = b + B - 1
m:
	if r != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	if H == 92 {
		goto H
	}
	v = l0
I:
	if v != 0 {
		goto J
	}
	az = Fn11258(m, S, b, e)
	a = m.M
	if az != 0 {
		ac = az
		goto h
	}
	aA = Fn9961(m, b, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aA != 0 {
		d = aA
		goto e
	}
	if e&-2 != 4 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 4 {
		goto K
	}
	z = 0
	if aa|32 != 102 {
		i = z
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bK|32 != 97 {
		i = z
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bL|32 != 108 {
		i = z
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bM|32 != 115 {
		i = z
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bN|32 != 101 {
		i = z
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, _consts[70]))
	i = bO
b:
	ab = i
n:
	G = ab
o:
	if G != 0 {
		d = G
		goto e
	}
g:
	if l2&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	aB = 0
	Fn11878(m, aB, 9275498, o)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	n = aB
	goto f
y:
	b = l0 + 17
	goto z
B:
	ae = A - 1
	if ae != 0 {
		A = ae
		goto A
	}
	j = I
	goto j
a:
	return 0
C:
	base.MemoryCopy(m, ag, j+1, p)
	goto D
p:
	n = 0
	goto f
e:
	if l2&256 != 0 {
		n = d
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC&20 != 4 {
		n = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC | 16
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn10086(m, d, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bT & -17
	bU = *(*int32)(unsafe.Add(a, _consts[52]))
	if bU == 0 {
		n = d
		goto f
	}
	goto p
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = bQ
	goto e
F:
	aj = B - 1
	if aj != 0 {
		B = aj
		goto E
	}
	r = J
	goto m
G:
	s = r - b
	K = e - s
	L = e + 1
	if 32769 <= uint32(L) {
		goto L
	}
	ak = o - (e+16)&-16
	m.G0 = ak
	l = ak
M:
	c = r + 1
	if s != 0 {
		goto N
	}
O:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(aW)
	an = s + l
	aX = 92
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aX)
	if K != 0 {
		goto P
	}
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
	ao = Fn11258(m, aY, l, e)
	a = m.M
	if ao != 0 {
		goto R
	}
	P = 0
S:
	if 32769 <= uint32(L) {
		goto T
	}
U:
	if P != 0 {
		d = P
		goto e
	}
	if l2&2048 == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[69]))
	C = K - 1
	ap = Fn11258(m, a1, c, C)
	a = m.M
	if ap != 0 {
		ac = ap
		goto h
	}
	aq = Fn9961(m, c, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto e
	}
	if C&-2 != 4 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C == 4 {
		goto V
	}
	u = 0
	if Q|32 != 102 {
		g = u
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb|32 != 97 {
		g = u
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bc|32 != 108 {
		g = u
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bd|32 != 115 {
		g = u
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if be|32 != 101 {
		g = u
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
	g = bf
c:
	R = g
q:
	G = R
	goto o
L:
	aS = Fn9490(m, L)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = aS
	goto M
N:
	N = b
	O = l
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aV)
	al = 1
	am = N + al
	if uint32(am) < uint32(b+s) {
		N = am
		O = O + al
		goto W
	}
	goto O
P:
	base.MemoryCopy(m, an+1, c, K)
	goto Q
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	P = aZ
	goto S
T:
	Fn9443(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto U
V:
	t = 0
	switch Q - 78 {
	case 0, 32:
		goto X
	default:
		g = t
		goto c
	case 6, 38:
	}
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a7|32 != 114 {
		g = t
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a8|32 != 117 {
		g = t
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if a9|32 != 101 {
		g = t
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, _consts[71]))
	R = ba
	goto q
X:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a3|32 != 117 {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a4|32 != 108 {
		goto r
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if a5|32 == 108 {
		a6 = *(*int32)(unsafe.Add(a, _consts[72]))
		R = a6
		goto q
	}
r:
	if Q != 84 {
		g = t
		goto c
	}
	goto Y
H:
	v = 0
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto Z
	}
	T = ar
aa:
	U = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U+(bi|T)<<2)))
	if as == -1 {
		goto ab
	}
	V = as + U
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if at == l0 {
		X = V
		goto s
	}
	D = V
	E = at
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bj != T {
		goto i
	}
	if E == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au != bk {
		goto i
	}
	bl = Fn28009(m, E+16, l0+16, au)
	a = m.M
	if bl == 0 {
		X = D
		goto s
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if av == -1 {
		goto ad
	}
	W = av + U
	aw = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aw != l0 {
		D = W
		E = aw
		goto ac
	}
	X = W
s:
	F = X
t:
	if F != 0 {
		ac = F
		goto h
	}
	f = v + 16
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ax = Fn9961(m, f, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ax != 0 {
		d = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ay&-2 != 4 {
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ay == 4 {
		goto ae
	}
	x = 0
	if Y|32 != 102 {
		h = x
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bw|32 != 97 {
		h = x
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bx|32 != 108 {
		h = x
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if by|32 != 115 {
		h = x
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bz|32 != 101 {
		h = x
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	h = bA
d:
	Z = h
u:
	G = Z
	goto o
Z:
	bg = Fn11774(m, l0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = bh
	goto aa
ab:
	F = 0
	goto t
ad:
	F = 0
	goto t
ae:
	w = 0
	switch Y - 78 {
	case 0, 32:
		goto af
	default:
		h = w
		goto d
	case 6, 38:
	}
ag:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bs|32 != 114 {
		h = w
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bt|32 != 117 {
		h = w
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bu|32 != 101 {
		h = w
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[71]))
	Z = bv
	goto u
af:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bo|32 != 117 {
		goto v
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bp|32 != 108 {
		goto v
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bq|32 == 108 {
		br = *(*int32)(unsafe.Add(a, _consts[72]))
		Z = br
		goto u
	}
v:
	if Y != 84 {
		h = w
		goto d
	}
	goto ag
K:
	y = 0
	switch aa - 78 {
	case 0, 32:
		goto ah
	default:
		i = y
		goto b
	case 6, 38:
	}
w:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bG|32 != 114 {
		i = y
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bH|32 != 117 {
		i = y
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bI|32 != 101 {
		i = y
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = bJ
	goto n
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bC|32 != 117 {
		goto x
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bD|32 != 108 {
		goto x
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bE|32 == 108 {
		bF = *(*int32)(unsafe.Add(a, _consts[72]))
		ab = bF
		goto n
	}
x:
	if aa != 84 {
		i = y
		goto b
	}
	goto w
	goto w
}
func Fn10495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, aD, aE, aF, aG, aH, f, aI, L, aJ, N, w, O, g, P, x int32
	var aK, y, b, z, Q, A, R, S, h, aL, aM, aN, aO, aP, aQ, k int32
	var aR, aS, T, aT, U, V, aU, W, aV, c, aW, l, aX, X, aY, B int32
	var C, Y, Z, aa, n, ab, o, ac, ad, p, aZ, a0, ae, a1, af, ag int32
	var a2, ah, a3, d, a4, q, a5, ai, a6, D, E, aj, ak, al, r, am int32
	var s, an, F, i, a7, a8, a9, ao, j, G, ba, bb, H, bc, bd, ap int32
	var aq, e, be, t, bf, ar, bg, I, J, as, at, au, u, av, v, aw int32
	var bh, ax, bi, ay, az, aA, bj, K, bk, bl, bm, bn, bo, bp, bq, br int32
	var aB int32
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aD) < uint32(aC) {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(aG)>>(uint(aI)%32))&1 == 0 {
		goto p
	}
	return l1 + 28
o:
	aE = Fn10496(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		return aE
	}
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = aJ + N*20
	O = w - 12
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	if g&33554431 == 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 10 {
		goto q
	}
	y = P
	b = f
	z = 0
r:
	if int32(uint32(g)>>(uint(y)%32))&1 != 0 {
		goto a
	}
	if g&29360128 == 0 {
		goto c
	}
	if y&255 != 8 {
		goto c
	}
	Q = w - 16
	if g&4194304 != 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aZ&32 != 0 {
		goto t
	}
	ah = Fn10051(m, p, 388)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if ah == 0 {
		goto c
	}
	d = ah
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if q == d {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a5&1 != 0 {
		goto u
	}
	al = q
v:
	r = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(r == d)
	if r == d {
		s = am
		goto d
	}
	if r != 0 {
		al = r
		goto v
	}
	s = am
d:
	an = s
w:
	if an != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(O)))
	if F&4096 != 0 {
		goto x
	}
y:
	if F&32768 == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a9 != 8 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[63]))
	if ao == 0 {
		goto f
	}
	j = ao
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ba == 8 {
		goto A
	}
	if G != 0 {
		aq = G
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto C
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ap != 0 {
		j = ap
		goto z
	}
f:
	aq = 0
B:
	e = aq
E:
	if e == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if t == e {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bf&1 != 0 {
		goto F
	}
	au = t
G:
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == e)
	if u == e {
		v = av
		goto g
	}
	if u != 0 {
		au = u
		goto G
	}
	v = av
g:
	aw = v
H:
	if aw != 0 {
		goto a
	}
e:
	if z != 0 {
		goto I
	}
k:
	ax = 0
	bi = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	if ay == ax {
		K = ax
		goto l
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if aA == az {
		K = az
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	K = int32(uint32(bj) >> 31)
l:
	bk = Fn10064(m, F, b, K, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto a
	}
m:
	Fn10062(m, L, w-20, N, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = br
J:
	return aB
a:
	aB = l1 + 28
	goto J
q:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = aK
	b = x + 8
	z = x
	goto r
K:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	bo = Fn10076(m, A, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto a
	}
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g&524288 != 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R == 0 {
		goto c
	}
	S = A + 4
	h = S
L:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	if aL&8 != 0 {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&32 != 0 {
		goto N
	}
	W = Fn10051(m, k, 388)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if W == 0 {
		goto h
	}
	c = W
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if l == c {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aX&1 != 0 {
		goto O
	}
	aa = l
P:
	n = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(n == c)
	if n == c {
		o = ab
		goto i
	}
	if n != 0 {
		aa = n
		goto P
	}
	o = ab
i:
	ac = o
Q:
	if ac != 0 {
		goto a
	}
h:
	ad = h + 8
	if uint32(ad) < uint32(S+R<<3) {
		h = ad
		goto L
	}
	goto c
M:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = Fn10076(m, aM, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto h
	}
	goto a
N:
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(int32(uint32(T-1)>>2)) < uint32(aS) {
		goto R
	}
S:
	V = Fn10043(m, k, 0, 128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if V != 0 {
		c = V
		goto n
	}
	goto h
R:
	aT = *(*int32)(unsafe.Add(a, _consts[58]))
	U = *(*int32)(unsafe.Add(a, uint32(aT+T)))
	if U != 0 {
		c = U
		goto n
	}
	goto S
O:
	X = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if X == 0 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+288))
	B = aY
	C = X - 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(Y == c)
	if Y == c {
		o = Z
		goto i
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto U
	}
	o = Z
	goto i
T:
	ac = 0
	goto Q
t:
	a0 = *(*int32)(unsafe.Add(a, _consts[73]))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ae-1)>>2)) < uint32(a0) {
		goto V
	}
W:
	ag = Fn10043(m, p, 0, 128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if ag != 0 {
		d = ag
		goto j
	}
	goto c
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	af = *(*int32)(unsafe.Add(a, uint32(a1+ae)))
	if af != 0 {
		d = af
		goto j
	}
	goto W
u:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ai == 0 {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	D = a6
	E = ai - 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = base.B2i32(aj == d)
	if aj == d {
		s = ak
		goto d
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto Y
	}
	s = ak
	goto d
X:
	an = 0
	goto w
x:
	i = 0
	a7 = Fn9632(m, b, i, i, i, i, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 != 0 {
		goto a
	}
	goto y
A:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = bb
	goto E
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bc != 1 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bd != 0 {
		goto f
	}
	goto D
F:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ar == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+288))
	I = bg
	J = ar - 1
aa:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	at = base.B2i32(as == e)
	if as == e {
		v = at
		goto g
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto aa
	}
	v = at
	goto g
Z:
	aw = 0
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bh != 0 {
		goto m
	}
	goto k
	goto k
}
func Fn10559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, f, d, O, j, q, r, P, h, k, s, t, u, v, g, e int32
	var Q, w, R, S, T, U, b, x, V, W, X, Y, Z, aa, ab, i int32
	var ac, ad, ae, y, af, ag, z, ah, ai, aj, ak, A, al, am, an, ao int32
	var ap, aq, B, l, C, D, ar, E, F, as, at, G, au, H, av, aw int32
	var ax, n, ay, az, aA, o, aB, I, aC, J, aD, aE, aF int32
	var c, K, p, L float64
	_, _, _, _ = W, ai, ao, ay
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + O
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 12 {
		goto j
	}
	h = j
	k = q
k:
	s = k & 255
	if s != 7 {
		goto l
	}
	g = h
m:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) < 2 {
		goto n
	}
	w = Fn11286(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		b = w
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	b = U
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto o
	}
	z = d
p:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = Fn11316(m, b, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aB == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aF + 28
j:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	h = r
	k = P
	goto k
c:
	ay = Fn11319(m, b, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	C = l & 255
	if C != 8 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au == 1 {
		goto r
	}
	H = 0
s:
	av = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	m.T0[aw].(func(*base.Module, int32, int32))(m, G, d+H)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	if s != 10 {
		B = h
		l = k
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v != 7 {
		B = u
		l = v
		goto g
	}
	g = u
	goto m
n:
	b = e
	goto e
a:
	return 0
t:
	Fn10560(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	Fn11872(m, 2, 9243495, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = Fn11319(m, b, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	switch x - 1 {
	case 0:
	case 1:
		n = 0
		goto c
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		goto t
	case 8:
		goto u
	}
	z = 25643204
	goto p
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 == 0 {
		goto y
	}
z:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto A
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		goto d
	}
	Fn11652(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto i
	}
	Fn11322(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	n = 1
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = Fn11319(m, b, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	goto z
A:
	Fn11653(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	goto h
B:
	Fn11653(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), K)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	L = p
D:
	i = base.I32_trunc_sat_f64_u(L)
	goto h
C:
	L = base.F64_add(base.F64_ceil(p), K)
	goto D
i:
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	if ag == 0 {
		n = i
		goto c
	}
	goto b
q:
	if C == 6 {
		goto E
	}
	E = l & 255
	if 3 <= uint32(E) {
		goto F
	}
	if E != 2 {
		goto b
	}
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
E:
	D = 0
	Fn11878(m, D, 8508176, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
F:
	F = 0
	Fn11878(m, F, 8840908, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
r:
	H = 16
	goto s
}
func Fn10627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, p, X, Y, b, q, Z, j, D, E, aa, F, d, ab, e int32
	var ac, r, f, ad, c, G, H, ae, s, af, ag, ah, ai, aj, t, ak int32
	var u, al, I, am, an, ao, ap, J, aq, g, K, ar, L, as, v, i int32
	var w, N, at, O, x, P, k, l, au, Q, av, aw, R, y, S, z int32
	var n, T, ax, ay, A, az, aA, aB, h, aC, aD, o, aE, aF, aG, aH int32
	var aI, B, U, C, aJ, aK, aL, aM, aN int32
	var aO int64
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + Y
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 8 {
		goto l
	}
	F = j
m:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = X + p&-4
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == ac {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	A = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, T, 1, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if A == 0 {
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aI != 15 {
		B = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = m.G0
	m.G0 = aN + 32
	return aM + 28
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10322(m, j, q, l1, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
l:
	if D != 10 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aa != 8 {
		goto f
	}
	F = E + 8
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= r {
		goto p
	}
	if 0 < r {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(K) {
		goto q
	}
	v = g
r:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w+(N|at)<<2)))
	if O == -1 {
		goto s
	}
	x = O + w
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P == i {
		z = x
		goto g
	}
	k = x
	l = P
t:
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if au != N {
		goto d
	}
	if l == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != av {
		goto d
	}
	aw = Fn28009(m, l+16, i+16, Q)
	a = m.M
	if aw == 0 {
		z = k
		goto g
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R == -1 {
		goto u
	}
	y = R + w
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S != i {
		k = y
		l = S
		goto t
	}
	z = y
g:
	n = z
h:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
p:
	f = r + d
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&7296 == 0 {
		goto i
	}
	if G&128 == 0 {
		goto v
	}
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 8 {
		goto x
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&128 != 0 {
		goto y
	}
	Fn10071(m, c, 8405036)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
i:
	J = p & 3
	if J == 0 {
		goto a
	}
	Fn10104(m, b, f, c, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
v:
	H = *(*int32)(unsafe.Add(a, _consts[74]))
	if H == 0 {
		goto A
	}
	s = H
B:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == af {
		goto C
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ag&8 == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aj = Fn11551(m, ai, s)
	a = m.M
	t = aj
j:
	if t != 0 {
		goto i
	}
	goto w
A:
	ae = Fn10033(m)
	a = m.M
	s = ae
	goto B
C:
	t = 1
	goto j
D:
	t = 0
	goto j
x:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if I&65280 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	goto a
y:
	Fn10069(m, c)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto z
	}
b:
	return 0
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ar&64 == 0 {
		goto E
	}
F:
	L = Fn11286(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	v = L
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = K - 1
	goto F
s:
	n = 0
	goto h
u:
	n = 0
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	U = p & 3
	if U == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if aJ&33554431 == 0 {
		goto a
	}
	Fn10104(m, b, B, C, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	h = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, T, 1, e, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if b == h {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	if aH == 0 {
		B = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE != 1 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	Fn9486(m, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, aa, ab, ac, ad, y, z, ae, af, k, ag, ah, l, ai, A, aj int32
	var B, ak, al, am, an, ao, b, ap, n, aq, C, ar, as, o, at, D int32
	var au, E, av, aw, ax, F, G, ay, az, aA, aB, c, aC, aD, aE, aF int32
	var p, aG, H, aH, I, aI, aJ, aK, aL, q, aM, aN, J, aO, aP, r int32
	var aQ, K, aR, L, aS, aT, aU, aV, N, O, f, aW, P, aX, s, t int32
	var Q, R, S, g, T, h, U, aY, u, i, j, aZ, V, a0, a1, W int32
	var X, Y, v, a2, w, a3, a4, d, Z, a5, a6, a7, e, a8 int32
	x = 0
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	if y == 0 {
		goto l
	}
	b = y
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aq != 6 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if G != 0 {
		goto o
	}
	aA = Fn11584(m, b, F, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
p:
	if c == 0 {
		goto q
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto r
	}
	J = q
s:
	if J != 0 {
		goto d
	}
	Fn10117(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aQ == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aR - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&16 != 0 {
		u = b
		i = x
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aV != 8 {
		goto g
	}
	N = 776
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if b == f {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aW&1 != 0 {
		goto u
	}
	S = f
v:
	g = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(g == b)
	if g == b {
		h = T
		goto c
	}
	if g != 0 {
		S = g
		goto v
	}
	h = T
c:
	U = h
w:
	if U == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aY
	i = N
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = j + aZ + 3
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 != 1 {
		goto x
	}
	Y = V
y:
	v = Y << 4
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(a2-w) < uint32(v) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = w + v
	d = w
	Z = i
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a5
	e = l1 + 28
b:
	a8 = m.G0
	m.G0 = a8 + 32
	return e
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = Fn10055(m, ae, af, 512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if k == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = k
	b = k
	goto m
a:
	return 0
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = am
	goto b
n:
	C = 0
	Fn11878(m, C, 8758102, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if at == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ax
	goto b
o:
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, b, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = ay
	goto p
q:
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
	if aC == 0 {
		goto C
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aG == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aH - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aK
	goto b
C:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10091(m, b, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
r:
	aM = *(*int32)(unsafe.Add(a, _consts[58]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+q)))
	J = aN
	goto s
g:
	Fn10092(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a7
	goto b
t:
	u = O
	i = N
	goto f
u:
	P = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if P == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+288))
	s = aX
	t = P - 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(Q == b)
	if Q == b {
		h = R
		goto c
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto F
	}
	h = R
	goto c
E:
	U = 0
	goto w
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(j) {
		goto G
	}
	X = j
H:
	Y = a1 + V - X
	goto y
G:
	X = W
	goto H
z:
	a3 = Fn10060(m, v)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = a3
	Z = i | 262144
	goto A
}
func Fn10794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, k, V, W, w, X, e, d, Y, Z, aa, ab, ac, l, x, ad int32
	var ae, n, o, af, y, p, z, h, i, ag, A, ah, ai, B, q, C int32
	var r, f, aj, ak, D, al, am, s, an, E, ao, F, ap, aq, ar, as int32
	var at, j, au, G, av, aw, H, b, I, ax, ay, az, J, K, t, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, g, aK, aL, L, aM, N int32
	var aN, aO, O, P, aP, aQ, aR, Q, R, aS, S, aT, aU, u int32
	var v, aV, T float64
	_, _, _, _ = aa, ad, aN, aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if V == 6 {
		goto l
	}
	w = Fn11655(m, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = w
	d = w
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Y&10 != 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if Z&16 == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = ac
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto r
	}
	n = x
s:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(o+(af|n)<<2)))
	if y == -1 {
		goto t
	}
	p = y + o
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z == d {
		r = p
		goto f
	}
	h = p
	i = z
u:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ag != n {
		goto d
	}
	if i == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != ah {
		goto d
	}
	ai = Fn28009(m, i+16, d+16, A)
	a = m.M
	if ai == 0 {
		r = h
		goto f
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto v
	}
	q = B + o
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C != d {
		h = q
		i = C
		goto u
	}
	r = q
f:
	f = r
g:
	if e == 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	D = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if an == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	if f == 0 {
		goto w
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as == 12 {
		goto x
	}
	j = f
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if au&1 == 0 {
		goto z
	}
	b = j
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(I != 10) == 0 {
		goto B
	}
	switch I - 3 {
	case 0:
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
	}
I:
	c = 0
a:
	g = c ^ 1
i:
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	if aK != 0 {
		goto J
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L != 18 {
		goto K
	}
	if g&1 != 0 {
		goto L
	}
	aN = 25493620
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	O = aO - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if O == 0 {
		goto M
	}
N:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aP == 1 {
		S = P
		goto j
	}
	u = P
k:
	return u
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	d = W
	goto m
b:
	return 0
n:
	l = 25638224
	goto q
o:
	aa = Fn10057(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto p
r:
	ad = Fn11774(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ae
	goto s
t:
	f = 0
	goto g
v:
	f = 0
	goto g
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = ar
	goto i
x:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	j = at
	goto y
z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 10 {
		goto O
	}
	H = G
P:
	g = base.B2i32(1 < uint32(H&255))
	goto i
O:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	H = aw
	goto P
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ax + 8
	goto A
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	c = base.B2i32(aJ != 0)
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if aF == 3283 {
		goto Q
	}
	aG = Fn11669(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = aG
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	c = base.B2i32(aC != 0)
	goto a
c:
	c = 1
	goto a
E:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 1 < uint32(K) {
		goto c
	}
	t = 0
	if K == t {
		c = t
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aA == 48 {
		c = t
		goto a
	}
	goto c
D:
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(v, v) != 0 {
		goto R
	}
	T = v
S:
	if base.F64_ne(T, float64(0)) != 0 {
		goto c
	}
	goto I
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(ay != 0)
	goto a
R:
	Fn11645(m, 18)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)))
	T = aV
	goto S
Q:
	c = 1
	goto a
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aL
j:
	aT = Fn10127(m, l0, S)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	u = aT
	goto k
T:
	if g&1 == 0 {
		goto U
	}
	aQ = 25493620
	aR = *(*int32)(unsafe.Add(a, _consts[77]))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Q == 0 {
		goto V
	}
W:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aS != 1 {
		u = R
		goto k
	}
	S = R
	goto j
K:
	if L == 34 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto X
	}
	N = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = N
	return l1 + 28
X:
	N = 3
	goto Y
L:
	return l1 + 56
M:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto N
U:
	return l1 + 56
V:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto W
}
func Fn10941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, E, F, G, H, I, e, o, J, K, L, c, p, N, O int32
	var g, P, q, Q, r, R, S, d, T, U, s, V, h, W, t, X int32
	var u, Y, Z, f, i, aa, v, ab, ac, j, ad, w, ae, x, af, ag int32
	var ah, k, l, ai, y, aj, ak, n, al, z, am, A, an, ao, ap, B int32
	var aq, ar, as, C int32
	var at, au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if D&2 != 0 {
		goto f
	}
	Fn11805(m, b+56)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if K&16 != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&255 == 10 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ah
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if y&65280 != 0 {
		goto i
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ap != 4 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B <= aq {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
f:
	E = Fn10932(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return E
	}
a:
	return 0
g:
	if o&255 == 12 {
		goto m
	}
	c = e
n:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N == 1 {
		goto o
	}
	if p&255 != 10 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if W == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	c = L
	goto n
p:
	d = Fn9465(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
	goto r
o:
	if p&255 == 10 {
		goto q
	}
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if q&65280 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto e
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if v&65280 != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	goto t
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	goto j
k:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1
	goto l
}
func Fn11049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, D, E, r, d, g, h, F, G, i, H, I, J, b, e int32
	var j, k, K, L, l, N, O, P, c, Q, R, S, n, T, s, U int32
	var t, V, W, X, Y, o, Z, u, aa, v, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, p, ak, w, al, x, am, an, ao, ap, aq, ar, q, as int32
	var y, at, z, au, av, aw, ax, A, ay, az, aA, B, aB int32
	_ = aw
	f = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto k
	}
	switch g - 1 {
	case 0:
		goto l
	default:
		b = f
	case 7:
		goto m
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto n
	}
	switch j - 1 {
	case 0:
		goto o
	default:
		c = f
	case 7:
		goto p
	}
b:
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
	if Q != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[79]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, r, b, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ai&6 == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ak == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	x = al - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ao&6 == 0 {
		goto g
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aq&6 == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if as == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	z = at - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
d:
	aw = 25493620
	ax = *(*int32)(unsafe.Add(a, _consts[77]))
	A = ax - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = A
	if A == 0 {
		goto r
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ay == 1 {
		goto t
	}
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aA + 28
u:
	aB = m.G0
	m.G0 = aB + 32
	return B
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 2 {
		goto v
	}
	h = l0 + d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F != 10 {
		b = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	b = G + 8
	goto a
v:
	b = l0 + d
	goto a
m:
	i = l0 + d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch H {
	case 0:
		goto w
	default:
		b = i
		goto a
	case 10:
		goto x
	}
l:
	b = d
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	b = J + 8
	goto a
w:
	Fn10105(m, d, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
n:
	if j == 2 {
		goto y
	}
	k = l0 + e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 10 {
		c = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	c = L + 8
	goto b
y:
	c = l0 + e
	goto b
p:
	l = l0 + e
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch N {
	case 0:
		goto z
	default:
		c = l
		goto b
	case 10:
		goto A
	}
o:
	c = e
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	c = P + 8
	goto b
z:
	Fn10105(m, e, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	c = 25638056
	goto b
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R&6 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if T == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if X&6 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Z == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = ad
	goto u
r:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
t:
	Fn10114(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	goto i
	goto i
}
func Fn11215(m *base.Module, l0 int32) {
	a := m.M
	var F, G, H, i, q, r, I, j, J, K, c, s, L, t, u, N int32
	var O, P, Q, R, S, T, U, d, V, v, w, x, W, e, y, z int32
	var f, g, X, A, k, h, Y, Z, l, aa, B, ab, ac, n, ad, C int32
	var ae, o, af, ag, p, ah, b, ai, aj, D, E, ak, al, am int32
	_, _ = N, ak
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if H == 0 {
		goto i
	}
d:
	am = m.G0
	m.G0 = am + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if P != 1 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if Q&1 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	T = m.T0[S].(func(*base.Module) int32)(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 100 <= T {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	e = W
l:
	if 999999999 < uint32(e) {
		goto b
	}
	y = 999990000
	if uint32(y) <= uint32(e) {
		goto m
	}
	z = e
n:
	f = z + 10000
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(f) <= uint32(g) {
		l = f
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	A = 131072
	if uint32(g) < uint32(A) {
		goto o
	}
	k = g + A
p:
	if 1073741824 <= uint32(k) {
		goto q
	}
	h = k
r:
	Y = Fn9497(m, X, h<<2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = h
	*(*int32)(unsafe.Add(a, _consts[82])) = Y
	if uint32(h) < uint32(f) {
		goto b
	}
	l = f
f:
	*(*int32)(unsafe.Add(a, _consts[85])) = l
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(ac) {
		goto c
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if n != 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	af = *(*int32)(unsafe.Add(a, _consts[89]))
	if o != af {
		goto u
	}
	Fn11216(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	if p == ah {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = p + 1
	b = p
g:
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(ai+b<<2))) = l0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 524288
	if uint32(D) <= uint32(b) {
		goto v
	}
	E = b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj&1023 | E<<10 - 1073741824
	ak = 25641992
	al = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = al + 1
c:
	goto d
i:
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	if i != 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(J) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = j + 1
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	c = j
	s = K
y:
	*(*int32)(unsafe.Add(a, uint32(s+c<<2))) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 524288
	if uint32(t) <= uint32(c) {
		goto z
	}
	u = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L&1023 | u<<10 - 1073741824
	N = 25641992
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = O + 1
	goto d
x:
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	r = 2
	I = *(*int32)(unsafe.Add(a, uint32(q+i<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, _consts[81])) = int32(uint32(I) >> (uint(r) % 32))
	c = i
	s = q
	goto y
z:
	u = c&524287 | t
	goto A
a:
	return
k:
	d = *(*int32)(unsafe.Add(a, _consts[85]))
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(d) <= uint32(V) {
		e = d
		goto l
	}
	if uint32(d) < 10002 {
		goto b
	}
	v = 10001
	w = d - 10000
	if uint32(w) <= uint32(v) {
		goto B
	}
	x = w
C:
	l = x
	goto f
B:
	x = v
	goto C
m:
	z = y
	goto n
o:
	k = g << 1
	goto p
q:
	h = 1073741824
	goto r
s:
	Fn11804(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
t:
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	C = 2
	ae = *(*int32)(unsafe.Add(a, uint32(ad+n<<(uint(C)%32))))
	*(*int32)(unsafe.Add(a, _consts[81])) = int32(uint32(ae) >> (uint(C) % 32))
	b = n
	goto g
u:
	*(*int32)(unsafe.Add(a, _consts[84])) = o + 1
	b = o
	goto g
v:
	E = b&524287 | D
	goto w
}
func Fn11311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, f, D, E, F, G, H, I, d, J, K, L, N, O int32
	var P, Q, h, R, S, o, T, p, U, c, V, W, q, X, r, s int32
	var t, i, u, Y, Z, aa, ab, v, w, x, g, ac, y, ad, ae, af int32
	var z, A, ag, ah, j, B, C, ai, aj, k, ak int32
	var e, al, am int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != -2147483648 {
		goto h
	}
	b = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto j
	}
	if n&8 != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y) < uint32(Z) {
		goto b
	}
	aa = Fn11295(m, l0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		j = -1
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = v * 24
	g = w + x
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = (ac | b) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(w+y)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = x
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if af <= b {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + 1
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = al
	j = g
d:
	return j
h:
	b = l
	goto i
c:
	B = 1
	C = b + B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + B
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aj + b<<4
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(k))) = am
	return k
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) <= uint32(int32(uint32(f)>>1)) {
		goto e
	}
	E = Fn11267(m, l0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto c
	}
	j = -1
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) <= uint32(G) {
		goto n
	}
o:
	H = Fn11274(m, l0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	return -1
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto o
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(d) {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&128 != 0 {
		goto q
	}
	if d == 8 {
		goto r
	}
	q = Fn9502(m, d<<5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto f
	}
	return -1
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 != 0 {
		goto s
	}
	if d == 8 {
		goto t
	}
	P = Fn9502(m, d<<4|8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
g:
	if h == 0 {
		goto u
	}
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = h - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(o-8))) = -1
	goto c
s:
	K = Fn9441(m, d<<4|8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto g
t:
	N = Fn9502(m, 136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto g
u:
	return -1
f:
	s = 0
	t = s - d<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = d << 3
	u = r + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if i == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), i)
	goto b
q:
	p = Fn9441(m, d<<5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		r = p
		goto f
	}
	return -1
r:
	c = Fn9502(m, 256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
		W = 16
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
		e = -1
		*(*int64)(unsafe.Add(a, uint32(c))) = e
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
		goto b
	}
	return -1
l:
	z = b + 1
	if z < b {
		goto v
	}
	A = z
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	goto m
v:
	A = 2147483647
	goto w
}
func Fn11919(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, d, r, aB, aC, s, e, aD, aE, N, aF, O, t, aG, aH int32
	var aI, P, aJ, Q, R, aK, aL, aM, aN, aO, aP, S, T, u, v, w int32
	var g, aQ, x, U, y, aR, z, aS, aT, V, aU, l, W, X, Y, A int32
	var aV, aW, aX, Z, aY, aa, ab, aZ, a0, ac, B, ad, C, ae, D, E int32
	var af, F, a1, G, a2, a3, ag, a4, ah, n, ai, a5, aj, f, a6, ak int32
	var al, a7, a8, H, h, am, o, p, an, ao, ap, i, q, aq, ar, as int32
	var a9, at, ba, I, J, au, bb, av, aw, bc, K, bd, ax, be, L, j int32
	var bf, k, bg, bh, ay, bi, c int32
	var az int64
	_, _, _, _, _ = aD, aH, aS, aW, a2
	aA = m.G0
	b = aA - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	r = 1
	if d == 0 {
		c = r
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aB&1 != 0 {
		c = r
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	if aC != 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	if s != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aN = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn11920(m, b+16, aM, aN, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	Fn11921(m, b+16, 0, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = b + 12
	if S != 0 {
		goto i
	}
	T = l0 + 24
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	if v != 0 {
		goto m
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = af + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(F) < uint32(a1) {
		ah = E
		n = F
		ai = af
		goto p
	}
	G = F
q:
	a2 = Fn11745(m, b+16, G, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	n = G
	ai = a4
p:
	a5 = 2573
	*(*uint16)(unsafe.Add(a, uint32(ah+ai)+16)) = uint16(a5)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = n
	f = n
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = 0
	al = Fn12025(m, a6, aj+n+16-f, f, ak)
	a = m.M
	if al < ak {
		goto s
	}
	L = f - al
t:
	if 0 < L {
		f = L
		goto r
	}
	j = 1
u:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+46)) = uint8(bf)
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		c = j
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bg&64 != 0 {
		c = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = bh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		c = j
		goto b
	}
	Fn9443(m, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 32
	return c
g:
	e = Fn28022(m, s)
	a = m.M
	aD = Fn11745(m, b+16, e, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e != 0 {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = e
	t = e + 2
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aG) <= uint32(t) {
		goto x
	}
	Q = O
	R = e
y:
	aK = 2573
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = t
	goto h
a:
	return 0
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	base.MemoryCopy(m, N+aF+16, s, e)
	goto w
x:
	aH = Fn11745(m, b+16, t, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aJ
	goto y
i:
	T = S
	goto j
k:
	v = u + 8
	goto l
m:
	w = v
z:
	g = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if g != 0 {
		goto A
	}
B:
	ac = b + 12
	if ac != 0 {
		goto C
	}
	B = l0 + 24
D:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto F
	}
	ae = 0
G:
	D = ae
H:
	if D != 0 {
		w = D
		goto z
	}
	goto n
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x != 0 {
		goto I
	}
	z = g
J:
	aS = Fn11745(m, b+16, z, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = z
	W = V
	X = aU
K:
	if g != 0 {
		goto L
	}
M:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	A = l + 2
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aV) <= uint32(A) {
		goto N
	}
	aa = l
	ab = Y
O:
	aZ = 2573
	*(*uint16)(unsafe.Add(a, uint32(aa+ab)+16)) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = A
	goto B
I:
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = U + g
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(y) < uint32(aR) {
		l = y
		W = x
		X = U
		goto K
	}
	z = y
	goto J
L:
	base.MemoryCopy(m, W+X+16, aQ, g)
	goto M
N:
	aW = Fn11745(m, b+16, A, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aY
	ab = Z
	goto O
C:
	B = ac
	goto D
E:
	D = 0
	goto H
F:
	ae = C + 8
	goto G
o:
	G = 2
	goto q
s:
	a7 = *(*int32)(unsafe.Add(a, _consts[94]))
	if a7 != 6 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	H = b + 24
	h = 1
	am = 10000
	o = H
	p = 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= an {
		goto Q
	}
	if uint32(p) < uint32(h) {
		goto d
	}
R:
	bc = Fn12033(m, H, h, am)
	a = m.M
	K = bc
e:
	if K <= 0 {
		goto c
	}
	bd = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < bd {
		L = f
		goto t
	}
c:
	if f != 0 {
		goto S
	}
	ax = 1
T:
	Fn8950(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = ax
	goto u
d:
	o = o + 8
	p = p + 1
	goto P
f:
	if ao == ap {
		goto R
	}
	i = Fn28044(m, 8)
	a = m.M
	if i != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	K = -1
	goto e
Q:
	ao = Fn12040(m, an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(h) <= uint32(p) {
		goto f
	}
	if ao != ap {
		goto f
	}
	goto d
U:
	q = 0
	aq = h
V:
	ar = q + i
	az = *(*int64)(unsafe.Add(a, uint32(H+q)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = az
	as = base.I32_wrap_i64(az)
	if 0 <= as {
		goto W
	}
X:
	at = aq - 1
	if at != 0 {
		q = q + 8
		aq = at
		goto V
	}
	ba = Fn12033(m, i, h, am)
	a = m.M
	I = i + 6
	J = b + 30
	au = 1
Y:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(bb)
	av = 8
	aw = au - 1
	if aw != 0 {
		I = I + av
		J = J + av
		au = aw
		goto Y
	}
	Fn28045(m, i)
	a = m.M
	K = ba
	goto e
W:
	a9 = Fn12040(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto X
S:
	ax = 3
	goto T
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aj, ak, al, am, an, ao, N, r, O, ap, k, s, t, u, aq, ar int32
	var P, as, Q, R, S, v, at, au, T, av, aw, w, ax, c, ay, U int32
	var x, y, az, V, z, aA, W, l, f, A, X, d, Y, Z, aB, g int32
	var aC, aa, B, C, aD, ab, D, aE, ac, n, h, ad, ae, af, E, i int32
	var ag, aF, b, aG, aH, ah, aI, aJ, aK, F, aL, aM, ai, G, aN, aO int32
	var o, j, p, H, aP, aQ, q, I, J, aR, aS, K, e, aT int32
	var L int64
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < 0 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[95]))
	if an == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	if ao <= 0 {
		goto g
	}
	N = 0
	r = N
	O = N
q:
	ap = *(*int32)(unsafe.Add(a, _consts[95]))
	k = *(*int32)(unsafe.Add(a, uint32(ap+r)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 != s {
		goto r
	}
s:
	S = 0
t:
	v = S
h:
	if v != 0 {
		goto i
	}
	if l2&1 != 0 {
		goto u
	}
v:
	if l2&2 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if au != 0 {
		goto j
	}
i:
	T = O + 1
	av = *(*int32)(unsafe.Add(a, _consts[96]))
	if T < av {
		r = r + 4
		O = T
		goto q
	}
g:
	aw = Fn28030(m, l1, 9216729)
	a = m.M
	if aw != 0 {
		goto w
	}
	w = 0
	if l2&1 != 0 {
		goto x
	}
	d = w
	Y = w
y:
	Z = 2
	if l2&Z != 0 {
		goto z
	}
	i = 0
	ag = w
A:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	b = m.T0[aF].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	aH = *(*int32)(unsafe.Add(a, _consts[97]))
	ah = m.T0[aH].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8785
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	e = 0
b:
	aT = m.G0
	m.G0 = aT + 32
	return e
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	al = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l0, l2, l5)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		e = al
		goto b
	}
a:
	return 0
f:
	e = K
	goto b
l:
	if q == 0 {
		K = I
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != -1 {
		goto B
	}
C:
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aR].(func(*base.Module, int32))(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = I
	goto b
c:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != -1 {
		goto D
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aP].(func(*base.Module, int32))(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = o
	I = p
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	e = 0
	goto b
r:
	if l1 == 0 {
		goto F
	}
	if s == 0 {
		goto G
	}
	t = l1
	u = s
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[98]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[98]))))
	Q = ar - as
	if Q != 0 {
		S = Q
		goto t
	}
	R = 1
	if P != 0 {
		t = t + R
		u = u + R
		goto H
	}
	goto s
F:
	v = -1
	goto h
G:
	v = 1
	goto h
u:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at == 0 {
		goto i
	}
	goto v
w:
	e = 32
	goto b
x:
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	c = m.T0[ax].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	U = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = Fn27877(m, 9165880)
	a = m.M
	if x == U {
		goto m
	}
	y = Fn27877(m, l1)
	a = m.M
	if y == -1 {
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[99]))))
	if uint32(az) < 216 {
		goto J
	}
m:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	f = -1
d:
	if f == -1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	d = c
	Y = 8784
	goto y
I:
	e = 2
	goto b
J:
	V = 1
	z = x<<(uint(V)%32) | y<<16 | V
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[99]))))
	W = aA - 202
	if 8 < uint32(W) {
		goto L
	}
	if int32(1)<<(uint(W)%32)&263 == 0 {
		goto M
	}
	l = Fn28044(m, 8)
	a = m.M
	if l == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	f = l
	goto d
L:
	f = z
	goto d
M:
	f = z
	goto d
N:
	f = -1
	goto d
K:
	A = 0
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	if X == 28 {
		goto O
	}
	if X == 48 {
		goto P
	}
	o = A
	j = c
	p = 116
	goto c
O:
	o = A
	j = c
	p = 32
	goto c
P:
	o = A
	j = c
	p = 2
	goto c
z:
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	g = m.T0[aB].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if g != 0 {
		goto Q
	}
	E = Z
R:
	if d != 0 {
		o = g
		j = d
		p = E
		goto c
	}
	q = g
	I = E
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	i = g
	ag = 8784
	goto A
Q:
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	B = Fn27877(m, l1)
	a = m.M
	if B == aa {
		goto n
	}
	C = Fn27877(m, 9165880)
	a = m.M
	if C == -1 {
		goto n
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))))
	if uint32(aD) < 216 {
		goto T
	}
n:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	h = -1
e:
	if h != -1 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	if ad == 48 {
		goto U
	}
	ae = 116
V:
	if ad == 28 {
		goto W
	}
	af = ae
X:
	E = af
	goto R
T:
	ab = 1
	D = B<<(uint(ab)%32) | C<<16 | ab
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[99]))))
	ac = aE - 202
	if 8 < uint32(ac) {
		goto Y
	}
	if int32(1)<<(uint(ac)%32)&263 == 0 {
		goto Z
	}
	n = Fn28044(m, 8)
	a = m.M
	if n == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	h = n
	goto e
Y:
	h = D
	goto e
Z:
	h = D
	goto e
aa:
	h = -1
	goto e
U:
	ae = 2
	goto V
W:
	af = 32
	goto X
k:
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d != 0 {
		goto ab
	}
ac:
	ai = 2
	if i == 0 {
		K = ai
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != -1 {
		goto ad
	}
ae:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aN].(func(*base.Module, int32))(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = ai
	goto f
ab:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != -1 {
		goto af
	}
ag:
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ac
af:
	if F&1 == 0 {
		goto ah
	}
ai:
	goto ag
ah:
	Fn28045(m, F)
	a = m.M
	goto ai
ad:
	if G&1 == 0 {
		goto aj
	}
ak:
	goto ae
aj:
	Fn28045(m, G)
	a = m.M
	goto ak
D:
	if H&1 == 0 {
		goto al
	}
am:
	goto E
al:
	Fn28045(m, H)
	a = m.M
	goto am
B:
	if J&1 == 0 {
		goto an
	}
ao:
	goto C
an:
	Fn28045(m, J)
	a = m.M
	goto ao
}
func Fn12409(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var W, d, X, A, Y, Z, B, aa, ab, e, ac, C, a, D, o, E int32
	var F, p, j, ad, q, ae, af, ag, f, ah, ai, G, r, H, b, h int32
	var aj, ak, al, I, am, k, l, J, n, s, t, u, an, ao, K, ap int32
	var L, N, O, v, P, aq, ar, as, Q, at, i, au, R, S, T, w int32
	var av, U, aw, x, y, z, ax, ay, g, V, az, aA int32
	W = m.G0
	d = W - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(c, uint32(X)+52))
	if A&1 != 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+362)))
	if Y&32 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if Z != 0 {
		goto p
	}
	B = 1
q:
	aa = *(*int32)(unsafe.Add(c, uint32(l0)+512))
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+516))
	e = Fn12245(m, l1, B, aa, ab, d+44)
	c = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if e != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(c, uint32(d)+44))
	f = Fn12405(m, af, ag)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	switch f - 1524 {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		r = 2
		goto h
	default:
	}
	if f == 0 {
		goto t
	}
	if f != 1500 {
		goto g
	}
s:
	ai = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if ai != 0 {
		goto u
	}
	G = 1
v:
	r = G
h:
	switch f - 1 {
	case 0:
		goto w
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		H = 8783152
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 31:
		goto L
	case 32:
		goto M
	case 33:
		goto N
	case 35, 36:
		goto O
	case 37:
		goto P
	case 38:
		goto Q
	case 42:
		goto R
	case 43:
		goto S
	case 45:
		goto T
	case 47:
		goto U
	case 48:
		goto V
	case 49:
		goto W
	case 50:
		goto X
	case 51:
		goto Y
	case 53:
		goto Z
	case 54:
		goto aa
	case 55:
		goto ab
	case 56:
		goto ac
	case 58:
		goto ad
	case 59:
		goto ae
	case 60:
		goto af
	case 61:
		goto ag
	case 63:
		goto ah
	case 66:
		goto ai
	case 68:
		goto aj
	case 69:
		goto ak
	case 70:
		goto al
	case 72:
		goto am
	case 73:
		goto an
	case 74:
		goto ao
	case 77:
		goto ap
	case 78:
		goto aq
	case 79:
		goto ar
	case 80:
		goto as
	case 81:
		goto at
	case 82:
		goto au
	case 83:
		goto av
	case 84:
		goto aw
	case 85:
		goto ax
	case 87:
		goto ay
	case 88:
		goto az
	case 91:
		goto aA
	case 94:
		goto aB
	case 95:
		goto aC
	case 109:
		goto aD
	case 113:
		goto aE
	case 114:
		goto i
	case 115:
		goto aF
	case 116:
		goto aG
	case 117:
		goto aH
	default:
	}
	switch f - 1500 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8:
		goto aQ
	case 9:
		goto aR
	case 10:
		goto aS
	case 11:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 15:
		goto i
	case 16:
		goto aX
	case 17:
		goto aY
	case 18:
		goto aZ
	case 19:
		goto a0
	case 20:
		goto a1
	case 21:
		goto a2
	case 22:
		goto a3
	case 23:
		goto a4
	case 24:
		goto a5
	case 25:
		goto a6
	case 26:
		goto a7
	case 27:
		goto a8
	case 28:
		goto a9
	case 29:
		goto ba
	case 30:
		goto bb
	case 31:
		goto bc
	case 32:
		goto bd
	case 33:
		goto be
	case 34:
		goto bf
	case 35:
		goto bg
	case 36:
		goto bh
	case 37:
		goto bi
	case 38:
		goto bj
	case 39:
		goto bk
	case 40:
		goto bl
	case 41:
		goto bm
	case 42:
		goto bn
	case 43:
		goto bo
	case 44:
		goto bp
	case 45:
		goto bq
	case 46:
		goto br
	case 47:
		goto bs
	case 48:
		goto bt
	case 49:
		goto bu
	case 50:
		goto bv
	case 51:
		goto bw
	case 52:
		goto bx
	case 53:
		goto by
	case 54:
		goto bz
	case 55:
		goto bA
	case 56:
		goto bB
	case 57:
		goto bC
	default:
	}
x:
	H = 8849150
A:
	b = H
a:
	h = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(d))) = b
	Fn12393(m, l0, 8, f, r, h, h, h, h, 9315432, d)
	c = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
j:
	ak = *(*int32)(unsafe.Add(c, _consts[12]))
	m.T0[ak].(func(*base.Module, int32))(m, l1)
	c = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
bD:
	m.G0 = d + 48
	return
d:
	V = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	if V != 0 {
		goto bE
	}
k:
	*(*int32)(unsafe.Add(c, uint32(l0)+24)) = g
	goto bD
f:
	switch A&14 - 2 {
	case 0:
		k = 23249696
		l = 9165880
		goto e
	default:
		g = l1
		goto d
	case 2:
		goto bF
	case 4:
		goto bG
	}
t:
	I = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(c, uint32(I)+52))
	*(*int32)(unsafe.Add(c, uint32(I)+52)) = am | 16
	g = l1
	goto d
p:
	B = 5
	goto q
c:
	return
r:
	switch e - 1 {
	case 0:
		goto bH
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		C = 8783152
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 17:
		goto bP
	case 18:
		goto bQ
	case 19:
		goto bR
	case 20:
		goto bS
	case 22:
		goto bT
	case 23:
		goto bU
	case 24:
		goto bV
	case 31:
		goto bW
	case 32:
		goto bX
	case 33:
		goto bY
	case 35, 36:
		goto bZ
	case 37:
		goto b0
	case 38:
		goto b1
	case 42:
		goto b2
	case 43:
		goto b3
	case 45:
		goto b4
	case 47:
		goto b5
	case 48:
		goto b6
	case 49:
		goto b7
	case 50:
		goto b8
	case 51:
		goto b9
	case 53:
		goto ca
	case 54:
		goto cb
	case 55:
		goto cc
	case 56:
		goto cd
	case 58:
		goto ce
	case 59:
		goto cf
	case 60:
		goto cg
	case 61:
		goto ch
	case 63:
		goto ci
	case 66:
		goto cj
	case 68:
		goto ck
	case 69:
		goto cl
	case 70:
		goto cm
	case 72:
		goto cn
	case 73:
		goto co
	case 74:
		goto cp
	case 77:
		goto cq
	case 78:
		goto cr
	case 79:
		goto cs
	case 80:
		goto ct
	case 81:
		goto cu
	case 82:
		goto cv
	case 83:
		goto cw
	case 84:
		goto cx
	case 85:
		goto cy
	case 87:
		goto cz
	case 88:
		goto cA
	case 91:
		goto cB
	case 94:
		goto cC
	case 95:
		goto cD
	case 109:
		goto cE
	case 113:
		goto cF
	case 114:
		goto l
	case 115:
		goto cG
	case 116:
		goto cH
	case 117:
		goto cI
	default:
	}
	switch e - 1500 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	case 7:
		goto cQ
	case 8:
		goto cR
	case 9:
		goto cS
	case 10:
		goto cT
	case 11:
		goto cU
	case 12:
		goto cV
	case 13:
		goto cW
	case 14:
		goto cX
	case 15:
		goto l
	case 16:
		goto cY
	case 17:
		goto cZ
	case 18:
		goto c0
	case 19:
		goto c1
	case 20:
		goto c2
	case 21:
		goto c3
	case 22:
		goto c4
	case 23:
		goto c5
	case 24:
		goto c6
	case 25:
		goto c7
	case 26:
		goto c8
	case 27:
		goto c9
	case 28:
		goto da
	case 29:
		goto db
	case 30:
		goto dc
	case 31:
		goto dd
	case 32:
		goto de
	case 33:
		goto df
	case 34:
		goto dg
	case 35:
		goto dh
	case 36:
		goto di
	case 37:
		goto dj
	case 38:
		goto dk
	case 39:
		goto dl
	case 40:
		goto dm
	case 41:
		goto dn
	case 42:
		goto do
	case 43:
		goto dp
	case 44:
		goto dq
	case 45:
		goto dr
	case 46:
		goto ds
	case 47:
		goto dt
	case 48:
		goto du
	case 49:
		goto dv
	case 50:
		goto dw
	case 51:
		goto dx
	case 52:
		goto dy
	case 53:
		goto dz
	case 54:
		goto dA
	case 55:
		goto dB
	case 56:
		goto dC
	case 57:
		goto dD
	default:
	}
bI:
	C = 8849150
bL:
	a = C
b:
	D = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if D != 0 {
		goto dE
	}
	o = 1
dF:
	E = 3
	if D != 0 {
		goto dG
	}
	F = E
dH:
	if e != 32 {
		goto dI
	}
	p = F
dJ:
	if l1 == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(c, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(c, uint32(d)+32)) = a
	q = 0
	Fn12393(m, l0, o, e, p, l1, q, q, q, 9313836, d+32)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto j
dD:
	a = 8705372
	goto b
dC:
	a = 8403390
	goto b
dB:
	a = 8797792
	goto b
dA:
	a = 8797866
	goto b
dz:
	a = 8720747
	goto b
dy:
	a = 8914424
	goto b
dx:
	a = 8908609
	goto b
dw:
	a = 8484656
	goto b
dv:
	a = 8591578
	goto b
du:
	a = 8711045
	goto b
dt:
	a = 8436836
	goto b
ds:
	a = 8591656
	goto b
dr:
	a = 8591383
	goto b
dq:
	a = 8589915
	goto b
dp:
	a = 8392765
	goto b
do:
	a = 8722360
	goto b
dn:
	a = 8438022
	goto b
dm:
	a = 8511833
	goto b
dl:
	a = 8723254
	goto b
dk:
	a = 8698931
	goto b
dj:
	a = 8844622
	goto b
di:
	a = 8817127
	goto b
dh:
	a = 8899119
	goto b
dg:
	a = 8510796
	goto b
df:
	a = 8660561
	goto b
de:
	a = 8903238
	goto b
dd:
	a = 8391061
	goto b
dc:
	a = 8396221
	goto b
db:
	a = 8905222
	goto b
da:
	a = 8873814
	goto b
c9:
	a = 8875556
	goto b
c8:
	a = 8839939
	goto b
c7:
	a = 8589450
	goto b
c6:
	a = 8395835
	goto b
c5:
	a = 8873838
	goto b
c4:
	a = 8698858
	goto b
c3:
	a = 8751694
	goto b
c2:
	a = 8736943
	goto b
c1:
	a = 8533830
	goto b
c0:
	a = 8547924
	goto b
cZ:
	a = 8396347
	goto b
cY:
	a = 8589069
	goto b
cX:
	a = 8712721
	goto b
cW:
	a = 8510709
	goto b
cV:
	a = 8845017
	goto b
cU:
	a = 8510917
	goto b
cT:
	a = 8501176
	goto b
cS:
	a = 8590756
	goto b
cR:
	a = 8935961
	goto b
cQ:
	a = 8543838
	goto b
cP:
	a = 8929153
	goto b
cO:
	a = 8394606
	goto b
cN:
	a = 8849449
	goto b
cM:
	a = 8583321
	goto b
cL:
	a = 8839376
	goto b
cK:
	a = 8931064
	goto b
cJ:
	a = 8592838
	goto b
bO:
	a = 8602389
	goto b
bW:
	a = 8763428
	goto b
cH:
	a = 8392796
	goto b
cG:
	a = 8552143
	goto b
l:
	a = 8464349
	goto b
cF:
	a = 8936248
	goto b
ct:
	a = 8763089
	goto b
cE:
	a = 8751793
	goto b
cD:
	a = 8670256
	goto b
cy:
	a = 8721832
	goto b
cx:
	a = 8937337
	goto b
bK:
	a = 8464831
	goto b
bJ:
	a = 8391081
	goto b
cq:
	a = 9266922
	goto b
cr:
	a = 8827326
	goto b
bX:
	a = 9287843
	goto b
bY:
	a = 9272893
	goto b
cp:
	a = 9270200
	goto b
co:
	a = 8881637
	goto b
cg:
	a = 8908880
	goto b
bT:
	a = 9270217
	goto b
cu:
	a = 8818044
	goto b
cd:
	a = 8908325
	goto b
cc:
	a = 8918549
	goto b
ce:
	a = 8916617
	goto b
cC:
	a = 8907959
	goto b
cf:
	a = 8481290
	goto b
cI:
	a = 8481430
	goto b
cv:
	a = 8908250
	goto b
cn:
	a = 9270187
	goto b
bS:
	a = 8481369
	goto b
cb:
	a = 8908404
	goto b
ca:
	a = 8908442
	goto b
ck:
	a = 8908287
	goto b
b9:
	a = 8908364
	goto b
b8:
	a = 8661045
	goto b
cj:
	a = 8661005
	goto b
b7:
	a = 8660963
	goto b
cB:
	a = 8896529
	goto b
cw:
	a = 8918363
	goto b
b6:
	a = 8661506
	goto b
b5:
	a = 8807457
	goto b
ci:
	a = 8827872
	goto b
b4:
	a = 8826295
	goto b
cs:
	a = 9236958
	goto b
cm:
	a = 8753954
	goto b
cl:
	a = 8754105
	goto b
ch:
	a = 8460419
	goto b
b3:
	a = 8908507
	goto b
b2:
	a = 8908477
	goto b
b0:
	a = 8539076
	goto b
b1:
	a = 8908583
	goto b
cz:
	a = 8481327
	goto b
bZ:
	a = 8908554
	goto b
cA:
	a = 8626875
	goto b
bV:
	a = 9270242
	goto b
bU:
	a = 8826919
	goto b
bR:
	a = 8746451
	goto b
bQ:
	a = 8746413
	goto b
bP:
	a = 8464776
	goto b
bH:
	a = 8591181
	goto b
bN:
	a = 8784159
	goto b
bM:
	a = 8783187
	goto b
dE:
	o = 5
	goto dF
dG:
	F = 2
	goto dH
dI:
	p = E
	goto dJ
dK:
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = a
	j = 0
	Fn12393(m, l0, o, e, p, j, j, j, j, 9315432, d+16)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto j
g:
	r = 3
	goto h
u:
	G = 2
	goto v
bC:
	b = 8705372
	goto a
bB:
	b = 8403390
	goto a
bA:
	b = 8797792
	goto a
bz:
	b = 8797866
	goto a
by:
	b = 8720747
	goto a
bx:
	b = 8914424
	goto a
bw:
	b = 8908609
	goto a
bv:
	b = 8484656
	goto a
bu:
	b = 8591578
	goto a
bt:
	b = 8711045
	goto a
bs:
	b = 8436836
	goto a
br:
	b = 8591656
	goto a
bq:
	b = 8591383
	goto a
bp:
	b = 8589915
	goto a
bo:
	b = 8392765
	goto a
bn:
	b = 8722360
	goto a
bm:
	b = 8438022
	goto a
bl:
	b = 8511833
	goto a
bk:
	b = 8723254
	goto a
bj:
	b = 8698931
	goto a
bi:
	b = 8844622
	goto a
bh:
	b = 8817127
	goto a
bg:
	b = 8899119
	goto a
bf:
	b = 8510796
	goto a
be:
	b = 8660561
	goto a
bd:
	b = 8903238
	goto a
bc:
	b = 8391061
	goto a
bb:
	b = 8396221
	goto a
ba:
	b = 8905222
	goto a
a9:
	b = 8873814
	goto a
a8:
	b = 8875556
	goto a
a7:
	b = 8839939
	goto a
a6:
	b = 8589450
	goto a
a5:
	b = 8395835
	goto a
a4:
	b = 8873838
	goto a
a3:
	b = 8698858
	goto a
a2:
	b = 8751694
	goto a
a1:
	b = 8736943
	goto a
a0:
	b = 8533830
	goto a
aZ:
	b = 8547924
	goto a
aY:
	b = 8396347
	goto a
aX:
	b = 8589069
	goto a
aW:
	b = 8712721
	goto a
aV:
	b = 8510709
	goto a
aU:
	b = 8845017
	goto a
aT:
	b = 8510917
	goto a
aS:
	b = 8501176
	goto a
aR:
	b = 8590756
	goto a
aQ:
	b = 8935961
	goto a
aP:
	b = 8543838
	goto a
aO:
	b = 8929153
	goto a
aN:
	b = 8394606
	goto a
aM:
	b = 8849449
	goto a
aL:
	b = 8583321
	goto a
aK:
	b = 8839376
	goto a
aJ:
	b = 8931064
	goto a
aI:
	b = 8592838
	goto a
D:
	b = 8602389
	goto a
L:
	b = 8763428
	goto a
aG:
	b = 8392796
	goto a
aF:
	b = 8552143
	goto a
i:
	b = 8464349
	goto a
aE:
	b = 8936248
	goto a
as:
	b = 8763089
	goto a
aD:
	b = 8751793
	goto a
aC:
	b = 8670256
	goto a
ax:
	b = 8721832
	goto a
aw:
	b = 8937337
	goto a
z:
	b = 8464831
	goto a
y:
	b = 8391081
	goto a
ap:
	b = 9266922
	goto a
aq:
	b = 8827326
	goto a
M:
	b = 9287843
	goto a
N:
	b = 9272893
	goto a
ao:
	b = 9270200
	goto a
an:
	b = 8881637
	goto a
af:
	b = 8908880
	goto a
I:
	b = 9270217
	goto a
at:
	b = 8818044
	goto a
ac:
	b = 8908325
	goto a
ab:
	b = 8918549
	goto a
ad:
	b = 8916617
	goto a
aB:
	b = 8907959
	goto a
ae:
	b = 8481290
	goto a
aH:
	b = 8481430
	goto a
au:
	b = 8908250
	goto a
am:
	b = 9270187
	goto a
H:
	b = 8481369
	goto a
aa:
	b = 8908404
	goto a
Z:
	b = 8908442
	goto a
aj:
	b = 8908287
	goto a
Y:
	b = 8908364
	goto a
X:
	b = 8661045
	goto a
ai:
	b = 8661005
	goto a
W:
	b = 8660963
	goto a
aA:
	b = 8896529
	goto a
av:
	b = 8918363
	goto a
V:
	b = 8661506
	goto a
U:
	b = 8807457
	goto a
ah:
	b = 8827872
	goto a
T:
	b = 8826295
	goto a
ar:
	b = 9236958
	goto a
al:
	b = 8753954
	goto a
ak:
	b = 8754105
	goto a
ag:
	b = 8460419
	goto a
S:
	b = 8908507
	goto a
R:
	b = 8908477
	goto a
P:
	b = 8539076
	goto a
Q:
	b = 8908583
	goto a
ay:
	b = 8481327
	goto a
O:
	b = 8908554
	goto a
az:
	b = 8626875
	goto a
K:
	b = 9270242
	goto a
J:
	b = 8826919
	goto a
G:
	b = 8746451
	goto a
F:
	b = 8746413
	goto a
E:
	b = 8464776
	goto a
w:
	b = 8591181
	goto a
C:
	b = 8784159
	goto a
B:
	b = 8783187
	goto a
e:
	J = *(*int32)(unsafe.Add(c, uint32(k)))
	if J != 0 {
		goto dL
	}
dM:
	Fn12309(m, l0, 113, 9347210, l1, l)
	c = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(c, _consts[12]))
	m.T0[ar].(func(*base.Module, int32))(m, l1)
	c = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Q = Fn12689(m, l)
	c = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if Q != 0 {
		g = Q
		goto d
	}
	if l0 == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+172)) = -1
	R = 2
	*(*int32)(unsafe.Add(c, uint32(l0)+84)) = R
	*(*int32)(unsafe.Add(c, uint32(l0)+212)) = R
	S = 0
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(c, uint32(l0)+496))
	if T != 0 {
		goto dO
	}
	w = *(*int32)(unsafe.Add(c, uint32(l0)))
	av = *(*int32)(unsafe.Add(c, uint32(w)+108))
	if av != -554844497 {
		goto m
	}
	U = *(*int32)(unsafe.Add(c, uint32(w)+124))
	if U == 0 {
		goto m
	}
	x = U
	y = 0
	z = 4
n:
	ax = *(*int32)(unsafe.Add(c, uint32(l0+z)))
	Fn12269(m, x, y, ax, 1, l0+384)
	c = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	g = S
	goto d
bG:
	k = 23249728
	l = 9119054
	goto e
bF:
	k = 23249712
	l = 9114893
	goto e
dL:
	n = J
	s = k + 4
dP:
	if l1 != n {
		goto dQ
	}
dR:
	O = 0
dS:
	v = O
o:
	if v == 0 {
		g = l1
		goto d
	}
	P = *(*int32)(unsafe.Add(c, uint32(s)))
	if P != 0 {
		n = P
		s = s + 4
		goto dP
	}
	goto dM
dQ:
	if l1 == 0 {
		goto dT
	}
	if n == 0 {
		goto dU
	}
	t = l1
	u = n
dV:
	an = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	ao = int32(*(*uint8)(unsafe.Add(c, uint32(an)+uint32(_consts[98]))))
	K = int32(*(*uint8)(unsafe.Add(c, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(c, uint32(K)+uint32(_consts[98]))))
	L = ao - ap
	if L != 0 {
		O = L
		goto dS
	}
	N = 1
	if K != 0 {
		t = t + N
		u = u + N
		goto dV
	}
	goto dR
dT:
	v = -1
	goto o
dU:
	v = 1
	goto o
dN:
	i = 0
	Fn12269(m, i, i, i, 1, i)
	c = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	g = i
	goto d
dO:
	x = T
	y = 0
	z = 500
	goto n
m:
	aw = *(*int32)(unsafe.Add(c, uint32(w)+88))
	x = 0
	y = aw
	z = 4
	goto n
bE:
	az = *(*int32)(unsafe.Add(c, _consts[12]))
	m.T0[az].(func(*base.Module, int32))(m, V)
	c = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	goto k
	goto k
}
func Fn12548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, ar, as, at, au, b, e, f, h, n, A, o, B, av, O, P int32
	var Q, R, S, C, aw, T, D, ax, U, ay, E, V, W, az, X, Y int32
	var Z, F, G, H, aA, aa, c, d, g, i, p, I, q, J, aB, ab int32
	var ac, ad, ae, af, K, aC, ag, L, aD, ah, aE, N, ai, aj, aF, r int32
	var s, t, u, v, w, ak, al, am, x, an, aG, ao, j, ap, k, aq int32
	var aH, y, z, aI, aJ, aK int32
	l = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < l {
		goto o
	}
	if l1 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if au != l0 {
		goto b
	}
	b = l1
	e = l
	f = l
	h = l
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto e
	}
	A = 0
	if f <= A {
		Q = A
		R = n
		goto f
	}
	o = h
	B = A
q:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if n == av {
		goto r
	}
	P = B + 1
	if f != P {
		o = o + 8
		B = P
		goto q
	}
	S = n
s:
	C = Fn12521(m, l1, S)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	if f < e {
		goto t
	}
	if e <= 0 {
		goto u
	}
	if 268435455 < uint32(e) {
		goto c
	}
	T = 1
	D = int32(uint32(e+T)>>(uint(T)%32)) + e
v:
	ax = *(*int32)(unsafe.Add(a, _consts[100]))
	U = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, h, D<<3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	E = U
	V = D
w:
	W = E + f<<3
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(W))) = az
	X = E
	Y = V
	Z = f + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	F = X
	G = Y
	H = Z
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA != 1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa == 0 {
		goto g
	}
	c = G
	d = H
	g = F
	i = aa
z:
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == 0 {
		u = c
		v = d
		w = g
		goto h
	}
	I = 0
	if d <= I {
		ad = I
		ae = p
		goto i
	}
	q = g
	J = I
A:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if p == aB {
		goto B
	}
	ac = J + 1
	if d != ac {
		q = q + 8
		J = ac
		goto A
	}
	af = p
C:
	K = Fn12521(m, l1, af)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K == 0 {
		r = c
		s = d
		t = g
		goto d
	}
	if d < c {
		goto D
	}
	if c <= 0 {
		goto E
	}
	if 268435455 < uint32(c) {
		r = c
		s = d
		t = g
		goto d
	}
	ag = 1
	L = int32(uint32(c+ag)>>(uint(ag)%32)) + c
F:
	aD = *(*int32)(unsafe.Add(a, _consts[100]))
	ah = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, g, L<<3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ah != 0 {
		N = ah
		ai = L
		goto j
	}
	r = c
	s = d
	t = g
d:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = K
	u = r
	v = s
	w = t
h:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ak != 0 {
		c = u
		d = v
		g = w
		i = ak
		goto z
	}
	al = u
	am = v
	x = w
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an != 0 {
		goto H
	}
I:
	if l1 == b {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		z = ao
		goto l
	}
	j = b
J:
	if l1 == j {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ap != 0 {
		goto L
	}
	k = j
M:
	if l1 != k {
		goto N
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aH != 0 {
		j = k
		goto J
	}
	y = 0
n:
	if y == l1 {
		goto k
	}
	z = y
l:
	if z != 0 {
		b = z
		e = al
		f = am
		h = x
		goto p
	}
k:
	if x == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aI].(func(*base.Module, int32))(m, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	aK = m.G0
	m.G0 = aK + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = h
	G = e
	H = f
	goto y
f:
	if Q != f {
		goto e
	}
	S = R
	goto s
r:
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	Q = B
	R = O
	goto f
c:
	X = h
	Y = e
	Z = f
	goto x
a:
	return
t:
	E = h
	V = e
	goto w
u:
	D = 10
	goto v
g:
	al = G
	am = H
	x = F
	goto G
i:
	if ad != d {
		u = c
		v = d
		w = g
		goto h
	}
	af = ae
	goto C
B:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ab
	ad = J
	ae = ab
	goto i
j:
	aj = N + d<<3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = K
	aF = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF
	r = ai
	s = d + 1
	t = N
	goto d
D:
	N = g
	ai = c
	goto j
E:
	L = 10
	goto F
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG != 5 {
		z = an
		goto l
	}
	goto I
K:
	y = j
	goto n
L:
	k = ap
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aq != 0 {
		y = aq
		goto n
	}
	goto m
	goto m
}
func Fn13143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, J, b, K, L, u, N, v, O, j, w, P, Q, g, c, x int32
	var n, R, S, T, U, V, W, X, o, p, k, d, h, y, z, A int32
	var Y, Z, aa, ab, ac, q, e, ad, ae, r, B, af, ag, ah, ai, aj int32
	var ak, C, al, am, an, ao, ap, aq, l, ar, D, as, at, au, s, E int32
	var av, aw, ax, ay, az, F, aA, aB, aC, aD, aE, aF, G, aG, H, aH int32
	var aI, aJ, I, aK, t, f, aL, aM, aN, aO int32
	i = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn13006(m, b+8, l0, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn12703(m, L, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = Fn12703(m, u, 9226930)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = l2 + l3
	if 0 < j {
		goto j
	}
	I = Fn12703(m, v, 9356698)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	t = I
d:
	f = 0
	Fn12997(m, l0, 2, 1871, f, f, t, f, f, f, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aN].(func(*base.Module, int32))(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
j:
	if j == 1 {
		goto k
	}
	w = 9299787
l:
	P = Fn12689(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	g = i
m:
	c = *(*int32)(unsafe.Add(a, uint32(l4+g<<2)))
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 110 {
		goto n
	}
	n = 110
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R != 111 {
		k = n
		d = c
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if S != 116 {
		k = n
		d = c
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if T != 32 {
		k = n
		d = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn12703(m, U, 8607457)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = X
	p = c + 4
o:
	if o&255 == 42 {
		goto p
	}
	k = o
	d = p
c:
	h = 0
	y = k
q:
	z = y & 255
	if z == 0 {
		goto e
	}
	if z == 124 {
		goto e
	}
	A = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+d+A))))
	h = h + A
	y = Y
	goto q
k:
	w = 9299771
	goto l
r:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = Fn12703(m, aA, 9344396)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = Fn12709(m, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = Fn12703(m, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		t = G
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aH].(func(*base.Module, int32))(m, H)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = aJ
	goto d
b:
	F = g + 1
	if F != j {
		g = F
		goto m
	}
	goto r
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad == 0 {
		goto s
	}
	r = q + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l3 != 0 {
		goto t
	}
	if B&255 != 42 {
		goto g
	}
u:
	ai = Fn12689(m, 8389018)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = ai
v:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn12703(m, ar, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l == 0 {
		s = D
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[at].(func(*base.Module, int32))(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = D
h:
	E = Fn12703(m, s, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if e != 0 {
		goto w
	}
i:
	if j-1 <= g {
		goto b
	}
	ay = Fn12703(m, E, 9299655)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	goto b
p:
	ab = Fn12689(m, 9227881)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = p + 1
	e = ab
	goto f
n:
	o = x
	p = c
	goto o
x:
	Z = Fn12701(m, 0, d, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = h + d
	e = Z
	goto f
e:
	goto x
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = ae
	goto h
g:
	ak = Fn28022(m, r)
	a = m.M
	if g < l2 {
		goto y
	}
	C = 9158659
z:
	al = Fn12689(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn12701(m, al, r, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn12703(m, an, 8389020)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
	goto v
A:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 42 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[ag].(func(*base.Module, int32))(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	if B&255 == 42 {
		goto A
	}
	goto g
y:
	C = 8389274
	goto z
w:
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aw].(func(*base.Module, int32))(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, ab, d, ac, u, ad, A, ae, B, af, ag, h, C, D, E, F int32
	var G, v, ah, H, I, w, J, ai, x, y, K, aj, ak, al, e, L int32
	var N, O, am, P, Q, an, o, ao, p, i, R, z, S, T, U, ap int32
	var c, V, j, W, aq, X, f, ar, as, Y, at, au, k, q, av, aw int32
	var ax, Z, l, n, ay, az, aa, aA, b, aB, aC, aD, r, aE, aF, aG int32
	var s, aH, aI, aJ, aK, aL int32
	var g int64
	t = 0
	ab = m.G0
	d = ab - 32
	m.G0 = d
	if l0 == t {
		goto d
	}
	if l1 != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto l
	}
m:
	B = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = u
	G = B
	v = af
n:
	ah = *(*int32)(unsafe.Add(a, uint32(v+F<<2-8)))
	H = ah
	I = v
	w = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	J = I + w<<2
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	x = w
	y = ai
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		e = x
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj == 4 {
		e = x
		goto h
	}
	Fn13289(m, l0, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = al
h:
	if e <= 0 {
		goto q
	}
	L = 1
	N = e - L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != L {
		goto r
	}
	P = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = O + N<<2
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	o = an
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	i = *(*int32)(unsafe.Add(a, uint32(y)+24))
	R = 0
	if p == R {
		goto b
	}
	if i == 0 {
		goto b
	}
	z = Fn28022(m, i)
	a = m.M
	if z <= 0 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S == 0 {
		goto b
	}
	T = 0
	if T < z {
		goto v
	}
	U = T
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = p
	V = S
x:
	if V&255 != ap {
		goto i
	}
	if c == i {
		goto y
	}
	j = 0
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	if W != aq {
		goto i
	}
	if j == U-1 {
		goto A
	}
	if W != 0 {
		j = j + 1
		goto z
	}
	f = c
c:
	if f == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	at = Fn12688(m, Y, f-Y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = at
C:
	if k == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 4
	ay = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az - 1
	s = n
g:
	Fn13234(m, l0, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aI, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8503873
	Fn13230(m, l0, 12, 9315432, d+16)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto d
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8592135
	Fn13230(m, l0, 23, 9315432, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
E:
	Fn13289(m, l0, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto F
	}
	C = 1
	D = h - C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == C {
		H = t
		I = E
		w = 0
		goto o
	}
	F = h
	G = D
	v = E
	goto n
l:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae != 4 {
		goto E
	}
	goto m
F:
	x = h
	y = t
	goto p
q:
	o = 0
	goto t
r:
	am = *(*int32)(unsafe.Add(a, uint32(O+e<<2-8)))
	P = am
	goto s
b:
	f = R
	goto c
u:
	f = p
	goto c
v:
	U = z
	goto w
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X != 0 {
		c = c + 1
		V = X
		goto x
	}
	goto b
y:
	f = c
	goto c
A:
	f = c
	goto c
B:
	ar = Fn12689(m, 9357320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = ar
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+132))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12269(m, av, 0, aw, 12, q+136)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
f:
	aa = 0
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	b = m.T0[aA].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if b != 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aC].(func(*base.Module, int32))(m, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		s = aa
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12269(m, aE, 0, aF, 12, r+136)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = aa
	goto g
G:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	s = b
	goto g
}
func Fn13305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, R, b, S, u, T, v, U, V, w, W, X, h, x, y, z int32
	var Y, A, B, C, D, Z, E, p, q, aa, ab, i, ac, ad, ae, j int32
	var F, G, k, H, r, I, s, J, K, L, N, O, t, af, ag, l int32
	var ah, ai, P, g, e, aj, ak, Q, al, c, am, n, an, ao, ap, o int32
	var aq, ar int32
	var f int64
	d = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if l0 == d {
		goto b
	}
	if l1 != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 4 {
		goto k
	}
	h = u
l:
	x = 1
	y = h - x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != x {
		goto m
	}
	A = d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = z + y<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if E == D {
		l = d
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+24))
	q = E
o:
	aa = Fn12536(m, q, 8765525, 8874834, b+44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, ac, 0, ad, 12, i+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != 0 {
		q = F
		goto o
	}
	l = d
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ah, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(P)+200))
	if g == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak - 1
	o = e
e:
	Fn13234(m, l0, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	Fn13289(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if W != 4 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = X
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(z+h<<2-8)))
	A = Y
	goto n
p:
	if p == 0 {
		t = d
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == 0 {
		goto q
	}
	k = 0
	H = G
r:
	r = H & 255
	if uint32(r-97) < 26 {
		goto s
	}
	I = r
t:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if uint32(s-97) < 26 {
		goto u
	}
	J = s
v:
	if I != J {
		t = d
		goto h
	}
	K = k + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+(p+1)))))
	if L != 0 {
		k = K
		H = L
		goto r
	}
	N = K
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+N))))
	t = base.B2i32(O == 0) | base.B2i32(O == 45)
h:
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[af].(func(*base.Module, int32))(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = t
	goto f
q:
	N = 0
	goto w
s:
	I = r & 95
	goto t
u:
	J = s & 95
	goto v
d:
	Q = 0
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		o = Q
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+132))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12269(m, an, 0, ao, 12, n+136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = Q
	goto e
x:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	o = c
	goto e
}
func Fn13376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, p, Z, aa, ab, A, ac, ad, q, B, ae, af, ag, ah, ai, e int32
	var b, k, r, f, aj, ak, al, am, C, an, ao, D, ap, aq, ar, as int32
	var E, s, d, at, F, G, H, t, u, v, I, J, K, L, N, au int32
	var av, aw, ax, ay, az, aA, c, g, w, n, x, h, aB, O, i, P int32
	var aC, aD, Q, R, S, T, U, aE, aF, aG, aH, j int32
	var V, o, W, y, X, aI, Y, aJ, z, aK int64
	l = 0
	p = -1
	if l0 == l {
		j = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z != 7247 {
		j = p
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch aa + 5 {
	case 0, 5:
		goto g
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab == 0 {
		j = p
		goto c
	}
g:
	A = 0
	Fn13375(m, l0, A, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l2 < 0 {
		goto h
	}
	if l2 == 0 {
		i = l
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if V == 0 {
		goto e
	}
	o = V
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if af != 0 {
		goto k
	}
l:
	ah = Fn13377(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		i = l
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	z = aJ
m:
	if z != 0 {
		o = z
		goto i
	}
e:
	e = l1
	b = l2
	k = l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if an != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		goto r
	}
s:
	aq = Fn13377(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		w = e
		n = b
		x = 0
		h = k
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto t
	}
	E = -1
u:
	w = e
	n = b
	x = E
	h = k
f:
	if n == 0 {
		i = h
		goto d
	}
	if x == 0 {
		e = w
		b = n
		k = h
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aB == 0 {
		i = h
		goto d
	}
	O = h
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	i = O
d:
	if i != 0 {
		j = i
		goto c
	}
	P = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch aC + 5 {
	case 0, 5:
		goto w
	default:
		j = P
	}
c:
	return j
a:
	return 0
h:
	Fn13375(m, l0, -2, 8459644)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return -1
j:
	W = base.I64_extend_i32_u(q)
	if o < W {
		goto x
	}
	y = W
y:
	B = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q - B
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae + B
	X = y & 4294967295
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X + aI
	Y = o - X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = Y
	z = Y
	goto m
x:
	y = o
	goto y
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto e
	}
	goto l
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK + base.I64_extend_i32_u(c)
	w = e + c
	n = b - c
	x = g
	h = c + k
	goto f
o:
	if uint32(r) < uint32(b) {
		goto z
	}
	f = b
A:
	if f != 0 {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak + f
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al - f
	am = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if am != 0 {
		goto D
	}
	C = 0
E:
	c = f
	g = C
	goto b
z:
	f = r
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, aj, f)
	goto C
D:
	C = -1
	goto E
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ao == 0 {
		O = k
		goto v
	}
	goto q
F:
	if D == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	ay = Fn13378(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = aA
	g = ay
	goto b
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ap<<1) <= uint32(b) {
		goto F
	}
	goto s
t:
	E = 0
	goto u
G:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s
	d = s
H:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 1073741824
	G = b - d
	if uint32(F) <= uint32(G) {
		goto I
	}
	H = G
J:
	t = Fn12026(m, at, e+d, H)
	a = m.M
	if t <= 0 {
		goto K
	}
	u = d + t
	if uint32(u) < uint32(b) {
		d = u
		goto H
	}
	c = u
	g = 0
	goto b
K:
	if t < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	c = d
	g = 0
	goto b
I:
	H = F
	goto J
L:
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	if v != 6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	if d != 0 {
		c = d
		g = 0
		goto b
	}
M:
	I = -1
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	if J == 0 {
		goto N
	}
	L = J
O:
	if uint32(v) <= 76 {
		goto P
	}
	N = 0
Q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[102]))))
	av = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aw = Fn27883(m, au+24459168, av)
	a = m.M
	Fn13375(m, l0, I, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = d
	g = I
	goto b
N:
	K = 25711880
	*(*int32)(unsafe.Add(a, _consts[101])) = K
	L = K
	goto O
P:
	N = v
	goto Q
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aD == 0 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	if R == 0 {
		goto S
	}
	T = R
T:
	if uint32(Q) <= 76 {
		goto U
	}
	U = 0
V:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[102]))))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aG = Fn27883(m, aE+24459168, aF)
	a = m.M
	Fn13375(m, l0, -1, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = P
	goto c
R:
	return 0
S:
	S = 25711880
	*(*int32)(unsafe.Add(a, _consts[101])) = S
	T = S
	goto T
U:
	U = Q
	goto V
}
func Fn13486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, au, p, Q, B, e, av, q, aw, ax, ay, R, az, i, j, aA int32
	var S, aB, T, n, C, r, aC, aD, aE, s, aF, aG, U, V, aH, W int32
	var aI, aJ, aK, X, aL, D, aM, E, f, aN, aO, d, aP, aQ, aR, F int32
	var aS, aT, aU, aV, aW, aX, G, aY, aZ, a0, Y, a1, Z, a2, aa, a3 int32
	var a4, a5, ab, a6, H, b, a7, t, ac, I, a8, ad, ae, af, ag, ah int32
	var ai, a9, J, ba, bb, aj, bc, ak, K, u, bd, be, bf, v, bg, bh int32
	var L, N, al, bi, bj, bk, O, bl, bm, am, o, w, bn, bo, bp, x int32
	var an, bq, ao, ap, br, aq, bs, bt, P, bu, bv, ar, bw, bx, g, k int32
	var h, l, y, z, A, by, as, at, bz int32
	c = 0
	au = m.G0
	p = au - 16
	m.G0 = p
	if l0 != 0 {
		goto o
	}
	Q = l1 + 216
p:
	B = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if l0 != 0 {
		goto q
	}
	q = l1
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == 0 {
		goto s
	}
	i = l2 & 4
	if i != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if X == 0 {
		goto u
	}
	D = X
v:
	if l2&1 == 0 {
		E = c
		f = D
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = aM
	f = D
h:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+672))
	d = Fn16990(m, aN, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = Fn16993(m, d, f, aT, E)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn17013(m, a0, aZ&196608)
	a = m.M
	Y = Fn16978(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l2&8 == 0 {
		goto i
	}
	if 0 < Y {
		goto i
	}
	Z = 2
	if l2&16 == 0 {
		H = Z
		goto j
	}
	Fn15013(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = Z
j:
	b = Fn16987(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	if b == t {
		J = t
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		J = t
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	ad = 1
	ae = ac - ad
	if ae != 0 {
		goto y
	}
	ah = ad
	ai = t
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah | base.B2i32(a9 != 0)
	J = a8
k:
	Fn17095(m, J)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l2&2 == 0 {
		goto c
	}
	if b == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = bb
B:
	if aj <= 0 {
		goto c
	}
	if b == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = bc
D:
	K = ak - 1
	u = 0
	if b == u {
		v = u
		goto d
	}
	if K < 0 {
		v = u
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= K {
		v = u
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be+K<<2)))
	v = bf
d:
	bg = Fn16797(m, v)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg&8192 == 0 {
		goto c
	}
	L = 0
	if b == L {
		O = L
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		O = L
		goto l
	}
	al = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(bi != 0) | base.B2i32(N < 3)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+al<<2)))
	O = bk
l:
	Fn17095(m, O)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	if b == 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bm
F:
	if am <= 0 {
		ar = H
		goto m
	}
	o = 0
G:
	w = 0
	if b == w {
		x = w
		goto e
	}
	if o < 0 {
		x = w
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if bn <= o {
		x = w
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+o<<2)))
	x = bp
e:
	an = Fn13737(m, l0, l1, x, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if an == 1 {
		goto H
	}
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1180, 8676345)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 20, an, P, P)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn16595(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = P
	k = f
	h = d
	l = i
b:
	if l == 0 {
		as = g
		at = h
		goto I
	}
	y = g
	z = k
	A = h
f:
	Fn16925(m, z)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = y
	at = A
I:
	Fn16992(m, at)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = p + 16
	return as
o:
	Q = l0 + 1784
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = av
	goto r
s:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1104, 8676345)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 20, 179, R, R)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		g = c
		k = c
		h = c
		l = l2 & 4
		goto b
	}
a:
	return 0
t:
	j = Fn16920(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if j == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aB
L:
	if T <= 0 {
		goto n
	}
	n = c
M:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = 0
	if C == r {
		s = r
		goto g
	}
	if n < 0 {
		s = r
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC <= n {
		s = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+n<<2)))
	s = aE
g:
	aF = Fn16930(m, j, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto N
	}
	y = c
	z = j
	A = c
	goto f
J:
	y = c
	z = 0
	A = c
	goto f
n:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = Fn16930(m, j, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		E = c
		f = j
		goto h
	}
	y = c
	z = j
	A = c
	goto f
K:
	T = -1
	goto L
N:
	U = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aH
P:
	if U < W {
		n = U
		goto M
	}
	goto n
O:
	W = -1
	goto P
u:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	D = aL
	goto v
w:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1132, 8676345)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 20, 524299, F, F)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = 0
	k = f
	h = F
	l = i
	goto b
x:
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1136, 8676345)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 20, 524299, G, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = G
	k = f
	h = d
	l = i
	goto b
i:
	if 0 < Y {
		H = 1
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+100))
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1154, 8676345)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(aa) <= 103 {
		goto Q
	}
	ab = 8590591
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	Fn15028(m, 20, 134, 8561143, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = 0
	k = f
	h = d
	l = i
	goto b
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[103])))
	ab = a5
	goto R
y:
	af = ae << 2
	if af != 0 {
		goto S
	}
T:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = base.B2i32(ag < 3)
	ai = ag - 1
	goto z
S:
	base.MemoryCopy(m, I, I+4, af)
	goto T
A:
	aj = -1
	goto B
C:
	ak = -1
	goto D
m:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn16595(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	g = ar
	k = f
	h = d
	l = i
	goto b
E:
	am = -1
	goto F
H:
	ao = 1
	ap = o + ao
	if b == 0 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = br
V:
	if ap < aq {
		o = ap
		goto G
	}
	ar = ao
	goto m
U:
	aq = -1
	goto V
}
func Fn13679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var s, N, b, O, t, c, P, Q, R, S, l, u, C, T, v, U int32
	var V, w, W, X, x, Y, D, Z, aa, y, ab, n, ac, ad, d, z int32
	var ae, E, af, F, e, ag, f, ah, g, ai, h, aj, i, ak, j, G int32
	var al, o, am, p, k, H, an, I, ao, q, A, ap, aq, ar, B, as int32
	var at, J, au, av, K, aw, ax, ay, r int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, L, aN int64
	var aO int64
	s = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if t == s {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)+52))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+116))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+40)))
	if R&4 != 0 {
		goto h
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	if S&456 == 0 {
		l = c
		goto b
	}
	if c != 1285 {
		l = c
		goto b
	}
	l = 2313
b:
	u = l
d:
	C = int32(uint32(u)>>8) & 255
	if uint32(C) <= 14 {
		goto i
	}
	v = 0
j:
	if v == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+672))
	y = Fn15501(m, Z, 9100384, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y == 0 {
		B = s
		goto e
	}
	n = Fn15497(m, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15503(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		B = s
		goto e
	}
	d = b + 32
	z = Fn15176(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 0
	if z == E {
		F = E
		goto l
	}
	af = Fn28022(m, z)
	a = m.M
	F = af
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445663
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8483677
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aA
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8934631
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	aB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8934631
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aE
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8934631
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	aF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l8
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8934631
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	aH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aI
	j = b + 12
	G = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8934631
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	o = b + 172
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(am)+672))
	if p != 0 {
		goto m
	}
	q = o
n:
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(A))) = L
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	aN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	aq = Fn15499(m, n, l11, l12, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	B = n
e:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l13 != 0 {
		goto p
	}
	Fn15027(m, 8988017, 91, 9100375)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 20, 786691, K, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	Fn15498(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
c:
	m.G0 = b + 224
	return r
g:
	u = -1
	goto d
h:
	if c != 2313 {
		l = c
		goto b
	}
	u = 1028
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(O+C<<2)+840))
	v = T
	goto j
k:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l13 != 0 {
		goto q
	}
	Fn15027(m, 8988017, 46, 9100375)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 20, 786691, x, x)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		r = x
		goto c
	}
a:
	return 0
q:
	Fn15027(m, 8988017, 44, 9100375)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 80, 786691, w, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = w
	goto c
o:
	Fn15498(m, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = 1
	goto c
m:
	k = b + 12
	H = 0
	if p == H {
		I = H
		goto r
	}
	an = Fn28022(m, p)
	a = m.M
	I = an
r:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = 8549627
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(o))) = aM
	q = b + 192
	goto n
p:
	Fn15027(m, 8988017, 89, 9100375)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = 0
	Fn13998(m, l0, 80, 786691, J, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var b, q, h, d, g, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, i, j, k, G, H, l, n, c, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, o, e, f, W, X, p, Y int32
	var Z int32
	b = Fn15906(m, 2688, 8980751, 1213)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l16))) = 0
	if b != 0 {
		goto i
	}
	o = -2
j:
	return o
a:
	return 0
d:
	Fn13810(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -2
b:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8980751, f, 8596048)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 20, e, p, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = 16384
	if l12 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l12)))
	if h == 0 {
		goto g
	}
	d = l12
	g = h
k:
	r = Fn28015(m, g, 8693918)
	a = m.M
	if r == 0 {
		goto l
	}
	u = Fn28015(m, g, 8686859)
	a = m.M
	if u == 0 {
		goto m
	}
	x = Fn28015(m, g, 8996590)
	a = m.M
	if x == 0 {
		goto n
	}
	A = Fn28015(m, g, 8973540)
	a = m.M
	if A == 0 {
		goto o
	}
	D = Fn28015(m, g, 8851096)
	a = m.M
	if D != 0 {
		goto p
	}
	E = Fn15974(m, d, b+2592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	e = 316
	f = 1260
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2612)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+2440)) = 240
	if l5 == 0 {
		goto q
	}
r:
	if l10 != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14323(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l10
	if l9 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l9
	if l11 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = l15
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l11
	if l14 == 0 {
		goto h
	}
	c = l14
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	switch I {
	case 0:
		goto h
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
	}
C:
	c = c + 8
	goto e
c:
	i = d + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		d = i
		g = j
		goto k
	}
	goto g
l:
	s = Fn15974(m, d, b+2584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	e = 316
	f = 1232
	goto b
m:
	v = Fn15979(m, d, b+2500)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	e = 316
	f = 1239
	goto b
n:
	y = Fn15979(m, d, b+2504)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	e = 316
	f = 1246
	goto b
o:
	B = Fn15974(m, d, b+2588)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	e = 316
	f = 1253
	goto b
p:
	e = 323
	f = 1264
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2608)) = 1
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(l10)+52))
	*(*int32)(unsafe.Add(a, uint32(l10)+52)) = k + 1
	if base.B2i32(0 < k) == 0 {
		goto d
	}
	goto t
u:
	l = *(*int32)(unsafe.Add(a, uint32(l9)+52))
	*(*int32)(unsafe.Add(a, uint32(l9)+52)) = l + 1
	if base.B2i32(0 < l) == 0 {
		goto d
	}
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(l11)+52))
	*(*int32)(unsafe.Add(a, uint32(l11)+52)) = n + 1
	if base.B2i32(0 < n) == 0 {
		goto d
	}
	goto x
h:
	O = Fn13808(m, b, l13)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto D
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if Q&8 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 769 < R {
		goto f
	}
	S = Fn15168(m, l6, 9082591)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	U = Fn15168(m, l6, 9179314)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l16))) = b
	o = 1
	goto j
B:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = N
	goto C
A:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = L
	c = c + 8
	goto e
z:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = K
	c = c + 8
	goto e
y:
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = J
	c = c + 8
	goto e
D:
	e = 316
	f = 1320
	goto b
}
func Fn14934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, N, O, P, x, y, g, z, h, k, Q, o, R, b, A int32
	var S, e, T, f, U, i, V, j, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, C, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, d, D, bp, E, p int32
	var bq, l, F, n, q, r, G, H, br, bs, s, t, u, I, bt, bu int32
	var v, bv, bw, J, K, bx, w, by int32
	c = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < c {
		goto i
	}
	O = Fn14875(m, l0, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(z)+132))
	k = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if l3 != 0 {
		b = l3
		A = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = Fn14379(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		b = o
		A = o
		goto c
	}
	w = 0
d:
	by = m.G0
	m.G0 = by + 32
	return w
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	w = 1
	goto d
c:
	Fn14384(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = Fn14386(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = Fn14386(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if X != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ai != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	az = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	aB = Fn14460(m, f, e, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = c
		goto b
	}
	aD = Fn14454(m, e, e, f, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aG = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aF, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		d = c
		goto b
	}
	aI = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		d = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aL = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, aK, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = c
		goto b
	}
	aN = Fn14454(m, f, f, e, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = c
		goto b
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aP != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, B, aS, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = c
		goto b
	}
n:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = Fn14460(m, aV, e, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, aY, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		d = c
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a2 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, a1, j, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = c
		goto b
	}
	a4 = Fn14461(m, i, i, 2, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		d = c
		goto b
	}
	a6 = Fn14460(m, e, i, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		d = c
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a8, f, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = Fn14457(m, C, C, e, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		d = c
		goto b
	}
	bd = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, j, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		d = c
		goto b
	}
	bf = Fn14461(m, j, e, 3, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = c
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = Fn14457(m, e, i, bh, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		d = c
		goto b
	}
	bk = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, f, e, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = c
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = Fn14457(m, bm, e, j, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = base.B2i32(bn != 0)
b:
	if b != 0 {
		goto o
	}
f:
	Fn14383(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = d
	goto d
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = c
		goto b
	}
	ab = Fn14460(m, f, e, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = c
		goto b
	}
	ad = Fn14454(m, e, e, f, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = c
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ag = Fn14454(m, f, e, af, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	d = c
	goto b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ak = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aj, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = Fn14454(m, e, am, f, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = Fn14457(m, i, ap, f, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		d = c
		goto b
	}
	as = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, e, i, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = c
		goto b
	}
	au = Fn14460(m, e, f, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = c
		goto b
	}
	aw = Fn14454(m, f, e, f, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto e
	}
	d = c
	goto b
m:
	aQ = Fn14411(m, e, B)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto n
	}
	d = c
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(bq+E<<2)))
	if uint32(p) <= uint32(l) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = p - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F - n
	q = 1
	r = (F - q) & 15
	if n&q == 0 {
		s = n
		t = r
		goto h
	}
	G = 1
	H = n - G
	if r != 0 {
		s = H
		t = r - G
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	s = H
	t = 15
h:
	if p == l+q {
		goto g
	}
	u = t
	I = s
q:
	if u == 0 {
		goto r
	}
	v = u - 1
s:
	if v != 0 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	J = 15
u:
	K = I - 2
	if K != 0 {
		u = J
		I = K
		goto q
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D - 1
	goto f
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	v = 15
	goto s
t:
	J = v - 1
	goto u
}
func Fn15048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, b, t, u, v, w, x, y, l, z, n, A, B, j, f int32
	var h, g, c, i, d, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, e, o, aa, ab int32
	var p, ac, q, r, ad, ae, af, ag, ah int32
	k = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 64, 8979728, 312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8979728, 338, 8696342)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 524294, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = Fn15834(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q - r
	if q <= r {
		goto l
	}
e:
	return 0
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	u = Fn16045(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	Fn15908(m, b, 8979728, 320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	j = 0
	f = j
	h = j
	g = j
	c = s
	i = k
	d = k
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	switch C {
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
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	default:
		e = d
	}
b:
	c = c + 8
	d = e
	goto c
m:
	if h != 2 {
		goto d
	}
	switch g {
	case 0, 2:
		goto y
	default:
	}
d:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8979728, 435, 8696342)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 6, 193, p, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
f:
	e = d + 1
	goto b
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		e = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		e = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	goto f
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != 0 {
		e = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	c = c + 8
	i = i + 1
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	c = c + 8
	i = i + 1
	goto c
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q != 0 {
		e = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	c = c + 8
	goto c
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		e = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	h = h + 1
	c = c + 8
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L != 0 {
		e = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	f = f + 1
	c = c + 8
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J != 0 {
		e = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	f = f + 1
	c = c + 8
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	g = g + 1
	c = c + 8
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	g = g + 1
	c = c + 8
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D != 0 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	h = h + 1
	c = c + 8
	goto c
y:
	switch f {
	case 0, 2:
	default:
		goto d
	}
	o = 2
	if base.B2i32(g != o)&base.B2i32(f != o) != 0 {
		goto d
	}
	if i&-3 != 0 {
		goto d
	}
	if d&-3 != 0 {
		goto d
	}
	return b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, ad, 8979728, 454)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15908(m, b, 8979728, 457)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, n, v, w, x, i, h, y, z, A, j, k, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, o, P, g, p, Q, f int32
	var R, q, r, d, S, T, U, V, W, X, Y, e, s, Z, aa, ab int32
	var ac, ad, ae, t, l, c int32
	var af, ag int64
	u = m.G0
	b = u - 48
	m.G0 = b
	n = Fn15591(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n <= 0 {
		c = n
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
e:
	f = Fn15590(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f <= 0 {
		c = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(q == 2) == 0 {
		goto i
	}
j:
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = Fn28015(m, d, 9201341)
	a = m.M
	if S == r {
		e = r
		goto c
	}
	T = Fn28015(m, d, 8818017)
	a = m.M
	if T == 0 {
		e = 1
		goto c
	}
	U = Fn28015(m, d, 8630372)
	a = m.M
	if U == 0 {
		e = 2
		goto c
	}
	V = Fn28015(m, d, 8631292)
	a = m.M
	if V == 0 {
		e = 3
		goto c
	}
	W = Fn28015(m, d, 9204488)
	a = m.M
	if W == 0 {
		e = 4
		goto c
	}
	X = Fn28015(m, d, 8509715)
	a = m.M
	if X == 0 {
		e = 5
		goto c
	}
	Y = Fn28015(m, d, 0)
	a = m.M
	if Y != 0 {
		goto k
	}
	e = 6
c:
	s = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[104])))
	if l0 == 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = s
	l = f
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	c = l
b:
	m.G0 = b + 48
	return c
a:
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != 1 {
		goto e
	}
	j = l2 + 20
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch B - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch C - 1 {
	case 0:
		g = 0
		goto d
	default:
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
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1327, 8852869)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn15028(m, 4, 118, 8956601, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = -2
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch w - 1 {
	case 0:
		goto t
	case 1:
	default:
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = b + 28
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	c = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
	Q = Fn28022(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = Q
	goto e
r:
	g = 5
	goto d
q:
	g = 4
	goto d
p:
	g = 2
	goto d
o:
	g = 1
	goto d
s:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1337, 8852869)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 147, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = -2
	goto b
n:
	F = Fn15979(m, k, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
m:
	D = Fn15974(m, k, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
i:
	if l0 != 2 {
		c = f
		goto b
	}
	if q != 1 {
		c = f
		goto b
	}
	goto j
k:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1357, 8852869)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	Fn15028(m, 4, 118, 8568057, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = -2
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = t
	l = t
	goto f
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = s
	l = f
	goto f
}
func Fn16217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, L, o, z, N, p, O, A, P, Q, f, e, R, g, k int32
	var q, B, S, r, T, U, V, W, X, Y, Z, aa, ab, ac, h, ad int32
	var ae, af, C, ag, s, ah, ai, aj, ak, al, D, am, E, an, F, G int32
	var ao, l, t, ap, aq, ar, u, as, at, i, au, j, av, H, v, w int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b, aJ, aK int32
	var aL, aM, aN, aO, I, n, x, aP, aQ, aR, y, aS, aT, aU, aV, aW int32
	var aX, J, aY, aZ, K int32
	_ = aU
	c = 0
	d = Fn15214(m, l1, 135, 9078472, 8638262)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	if d == o {
		p = o
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == 0 {
		p = o
		goto e
	}
	N = Fn16528(m, z)
	a = m.M
	p = N
e:
	if p == 0 {
		goto l
	}
	if l3 == 0 {
		goto m
	}
	v = l3
	w = c
n:
	if l2 == 0 {
		goto d
	}
	aw = Fn15175(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn15212(m, d, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	if v != 0 {
		goto o
	}
p:
	if w == 0 {
		goto d
	}
	aC = Fn14996(m, d, w, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto d
	}
f:
	Fn15206(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
g:
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l1 != 0 {
		goto q
	}
	K = c
r:
	m.G0 = b + 96
	return K
a:
	return 0
l:
	Fn15206(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto s
	}
t:
	Q = m.G0
	f = Q - 1024
	m.G0 = f
	e = Fn15214(m, l1, 135, 9078472, 8638262)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	H = c
v:
	m.G0 = f + 1024
	return H
s:
	P = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if P == 0 {
		goto g
	}
	goto t
u:
	if l3 == 0 {
		goto w
	}
	g = l3
	k = 0
x:
	q = 0
	if e == q {
		r = q
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		r = q
		goto h
	}
	S = Fn16528(m, B)
	a = m.M
	r = S
h:
	if r != 0 {
		goto y
	}
	h = Fn15484(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	u = 0
	as = Fn16200(m, 10268, 9012442, l0, h, u, u, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = as
b:
	Fn14170(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = i
c:
	Fn15206(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = j
	goto v
w:
	g = 0
	k = 10266
	goto x
y:
	if l2 == 0 {
		goto i
	}
	T = Fn15175(m, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15212(m, e, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		j = c
		goto c
	}
	if g != 0 {
		goto B
	}
C:
	if k == 0 {
		goto i
	}
	Z = Fn14996(m, e, k, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = c
		goto c
	}
i:
	ab = Fn15194(m, e, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = base.B2i32(ab != 0)
	goto c
B:
	X = Fn15213(m, e, g, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		j = c
		goto c
	}
	goto C
z:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8989408, 132, 8406104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 9, 115, C, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = c
	goto b
A:
	if g == 0 {
		goto D
	}
	E = Fn16245(m, l2, g, l4, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != f {
		l = E
		goto E
	}
	F = l4
	G = E
F:
	Fn15911(m, f, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = G
E:
	if l == 0 {
		i = c
		goto b
	}
	t = 0
	ap = Fn16200(m, 10267, 9012159, l0, l, t, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn16210(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = ap
	goto b
D:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 1024, 1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= s {
		goto G
	}
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8989408, 139, 8406104)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 9, 111, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = c
	goto b
G:
	ai = Fn16245(m, l2, f, s, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = s
	G = ai
	goto F
m:
	v = 0
	w = 10266
	goto n
d:
	aF = Fn15194(m, d, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15206(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return aF
o:
	aA = Fn15213(m, d, v, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto f
	}
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ == 0 {
		goto H
	}
I:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aL == 0 {
		n = l1
		goto j
	}
	aM = Fn15655(m, b+12, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM != 0 {
		goto J
	}
	I = l1
K:
	n = I
j:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x != 0 {
		goto L
	}
k:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8974320, 359, 8717862)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 9, 110, y, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = y
M:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15665(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	K = J
	goto r
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aK == 0 {
		n = l1
		goto j
	}
	goto I
J:
	I = aO
	goto K
N:
	aT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = Fn14337(m, b+16, 80, 9011904, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn16200(m, 10270, b+16, l0, n, l2, l3, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	J = aW
	goto M
L:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if aP != 0 {
		goto N
	}
	goto k
	goto k
}
func Fn17226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, G, q, r, e, s, H, I, J, K, L, N, O, ap, P int32
	var f, a6, l, Q, a7, a8, aq, a9, ba, R, bb, ar, bc, as, at, S int32
	var au, av, t, T, aw, u, i, ax, ay, az, aA, U, g, bd, V, be int32
	var bf, bg, bh, W, X, Y, Z, bi, aB, aC, aa, aD, aE, v, ab, aF int32
	var aG, w, j, aH, aI, aJ, aK, ac, d, bj, ad, bk, bl, bm, bn, ae int32
	var af, ag, k, bo, bp, ah, bq, br, bs, aL, bt, aM, bu, aN, aO, n int32
	var ai, aj, aP, ak, al, am, aQ, o, bv, p, bw, x, aR, bx, aS, by int32
	var aT, aU, bz, aV, bA, aW, aX, bB, aY, bC, aZ, a0, bD, h, a1, y int32
	var z, c, bE, b, bF, A, bG, bH, B, bI, bJ, C, bK, bL, a2, D int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, a3, E, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, a4, F, b2, b3, b4, b5, b6, b7, b8, b9, a5, ca int32
	an = 0
	ao = -1
	if l0 == an {
		n = ao
		goto a
	}
	if l2 == 0 {
		n = ao
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 == 192 {
		goto b
	}
	ai = -2
f:
	if ai < 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if aj <= 0 {
		goto c
	}
	aP = 4
	ak = aj << (uint(aP) % 32)
	al = an
	am = aP
	aQ = aj << 2
g:
	o = l2 + al
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	p = l2 + ak
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	x = 4
	aR = o + x
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = p + x
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = by
	aT = 8
	aU = o + aT
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = p + aT
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA
	aW = 12
	aX = o + aW
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = p + aW
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz
	*(*int32)(unsafe.Add(a, uint32(aY))) = bB
	aZ = 16
	a0 = aQ - x
	if am < a0 {
		ak = ak - aZ
		al = al + aZ
		am = am + x
		aQ = a0
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if bD < 2 {
		goto c
	}
	h = l2 + 16
	a1 = 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 14
	c = 1020
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[106]))))
	b = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(b)%32))+uint32(_consts[107])))
	A = 22
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(A)%32))&c)+uint32(_consts[106]))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(b)%32))+uint32(_consts[108])))
	B = 6
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[106]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<(uint(b)%32))+uint32(_consts[109])))
	C = 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y&C<<(uint(b)%32))+uint32(_consts[106]))))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<(uint(b)%32))+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(h))) = bF ^ bH ^ bJ ^ bL
	a2 = h + 4
	D = *(*int32)(unsafe.Add(a, uint32(a2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(z)%32))&c)+uint32(_consts[106]))))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<(uint(b)%32))+uint32(_consts[107])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[106]))))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<(uint(b)%32))+uint32(_consts[108])))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(B)%32))&c)+uint32(_consts[106]))))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<(uint(b)%32))+uint32(_consts[109])))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D&C<<(uint(b)%32))+uint32(_consts[106]))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(b)%32))+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN ^ bP ^ bR ^ bT
	a3 = h + 8
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(z)%32))&c)+uint32(_consts[106]))))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(b)%32))+uint32(_consts[107])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(A)%32))&c)+uint32(_consts[106]))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(b)%32))+uint32(_consts[108])))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(B)%32))&c)+uint32(_consts[106]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<(uint(b)%32))+uint32(_consts[109])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E&C<<(uint(b)%32))+uint32(_consts[106]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(b)%32))+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV ^ bX ^ bZ ^ b1
	a4 = h + 12
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(z)%32))&c)+uint32(_consts[106]))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(b)%32))+uint32(_consts[107])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[106]))))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(b)%32))+uint32(_consts[108])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(B)%32))&c)+uint32(_consts[106]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<(uint(b)%32))+uint32(_consts[109])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&C<<(uint(b)%32))+uint32(_consts[106]))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<(uint(b)%32))+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 ^ b5 ^ b7 ^ b9
	a5 = a1 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if a5 < ca {
		h = h + 16
		a1 = a5
		goto h
	}
c:
	return ai
a:
	ai = n
	goto f
b:
	if l1 == 128 {
		goto i
	}
	if l1 == 192 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 16
	r = -16711936
	e = 8
	s = int32(uint32((G^base.I32_rotr(G, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(G, e)
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32((H^base.I32_rotr(H, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(H, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(uint32((J^base.I32_rotr(J, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(J, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(uint32((L^base.I32_rotr(L, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(L, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = N
	if l1 == 128 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 16
	av = -16711936
	t = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((S^base.I32_rotr(S, au))&av)>>(uint(t)%32)) ^ base.I32_rotr(S, t)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = int32(uint32((T^base.I32_rotr(T, au))&av)>>(uint(t)%32)) ^ base.I32_rotr(T, t)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aw
	if l1 == 192 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = 16
	aE = -16711936
	v = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((aa^base.I32_rotr(aa, aD))&aE)>>(uint(v)%32)) ^ base.I32_rotr(aa, v)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = int32(uint32((ab^base.I32_rotr(ab, aD))&aE)>>(uint(v)%32)) ^ base.I32_rotr(ab, v)
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aF
	aG = 0
	if l1 != 256 {
		n = aG
		goto a
	}
	w = -192
	j = aF
	aH = N
	aI = s
	aJ = I
	aK = K
	ac = 23603104
m:
	d = w + l2
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 1020
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&ad)+uint32(_consts[106]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&ad)+uint32(_consts[111]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&ad)+uint32(_consts[112]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[113]))))
	ae = bj ^ (bk ^ (bl<<24 ^ aI ^ bm<<16 ^ bn<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = ae
	af = ae ^ aJ
	*(*int32)(unsafe.Add(a, uint32(d+228))) = af
	ag = af ^ aK
	*(*int32)(unsafe.Add(a, uint32(d+232))) = ag
	k = aH ^ ag
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if w == 0 {
		n = aG
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[106]))))
	bp = *(*int32)(unsafe.Add(a, uint32(d+208)))
	ah = 1020
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&ah)+uint32(_consts[111]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&ah)+uint32(_consts[112]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&ah)+uint32(_consts[113]))))
	aL = bo ^ (bp ^ bq<<24 ^ br<<16 ^ bs<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = aL
	bt = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aM = bt ^ aL
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(d+216)))
	aN = bu ^ aM
	*(*int32)(unsafe.Add(a, uint32(d+248))) = aN
	aO = j ^ aN
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aO
	w = w + 32
	j = aO
	aH = k
	aI = ae
	aJ = af
	aK = ag
	ac = ac + 4
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto d
e:
	n = 0
	goto a
k:
	O = -160
	ap = s
	P = 23603104
n:
	f = l2 + O
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	Q = 1020
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&Q)+uint32(_consts[111]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&Q)+uint32(_consts[112]))))
	aq = 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[113]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&Q)+uint32(_consts[106]))))
	R = a6 ^ (a7<<24 ^ ap ^ a8<<(uint(aq)%32) ^ a9<<8 ^ ba)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = R
	bb = *(*int32)(unsafe.Add(a, uint32(f+164)))
	ar = bb ^ R
	*(*int32)(unsafe.Add(a, uint32(f+180))) = ar
	bc = *(*int32)(unsafe.Add(a, uint32(f+168)))
	as = bc ^ ar
	*(*int32)(unsafe.Add(a, uint32(f+184))) = as
	*(*int32)(unsafe.Add(a, uint32(f+188))) = l ^ as
	at = O + aq
	if at != 0 {
		O = at
		ap = R
		P = P + 4
		goto n
	}
	goto e
l:
	u = -168
	i = aw
	ax = N
	ay = s
	az = I
	aA = K
	U = 23603104
o:
	g = u + l2
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 1020
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&V)+uint32(_consts[106]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&V)+uint32(_consts[111]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&V)+uint32(_consts[112]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[113]))))
	W = bd ^ (be ^ (bf<<24 ^ ay ^ bg<<16 ^ bh<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = W
	X = W ^ az
	*(*int32)(unsafe.Add(a, uint32(g+196))) = X
	Y = X ^ aA
	*(*int32)(unsafe.Add(a, uint32(g+200))) = Y
	Z = ax ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+204))) = Z
	if u == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aB = bi ^ Z
	*(*int32)(unsafe.Add(a, uint32(g+208))) = aB
	aC = i ^ aB
	*(*int32)(unsafe.Add(a, uint32(g+212))) = aC
	u = u + 24
	i = aC
	ax = Z
	ay = W
	az = X
	aA = Y
	U = U + 4
	goto o
}
func Fn17602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, S, c, L, e, d, g, h, i, j, k, s, l, t, u, v int32
	var w, x, T, U, N, O, V, H, W, X, Y, Z, aa, ab, ac, ad int32
	var F, ae, af, ag, y, z, A, B, C, f, D, n, o, p, q, r int32
	var P, Q, G, ah, ai, I, aj, ak, R, al, am, an, ao, ap, J, aq int32
	var E int32
	var K int64
	b = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	if l0 == b {
		E = b
		goto d
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	if l1 == 0 {
		G = b
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		G = b
		goto f
	}
	e = l1
	d = L
	g = b
	h = b
	i = b
	j = b
	k = b
	s = b
	l = b
	t = b
	u = b
	v = b
	w = b
	x = b
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch T - 107 {
	case 0:
		goto i
	default:
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
	case 3:
		goto j
	case 5:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
b:
	P = e + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		e = P
		d = Q
		g = y
		h = z
		i = A
		j = B
		k = C
		s = f
		l = D
		t = n
		u = o
		v = p
		w = q
		x = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	G = f
f:
	ah = Fn17603(m, l0, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		E = b
		goto d
	}
	I = 1
	if G == 0 {
		E = I
		goto d
	}
	aj = Fn15979(m, G, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto n
	}
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	Fn15027(m, 8980702, 131, 8529613)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	J = 0
	Fn15028(m, 57, 103, J, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	E = J
d:
	m.G0 = c + 32
	return E
e:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	Fn15027(m, 8966761, F, 8611728)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	E = b
	goto d
o:
	if h == 0 {
		y = g
		z = e
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = e
		goto b
	}
	F = 544
	goto e
a:
	y = g
	z = h
	A = i
	B = j
	C = k
	f = s
	D = l
	n = t
	o = u
	p = v
	q = w
	r = x
	goto b
m:
	ad = Fn28015(m, 8507868, d+1)
	a = m.M
	if ad == 0 {
		goto o
	}
	goto a
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if X != 108 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Y != 115 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if Z != 45 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aa - 109 {
	case 0:
		goto p
	default:
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
		goto b
	case 9:
		goto q
	}
k:
	W = Fn28015(m, 8765169, d+1)
	a = m.M
	if W != 0 {
		goto a
	}
	if k == 0 {
		y = g
		z = h
		A = i
		B = j
		C = e
		f = s
		D = l
		n = t
		o = e
		p = v
		q = w
		r = x
		goto b
	}
	F = 491
	goto e
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if N != 117 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if O != 109 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	H = V
g:
	if H != 0 {
		goto a
	}
	if l == 0 {
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = e
		n = e
		o = u
		p = v
		q = w
		r = x
		goto b
	}
	F = 480
	goto e
i:
	U = Fn28015(m, 8686215, d+1)
	a = m.M
	if U != 0 {
		goto a
	}
	if g == 0 {
		y = e
		z = h
		A = i
		B = j
		C = k
		f = e
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
		goto b
	}
	F = 469
	goto e
r:
	H = 117 - N
	goto g
s:
	H = 109 - O
	goto g
q:
	ac = Fn28015(m, 8671858, d+5)
	a = m.M
	if ac != 0 {
		goto a
	}
	if i == 0 {
		y = g
		z = h
		A = e
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = e
		r = x
		goto b
	}
	F = 529
	goto e
p:
	ab = Fn28015(m, 8773937, d+5)
	a = m.M
	if ab != 0 {
		goto a
	}
	if j == 0 {
		y = g
		z = h
		A = i
		B = e
		C = k
		f = s
		D = l
		n = t
		o = u
		p = e
		q = w
		r = x
		goto b
	}
	F = 518
	goto e
c:
	return 0
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if R == al {
		E = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = R
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	an = am & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(an)
	E = I
	goto d
}
func Fn19491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, q, w, r, o, h, i, j, k, l, n, E, F, G, H int32
	var I, J, K, L, t, N, O, P, b, c, d, e, f, g, x, y int32
	var z, Q, R, A, u, v, S, T, U, V, W, B, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, C, ah, ai, p int32
	s = 0
	D = m.G0
	q = D - 16
	m.G0 = q
	if l0 == s {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	r = l1
	o = w
	h = s
	i = s
	j = s
	k = s
	l = s
	n = s
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch E - 99 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
	case 10:
		goto l
	case 16:
		goto m
	case 17:
		goto n
	}
a:
	x = r + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		r = x
		o = y
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto i
	}
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l0 + 8
	z = l0 + 264
	Q = Fn15993(m, g, q+12, 255, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto f
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	p = A
c:
	m.G0 = q + 16
	return p
h:
	p = 0
	goto c
d:
	p = 1
	goto c
e:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn15027(m, 8967661, t, 8612186)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	Fn15028(m, 57, 252, 8909657, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	p = 0
	goto c
n:
	L = Fn28015(m, 8400498, o+1)
	a = m.M
	if L != 0 {
		goto o
	}
	if h == 0 {
		b = r
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	t = 215
	goto e
m:
	K = Fn28015(m, 8804352, o+1)
	a = m.M
	if K != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if i == 0 {
		b = h
		c = r
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	t = 204
	goto e
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch H - 101 {
	case 0:
		goto p
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	case 16:
		goto q
	}
k:
	G = Fn28015(m, 8969438, o+1)
	a = m.M
	if G != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if l == 0 {
		b = h
		c = i
		d = j
		e = k
		f = r
		g = n
		goto a
	}
	t = 164
	goto e
j:
	F = Fn28015(m, 8755867, o+1)
	a = m.M
	if F != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if n == 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = r
		goto a
	}
	t = 153
	goto e
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if J != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if j == 0 {
		b = h
		c = i
		d = r
		e = k
		f = l
		g = n
		goto a
	}
	t = 192
	goto e
p:
	I = Fn28015(m, 8762837, o+2)
	a = m.M
	if I != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if k == 0 {
		b = h
		c = i
		d = j
		e = r
		f = l
		g = n
		goto a
	}
	t = 179
	goto e
o:
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	goto a
b:
	return 0
f:
	if b == 0 {
		goto g
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l0 + 268
	v = l0 + 300
	S = Fn15993(m, b, q+8, 32, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		p = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U == 32 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn15027(m, 8984963, 411, 8530113)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	B = 0
	Fn15028(m, 57, 154, B, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	p = u
	goto c
g:
	if f == 0 {
		goto r
	}
	Y = Fn15974(m, f, l0+308)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		p = 0
		goto c
	}
r:
	if e == 0 {
		goto s
	}
	aa = Fn15974(m, e, l0+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		p = 0
		goto c
	}
s:
	if d == 0 {
		goto t
	}
	ac = Fn15974(m, d, l0+576)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		p = 0
		goto c
	}
t:
	if c == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if ae != 32768 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	Fn15908(m, af, 8984963, 426)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = 0
	C = 0
	ah = Fn15993(m, c, l0+588, C, l0+592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		p = C
		goto c
	}
	goto d
	goto d
}
func Fn19638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, D, b, v, w, n, i, d, j, k, l, o, E, F, G, H int32
	var I, J, x, K, L, N, s, O, P, Q, p, e, f, g, h, y int32
	var z, r, R, S, T, U, V, W, X, Y, t, Z, aa, ab, ac, ad int32
	var ae, A, af, ag, B, ah, ai, aj, ak, u, al, am, an, ao, ap, C int32
	var aq, ar, c int32
	q = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	if l0 == q {
		c = q
		goto a
	}
	v = 1
	if l1 == 0 {
		c = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		c = v
		goto a
	}
	n = l1
	i = 0
	d = w
	j = q
	k = q
	l = q
	o = q
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch E - 100 {
	case 0:
		goto h
	default:
		p = i
		e = j
		f = k
		g = l
		h = o
	case 16:
		goto i
	}
d:
	y = n + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		n = y
		i = p
		d = z
		j = e
		k = f
		l = g
		o = h
		goto g
	}
	if e != 0 {
		goto j
	}
	if f == 0 {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&1 == t {
		c = t
		goto a
	}
	aa = Fn15979(m, f, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = t
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 772 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15908(m, ad, 8985108, 482)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	A = 23
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = A
	af = Fn15922(m, 23721392, A, 8985108, 484)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = af
f:
	if h != 0 {
		goto k
	}
l:
	if g == 0 {
		c = 1
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	al = Fn15991(m, g, b+8, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = u
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = Fn19642(m, l0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		goto m
	}
	Fn15908(m, C, 8985108, 506)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
e:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn15027(m, 8967812, s, 8612328)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = 0
	goto a
n:
	if k == 0 {
		p = i
		e = j
		f = n
		g = l
		h = o
		goto d
	}
	s = 203
	goto e
c:
	p = i
	e = j
	f = k
	g = l
	h = o
	goto d
i:
	N = Fn28015(m, 8669471, d+1)
	a = m.M
	if N == 0 {
		goto n
	}
	goto c
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if F != 105 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch G - 103 {
	case 0:
		goto o
	default:
		p = i
		e = j
		f = k
		g = l
		h = o
		goto d
	case 12:
	}
	L = Fn28015(m, 8891047, d+3)
	a = m.M
	if L != 0 {
		goto c
	}
	if j == 0 {
		p = i
		e = n
		f = k
		g = l
		h = o
		goto d
	}
	s = 190
	goto e
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if H != 101 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I != 115 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J != 116 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if x != 0 {
		goto p
	}
	if l == 0 {
		p = i
		e = j
		f = k
		g = n
		h = o
		goto d
	}
	s = 176
	goto e
p:
	if x != 45 {
		goto c
	}
	K = Fn28015(m, 8774738, d+7)
	a = m.M
	if K != 0 {
		goto c
	}
	if i == 0 {
		p = n
		e = j
		f = k
		g = l
		h = n
		goto d
	}
	s = 167
	goto e
b:
	return 0
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if R&1 == r {
		c = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15908(m, V, 8985108, 472)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = Y
	goto f
q:
	T = Fn15993(m, e, b+12, 0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = r
		goto a
	}
	goto r
k:
	B = 0
	ah = Fn15979(m, h, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		c = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aj != ak {
		c = B
		goto a
	}
	goto l
m:
	Fn15908(m, C, 8985108, 503)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn19662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, al, am, i, D, an, ao, ap, aq, E, o, ar, F, p, G int32
	var j, H, as, at, au, av, I, q, aw, J, k, K, l, L, ax, ay int32
	var az, aA, N, r, aB, O, s, n, P, aC, aD, aE, aF, Q, t, aG int32
	var R, u, S, T, U, V, v, aH, aI, aJ, aK, aL, aM, w, W, x int32
	var aN, aO, aP, aQ, aR, aS, y, h, X, aT, aU, aV, aW, aX, c, aY int32
	var Y, aZ, a0, a1, a2, z, a3, d, Z, aa, a4, ab, A, ac, a5, a6 int32
	var ad, ae, af, a7, ag, a8, a9, f, ah, ba, bb, bc, bd, be, bf, B int32
	var bg, e, bh, ai, bi, bj, bk, bl, aj, bm, bn, bo, bp, bq, br, C int32
	var bs, g int32
	_, _, _, _, _, _, _ = al, aT, aV, a5, a8, be, bo
	ak = m.G0
	b = ak - 192
	m.G0 = b
	al = Fn15030(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	i = 0
m:
	D = l1 + i
	an = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ao = Fn15868(m, an)
	a = m.M
	ap = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))))
	aq = Fn15868(m, ap)
	a = m.M
	E = ao - aq
	if E != 0 {
		p = E
		goto d
	}
	o = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ar == o {
		p = o
		goto d
	}
	F = i + 1
	if uint32(F) < 5 {
		i = F
		goto m
	}
	p = o
d:
	if p == 0 {
		goto n
	}
	V = 0
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = Fn12073(m, v, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		goto p
	}
	w = v
q:
	W = base.B2i32(w == 0)
	if V&W != 0 {
		goto r
	}
	h = w
	X = W
s:
	if X != 0 {
		goto t
	}
	aV = Fn15031(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX&61440 == 16384 {
		goto u
	}
	B = Fn14348(m, h, 8992232)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if B != 0 {
		goto v
	}
w:
	Fn14323(m, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
e:
	g = 0
b:
	m.G0 = b + 192
	return g
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	g = e
	goto b
x:
	bo = Fn15033(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8986249, 233, 8685655)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 223, C, C)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	g = C
	goto b
n:
	G = l1 + 5
	j = 0
y:
	H = G + j
	as = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	at = Fn15868(m, as)
	a = m.M
	au = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[115]))))
	av = Fn15868(m, au)
	a = m.M
	I = at - av
	if I != 0 {
		k = I
		goto g
	}
	q = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aw == q {
		k = q
		goto g
	}
	J = j + 1
	if uint32(J) < 2 {
		j = J
		goto y
	}
	k = q
g:
	if k != 0 {
		goto z
	}
	K = l1 + 7
	l = 0
A:
	L = K + l
	ax = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ay = Fn15868(m, ax)
	a = m.M
	az = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[116]))))
	aA = Fn15868(m, az)
	a = m.M
	N = ay - aA
	if N != 0 {
		s = N
		goto h
	}
	r = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aB == r {
		s = r
		goto h
	}
	O = l + 1
	if uint32(O) < 10 {
		l = O
		goto A
	}
	s = r
h:
	if s != 0 {
		goto B
	}
	S = 17
C:
	T = S + l1 - 1
	U = b + 44
D:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	V = base.B2i32(k != 0)
	goto o
z:
	T = G
	U = b + 40
	goto D
B:
	n = 0
E:
	P = K + n
	aC = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15868(m, aC)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))))
	aF = Fn15868(m, aE)
	a = m.M
	Q = aD - aF
	if Q != 0 {
		u = Q
		goto i
	}
	t = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG == t {
		u = t
		goto i
	}
	R = n + 1
	if uint32(R) < 1 {
		n = R
		goto E
	}
	u = t
i:
	if u != 0 {
		goto x
	}
	S = 8
	goto C
p:
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8986249, 253, 8685655)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aL = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn15028(m, 2, aL, 9233551, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = 0
	goto q
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = Fn12073(m, x, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto F
	}
	y = x
G:
	h = y
	X = base.B2i32(y == 0)
	goto s
F:
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8986249, 253, 8685655)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn15028(m, 2, aR, 9233551, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = 0
	goto G
t:
	aT = Fn15033(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
u:
	c = Fn15906(m, 48, 8986249, 132)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if c != 0 {
		goto H
	}
I:
	Fn19663(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8986249, 178, 8594761)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 524345, z, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = z
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c + 12
	if h != 0 {
		goto J
	}
	Z = 0
K:
	if Z == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 0 {
		goto M
	}
	ab = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		goto N
	}
	A = Fn27814(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	if A != 0 {
		ae = A
		goto k
	}
	a5 = 25711524
	a6 = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn28045(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = a6
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	f = ad
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	ah = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	if f != 0 {
		g = c
		goto b
	}
	if ah != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = c
	goto b
H:
	if l1 == 0 {
		goto j
	}
	Y = Fn15919(m, l1, 8986249, 133)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	if Y != 0 {
		goto j
	}
	goto I
J:
	Z = d
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	f = 0
	goto c
k:
	af = Fn27765(m, ae)
	a = m.M
	if af == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = 4
	a8 = Fn15923(m, a7+ag, af+9, 4097)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	f = a9 + ag
	goto c
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ae = a4
	goto k
N:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	f = 0
	goto c
P:
	f = 0
	goto c
O:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8986249, 186, 8594761)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn15028(m, 2, bc, 9259068, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn19664(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
v:
	e = Fn15906(m, 48, 8986249, 132)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if e != 0 {
		goto Q
	}
l:
	Fn19663(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8986249, 161, 8700986)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 57, 524345, aj, aj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto w
Q:
	if l1 == 0 {
		goto f
	}
	ai = Fn15919(m, l1, 8986249, 133)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	if ai != 0 {
		goto f
	}
	goto l
	goto l
}
func Fn19667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, b, G, d, f, g, h, i, j, p, q, r, s, Q, R int32
	var S, T, U, y, V, W, X, t, u, v, w, k, l, n, o, H int32
	var I, z, A, B, C, Y, Z, aa, E, ab, ac, ad, ae, F, af, ag int32
	var ah, ai, x, aj, ak, J, D, al, am, K, L, an, ao, ap, aq, ar int32
	var as, N, at, O, au, av, aw, ax, ay, az, e int32
	_ = aw
	c = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	if l0 == c {
		goto i
	}
	if l1 == 0 {
		z = c
		A = c
		B = c
		C = c
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		z = c
		A = c
		B = c
		C = c
		goto f
	}
	d = l1
	f = G
	g = c
	h = c
	i = c
	j = c
	p = c
	q = c
	r = c
	s = c
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch Q - 101 {
	case 0:
		goto k
	default:
		t = g
		u = h
		v = i
		w = j
		k = p
		l = q
		n = r
		o = s
	case 4:
		goto l
	case 11:
		goto m
	case 14:
		goto n
	}
c:
	H = d + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		d = H
		f = I
		g = t
		h = u
		i = v
		j = w
		p = k
		q = l
		r = n
		s = o
		goto j
	}
	z = k
	A = l
	B = n
	C = o
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 1 {
		goto g
	}
	if B != 0 {
		goto o
	}
p:
	if A == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, ad, 8986249, 318)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	af = Fn15991(m, A, l0+20, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		e = F
		goto b
	}
g:
	if z == 0 {
		goto h
	}
	ah = Fn15974(m, z, l0+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	e = 0
b:
	m.G0 = b + 48
	return e
i:
	e = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8968418, y, 8612576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	goto b
q:
	if h == 0 {
		t = g
		u = d
		v = i
		w = j
		k = p
		l = q
		n = r
		o = d
		goto c
	}
	y = 80
	goto d
e:
	t = g
	u = h
	v = i
	w = j
	k = p
	l = q
	n = r
	o = s
	goto c
n:
	U = Fn28015(m, 8489863, f+1)
	a = m.M
	if U == 0 {
		goto q
	}
	goto e
m:
	T = Fn28015(m, 8549721, f+1)
	a = m.M
	if T != 0 {
		goto e
	}
	if i == 0 {
		t = g
		u = h
		v = d
		w = j
		k = p
		l = q
		n = d
		o = s
		goto c
	}
	y = 69
	goto d
l:
	S = Fn28015(m, 8809555, f+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if j == 0 {
		t = g
		u = h
		v = i
		w = d
		k = p
		l = d
		n = r
		o = s
		goto c
	}
	y = 58
	goto d
k:
	R = Fn28015(m, 8488953, f+1)
	a = m.M
	if R != 0 {
		goto e
	}
	if g == 0 {
		t = d
		u = h
		v = i
		w = j
		k = d
		l = q
		n = r
		o = s
		goto c
	}
	y = 47
	goto d
a:
	return 0
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, Z, 8986249, 312)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	ab = Fn15991(m, B, l0+24, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = E
		goto b
	}
	goto p
h:
	if C == 0 {
		goto r
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	aj = Fn16010(m, C, b+44, b+40)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		e = x
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J < 0 {
		e = x
		goto b
	}
	D = Fn17052(m, b+44, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D == 0 {
		e = x
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != 1 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = at
u:
	au = Fn16893(m, D, O, 0, b+36)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	aw = Fn14337(m, l0+20, 9, 8416890, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
v:
	Fn17054(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		e = 0
		goto b
	}
r:
	e = 1
	goto b
s:
	K = 0
	L = Fn16937(m, D, K, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8986249, 342, 8529915)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn15028(m, 57, 222, 8560120, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15908(m, L, 8986249, 344)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto v
t:
	O = 0
	goto u
}
func Fn20481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, bv, y, as, at, au, u, av, S, aw, ax, bw, i, ay, az, T int32
	var U, V, W, f, n, j, o, z, p, H, q, A, B, c, C, aA int32
	var v, aB, bx, g, aC, aD, by, aE, r, aF, D, aG, I, bz, s, X int32
	var Y, Z, aa, ab, ac, aH, aI, ad, J, ae, K, af, L, N, ag, aJ int32
	var t, w, ah, aK, aL, d, O, bA, bB, bC, h, aM, P, aN, bD, aO int32
	var aP, ai, bE, aQ, aR, aj, bF, aS, ak, bG, aT, aU, al, bH, aV, aW int32
	var am, bI, aX, an, bJ, aY, aZ, a0, ao, bK, a1, k, l, bL, bM, E int32
	var bN, ap, Q, a2, aq, a3, e, ar, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bO, bd, be, bP, bf, bg, bh, bi, F, bj int32
	var G, R, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, b, bu int64
	x = 0
	bv = m.G0
	y = bv - 16
	m.G0 = y
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as == x {
		goto p
	}
	at = l0
	au = x
	u = x
	av = as
	S = 67
	aw = x
q:
	ax = at + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av&255)+uint32(_consts[118]))))
	i = bw | au<<8
	if i <= 1668050785 {
		goto r
	}
	if i == 1668050786 {
		az = aw
		goto j
	}
	if i == 1952807028 {
		az = u
		goto j
	}
	T = i
k:
	U = T
	V = u
	W = 0
l:
	n = ax
	o = U
	p = u
	q = W
	B = S
	C = V
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
g:
	switch H {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aE = by
	r = z
	aF = j << 8
	D = 66
u:
	aG = aE & 255
	if aG == 0 {
		t = r
		w = D
		goto c
	}
	I = f + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[118]))))
	s = aF | bz
	if s == 1667785074 {
		ac = I
		aH = s
		aI = c
		goto m
	}
	if s == 1668050786 {
		X = I
		Y = s
		Z = r
		aa = D
		ab = c
		goto n
	}
	if s != 1952807028 {
		goto v
	}
	X = I
	Y = s
	Z = r
	aa = D
	ab = r
n:
	n = X
	o = Y
	p = Z
	q = 2
	B = aa
	C = ab
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
	goto g
c:
	if l1 != 0 {
		goto w
	}
x:
	m.G0 = y + 16
	return base.I32_extend8_s(w)
p:
	t = x
	w = 67
	goto c
y:
	t = L
	w = N
	goto c
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aJ != 0 {
		at = K
		au = af
		u = L
		av = aJ
		S = N
		aw = ag
		goto q
	}
	goto y
i:
	if J&16777215 != 6909556 {
		goto z
	}
	t = c
	w = 68
	goto c
o:
	ad = f
	J = j
	ae = A
	goto i
m:
	K = ac
	af = aH
	L = ac
	N = 66
	ag = aI
	goto h
A:
	U = ay
	V = u
	W = 1
	goto l
j:
	U = i
	V = az
	W = 2
	goto l
B:
	ay = 1651273570
	switch S&255 - 67 {
	case 0, 2:
		goto A
	default:
		T = ay
		goto k
	}
r:
	if i == 1651273570 {
		goto B
	}
	if i != 1667785074 {
		T = i
		goto k
	}
	ac = ax
	aH = i
	aI = u
	goto m
v:
	n = I
	o = s
	p = r
	q = 0
	B = D
	C = r
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
	goto g
C:
	if g != 1667785074 {
		ad = v
		J = g
		ae = aB
		goto i
	}
	K = v
	af = g
	L = v
	N = 66
	ag = c
	goto h
D:
	if base.B2i32(g != 1668050786)&base.B2i32(g != 1952807028) != 0 {
		ad = v
		J = g
		ae = aB
		goto i
	}
	X = v
	Y = g
	Z = c
	aa = A
	ab = c
	goto n
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aC == 40 {
		goto E
	}
	aD = z
F:
	aE = aC
	r = aD
	aF = 1819238912
	D = 65
	goto u
s:
	if base.B2i32(j != 1919246700)&base.B2i32(j != 1718382433)&base.B2i32(j != 1685026146) != 0 {
		goto o
	}
	if A&255 != 67 {
		goto o
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA == 0 {
		goto G
	}
	v = f + 1
	aB = 69
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[118]))))
	g = bx | j<<8
	if 1668050785 < g {
		goto D
	}
	if g != 1651273570 {
		goto C
	}
	n = v
	o = g
	p = c
	q = 1
	f = n
	j = o
	z = p
	H = q
	goto g
G:
	t = c
	w = 69
	goto c
E:
	aD = f
	goto F
z:
	K = ad
	af = J
	L = c
	N = ae
	ag = c
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	ah = 1
	if 66 < uint32(w&255) {
		F = ah
		goto e
	}
	if t == 0 {
		goto H
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		F = ah
		goto e
	}
	aL = aK
	d = t
I:
	if 246 <= uint32((aL-58)&255) {
		goto J
	}
	bh = d + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi != 0 {
		aL = bi
		d = bh
		goto I
	}
	F = ah
e:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(F)
	goto x
H:
	F = 5
	goto e
J:
	G = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O == 45 {
		goto K
	}
	switch O - 43 {
	case 0:
		goto L
	default:
		ap = d
		Q = O
		bk = G
	case 5:
		goto M
	}
N:
	if uint32((Q-58)&255) < 246 {
		goto d
	}
	if Q&255 == 48 {
		goto O
	}
	e = ap
	ar = Q
P:
	if 10 <= uint32((ar-48)&255) {
		b = G
		goto a
	}
	bl = base.I64_extend_i32_u(ar) & 15
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((a4-48)&255) {
		b = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(a4)&15
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((a5-48)&255) {
		b = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(a5)&15
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((a6-48)&255) {
		b = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(a6)&15
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((a7-48)&255) {
		b = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(a7)&15
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((a8-48)&255) {
		b = bp
		goto a
	}
	bq = bp*10 + base.I64_extend_i32_u(a8)&15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((a9-48)&255) {
		b = bq
		goto a
	}
	br = bq*10 + base.I64_extend_i32_u(a9)&15
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((ba-48)&255) {
		b = br
		goto a
	}
	bs = br*10 + base.I64_extend_i32_u(ba)&15
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((bb-48)&255) {
		b = bs
		goto a
	}
	bt = bs*10 + base.I64_extend_i32_u(bb)&15
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((bc-48)&255) {
		b = bt
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((bO-48)&255) < 10 {
		goto d
	}
	b = bt*10 + base.I64_extend_i32_u(bc)&15
a:
	if 2147483647 < b+bk {
		goto d
	}
	if O == 45 {
		goto Q
	}
	bu = b
R:
	bd = base.I32_wrap_i64(bu)
S:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bd
d:
	be = 254
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bf = base.I32_div_s(bP, int32(4))
	if be <= bf {
		goto T
	}
	bg = bf
U:
	F = bg + 1
	goto e
f:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ap = E
	Q = bN
	bk = R
	goto N
K:
	E = d + 1
	R = -1
	goto f
L:
	E = d + 1
	R = G
	goto f
M:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bA|32 != 120 {
		E = d
		R = G
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[119]))))
	if bC&8 == 0 {
		E = d
		R = G
		goto f
	}
	h = d
V:
	aM = h + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if P == 48 {
		h = aM
		goto V
	}
	aN = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[119]))))
	if bD&8 == aN {
		k = aN
		l = 0
		goto b
	}
	aO = 1
	aP = (int32(uint32(base.I32_extend8_s(P<<(uint(aO)%32)))>>7)&9 + P) & 15
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[119]))))
	if bE&8 == 0 {
		k = aP
		l = aO
		goto b
	}
	aQ = 4
	aR = (int32(uint32(base.I32_extend8_s(ai<<1))>>7)&9+ai)&15 | aP<<(uint(aQ)%32)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+aQ))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[119]))))
	if bF&8 == 0 {
		goto W
	}
	aS = (int32(uint32(base.I32_extend8_s(aj<<1))>>7)&9+aj)&15 | aR<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[119]))))
	if bG&8 == 0 {
		k = aS
		l = 3
		goto b
	}
	aT = 4
	aU = (int32(uint32(base.I32_extend8_s(ak<<1))>>7)&9+ak)&15 | aS<<(uint(aT)%32)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[119]))))
	if bH&8 == 0 {
		k = aU
		l = aT
		goto b
	}
	aV = 7
	aW = (int32(uint32(base.I32_extend8_s(al<<1))>>(uint(aV)%32))&9+al)&15 | aU<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+aV))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[119]))))
	if bI&8 == 0 {
		goto X
	}
	aX = (int32(uint32(base.I32_extend8_s(am<<1))>>7)&9+am)&15 | aW<<4
	bj = 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[119]))))
	if bJ&bj == 0 {
		k = aX
		l = 6
		goto b
	}
	aY = 7
	aZ = 9
	a0 = (int32(uint32(base.I32_extend8_s(an<<1))>>(uint(aY)%32))&aZ+an)&15 | aX<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[119]))))
	if bK&8 == 0 {
		k = a0
		l = aY
		goto b
	}
	a1 = a0 << 4
	if a1 < 0 {
		goto d
	}
	k = a1 | (int32(uint32(base.I32_extend8_s(ao<<1))>>7)&9+ao)&15
	l = 8
b:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+l+1))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[119]))))
	if bM&8 == 0 {
		bd = k
		goto S
	}
	goto d
W:
	k = aR
	l = 2
	goto b
X:
	k = aW
	l = 5
	goto b
O:
	a2 = ap
Y:
	aq = a2 + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a3 == 48 {
		a2 = aq
		goto Y
	}
	e = aq
	ar = a3
	goto P
Q:
	bu = 0 - b
	goto R
T:
	bg = be
	goto U
}
func Fn20972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cw, b, cx, cy, cz, cA, i, cB, cC, cD, T, cE, U, V, cF, W int32
	var I, X, Y, Z, aa, ab, cG, cH, cI, cJ, cK, J, cL, ac, ad, cM int32
	var j, cN, cO, cP, ae, cQ, af, ag, cR, ah, K, ai, aj, ak, al, am int32
	var cS, cT, cU, cV, cW, L, cX, an, ao, cY, N, ap, cZ, c, c0, c1 int32
	var aq, ar, c2, c3, as, at, w, au, c4, c5, c6, av, aw, c7, ax, ay int32
	var c8, az, c9, da, db, dc, dd, aA, aB, de, aC, df, C, D, dg, d int32
	var dh, di, aD, aE, dj, dk, aF, aG, x, aH, dl, dm, dn, aI, aJ, do int32
	var aK, aL, dp, aM, dq, dr, ds, dt, du, aN, aO, dv, aP, E, aQ, aR int32
	var aS, dw, dx, O, aT, dy, e, dz, dA, aU, aV, dB, dC, aW, aX, y int32
	var aY, dD, dE, dF, aZ, a0, dG, a1, a2, dH, a3, dI, dJ, dK, dL, dM int32
	var a4, a5, dN, a6, a7, a8, P, dO, f, dP, dQ, a9, ba, dR, dS, bb int32
	var bc, z, bd, dT, dU, dV, be, bf, dW, bg, bh, dX, bi, dY, dZ, d0 int32
	var d1, d2, bj, bk, d3, d4, bl, F, G, d5, g, d6, d7, bm, bn, d8 int32
	var d9, bo, bp, A, bq, ea, eb, ec, br, bs, ed, bt, bu, ee, bv, ef int32
	var eg, eh, ei, ej, bw, bx, ek, by, H, bz, bA, bB, el, em, Q, bC int32
	var en, h, eo, ep, bD, bE, eq, er, bF, bG, B, bH, es, et, eu, bI int32
	var bJ, ev, bK, bL, ew, bM, ex, ey, ez, eA, eB, bN, bO, eC, bP, bQ int32
	var bR, bS, bT, bU, k, eD, eE, eF, bV, eG, bW, bX, eH, bY, R, bZ int32
	var b0, b1, b2, b3, eI, eJ, eK, eL, eM, S, eN, b4, b5, eO, b6, eP int32
	var eQ, eR int32
	var b7, n, b8, eS, eT, b9, o, ca, eU, eV, l, eW, p, cb, cc, q int64
	var cd, ce, cf, r, cg, ch, ci, cj, s, ck, cl, t, cm, cn, co, u int64
	var cp, cq, cr, cs, ct, cu, v, cv, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6 float64
	cw = m.G0
	b = cw - 160
	m.G0 = b
	cx = Fn20964(m, l0, 1, l2, b+112)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto h
	}
	cz = Fn20964(m, l0, 1, l2+4, b - -64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto h
	}
	i = b + 112
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if cB != 0 {
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if cC == 0 {
		goto l
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(i)))
	if 464269060800000 <= uint64(b7) {
		goto m
	}
	b8 = base.I64_div_u_s(b7+43200000, int64(86400000))
	T = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(b8), float64(32044.75)), float64(36524.25)))
	cE = base.I32_div_s(T+48, int32(-4))
	U = base.I32_wrap_i64(b8) + T + cE + 1498
	V = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(U), float64(-122.1)), float64(365.25)))
	cF = base.I32_div_u_s(V&32767*36525, int32(100))
	W = U - cF
	I = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(W), float64(30.6001)))
	if I < 14 {
		goto n
	}
	X = -13
o:
	Y = X + I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(I), float64(30.6001)))
	if 2 < Y {
		goto p
	}
	Z = -4715
q:
	aa = Z + V
	ab = 8
r:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+41)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(i+ab))) = aa
i:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+42)))
	if cH == 0 {
		goto s
	}
t:
	j = b - -64
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if cN != 0 {
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if cO == 0 {
		goto u
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(j)))
	if 464269060800000 <= uint64(b9) {
		goto v
	}
	ca = base.I64_div_u_s(b9+43200000, int64(86400000))
	ae = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ca), float64(32044.75)), float64(36524.25)))
	cQ = base.I32_div_s(ae+48, int32(-4))
	af = base.I32_wrap_i64(ca) + ae + cQ + 1498
	ag = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(af), float64(-122.1)), float64(365.25)))
	cR = base.I32_div_u_s(ag&32767*36525, int32(100))
	ah = af - cR
	K = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ah), float64(30.6001)))
	if K < 14 {
		goto w
	}
	ai = -13
x:
	aj = ai + K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(K), float64(30.6001)))
	if 2 < aj {
		goto y
	}
	ak = -4715
z:
	al = ak + ag
	am = 8
A:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(j+am))) = al
j:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if cT == 0 {
		goto B
	}
C:
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if eW <= l {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 != P {
		goto E
	}
F:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	F = d4 - bl
	if F < 0 {
		goto G
	}
	G = F
H:
	if G != 0 {
		goto I
	}
J:
	by = a8 - P + F>>31
	co = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if co < l {
		goto K
	}
	bP = G
	bQ = by
	cs = co
L:
	bR = bP
	bS = bQ
	ct = cs - l
	bT = 45
M:
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+153)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct + 148699540800000
	k = b + 112
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	if eD != 0 {
		goto k
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if eE == 0 {
		goto N
	}
	cu = *(*int64)(unsafe.Add(a, uint32(k)))
	if 464269060800000 <= uint64(cu) {
		goto O
	}
	cv = base.I64_div_u_s(cu+43200000, int64(86400000))
	bV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cv), float64(32044.75)), float64(36524.25)))
	eG = base.I32_div_s(bV+48, int32(-4))
	bW = base.I32_wrap_i64(cv) + bV + eG + 1498
	bX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(bW), float64(-122.1)), float64(365.25)))
	eH = base.I32_div_u_s(bX&32767*36525, int32(100))
	bY = bW - eH
	R = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bY), float64(30.6001)))
	if R < 14 {
		goto P
	}
	bZ = -13
Q:
	b0 = bZ + R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bY - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(R), float64(30.6001)))
	if 2 < b0 {
		goto R
	}
	b1 = -4715
S:
	b2 = b1 + bX
	b3 = 8
T:
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(k+b3))) = b2
k:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+42)))
	if eJ == 0 {
		goto U
	}
V:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = eZ
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b+24))) = e6
	b6 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	eP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eP - 1
	Fn19939(m, b+40, 8772747, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn20857(m, l0, b+40)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
h:
	m.G0 = b + 160
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294969296
	aa = 1
	ab = 16
	goto r
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(i))) = n
	cD = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(cD)
	goto i
n:
	X = -1
	goto o
p:
	Z = -4716
	goto q
s:
	Fn20965(m, i)
	a = m.M
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+42)) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	cK = cJ & 254
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(cK)
	eS = *(*int64)(unsafe.Add(a, uint32(i)))
	eT = base.I64_rem_s(eS+43200000, int64(86400000))
	J = base.I32_wrap_i64(eT)
	cL = base.I32_div_s(J, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cL
	ac = 60000
	ad = base.I32_div_s(J, ac)
	cM = base.I32_rem_s(base.I32_extend16_s(ad), int32(60))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cM
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_div(base.F64_convert_i32_s(J-ad*ac), float64(1000))
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294969296
	al = 1
	am = 16
	goto A
v:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cP)
	goto j
w:
	ai = -1
	goto x
y:
	ak = -4716
	goto z
B:
	Fn20965(m, j)
	a = m.M
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	cW = cV & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cW)
	eU = *(*int64)(unsafe.Add(a, uint32(j)))
	eV = base.I64_rem_s(eU+43200000, int64(86400000))
	L = base.I32_wrap_i64(eV)
	cX = base.I32_div_s(L, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cX
	an = 60000
	ao = base.I32_div_s(L, an)
	cY = base.I32_rem_s(base.I32_extend16_s(ao), int32(60))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cY
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_div(base.F64_convert_i32_s(L-ao*an), float64(1000))
	goto C
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N != ap {
		goto W
	}
X:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	df = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = aC - df
	if C < 0 {
		goto Y
	}
	D = C
Z:
	if D != 0 {
		goto aa
	}
ab:
	aP = N - ap + C>>31
	cf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if l < cf {
		goto ac
	}
	a6 = D
	a7 = aP
	cj = cf
ad:
	bR = a6
	bS = a7
	ct = l - cj
	bT = 43
	goto M
W:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	c = b - -64
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if c0 != 0 {
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if c1 == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ar-10000) < 4294952583 {
		goto af
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = ar
	at = c2
	w = c3
ag:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if au&1 == 0 {
		goto ah
	}
af:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(c4)
ai:
	goto X
b:
	goto ai
ah:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c5)
	c6 = base.B2i32(w < 3)
	if w < 3 {
		goto aj
	}
	av = w
ak:
	aw = 306001
	c7 = base.I32_div_s(av*aw+aw, int32(10000))
	ax = as - c6
	ay = 100
	c8 = base.I32_div_u_s(ax*36525+172251900, ay)
	az = (ax + 4800) & 65535
	c9 = base.I32_div_u_s(az, ay)
	da = base.I32_div_u_s(az, int32(400))
	cb = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(at+c7+c8-c9+da+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cb
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if db == 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	cc = base.I64_extend_i32_s(dc*60000+dd*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e0, float64(1000)), float64(0.5))) + cb)
	*(*int64)(unsafe.Add(a, uint32(c))) = cc
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto b
	}
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	de = au&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(c))) = cc - base.I64_extend_i32_s(aA*60000)
	goto b
ae:
	aq = 1
	as = 2000
	at = aq
	w = aq
	goto ag
aj:
	av = w + 12
	goto ak
Y:
	D = C + 12
	goto Z
aa:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	d = b - -64
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if dh != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if di == 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aE-10000) < 4294952583 {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = aE
	aG = dj
	x = dk
an:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aH&1 == 0 {
		goto ao
	}
am:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	dl = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dl)
ap:
	goto ab
c:
	goto ap
ao:
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dm)
	dn = base.B2i32(x < 3)
	if x < 3 {
		goto aq
	}
	aI = x
ar:
	aJ = 306001
	do = base.I32_div_s(aI*aJ+aJ, int32(10000))
	aK = aF - dn
	aL = 100
	dp = base.I32_div_u_s(aK*36525+172251900, aL)
	aM = (aK + 4800) & 65535
	dq = base.I32_div_u_s(aM, aL)
	dr = base.I32_div_u_s(aM, int32(400))
	cd = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aG+do+dp-dq+dr+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cd
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if ds == 0 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e1 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	ce = base.I64_extend_i32_s(dt*60000+du*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e1, float64(1000)), float64(0.5))) + cd)
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aN == 0 {
		goto c
	}
	aO = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	dv = aH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(d))) = ce - base.I64_extend_i32_s(aN*60000)
	goto c
al:
	aD = 1
	aF = 2000
	aG = aD
	x = aD
	goto an
aq:
	aI = x + 12
	goto ar
ac:
	E = D
	aQ = aP
as:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR - aS
	if aR <= aS {
		goto at
	}
au:
	dx = base.B2i32(E <= 0)
	if E <= 0 {
		goto av
	}
	O = E - 1
aw:
	aT = aQ - dx
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dy)
	e = b - -64
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if dz != 0 {
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if dA == 0 {
		goto ax
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aV-10000) < 4294952583 {
		goto ay
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = aV
	aX = dB
	y = dC
az:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if aY&1 == 0 {
		goto aA
	}
ay:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	dD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dD)
aB:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if l < ci {
		E = O
		aQ = aT
		goto as
	}
	a6 = O
	a7 = aT
	cj = ci
	goto ad
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 12
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw - 1
	goto au
av:
	O = 11
	goto aw
d:
	goto aB
aA:
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(dE)
	dF = base.B2i32(y < 3)
	if y < 3 {
		goto aC
	}
	aZ = y
aD:
	a0 = 306001
	dG = base.I32_div_s(aZ*a0+a0, int32(10000))
	a1 = aW - dF
	a2 = 100
	dH = base.I32_div_u_s(a1*36525+172251900, a2)
	a3 = (a1 + 4800) & 65535
	dI = base.I32_div_u_s(a3, a2)
	dJ = base.I32_div_u_s(a3, int32(400))
	cg = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aX+dG+dH-dI+dJ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cg
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if dK == 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e2 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	ch = base.I64_extend_i32_s(dL*60000+dM*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e2, float64(1000)), float64(0.5))) + cg)
	*(*int64)(unsafe.Add(a, uint32(e))) = ch
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto d
	}
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a5
	dN = aY&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dN)
	*(*int64)(unsafe.Add(a, uint32(e))) = ch - base.I64_extend_i32_s(a4*60000)
	goto d
ax:
	aU = 1
	aW = 2000
	aX = aU
	y = aU
	goto az
aC:
	aZ = y + 12
	goto aD
E:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	f = b - -64
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if dP != 0 {
		goto e
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if dQ == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ba-10000) < 4294952583 {
		goto aF
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = ba
	bc = dR
	z = dS
aG:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if bd&1 == 0 {
		goto aH
	}
aF:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	dT = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(dT)
aI:
	goto F
e:
	goto aI
aH:
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(dU)
	dV = base.B2i32(z < 3)
	if z < 3 {
		goto aJ
	}
	be = z
aK:
	bf = 306001
	dW = base.I32_div_s(be*bf+bf, int32(10000))
	bg = bb - dV
	bh = 100
	dX = base.I32_div_u_s(bg*36525+172251900, bh)
	bi = (bg + 4800) & 65535
	dY = base.I32_div_u_s(bi, bh)
	dZ = base.I32_div_u_s(bi, int32(400))
	ck = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bc+dW+dX-dY+dZ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ck
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if d0 == 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e3 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	cl = base.I64_extend_i32_s(d1*60000+d2*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e3, float64(1000)), float64(0.5))) + ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cl
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bj == 0 {
		goto e
	}
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bk
	d3 = bd&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(f))) = cl - base.I64_extend_i32_s(bj*60000)
	goto e
aE:
	a9 = 1
	bb = 2000
	bc = a9
	z = a9
	goto aG
aJ:
	be = z + 12
	goto aK
G:
	G = F + 12
	goto H
I:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	g = b - -64
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if d6 != 0 {
		goto f
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if d7 == 0 {
		goto aL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bn-10000) < 4294952583 {
		goto aM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = bn
	bp = d8
	A = d9
aN:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if bq&1 == 0 {
		goto aO
	}
aM:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(ea)
aP:
	goto J
f:
	goto aP
aO:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(eb)
	ec = base.B2i32(A < 3)
	if A < 3 {
		goto aQ
	}
	br = A
aR:
	bs = 306001
	ed = base.I32_div_s(br*bs+bs, int32(10000))
	bt = bo - ec
	bu = 100
	ee = base.I32_div_u_s(bt*36525+172251900, bu)
	bv = (bt + 4800) & 65535
	ef = base.I32_div_u_s(bv, bu)
	eg = base.I32_div_u_s(bv, int32(400))
	cm = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bp+ed+ee-ef+eg+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cm
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if eh == 0 {
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	cn = base.I64_extend_i32_s(ei*60000+ej*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e4, float64(1000)), float64(0.5))) + cm)
	*(*int64)(unsafe.Add(a, uint32(g))) = cn
	bw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bw == 0 {
		goto f
	}
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bx
	ek = bq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(ek)
	*(*int64)(unsafe.Add(a, uint32(g))) = cn - base.I64_extend_i32_s(bw*60000)
	goto f
aL:
	bm = 1
	bo = 2000
	bp = bm
	A = bm
	goto aN
aQ:
	br = A + 12
	goto aR
K:
	H = G
	bz = by
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA + 1
	if 12 <= bA {
		goto aT
	}
aU:
	em = base.B2i32(H <= 0)
	if H <= 0 {
		goto aV
	}
	Q = H - 1
aW:
	bC = bz - em
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(en)
	h = b - -64
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if eo != 0 {
		goto g
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if ep == 0 {
		goto aX
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bE-10000) < 4294952583 {
		goto aY
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	er = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = bE
	bG = eq
	B = er
aZ:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if bH&1 == 0 {
		goto a0
	}
aY:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(h))) = u
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(es)
a1:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cr < l {
		H = Q
		bz = bC
		goto aS
	}
	bP = Q
	bQ = bC
	cs = cr
	goto L
aT:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	el = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el + bB
	goto aU
aV:
	Q = 11
	goto aW
g:
	goto a1
a0:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(et)
	eu = base.B2i32(B < 3)
	if B < 3 {
		goto a2
	}
	bI = B
a3:
	bJ = 306001
	ev = base.I32_div_s(bI*bJ+bJ, int32(10000))
	bK = bF - eu
	bL = 100
	ew = base.I32_div_u_s(bK*36525+172251900, bL)
	bM = (bK + 4800) & 65535
	ex = base.I32_div_u_s(bM, bL)
	ey = base.I32_div_u_s(bM, int32(400))
	cp = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bG+ev+ew-ex+ey+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cp
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if ez == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e5 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	cq = base.I64_extend_i32_s(eA*60000+eB*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e5, float64(1000)), float64(0.5))) + cp)
	*(*int64)(unsafe.Add(a, uint32(h))) = cq
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bN == 0 {
		goto g
	}
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bO
	eC = bH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(h))) = cq - base.I64_extend_i32_s(bN*60000)
	goto g
aX:
	bD = 1
	bF = 2000
	bG = bD
	B = bD
	goto aZ
a2:
	bI = B + 12
	goto a3
N:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294969296
	b2 = 1
	b3 = 16
	goto T
O:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	eF = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(eF)
	goto k
P:
	bZ = -1
	goto Q
R:
	b1 = -4716
	goto S
U:
	Fn20965(m, k)
	a = m.M
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	eM = eL & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(eM)
	eX = *(*int64)(unsafe.Add(a, uint32(k)))
	eY = base.I64_rem_s(eX+43200000, int64(86400000))
	S = base.I32_wrap_i64(eY)
	eN = base.I32_div_s(S, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eN
	b4 = 60000
	b5 = base.I32_div_s(S, b4)
	eO = base.I32_rem_s(base.I32_extend16_s(b5), int32(60))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = eO
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_div(base.F64_convert_i32_s(S-b5*b4), float64(1000))
	goto V
}
func Fn21196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, t, u, v, w, j, b, x, y, z, A, B, C, D, E int32
	var F, G, k, c, H, I, J, K, L, N, O, P, Q, R, l, d int32
	var S, T, U, V, W, X, Y, Z, aa, ab, n, e, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, o, am, f, p, an, g, h, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, q, ay, i, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, D, L, O, W, Y, ag, ai, as, au, aD, aF
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 5 <= s {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < 2 {
		goto b
	}
	Fn21199(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	j = l1 + 36
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	k = l1 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = l1 + 24
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	n = l1 + 76
	e = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if e != 0 {
		goto k
	}
l:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if o < am {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i != 0 {
		goto o
	}
p:
	return
c:
	Fn21195(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
q:
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = E - 1
	goto r
g:
	H = *(*int32)(unsafe.Add(a, _consts[120]))
	if H != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = P - 1
	goto t
i:
	S = *(*int32)(unsafe.Add(a, _consts[120]))
	if S != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
u:
	T = *(*int32)(unsafe.Add(a, _consts[122]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = Z - 1
	goto v
k:
	ac = *(*int32)(unsafe.Add(a, _consts[120]))
	if ac != 0 {
		goto w
	}
x:
	ak = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[ak].(func(*base.Module, int32))(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto l
w:
	ad = *(*int32)(unsafe.Add(a, _consts[122]))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 25704416
	ah = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = ah - ae
	ai = 25704452
	aj = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aj - 1
	goto x
m:
	f = 16
	p = 0
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	g = an + f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	q = p + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q < ay {
		f = f + 32
		p = q
		goto y
	}
	goto n
z:
	ao = *(*int32)(unsafe.Add(a, _consts[120]))
	if ao != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aw].(func(*base.Module, int32))(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25704416
	at = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = at - aq
	au = 25704452
	av = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = av - 1
	goto C
o:
	az = *(*int32)(unsafe.Add(a, _consts[120]))
	if az != 0 {
		goto D
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aH].(func(*base.Module, int32))(m, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto p
D:
	aA = *(*int32)(unsafe.Add(a, _consts[122]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 25704416
	aE = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = aE - aB
	aF = 25704452
	aG = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aG - 1
	goto E
}
func Fn21463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, k, Q, s, R, S, T, U, V, W, b, l, X, t, Y int32
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, ai, aj, n, v, ak, al int32
	var am, an, w, ao, ap, aq, ar, e, x, as, at, au, av, y, aw, ax int32
	var ay, az, f, g, z, A, B, o, C, aA, D, aB, h, E, aC, F int32
	var i, G, aD, H, aE, aF, aG, I, p, aH, aI, aJ, J, aK, q, aL int32
	var aM, aN, aO, aP, r, j, K, d, L, N, O int64
	_ = aE
	P = m.G0
	c = P - 144
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if l1 == 0 {
		q = k
		goto f
	}
	if k&1 == 0 {
		q = k
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Q&8 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if s != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	if T <= 0 {
		goto d
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	Fn21522(m, l1, 8529084, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(W)+144))
	l = b + 1056
	Fn22200(m, l)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
	if b == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if X&8 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if t != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	if aa <= 0 {
		goto c
	}
n:
	Fn21522(m, b, 8713194, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto a
	}
o:
	Fn21464(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto p
	}
	n = b + 1056
	Fn22200(m, n)
	a = m.M
	v = c + 32
	aO = *(*int64)(unsafe.Add(a, uint32(n)))
	aP = *(*int64)(unsafe.Add(a, uint32(v)))
	r = aO - aP
	if 9223372036854774 < r {
		goto q
	}
	if r < -9223372036854774 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = base.I32_div_s(ak-al, int32(1000))
	j = base.I64_extend_i32_s(am) + r*1000
g:
	if 0 <= j {
		goto s
	}
	e = c + 48
	x = c - -64
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = K
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = x
t:
	as = Fn21465(m, l0, c+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = 1000
	A = 0 - base.I32_wrap_i64(j)
	if z <= A {
		goto v
	}
	B = A
w:
	d = base.I64_extend_i32_s(B)
	if f == 0 {
		goto e
	}
	if g == 0 {
		goto e
	}
	o = f
	C = g
x:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA == -1 {
		goto y
	}
	L = 2147483647
	if uint64(L) <= uint64(d) {
		goto z
	}
	N = d
A:
	if 0 < d {
		goto B
	}
	O = d >> 63
C:
	aB = Fn12032(m, f, g, base.I32_wrap_i64(O))
	a = m.M
	if aB <= 0 {
		goto h
	}
	h = f
	E = g
D:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == -1 {
		goto i
	}
	F = h + 6
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if i&12288 == 0 {
		goto i
	}
	if i&4096 != 0 {
		goto E
	}
	G = int32(uint32(i)>>13) & 1
F:
	aD = i | G
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aD)
i:
	H = E - 1
	if H != 0 {
		h = h + 8
		E = H
		goto D
	}
h:
	Fn21859(m, c+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG != 0 {
		goto o
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto G
	}
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	q = aK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = q & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aL)
	m.G0 = c + 144
	return
k:
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if R <= 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < S {
		goto l
	}
	goto d
b:
	return
m:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Y <= 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < Z {
		goto n
	}
	goto c
p:
	if b == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if af&8 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if u != 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	if ai <= 0 {
		goto a
	}
I:
	Fn21522(m, b, 8402830, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
H:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ag <= 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < ah {
		goto I
	}
	goto a
q:
	j = 9223372036854775807
	goto g
r:
	j = int64(-9223372036854775807 - 1)
	goto g
s:
	if b == 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if an&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if w != 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, _consts[125]))
	if aq <= 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8818183
	Fn21522(m, b, 8579799, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
J:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ao <= 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < ap {
		goto K
	}
	goto a
u:
	Fn21859(m, c+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if av&8 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if y != 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, _consts[125]))
	if ay <= 0 {
		goto a
	}
M:
	Fn21522(m, b, 8903982, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
L:
	aw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aw <= 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < ax {
		goto M
	}
	goto a
v:
	B = z
	goto w
e:
	aE = Fn22204(m, d)
	a = m.M
	goto h
y:
	D = C - 1
	if D != 0 {
		o = o + 8
		C = D
		goto x
	}
	goto e
z:
	N = L
	goto A
B:
	O = N
	goto C
E:
	G = 3
	goto F
G:
	p = I
N:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn21636(m, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn21461(m, b, aH, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		p = J
		goto N
	}
	goto j
	goto j
}
func Fn21700(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, B, d, C, D, E, r, c, e, i, F, s, G, H, I, J int32
	var j, K, t, L, N, O, P, k, Q, u, R, S, T, U, b, l int32
	var o, v, h, p, V, w, x, y, z, W, X, Y, Z, A, q, n int32
	var aa, ab, ac, ad, ae, f int32
	var af, ag, ah int64
	g = 0
	B = m.G0
	d = B - 48
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if C == g {
		f = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	if D&16 != 0 {
		f = g
		goto b
	}
	Fn21704(m, l0, d+40, d+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c < 0 {
		goto f
	}
	if r < 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+440))
	ag = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if af == ag {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if k == 0 {
		b = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if Q&8 == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	if u != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	if T <= 0 {
		b = c
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn21522(m, k, 8498595, d+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	b = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = b
	ah = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = ah
	l = 0
	o = d + 28
	v = 16409
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(l)
	if l0 == l {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if h == 0 {
		goto j
	}
	p = h << 1
k:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p+(l0+84)))))
	if v == V {
		goto d
	}
	w = p - 2
	if w != 0 {
		p = w
		goto k
	}
	if 14 < uint32(h) {
		goto d
	}
	x = h
l:
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+x<<(uint(y)%32))+86)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	z = h + y
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(z)
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	A = d + 28
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if q == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa != 764702 {
		goto e
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n)+84)))
	if uint32(ab) < uint32(q) {
		goto e
	}
	ac = q - 1
	*(*uint16)(unsafe.Add(a, uint32(n)+84)) = uint16(ac)
e:
	if Y != -1 {
		f = l
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	ae = ad | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(ae)
	f = 11
b:
	m.G0 = d + 48
	return f
c:
	return 0
f:
	if r < 0 {
		f = g
		goto b
	}
	e = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i == 0 {
		b = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1032)))
	if F&8 == 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+2024))
	if s != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[125]))
	if I <= 0 {
		b = e
		goto a
	}
n:
	Fn21522(m, i, 8621916, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = e
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if G <= 0 {
		b = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < H {
		goto n
	}
	b = e
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if j == 0 {
		b = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1032)))
	if K&8 == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+2024))
	if t != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, _consts[125]))
	if O <= 0 {
		b = c
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn21522(m, j, 8806985, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	b = c
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if L <= 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < N {
		goto p
	}
	b = c
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if R <= 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < S {
		goto i
	}
	b = c
	goto a
j:
	x = l
	goto l
}
func Fn21948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, C, D, f, H, g, I, t, c, u, h, J, K, o, L, i int32
	var N, O, p, P, b, Q, R, S, T, v, w, U, x, y, V, W int32
	var n, d, z, A, j, X, Y, q, Z, k, aa, ab, r, ac, l, ad int32
	var ae, af, ag, B, ah, s, ai, aj int32
	var e, E, ak, al, am, an, F, ao, ap int64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1756)))
	C = G & 1
	if C != 0 {
		goto i
	}
j:
	return C
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1 + 1728
	H = m.G0
	g = H - 32
	m.G0 = g
	if D == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if I&1 == 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	t = g
	c = D
	u = g
g:
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if e < E {
		goto k
	}
	if e <= E {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if e <= al {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if O == 0 {
		b = i
		goto c
	}
	p = i
m:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	P = *(*int32)(unsafe.Add(a, uint32(p+4)))
	t = p
	c = P
	goto g
a:
	m.G0 = g + 32
	goto j
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if am != e {
		goto a
	}
	if b != f {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto p
	}
	if y != 0 {
		goto q
	}
	B = 0
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ah
	s = B
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	aj = ai & 254
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
s:
	b = c
	goto c
b:
	goto s
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ak <= e {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		b = h
		goto c
	}
	o = h
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	c = L
	u = o
	goto g
t:
	o = c
	goto u
l:
	p = c
	goto m
n:
	v = b
v:
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		goto a
	}
	if w != f {
		v = w
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = b
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(x))) = an
	s = x
	goto d
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = V
	goto d
q:
	W = m.G0
	n = W - 32
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	d = y
	z = n
	A = n
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if e < F {
		goto w
	}
	if e <= F {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if e <= ap {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ab == 0 {
		l = k
		goto f
	}
	r = k
y:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d = ac
	z = r
	goto h
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	B = l
	goto r
z:
	l = d
	goto f
e:
	goto z
w:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if ao <= e {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		l = j
		goto f
	}
	q = j
B:
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	d = Z
	A = q
	goto h
A:
	q = d
	goto B
x:
	r = d
	goto y
}
func Fn22687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, aq, C, ar, D, as, E, F, G, H, I, f, j, J, K, L int32
	var N, O, P, b, c, k, l, s, t, Q, at, au, d, R, av, e int32
	var n, aw, u, ax, ay, S, az, v, o, aA, p, aB, q, aC, T, r int32
	var U, aD, w, aE, V, aF, W, aG, X, aH, x, aI, aJ, aK, aL, y int32
	var aM, aN, aO, Y, Z, aa, ab, ac, ad, ae, g, h, af, ag, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, z, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, A, a0, a1, a2 int32
	B = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ar+B)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = as + l2<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	J = *(*int32)(unsafe.Add(a, uint32(j)+52))
	K = *(*int32)(unsafe.Add(a, uint32(j)+48))
	L = *(*int32)(unsafe.Add(a, uint32(j)+44))
	N = *(*int32)(unsafe.Add(a, uint32(j)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = int32(uint32(O) >> 1)
	if P != 0 {
		b = H
		c = I
		k = G
		l = F
		s = C
		t = D
		Q = P
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(t))))
			au = int32(*(*int16)(unsafe.Add(a, uint32(s))))
			d = 2
			R = au << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(N+R)))
			e = 1
			n = f + av<<(uint(e)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			u = aw << (uint(e) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(n+u))))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
			ay = *(*int32)(unsafe.Add(a, uint32(R+K)))
			S = at << (uint(d) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(J+S)))
			v = 16
			o = f + (ay+az)>>(uint(v)%32)<<(uint(e)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(o+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(aA)
			p = 4
			aB = *(*int32)(unsafe.Add(a, uint32(S+L)))
			q = f + aB<<(uint(e)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(q+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+p))) = uint16(aC)
			T = 6
			r = 4095
			*(*uint16)(unsafe.Add(a, uint32(c+T))) = uint16(r)
			U = 8
			aD = int32(*(*int16)(unsafe.Add(a, uint32(k+d))))
			w = aD << (uint(e) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(n+w))))
			*(*uint16)(unsafe.Add(a, uint32(c+U))) = uint16(aE)
			V = 10
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(o+w))))
			*(*uint16)(unsafe.Add(a, uint32(c+V))) = uint16(aF)
			W = 12
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(w+q))))
			*(*uint16)(unsafe.Add(a, uint32(c+W))) = uint16(aG)
			X = 14
			*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(r)
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			x = aH << (uint(e) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(n+x))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(x+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(b+T))) = uint16(r)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+d))))
			y = aL << (uint(e) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(n+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+U))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(r)
			Y = l + p
			Z = c + v
			aa = k + p
			ab = b + v
			ac = s + d
			ad = t + d
			ae = Q - e
			if ae != 0 {
				b = ab
				c = Z
				k = aa
				l = Y
				s = ac
				t = ad
				Q = ae
				continue
			}
			break
			break
		}
		g = ab
		h = Z
		af = aa
		ag = Y
		ah = ac
		ai = ad
	} else {
		g = H
		h = I
		af = G
		ag = F
		ah = C
		ai = D
	}
	if O&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(N+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		z = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+z))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+K)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(J+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+z))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+L)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+z))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		A = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+A))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(A+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+A))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ap)
	} else {
	}
	return
}
func Fn22832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, X, x, Y, Z, aa, ab, y, z, ac, d, k, e, ad, l, ae int32
	var af, A, f, n, o, B, h, ag, C, D, ah, E, g, p, c, ai int32
	var q, aj, F, G, ak, H, I, J, al, am, K, r, i, an, ao, ap int32
	var aq, L, s, N, j, O, P, ar, t, Q, u, R, as, at, au, av int32
	var S, T, v, aw, U, ax, w, V, ay, W, az int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if X != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if d <= 0 {
		f = d
		goto b
	}
	k = d<<2 + 23883680
	e = d
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(*(*int16)(unsafe.Add(a, uint32(z+ad<<1))))
	if 0 <= l {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(0-l)>>(uint(af)%32)) != 0 {
		f = e
		goto b
	}
k:
	A = 1
	if A < e {
		k = k - 4
		e = e - A
		goto i
	}
	f = 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if o <= f {
		goto l
	}
	w = o
	V = d
m:
	if w <= V {
		goto n
	}
c:
	return 1
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22836(m, l0, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (aa + 1) & 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	y = ab
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y - 1
	goto h
o:
	y = x
	goto p
a:
	return 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(l)>>(uint(ae)%32)) == 0 {
		goto k
	}
	f = e
	goto b
l:
	B = b + n<<2 + 148
	h = o
q:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 3
	D = ag + h*C
	Fn22837(m, l0, D-C, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 2
	g = D - E
	p = h<<(uint(E)%32) + 23883680
	c = h
r:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(z+ai<<1))))
	if 0 <= q {
		goto s
	}
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	H = int32(uint32(G-q) >> (uint(ak) % 32))
	if H == G {
		goto d
	}
	I = H
	J = 1
t:
	Fn22837(m, l0, g, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn22837(m, l0, b+212, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = 1
	r = g + K
	i = I - K
	if i == 0 {
		goto e
	}
	Fn22837(m, l0, r, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 1 {
		goto e
	}
	Fn22837(m, l0, r, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n+152))))
	if aq < c {
		goto u
	}
	L = 189
v:
	s = ap + L
	N = int32(uint32(i) >> 2)
	if N == 0 {
		goto w
	}
	j = s
	O = N
	P = 2
x:
	Fn22837(m, l0, j, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = 1
	Q = j + t
	u = P << (uint(t) % 32)
	R = int32(uint32(O) >> (uint(t) % 32))
	if R != 0 {
		j = Q
		O = R
		P = u
		goto x
	}
	Fn22837(m, l0, Q, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	S = u >> 1
	T = j + 15
y:
	v = S
z:
	Fn22837(m, l0, T, base.B2i32(v&i != 0))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = v >> 1
	if U != 0 {
		v = U
		goto z
	}
f:
	if c < f {
		h = c + 1
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	w = c + 1
	V = ax
	goto m
e:
	Fn22837(m, l0, r, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
w:
	Fn22837(m, l0, s, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = 1
	T = s + 14
	goto y
d:
	Fn22837(m, l0, g, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = g + 3
	p = p + 4
	c = c + 1
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	F = int32(uint32(q) >> (uint(aj) % 32))
	if F == 0 {
		goto d
	}
	I = F
	J = 0
	goto t
u:
	L = 217
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b+n<<2+148)))
	W = 3
	Fn22837(m, l0, ay+w*W-W, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, ak, c, b, al, am, B, an, ao, C, D, E, o, ap, aq, h int32
	var ar, F, p, i, as, at, au, e, q, G, H, I, av, J, aw, j int32
	var ax, ay, az, r, f, K, L, aA, N, aB, s, O, t, u, v, w int32
	var P, aC, k, aD, aE, Q, R, S, l, aF, aG, aH, aI, aJ, d, aK int32
	var aL, aM, x, aN, T, U, V, W, X, Y, Z, aa, ab, ac, aO, aP int32
	var aQ int32
	var ad, ae float64
	var af, y, n, ag, ah, z, ai, aj, A int64
	_, _, _, _, _, _, _ = as, ax, aD, aF, aH, aK, aP
	g = 0
	ak = m.G0
	c = ak - 176
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = g
	b = Fn26707(m, c+108, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if am != 0 {
		goto f
	}
	d = g
	ae = l3
g:
	aK = Fn24188(m, l0, b, l2, ae, l4, 0, l6, l7, l8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aM != 0 {
		goto h
	}
i:
	aP = Fn26714(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = c + 176
		return 1
	}
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 23990908
	B = Fn23241(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if C < 0 {
		goto j
	}
	D = C >> 5
k:
	if D <= 0 {
		k = g
		goto b
	}
	E = b + 6
	o = g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24176(m, ap, b, c+96, float64(1), l6, l7, B)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if h == 0 {
		k = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ar + h
	if h == 2147483647 {
		goto m
	}
	i = 0
	as = Fn26711(m, b, i, h, i, i, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = au
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = base.I32_extend16_s(e)
	H = G >> 5
	if G < 0 {
		goto o
	}
	I = H
p:
	if I <= 0 {
		t = e
		u = H
		v = q
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&2 != 0 {
		goto q
	}
	J = av
r:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aw == 32 {
		goto d
	}
	s = e
	O = q
s:
	t = s
	u = base.I32_extend16_s(s) >> 5
	v = O
c:
	w = o + 1
	if base.I32_extend16_s(t) < 0 {
		goto t
	}
	P = u
u:
	if P <= 0 {
		k = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aC != 0 {
		o = w
		goto l
	}
	k = w
b:
	aD = Fn26720(m, b, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q == 2147483647 {
		goto v
	}
	l = 0
	aF = Fn26711(m, b, l, Q, l, l, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	aH = Fn23248(m, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aJ != 0 {
		goto x
	}
	ad = l3
y:
	d = k
	ae = ad
	goto g
j:
	D = ao
	goto k
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if F&1 != 0 {
		goto z
	}
	p = F & 30
A:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	e = p
	goto n
z:
	p = 2
	goto A
o:
	I = q
	goto p
q:
	J = E
	goto r
d:
	j = 0
	ax = Fn26711(m, b, j, 1, j, j, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = az + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	K = f >> 5
	if f < 0 {
		goto B
	}
	L = K
C:
	if L <= 0 {
		t = f
		u = K
		v = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&2 != 0 {
		goto D
	}
	N = aA
E:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aB == 32 {
		goto d
	}
	s = f
	O = r
	goto s
B:
	L = r
	goto C
D:
	N = E
	goto E
t:
	P = v
	goto u
v:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if R&1 != 0 {
		goto F
	}
	S = R & 30
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(S)
	goto w
F:
	S = 2
	goto G
x:
	ad = float64(1)
	goto y
h:
	x = Fn23251(m, l8, c+172)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if x <= 0 {
		goto H
	}
	af = 1
I:
	y = af * 10
	if uint64(y) <= uint64(base.I64_extend_i32_s(x)) {
		af = y
		goto I
	}
	n = y
J:
	if d <= 0 {
		A = n
		goto e
	}
	T = d & 7
	if T == 0 {
		goto K
	}
	U = T
	V = d
	ag = n
L:
	W = 1
	X = V - W
	ah = ag * 10
	Y = U - W
	if Y != 0 {
		U = Y
		V = X
		ag = ah
		goto L
	}
	Z = X
	z = ah
M:
	if uint32(d) < 8 {
		A = z
		goto e
	}
	aa = Z + 8
	ai = z
N:
	aj = ai * 100000000
	ab = 8
	ac = aa - ab
	if ab < ac {
		aa = ac
		ai = aj
		goto N
	}
	A = aj
e:
	Fn23254(m, l8, base.F64_div(base.F64_convert_i32_s(x), base.F64_convert_i64_u(A)))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto i
H:
	n = 1
	goto J
K:
	Z = d
	z = n
	goto M
}
func Fn24411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, ap, aq, ar, as, V, at, au, W, av, g, d, w, q, x, y int32
	var z, A, aw, l, X, Y, ax, Z, aa, r, G, ab, ay, ac, h, i int32
	var az, ad, H, ae, af, ag, ah, ai, s, c, b, n, p, t, u, I int32
	var o, J, K, aj, ak, e, j, f, v, L, B, C, D, E, F, N int32
	var O, P, Q, R, S, T, U, aA, al, am, aB, aC, an int32
	var ao int64
	k = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= k {
		goto h
	}
	an = k
i:
	return an
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	Fn25474(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	V = Fn25472(m, as<<1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = V
	if V == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if 0 < au {
		goto k
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = base.B2i32(aC <= 0)
	goto i
c:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return 0
k:
	W = l0 + 7272
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	g = 0
	d = k
	w = k
	q = k
	x = k
	y = av
	z = k
	A = k
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	ao = *(*int64)(unsafe.Add(a, uint32(aw+z<<3)))
	l = base.I32_wrap_i64(int64(uint64(ao) >> 32))
	if l == q {
		goto n
	}
	if uint32(l) <= uint32(y) {
		h = g
		i = y
		goto d
	}
	X = g + 1
	Y = d & 65535
	Fn26749(m, W, X, Y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if 2 < g {
		goto o
	}
	Z = 3
	if g <= Z {
		goto p
	}
	aa = g
q:
	r = g
	G = l0 + 7240 + g<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ab) < uint32(l) {
		goto s
	}
	h = r + 1
	i = ab
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if uint32(l) < uint32(az) {
		goto t
	}
	af = 1280
	ag = 0
	ah = 160
	if uint32(d) < 4096 {
		goto u
	}
	if uint32(d) <= 63487 {
		goto v
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))) = uint8(ai)
	N = h
	O = d
	P = w
	Q = ai
	R = q
	S = x
	T = i
	U = A
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(aA+z<<(uint(al)%32)))) = uint16(Q)
	am = z + al
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if am < aB {
		g = N
		d = O
		w = P
		q = R
		x = S
		y = T
		z = am
		A = U
		goto m
	}
	goto l
b:
	I = base.I32_wrap_i64(ao)
	o = int32(uint32(I) >> 16)
	if n == o {
		goto w
	}
	if c == 0 {
		goto x
	}
	if uint32(I) <= 83886079 {
		goto y
	}
	K = 0
	if o == 1280 {
		goto z
	}
	aj = 192
	if uint32(b) < uint32(aj) {
		e = K
		j = o
		f = aj
		goto a
	}
	if 351 < uint32(b) {
		L = c
		goto e
	}
	ak = K
A:
	e = ak
	j = o
	f = b + 32
a:
	if 1281 <= uint32(I&16191) {
		goto B
	}
	v = e
C:
	if uint32(c-3072) <= 1016 {
		B = c
		C = v
		D = j
		E = f
		F = c | v
		goto f
	}
	B = c
	C = v
	D = j
	E = f
	F = c | f | v
f:
	N = s
	O = B
	P = C
	Q = F
	R = t
	S = D
	T = u
	U = E
	goto g
n:
	s = g
	c = d
	b = A
	n = x
	p = w
	t = q
	u = y
	goto b
o:
	h = X
	i = -1
	goto d
p:
	aa = Z
	goto q
D:
	h = r + 2
	i = -1
	goto d
s:
	Fn26749(m, W, r+2, Y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	ac = r + 1
	if ac != aa {
		r = ac
		G = G + 4
		goto r
	}
	goto D
E:
	s = h
	c = d + 8
	b = ae
	n = ad
	p = H
	t = l
	u = i
	goto b
t:
	ad = 1280
	H = 0
	ae = 160
	if d == H {
		goto F
	}
	if uint32(d) <= 4087 {
		goto E
	}
	N = h
	O = d
	P = w
	Q = 1
	R = q
	S = x
	T = i
	U = A
	goto g
F:
	s = h
	c = 3072
	b = ae
	n = ad
	p = H
	t = l
	u = i
	goto b
u:
	s = h
	c = 4096
	b = ah
	n = af
	p = ag
	t = l
	u = i
	goto b
v:
	s = h
	c = d + 1024
	b = ah
	n = af
	p = ag
	t = l
	u = i
	goto b
e:
	B = L
	C = p
	D = n
	E = b
	F = 1
	goto f
w:
	e = p
	j = n
	f = b
	goto a
x:
	if b == 0 {
		goto G
	}
	if 991 < uint32(b) {
		goto H
	}
	e = 0
	j = o
	f = b + 32
	goto a
G:
	e = 0
	j = o
	f = 384
	goto a
H:
	L = 0
	goto e
y:
	J = 0
	if b == 160 {
		e = J
		j = o
		f = J
		goto a
	}
	if uint32(b) <= 127 {
		ak = J
		goto A
	}
	L = c
	goto e
z:
	e = K
	j = 1280
	f = 160
	goto a
B:
	if 6 < uint32(e) {
		B = c
		C = e
		D = j
		E = f
		F = 1
		goto f
	}
	v = e + 1
	goto C
}
func Fn24767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, ak, c, al, l, I, am, q, an, J, n, r, K, ao, o, ap int32
	var s, L, t, aq, N, ar, u, as, e, v, at, O, P, au, Q, av int32
	var i, d, aw, w, p, R, S, ax, ay, T, x, az, aA, aB, aC, aD int32
	var U, aE, V, aF, y, z, aG, f, A, aH, W, X, aI, Y, aJ, B int32
	var j, k, aK, C, D, aL, Z, aM, aa, E, aN, g, F, aO, ab, ac int32
	var aP, ad, aQ, G, ae, aR, af, ag, aS, H, aT, aU, b int32
	var ah, ai, aj int64
	h = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < h {
		goto l
	}
	I = l >> 5
m:
	if I < 3 {
		b = h
		goto a
	}
	if l&17 != 0 {
		q = 0
		goto b
	}
	if l&2 != 0 {
		q = l0 + 6
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = am
b:
	an = m.G0
	J = 16
	n = an - J
	m.G0 = n
	r = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	K = 3
	ao = Fn26940(m, q, K, 23940652, K, 69632, r, r, n+12)
	a = m.M
	m.G0 = n + J
	if ao != 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < o {
		goto n
	}
	L = s >> 5
o:
	if uint32(L) < 4 {
		b = h
		goto a
	}
	t = l0 + 6
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s&2 != 0 {
		goto p
	}
	N = aq
q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	switch ar - 43 {
	case 0:
		goto c
	default:
		b = h
	case 2:
		goto r
	}
a:
	m.G0 = c + 16
	return b
l:
	I = al
	goto m
n:
	L = ap
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	u = c + 12
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	e = as
	v = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if O < 0 {
		goto t
	}
	P = O >> 5
u:
	if P <= e {
		goto d
	}
	au = Fn26731(m, l0, e)
	a = m.M
	Q = Fn26122(m, au, 10)
	a = m.M
	if Q < 0 {
		goto d
	}
	ah = base.I64_extend_i32_u(Q) + base.I64_extend_i32_s(v)*10
	if ah <= 2147483647 {
		e = e + 1
		v = base.I32_wrap_i64(ah)
		goto s
	}
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if w < 0 {
		goto v
	}
	p = w >> 5
w:
	if d == p {
		goto x
	}
	if 1 < uint32(d-5) {
		goto y
	}
	if uint32(p) <= uint32(d) {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w&2 != 0 {
		goto A
	}
	V = aE
B:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+V))))
	if aF != 58 {
		goto C
	}
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if p == y {
		goto D
	}
	z = c + 12
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	f = aG
	A = 0
E:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto F
	}
	X = W >> 5
G:
	if X <= f {
		goto f
	}
	aI = Fn26731(m, l0, f)
	a = m.M
	Y = Fn26122(m, aI, 10)
	a = m.M
	if Y < 0 {
		goto f
	}
	ai = base.I64_extend_i32_u(Y) + base.I64_extend_i32_s(A)*10
	if ai <= 2147483647 {
		f = f + 1
		A = base.I32_wrap_i64(ai)
		goto E
	}
	B = -1
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j-y != 2 {
		goto H
	}
	k = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < k {
		goto I
	}
	D = C >> 5
J:
	if D <= j {
		goto h
	}
	if uint32(D) <= uint32(j) {
		b = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto K
	}
	Z = aL
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+Z))))
	if aM != 58 {
		b = k
		goto a
	}
	aa = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	E = c + 12
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	g = aN
	F = 0
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ab < 0 {
		goto N
	}
	ac = ab >> 5
O:
	if ac <= g {
		goto i
	}
	aP = Fn26731(m, l0, g)
	a = m.M
	ad = Fn26122(m, aP, 10)
	a = m.M
	if ad < 0 {
		goto i
	}
	aj = base.I64_extend_i32_u(ad) + base.I64_extend_i32_s(F)*10
	if aj <= 2147483647 {
		g = g + 1
		F = base.I32_wrap_i64(aj)
		goto M
	}
	G = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae-aa != 2 {
		b = k
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if af < 0 {
		goto P
	}
	ag = af >> 5
Q:
	if ae < ag {
		b = k
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = aS
k:
	if 23 < H {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 59 < aT {
		b = 0
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = base.B2i32(aU < 60)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto c
p:
	N = t
	goto q
d:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	i = v
	goto e
t:
	P = at
	goto u
S:
	i = -1
	goto e
v:
	p = aw
	goto w
x:
	if 10 < uint32(d) {
		goto T
	}
	R = int32(1) << (uint(d) % 32)
	if R&96 != 0 {
		goto h
	}
	if R&384 == 0 {
		goto U
	}
	S = 100
	ax = base.I32_rem_s(i, S)
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = base.I32_div_s(ay, S)
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	H = T
	goto k
T:
	b = 0
	goto a
V:
	x = 100
	az = base.I32_rem_s(i, x)
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = base.I32_div_s(aA, x)
	aC = base.I32_rem_s(aB, x)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = base.I32_div_s(aD, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	H = U
	goto k
U:
	if int32(1)<<(uint(d)%32)&1536 != 0 {
		goto V
	}
	b = 0
	goto a
y:
	b = 0
	goto a
z:
	b = 0
	goto a
A:
	V = t
	goto B
C:
	b = 0
	goto a
D:
	b = 0
	goto a
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	B = A
	goto g
F:
	X = aH
	goto G
W:
	B = -1
	goto g
H:
	b = 0
	goto a
I:
	D = aK
	goto J
K:
	Z = t
	goto L
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	G = F
	goto j
N:
	ac = aO
	goto O
X:
	G = -1
	goto j
P:
	ag = aR
	goto Q
R:
	b = 0
	goto a
}
func Fn25001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aQ, b, aR, w, aS, aT, aU, aV, c, aW, aX, aY, g, aZ, x int32
	var U, a0, a1, V, W, a2, y, a3, z, X, Y, A, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, d, bg, Z, aa, ab, ac, B, bh int32
	var ad, C, D, E, bi, ae, af, ag, ah, F, bj, ai, G, aj, H, n int32
	var bk, I, o, bl, ak, bm, bn, al, am, J, bo, bp, an, ao, K, bq int32
	var br, bs, bt, bu, h, bv, L, bw, ap, p, i, bx, N, by, bz, bA int32
	var aq, ar, j, bB, as, k, q, bC, at, au, av, aw, r, s, ax, t int32
	var bD, ay, u, bE, az, O, aA, bF, bG, bH, aB, bI, aC, bJ, bK, bL int32
	var aD, aE, aF, aG, bM, aH, aI, aJ, aK, P, bN, aL, Q, aM, bO, aN int32
	var bP, aO, bQ, bR, bS, aP, bT, R, bU, bV, bW, e, f, bX, S, v int32
	var bY, bZ, b0, T int32
	var b1 int64
	_, _ = br, bt
	l = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < aR {
		T = l
		goto i
	}
	w = Fn25472(m, 164)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if w != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	S = l
	v = w
v:
	if v == 0 {
		T = S
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.T0[bZ].(func(*base.Module, int32))(m, v)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	T = S
i:
	m.G0 = b + 96
	return T
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = Fn26859(m, aY, 8676751, 0, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	U = b + 92
	if l1 != 0 {
		goto x
	}
y:
	A = 0
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn24370(m, a5, A, a6, c, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a8 {
		e = l
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ba = Fn26861(m, a9, 8870736, b+16, b+52)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc <= 0 {
		goto z
	}
A:
	d = l0 + 44
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bg {
	case 0:
		C = 9357320
		goto c
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	c = Fn24359(m, w, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX != 0 {
		goto w
	}
	goto u
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a0 {
		A = x
		goto j
	}
	if g != 0 {
		goto D
	}
	Y = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto y
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if V&-268435456 == 268435456 {
		goto F
	}
	z = 0
	X = x
G:
	if U != 0 {
		goto H
	}
I:
	if z != 0 {
		A = z
		goto j
	}
	Y = 17
	goto E
F:
	W = V & 268435455
	if W != 0 {
		goto J
	}
	y = 24327688
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y + 4
	X = a3
	goto G
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+20)+4))
	y = a2 + W<<2
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	goto I
b:
	if g != 0 {
		goto L
	}
k:
	S = e
	v = f
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn26706(m, c+24, 1, b+88, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	goto A
l:
	E = l0 + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch bi {
	case 0:
		G = 9357320
		goto d
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = C
	goto l
B:
	C = l0 + 63
	goto c
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aa != 0 {
		C = aa
		goto c
	}
	ab = 9357320
	ac = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ac != 0 {
		goto O
	}
	B = ab
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bh == 64 {
		goto Q
	}
	ad = B
R:
	D = ad
	goto l
O:
	B = ac
	goto P
Q:
	ad = ab
	goto R
m:
	H = 0
	n = Fn25594(m, b+52, D, H, H, H)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = 0
	o = Fn25594(m, b+16, aj, I, I, I)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ak = 9357320
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	switch bm {
	case 0:
		J = ak
		goto e
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = G
	goto m
M:
	G = l0 + 27
	goto d
N:
	ae = *(*int32)(unsafe.Add(a, uint32(E)+28))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af != 0 {
		G = af
		goto d
	}
	ag = 9357320
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ah != 0 {
		goto V
	}
	F = ag
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bj == 64 {
		goto X
	}
	ai = F
Y:
	aj = ai
	goto m
V:
	F = ah
	goto W
X:
	ai = ag
	goto Y
Z:
	br = Fn25590(m, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn25590(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bq == 0 {
		goto n
	}
	h = Fn26851(m, 8711367, D, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	L = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L < bw {
		goto aa
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	p = l0 + 96
	i = Fn26853(m, h, 8472424, ap, b+52)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = b + 52
	if N != 0 {
		goto ab
	}
ac:
	j = 0
o:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bB {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 15 < as {
		goto p
	}
	k = as + 1
	if k <= 0 {
		goto f
	}
	if k&1 != 0 {
		goto ad
	}
	au = j
	av = p
	aw = k
ae:
	if k == 1 {
		goto f
	}
	r = au
	s = av
	ax = aw + 2
af:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(t) <= 127 {
		goto ag
	}
ah:
	ay = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ay)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(u) <= 127 {
		goto aj
	}
ak:
	az = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(az)
	O = 2
	aA = ax - O
	if O < aA {
		r = r + 4
		s = s + O
		ax = aA
		goto af
	}
f:
	if i != 0 {
		goto am
	}
an:
	if h == 0 {
		goto n
	}
	Fn26834(m, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
n:
	aB = c + 88
	Fn25597(m, aB, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aC = l0 + 80
	bJ = Fn28015(m, aC, l0+96)
	a = m.M
	if bJ == 0 {
		goto ao
	}
	aN = aC
ap:
	Fn25003(m, aB, 8662724, aN, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
aq:
	aO = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO < bQ {
		e = aO
		f = c
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if bR != 0 {
		goto ar
	}
as:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aP = Fn25472(m, 56)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aP == 0 {
		goto at
	}
	R = Fn24375(m, aP, E, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bV + 1
	e = R
	f = 0
	goto b
g:
	bq = Fn28015(m, J, K)
	a = m.M
	goto Z
au:
	K = n + 19
	goto g
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch bo {
	case 0:
		K = ak
		goto g
	case 1:
		goto au
	case 2:
		goto av
	default:
		goto U
	}
S:
	J = o + 19
	goto e
T:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+28))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if al != 0 {
		goto aw
	}
	am = 9357320
ax:
	J = am
	goto e
aw:
	am = al
	goto ax
av:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+28))
	an = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if an != 0 {
		goto ay
	}
	ao = 9357320
az:
	K = ao
	goto g
ay:
	ao = an
	goto az
aa:
	if h == 0 {
		e = L
		f = c
		goto b
	}
	Fn26834(m, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = L
	f = c
	goto b
ab:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < by {
		j = 0
		goto o
	}
	if i != 0 {
		goto aA
	}
	ar = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	goto ac
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = Fn26887(m, bz+20, bA, b+16)
	a = m.M
	if aq != 0 {
		j = aq
		goto o
	}
	ar = 17
	goto aB
p:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bF)
	b1 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(p))) = b1
	goto f
ad:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(q) <= 127 {
		goto aC
	}
aD:
	at = 0
aE:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(at)
	au = j + 2
	av = l0 + 97
	aw = k - 1
	goto ae
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[134])))
	if int32(uint32(bC)>>(uint(q)%32))&1 != 0 {
		at = q
		goto aE
	}
	goto aD
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[134])))
	if int32(uint32(bD)>>(uint(t)%32))&1 != 0 {
		ay = t
		goto ai
	}
	goto ah
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[134])))
	if int32(uint32(bE)>>(uint(u)%32))&1 != 0 {
		az = u
		goto al
	}
	goto ak
am:
	Fn26834(m, i)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto an
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bK {
	case 0:
		aF = 9357320
		goto q
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bM {
	case 0:
		Q = 9357320
		goto h
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = aF
	goto r
aF:
	aF = l0 + 63
	goto q
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if aD != 0 {
		goto aJ
	}
	aE = 9357320
aK:
	aG = aE
	goto r
aJ:
	aE = aD
	goto aK
s:
	bO = Fn28015(m, aG, aM)
	a = m.M
	if bO == 0 {
		goto aq
	}
	aN = 0
	goto ap
h:
	aM = Q
	goto s
aH:
	Q = l0 + 63
	goto h
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI != 0 {
		Q = aI
		goto h
	}
	aJ = 9357320
	aK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aK != 0 {
		goto aL
	}
	P = aJ
aM:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bN == 64 {
		goto aN
	}
	aL = P
aO:
	aM = aL
	goto s
aL:
	P = aK
	goto aM
aN:
	aL = aJ
	goto aO
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
	f = c
	goto b
L:
	Fn26834(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn25052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, g, aa, ab, ac, ad, ae, d, t, af, ag, ah, ai, u, aj int32
	var v, h, ak, al, w, x, am, y, i, an, ao, z, c, A, B, C int32
	var D, j, ap, E, aq, ar, k, F, e, as, at, au, G, H, I, J int32
	var l, av, K, aw, ax, n, L, ay, az, aA, f, aB, aC, N, O, P int32
	var Q, o, aD, R, aE, aF, p, S, aG, aH, aI, aJ, aK, T, U, V int32
	var W, q, aL, X, aM, aN, r, Y, aO, aP, aQ, s int32
	Z = m.G0
	b = Z - 224
	m.G0 = b
	g = 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != g {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	s = g
c:
	m.G0 = b + 224
	return s
h:
	Fn25051(m, b+160, l0, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn25051(m, b+96, l1, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		f = g
		goto d
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d)
	t = 8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b - -64
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn25053(m, b+48, b+160, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn25053(m, b, b+160, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn25053(m, b+48, b+96, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn25053(m, b, b+96, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u <= 0 {
		c = 1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = u
	h = aj
i:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		goto j
	}
	w = v - 1
	if w != 0 {
		v = w
		h = h + 4
		goto i
	}
	c = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 0 {
		e = c
		goto e
	}
	B = 0
	C = B
	D = A
	j = B
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+j)))
	if E != 0 {
		goto l
	}
	k = D
m:
	F = C + 1
	if F < k {
		C = F
		D = k
		j = j + 4
		goto k
	}
	e = c
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if as != 0 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < G {
		goto p
	}
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ay == 0 {
		f = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25474(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = e
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn24939(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if 0 < N {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aG != 0 {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn24939(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if 0 < T {
		goto v
	}
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if aO == 0 {
		s = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25474(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = f
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab != 2 {
		goto h
	}
	goto g
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = x
	i = am
y:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 0 {
		goto z
	}
	z = y - 1
	if z != 0 {
		y = z
		i = i + 4
		goto y
	}
	c = 0
	goto b
x:
	e = 0
	goto e
z:
	c = 2
	goto b
l:
	Fn24939(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ar
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto o
p:
	H = 0
	I = H
	J = G
	l = H
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if K != 0 {
		goto B
	}
	n = J
C:
	L = I + 1
	if L < n {
		I = L
		J = n
		l = l + 4
		goto A
	}
	goto q
B:
	Fn24939(m, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = ax
	goto C
r:
	O = 0
	P = O
	Q = N
	o = O
D:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(aD+o)))
	if R != 0 {
		goto E
	}
	p = Q
F:
	S = P + 1
	if S < p {
		P = S
		Q = p
		o = o + 4
		goto D
	}
	goto s
E:
	Fn24939(m, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = aF
	goto F
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25474(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto u
v:
	U = 0
	V = U
	W = T
	q = U
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	X = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	if X != 0 {
		goto H
	}
	r = W
I:
	Y = V + 1
	if Y < r {
		V = Y
		W = r
		q = q + 4
		goto G
	}
	goto w
H:
	Fn24939(m, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = aN
	goto I
}
func Fn25159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, d, e, J, j, K, k, L, l, n, N, O, P, Q, R int32
	var S, T, U, V, W, o, p, X, q, r, Y, Z, aa, ab, ac, s int32
	var t, u, v, w, ad, x, y, ae, af, ag, z, A, ah, ai, aj, B int32
	var ak, C, D, al, am, an, ao, E, ap, F, G, aq, ar, as, H, f int32
	var g, at, au, av, aw, ax, ay, c, az, h, i, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, S, V, ae, al, an, aq, at, av, ax, aA, aC, aE, aG, aI
	I = m.G0
	b = I - 272
	m.G0 = b
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(d)
	e = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if l0 != 0 {
		goto c
	}
d:
	c = Fn25472(m, 196)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	aE = Fn26714(m, b+76)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn26714(m, b+140)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn26714(m, b+204)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.G0 = b + 272
	return c
c:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	if l1 == 0 {
		goto f
	}
	p = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	if q < p {
		goto g
	}
	r = q >> 5
h:
	Y = Fn26753(m, b+12, l0+68, p, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(aa)
	ab = Fn26695(m, Y, b+270, 0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = ab
	t = 8
	u = 4
	v = 12
i:
	w = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0+t))))
	if x < w {
		goto j
	}
	y = x >> 5
k:
	ae = Fn26753(m, s, l0+u, w, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if z < 0 {
		goto l
	}
	A = z >> 5
m:
	if A != 0 {
		goto n
	}
o:
	an = Fn26720(m, b+140, b+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if F < E {
		goto p
	}
	G = F >> 5
q:
	aq = Fn26753(m, b+140, b+12, E, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+200)))
	if H < 0 {
		goto r
	}
	f = H >> 5
s:
	if f != 0 {
		goto t
	}
u:
	av = Fn26720(m, b+204, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	j = l0 + 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if K != 0 {
		goto v
	}
	S = Fn26720(m, b+76, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(U)
	V = Fn26695(m, b+76, b+270, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 12
w:
	s = o
	t = 72
	u = 68
	v = 76
	goto i
v:
	k = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if l < k {
		goto x
	}
	n = l >> 5
y:
	N = Fn26753(m, b+12, j, k, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(P)
	Q = Fn26695(m, N, b+270, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = b + 12
	goto w
x:
	n = L
	goto y
a:
	return 0
g:
	r = X
	goto h
j:
	y = ad
	goto k
l:
	A = ag
	goto m
n:
	ah = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(ah)
	ai = Fn26695(m, b+12, b+270, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if C < B {
		goto z
	}
	D = C >> 5
A:
	al = Fn26753(m, ai, l0+132, B, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
z:
	D = ak
	goto A
p:
	G = ap
	goto q
r:
	f = as
	goto s
t:
	g = 0
	at = Fn26751(m, b+12, g, g, l0+196, g, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
e:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(h)
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	aA = Fn26720(m, c+4, b+204)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26720(m, c+68, b+140)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, aj, c, ak, H, I, al, am, an, ao, ap, d, J, aq, ar, as int32
	var b, at, au, K, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, L, aP, g, aQ, N, v, q, aR int32
	var w, x, aS, y, O, h, P, Q, R, j, e, aT, S, aU, aV, aW int32
	var r, aX, z, aY, A, B, aZ, C, T, i, U, V, W, k, f, a0 int32
	var X, a1, a2, a3, s, a4, t, a5, a6, a7, a8, Y, a9, ba, bb, bc int32
	var Z, bd, n, be, aa, ab, ac, bf, bg, ad, ae, bh, af, bi, bj, bk int32
	var ag, o, D, bl, bm, ah, ai, bn, bo, E, bp, F, bq, br, bs, u int32
	var G, bt, bu, bv, p, bw, bx, by int32
	_, _, _ = aw, aL, br
	l = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	Fn26561(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn27846(m, al)
	a = m.M
	if I == 0 {
		goto l
	}
	d = I
m:
	if H == 0 {
		goto n
	}
	b = H
o:
	if d == 0 {
		u = b
		G = d
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < at {
		u = b
		G = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24309316
	K = Fn12170(m, l1, 24309448, 24309484, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if K != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.T0[aD].(func(*base.Module, int32, int32, int32, int32))(m, l1, 0, aA, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
q:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	m.T0[aG].(func(*base.Module, int32, int32))(m, d, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	L = m.T0[aO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if L == -1 {
		goto h
	}
	g = L
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aQ <= g {
		goto h
	}
	if g == 0 {
		goto d
	}
	N = 1
	v = c + 12
	q = g - N
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if w < 0 {
		goto s
	}
	x = w >> 5
t:
	if uint32(x) <= uint32(q) {
		j = 65535
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w&2 != 0 {
		goto u
	}
	y = aS
v:
	O = y + q<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if h&63488 != 55296 {
		j = h
		goto b
	}
	if h&1024 == 0 {
		goto w
	}
	if q <= 0 {
		j = h
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(O-2))))
	if R&64512 != 55296 {
		j = h
		goto b
	}
	j = h + R<<10 - 56613888
b:
	e = j
x:
	if uint32(e) <= 55295 {
		goto y
	}
	if uint32(e) <= 65535 {
		goto z
	}
	if 1114111 < uint32(e) {
		r = 4756
		goto e
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[136]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aV<<1)+uint32(_consts[137]))))
	r = e&31 + aW<<2
e:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[137]))))
	if N<<(uint(aX&31)%32)&510 == 0 {
		goto d
	}
	z = c + 12
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if A < 0 {
		goto A
	}
	B = A >> 5
B:
	if uint32(B) <= uint32(g) {
		k = 65535
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if A&2 != 0 {
		goto C
	}
	C = aZ
D:
	T = C + g<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if i&63488 != 55296 {
		k = i
		goto c
	}
	if i&1024 == 0 {
		goto E
	}
	if g <= 0 {
		k = i
		goto c
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if W&64512 != 55296 {
		k = i
		goto c
	}
	k = i + W<<10 - 56613888
c:
	f = k
F:
	if uint32(f) <= 55295 {
		goto G
	}
	if uint32(f) <= 65535 {
		goto H
	}
	if 1114111 < uint32(f) {
		s = 4756
		goto f
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[136]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+a2<<1)+uint32(_consts[137]))))
	s = f&31 + a3<<2
f:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[137]))))
	if int32(1)<<(uint(a4&31)%32)&510 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 <= t {
		goto I
	}
J:
	a6 = Fn27095(m, b, t+1, c+76)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = a8
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a9+Y<<2))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	Z = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Z != -1 {
		g = Z
		goto r
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		o = l
		D = l
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+88)))
	if aa < 0 {
		goto L
	}
	ab = aa >> 5
M:
	ac = ab * n
	if n <= 0 {
		o = ac
		D = l
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+n<<2-4)))
	ad = n
N:
	ae = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(bh+ae<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.T0[bj].(func(*base.Module, int32, int32, int32, int32))(m, l1, af, af, l0+84)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < ag {
		ad = ag
		goto N
	}
	o = ac
	D = bg
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bl + o
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ah = bm + o
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ah
	if l3 != 0 {
		goto O
	}
	ai = ah
P:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai
	Fn26561(m, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bo == 0 {
		goto Q
	}
	E = d
R:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bp == 0 {
		goto S
	}
	F = b
T:
	bq = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn27846(m, bq)
	a = m.M
	br = Fn26714(m, c+12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if F == 0 {
		p = E
		goto j
	}
	u = F
	G = E
g:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.T0[bu].(func(*base.Module, int32))(m, u)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = G
j:
	if p != 0 {
		goto U
	}
k:
	m.G0 = c + 80
	return
a:
	return
l:
	am = Fn25609(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn25401(m, am, c+76)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto m
n:
	J = Fn25472(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J == 0 {
		p = d
		goto j
	}
	ar = Fn27087(m, J, c+76)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = ar
	goto o
p:
	aw = Fn26720(m, c+12, K)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
s:
	x = aR
	goto t
u:
	y = c + 18
	goto v
w:
	P = q + 1
	if P == x {
		j = h
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(y+P<<1))))
	if Q&64512 != 56320 {
		j = h
		goto b
	}
	e = h<<10 + Q - 56613888
	goto x
y:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[137]))))
	r = e&31 + aT<<2
	goto e
z:
	if uint32(e) < 56320 {
		goto V
	}
	S = 0
W:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+S)+uint32(_consts[137]))))
	r = e&31 + aU<<2
	goto e
V:
	S = 640
	goto W
A:
	B = aY
	goto B
C:
	C = c + 18
	goto D
E:
	U = g + 1
	if U == B {
		k = i
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(C+U<<1))))
	if V&64512 != 56320 {
		k = i
		goto c
	}
	f = i<<10 + V - 56613888
	goto F
G:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[137]))))
	s = f&31 + a0<<2
	goto f
H:
	if uint32(f) < 56320 {
		goto X
	}
	X = 0
Y:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+X)+uint32(_consts[137]))))
	s = f&31 + a1<<2
	goto f
X:
	X = 640
	goto Y
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t < a5 {
		Y = t
		goto K
	}
	goto J
L:
	ab = be
	goto M
O:
	ai = o + D
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	E = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	F = 0
	goto T
U:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.T0[bx].(func(*base.Module, int32))(m, p)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn25338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, h, i, j, x, b, Z, aa, y, d, e, z, A, B, ab, ac int32
	var ad, ae, af, f, ag, ah, C, ai, D, k, l, E, aj, ak, al, am int32
	var n, F, an, g, G, ao, H, I, ap, aq, J, ar, as, at, o, K int32
	var au, L, N, av, aw, p, q, c, ax, ay, az, O, aA, P, aB, Q int32
	var R, aC, aD, aE, aF, aG, S, aH, aI, aJ, aK, aL, r, aM, T, U int32
	var aN, aO, V, s, aP, aQ, aR, aS, W, t, u, v, X, w, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _ = ah, ap, av, aC, aN, aV
	Y = m.G0
	h = Y + -64
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = l0 + 76
	b = Fn26707(m, h, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j < i {
		goto g
	}
	X = j
	w = i
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aU + (w - aT)
	aV = Fn26714(m, b)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		m.G0 = h - -64
		return
	}
a:
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if y < 0 {
		goto i
	}
	d = y >> 5
j:
	e = j
	z = 0
	A = i
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if ab == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+40))
	f = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = base.B2i32(uint32(f) < 65536)
	if uint32(f) < 65536 {
		p = 1
		q = f
		goto c
	}
	C = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if ai != 0 {
		goto m
	}
	D = C
n:
	if uint32(f) < 65536 {
		goto o
	}
	k = D
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l == 0 {
		p = k
		q = f
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if E&1 != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_extend16_s(E)
	if n < 0 {
		goto r
	}
	F = n >> 5
s:
	if F == 0 {
		g = l
		goto d
	}
	an = n & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(an)
	g = l
d:
	G = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+84))
	H = int32(*(*int16)(unsafe.Add(a, uint32(g)+80)))
	if H < G {
		goto t
	}
	I = H >> 5
u:
	ap = Fn26753(m, b, g+76, G, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+204))
	as = *(*int32)(unsafe.Add(a, uint32(J)+208))
	Fn27026(m, b, f, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	K = 0
	au = *(*int32)(unsafe.Add(a, uint32(o)+148))
	L = int32(*(*int16)(unsafe.Add(a, uint32(o)+144)))
	if L < K {
		goto v
	}
	N = L >> 5
w:
	av = Fn26753(m, b, o+140, K, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = 1
	s = k
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	m.T0[aQ].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, e+s, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if W < 0 {
		goto y
	}
	t = W >> 5
z:
	u = t + e
	v = A - s + t
	if u < v {
		e = u
		z = V
		A = v
		goto k
	}
	X = u
	w = v
	goto h
i:
	d = aa
	goto j
c:
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if z&255 != 0 {
		goto A
	}
	if d != 0 {
		goto e
	}
	if c&1 == 0 {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&1 != 0 {
		goto B
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	Fn27026(m, b, q, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+144)))
	if T < r {
		goto C
	}
	U = T >> 5
D:
	aN = Fn26753(m, b, l0+140, r, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = r
	s = p
	goto x
l:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+36))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 1
	q = ad
	goto c
m:
	D = 2
	goto n
o:
	k = C
	goto p
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&1 != 0 {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	g = al
	goto d
E:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ak)
	goto F
r:
	F = am
	goto s
t:
	I = ao
	goto u
v:
	N = au
	goto w
A:
	if c&1 != 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto H
	}
	O = c >> 5
I:
	if O == 0 {
		goto f
	}
	aA = c & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aA)
f:
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if Q < P {
		goto J
	}
	R = Q >> 5
K:
	aC = Fn26753(m, b, x, P, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
G:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ax&1 != 0 {
		goto L
	}
M:
	goto f
L:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ay)
	goto M
H:
	O = az
	goto I
J:
	R = aB
	goto K
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto N
	}
	S = c >> 5
O:
	if uint32(S) <= uint32(d) {
		goto b
	}
	if base.B2i32(1023 < d) == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aI = c | 65504
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aI)
	goto b
B:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aF)
	goto b
N:
	S = aG
	goto O
P:
	aH = c&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aH)
	goto b
C:
	U = aM
	goto D
y:
	t = aS
	goto z
}
func Fn25425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, p, q, t, r, b, i, Q, g, R, S, T, u, v, w, U int32
	var x, l, n, d, e, y, z, A, c, V, B, C, f, W, X, Y int32
	var D, E, F, Z, j, k, s, G, H, o, I, h, J, aa, K, L int32
	var N, O int32
	if l2 != 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = P
	q = l1 + 1
e:
	t = p + 1
	if 5 <= p {
		goto f
	}
	y = t
	z = q
g:
	A = y + 1
	c = z
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == l3 {
		goto i
	}
	H = c + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(o) < 162 {
		h = H
		goto c
	}
	if uint32(o) <= 215 {
		h = c + 3
		goto c
	}
	if uint32(o) <= 251 {
		h = c + 4
		goto c
	}
	I = 1
	h = H + int32(uint32(o)>>(uint(I)%32))&I + 3
c:
	J = A - 1
	if 2 < J {
		A = J
		c = h
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa == l3 {
		goto j
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = N
k:
	return O
d:
	p = l2
	q = l1
	goto e
f:
	r = t
	b = q
l:
	i = int32(uint32(r) >> 1)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l3 < Q {
		goto m
	}
	x = b + 2
	l = r - i
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(n) < 192 {
		d = l
		e = x
		goto a
	}
	if uint32(n) <= 239 {
		d = l
		e = b + 3
		goto a
	}
	if uint32(n) <= 253 {
		d = l
		e = b + 4
		goto a
	}
	d = l
	e = x + n&1 + 3
a:
	if 5 < d {
		r = d
		b = e
		goto l
	}
	y = d
	z = e
	goto g
m:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		goto n
	}
	if uint32(g) <= 239 {
		goto o
	}
	if uint32(g) <= 253 {
		goto p
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if g == 254 {
		d = i
		e = b + 5 + (v<<8 | w<<16 | u)
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d = i
	e = b + 6 + (U | (v<<16 | w<<24 | u<<8))
	goto a
n:
	d = i
	e = b + 2 + g
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = i
	e = R | g<<8 + b - 49149
	goto a
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = i
	e = S | (g<<16 | T<<8) + b - 15728636
	goto a
i:
	B = 1
	C = c + B
	f = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if f&B != 0 {
		goto q
	}
	if uint32(f) <= 161 {
		goto r
	}
	if uint32(f) <= 215 {
		goto s
	}
	if uint32(f) <= 251 {
		goto t
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f == 252 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	j = Z | (E<<16 | F<<24 | D<<8)
	k = c + 6
b:
	s = j + k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(G) < 32 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	return G&1 ^ 3
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	return 2
r:
	j = int32(uint32(f)>>1) - 16
	k = c + 2
	goto b
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = W + f<<7 - 20736
	k = c + 3
	goto b
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = X | (f<<15 + Y<<8) - 7077888
	k = c + 4
	goto b
u:
	j = E<<8 | F<<16 | D
	k = c + 5
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	return 1
j:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32(L) < 32 {
		O = K
		goto k
	}
	return L&1 ^ 3
}
func Fn25673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, az, b, aA, aB, j, g, f, L, aC, u, N, O, P, aD, k int32
	var l, Q, v, w, n, R, S, o, d, c, aE, x, aF, T, U, y int32
	var z, V, W, aG, aH, aI, aJ, aK, A, X, aL, h, Y, Z, aM, aN int32
	var aa, ab, e, B, ac, C, ad, aO, p, aP, D, q, ae, af, E, ag int32
	var ah, ai, r, aQ, aj, aR, aS, aT, aU, aV, aW, aX, s, ak, al, aY int32
	var F, am, an, aZ, ao, a0, ap, i, aq, ar, G, as, a1, H, I, at int32
	var au, av, a2, aw, a3, ax, t, J, a4 int32
	var a5, ay float64
	_ = aR
	K = 0
	az = m.G0
	b = az - 144
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if K < aA {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if j < 0 {
		goto i
	}
	g = j >> 5
j:
	if uint32(g) <= uint32(l1) {
		goto b
	}
	f = l1 + 1
	L = 32767
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j&2 != 0 {
		goto k
	}
	u = aC
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u+l1<<1))))
	switch N - 43 {
	case 0:
		goto m
	default:
		k = f
		l = N
		Q = L
		v = K
	case 2:
		goto n
	}
o:
	if l&65535 == 8734 {
		goto p
	}
	if 9 < uint32((l-48)&65535) {
		goto b
	}
	w = k << 1
	n = k
	R = l
	S = 0
q:
	o = S*10 + R&65535 - 48
	if Q < o {
		goto b
	}
	if l2 == n {
		goto r
	}
	if uint32(g) <= uint32(n) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j&2 != 0 {
		goto s
	}
	aa = aN
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+w))))
	if uint32((ab-48)&65535) < 10 {
		w = w + 2
		n = n + 1
		R = ab
		S = o
		goto q
	}
b:
	e = l2 - l1
	if 127 < e {
		goto a
	}
	B = l0 + 8
	ac = 16
	C = b + ac
	ad = 128
	aO = m.G0
	p = aO - ac
	m.G0 = p
	if C == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if D < 0 {
		goto v
	}
	q = D >> 5
w:
	if l1 < q {
		goto x
	}
	ae = q
y:
	af = 0
	if af <= l1 {
		goto z
	}
	E = af
A:
	ag = q - E
	if e < ag {
		goto B
	}
	ah = ag
C:
	ai = 0
	if ai <= e {
		goto D
	}
	r = ai
E:
	if r <= ad {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aR = Fn26974(m, C, ad, r, p+12)
	a = m.M
u:
	m.G0 = p + 16
	aS = Fn28022(m, b+16)
	a = m.M
	if aS < e {
		goto a
	}
	a5 = Fn28041(m, b+16, b+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != b+16+e {
		goto a
	}
	Fn25681(m, l0, a5, l1, e, l5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
c:
	m.G0 = b + 144
	return
a:
	aX = m.G0
	s = aX - 16
	m.G0 = s
	if l4 != 0 {
		goto H
	}
I:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65799
	goto c
p:
	if l3 == 0 {
		goto a
	}
	if l2 != k {
		goto a
	}
	if v != 0 {
		goto J
	}
	ay = math.Float64frombits(uint64(0x7ff0000000000000))
K:
	Fn25681(m, l0, ay, l1, l2-l1, l5)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
i:
	g = aB
	goto j
f:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<1))))
	k = l1 + 2
	l = aD
	Q = O
	v = P
	goto o
m:
	if l2 == f {
		goto a
	}
	if uint32(g) <= uint32(f) {
		goto b
	}
	O = L
	P = 0
	goto f
n:
	if l2 == f {
		goto a
	}
	if uint32(g) <= uint32(f) {
		goto b
	}
	O = 32768
	P = 1
	goto f
k:
	u = l0 + 14
	goto l
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE <= d {
		goto L
	}
	A = d
	X = c
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = A + 1
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	h = aL + A<<4
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	if v != 0 {
		goto N
	}
	Z = o
O:
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(Z)
	aM = l2 - l1
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12
	goto c
L:
	if d <= 0 {
		goto e
	}
	x = Fn25472(m, d<<5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if x == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d < U {
		goto P
	}
	y = U
Q:
	z = d << 1
	if y < z {
		goto R
	}
	V = z
S:
	W = V << 4
	if W != 0 {
		goto T
	}
U:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != 0 {
		goto V
	}
W:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = aK
	X = aJ
	goto M
d:
	return
P:
	y = d
	goto Q
R:
	V = y
	goto S
T:
	base.MemoryCopy(m, x, T, W)
	goto U
V:
	Fn25474(m, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto W
N:
	Z = Y - o
	goto O
s:
	aa = l0 + 14
	goto t
v:
	q = aP
	goto w
x:
	ae = l1
	goto y
z:
	E = ae
	goto A
B:
	ah = e
	goto C
D:
	r = ah
	goto E
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if D&2 != 0 {
		goto X
	}
	aj = aQ
Y:
	Fn26466(m, E<<1+aj, C, r)
	a = m.M
	goto G
X:
	aj = l0 + 14
	goto Y
J:
	ay = math.Float64frombits(uint64(0xfff0000000000000))
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l1
	if l1 < 16 {
		i = l1
		goto g
	}
	ak = 15
	al = l1 - ak
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if F < 0 {
		goto Z
	}
	am = F >> 5
aa:
	if uint32(am) <= uint32(al) {
		i = ak
		goto g
	}
	an = 14
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F&2 != 0 {
		goto ab
	}
	ao = aZ
ac:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1+ao))))
	if a0&64512 == 56320 {
		goto ad
	}
	ap = 15
ae:
	i = ap
g:
	aq = 8
	ar = l0 + aq
	G = l4 + aq
	Fn26735(m, ar, l1-i, i, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(G+i<<1))) = uint16(as)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if H < as {
		goto af
	}
	I = H >> 5
ag:
	at = I - l1
	if at < 16 {
		t = at
		goto h
	}
	au = l1 + 14
	if uint32(I) <= uint32(au) {
		t = 15
		goto h
	}
	av = 14
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H&2 != 0 {
		goto ah
	}
	aw = a2
ai:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1+aw))))
	if a3&64512 == 55296 {
		goto aj
	}
	ax = 15
ak:
	t = ax
h:
	J = l4 + 40
	Fn26735(m, ar, l1, t, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(J+t<<1))) = uint16(a4)
	goto I
Z:
	am = aY
	goto aa
ab:
	ao = l0 + an
	goto ac
ad:
	ap = an
	goto ae
af:
	I = a1
	goto ag
ah:
	aw = l0 + av
	goto ai
aj:
	ax = av
	goto ak
}
func Fn26296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, q, r, i, ac, G, ad, H, I, ae, J, K, w, o, b int32
	var f, c, d, j, L, N, O, x, y, z, P, Q, A, B, C, R int32
	var S, D, E, F, s, t, u, T, U, V, e, h, g, af, W, X int32
	var Y, ag, ah, k, l, p, ai, Z, aa, ab int32
	v = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = n + 37
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(n)+36)))
	if H <= v {
		goto e
	}
	if uint32(r) <= uint32(G) {
		goto e
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(I)
	ae = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = I
	J = ae - 1
	K = 1
i:
	w = K
	o = J
	b = ad
	f = H
	c = G
	d = ac
	j = v
f:
	if w == 0 {
		goto j
	}
	if 3 < uint32(f) {
		e = o
		h = b
		g = f
		goto a
	}
	if uint32(i) <= uint32(b) {
		s = o
		t = b
		u = f
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(N)
	O = 1
	x = b + O
	y = N | o<<8
	z = f + O
	if z == 4 {
		goto k
	}
	if uint32(i) <= uint32(x) {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z+q))) = uint8(P)
	Q = 2
	A = b + Q
	B = P | y<<8
	C = f + Q
	if C == 4 {
		goto m
	}
	if uint32(i) <= uint32(A) {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(R)
	S = 3
	D = b + S
	E = R | B<<8
	F = f + S
	if F == 4 {
		goto o
	}
	if uint32(D) < uint32(i) {
		goto p
	}
	s = E
	t = D
	u = F
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(T)+36)) = uint8(u)
	k = t
	l = c
	p = d
b:
	if uint32(i) <= uint32(k) {
		goto d
	}
	if uint32(l) < uint32(r) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ai {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	return
e:
	J = v
	K = 0
	goto i
g:
	w = 0
	o = e
	b = h
	f = g
	c = Z
	d = aa
	j = ab
	goto f
j:
	if uint32(i) <= uint32(b) {
		k = b
		l = c
		p = d
		goto b
	}
	L = 0
	if uint32(r) <= uint32(c) {
		k = b
		l = c
		p = d
		goto b
	}
	w = 1
	o = L
	f = L
	goto f
a:
	if 1114111 < uint32(e) {
		goto h
	}
	if e&2095104 == 55296 {
		goto h
	}
	if uint32(e) <= 65535 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	af = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(af)
	W = e&1023 | -9216
	X = c + 2
	if uint32(X) < uint32(r) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(Y)+116)) = uint16(W)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+65)) = uint8(ag)
	k = h
	l = X
	p = d + 4
	goto b
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(F+q))) = uint8(U)
	V = 4
	e = U | E<<8
	h = b + V
	g = V
	goto a
k:
	e = y
	h = x
	g = 4
	goto a
l:
	s = y
	t = x
	u = z
	goto c
m:
	e = B
	h = A
	g = 4
	goto a
n:
	s = B
	t = A
	u = C
	goto c
o:
	e = E
	h = D
	g = 4
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ah)+36)) = uint8(g)
	k = h
	l = c
	p = d
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	Z = c + 2
	aa = d + 4
	ab = g + j
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(W)
	Z = c + 4
	aa = d + 8
	ab = g + j
	goto g
}
func Fn27211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, F, b, c, p, q, r, j, G, s, e, H, I, J, K, L int32
	var N, O, P, Q, k, R, S, t, T, U, u, V, W, f, X, Y int32
	var Z, aa, ab, l, ac, ad, v, ae, g, h, af, ag, ah, ai, aj, ak int32
	var al, am, w, an, ao, ap, x, y, z, n, aq, A, ar, as, at, au int32
	var B, av, aw, ax, ay, o, az, aA, C, aB, aC, D, aD, d int32
	var E int64
	_, _, _, _, _ = X, ah, ap, au, aD
	i = 0
	F = m.G0
	b = F - 8512
	m.G0 = b
	if l0 == i {
		goto g
	}
	c = l0 + 724
	if c != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 438
	e = Fn12042(m, l1, 67108864, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e < 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	V = Fn27209(m, l0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
e:
	if f == 0 {
		goto k
	}
	Y = Fn27203(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	E = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 131072
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = E
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = Fn27176(m, l0, ab, b+48, b+8508, b+304, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+28))
	v = ad
m:
	Fn27143(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if v != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g == -1 {
		goto c
	}
n:
	h = Fn12026(m, e, b+304, 8192)
	a = m.M
	if h <= 0 {
		goto o
	}
	af = Fn27206(m, l0, g, b+304, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == h {
		goto n
	}
	ah = Fn12030(m, e)
	a = m.M
	d = 0
b:
	m.G0 = b + 8512
	return d
g:
	d = i
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 24332176 {
		goto p
	}
	r = 256
	j = Fn28044(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto q
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(G)
	s = r
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	goto d
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24332176
	s = 0
	goto r
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	J = Fn27384(m, I, b+48, 256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27228(m, l0, 8578759, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = i
	goto b
j:
	N = Fn27203(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		f = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 393216
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4294967300
	P = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k = Fn27176(m, l0, Q, b+48, b+8508, b+304, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+28))
	t = S
t:
	Fn27143(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 1 {
		goto u
	}
	u = 0
v:
	f = u
	goto e
s:
	t = 7
	goto t
u:
	u = U
	goto v
k:
	X = Fn12030(m, e)
	a = m.M
	d = 0
	goto b
c:
	aD = Fn12030(m, e)
	a = m.M
	d = 0
	goto b
l:
	v = 7
	goto m
o:
	if h < 0 {
		goto w
	}
	au = Fn12030(m, e)
	a = m.M
	B = 0
	av = Fn27203(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		d = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967300
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	o = Fn27176(m, l0, ay, b+8508, b+8504, b+48, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if o == 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	C = aA
y:
	Fn27143(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if C != 1 {
		d = B
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if aC != 0 {
		goto z
	}
	D = f
A:
	d = D
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = Fn27203(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto B
	}
C:
	ap = Fn12030(m, e)
	a = m.M
	if c != 0 {
		goto D
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	ar = Fn27384(m, ai, b+48, 256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn27228(m, l0, 8578788, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967300
	al = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	w = Fn27176(m, l0, am, b+8508, b+8504, b+48, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if w != 0 {
	}
	Fn27143(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 24332176 {
		goto E
	}
	z = 256
	n = Fn28044(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto F
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aq)
	A = z
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	goto f
E:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24332176
	A = 0
	goto G
x:
	C = 7
	goto y
z:
	D = 0
	goto A
}
func Fn27480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, H, o, I, x, J, p, K, y, L, q, N, r, O, P int32
	var z, s, b, c, d, t, W, A, X, u, e, Q, Y, v, Z, f int32
	var aa, g, B, ab, R, ac, S, ad, T, h, ae, C, af, D, ag, U int32
	var i, E, ah, ai, aj, j, ak, al, am, k, an, ao, ap, l, aq, V int32
	var ar, as, n, at, au, av, w, aw, ax, ay, az int32
	F = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	G = 28
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	o = 24
	I = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	x = 20
	J = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	p = 16
	K = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	y = 12
	L = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	q = 8
	N = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = 4
	O = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	s = 19
	b = 25
	c = 26
	d = ((F+(H+(I+(J+(K+(L+(N+(O+(P+int32(uint32(z*s+16777216)>>(uint(b)%32)))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+z)>>(uint(b)%32)*s + P
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	t = 2
	W = int32(uint32(d) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(W)
	A = 1
	X = int32(uint32(d) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(X)
	u = 5
	e = O + d>>(uint(c)%32)
	Q = 14
	Y = int32(uint32(e) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(Y)
	v = 6
	Z = int32(uint32(e) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+r))) = uint8(Z)
	f = 3
	aa = int32(uint32(d)>>(uint(o)%32))&f | e<<(uint(t)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(aa)
	g = N + e>>(uint(b)%32)
	B = 13
	ab = int32(uint32(g) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+q))) = uint8(ab)
	R = 7
	ac = int32(uint32(g) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+R))) = uint8(ac)
	S = 22
	ad = g<<(uint(f)%32) | int32(uint32(e&29360128)>>(uint(S)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(ad)
	T = 11
	h = L + g>>(uint(c)%32)
	ae = int32(uint32(h) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+T))) = uint8(ae)
	C = 10
	af = int32(uint32(h) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+C))) = uint8(af)
	D = 21
	ag = h<<(uint(u)%32) | int32(uint32(g&65011712)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(ag)
	U = 15
	i = K + h>>(uint(b)%32)
	E = 18
	ah = int32(uint32(i) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+U))) = uint8(ah)
	ai = int32(uint32(i) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+Q))) = uint8(ai)
	aj = int32(uint32(i) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+B))) = uint8(aj)
	j = J + i>>(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+p))) = uint8(j)
	ak = i<<(uint(v)%32) | int32(uint32(h&33030144)>>(uint(s)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+y))) = uint8(ak)
	al = int32(uint32(j) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+E))) = uint8(al)
	am = int32(uint32(j) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(am)
	k = I + j>>(uint(b)%32)
	an = int32(uint32(k) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(an)
	ao = int32(uint32(k) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(ao)
	ap = int32(uint32(j)>>(uint(o)%32))&A | k<<(uint(A)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(ap)
	l = H + k>>(uint(c)%32)
	aq = int32(uint32(l) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+o))) = uint8(aq)
	V = 23
	ar = int32(uint32(l) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+V))) = uint8(ar)
	as = l<<(uint(f)%32) | int32(uint32(k&58720256)>>(uint(V)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+S))) = uint8(as)
	n = F + l>>(uint(b)%32)
	at = int32(uint32(n) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+27))) = uint8(at)
	au = int32(uint32(n) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(au)
	av = n<<(uint(r)%32) | int32(uint32(l&31457280)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+b))) = uint8(av)
	w = z + n>>(uint(c)%32)
	aw = int32(uint32(w) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(aw)
	ax = int32(uint32(w) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(ax)
	ay = int32(uint32(w&33292288) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+31))) = uint8(ay)
	az = w<<(uint(v)%32) | int32(uint32(n&66060288)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+G))) = uint8(az)
	return
}
