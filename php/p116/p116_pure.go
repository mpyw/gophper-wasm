//go:build !arm64 && !amd64

package p116

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p115"
	"math"
	"unsafe"
)

func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, aC, n, aD, c, j, g, aE, aF, k, aG, aH, o, h, aI, aJ int32
	var U, aK, aL, i, e, V, p, W, X, Y, Z, b, aM, aa, ab, q int32
	var r, s, t, u, v, ac, aN, ad, aO, ae, w, af, x, y, z, A int32
	var B, C, D, ag, aP, ah, aQ, ai, E, aj, F, G, l, H, I, J int32
	var K, L, ak, aR, al, aS, am, N, an, O, ao, ap, d, aT, aU, aV int32
	var aq, aW, f, ar, aX, aY, as, aZ, P, Q, at, a0, au, av, aw, a1 int32
	var R, a2, S, ax, a3, ay, az, aA, aB int32
	var a4, a5, a6, a7 float32
	T = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aD
	j = T
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch g - 32 {
	case 0, 8:
		goto g
	case 1, 2, 3, 4, 5, 6, 7:
		o = g
		h = c
		goto c
	default:
	}
	if g == 9 {
		goto g
	}
	if g != 71 {
		o = g
		h = c
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if aE != 77 {
		i = c
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aF != 84 {
		i = c
		goto d
	}
	k = c + 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch aG - 43 {
	case 0, 2:
		goto q
	default:
		i = c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	e = 0
r:
	V = e + i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32((p-48)&255) < 10 {
		goto e
	}
	if uint32((p&-33-65)&255) < 26 {
		goto e
	}
	W = p - 43
	X = (W<<7 | int32(uint32(W&254)>>1)) & 255
	if uint32(X) < 3 {
		goto e
	}
	if X != 26 {
		goto s
	}
e:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + Y
	e = e + Y
	goto r
g:
	aB = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	c = aB
	j = j + base.B2i32(g == 40)
	goto p
f:
	if j == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = a2
	ax = j
t:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a3 != 41 {
		goto h
	}
	ay = 1
	az = S + ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = ax - ay
	if aA != 0 {
		S = az
		ax = aA
		goto t
	}
h:
	m.G0 = n + 16
	return R
c:
	switch o&255 - 43 {
	case 0:
		goto u
	default:
		i = h
		goto d
	case 2:
		goto v
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	o = aH
	h = k
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	aK = Fn292(m, l0, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	R = U - aK
	goto f
u:
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	aI = Fn292(m, l0, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		R = aI
		goto f
	}
b:
	return 0
s:
	Z = 1
	b = Fn9498(m, Z, e+Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if e != 0 {
		goto w
	}
x:
	aa = 0
	if 5 < e {
		goto y
	}
	ab = 9387552
	q = 8963371
	r = Fn28022(m, q)
	a = m.M
	s = Fn28022(m, b)
	a = m.M
	if q == b {
		goto z
	}
	if uint32(r) < uint32(s) {
		goto A
	}
	t = s
B:
	if t == 0 {
		goto i
	}
	u = q
	v = b
	ac = t
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[0]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[0]))))
	if ad == ae {
		goto D
	}
	x = ad - ae
j:
	if x == 0 {
		f = ab
		goto a
	}
	y = 8471428
	z = Fn28022(m, y)
	a = m.M
	A = Fn28022(m, b)
	a = m.M
	if y == b {
		goto E
	}
	if uint32(z) < uint32(A) {
		goto F
	}
	B = A
G:
	if B == 0 {
		goto k
	}
	C = y
	D = b
	ag = B
H:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[0]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0]))))
	if ah == ai {
		goto I
	}
	F = ah - ai
l:
	if F == 0 {
		f = ab
		goto a
	}
	G = 9367472
	l = 8487911
J:
	H = Fn28022(m, b)
	a = m.M
	I = Fn28022(m, l)
	a = m.M
	if b == l {
		goto K
	}
	if uint32(H) < uint32(I) {
		goto L
	}
	J = I
M:
	if J == 0 {
		goto m
	}
	K = b
	L = l
	ak = J
N:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[0]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[0]))))
	if al == am {
		goto O
	}
	O = al - am
n:
	if O == 0 {
		f = G
		goto a
	}
	ao = G + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		G = ao
		l = ap
		goto J
	}
	d = 9387568
P:
	a4 = *(*float32)(unsafe.Add(a, uint32(d+8)))
	if base.F32_eq(a4, float32(-1)) != 0 {
		goto Q
	}
R:
	a5 = *(*float32)(unsafe.Add(a, uint32(d+24)))
	if base.F32_eq(a5, float32(-1)) != 0 {
		goto S
	}
T:
	a6 = *(*float32)(unsafe.Add(a, uint32(d+40)))
	if base.F32_eq(a6, float32(-1)) != 0 {
		goto U
	}
V:
	aq = d + 48
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aW != 0 {
		d = aq
		goto P
	}
	P = 0
	Q = aa
o:
	at = Fn131(m, b, l4, n+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if at != 0 {
		goto W
	}
	au = Q
X:
	av = base.B2i32(au == 0)
	aw = P
Y:
	Fn9443(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	R = aw
	goto f
w:
	base.MemoryCopy(m, b, i, e)
	goto x
y:
	P = 0
	Q = aa
	goto o
a:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aX
	a7 = *(*float32)(unsafe.Add(a, uint32(f)+8))
	Fn331(m, l2, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	as = base.I32_trunc_sat_f32_s(a7) + ar*-3600
	aZ = Fn28015(m, 9127308, b)
	a = m.M
	if aZ != 0 {
		av = 0
		aw = as
		goto Y
	}
	P = as
	Q = 1
	goto o
z:
	x = 0
	goto j
i:
	x = r - s
	goto j
A:
	t = r
	goto B
D:
	w = 1
	af = ac - w
	if af != 0 {
		u = u + w
		v = v + w
		ac = af
		goto C
	}
	goto i
E:
	F = 0
	goto l
k:
	F = z - A
	goto l
F:
	B = z
	goto G
I:
	E = 1
	aj = ag - E
	if aj != 0 {
		C = C + E
		D = D + E
		ag = aj
		goto H
	}
	goto k
K:
	O = 0
	goto n
m:
	O = H - I
	goto n
L:
	J = H
	goto M
O:
	N = 1
	an = ak - N
	if an != 0 {
		K = K + N
		L = L + N
		ak = an
		goto N
	}
	goto m
Z:
	f = d + 16
	goto a
aa:
	f = d + 32
	goto a
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT == 0 {
		f = d
		goto a
	}
	goto R
S:
	aU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if aU == 0 {
		goto Z
	}
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if aV == 0 {
		goto aa
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = at
	au = 1
	goto X
}
func Fn496(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9565(m, K, 8702491, b)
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
	p = Fn531(m, O, 1, q, q, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn15715(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	T = Fn15738(m, d, 0, 64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = Fn16462(m, d, V)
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
	aa = Fn15742(m, d, 0, b+24, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < aa {
		goto j
	}
c:
	s = Fn15016(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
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
	x = Fn15016(m)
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
	Fn15712(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15665(m, p)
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
q:
	r = 0
	Fn8929(m, r, 2, 8410049, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn9490(m, y&-8+24)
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
	al = Fn15742(m, d, z, b+24, aj, ak)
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
	i = Fn9495(m, c, 1, h, 24)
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
	Fn11806(m, k+8)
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
	u = Fn9519(m, 1, 72)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = u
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
	Fn9443(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	C = Fn15016(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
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
	H = Fn15016(m)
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
	Fn28045(m, c)
	a = m.M
	goto d
v:
	l = 2
	goto b
w:
	E = Fn9519(m, 1, 72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	f = E
	goto x
z:
	at = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = at
	goto A
f:
	g = Fn9490(m, h&-8+24)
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
	Fn9643(m, k, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ao, b, F, G, ap, g, p, aq, ar, H, as, at, I, J, K int32
	var L, au, q, av, d, N, aw, O, ax, ay, az, aA, r, aB, aC, aD int32
	var aE, P, Q, aF, R, aG, s, e, aH, t, aI, aJ, aK, u, v, aL int32
	var aM, S, aN, h, i, aO, T, aP, aQ, U, aR, aS, V, W, X, k int32
	var w, aT, aU, aV, aW, aX, aY, aZ, a0, Y, a1, Z, a2, j, x, l int32
	var a3, y, z, f, aa, A, ab, B, ac, C, ad, ae, af, D, a4, ag int32
	var E, ah, ai, n, a5, c, a6, a7, a8, a9, ba, aj, bb, bc, ak, bd int32
	var al, be, bf, bg, am, bh, an, bi, bj, bk int32
	_, _, _ = aY, a7, a9
	o = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto e
	}
	p = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 4 {
		goto k
	}
	H = 1
	as = Fn9553(m, p, b+4, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto e
	}
	I = 9
	J = p
	K = H
l:
	L = 0
	Fn9530(m, I, K, L, L, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	q = g - 24
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto m
	}
n:
	O = 0
	Fn11878(m, O, 8916423, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	G = 1
	Fn9529(m, 0, G)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		I = G
		J = 0
		K = o
		goto l
	}
a:
	return
k:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	goto e
o:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = Fn19972(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	switch az - 100 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ak == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bd
s:
	be = Fn20170(m, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(bg)))
	if am == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bh
u:
	bi = Fn19995(m, an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	Fn697(m, bb, be, 8570344, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	d = g - 20
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aw != 0 {
		goto o
	}
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 1 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+27)))
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
g:
	P = g - 12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		goto v
	}
	e = Q
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aH&1 == 0 {
		goto f
	}
	t = g - 8
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if aI != 0 {
		goto f
	}
	aJ = Fn9493(m, e, 4, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if e <= 0 {
		goto f
	}
	u = o
	v = o
x:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = Fn19993(m, aM, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = Fn28022(m, S)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = i + 16
	if h != 0 {
		goto y
	}
z:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(h+T))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aQ+v))) = i
	U = u + 1
	if e != U {
		u = U
		v = v + 4
		goto x
	}
f:
	aR = Fn11261(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	if e <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = V & 2
	X = 0
	k = X
	w = X
A:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn712(m, aT, aV, k, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if W != 0 {
		goto B
	}
C:
	if V&1 == 0 {
		goto h
	}
	if W == 0 {
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a0 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	j = *(*int32)(unsafe.Add(a, uint32(a2+w)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < x {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x <= 47 {
		goto D
	}
E:
	y = j + 16
	z = b + 28
	f = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = base.B2i32(aa == 45)
	ab = y + A
	B = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		c = f
		goto c
	}
	ac = l - A
	if 10 < ac {
		c = f
		goto c
	}
	if base.B2i32(ac == 10)&base.B2i32(51 <= B) != 0 {
		c = f
		goto c
	}
	C = B - 48
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if aa == 45 {
		goto F
	}
	ad = 1
G:
	if l != ad {
		goto H
	}
	n = C
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a5 == 45 {
		goto J
	}
	if n < 0 {
		c = f
		goto c
	}
K:
	c = 1
c:
	if c == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = Fn11310(m, Z, a6, b+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	aj = k + 1
	if e != aj {
		k = aj
		w = w + 4
		goto A
	}
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	if R == 0 {
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R)+144)))
	s = aG
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	e = s
	goto w
L:
	s = 0
	goto M
y:
	base.MemoryCopy(m, T, S, h)
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = Fn11310(m, aX, k, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto C
d:
	a9 = Fn11293(m, Z, j, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto h
D:
	if x != 45 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((a3-58)&255) < 246 {
		goto d
	}
	goto E
F:
	ad = 2
	goto G
H:
	ae = A ^ -1 + l
	af = C
	D = ab + 1
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		c = f
		goto c
	}
	E = af*10 + ag
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	ah = 1
	ai = ae - ah
	if ai != 0 {
		ae = ai
		af = E
		D = D + ah
		goto N
	}
	n = E
	goto I
J:
	if n-1 < 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - n
	goto K
r:
	al = 0
	goto s
t:
	an = 0
	goto u
}
func Fn744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, b, F, G, H, ap, g, p, aq, ar, I, as, at, J, K int32
	var L, N, au, q, av, e, O, aw, P, ax, Q, ay, h, az, r, aA int32
	var aB, aC, s, t, aD, aE, R, aF, i, j, aG, S, aH, aI, T, u int32
	var aJ, aK, aL, aM, U, aN, aO, aP, aQ, V, aR, W, aS, aT, aU, X int32
	var aV, Y, aW, aX, aY, aZ, a0, a1, a2, Z, aa, ab, ac, l, v, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, ad, bb, ae, bc, k, w, n, bd, x int32
	var y, f, af, z, ag, A, ah, B, ai, aj, ak, C, be, al, D, am int32
	var an, o, bf, d, bg, bh, bi, bj, bk, ao, bl, bm, bn int32
	_, _, _, _ = a8, bh, bj, bm
	E = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto d
	}
	p = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 4 {
		goto j
	}
	I = 1
	as = Fn9553(m, p, c+-28, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	J = I
	K = p
	L = 9
k:
	N = 0
	Fn9530(m, L, J, N, N, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
d:
	q = g - 24
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto l
	}
m:
	P = 0
	Fn11878(m, P, 8916423, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
i:
	G = 1
	H = 0
	Fn9529(m, H, G)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		J = H
		K = 0
		L = G
		goto k
	}
a:
	return
j:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	goto d
n:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if Q == 0 {
		goto o
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+144)))
	h = ay
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if az&1 == 0 {
		goto f
	}
	r = g - 8
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto f
	}
	aB = Fn9493(m, h, 4, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if h <= 0 {
		goto f
	}
	s = E
	t = E
q:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	R = Fn19993(m, aE, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = Fn28022(m, R)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	S = j + 16
	if i != 0 {
		goto r
	}
s:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i+S))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aI+s))) = j
	T = t + 1
	if h != T {
		s = s + 4
		t = T
		goto q
	}
f:
	u = g - 12
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	aJ = Fn11261(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	U = Fn19972(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if U != 100 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = Fn11264(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < Z {
		goto v
	}
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = Fn11308(m, bl, c+-48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto t
l:
	e = g - 20
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aw != 0 {
		goto n
	}
	goto m
o:
	h = 0
	goto p
r:
	base.MemoryCopy(m, S, R, i)
	goto s
u:
	if U == 101 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if aO == 0 {
		goto x
	}
y:
	Fn11805(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
x:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aR
A:
	aS = Fn20170(m, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	if X == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aV
C:
	aW = Fn19995(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	Fn697(m, aP, aS, 8570344, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto y
z:
	W = 0
	goto A
B:
	Y = 0
	goto C
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = aa & 2
	ac = 0
	l = ac
	v = ac
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Fn712(m, a3, a5, l, c+-24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ab != 0 {
		goto E
	}
F:
	if aa&1 == 0 {
		goto g
	}
	if ab == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if ba == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb + 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g-8)))
	k = *(*int32)(unsafe.Add(a, uint32(bc+v)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < w {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w <= 47 {
		goto G
	}
H:
	x = k + 16
	y = c + -4
	f = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = base.B2i32(af == 45)
	ag = x + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(n)) != 0 {
		d = f
		goto b
	}
	ah = n - z
	if 10 < ah {
		d = f
		goto b
	}
	if base.B2i32(ah == 10)&base.B2i32(51 <= A) != 0 {
		d = f
		goto b
	}
	B = A - 48
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	if af == 45 {
		goto I
	}
	ai = 1
J:
	if n != ai {
		goto K
	}
	o = B
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 45 {
		goto M
	}
	if o < 0 {
		d = f
		goto b
	}
N:
	d = 1
b:
	if d == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = Fn11310(m, ae, bg, c+-24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	ao = l + 1
	if Z != ao {
		l = ao
		v = v + 4
		goto D
	}
	goto w
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = Fn11310(m, a7, l, c+-24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto F
c:
	bj = Fn11293(m, ae, k, c+-24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
G:
	if w != 45 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((bd-58)&255) < 246 {
		goto c
	}
	goto H
I:
	ai = 2
	goto J
K:
	aj = z ^ -1 + n
	ak = B
	C = ag + 1
O:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = (be - 48) & 255
	if 9 < uint32(al) {
		d = f
		goto b
	}
	D = ak*10 + al
	*(*int32)(unsafe.Add(a, uint32(y))) = D
	am = 1
	an = aj - am
	if an != 0 {
		aj = an
		ak = D
		C = C + am
		goto O
	}
	o = D
	goto L
M:
	if o-1 < 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - o
	goto N
}
func Fn929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, b, L, N, O, P, Q, R, S, s, e, T, t, U, u int32
	var V, W, c, y, X, q, l, Y, Z, g, aa, ab, h, ac, v, z int32
	var A, B, C, ad, ae, n, w, af, ag, o, p, d, ah, ai, aj, i int32
	var ak, al, j, am, an, f, ao, x, D, E, F, G, ap, aq, k, ar int32
	var as, H, at, I, au, r, av, aw int32
	J = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(J)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 87
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	N = Fn9565(m, L, 8990900, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	Q = Fn12191(m, b+36, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	e = Fn9504(m, s, 2, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
k:
	Fn12194(m, b+36)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s<<(uint(t)%32) | t
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U << (uint(t) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e + 16
	u = Fn12193(m, b+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		o = e
		p = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == 0 {
		o = e
		p = u
		goto d
	}
	c = e
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X != 0 {
		d = c
		goto e
	}
	q = y + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != 1 {
		goto f
	}
	g = Fn9507(m, c, 1, q, l&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		r = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q + l
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab & -513
	n = g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + n + 16
	w = Fn12193(m, b+36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if w != 0 {
		o = n
		p = w
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ag != 0 {
		c = n
		goto l
	}
	o = n
	p = w
d:
	switch p {
	case 0, 4:
		d = o
		goto e
	default:
	}
	Fn9443(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
n:
	I = 4
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	Fn12194(m, b+36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
b:
	Fn9443(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto g
	}
	j = Fn9507(m, d, 1, i, 24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i + 1
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an & -513
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(k+i)+16)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if as&64 != 0 {
		goto q
	}
	H = 262
r:
	I = H
	goto o
f:
	h = Fn9504(m, 1, q, l&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		r = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = q + l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(z) {
		goto s
	}
	A = z
t:
	B = A + 1
	if B != 0 {
		goto u
	}
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 == 0 {
		goto w
	}
x:
	n = h
	goto m
s:
	A = v
	goto t
u:
	C = 16
	base.MemoryCopy(m, h+C, c+C, B)
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae - 1
	goto x
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn8929(m, 0, 2, 8427809, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -3
	goto n
g:
	f = Fn9504(m, 1, i, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		r = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = i + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(x) < uint32(D) {
		goto y
	}
	E = D
z:
	F = E + 1
	if F != 0 {
		goto A
	}
B:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		k = f
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	k = f
	goto h
y:
	E = x
	goto z
A:
	G = 16
	base.MemoryCopy(m, f+G, d+G, F)
	goto B
q:
	H = 6
	goto r
}
func Fn1966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, b, aH, S, aI, p, aJ, q, c, aK, aL, r, aM, T, aN, C int32
	var D, U, V, W, s, X, t, Y, aO, E, aP, aQ, aR, F, aS, aT int32
	var G, aU, aV, aW, H, aX, aY, aZ, a0, a1, a2, a3, d, k, l, Z int32
	var a4, a5, a6, aa, a7, ab, a8, ac, ad, u, a9, ba, ae, I, e, af int32
	var ag, bb, v, ah, f, ai, g, bc, bd, be, aj, bf, ak, bg, al, am int32
	var w, bh, bi, an, J, h, bj, bk, x, n, ao, bl, bm, bn, ap, bo int32
	var aq, bp, ar, as, y, bq, br, at, K, i, bs, bt, z, o, au, bu int32
	var bv, bw, av, bx, aw, by, ax, ay, A, bz, bA, az, L, j, bB, bC int32
	var aA, bD, bE, bF, bG, bH, aB, bI, bJ, N, bK int32
	var B int64
	var bL, O, P, bM, Q, R, bN, bO, aC, bP, bQ, aD, bR, bS, aE float64
	var aF float32
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != 4 {
		goto u
	}
	q = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 8 {
		goto v
	}
	E = c
w:
	if E == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn9530(m, 3, 1, aQ+16, 0, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
u:
	S = 4
	Fn9529(m, S, S)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 0
	Fn9530(m, 1, p, p, p, p)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
a:
	return
c:
	F = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS != 7 {
		goto y
	}
	G = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 5 {
		goto z
	}
	O = Fn9556(m, G, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_eq(O, O) != 0 {
		P = O
		goto j
	}
	Fn9530(m, 9, 3, 0, 20, G)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	if c == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if r == c {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&1 != 0 {
		goto A
	}
	W = r
B:
	s = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(s == c)
	if s == c {
		t = X
		goto d
	}
	if s != 0 {
		W = s
		goto B
	}
	t = X
d:
	Y = t
C:
	if Y != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	E = aO
	goto w
A:
	T = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if T == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+288))
	C = aN
	D = T - 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	V = base.B2i32(U == c)
	if U == c {
		t = V
		goto d
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto E
	}
	t = V
	goto d
D:
	Y = 0
	goto C
x:
	Fn9530(m, 9, 1, 0, 18, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
y:
	Fn9530(m, 9, 2, 0, 6, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
j:
	H = l0 + 96
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aX == 5 {
		goto F
	}
	Q = Fn9556(m, H, 4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if base.F64_eq(Q, Q) != 0 {
		R = Q
		goto k
	}
	Fn9530(m, 9, 4, 0, 20, H)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
z:
	bL = *(*float64)(unsafe.Add(a, uint32(G)))
	P = bL
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if a1 == 3 {
		goto G
	}
	Fn9538(m, 2, 8414671, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
F:
	bM = *(*float64)(unsafe.Add(a, uint32(H)))
	R = bM
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9538(m, 2, 9228705, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9538(m, 2, 8505210, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	d = 0
	k = b + 32
I:
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if a4&4 != 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+(a8|d)<<2)))
	if ac == -1 {
		I = Z
		goto f
	}
	ad = ac
K:
	u = ad + ab
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a9 != d {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ba != 0 {
		goto l
	}
	e = u
m:
	if e == 0 {
		goto n
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af == 10 {
		goto L
	}
	v = e
	ah = af
M:
	if ah&255 != 7 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ai != 3 {
		goto H
	}
	g = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bc&4 != 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+(bg|g)<<2)))
	if al == -1 {
		J = g
		goto g
	}
	am = al
O:
	w = am + ak
	bh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bh != g {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bi != 0 {
		goto o
	}
	h = w
p:
	if h == 0 {
		N = g
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj == 5 {
		goto P
	}
	bO = Fn11654(m, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aC = bO
Q:
	*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_demote_f64(aC)
	x = 1
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bl&4 != 0 {
		goto R
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+(bp|x)<<2)))
	if ar == -1 {
		K = ao
		goto h
	}
	as = ar
S:
	y = as + aq
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bq != x {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if br != 0 {
		goto q
	}
	i = y
r:
	if i == 0 {
		N = x
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bs != 5 {
		goto T
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(i)))
	aD = bQ
U:
	*(*float32)(unsafe.Add(a, uint32(k+4))) = base.F32_demote_f64(aD)
	z = 2
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	au = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bu&4 != 0 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+(by|z)<<2)))
	if ax == -1 {
		L = au
		goto i
	}
	ay = ax
W:
	A = ay + aw
	bz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bz != z {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bA != 0 {
		goto s
	}
	j = A
t:
	if j == 0 {
		N = z
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bB != 5 {
		goto X
	}
	bS = *(*float64)(unsafe.Add(a, uint32(j)))
	aE = bS
Y:
	*(*float32)(unsafe.Add(a, uint32(k+8))) = base.F32_demote_f64(aE)
n:
	aA = d + 1
	if aA != 3 {
		d = aA
		k = k + 12
		goto I
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(P)<<1) {
		goto Z
	}
	aF = base.F32_demote_f64(P)
	if base.F32_eq(aF, float32(0)) != 0 {
		goto aa
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(R)<<1) {
		goto ab
	}
	bG = Fn1985(m, a3, b+32, aF, base.F32_demote_f64(R))
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto ac
	}
	aB = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	goto b
f:
	e = I
	goto m
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(d) < uint32(a5) {
		goto ae
	}
af:
	e = 0
	goto m
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aa = a6 + d<<4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if a7 != 0 {
		I = aa
		goto f
	}
	goto af
ag:
	I = Z
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != -1 {
		ad = ae
		goto K
	}
	goto ag
L:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	v = ag + 8
	ah = bb
	goto M
g:
	h = J
	goto p
N:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(g) < uint32(bd) {
		goto ah
	}
ai:
	h = 0
	goto p
ah:
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = be + 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bf != 0 {
		J = aj
		goto g
	}
	goto ai
aj:
	J = g
	goto g
o:
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if an != -1 {
		am = an
		goto O
	}
	goto aj
P:
	bN = *(*float64)(unsafe.Add(a, uint32(h)))
	aC = bN
	goto Q
h:
	i = K
	goto r
R:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(x) < uint32(bm) {
		goto ak
	}
al:
	i = 0
	goto r
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = bn + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bo != 0 {
		K = ap
		goto h
	}
	goto al
am:
	K = ao
	goto h
q:
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if at != -1 {
		as = at
		goto S
	}
	goto am
T:
	bP = Fn11654(m, i)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aD = bP
	goto U
i:
	j = L
	goto t
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(z) < uint32(bv) {
		goto an
	}
ao:
	j = 0
	goto t
an:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = bw + 32
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bx != 0 {
		L = av
		goto i
	}
	goto ao
ap:
	L = au
	goto i
s:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if az != -1 {
		ay = az
		goto W
	}
	goto ap
X:
	bR = Fn11654(m, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aE = bR
	goto Y
Z:
	Fn9538(m, 3, 8788102, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
aa:
	Fn9538(m, 3, 9213503, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ab:
	Fn9538(m, 4, 8788102, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
ac:
	aB = 3
	goto ad
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ad, b, ae, af, B, ag, C, ah, p, ai, aj, D, E, ak, F int32
	var G, H, I, al, q, am, an, ao, ap, aq, ar, d, as, c, r, e int32
	var f, g, J, at, au, i, av, j, K, aw, L, ax, ay, N, O, az int32
	var aA, aB, P, s, aC, Q, k, aD, R, t, aE, S, l, u, T, aF int32
	var v, U, V, W, w, X, n, aG, Y, Z, o, x, y, aH, aI, z int32
	var aJ, aK, aa, aL, aM, aN, ab, aO, aP, aQ, aR, aS, ac, A, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _, _ = an, ax, az, aH, aJ, aT, aV
	h = 0
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	Fn2376(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != B {
		goto g
	}
	p = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 6 {
		goto h
	}
	D = 1
	E = Fn9547(m, p, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		q = E
		goto b
	}
	F = p
	G = 9
	H = D
	I = 4
i:
	Fn9530(m, G, H, 0, I, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	aV = Fn26714(m, b+80)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	an = Fn2395(m, b+80, q+16, am, b+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[4])) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aq {
		goto j
	}
	d = b + 12
	as = m.G0
	c = as - 3488
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 23896072
	r = -3200
k:
	e = c + 276 + r
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(e+3464))) = uint16(f)
	g = 24309316
	*(*int32)(unsafe.Add(a, uint32(e+3460))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3400))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3396))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3336))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3332))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3272))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3268))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3208))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3204))) = g
	J = r + 320
	if J != 0 {
		r = J
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+3480)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23896092
	base.MemoryFill(m, c+68, int32(0), int32(65))
	Fn23200(m, c+136, b+80, c+276, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = m.G0
	i = au - 16
	m.G0 = i
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	j = 0
l:
	K = int32(*(*int8)(unsafe.Add(a, uint32(j+(c+116)))))
	if 0 < K {
		goto m
	}
n:
	O = j + 1
	if O != 16 {
		j = O
		goto l
	}
	az = Fn26720(m, d, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if aB == 0 {
		goto d
	}
	P = 97
	s = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if Q < s {
		goto o
	}
	k = Q >> 5
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if R&2 != 0 {
		goto q
	}
	t = aD
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = base.I32_extend16_s(R)
	if S < 0 {
		goto s
	}
	l = S >> 5
t:
	if s < l {
		goto u
	}
	u = l
v:
	T = 0
	aF = m.G0
	v = aF - 16
	m.G0 = v
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(P)
	U = l - u
	if k < U {
		goto w
	}
	V = U
x:
	W = 0
	if W <= k {
		goto y
	}
	w = W
z:
	if w <= 0 {
		o = T
		goto e
	}
	X = w << 1
	n = t + u<<1
A:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if P == aG {
		goto B
	}
	Y = 2
	Z = X - Y
	if Z != 0 {
		X = Z
		n = n + Y
		goto A
	}
	o = T
e:
	m.G0 = v + 16
	if o != 0 {
		goto C
	}
	x = -1
D:
	if x < 0 {
		goto d
	}
	y = 0
	aH = Fn26711(m, d, x, 1, y, y, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 23896072
	z = 3140
E:
	aJ = Fn26714(m, c+276+z)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = z + -64
	if aa != -60 {
		z = aa
		goto E
	}
	m.G0 = c + 3488
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[4])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aM {
		goto F
	}
	ab = Fn2396(m, b+12, b+76)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[4])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if aS&64 != 0 {
		goto H
	}
	ac = 262
I:
	A = ac
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aT = Fn26714(m, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
g:
	C = 1
	Fn9529(m, C, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = h
	G = B
	H = h
	I = 0
	goto i
h:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aj
	goto b
j:
	Fn2377(m, 0, 8758236)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(j+(c+100)))))
	L = K
J:
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(aw)
	ax = Fn26695(m, d, i+14, 0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		L = N
		goto J
	}
	goto n
o:
	k = aC
	goto p
q:
	t = b + 18
	goto r
s:
	l = aE
	goto t
u:
	u = s
	goto v
w:
	V = k
	goto x
y:
	w = V
	goto z
B:
	o = n
	goto e
C:
	x = (o - t) >> 1
	goto D
F:
	Fn2377(m, 0, 8643529)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = 2
	goto f
G:
	Fn2377(m, 0, 9165414)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	A = 2
	goto f
H:
	ac = 6
	goto I
}
func Fn2529(m *base.Module, l0 int32, l1 int32) {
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
	ak = Fn9547(m, D, aj)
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
	am = Fn9547(m, F, al)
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
	an = 9357320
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
	bh = Fn9553(m, H, l+12, ao)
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
	Fn9530(m, a6, a4, 0, a5, a3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
r:
	Fn9529(m, 2, 4)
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
	Fn9538(m, 3, 9237430, 0)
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
	bm = Fn28022(m, v+as)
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
	aq = Fn9547(m, u, ap)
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
	d = Fn9500(m, J, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if b != 0 {
		goto F
	}
G:
	n = Fn9500(m, K, c)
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
	Fn9443(m, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9443(m, d)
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
	a0 = Fn2543(m, K, c, J, b, i, aZ, 1, aZ, I)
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
	bw = Fn28008(m, j, bv, c-O)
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
	r = Fn28008(m, S, bx, Q+R-S)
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
func Fn2670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, K, b, L, N, O, P, s, Q, R, S, c, d, T, h, i int32
	var t, U, u, V, W, X, Y, Z, aa, v, ab, ac, e, j, k, w int32
	var x, ad, ae, af, y, ag, z, A, B, C, l, D, ah, E, f, ai int32
	var aj, ak, al, am, F, an, n, ao, ap, aq, ar, as, at, au, o, av int32
	var p, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, aG, q, aH, aI int32
	var aJ, aK, aL, aM, aN, r, H, aO, aP, aQ, aR, aS, I, aT, aU int32
	var aV, aW float64
	var aX, J int64
	_, _, _, _ = aq, ay, aJ, aT
	g = 0
	K = m.G0
	b = K - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	Fn2376(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 120
	if O == 8 {
		goto i
	}
	s = 0
j:
	Q = Fn9566(m, N, s, 8702527, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	d = c - 16
	Fn2376(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = c - 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto l
	}
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23897620
	switch u - 1 {
	case 0:
		goto f
	case 1:
		goto m
	case 2:
		goto g
	case 3:
		goto n
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aa == 8 {
		goto o
	}
	v = 3
p:
	Fn9538(m, v, 8470429, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	aT = Fn26714(m, b+52)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	m.G0 = b + 128
	return
a:
	return
i:
	s = l0 + 16
	goto j
k:
	t = 0
	Fn11878(m, t, 8598123, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
d:
	r = c - 12
	H = Fn2396(m, b+52, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[4])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < aQ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aS&64 != 0 {
		goto r
	}
	I = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11641(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = c - 12
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, G, aG, b+52, b+36, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[4])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM <= 0 {
		goto d
	}
	Fn2384(m, d, 8926845)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if av == 5 {
		goto t
	}
	aX = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	J = aX
u:
	p = c - 12
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	ay = m.T0[ax].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, i, J, b+52, b+36, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[4])) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB <= 0 {
		goto d
	}
	Fn2384(m, d, 8926845)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11643(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = *(*float64)(unsafe.Add(a, uint32(an)))
	n = c - 12
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	aq = m.T0[ap].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, F, aV, b+52, b+36, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[4])) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if at <= 0 {
		goto d
	}
	Fn2384(m, d, 8926845)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if W != 4 {
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
		Y = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(Y)
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24309316
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23897620
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23897620
	goto f
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac == 8 {
		goto v
	}
	Fn9538(m, 3, 8941403, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	v = 2
	goto p
v:
	e = b + 32
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == 0 {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 1 {
		goto x
	}
	C = k
y:
	l = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if e != 0 {
		goto z
	}
A:
	if l == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = ah + 16
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	Fn9538(m, 2, 8942507, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
h:
	E = 9357320
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	f = E
	goto c
w:
	if e != 0 {
		goto h
	}
	f = 9357320
	goto c
C:
	if e != 0 {
		goto h
	}
	f = 9357320
	goto c
x:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if ad&252 == 204 {
		goto D
	}
	z = k
	A = w
E:
	B = 1
	if uint32(B) < uint32((A-B)&255) {
		goto C
	}
	C = z
	goto y
D:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = y
	A = ag
	goto E
z:
	if l != 0 {
		goto F
	}
	D = 9357320
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto A
F:
	D = 9159636
	goto G
B:
	f = 9357320
	goto c
t:
	aW = *(*float64)(unsafe.Add(a, uint32(o)))
	J = base.I64_trunc_sat_f64_s(aW)
	goto u
q:
	Fn2384(m, d, 9165414)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	I = 6
	goto s
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aA, x, y, h, aB, i, z, j, A, B, aC, C, D, c, aD int32
	var aE, E, F, aF, G, H, I, k, aG, l, J, n, K, L, aH, N int32
	var O, aI, d, aJ, aK, P, Q, aL, R, S, T, o, aM, p, U, q int32
	var V, W, aN, X, Y, Z, r, aO, s, aa, t, ab, ac, aP, ad, ae int32
	var e, aQ, aR, af, ag, aS, ah, ai, aj, ak, g, aT, aU, al, am, aV int32
	var an, aW, aX, aY, ao, aZ, a0, a1, a2, ap, aq, u, a3, v, ar, w int32
	var as, at, a4, au, av, a5, f, a6, a7, aw, ax, a8, ay, az, a9, ba int32
	var bb int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aA&1 != 0 {
		goto r
	}
	aj = b - 179
	if 10 < uint32(aj) {
		goto d
	}
	ak = int32(1) << (uint(aj) % 32)
	if ak&1185 != 0 {
		goto e
	}
	if ak&66 == 0 {
		goto d
	}
s:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2-4)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	switch am - 181 {
	case 0, 8:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto f
	default:
	}
	if am != 101 {
		goto f
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aV == 2 {
		goto u
	}
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an - 1
v:
	goto s
c:
	ba = Fn3522(m, l0, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	return ba
b:
	Fn3472(m, l0, l1, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return 1
g:
	if b != 101 {
		goto c
	}
	goto b
r:
	switch b - 178 {
	case 0:
		goto w
	case 1, 6, 8:
		goto x
	case 2, 7:
		goto b
	case 3, 4, 5, 9, 10:
		goto c
	case 11:
		goto y
	default:
	}
	x = b - 31
	if !(uint32(x) <= 10) {
		goto g
	}
	if int32(1)<<(uint(x)%32)&1553 == 0 {
		goto g
	}
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	p = aM + o<<2 - 4
	U = o
z:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(b == W)&base.B2i32(V == 2) != 0 {
		Y = q
		goto A
	}
	aN = Fn3355(m, W, V, 64)
	a = m.M
	if aN != 0 {
		goto h
	}
	X = U - 1
	if X != 0 {
		p = p - 4
		U = X
		goto z
	}
h:
	Y = 0
A:
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if r == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aO + r<<2 - 4
	aa = r
B:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(189 == ac)&base.B2i32(ab == 2) != 0 {
		ae = t
		goto C
	}
	aP = Fn3355(m, ac, ab, 64)
	a = m.M
	if aP != 0 {
		goto i
	}
	ad = aa - 1
	if ad != 0 {
		s = s - 4
		aa = ad
		goto B
	}
i:
	ae = 0
C:
	if ae == 0 {
		goto D
	}
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<2-4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	switch ag - 181 {
	case 0, 8:
		goto F
	case 1, 2, 3, 4, 5, 6, 7:
		goto j
	default:
	}
	if ag != 101 {
		goto j
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aS == 2 {
		goto G
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah - 1
H:
	goto E
w:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if k == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	l = aG + k<<2 - 4
	J = k
I:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if base.B2i32(189 == L)&base.B2i32(K == 2) != 0 {
		O = n
		goto J
	}
	aH = Fn3355(m, L, K, 64)
	a = m.M
	if aH != 0 {
		goto k
	}
	N = J - 1
	if N != 0 {
		l = l - 4
		J = N
		goto I
	}
k:
	O = 0
J:
	if O == 0 {
		goto K
	}
L:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	switch Q - 181 {
	case 0, 8:
		goto M
	case 1, 2, 3, 4, 5, 6, 7:
		goto l
	default:
	}
	if Q != 101 {
		goto l
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aL == 2 {
		goto N
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R - 1
O:
	goto L
y:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if h == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	i = aB + h<<2 - 4
	z = h
P:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(189 == B)&base.B2i32(A == 2) != 0 {
		D = j
		goto Q
	}
	aC = Fn3355(m, B, A, 64)
	a = m.M
	if aC != 0 {
		goto m
	}
	C = z - 1
	if C != 0 {
		i = i - 4
		z = C
		goto P
	}
m:
	D = 0
Q:
	if D == 0 {
		goto b
	}
R:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2-4)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	switch F - 181 {
	case 0, 8:
		goto S
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	default:
	}
	if F != 101 {
		goto n
	}
S:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aF == 2 {
		goto T
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G - 1
U:
	goto R
T:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H - 1
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 1
K:
	Fn3472(m, l0, l1, 0)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		return 1
	}
a:
	return 0
N:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S - 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
D:
	return 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai - 1
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if u == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = a3 + u<<2 - 4
	ar = u
Y:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(189 == at)&base.B2i32(as == 2) != 0 {
		av = w
		goto Z
	}
	a4 = Fn3355(m, at, as, 64)
	a = m.M
	if a4 != 0 {
		goto o
	}
	au = ar - 1
	if au != 0 {
		v = v - 4
		ar = au
		goto Y
	}
o:
	av = 0
Z:
	if av == 0 {
		goto aa
	}
ab:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2-4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	switch ax - 181 {
	case 0, 8:
		goto ac
	case 1, 2, 3, 4, 5, 6, 7:
		goto p
	default:
	}
	if ax != 101 {
		goto p
	}
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if a8 == 2 {
		goto ad
	}
p:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ay == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay - 1
ae:
	goto ab
d:
	ap = b - 35
	if 6 < uint32(ap) {
		goto c
	}
	if int32(1)<<(uint(ap)%32)&97 == 0 {
		goto c
	}
	goto e
u:
	aW = Fn3475(m, l0, l1, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = Fn2956(m, aY, 25540088)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ao
	if ao == 0 {
		return 1
	}
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0 == 0 {
		goto ah
	}
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2)+144)) = 3
	return 1
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto ai
aa:
	Fn3472(m, l0, l1, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	return 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if az == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az - 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
	goto q
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, y, h, b, c, i, j, g, q, D, u, z, r, n, A, B int32
	var v, w, k, x, C, d, l, o, e, f, p, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = t + y
	if y == 0 {
		goto h
	}
	if l3 == 0 {
		goto h
	}
	b = l2
	c = t
m:
	i = c + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 27 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = base.I32_extend8_s(j)
	A = (n - 33) & 255
	if 62 < uint32(A) {
		goto i
	}
	if r != 32 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65344
	o = i
d:
	e = o
	f = b + 4
c:
	if uint32(h) <= uint32(e) {
		p = e
		s = f
		goto e
	}
	if uint32(f) < uint32(l2+l3<<2) {
		b = f
		c = e
		goto m
	}
	p = e
	s = f
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - p
	return (s - l2) >> 2
h:
	p = t
	s = l2
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	o = l
	goto d
f:
	if 0 <= n {
		goto o
	}
	if 62 < uint32((n+95)&255) {
		l = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65216
	o = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = c + 2
	goto d
g:
	d = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	p = h
	s = b + 4
	goto e
p:
	l = c + 2
	goto b
n:
	if h-i < 2 {
		goto j
	}
	g = c + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 36 {
	case 0:
		goto q
	default:
		goto p
	case 4:
	}
	if q&247 == 66 {
		goto r
	}
	if q&255 != 73 {
		l = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	e = g
	f = b
	goto c
q:
	if q&253 == 64 {
		goto s
	}
	if q&255 != 40 {
		l = g
		goto b
	}
	if uint32(h) <= uint32(g) {
		l = g
		goto b
	}
	u = c + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if z&253 == 64 {
		goto t
	}
	if z != 63 {
		l = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 160
	e = u
	f = b
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	e = g
	f = b
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	e = u
	f = b
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = g
	f = b
	goto c
i:
	if r != 128 {
		goto u
	}
	if n < 33 {
		goto f
	}
v:
	if i == h {
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((B-33)&255) {
		d = -1
		goto a
	}
	v = j*94 + B
	if r == 128 {
		goto w
	}
	if 19 < uint32(A) {
		goto g
	}
	d = v + 54209
	goto a
u:
	if n < 33 {
		goto f
	}
	if r == 160 {
		goto v
	}
	goto f
w:
	w = v - 3135
	k = v - 3102
	if uint32(k) <= 170 {
		goto x
	}
	if uint32(k-1161) <= 93 {
		x = k<<1 + 22137886
		goto k
	}
	if 7840 < uint32(k) {
		goto y
	}
l:
	x = w<<1 + 22056768
k:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if C != 0 {
		d = C
		goto a
	}
	goto g
y:
	if 375 < uint32(k-8305) {
		goto g
	}
	x = k<<1 + 22124126
	goto k
x:
	switch w - 31 {
	case 0:
		d = 65340
		goto a
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto l
	case 29:
		goto B
	case 49:
		goto C
	case 50:
		goto D
	default:
	}
	if w != 137 {
		goto l
	}
	d = 65506
	goto a
D:
	d = 65505
	goto a
C:
	d = 65504
	goto a
B:
	d = 65293
	goto a
A:
	d = 8741
	goto a
z:
	d = 65374
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	o = i
	goto d
}
func Fn4178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, l, C, D, E, F, G, n, c, aV, H, aW, I, aX, J int32
	var aY, K, aZ, L, a0, N, a1, O, a2, P, a3, Q, a4, R, a5, S int32
	var a6, T, a7, U, a8, V, a9, W, ba, o, X, Y, Z, aa, ab, ac int32
	var ad, p, f, e, g, h, ae, b, af, ag, bb, ah, bc, ai, bd, aj int32
	var be, ak, bf, al, bg, am, bh, an, bi, ao, bj, ap, bk, aq, bl, ar int32
	var bm, as, bn, at, bo, au, bp, av, bq, i, q, aw, ax, j, r, s int32
	var k, ay, t, az, aA, aB, aC, aD, br, u, aE, aF, aG, v, w, d int32
	var aH, aI, bs, aJ, bt, aK, bu, aL, bv, aM, bw, aN, bx, aO, by, aP int32
	var bz, x, aQ, aR, y, z, aS, bA, bB, aT, aU int32
	A = int32(uint32(l0) >> 16)
	B = l0 & 65535
	if 5552 <= uint32(l2) {
		goto b
	}
	f = l1
	e = l2
	g = A
	h = B
c:
	if e != 0 {
		goto d
	}
	aT = g
	aU = h
e:
	return aT<<16 | aU
b:
	l = l1
	C = l2
	D = A
	E = B
f:
	F = D
	G = E
	n = -5552
g:
	c = l + n
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	H = G + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	I = H + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	J = I + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	K = J + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	L = K + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	N = L + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	O = N + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	P = O + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	Q = P + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	R = Q + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	S = R + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	T = S + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	U = T + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	V = U + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	W = V + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	o = W + ba
	X = H + F + I + J + K + L + N + O + P + Q + R + S + T + U + V + W + o
	Y = n + 16
	if Y != 0 {
		F = X
		G = o
		n = Y
		goto g
	}
	Z = 65521
	aa = base.I32_rem_u_s(X, Z)
	ab = base.I32_rem_u_s(o, Z)
	ac = 5552
	ad = l + ac
	p = C - ac
	if 5551 < uint32(p) {
		l = ad
		C = p
		D = aa
		E = ab
		goto f
	}
	f = ad
	e = p
	g = aa
	h = ab
	goto c
d:
	if uint32(e) < 16 {
		goto h
	}
	ae = f + e&8176
	b = f
	af = g
	ag = h
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = ag + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ai = ah + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aj = ai + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	ak = aj + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	al = ak + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	am = al + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	an = am + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	ao = an + bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	ap = ao + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aq = ap + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	ar = aq + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	as = ar + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	at = as + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	au = at + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	av = au + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	i = av + bq
	q = ah + af + ai + aj + ak + al + am + an + ao + ap + aq + ar + as + at + au + av + i
	aw = b + 16
	if aw != ae {
		b = aw
		af = q
		ag = i
		goto i
	}
	ax = e & 15
	if ax == 0 {
		y = q
		z = i
		goto a
	}
	j = ax
	r = q
	s = i
	k = ae
j:
	ay = j & 7
	if ay == 0 {
		goto k
	}
	t = k
	az = r
	aA = s
	aB = ay
l:
	aC = 1
	aD = t + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = aA + br
	aE = u + az
	aF = aB - aC
	if aF != 0 {
		t = aD
		az = aE
		aA = u
		aB = aF
		goto l
	}
	aG = aD
	v = aE
	w = u
m:
	if uint32(j) < 8 {
		y = v
		z = w
		goto a
	}
	d = aG
	aH = v
	aI = w
n:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aJ = aI + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aK = aJ + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aL = aK + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aM = aL + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aN = aM + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aO = aN + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aP = aO + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	x = aP + bz
	aQ = x + (aP + (aO + (aN + (aM + (aL + (aK + (aH + aJ)))))))
	aR = d + 8
	if aR != j+k {
		d = aR
		aH = aQ
		aI = x
		goto n
	}
	y = aQ
	z = x
a:
	aS = 65521
	bA = base.I32_rem_u_s(z, aS)
	bB = base.I32_rem_u_s(y, aS)
	aT = bB
	aU = bA
	goto e
h:
	j = e
	r = g
	s = h
	k = f
	goto j
k:
	aG = k
	v = r
	w = s
	goto m
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, s, Q, t, R, S, b, e, u, T, v, U, V, h, W, f int32
	var X, w, Y, Z, p, i, aa, x, j, y, ab, z, ac, A, ad, k int32
	var ae, g, af, B, ag, ah, q, l, ai, C, n, D, aj, E, ak, F int32
	var al, c, G, am, H, an, ao, I, ap, J, K, o, L, N, aq, ar int32
	var r, O, P, as, at, au, av, aw, ax, ay, az int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(s) <= uint32(d) {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if uint32(R) <= uint32(d) {
		goto i
	}
j:
	b = l2 + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(u) <= uint32(e) {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	U = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if uint32(U) <= uint32(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + l2
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto c
	}
	if h&1 != 0 {
		goto o
	}
	j = h + l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ab == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y | 64
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac & -257
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ad & -33
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto d
	}
	if k&1 != 0 {
		goto r
	}
	n = k + l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if aj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D | 64
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak & -257
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al & -33
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(G) <= uint32(c) {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	an = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if uint32(an) <= uint32(c) {
		goto w
	}
x:
	I = c + l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	Fn4189(m, I, l1, l2, 3177, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J != 0 {
		goto y
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K == 0 {
		goto f
	}
	o = K + l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L != 0 {
		goto A
	}
	r = o
B:
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if O == 0 {
		goto f
	}
	P = l2 + O
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	Fn4191(m, P, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	Fn4202(m, b+24, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	return
C:
	Fn4241(m, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn12165(m, ay, -1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn4241(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn12165(m, av, -1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(s+Q) {
		goto b
	}
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if uint32(d) < uint32(S) {
		goto b
	}
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(u+T) {
		goto b
	}
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(v)+132))
	if uint32(e) < uint32(V) {
		goto b
	}
	goto n
o:
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	f = W + h&-2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if X != 0 {
		goto E
	}
	w = Fn4243(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == w {
		goto F
	}
	x = w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	goto c
a:
	return
F:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = Z + 17
	i = Fn4227(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	if p != 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2018634629121
	x = i
	goto G
H:
	base.MemoryCopy(m, i, f, p)
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y | 320
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	g = ae + k&-2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if af != 0 {
		goto J
	}
	B = Fn4243(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == B {
		goto K
	}
	C = B
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	goto d
K:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = ah + 17
	l = Fn4227(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l == 0 {
		goto C
	}
	if q != 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l))) = 2018634629121
	C = l
	goto L
M:
	base.MemoryCopy(m, l, g, q)
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D | 320
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(G+am) {
		goto e
	}
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+132))
	if uint32(c) < uint32(ao) {
		goto e
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + l2
	goto z
A:
	N = l2 + L
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	Fn4191(m, N, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = ar
	goto B
}
func Fn4478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, c, ae, x, y, z, j, af, A, B int32
	var g, o, C, ag, ah, ai, D, aj, E, ak, F, G, k, al, am, H int32
	var p, f, an, ao, ap, aq, l, I, q, ar, J, r, as, at, au, av int32
	var d, h, aw, s, ax, ay, az, aA, e, t, n, aB, aC, K, aD, aE int32
	var aF, aG, aH, L, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, N int32
	var aS, aT, O, aU, P, aV, aW, aX, Q, aY, aZ, a0, R, a1, i, a2 int32
	var a3, S, a4, v, T, a5, U, w, a6, V, a7, a8, a9, W, ba, bb int32
	var X int32
	_ = aB
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Z&1 != 0 {
		goto l
	}
	ac = Fn9498(m, 1, 60)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
m:
	ae = 56
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = Fn28008(m, x, 59, y)
	a = m.M
	if z != 0 {
		goto n
	}
o:
	B = 30
	if l1 == 0 {
		l = B
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 2
	C = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag&4 != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ak|o)<<2)))
	if F == -1 {
		p = C
		goto c
	}
	G = F
q:
	k = G + E
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != o {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if am != 0 {
		goto f
	}
	f = k
g:
	if f == 0 {
		l = B
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if an == 4 {
		goto r
	}
	ap = Fn11642(m, f, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
b:
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = Fn28030(m, q, 9156560)
	a = m.M
	if ar != 0 {
		goto s
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == J {
		d = J
		h = q
		goto h
	}
	as = Fn28022(m, r)
	a = m.M
	at = Fn7907(m, r, as, 9269288, 3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = at
	h = av
h:
	aw = Fn28030(m, h, 9156783)
	a = m.M
	if aw != 0 {
		e = I
		t = h
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		e = I
		t = h
		goto i
	}
	ax = Fn28022(m, s)
	a = m.M
	ay = Fn7907(m, s, ax, 9269288, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = ay
	t = aA
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aB = Fn11745(m, b+40, n, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if n != 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn11749(m, b+40, 8951495, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
w:
	if e != 0 {
		goto x
	}
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aI)+16)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = Fn27117(m, aK+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aN&1 != 0 {
		goto z
	}
	aQ = Fn9467(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = aQ
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	N = 0
	Fn11260(m, u, N, N, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aT&1 != 0 {
		goto B
	}
C:
	if d == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	R = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto D
	}
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == v {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+256))
	U = a5
G:
	if U == 0 {
		goto H
	}
	W = 0
	Fn4470(m, l0, W, 7, 9175093, W, 8979600, 1565)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22762468
	Fn4480(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	X = v
I:
	m.G0 = b + 48
	return X
l:
	aa = Fn9519(m, 1, 60)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = aa
		goto m
	}
a:
	return 0
n:
	j = z
J:
	af = 32
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	A = Fn28008(m, j, 59, x+y-j)
	a = m.M
	if A != 0 {
		j = A
		goto J
	}
	goto o
c:
	f = p
	goto g
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(o) < uint32(ah) {
		goto K
	}
L:
	f = 0
	goto g
K:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = ai + 32
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		p = D
		goto c
	}
	goto L
M:
	p = C
	goto c
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != -1 {
		G = H
		goto q
	}
	goto M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	l = ao
	goto b
s:
	d = 0
	h = q
	goto h
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	base.MemoryCopy(m, K+aD+16, t, n)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11749(m, b+40, 9269768, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11749(m, b+40, 9269780, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	aO = Fn9441(m, 44)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = aO
	goto A
B:
	O = Fn9441(m, 44)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	P = 0
	Fn11260(m, O, P, P, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto C
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a2&64 != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	Fn9443(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto E
F:
	U = 1
	goto G
H:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+240)) = l0
	*(*int32)(unsafe.Add(a, uint32(w)+236)) = 3356
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	a6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22762468
	V = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7 | V
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	a9 = a8 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a9)
	X = V
	goto I
	goto k
}
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn9498(m, 1, 52)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22763296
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
	b9 = Fn11852(m, b+12, 0, 8421535, c+16)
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
	cC = Fn4418(m, l2, l1, c+44)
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
	cJ = Fn11852(m, b+16, 0, 8421521, c)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = 8954204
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
	cl = Fn11642(m, g, 0)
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
	cw = Fn11642(m, h, 0)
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
	bz = Fn11642(m, f, 0)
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
	bY = Fn4343(m, c+40, aI)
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
	bI = Fn4343(m, c+40, o)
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[28]))))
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
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[28]))))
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
	Fn11882(m, 8959709, c+32)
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
	Fn11882(m, 9082670, aO)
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
	Fn9443(m, aP)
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
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[29]))))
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
func Fn4590(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9530(m, 3, 1, aA+16, 0, g)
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
	Fn8929(m, al, 8, 8854391, al)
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
	Fn27143(m, 0)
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
	e = Fn4572(m, u)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8929(m, 0, 2, 8576053, f)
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
	Fn9443(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	Fn27143(m, d)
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
	Fn11878(m, ah, 8479709, ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
i:
	aP = Fn27191(m, b, 0)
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
	Z = Fn27163(m, b)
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
	s = Fn27168(m, b, Y, X, ad, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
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
	Fn27143(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn27129(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 0
	a0 = Fn27168(m, b, Y, X, af, af)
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
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	T = 0
	Fn8929(m, T, 8192, 8911708, T)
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
	N = Fn9547(m, r, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		O = N
		goto m
	}
	Fn9530(m, 9, 3, 0, 4, r)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
H:
	Fn9529(m, 2, 3)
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
	y = Fn9547(m, k, x)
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
	B = Fn9547(m, l, A)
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
	Fn9530(m, 9, D, 0, 4, C)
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
	K = Fn9547(m, q, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if K != 0 {
		L = K
		goto l
	}
	Fn9530(m, 9, 2, 0, 4, q)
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
	ay = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9530(m, 9, 1, 0, 18, g)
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
	Fn11878(m, Q, 8916859, Q)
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
	Fn27143(m, aa)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = Fn27163(m, b)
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
	Fn8929(m, ac, 8, 8438384, ac)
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
	u = 9328803
	goto h
u:
	u = 9303208
	goto h
v:
	Fn28045(m, e)
	a = m.M
	goto c
s:
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	bd = Fn9574(m, l1, bc)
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
func Fn4632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, c, A, aj, j, ak, k, d, al, am, l, an, B, ao, r, s int32
	var C, D, E, n, F, o, G, ap, t, aq, u, ar, as, at, au, H int32
	var av, aw, ax, v, ay, I, az, aA, J, aB, aC, K, aD, L, N, p int32
	var O, aE, w, aF, aG, x, P, g, Q, aH, h, b, aI, aJ, aK, R int32
	var aL, y, aM, aN, S, aO, aP, aQ, aR, aS, T int32
	var e, q, U, z, V, W, X, Y, Z, aa, f, ab, ac, ad, ae, af int64
	var ag, ah, i int64
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A&-2 != 2 {
		goto i
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[34]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 8 {
		goto j
	}
	t = d
k:
	if t != 0 {
		goto l
	}
	Fn9530(m, 9, 1, 0, 18, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	Fn9529(m, 2, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	return
f:
	if A == 2 {
		goto g
	}
	v = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 4 {
		goto m
	}
	az = Fn9553(m, v, c+8, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = aC
o:
	if uint32(K) < 3 {
		goto g
	}
	Fn9538(m, 3, 9120747, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9530(m, 3, 1, aw+16, 0, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
d:
	u = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 4 {
		goto p
	}
	at = Fn9553(m, u, c+12, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	H = 0
	Fn9530(m, 9, 2, H, H, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
j:
	if d == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if l == d {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto q
	}
	E = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto e
	}
	if n != 0 {
		E = n
		goto r
	}
	o = F
e:
	G = o
s:
	if G != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	t = ap
	goto k
q:
	B = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if B == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+288))
	r = ao
	s = B - 1
u:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = base.B2i32(C == d)
	if C == d {
		o = D
		goto e
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto u
	}
	o = D
	goto e
t:
	G = 0
	goto s
p:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = L - 8
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if p == 0 {
		goto v
	}
	w = 0
	if p == w {
		x = w
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+256))
	if aF == 1 {
		x = w
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+468))
	x = aG
h:
	P = *(*int32)(unsafe.Add(a, uint32(L-4)))
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 90300 <= x {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = Fn27207(m, g, P, Q, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = aR
x:
	if 0 <= T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	K = I
	goto o
n:
	J = 0
	Fn9530(m, 9, 3, J, J, v)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
v:
	O = 0
	Fn11878(m, O, 8916811, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	e = base.I64_extend_i32_s(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = m.G0
	b = h + -64
	m.G0 = b
	q = -1
	aI = Fn27203(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		i = q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+608))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if R == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	U = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	z = 8
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e<<(uint(V)%64) | e&W<<(uint(X)%64) | (e&Y<<(uint(Z)%64) | e&aa<<(uint(z)%64)) | (int64(uint64(e)>>(uint(z)%64))&aa | int64(uint64(e)>>(uint(Z)%64))&Y | (int64(uint64(e)>>(uint(X)%64))&W | int64(uint64(e)>>(uint(V)%64))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + -8
	y = Fn27177(m, g, R, h+-56, 8, h+-60, 0, h+-48, 3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if y == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	S = aN
B:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27143(m, y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if S != 1 {
		i = q
		goto c
	}
	if aO != 8 {
		i = q
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	i = f<<(uint(ab)%64) | f&ac<<(uint(ad)%64) | (f&ae<<(uint(af)%64) | f&ag<<(uint(ah)%64)) | (int64(uint64(f)>>(uint(ah)%64))&ag | int64(uint64(f)>>(uint(af)%64))&ae | (int64(uint64(f)>>(uint(ad)%64))&ac | int64(uint64(f)>>(uint(ab)%64))))
c:
	m.G0 = b - -64
	T = base.I32_wrap_i64(i)
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9182216
	Fn27228(m, g, 8566178, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = q
	goto c
A:
	S = 7
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, bD, b, ax, d, j, bE, ay, bF, F, az, aA, G, H, aB, aC int32
	var bG, aD, aE, aF, aG, aH, aI, aJ, h, i, aK, aL, bH, aM, aN, bI int32
	var aO, aP, bJ, aQ, aR, bK, aS, aT, I, bL, bM, aU, aV, J, bN, aW int32
	var bO, K, aX, bP, bQ, aY, c, L, r, s, bR, bS, aZ, a0, N, A int32
	var bT, bU, O, P, bV, a1, bW, Q, R, bX, a2, S, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, a3, a4, e, t, b7, a5, b8, T, U, b9, a6 int32
	var ca, V, W, cb, a7, k, a8, cc, cd, X, Y, ce, a9, Z, aa, cf int32
	var ba, u, bb, bc, n, o, cg, bd, ch, ab, ac, ci, be, bf, cj, ad int32
	var ae, ck, bg, v, cl, af, cm, cn, bh, B, bi, ag, ah, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, bj, bk, bl, f, w, cB int32
	var bm, cC, ai, aj, cD, bn, cE, ak, al, cF, bo, l, bp, cG, cH, am int32
	var an, cI, bq, ao, ap, cJ, br, x, bs, p, q, cK, bt, cL, aq, ar int32
	var cM, bu, bv, cN, as, at, cO, bw, y, cP, au, cQ, cR, bx, C, by int32
	var bz, cS, cT, bA, cU, cV, cW, cX, cY, cZ, c0, c1, D, c2, c3, z int32
	var c4, c5, bB, c6, av, c7, bC, c8, c9, da, db, g int32
	var aw, dc, dd, de, df, dg int64
	_, _, _ = bP, cl, cP
	E = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aw
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == E {
		goto w
	}
	j = Fn9498(m, d, 16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	if uint32(bF) < uint32(d) {
		I = -1
		goto i
	}
	F = 0
	if d == F {
		I = F
		goto i
	}
	az = ay + 48
	aA = d & 3
	if aA == 0 {
		goto x
	}
	G = j
	H = az
	aB = aA
y:
	dc = *(*int64)(unsafe.Add(a, uint32(H)))
	aC = 8
	bG = *(*int32)(unsafe.Add(a, uint32(H+aC)))
	*(*int32)(unsafe.Add(a, uint32(G+aC))) = bG
	*(*int64)(unsafe.Add(a, uint32(G))) = dc
	aD = 16
	aE = H + aD
	aF = G + aD
	aG = aB - 1
	if aG != 0 {
		G = aF
		H = aE
		aB = aG
		goto y
	}
	aH = aF
	aI = aE
	aJ = d & -4
z:
	if uint32(d) < 4 {
		I = F
		goto i
	}
	h = aH
	i = aI
	aK = aJ
A:
	dd = *(*int64)(unsafe.Add(a, uint32(i)))
	aL = 8
	bH = *(*int32)(unsafe.Add(a, uint32(i+aL)))
	*(*int32)(unsafe.Add(a, uint32(h+aL))) = bH
	*(*int64)(unsafe.Add(a, uint32(h))) = dd
	aM = 16
	de = *(*int64)(unsafe.Add(a, uint32(i+aM)))
	aN = 24
	bI = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	*(*int32)(unsafe.Add(a, uint32(h+aN))) = bI
	*(*int64)(unsafe.Add(a, uint32(h+aM))) = de
	aO = 32
	df = *(*int64)(unsafe.Add(a, uint32(i+aO)))
	aP = 40
	bJ = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = bJ
	*(*int64)(unsafe.Add(a, uint32(h+aO))) = df
	aQ = 48
	dg = *(*int64)(unsafe.Add(a, uint32(i+aQ)))
	aR = 56
	bK = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	*(*int32)(unsafe.Add(a, uint32(h+aR))) = bK
	*(*int64)(unsafe.Add(a, uint32(h+aQ))) = dg
	aS = -64
	aT = aK - 4
	if aT != 0 {
		h = h - aS
		i = i - aS
		aK = aT
		goto A
	}
	I = F
i:
	if I == -1 {
		goto B
	}
	if d != 1 {
		goto o
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bM != 7 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	if aV != 0 {
		c = aU
		L = aV
		r = 1
		goto j
	}
k:
	Fn9443(m, j)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 96
	return g
w:
	g = -1
	goto b
a:
	return 0
x:
	aH = j
	aI = az
	aJ = d
	goto z
B:
	Fn9443(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = -1
	goto b
j:
	s = ax - 83312
	if l3 == 4 {
		goto C
	}
	aZ = 0
D:
	*(*uint16)(unsafe.Add(a, uint32(ax-83304))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	a0 = 4
	N = b + a0
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bT&a0 != 0 {
		goto E
	}
	if A != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
p:
	bY = Fn5657(m, s, c, b+4, b+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY < 0 {
		goto G
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5922(m, b+60, b1, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 != 0 {
		goto H
	}
I:
	a3 = 4
	a4 = b + a3
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(a4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = b7 & a3
	if a5 != 0 {
		goto J
	}
	if uint32(e) <= uint32(t) {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t
	W = ca + t*24 + 8
K:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cb != 0 {
		k = V
		goto q
	}
	a7 = V + 1
	if e != a7 {
		V = a7
		W = W + 24
		goto K
	}
c:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bc = 4
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b+bc)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = cg & bc
	if bd == 0 {
		goto L
	}
	bf = 3
	if uint32(n) <= uint32(o) {
		B = bf
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = o
	ae = cj + o<<4 + 8
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ck != 0 {
		v = ad
		goto l
	}
	bg = ad + 1
	if n != bg {
		ad = bg
		ae = ae + 16
		goto M
	}
	B = bf
g:
	bi = B
N:
	if bi != 3 {
		goto O
	}
	bz = bb
P:
	Fn9443(m, j)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT <= 0 {
		goto r
	}
	bA = -1
	cU = Fn5658(m, l0, l1, s, base.I32_extend16_s(bz), b+60, l4, 1, l5)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if 0 <= cU {
		goto r
	}
	Fn5921(m, b+60)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if r != 0 {
		g = bA
		goto b
	}
	Fn11320(m, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	g = bA
	goto b
o:
	J = Fn9467(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aW = 0
	Fn11260(m, J, d, aW, aW)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if d <= 0 {
		c = J
		L = d
		r = E
		goto j
	}
	K = j
	aX = d
Q:
	bP = Fn11308(m, J, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aY = aX - 1
	if aY != 0 {
		K = K + 16
		aX = aY
		goto Q
	}
	c = J
	L = d
	r = E
	goto j
C:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+120)))
	aZ = base.B2i32(bS != 1)
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(N))) = S
	goto p
s:
	S = A
	goto m
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = 0
	R = bW + 8
R:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bX != 0 {
		S = Q
		goto m
	}
	a2 = Q + 1
	if A != a2 {
		Q = a2
		R = R + 24
		goto R
	}
	goto s
S:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = 0
	P = bU + 8
T:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bV != 0 {
		S = O
		goto m
	}
	a1 = O + 1
	if A != a1 {
		O = a1
		P = P + 16
		goto T
	}
	goto s
E:
	if A != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	goto p
G:
	Fn9443(m, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = -1
	goto b
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto I
q:
	if uint32(e) <= uint32(k) {
		goto c
	}
	a8 = e - 1
	if a5 != 0 {
		goto U
	}
	if k == a8 {
		u = e
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = cd + k*24 + 32
	aa = k + 1
V:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cf == 0 {
		goto W
	}
	u = aa
d:
	*(*int32)(unsafe.Add(a, uint32(a4))) = u
	goto c
J:
	if uint32(e) <= uint32(t) {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = t
	U = b8 + t<<4 + 8
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b9 != 0 {
		k = T
		goto q
	}
	a6 = T + 1
	if e != a6 {
		T = a6
		U = U + 16
		goto X
	}
	goto c
Y:
	X = cc + k<<4 + 24
	Y = k + 1
Z:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ce == 0 {
		goto aa
	}
	u = Y
	goto d
U:
	if k == a8 {
		u = e
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto Y
aa:
	a9 = Y + 1
	if a9 != e {
		X = X + 16
		Y = a9
		goto Z
	}
	u = e
	goto d
W:
	ba = aa + 1
	if ba != e {
		Z = Z + 24
		aa = ba
		goto V
	}
	u = e
	goto d
t:
	Fn11320(m, c)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto k
l:
	cl = base.B2i32(uint32(n) <= uint32(v))
	if uint32(n) <= uint32(v) {
		goto ab
	}
	af = 2
ac:
	if bd != 0 {
		B = af
		goto g
	}
	if uint32(n) <= uint32(v) {
		B = af
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+v*24)+20))
	if cn != 0 {
		goto ad
	}
	bh = 2
ae:
	B = bh
	goto g
L:
	if uint32(n) <= uint32(o) {
		v = o
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = o
	ac = ch + o*24 + 8
af:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ci != 0 {
		v = ab
		goto l
	}
	be = ab + 1
	if n != be {
		ab = be
		ac = ac + 24
		goto af
	}
	bi = 3
	goto N
ab:
	af = 3
	goto ac
ad:
	bh = 1
	goto ae
O:
	ag = bb
	ah = L - 1
ag:
	co = Fn5657(m, s, c, b+4, b+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co < 0 {
		goto ah
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cr == ag&65535 {
		goto u
	}
	cs = Fn5658(m, l0, l1, s, base.I32_extend16_s(ag), b+60, l4, base.B2i32(ah == 0), l5)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if 0 <= cs {
		goto u
	}
	Fn5921(m, b+60)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	goto t
ai:
	bz = bj
	goto P
ah:
	Fn5921(m, b+60)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	goto t
u:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5922(m, b+60, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cy != 0 {
		goto aj
	}
ak:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bk = 4
	bl = b + bk
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = cB & bk
	if bm != 0 {
		goto al
	}
	if uint32(f) <= uint32(w) {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = w
	al = cE + w*24 + 8
am:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cF != 0 {
		l = ak
		goto v
	}
	bo = ak + 1
	if f != bo {
		ak = bo
		al = al + 24
		goto am
	}
e:
	bs = 4
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b+bs)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = cK & bs
	if bt == 0 {
		goto an
	}
	bv = 3
	if uint32(p) <= uint32(q) {
		C = bv
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = q
	at = cN + q<<4 + 8
ao:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cO != 0 {
		y = as
		goto n
	}
	bw = as + 1
	if p != bw {
		as = bw
		at = at + 16
		goto ao
	}
	C = bv
h:
	by = C
ap:
	if by != 3 {
		ag = bj
		ah = ah - 1
		goto ag
	}
	goto ai
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ak
v:
	if uint32(f) <= uint32(l) {
		goto e
	}
	bp = f - 1
	if bm != 0 {
		goto aq
	}
	if l == bp {
		x = f
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = cH + l*24 + 32
	ap = l + 1
ar:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cJ == 0 {
		goto as
	}
	x = ap
f:
	*(*int32)(unsafe.Add(a, uint32(bl))) = x
	goto e
al:
	if uint32(f) <= uint32(w) {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = w
	aj = cC + w<<4 + 8
at:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cD != 0 {
		l = ai
		goto v
	}
	bn = ai + 1
	if f != bn {
		ai = bn
		aj = aj + 16
		goto at
	}
	goto e
au:
	am = cG + l<<4 + 24
	an = l + 1
av:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cI == 0 {
		goto aw
	}
	x = an
	goto f
aq:
	if l == bp {
		x = f
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto au
aw:
	bq = an + 1
	if bq != f {
		am = am + 16
		an = bq
		goto av
	}
	x = f
	goto f
as:
	br = ap + 1
	if br != f {
		ao = ao + 24
		ap = br
		goto ar
	}
	x = f
	goto f
n:
	cP = base.B2i32(uint32(p) <= uint32(y))
	if uint32(p) <= uint32(y) {
		goto ax
	}
	au = 2
ay:
	if bt != 0 {
		C = au
		goto h
	}
	if uint32(p) <= uint32(y) {
		C = au
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+y*24)+20))
	if cR != 0 {
		goto az
	}
	bx = 2
aA:
	C = bx
	goto h
an:
	if uint32(p) <= uint32(q) {
		y = q
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = q
	ar = cL + q*24 + 8
aB:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cM != 0 {
		y = aq
		goto n
	}
	bu = aq + 1
	if p != bu {
		aq = bu
		ar = ar + 24
		goto aB
	}
	by = 3
	goto ap
ax:
	au = 3
	goto ay
az:
	bx = 1
	goto aA
r:
	Fn5921(m, b+60)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if r == 0 {
		goto aC
	}
aD:
	D = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+120)))
	if c3 != 1 {
		g = D
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c4 != 10 {
		goto aE
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	if bC&65280 == 0 {
		g = D
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c8 + 1
	g = D
	goto b
aC:
	Fn11320(m, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aD
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if bB&65280 == 0 {
		g = D
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c6 + 1
	g = D
	goto b
}
func Fn6316(m *base.Module) int32 {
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
	G = Fn8040(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	al = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if al == 1 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn11805(m, e+-32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8042(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aw != 10 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aD = Fn28009(m, q+16, c+16, U)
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
	aF = Fn11745(m, e+-8, C, 0)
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
	aJ = Fn28008(m, ab, 124, aI)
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
	Fn8035(m, e+-8, r, e+-12)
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
	Fn8929(m, 0, 2, 8954706, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
t:
	ay = Fn11774(m, c)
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
	Fn9443(m, i)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = 0
	Fn8929(m, ad, 2, 9284571, e+-48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn11805(m, e+-32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8042(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = ad
	goto b
E:
	aS = Fn11745(m, e+-8, t, 0)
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
	k = Fn9495(m, d, 1, f, 24)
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
	j = Fn9490(m, f&-8+24)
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
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aV, aW, aX, aY, b, aZ, G, a0, U, s, H, a1, V, a2, a3 int32
	var W, t, X, a4, l, n, Y, a5, I, Z, aa, a6, ab, a7, ac, ad int32
	var ae, u, af, v, ag, ah, ai, aj, ak, al, d, e, am, an, ao, ap int32
	var aq, ar, as, at, w, a8, J, au, av, aw, ax, ay, a9, f, g, ba int32
	var az, bb, h, q, o, x, bc, bd, be, aA, bf, aB, p, aC, bg, bh int32
	var bi, bj, K, aD, L, aE, bk, aF, aG, bl, c, N, aH, y, z, i int32
	var bm, aI, bn, bo, aJ, j, bp, bq, br, r, aK, O, aL, bs, A, bt int32
	var aM, bu, k, aN, bv, bw, P, Q, bx, aO, R, aP, B, C, by, aQ int32
	var bz, bA, aR, S, aS, T, D, bB, E, bC, aT, bD int32
	var aU, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	_, _ = a8, bv
	F = 0
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < F {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (aX-int32(uint32(aY^-1)>>30)&1)<<4 - -64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	G = b + 16
	Fn11602(m, G, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = U
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == U {
		goto d
	}
	H = b + 48
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if a1&2 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if V == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+V)))
	W = a3
m:
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	X = t + s<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a4 != 1 {
		goto n
	}
	ae = s & 3
	if ae != 0 {
		goto o
	}
	ak = H
	al = t
p:
	if uint32((s-1)&268435455) < 3 {
		goto d
	}
	d = ak
	e = al
q:
	bG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bH
	am = 24
	bI = *(*int64)(unsafe.Add(a, uint32(e+am)))
	*(*int64)(unsafe.Add(a, uint32(d+am))) = bI
	an = 16
	bJ = *(*int64)(unsafe.Add(a, uint32(e+an)))
	*(*int64)(unsafe.Add(a, uint32(d+an))) = bJ
	ao = 40
	bK = *(*int64)(unsafe.Add(a, uint32(e+ao)))
	*(*int64)(unsafe.Add(a, uint32(d+ao))) = bK
	ap = 32
	bL = *(*int64)(unsafe.Add(a, uint32(e+ap)))
	*(*int64)(unsafe.Add(a, uint32(d+ap))) = bL
	aq = 48
	bM = *(*int64)(unsafe.Add(a, uint32(e+aq)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = bM
	ar = 56
	bN = *(*int64)(unsafe.Add(a, uint32(e+ar)))
	*(*int64)(unsafe.Add(a, uint32(d+ar))) = bN
	as = -64
	at = e - as
	if at != X {
		d = d - as
		e = at
		goto q
	}
d:
	if l1 == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	f = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if l2 != 0 {
		goto s
	}
	aG = f
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bl = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bP = *(*int64)(unsafe.Add(a, uint32(l1-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
u:
	bD = m.G0
	m.G0 = bD + 32
	return G
l:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	W = l0 + 32
	goto m
n:
	l = H
	n = t
v:
	Y = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = 8
	aa = *(*int32)(unsafe.Add(a, uint32(n+Z)))
	*(*int32)(unsafe.Add(a, uint32(l+Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+Y))) = a5
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if aa&65280 != 0 {
		goto w
	}
x:
	ab = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(n+ab)))
	*(*int32)(unsafe.Add(a, uint32(l+ab))) = a7
	ac = 16
	ad = n + ac
	if ad != X {
		l = l + ac
		n = ad
		goto v
	}
	goto d
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a6 + 1
	goto x
o:
	u = H
	af = ae
	v = t
y:
	bE = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bF
	ag = 16
	ah = u + ag
	ai = v + ag
	aj = af - 1
	if aj != 0 {
		u = ah
		af = aj
		v = ai
		goto y
	}
	ak = ah
	al = ai
	goto p
e:
	goto u
b:
	aK = 0
	O = l0 + 44
	aL = Fn11258(m, O, 8807779, 7)
	a = m.M
	if aL != 0 {
		goto z
	}
	A = aK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	bt = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bt != r {
		goto B
	}
	aM = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bu = *(*int32)(unsafe.Add(a, _consts[40]))
	k = *(*int32)(unsafe.Add(a, uint32(bu)+304))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aN == 0 {
		goto D
	}
	P = aN
E:
	Q = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q+(bx|P)<<2)))
	if aO == -1 {
		goto F
	}
	R = aO + Q
	aP = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aP == k {
		T = R
		goto h
	}
	B = R
	C = aP
G:
	by = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if by != P {
		goto f
	}
	if C == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ != bz {
		goto f
	}
	bA = Fn28009(m, C+16, k+16, aQ)
	a = m.M
	if bA == 0 {
		T = B
		goto h
	}
f:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aR == -1 {
		goto H
	}
	S = aR + Q
	aS = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aS != k {
		B = S
		C = aS
		goto G
	}
	T = S
h:
	D = T
i:
	if D != 0 {
		goto I
	}
	E = aK
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	bC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bC != r {
		goto K
	}
	aT = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	goto e
j:
	j = Fn9465(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5391
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5406
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 5407
	bq = Fn9498(m, 64, 32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 137438953536
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l0 == w {
		goto e
	}
	r = aJ
	goto b
c:
	i = Fn9465(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5402
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 5403
	if z != 0 {
		goto M
	}
	aI = 5405
N:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	bn = Fn9498(m, 64, 16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 68719476800
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if ax != 0 {
		goto e
	}
	r = y
	goto b
O:
	c = ay
P:
	if c == w {
		aJ = c
		goto j
	}
	N = base.B2i32(c == J)
	if c == J {
		y = c
		z = N
		goto c
	}
	if av == c {
		y = c
		z = N
		goto c
	}
	if c == aw {
		y = c
		z = N
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		c = aH
		goto P
	}
	r = 0
	goto b
r:
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	a8 = base.B2i32(l0 == w)
	if l0 == w {
		aJ = l0
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	au = base.B2i32(l0 == J)
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	ax = au | base.B2i32(l0 == av) | base.B2i32(l0 == aw)
	if ax != 0 {
		y = l0
		z = au
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay != 0 {
		goto O
	}
	r = 0
	goto b
s:
	g = Fn9465(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bO
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bb
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	x = Fn9493(m, h, az, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	be = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aA = bd * be
	if aA != 0 {
		goto Q
	}
R:
	if q == 0 {
		goto k
	}
	aB = q & 3
	if 4 <= uint32(q) {
		goto S
	}
	aD = F
T:
	L = x + h*aD
	aE = aB
U:
	m.T0[o].(func(*base.Module, int32))(m, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aF = aE - 1
	if aF != 0 {
		L = L + h
		aE = aF
		goto U
	}
k:
	aG = g
	goto t
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, x, bf, aA)
	goto R
S:
	p = x
	aC = F
V:
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h<<1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h*3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	K = aC + 4
	if q&-4 != K {
		p = p + h<<2
		aC = K
		goto V
	}
	if aB == 0 {
		goto k
	}
	aD = K
	goto T
M:
	aI = 5404
	goto N
z:
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = bs
	goto A
B:
	aM = A
	goto C
D:
	bv = Fn11774(m, k)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = bw
	goto E
F:
	D = 0
	goto i
H:
	D = 0
	goto i
I:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bB
	goto J
K:
	aT = E
	goto L
}
func Fn7204(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn10096(m)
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
	aQ = Fn11310(m, l0, j, c)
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
	Fn11878(m, ag, 8907198, ag)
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
	aC = Fn28009(m, q+16, d+16, V)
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
	aF = Fn11293(m, l0, d, c)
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
	bl = Fn7204(m, bk, ak)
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
	bb = Fn11286(m, l)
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
	Fn9486(m, h)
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
	a7 = Fn11286(m, a6)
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
func Fn7391(m *base.Module, l0 int32, l1 int32) {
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
	aF = Fn9547(m, l, aE)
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
	Fn9530(m, aG, aI, 0, aJ, aH)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
d:
	m.G0 = f + 65536
	return
h:
	Fn9538(m, 2, 8814566, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	goto d
a:
	cR = Fn12080(m, aD+16, c, f)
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
	aU = 9043818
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
	a1 = 9014346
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
	a7 = 9054046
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
	bd = 9010097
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
	bj = 9134542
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
	bp = 9137591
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
	bv = 9019421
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
	b1 = 9168136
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
	Fn9543(m, 1)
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
	Fn9529(m, ax, 2)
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
	ce = Fn28022(m, i+aB)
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
	az = Fn9547(m, h, ay)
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
	aN = 9137951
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
	bC = 9112962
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
	bI = 9137606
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
	bO = 9018060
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
	bU = 9054044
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
func Fn7462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, az, b, u, D, aA, l, aB, E, F, aC, G, aD, n, H, I int32
	var aE, J, K, v, w, L, N, aF, O, aG, aH, f, x, P, Q, aI int32
	var R, aJ, aK, o, p, q, S, T, U, V, aL, g, e, W, X, aM int32
	var h, c, Y, r, aN, Z, y, i, z, j, A, aO, aP, B, aa, ab int32
	var ac, s, t, aQ, aR, aS, aT, aU, aV, ad, aW, aX, ae, af, aY, ag int32
	var ah, aZ, a0, a1, a2, a3, ai, a4, aj, ak, al, am, an, a5, a6, a7 int32
	var a8, a9, ba, bb, d, ao, ap, bc, aq, bd, ar, as, at, au, av, aw int32
	var be, bf, bg, bh, C, bi int32
	var ax, bj, bk, ay, bl, bm int64
	_, _ = a0, a9
	k = 0
	az = m.G0
	b = az - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-4) <= 4294967292 {
		goto k
	}
	l = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB != 6 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		n = G
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, 12))
	J = 0
	K = aD
m:
	v = 1
	if u == v {
		g = v
		e = v
		goto c
	}
	w = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 4 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	f = 0
g:
	if u != 3 {
		g = f
		e = 1
		goto c
	}
	x = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P != 4 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	g = f
	e = 0
c:
	if K == 0 {
		goto p
	}
	W = e & g
	if W != 0 {
		h = 0
		goto h
	}
	X = base.B2i32(g == 0)
	if X&e != 0 {
		goto q
	}
	if X|e == 0 {
		goto r
	}
	bj = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	h = b + 24
h:
	c = J + 16
	Y = 0
	r = Fn9264(m, c, Y, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if r == 25493460 {
		goto s
	}
	if r == 0 {
		goto i
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if ad == 0 {
		goto i
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, c, 1, h, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto u
	}
	ae = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
b:
	m.G0 = b + 48
	return
w:
	g = f
	e = 0
	goto c
j:
	Fn9530(m, S, U, 0, V, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = 1
	Fn9529(m, D, 3)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		S = D
		T = k
		U = k
		V = k
		goto j
	}
a:
	return
d:
	S = 9
	T = o
	U = p
	V = q
	goto j
f:
	H = 16
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = Fn28022(m, n+H)
	a = m.M
	if I == aE {
		J = n
		K = I
		goto m
	}
	o = l
	p = 1
	q = H
	goto d
l:
	E = 1
	F = Fn9547(m, l, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if F != 0 {
		n = F
		goto f
	}
	o = l
	p = E
	q = 16
	goto d
x:
	O = 2
	aG = Fn9553(m, w, b+44, O)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		o = w
		p = O
		q = N
		goto d
	}
	f = 0
	goto g
n:
	N = 1
	if L != N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f = 1
	goto g
y:
	R = 3
	aJ = Fn9553(m, x, b+40, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto w
	}
	o = x
	p = R
	q = Q
	goto d
o:
	Q = 1
	if P != Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = f
	e = 1
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	ax = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	h = b + 24
	goto h
r:
	Fn9538(m, 2, 8608653, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
z:
	a2 = Fn12075(m, c, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto A
	}
B:
	bb = m.G0
	d = bb - 48
	m.G0 = d
	ao = Fn27799(m, c, d+44, 25711556, 25711560, 1)
	a = m.M
	ap = -1
	if ao == ap {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, _consts[46]))
	if h != 0 {
		goto D
	}
	aq = 0
E:
	bd = Fn27794(m, ao, bc, aq)
	a = m.M
	ar = bd
F:
	m.G0 = d + 48
	if ar == -1 {
		goto G
	}
	C = 0
	Fn7456(m, C, C, C)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	if W == 0 {
		goto H
	}
	ag = 0
	ah = Fn9269(m, c, 8990882, 8, ag, ag)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ah != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if Z != 0 {
		goto J
	}
	ac = c
K:
	s = ac
	t = 0
e:
	aQ = Fn27873(m, t)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aS = Fn27873(m, aR)
	a = m.M
	if aQ-aS == 0 {
		goto t
	}
	aT = Fn8912(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	y = 9215625
	i = c
	z = 6
	j = Z
L:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		s = i
		t = j
		goto e
	}
	if z == 0 {
		s = i
		t = j
		goto e
	}
	if j != A {
		goto M
	}
N:
	B = 1
	aa = i + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab != 0 {
		y = y + B
		i = aa
		z = z - B
		j = ab
		goto L
	}
	ac = aa
	goto K
M:
	aO = Fn27873(m, j)
	a = m.M
	aP = Fn27873(m, A)
	a = m.M
	if aO != aP {
		s = i
		t = j
		goto e
	}
	goto N
u:
	ae = 3
	goto v
H:
	af = 0
	Fn8929(m, af, 2, 8701754, af)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	a0 = Fn9235(m, ah, 3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	ai = Fn27962(m, c, 8425811)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ai == 0 {
		goto O
	}
	a9 = Fn27952(m, ai)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto B
O:
	aj = *(*int32)(unsafe.Add(a, _consts[48]))
	ak = *(*int32)(unsafe.Add(a, _consts[49]))
	if ak == 0 {
		goto P
	}
	am = ak
Q:
	if uint32(aj) <= 76 {
		goto R
	}
	an = 0
S:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[50]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	a7 = Fn27883(m, a5+24459168, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8929(m, 0, 2, 8567609, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	al = 25711880
	*(*int32)(unsafe.Add(a, _consts[49])) = al
	am = al
	goto Q
R:
	an = aj
	goto S
C:
	*(*int32)(unsafe.Add(a, _consts[48])) = 44
	ar = ap
	goto F
D:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	aq = d + 8
	goto E
G:
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	if at == 0 {
		goto T
	}
	av = at
U:
	if uint32(as) <= 76 {
		goto V
	}
	aw = 0
W:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[50]))))
	bf = *(*int32)(unsafe.Add(a, uint32(av)+20))
	bg = Fn27883(m, be+24459168, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	Fn8929(m, 0, 2, 8576375, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
T:
	au = 25711880
	*(*int32)(unsafe.Add(a, _consts[49])) = au
	av = au
	goto U
V:
	aw = as
	goto W
}
func Fn7748(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn28008(m, o, e, N)
	a = m.M
	if O != 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	j = Fn11258(m, l1, 8439335, 4)
	a = m.M
	if j == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if S == 4 {
		goto m
	}
	U = Fn11642(m, j, 0)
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
	Fn11882(m, 8962804, b+32)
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
	Fn11882(m, 8602030, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = e
		goto b
	}
a:
	return 0
d:
	g = Fn9466(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	ab = Fn4941(m, s, 17, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto o
	}
	c = Fn9466(m)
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
	d = Fn7285(m, s, t)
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
	Fn9443(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	Fn11882(m, 8448504, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 12
	Q = Fn9116(m, b+38, 10, 9273894, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = Q
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = Fn9116(m, b+38, 10, 9273894, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn11258(m, l1, 8473252, 4)
	a = m.M
	if Y == 0 {
		n = q
		goto d
	}
	r = 0
	Fn8929(m, r, 2, 8903292, r)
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
	Fn11882(m, 8473211, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9443(m, g)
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
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	Fn9443(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(u+F))) = uint8(E)
	i = Fn11787(m, b+38, n, u, F)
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
	Fn9443(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	h = Fn7367(m, o, i+16)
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
	Fn9443(m, i)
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
	Fn9443(m, h)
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
	Fn28045(m, d)
	a = m.M
	goto c
u:
	Fn28045(m, d)
	a = m.M
	goto g
v:
	f = h
	goto b
w:
	Fn28045(m, h)
	a = m.M
	f = e
	goto b
}
func Fn7921(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn9547(m, t, G)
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
	Fn9530(m, u, w, 0, x, v)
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
	d = Fn9490(m, h&-8+24)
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
	aP = Fn7922(m, D, aO, s, r, ac)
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
	Fn9443(m, i)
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
	at = Fn11745(m, b+8, A, 0)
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
	Fn9443(m, c)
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
	Fn9529(m, F, 2)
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
	K = Fn9547(m, l, J)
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
	an = Fn11655(m, e)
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
	ay = Fn11745(m, b+8, o, 0)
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
	aC = Fn11745(m, b+8, p, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = aE
	goto A
B:
	Fn28045(m, c)
	a = m.M
	goto d
m:
	base.MemoryCopy(m, D, k+16, h)
	goto n
}
func Fn7933(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn9547(m, F, ag)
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
	aj = Fn9547(m, H, ai)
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
	bd = Fn9553(m, I, c+12, ak)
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
	Fn9530(m, a2, a1, 0, a0, aZ)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
j:
	Fn9529(m, 2, 4)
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
	bg = Fn9553(m, J, c+8, am)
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
	Fn9543(m, 2)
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
	Fn9538(m, 3, 9237430, 0)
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
	Fn9538(m, 4, 9237430, 0)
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
	aq = Fn28008(m, s, ap, j)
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
	aw = Fn28008(m, av, ap, j+s-av)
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
	u = Fn28008(m, O, bl, N+ay-O)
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
func Fn7939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, al, d, z, A, am, n, an, ao, B, C, ap, c, D, o, aq int32
	var E, F, ar, as, G, H, I, J, K, L, N, at, au, p, av, q int32
	var r, aw, ax, ay, az, aA, O, aB, b, aC, P, aD, aE, aF, s, aG int32
	var t, Q, u, v, aH, e, j, R, k, S, aI, g, aJ, T, aK, aL int32
	var U, aM, V, W, X, Y, Z, aa, ab, ac, ad, aN, ae, w, x, h int32
	var af, f, i, aO, ag, aP, aQ, ah, aR, ai, aj, ak, l, aS, aT int32
	y = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto g
	}
	n = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		goto h
	}
	B = 1
	C = Fn9547(m, n, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto c
	}
	J = n
	K = 9
	L = B
	N = 4
i:
	Fn9530(m, K, L, 0, N, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) <= uint32(q) {
		goto j
	}
	O = 1
	aB = base.I32_div_u_s(r-O, q)
	b = Fn11265(m, aB+O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	P = 1
	aD = Fn11269(m, b, P, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	s = c + 16
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = aG + t<<4
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(u) {
		goto m
	}
	aH = base.I32_div_u_s(v, u)
	e = u
	j = Q
	R = t
	k = s
	S = aH
n:
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	if aI != 0 {
		goto b
	}
	if 2 <= uint32(e) {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[52])))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if aM&64 != 0 {
		goto p
	}
	V = 262
q:
	W = U
	X = V
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	Y = 1
	Z = R + Y
	aa = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = k + ab
	ad = S - Y
	if ad != 0 {
		e = ab
		j = aa
		R = Z
		k = ac
		S = ad
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = aN
	w = aa
	x = Z
	h = ac
s:
	af = ae + s
	if af != h {
		goto t
	}
	l = x
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT + (l - aS)
	goto b
e:
	if 0 < p {
		q = p
		goto d
	}
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = au
	goto e
f:
	J = G
	K = H
	L = I
	N = 0
	goto i
g:
	Fn9529(m, 1, 2)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		G = y
		H = z
		I = y
		goto f
	}
a:
	return
c:
	D = 1
	if A == D {
		q = D
		goto d
	}
	o = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto w
	}
	F = 2
	ar = Fn9553(m, o, d+12, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto v
	}
	G = o
	H = 9
	I = F
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ao
	goto c
w:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	p = E
	goto e
j:
	if r == 0 {
		goto x
	}
	aw = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 == 0 {
		goto y
	}
z:
	Fn9596(m, l1, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	Fn9443(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	ae = v
	w = Q
	x = t
	h = s
	goto s
o:
	g = Fn9493(m, e, 1, 24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	T = g + 16
	if e != 0 {
		goto A
	}
B:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e+T))) = uint8(aK)
	W = g
	X = 262
	goto r
A:
	base.MemoryCopy(m, T, k, e)
	goto B
p:
	V = 6
	goto q
t:
	f = af - h
	if 2 <= uint32(f) {
		goto C
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ah = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[52])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if aR&64 != 0 {
		goto D
	}
	ai = 262
E:
	aj = ah
	ak = ai
F:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	l = x + 1
	goto u
C:
	i = Fn9493(m, f, 1, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ag = i + 16
	if f != 0 {
		goto G
	}
H:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ag))) = uint8(aP)
	aj = i
	ak = 262
	goto F
G:
	base.MemoryCopy(m, ag, h, f)
	goto H
D:
	ai = 6
	goto E
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, S, b, T, U, V, t, k, g, u, v, W, w, X, x, y int32
	var Y, l, z, Z, A, B, aa, ab, ac, n, C, D, ad, c, ae, E int32
	var F, af, ag, ah, e, G, o, H, ai, aj, I, p, J, ak, K, al int32
	var am, an, ao, d, ap, L, q, aq, N, ar, O, as, P, at, h, i int32
	var au, av, aw, ax, ay, r, az, aA, aB, aC, aD, aE, aF, s, aG, aH int32
	var aI, aJ, aK, Q, aL, R, aM, aN int32
	var j int64
	_, _, _, _, _ = ap, aq, ar, as, at
	f = 0
	S = m.G0
	b = S - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 4148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4144
	U = Fn9565(m, T, 8720035, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t != 8 {
		l = f
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = k - 16
	u = k - 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto i
	}
j:
	x = k - 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		l = g
		goto d
	}
	Fn12893(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	l = g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if z == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if A != 0 {
		goto l
	}
	n = z
m:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if D == C {
		goto c
	}
	if n < 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	c = m.T0[ad].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	F = Fn12200(m, D, n, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 0 {
		e = c
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	e = 0
n:
	if e != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	R = 0
	Fn8929(m, R, 2, 8999073, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4160
	return
a:
	return
g:
	Fn12661(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto h
i:
	Fn12818(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto j
k:
	Fn9543(m, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 8763125, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
l:
	B = Fn12247(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	Fn12251(m, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	n = ac
	goto m
o:
	G = b + 32
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if G == 0 {
		goto s
	}
	ai = Fn28022(m, o)
	a = m.M
	if 4096 < uint32(ai+1) {
		goto t
	}
	aj = Fn28016(m, G, o)
	a = m.M
	I = aj
u:
	p = I
e:
	if p != 0 {
		goto v
	}
	d = C
w:
	ap = 25697564
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	q = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = q
	aq = 25697552
	N = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q
	ar = 25697568
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = q
	as = 25697572
	P = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	at = 25697560
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 1
	i = Fn12810(m, e, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ax = Fn12839(m, i, d, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	if t != 8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	s = l
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	if d != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	*(*int32)(unsafe.Add(a, _consts[62])) = N
	*(*int32)(unsafe.Add(a, _consts[63])) = O
	*(*int32)(unsafe.Add(a, _consts[64])) = P
	*(*int32)(unsafe.Add(a, _consts[65])) = h
	if h == 0 {
		goto B
	}
C:
	goto b
s:
	H = Fn28018(m, o)
	a = m.M
	if H != 0 {
		I = H
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	p = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[48])) = 68
	p = 0
	goto e
v:
	J = b + 32
	ak = Fn28022(m, J)
	a = m.M
	K = ak + J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	if al != 47 {
		goto D
	}
E:
	an = Fn12583(m, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto w
D:
	am = 47
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(am)
	goto E
f:
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	*(*int32)(unsafe.Add(a, _consts[62])) = N
	*(*int32)(unsafe.Add(a, _consts[63])) = O
	*(*int32)(unsafe.Add(a, _consts[64])) = P
	*(*int32)(unsafe.Add(a, _consts[65])) = h
	if h == 0 {
		goto F
	}
G:
	if d != 0 {
		goto H
	}
I:
	Fn12661(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
x:
	r = 0
	az = Fn9575(m, l1, l2, r, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l1)))
		s = aF - 16
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn12661(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn12818(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
z:
	aG = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aG].(func(*base.Module, int32))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	goto C
F:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto I
q:
	Q = 0
	Fn11878(m, Q, 8999073, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, s, d, t, N, u, v, c, i, j, e, w, x, O, y, z int32
	var A, P, k, B, Q, f, l, R, S, n, T, C, U, V, W, g int32
	var D, X, E, h, Y, F, Z, G, aa, H, ab, ac, b, I, ad, ae int32
	var af, J, ag, o, K, p, ah, q, ai, aj, r, ak, al, am, an int32
	var ao float64
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = L + l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s
	d = l1 + 368
	if l3 == 1 {
		goto h
	}
	u = l2 & 31
	v = 5
	c = int32(uint32(l2) >> (uint(v) % 32))
	i = l2 + l3
	j = i - 1
	e = int32(uint32(j) >> (uint(v) % 32))
	if c != e {
		goto i
	}
	B = d + c<<2
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	f = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Q & (f<<(uint(u)%32)&int32(uint32(f)>>(uint(j^f)%32)) ^ f)
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2)+432)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == R {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l1 == S {
		goto b
	}
	if s != 511 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l1 == T {
		goto l
	}
	Fn9440(m, 8904480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = d + int32(uint32(l2)>>3)&536870908
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = N & base.I32_rotl(int32(-2), l2)
	l = l2 + 1
	goto d
i:
	w = c << 2
	x = d + w
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = O & int32(int64(y<<(uint(u)%32))^int64(y))
	if c+1 == e {
		goto e
	}
	z = (e + (c ^ -1)) << 2
	if z == 0 {
		goto e
	}
	base.MemoryFill(m, l1+w+372, int32(0), z)
e:
	A = d + e<<2
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	k = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = P & (int32(uint32(k)>>(uint(j^k)%32)) ^ k)
	l = i
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	goto k
m:
	Fn9440(m, 8904480)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9440(m, 8904480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	goto b
o:
	Fn28045(m, b)
	a = m.M
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto p
	}
	Fn28045(m, l1)
	a = m.M
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ae) < uint32(ad) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = af ^ (b + 12)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = J ^ ag
	K = 8
	p = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(K)%32)) ^ base.I32_rotr(o, K)
	if p&2097151 != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J ^ (l1 + 12)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, q, b, 2097152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
q:
	Fn9440(m, 8904480)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if U != l1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	g = W - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(D+g), base.F64_add(ao, float64(0.1))) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = D + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Y ^ (l1 + 12) ^ (int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(h, F))
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = E + 1
	goto c
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aa - 2097152
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = g
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Z - 2097152
	G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if G == 0 {
		goto t
	}
	b = G
	I = l0 + 176
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if g != X {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if E < 4 {
		goto w
	}
	goto s
v:
	b = H
	I = l0 + 176
	goto g
a:
	return
p:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, r, l1, 2097152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn10039(m, ac, e, l1, b+32, l2, l3, l4, aj)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aT == 0 {
		goto n
	}
	Fn11805(m, b+32)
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
		r = 9037797
		goto f
	}
	if j&2 != 0 {
		r = 9034091
		goto f
	}
	if j&268435456 != 0 {
		goto o
	}
	z = 9034305
p:
	r = z
f:
	Fn11878(m, 0, r, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	z = 9035909
	goto p
a:
	return 0
j:
	ao = Fn9570(m, l1)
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
	B = Fn11606(m, l1)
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
	as = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn11878(m, 0, 9033744, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ | 256
	Fn11805(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = -1
	goto b
z:
	Fn11805(m, l0)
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
	Fn11805(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = -1
	goto b
}
func Fn9685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, r, d, J, K, y, j, L, z, N, O, A, e, ah, P, s int32
	var ai, t, k, Q, aj, ak, f, R, S, B, l, T, C, U, V, D int32
	var g, al, W, u, am, v, n, o, X, E, Y, Z, F, b, an, c int32
	var ao, h, aa, ab, G, p, ac, H, ad, ae, I, i, ap, af, w, aq int32
	var q, x int32
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ag == 3 {
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if Q != 4 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < 4 {
		goto i
	}
	if 1 < uint32(base.I32_popcnt(f)) {
		goto j
	}
	R = f<<2 + 12
	S = f << 3
	B = S + 16
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(B) <= uint32(T-C) {
		goto k
	}
	U = S + 32
	V = T - l
	if uint32(V) < uint32(U) {
		goto l
	}
	D = V
m:
	g = Fn9490(m, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D + g
	W = g + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = W + B
	u = W
n:
	if R != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = am
	n = u
b:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(n+v<<2)+12)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 24 <= uint32(X-E) {
		goto q
	}
	Y = 40
	Z = X - o
	if uint32(Z) <= uint32(Y) {
		goto r
	}
	F = Z
s:
	b = Fn9490(m, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	return c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(d) < 4 {
		goto u
	}
	if 1 < uint32(base.I32_popcnt(d)) {
		goto v
	}
	J = d<<2 + 12
	K = d << 3
	y = K + 16
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(y) <= uint32(L-z) {
		goto w
	}
	N = K + 32
	O = L - j
	if uint32(O) < uint32(N) {
		goto x
	}
	A = O
y:
	e = Fn9490(m, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A + e
	P = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = P + y
	s = P
z:
	if J != 0 {
		goto A
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = ai
	k = s
c:
	*(*int32)(unsafe.Add(a, uint32(k+t<<2)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	return l0
u:
	t = d
	k = r
	goto c
v:
	t = d
	k = r
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = z + y
	s = z
	goto z
x:
	A = N
	goto y
a:
	return 0
A:
	base.MemoryCopy(m, s, r, J)
	goto B
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < 4 {
		q = l0
		x = h
		goto e
	}
	if 1 < uint32(base.I32_popcnt(h)) {
		q = l0
		x = h
		goto e
	}
	aa = h<<2 + 12
	ab = h << 3
	G = ab + 16
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(G) <= uint32(ac-H) {
		goto C
	}
	ad = ab + 32
	ae = ac - p
	if uint32(ae) < uint32(ad) {
		goto D
	}
	I = ae
E:
	i = Fn9490(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[67])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I + i
	af = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = af + G
	w = af
F:
	if aa != 0 {
		goto G
	}
H:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	q = w
	x = aq
e:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x + 1
	*(*int32)(unsafe.Add(a, uint32(q+x<<2)+12)) = l1
	return q
g:
	if Q != 549 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if ak != 4 {
		goto d
	}
	goto h
i:
	v = f
	n = l0
	goto b
j:
	v = f
	n = l0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = C + B
	u = C
	goto n
l:
	D = U
	goto m
o:
	base.MemoryCopy(m, u, l0, R)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 24
	c = E
	goto t
r:
	F = Y
	goto s
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = H + G
	w = H
	goto F
D:
	I = ad
	goto E
G:
	base.MemoryCopy(m, w, l0, aa)
	goto H
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, T, c, U, s, V, W, A, b, h, X, B, Y, Z, aa, ab int32
	var ac, i, C, j, ad, ae, f, k, g, l, D, E, af, n, F, G int32
	var ag, ah, ai, aj, ak, H, I, al, am, an, J, t, ao, ap, aq, u int32
	var v, K, ar, o, p, q, as, at, au, w, x, y, L, z, N, av int32
	var O, aw, ax, ay, az, aA, e, P, aB, Q, R, aC, aD, aE, S, aF int32
	var aG, aH, aI int32
	var r, aJ, aK int64
	_, _, _, _, _ = Z, ao, aA, aC, aG
	d = 0
	T = m.G0
	c = T - 176
	m.G0 = c
	if l4 != 0 {
		goto f
	}
	i = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == 0 {
		goto h
	}
	j = Fn9490(m, C<<4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ae == 0 {
		goto i
	}
	f = l2
	k = d
	g = d
	l = j
	D = d
j:
	E = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	af = *(*int32)(unsafe.Add(a, uint32(f+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	n = *(*int32)(unsafe.Add(a, uint32(f+40)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if E&65280 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F&15 != 8 {
		goto k
	}
	G = 0
l:
	if G == 0 {
		goto m
	}
	Fn11809(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai == 11 {
		goto n
	}
o:
	H = f + 32
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aq
	u = k + 1
	v = g
q:
	K = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(K) < uint32(ar) {
		f = f + 24
		k = u
		g = v
		l = l + 16
		D = K
		goto j
	}
	o = u
	p = v
	q = j
d:
	as = Fn9575(m, l0, l1, o, q, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = o
	x = p
	y = q
	L = as
r:
	if w != 0 {
		goto s
	}
t:
	Fn9443(m, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if x != 0 {
		goto u
	}
v:
	if l4 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, _consts[7])) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if az&4 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = i
b:
	m.G0 = c + 176
	return L
f:
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(U-s) <= 239 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = s + 240
	A = d
	b = s
y:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = r
	X = 60
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(X)
	B = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = 25638376
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	base.MemoryFill(m, B, h, int32(156))
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	i = b
	goto g
x:
	V = Fn10060(m, 240)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		A = 262144
		b = V
		goto y
	}
a:
	return 0
z:
	Fn11805(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = k
	x = g
	y = j
	L = -1
	goto r
h:
	o = d
	p = d
	q = d
	goto d
i:
	o = d
	p = d
	q = j
	goto d
k:
	G = F & 128
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	goto c
n:
	aj = Fn10035(m, c, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto z
	}
	goto o
p:
	if g == 0 {
		goto A
	}
	J = I
	t = g
B:
	ao = Fn11292(m, t, J, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = k
	v = t
	goto q
A:
	al = Fn11261(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	J = an
	t = al
	goto B
s:
	z = y
	N = w
C:
	Fn11805(m, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = N - 1
	if O != 0 {
		z = z + 16
		N = O
		goto C
	}
	goto t
u:
	Fn11322(m, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto v
w:
	aA = 25638368
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[71])) = P
	aK = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, _consts[69])) = aK
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = aB - e
	if Q == 16384 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, _consts[72]))
	if 31 < uint32(S) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[73]))
	if Q != aF {
		goto e
	}
	aG = 25639492
	aH = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, _consts[72])) = S + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	goto b
D:
	R = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(R) <= 31 {
		goto E
	}
	Fn9443(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
E:
	aC = 25639500
	aD = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[75])) = R + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	goto b
e:
	Fn9443(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, j, u, v, S, g, h, w, x, y, z, b, k, A, T, U int32
	var l, V, B, W, C, X, Y, Z, aa, d, ab, ac, ad, ae, n, af int32
	var D, ag, E, ah, ai, aj, F, ak, G, al, am, an, ao, o, ap, H int32
	var aq, I, ar, as, at, au, e, av, aw, ax, ay, az, J, aA, aB, c int32
	var f, aC, K, aD, aE, aF, aG, p, aH, i, aI, aJ, aK, q, aL, aM int32
	var r, L, aN, aO, s, aP, N, aQ, O, aR, aS, aT, aU, aV, t, aW int32
	var P, aX, Q, aY, aZ, a0 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u == 12 {
		goto l
	}
	g = j
	h = u
m:
	w = h & 255
	if w == 7 {
		goto n
	}
	if w == 10 {
		goto o
	}
	b = g
	k = h
p:
	A = k & 255
	if A != 8 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, d, 0, l0+ac, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if af == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn11600(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aW == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	return a0 + 56
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	g = v
	h = S
	goto m
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aP == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = 1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aC) < 2 {
		goto r
	}
	K = Fn11286(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aE&64 != 0 {
		p = K
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF - 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aG
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = Fn11308(m, p, l0+aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aM
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	goto b
n:
	c = g
	goto d
o:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		c = y
		goto d
	}
	b = y
	k = z
	goto p
t:
	if uint32(k&255) <= 2 {
		goto u
	}
	Fn10294(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
q:
	if A != 6 {
		goto t
	}
	Fn10303(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
a:
	return 0
u:
	if h&255 != 10 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if al == 0 {
		goto e
	}
	am = Fn10102(m, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ap == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto b
e:
	e = Fn11261(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aw != 2 {
		c = b
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	J = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		c = b
		goto d
	}
	Fn11322(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	p = f
	goto i
s:
	Fn10094(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, L, k, n, x, y, z, b, o, N, O, P, g, Q, R int32
	var S, T, U, A, V, B, W, X, Y, Z, aa, h, ab, ac, ad, ae int32
	var af, C, ag, ah, c, i, ai, D, aj, ak, al, am, q, an, d, ao int32
	var p, ap, aq, r, ar, as, at, au, av, E, aw, s, ax, e, t, ay int32
	var F, az, l, aA, u, aB, aC, v, G, aD, j, aE, H, aF, aG, aH int32
	var aI, aJ, aK, w, aL, I, aM, J, aN, aO, aP int32
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto k
	}
	if n == 10 {
		goto l
	}
	b = k
	o = n
m:
	if o != 8 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, l0+R, S, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	A = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aL == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aM - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aP + 56
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ai) < 2 {
		goto o
	}
	D = Fn11286(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&64 != 0 {
		q = D
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
g:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, q, l0+an, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == 0 {
		e = d
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq == 10 {
		goto p
	}
	s = d
q:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	e = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if F&65280 == 0 {
		l = e
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	l = e
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + aC
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if G&65280 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aG&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
k:
	c = k
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		c = y
		goto c
	}
	b = y
	o = z
	goto m
s:
	if uint32(o) <= 2 {
		goto t
	}
	Fn10294(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
n:
	if o != 6 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+N, O, l1, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
t:
	if n != 10 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if W == 0 {
		goto e
	}
	X = Fn10102(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ac != 2 {
		c = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
o:
	q = i
	goto g
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ar != 0 {
		goto u
	}
	E = r + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aw == 0 {
		e = E
		goto h
	}
	s = E
	goto q
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = Fn10107(m, d, p, 1, int32(uint32(at)>>31), f+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto i
r:
	Fn11804(m, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10835(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = Fn10051(m, t, 388)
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
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	br = Fn10064(m, K, c, int32(uint32(bq)>>31), 0)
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
	Fn10078(m, bx, c)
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
	Fn9486(m, h)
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
	bv = Fn10076(m, F, bu)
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
	ag = Fn10051(m, p, 388)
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
	aV = Fn10076(m, aS, aU)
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
	aY = *(*int32)(unsafe.Add(a, _consts[77]))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ad-1)>>2)) < uint32(aY) {
		goto V
	}
W:
	af = Fn10043(m, p, 0, 128)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[39]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ao-1)>>2)) < uint32(a6) {
		goto Z
	}
aa:
	aq = Fn10043(m, t, 0, 128)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bd = Fn9632(m, c, k, k, k, k, k)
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
func Fn10847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, X, B, o, i, t, p, Y, C, k, Z, g, b, aa, D, E int32
	var f, ab, u, ac, ad, F, ae, l, c, af, G, ag, H, ah, ai, aj int32
	var ak, d, al, am, an, ao, I, ap, v, aq, ar, J, as, at, au, K int32
	var av, aw, ax, L, ay, az, aA, w, aB, q, aC, aD, N, aE, aF, O int32
	var x, aG, aH, P, aI, Q, aJ, R, aK, r, y, aL, j, S, z, aM int32
	var T, aN, U, V, W, A, aO, h, n, aP, e int32
	s = 0
	X = m.G0
	B = 16
	o = X - B
	m.G0 = o
	i = l0 + B
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == s {
		k = s
		goto c
	}
	p = t
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p+(i-1)))))
	if 58 != Y {
		goto k
	}
	k = i + p - 1
c:
	if uint32(k) <= uint32(i) {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if Z != 58 {
		goto d
	}
	g = k + (i ^ -1)
	b = Fn9490(m, g&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	D = b + 16
	if g != 0 {
		goto l
	}
m:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(E)
	f = Fn10055(m, b, E, 512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	l = t - g - 2
	c = Fn9490(m, l&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	if l != 0 {
		goto o
	}
p:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(ag)
	H = *(*int32)(unsafe.Add(a, uint32(f)+260))
	if H != 0 {
		goto q
	}
	aj = Fn11584(m, f, c, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = aj
r:
	if d == 0 {
		goto s
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	K = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&16 == 0 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 2 {
		j = d
		S = O
		z = f
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x&1 != 0 {
		goto v
	}
	P = x
w:
	if P != 0 {
		r = d
		y = f
		goto g
	}
	Fn10117(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = d
	y = f
g:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = r
	S = aL
	z = y
u:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+44))
	T = l1 + aM + 3
	if S&255 != 1 {
		goto x
	}
	W = T
y:
	A = W << 4
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(aO-h) < uint32(A) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = h + A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 33554432
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	e = h
b:
	m.G0 = o + 16
	return e
d:
	Q = Fn10115(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if Q != 0 {
		r = Q
		y = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	R = 0
	Fn11878(m, R, 9257895, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = R
	goto b
k:
	C = p - 1
	if C != 0 {
		p = C
		goto j
	}
	k = s
	goto c
a:
	return 0
l:
	base.MemoryCopy(m, D, i, g)
	goto m
n:
	u = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac&64 != 0 {
		e = u
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	F = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		e = u
		goto b
	}
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = u
	goto b
o:
	base.MemoryCopy(m, G, g+i+2, l)
	goto p
q:
	ah = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto r
s:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if al == 0 {
		goto A
	}
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	v = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		e = v
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = v
		goto b
	}
	Fn9443(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = v
	goto b
A:
	Fn10091(m, f, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
t:
	Fn10092(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aB&4 == w {
		e = w
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aC&64 != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto i
	}
	Fn9443(m, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	Fn11577(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = w
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, _consts[39]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+x)))
	P = aH
	goto w
x:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+60))
	U = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(U) < uint32(l1) {
		goto C
	}
	V = l1
D:
	W = aN + T - V
	goto y
C:
	V = U
	goto D
z:
	n = Fn10060(m, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 33816576
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	e = n
	goto b
}
func Fn10963(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11878(m, I, 8548551, I)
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
	Fn10105(m, o, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		q = 25638056
		goto i
	}
a:
	return 0
j:
	r = 0
	Fn11878(m, r, 8587496, r)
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
	Fn11232(m, e, b)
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
	W = *(*int32)(unsafe.Add(a, _consts[78]))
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
	D = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn11215(m, d)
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
	Fn11878(m, v, 8780872, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11805(m, c)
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
	ai = Fn11234(m, b)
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
	Fn11878(m, A, 8641920, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11805(m, c)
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
	Fn11878(m, 0, 8586934, h)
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
	Fn11600(m, d)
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
func Fn10993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, d, W, c, X, Y, Z, aa, ab, v, ac, ad, w, x, ae, af int32
	var ag, e, ah, y, ai, z, A, aj, ak, h, p, B, al, C, q, D int32
	var i, j, am, E, an, ao, F, r, G, s, k, b, ap, H, I, J int32
	var aq, ar, as, K, L, N, O, P, at, au, av, aw, t, ax, ay, az int32
	var aA, u, Q, aB, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, R, g, n, aX, aY, o int32
	var S, T, U, aZ, a0, a1, a2, a3, a4, a5, a6, f int32
	V = m.G0
	d = V - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10051(m, 0, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == ac {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ah&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	z = *(*int32)(unsafe.Add(a, uint32(ai+y)))
	if z != 0 {
		goto o
	}
p:
	aj = Fn9568(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(B|al)<<2)))
	if C == -1 {
		goto q
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == e {
		s = q
		goto h
	}
	i = q
	j = D
r:
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if am != B {
		goto d
	}
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != an {
		goto d
	}
	ao = Fn28009(m, j+16, e+16, E)
	a = m.M
	if ao == 0 {
		s = i
		goto h
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto s
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != e {
		i = r
		j = G
		goto r
	}
	s = r
h:
	k = s
i:
	if k == 0 {
		goto t
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&I != 0 {
		goto u
	}
	if J&4 != 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = Fn11575(m, ar, H)
	a = m.M
	K = as
w:
	L = K
x:
	if L == 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t&2 != 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = u & 2048
	if Q == 0 {
		l = t
		goto j
	}
	if u&16 != 0 {
		l = t
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 2 {
		goto A
	}
B:
	Fn10085(m, b, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 2 {
		goto C
	}
D:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aH != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = aI
j:
	if l&268435456 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if aJ == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK != 2 {
		goto c
	}
	aL = Fn9570(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aO
b:
	m.G0 = d + 48
	return f
a:
	return 0
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Z
	goto b
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	Fn11878(m, 0, 9032113, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a6
	goto b
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a2
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aY
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if S&65280 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T&15 != 8 {
		goto F
	}
	U = 0
G:
	if U == 0 {
		goto H
	}
	Fn11809(m, o)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
k:
	f = l1 + 28
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = ad
	goto e
n:
	Fn10070(m, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ag
	goto b
f:
	h = c + 132
	goto g
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		h = A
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
	K = I
	goto w
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = base.B2i32(aq == H)
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N&4 != 0 {
		goto I
	}
	O = 8907126
J:
	if N&1 != 0 {
		goto K
	}
	P = O
L:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	Fn11878(m, 0, 9031979, d+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aw
	goto b
I:
	O = 8789122
	goto J
K:
	P = 8970458
	goto L
z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	Fn11878(m, 0, 8401122, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aA
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u | 16
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG & -17
	goto D
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aP != 11 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn9569(m, b, e, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
		aU = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = aU
		goto b
	}
M:
	if Q != 0 {
		g = b
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = aV + aW
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	g = b
	goto e
F:
	U = T & 128
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
	goto k
}
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[79]))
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
	ao = Fn10051(m, r, 388)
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
	av = *(*int32)(unsafe.Add(a, _consts[7]))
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
	br = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bt = Fn10064(m, J, c, Q, 1)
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
	i = Fn9856(m, g+8)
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
		aK = 8710982
	}
ab:
	b = aK
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn9542(m, U, V, 8682086, g)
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
	Fn9443(m, i)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	goto a
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bx = Fn10076(m, E, bw)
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
	ad = Fn10051(m, n, 388)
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
	aY = Fn10076(m, aV, aX)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[77]))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(a1) {
		goto ak
	}
al:
	ac = Fn10043(m, n, 0, 128)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(al-1)>>2)) < uint32(a9) {
		goto ao
	}
ap:
	an = Fn10043(m, r, 0, 128)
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
	ba = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bg = Fn9632(m, c, v, 2, v, v, v)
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
	aK = 8705109
	goto ab
N:
	b = 8780740
	goto b
M:
	b = 8800673
	goto b
U:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b = 8493992
	goto b
Y:
	b = 8896023
	goto b
X:
	b = 8891287
	goto b
R:
	b = 8414685
	goto b
W:
	b = 8839066
	goto b
V:
	b = 8839331
	goto b
T:
	b = 8869551
	goto b
Q:
	b = 8758555
	goto b
P:
	b = 8494133
	goto b
O:
	b = 8459864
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
	Fn28045(m, i)
	a = m.M
	goto a
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, Q, R, S, T, e, U, V, W, X, Y, b, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, o, ai, aj, ak, c, al, am, an, ao int32
	var p, q, r, i, s, ap, t, aq, u, v, j, ar, as, w, at, au int32
	var av, x, y, z, f, aw, A, ax, ay, az, B, C, aA, aB, aC, aD int32
	var D, E, F, G, H, k, I, J, K, L, N, aE, aF, aG, aH, O int32
	var P, g int32
	var d int64
	_, _, _, _ = S, V, X, au
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto g
	}
	if l&8 != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(aq|l1)<<2)))
	if u != -1 {
		goto i
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) < uint32(ap) {
		goto b
	}
	au = Fn11295(m, l0, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = x * 24
	f = y + z
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = (aw | l1) << 2
	ax = *(*int32)(unsafe.Add(a, uint32(y+A)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+A))) = z
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if az <= l1 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	O = aB
	P = aC
	g = f
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	return g
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = l1 << 4
	F = D + E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) < uint32(l1) {
		goto n
	}
d:
	L = 1
	N = l1 + L
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aE + L
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	O = aF
	P = aG
	g = F
	goto m
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(U) <= uint32(int32(uint32(e)>>1)) {
		goto e
	}
	V = Fn11267(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l1<<4)+8)))
	if R != 0 {
		goto p
	}
	S = Fn11274(m, l0, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	return 0
a:
	return 0
e:
	if uint32(e) <= uint32(n) {
		goto q
	}
r:
	X = Fn11274(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto r
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ai&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	an = Fn9490(m, b<<5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = an
v:
	q = 0
	r = q - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	s = p + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	if i == q {
		goto b
	}
	base.MemoryFill(m, s+r<<2, int32(255), i)
	goto b
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	ae = Fn9490(m, b<<4|8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
f:
	ag = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = h - ah<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(o-8))) = -1
	goto c
w:
	aa = Fn9441(m, b<<4|8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = aa
	goto f
x:
	ac = Fn9474(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
	goto f
t:
	aj = Fn9441(m, b<<5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = aj
	goto v
u:
	c = Fn9477(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	am = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
i:
	v = u
y:
	j = v + t
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ar != l1 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if as == 0 {
		return 0
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w != -1 {
		v = w
		goto y
	}
	goto j
k:
	B = l1 + 1
	if B < l1 {
		goto A
	}
	C = B
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	goto l
A:
	C = 2147483647
	goto B
n:
	H = G << 4
	k = D + H + 8
	I = E - H
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	J = 16
	K = I - J
	if K != 0 {
		k = k + J
		I = K
		goto C
	}
	goto d
	goto d
}
func Fn11704(m *base.Module, l0 int32) {
	a := m.M
	var E, c, b, h, i, j, f, k, F, G, H, I, g, J, K, L int32
	var l, N, n, O, P, o, Q, p, R, q, S, T, U, e, V, W int32
	var X, Y, r, Z, s, aa, ab, ac, t, ad, ae, af, ag, ah, ai, aj int32
	var u, v, ak, al, am, an, ao, ap, w, aq, x, y, ar, as, at, au int32
	var av, z, A, aw, B, C, ax, ay, az, D, d, aA int32
	var aB, aC float64
	var aD, aE, aF int64
	E = m.G0
	c = E - 32
	m.G0 = c
	b = l0
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 8 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if ak != 0 {
		goto i
	}
	x = u
	y = v
j:
	ar = *(*int32)(unsafe.Add(a, uint32(y)+72))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, x, c+8, 19)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto e
	}
	Fn11805(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	goto d
a:
	m.G0 = c + 32
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 10 {
		goto n
	}
	B = b
	C = z
o:
	switch C&255 - 2 {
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
		D = 8710982
	}
E:
	d = D
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11880(m, 8563695, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
e:
	goto m
h:
	switch h - 2 {
	case 0, 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5, 7:
		goto e
	case 6:
		goto l
	case 8:
		goto J
	default:
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11872(m, 2, 9067053, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn11805(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
J:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aj + 8
	goto d
F:
	aE = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11872(m, 2, 9066965, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn11805(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto a
I:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto K
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I <= 57 {
		goto L
	}
	e = f
M:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 == 0 {
		goto N
	}
O:
	Fn11872(m, 8192, 8913332, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y != 0 {
		goto P
	}
	Fn11805(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto Q
	}
	t = 262
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto a
H:
	aB = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i - 1
	if j < i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
K:
	Fn11872(m, 8192, 8969990, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if G != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	return
L:
	g = 0
	J = Fn11638(m, f+16, k, c+28, c+8, g, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch J - 4 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	e = U
	goto M
T:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Q == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aC, float64(-1))
	goto a
S:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if L == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = o - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
N:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	goto O
P:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto a
	}
	if r&128 != 0 {
		goto U
	}
	Fn9443(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
U:
	Fn28045(m, e)
	a = m.M
	goto a
Q:
	t = 6
	goto R
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = w
	y = aq
	goto j
C:
	D = 8705109
	goto E
q:
	d = 8780740
	goto c
p:
	d = 8800673
	goto c
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = 8493992
	goto c
B:
	d = 8896023
	goto c
A:
	d = 8891287
	goto c
u:
	d = 8414685
	goto c
z:
	d = 8839066
	goto c
y:
	d = 8839331
	goto c
w:
	d = 8869551
	goto c
t:
	d = 8758555
	goto c
s:
	d = 8494133
	goto c
r:
	d = 8459864
	goto c
v:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = az + 16
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = aw
	goto o
}
func Fn11933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, W, d, c, X, y, h, Y, Z, i, aa, z, A, ab, B, C int32
	var ac, ad, ae, af, ag, ah, b, ai, D, u, aj, g, E, j, k, ak int32
	var F, al, G, am, o, H, I, an, J, ao, p, ap, aq, q, l, ar int32
	var as, at, au, av, aw, ax, ay, n, K, v, L, w, az, N, aA, O int32
	var aB, aC, aD, P, aE, Q, aF, R, S, r, aG, aH, T, x, s, U int32
	var aI, aJ, aK, aL, aM, aN, e int32
	var f, V int64
	_, _, _, _ = ah, ax, aJ, aM
	t = 0
	W = m.G0
	d = W - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == X {
		goto i
	}
	O = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	if aB&4 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	R = *(*int32)(unsafe.Add(a, uint32(Q+(aF|l1)<<2)))
	if R == -1 {
		x = O
		goto c
	}
	S = R
k:
	r = S + Q
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aG != l1 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aH != 0 {
		goto e
	}
	s = r
f:
	if s == 0 {
		e = t
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2&1 != 0 {
		goto l
	}
g:
	if l2&2 == 0 {
		e = t
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = t
b:
	m.G0 = d + 48
	return e
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	h = Fn9519(m, 1, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn12017(m, Z, h, d+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i < 0 {
		goto m
	}
	af = Fn8979(m, i, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto n
	}
	b = Fn9441(m, 376)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	Fn8975(m, h, D, d+32, u, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if g != 0 {
		goto o
	}
	p = Fn9441(m, 24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 45
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
d:
	q = b + 20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(q)+18)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(l)
	ar = 17
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(ar)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	Fn11260(m, b+108, l, 8679, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn11260(m, b+152, 0, 8679, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = -1
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 16
	Fn11928(m, 3, 8904677, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	ax = Fn11310(m, c+16444, i, d+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1023 < n {
		goto h
	}
	K = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = K + v<<2
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + 1
h:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if aA < n {
		goto r
	}
s:
	e = 0
	goto b
a:
	return 0
m:
	Fn28045(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	if z == 6 {
		e = 0
		goto b
	}
	A = -1
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	if ab < 2 {
		e = A
		goto b
	}
	B = 0
	C = Fn8977(m, z, B, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	Fn11928(m, 2, 9235387, d+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9443(m, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = A
	goto b
n:
	Fn28045(m, h)
	a = m.M
	ah = Fn12030(m, i)
	a = m.M
	e = -1
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = Fn9441(m, j&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	F = k + 16
	if j != 0 {
		goto u
	}
v:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(al)
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = G
	H = k
	I = am
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	if I&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto d
	}
	Fn9443(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
t:
	o = g
	H = g
	I = E
	goto w
u:
	base.MemoryCopy(m, F, g+16, j)
	goto v
p:
	w = K
x:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az == n {
		goto h
	}
	N = w + 4
	if uint32(N) < uint32(L) {
		w = N
		goto x
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = n
	goto s
c:
	s = x
	goto f
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if uint32(l1) < uint32(aC) {
		goto y
	}
z:
	s = 0
	goto f
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	P = aD + l1<<4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aE != 0 {
		x = P
		goto c
	}
	goto z
A:
	x = O
	goto c
e:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if T != -1 {
		S = T
		goto k
	}
	goto A
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, at, b, K, c, f, n, g, L, au, av, aw, N, O, P, o int32
	var ax, ay, w, az, aA, aB, Q, R, d, S, i, aC, aD, p, q, T int32
	var x, aE, U, r, y, aF, z, aG, V, aH, aI, aJ, W, X, e, j int32
	var Y, k, aK, s, t, Z, A, aL, aa, u, B, aM, C, aN, ab, aO int32
	var D, aP, h, ac, ad, ae, af, ag, ah, aQ, aR, E, ai, aj, v, F int32
	var aS, aT, aU, ak, al, G, am, an, aV, H, aW, ao, aX, ap, aq, I int32
	var ar, as, aY, J, aZ, a0, a1, a2 int32
	var a3, a4 int64
	_, _, _, _, _, _, _ = av, ax, aA, aD, aI, aK, aQ
	l = 0
	at = m.G0
	b = at - 368
	m.G0 = b
	K = -1
	c = l
	f = l
	n = l
	g = l
f:
	switch K - 1 {
	case 0:
		e = c
		j = f
		Y = n
		k = g
		goto g
	case 1:
		d = f
		S = n
		i = g
		goto h
	case 2:
		P = n
		o = g
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g
	L = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = L
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(L)
	au = *(*int32)(unsafe.Add(a, _consts[89]))
	if au != 2 {
		w = g
		goto j
	}
	av = 25638312
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b + 192
	N = b + 192
	O = b + 12
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	o = aw
i:
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
m:
	*(*int32)(unsafe.Add(a, _consts[26])) = o
	w = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = w
	Fn12145(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 25638312
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b + 16
	Q = b + 16
	R = b + 12
	if R == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	d = aB
	S = 0
	i = w
h:
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = i
	aD = 25638676
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(q) < 2 {
		goto b
	}
	T = p + 4
	if q&1 == 0 {
		goto p
	}
	U = T
q:
	if q&1073741823 == 2 {
		goto b
	}
	r = U
r:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if y&1 == 0 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if z&1 == 0 {
		goto u
	}
v:
	V = r + 8
	if V != p+q<<2 {
		r = V
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, _consts[26])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = i
	Fn12145(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 25638312
	aJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b + 16
	W = b + 16
	X = b + 12
	if X == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	e = aJ
	j = d
	Y = 0
	k = i
g:
	if Y != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = k
	Fn11597(m, 25638676)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = k
	D = 0
	aP = m.G0
	h = aP - 192
	m.G0 = h
	ac = -1
	ad = D
	ae = D
	af = D
z:
	if ac != 1 {
		goto A
	}
	aj = ad
	v = ae
	F = af
B:
	if aj == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[26])) = F
E:
	m.G0 = h + 192
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = k
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ao
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(ao)
	m.G0 = b + 368
	return 0
a:
	aX = int32(m.ExcTag)
	a4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aX == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return 0
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = o
	ax = Fn6326(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = i
	Fn11597(m, 25638676)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(T)))
	if x&1 == 0 {
		goto H
	}
I:
	U = p + 8
	goto q
H:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aE | 256
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aF | 256
	goto t
u:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aG | 256
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = k
	aK = 25638676
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(t) < 2 {
		goto c
	}
	Z = s + 4
	if t&1 == 0 {
		goto J
	}
	aa = Z
K:
	if t&1073741823 == 2 {
		goto c
	}
	u = aa
L:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B&1 == 0 {
		goto M
	}
N:
	C = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if C&1 == 0 {
		goto O
	}
P:
	ab = u + 8
	if ab != s+t<<2 {
		u = ab
		goto L
	}
c:
	goto y
J:
	A = *(*int32)(unsafe.Add(a, uint32(Z)))
	if A&1 == 0 {
		goto Q
	}
R:
	aa = s + 8
	goto K
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL | 256
	goto R
M:
	aM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aM | 256
	goto N
O:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aN | 256
	goto P
A:
	ag = *(*int32)(unsafe.Add(a, _consts[92]))
	if ag == 0 {
		goto E
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ah
	aQ = 25638312
	aR = *(*int32)(unsafe.Add(a, _consts[26]))
	E = h + 16
	*(*int32)(unsafe.Add(a, _consts[26])) = E
	ai = h + 12
	if ai != 0 {
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(E))) = ai
		aj = ah
		v = ag
		F = aR
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11320(m, v)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto S
	}
	Fn9487(m, v)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto D
	}
S:
	aU = int32(m.ExcTag)
	a3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aU != 0 {
		m.ExcPending = 1
		goto a
	}
	ak = int32(a3)
	m.G0 = h
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = h + 12
	an = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if an == 0 {
		goto d
	}
	if am == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if aV == am {
		goto T
	}
	H = 0
U:
	if H == 0 {
		goto V
	}
	ac = H
	ad = al
	ae = v
	af = F
	goto z
d:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	H = an
	goto U
V:
	Fn12165(m, G, al)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = int32(a4)
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = b + 12
	as = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if as == 0 {
		goto e
	}
	if ar == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == ar {
		goto W
	}
	J = 0
X:
	if J != 0 {
		goto Y
	}
	Fn12165(m, I, aq)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	J = as
	goto X
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	K = J
	c = a1
	f = a0
	n = aq
	g = aZ
	goto f
}
func Fn13062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, b, e, j, s, X, Y, t, Z, u, aa, f, ab, v, ac, ad int32
	var ae, af, w, x, ag, ah, y, ai, z, aj, g, ak, A, al, am, an int32
	var i, B, C, k, l, D, E, n, F, G, o, ao, H, ap, aq, I int32
	var ar, J, as, h, at, K, au, av, aw, d, ax, L, ay, az, aA, aB int32
	var aC, aD, N, p, aE, O, P, Q, R, S, aF, q, T, U, V, aG int32
	var aH, aI, aJ, aK, r, aL, c int32
	W = m.G0
	b = W - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if j&4 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = *(*int32)(unsafe.Add(a, uint32(af)+52))
	switch w - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	d = 0
	if l2 == d {
		c = d
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ax == 0 {
		c = d
		goto b
	}
	if w == 3 {
		goto g
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if az == 0 {
		goto i
	}
	if l3 < 0 {
		goto j
	}
	q = l3
	T = e
	U = j
k:
	V = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if U&2 != 0 {
		goto l
	}
	aJ = Fn12702(m, V, l2, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aL | 2
	c = d
b:
	m.G0 = b + 16
	return c
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	Fn13006(m, b+4, l0, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = Fn12703(m, Y, 9268554)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = Fn12703(m, t, 9344683)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	f = 0
	Fn12997(m, l0, 2, 1848, f, f, u, f, f, f, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = ae
	goto b
a:
	return 0
m:
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ac].(func(*base.Module, int32))(m, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
f:
	if l1 != 3 {
		goto c
	}
	i = 0
	if l2 == i {
		c = i
		goto b
	}
	if 0 <= l3 {
		goto o
	}
	o = l2
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ao {
	case 0:
		c = i
		goto b
	default:
	case 9, 10, 13, 32:
		goto q
	}
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	Fn13006(m, b+12, l0, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn12703(m, aq, 9260432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = Fn12703(m, I, 9344683)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	h = 0
	Fn12997(m, l0, 2, 1843, h, h, J, h, h, h, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		goto r
	}
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = aw
	goto b
e:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	Fn13006(m, b+8, l0, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn12703(m, ah, 8391268)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = Fn12703(m, y, 9344683)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	g = 0
	Fn12997(m, l0, 2, 1841, g, g, z, g, g, g, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = an
	goto b
t:
	al = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[al].(func(*base.Module, int32))(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
o:
	if l3 == 0 {
		c = i
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if B == 0 {
		c = i
		goto b
	}
	C = 1
	k = l2 + C
	l = l3 - C
	D = B
v:
	E = D&255 - 9
	if 23 < uint32(E) {
		goto c
	}
	if int32(1)<<(uint(E)%32)&8388627 == 0 {
		goto c
	}
	n = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F == n {
		c = n
		goto b
	}
	G = 1
	if l != 0 {
		k = k + G
		l = l - G
		D = F
		goto v
	}
	c = n
	goto b
q:
	o = o + 1
	goto p
r:
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[au].(func(*base.Module, int32))(m, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if L == 0 {
		c = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if ay == 0 {
		c = d
		goto b
	}
	goto h
i:
	switch l4 - 2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j & -7
	c = d
	goto b
x:
	if l3 != -1 {
		goto y
	}
	aC = Fn12689(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = aC
z:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = N
	aE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aE | 2
	c = d
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j | 2
	c = d
	goto b
y:
	aA = Fn12688(m, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = aA
	goto z
j:
	if l2 == 0 {
		goto A
	}
	O = Fn28022(m, l2)
	a = m.M
	P = 0
	if P < O {
		goto B
	}
	Q = P
C:
	R = Q
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aF = *(*int32)(unsafe.Add(a, uint32(S)+32))
	q = R
	T = S
	U = aF
	goto k
A:
	R = 0
	goto D
B:
	Q = O
	goto C
l:
	aG = Fn12701(m, V, l2, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = aG
	c = d
	goto b
}
func Fn13335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, aj, ak, al, am, z, A, l, B, b, n, C, an, k, ao, ap int32
	var aq, ar, o, p, q, r, D, as, E, h, at, F, au, G, av, aw int32
	var H, ax, ay, az, aA, I, J, c, aB, K, L, N, O, s, aC, aD int32
	var t, aE, aF, u, P, Q, R, aG, S, T, U, v, i, V, aH, d int32
	var aI, W, aJ, X, aK, aL, Y, aM, aN, aO, aP, aQ, e, Z, aR, aa int32
	var aS, aT, ab, aU, aV, ac, w, j, ad, aW, f, aX, ae, aY, af, aZ int32
	var a0, ag, a1, a2, a3, a4, a5, g, ah, x, ai, a6 int32
	y = 0
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < y {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al <= 0 {
		x = l0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = am
	l = y
k:
	B = l << 2
	b = *(*int32)(unsafe.Add(a, uint32(A+B)))
	if base.B2i32(z <= 0) == 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J < c {
		goto n
	}
	if c <= 0 {
		goto o
	}
	if 9999999 < uint32(c) {
		goto h
	}
	K = 10000000
	L = 1
	N = int32(uint32(c+L) >> (uint(L) % 32))
	if uint32(K-N) < uint32(c) {
		goto p
	}
	O = N + c
q:
	s = O
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, _consts[93]))
	t = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, s<<2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aF
	P = t
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(P+u<<2))) = b
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(Q+B))) = 0
	R = l + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < aG {
		A = Q
		l = R
		goto k
	}
	x = l0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ai = x
t:
	a6 = m.G0
	m.G0 = a6 + 32
	return ai
j:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto u
	}
v:
	ab = 0
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aU].(func(*base.Module, int32))(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		ai = ab
		goto t
	}
	w = ab
	j = ac
	ad = 0
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aW+w)))
	if f == 0 {
		g = j
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 18 {
		g = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == 0 {
		g = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aY == 18 {
		g = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if af != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag != 0 {
		goto z
	}
i:
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[a3].(func(*base.Module, int32))(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = a5
c:
	ah = ad + 1
	if ah < g {
		w = w + 4
		j = g
		ad = ah
		goto w
	}
	x = 0
	goto g
l:
	n = 0
	C = z
A:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(an+n)))
	if k == b {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ao != 18 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap != 18 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != ar {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == p {
		goto B
	}
	if o == 0 {
		goto C
	}
	if p == 0 {
		goto D
	}
	q = o
	r = p
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D != as {
		goto F
	}
	E = 1
	if D != 0 {
		q = q + E
		r = r + E
		goto E
	}
	h = 1
e:
	if h == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at != 18 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if au == 18 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto G
	}
H:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 0 {
		goto I
	}
J:
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[az].(func(*base.Module, int32))(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
d:
	I = C - 1
	if I != 0 {
		n = n + 4
		C = I
		goto A
	}
	goto m
B:
	h = 1
	goto e
C:
	h = 0
	goto e
D:
	h = 0
	goto e
F:
	h = 0
	goto e
G:
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[av].(func(*base.Module, int32))(m, G)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto H
	}
a:
	return 0
I:
	ax = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ax].(func(*base.Module, int32))(m, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = J
	P = aB
	goto s
o:
	s = 10
	goto r
p:
	O = K
	goto q
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < T {
		goto K
	}
	aa = S
L:
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aS].(func(*base.Module, int32))(m, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto v
K:
	U = 0
	v = U
	i = T
	V = U
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aH+v)))
	if d == 0 {
		e = i
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != 18 {
		e = i
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		e = i
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aJ == 18 {
		e = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != 0 {
		goto N
	}
O:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != 0 {
		goto P
	}
Q:
	aO = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aO].(func(*base.Module, int32))(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aQ
f:
	Z = V + 1
	if Z < e {
		v = v + 4
		i = e
		V = Z
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = aR
	goto L
N:
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aK].(func(*base.Module, int32))(m, X)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto O
P:
	aM = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aM].(func(*base.Module, int32))(m, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto Q
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[aZ].(func(*base.Module, int32))(m, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[a1].(func(*base.Module, int32))(m, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn14424(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	oI = Fn14389(m, l0, w, s, oH)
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
	oK = Fn14388(m, bZ+bY, w, s, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+bY))) = oK
	if x == 2 {
		goto a
	}
	b0 = 8
	oL = *(*int32)(unsafe.Add(a, uint32(ai+b0)))
	oM = Fn14388(m, bZ+b0, w, s, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+b0))) = oM
	if uint32(x) < 4 {
		goto a
	}
	b1 = 12
	oN = *(*int32)(unsafe.Add(a, uint32(ai+b1)))
	oO = Fn14388(m, bZ+b1, w, s, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+b1))) = oO
	if x == 4 {
		goto a
	}
	b2 = 16
	f6 = Q + b2
	oP = *(*int32)(unsafe.Add(a, uint32(ai+b2)))
	oQ = Fn14388(m, f6+l0, w, s, oP)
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
	oG = Fn14389(m, l0, w, s, 0)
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
	Fn14477(m, l0, l1, l2, r, av, av, eH)
	a = m.M
	eI = l0 + l3<<2
	Fn14477(m, eI, b, c, r, l4, l5, eH)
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
	Fn14477(m, l6+l3<<(uint(ic)%32), l6, l6+r<<(uint(ic)%32), r, id, id, ie)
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
	Fn14476(m, l6, l1, b, p, t)
	a = m.M
	Fn14476(m, l6+y, c, l2, q, l5)
	a = m.M
	z = R
	goto b
F:
	Fn14476(m, l6, l1, b, p, t)
	a = m.M
	gL = 0
	Fn14476(m, l6+y, l2, c, q, gL-l5)
	a = m.M
	z = gL
	goto b
E:
	Fn14476(m, l6, b, l1, p, l4)
	a = m.M
	Fn14476(m, l6+y, c, l2, q, l5)
	a = m.M
	z = 0
	goto b
C:
	Fn14476(m, l6, b, l1, p, l4)
	a = m.M
	Fn14476(m, l6+y, l2, c, q, 0-l5)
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
func Fn15165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, i, q, y, z, r, A, B, C, s, S, T, j, U, V int32
	var D, n, W, E, t, o, X, Y, F, Z, g, G, aa, h, ab, H int32
	var ac, I, ad, ae, J, af, ag, ah, u, p, K, L, ai, aj, ak, al int32
	var am, N, an, b, ao, v, ap, k, aq, l, ar, as, w, at, au, av int32
	var x, aw, ax, ay, az, O, aA, d, e, aB, aC, P, aD, f int32
	var aE, aF, Q, aG, aH int64
	R = m.G0
	c = R - 32
	m.G0 = c
	i = -1
	if l0 == 0 {
		e = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		e = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if y&16777216 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)+4))
	v = Fn14222(m, ao, b+92)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v < 0 {
		goto j
	}
	k = b + 32
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8700517
	l = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(l))) = 8531600
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	aE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	w = b + 12
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(w))) = Q
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	aG = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	au = Fn15130(m, l0, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = au
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, aw, 8988440, 1063)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.G0 = b + 96
	if x != -2 {
		d = x
		goto c
	}
e:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8988440, 201, 8420025)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 6, 107, O, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = -2
d:
	m.G0 = c + 32
	return f | f>>31
b:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8988440, 203, 8420025)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 6, 122, P, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = e
	goto d
c:
	if 0 < d {
		f = d
		goto d
	}
	e = d
	goto b
i:
	z = y & 983047
	switch z - 65537 {
	case 0, 2:
		goto e
	case 1:
		f = 1
		goto d
	default:
	}
	switch z - 6 {
	case 0:
		goto l
	case 1:
		goto e
	default:
	}
	if l1 != 0 {
		goto m
	}
n:
	ak = Fn15166(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		e = 0
		goto b
	}
	f = 1
	goto d
l:
	r = 0
	if l1 == r {
		d = r
		goto c
	}
	if l2 == 0 {
		d = r
		goto c
	}
	A = c + 12
	B = 16
	C = c + B
	s = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != B {
		o = s
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T == 0 {
		o = s
		goto f
	}
	j = Fn14139(m, 23377736, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j == 0 {
		o = s
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if A != 0 {
		goto o
	}
p:
	if C == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = 16
	if E < n {
		goto q
	}
	t = n
r:
	if t == 0 {
		goto h
	}
	base.MemoryCopy(m, C, W, t)
h:
	if n != -1 {
		g = n
		G = j
		goto s
	}
	o = j
f:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8990199, 203, 8459197)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 13, 109, F, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = -1
	G = o
s:
	Fn14193(m, G, 23377736)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if uint32(g-17) < 4294967280 {
		d = -1
		goto c
	}
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g
	d = g
	goto c
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	goto p
q:
	t = E
	goto r
t:
	base.MemoryCopy(m, l2, c+16, g)
	goto u
m:
	h = Fn15166(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 16 < uint32(h) {
		e = i
		goto b
	}
	H = c + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 4 {
		goto v
	}
w:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8990199, 40, 8754880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 13, 109, J, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	K = -1
x:
	if K != h {
		e = i
		goto b
	}
	L = 0
	ai = Fn15127(m, l0, L, L, c+16, -1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		e = i
		goto b
	}
	if h != 0 {
		f = h
		goto d
	}
	goto n
y:
	ag = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if H == 0 {
		goto g
	}
	if u < h {
		goto z
	}
	p = h
A:
	if p <= 0 {
		goto g
	}
	if p == 0 {
		goto g
	}
	base.MemoryCopy(m, H, ag, p)
g:
	K = u
	goto x
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != 0 {
		goto y
	}
	goto w
z:
	p = u
	goto A
j:
	x = -1
	goto k
}
func Fn16311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, A, b, t, d, B, C, D, i, E, F, G, H, I, J, K int32
	var L, N, f, g, O, j, u, v, k, h, P, e, Q, l, R, S int32
	var T, U, V, W, w, c, X, Y, Z, x, aa, ab, n, ac, ad, ae int32
	var af, ag, ah, ai, aj, y, ak, al, am, p, an int32
	var q, ao, z, r, s int64
	_ = K
	o = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	if l1 == o {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	if l2 <= 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto a
	}
	d = t + l2&3<<4
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C == 1) == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == 0 {
		goto e
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16095(m, G, 10325, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if J == 0 {
		goto e
	}
	K = 25510420
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[94])) = L + N
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = base.I64_extend_i32_u(l2)
	g = 0
	if f == g {
		e = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if O == 0 {
		e = g
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(ao) < uint64(q) {
		e = g
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if j == 0 {
		h = j
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u < 2 {
		h = j
		goto d
	}
	z = base.I64_extend_i32_u(u)
	v = j
	r = z
	s = z<<2 - 4
g:
	k = *(*int32)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(int64(uint64(q)>>(uint(s)%64)))&15<<2)))
	if k == 0 {
		h = k
		goto d
	}
	if 2 < uint64(r) {
		v = k
		r = r - 1
		s = s - 4
		goto g
	}
	h = k
d:
	if h == 0 {
		e = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(q)&15<<2)))
	e = P
c:
	if e == 0 {
		p = o
		goto f
	}
	if l4 == 0 {
		goto h
	}
	w = Fn28022(m, l3)
	a = m.M
	c = Fn15905(m, w+24, 8973990, 1009)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == 0 {
		p = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	Y = m.T0[l5].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto i
	}
j:
	p = c
f:
	Fn15908(m, p, 8973990, 1032)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = Fn15804(m, Q, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[T].(func(*base.Module, int32))(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn15908(m, l, 8973990, 232)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W - 1
	goto a
i:
	x = w + 1
	if x != 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = Fn15803(m, ab, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if n != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if ai == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, aa, l3, x)
	goto l
m:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	Fn15908(m, n, 8973990, 232)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	if uint32(y) < 128 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	goto a
}
func Fn17272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn17243(m, i, c)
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
	Fn17276(m, i, b, b+l, l)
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
	bl = Fn15132(m, bk, l0+108, b+32, b, l)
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
	ae = Fn15132(m, ad, b - -64, b+60, b+32, J)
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
	Fn17276(m, i, b, T, (aH+15)&-16)
	a = m.M
	goto i
j:
	Fn17276(m, i, b, l2, D)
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
	Fn17276(m, i, b, b - -64, 16)
	a = m.M
	goto m
w:
	base.MemoryFill(m, b - -64 | j, int32(0), U)
	goto x
y:
	base.MemoryCopy(m, b - -64, l2+D, j)
	goto z
}
func Fn18615(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = Fn15976(m, b, T)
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
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8968115, A, 8613882)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	Fn15028(m, 57, 252, 8909657, B)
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
	ac = Fn28015(m, 8868462, c+1)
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
	ab = Fn28015(m, 8640225, c+1)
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
	aa = Fn28015(m, 8445725, c+1)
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
	ao = Fn15981(m, i, R)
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
	Q = Fn15178(m, P)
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
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8985719, 203, 8773759)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 129, F, F)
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
	aq = Fn15176(m, S)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15994(m, h, aq)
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
	aB = Fn15994(m, b, 9121119)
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
	ax = Fn15994(m, b, 9010416)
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
	av = Fn15994(m, b, 9010314)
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
	aD = Fn15996(m, g, U, V)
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
	aF = Fn15996(m, f, W, X)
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
func Fn18924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	at = Fn15994(m, f, 9357320)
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
	av = Fn18933(m, l0, c+8, l2, l3, l4)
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
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	Fn15027(m, 8965924, I, 8615187)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn15028(m, 57, 252, 8909657, c)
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
	X = Fn28015(m, 8508034, b+1)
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
	ab = Fn28015(m, 8773953, b+3)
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
	aa = Fn28015(m, 8445320, b+3)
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
	ap = Fn28015(m, 8398971, b+10)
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
	ao = Fn28015(m, 8508034, b+10)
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
func Fn20188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ar, as, b, o, E, at, au, av, aw, ax, ay, az, aA, bE, F int32
	var G, H, I, J, aB, aC, p, K, bF, aD, aE, aF, L, N, q, aG int32
	var h, aH, aI, aJ, r, aK, aL, O, aM, aN, P, aO, aP, aQ, aR, i int32
	var s, j, k, t, Q, aS, R, aT, aU, S, aV, T, U, V, W, aW int32
	var aX, aY, aZ, c, a0, u, v, X, bG, d, Y, bH, Z, a1, bI, a2 int32
	var a3, a4, aa, a5, ab, ac, bJ, a6, a7, a8, w, e, x, bK, y, a9 int32
	var ba, ad, ae, af, bb, bL, bc, z, bd, bM, ag, be, bf, bN, ah int32
	var ai, aj, l, A, ak, bg, B, bh, bO, bi, f, bj, bk, C, al, bl int64
	var am, bm, bn, an, ao, bo, bp, bq, br, bs, bt, bu, D, bv, bw, ap int64
	var bx, by, bz, bA, bB int64
	var bC, n, aq, bD float64
	g = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	as = ar - 48
	if 10 <= uint32(as) {
		goto k
	}
	aE = l0
	aF = as
l:
	L = aE
	N = aF
	q = g
b:
	aG = 1
	h = L + aG
	ai = base.I64_extend_i32_u(N)
m:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aI = aH - 48
	if 9 < uint32(aI) {
		goto n
	}
	r = h + 1
	aj = base.I64_extend_i32_u(aI) + ai*10
	if uint64(aj) < 1844674407370955160 {
		h = r
		ai = aj
		goto m
	}
	aK = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 246 <= uint32((aL-58)&255) {
		goto o
	}
	aP = r
	aQ = aL
	aR = aK
p:
	i = aP
	s = aQ
	j = aR
	k = 9
	l = aj
	t = 0
	Q = q
c:
	if s&255 == 46 {
		goto q
	}
	if t == 0 {
		c = i
		a0 = s
		u = j
		v = k
		B = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
k:
	b = l0
	o = ar
r:
	switch o&255 - 43 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	aA = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))))
	if bE&aA != 0 {
		goto u
	}
	F = b
	G = o
	H = aA
	I = g
	J = 0
e:
	i = F
	s = G
	j = J
	k = g
	l = 0
	t = H
	Q = I
	goto c
v:
	aE = p
	aF = aD
	goto l
u:
	aB = b
w:
	aC = 1
	p = aB + aC
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[95]))))
	if bF&aC != 0 {
		aB = p
		goto w
	}
	aD = K - 48
	if 9 < uint32(aD) {
		b = p
		o = K
		goto r
	}
	goto v
s:
	aw = 1
	ax = b + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	az = ay - 48
	if uint32(az) < 10 {
		goto x
	}
	F = ax
	G = ay
	H = aw
	I = g
	J = 0
	goto e
t:
	E = 1
	at = b + E
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	av = au - 48
	if !(uint32(av) < 10) {
		F = at
		G = au
		H = 1
		I = E
		J = 0
		goto e
	}
	L = at
	N = av
	q = E
	goto b
x:
	L = ax
	N = az
	q = g
	goto b
n:
	aJ = 0
	i = h
	s = aH
	j = aJ
	k = aG
	l = ai
	t = aJ
	Q = q
	goto c
o:
	O = h + 2
	aM = aK
y:
	aN = 1
	P = aM + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 246 <= uint32((aO-58)&255) {
		O = O + aN
		aM = P
		goto y
	}
	aP = r + P
	aQ = aO
	aR = P
	goto p
d:
	if (a0|32)&255 != 101 {
		w = c
		e = u
		x = v
		goto f
	}
	X = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bG - 43 {
	case 0:
		goto z
	default:
		d = c + X
		Y = X
	case 2:
		goto A
	}
g:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = bH - 48
	if uint32(Z) <= 9 {
		goto B
	}
	w = d - 1
	e = u
	x = v
f:
	if B == 0 {
		goto C
	}
	bC = float64(0)
	bK = m.G0
	y = bK - 16
	m.G0 = y
	if e < -348 {
		n = bC
		goto a
	}
	if 347 < e {
		goto D
	}
	bh = base.I64_clz(B)
	a9 = base.I32_wrap_i64(bh)
	ba = e * 108853 >> 15
	ad = a9 - ba - 11
	if 1075 <= ad {
		goto E
	}
	ae = ad
F:
	bO = Fn19941(m, e, y+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bi = bO + base.I64_extend_i32_u(base.B2i32(af != 0))
	f = 32
	bj = int64(uint64(bi) >> (uint(f) % 64))
	bk = B << (uint(bh) % 64)
	C = 4294967295
	al = bk & C
	bl = bj * al
	am = int64(uint64(bk) >> (uint(f) % 64))
	bm = bi & C
	bn = bm * am
	an = bl&C + int64(uint64(bm*al)>>(uint(f)%64)) + bn&C
	ao = int64(uint64(bl)>>(uint(f)%64)) + bj*am + int64(uint64(bn)>>(uint(f)%64)) + int64(uint64(an)>>(uint(f)%64))
	bo = -1
	bp = base.I64_extend_i32_u(a9 - (ae + ba) - 3)
	if ao&(bo<<(uint(bp)%64)^bo) != 0 {
		goto G
	}
	if af != 0 {
		goto H
	}
	bb = 0
I:
	bq = base.I64_extend_i32_u(bb)
	br = 32
	bs = int64(uint64(int64(uint64(al*bq)>>(uint(br)%64))+bq*am) >> (uint(br) % 64))
	bt = ao - base.I64_extend_i32_u(base.B2i32(uint64(an&4294967295) < uint64(bs)))
	bu = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(an)-base.I32_wrap_i64(bs))))
J:
	D = int64(uint64(bt) >> (uint(bp) % 64))
	bL = base.B2i32(36028797018963965 < uint64(D))
	bc = ae - bL
	if bc < -971 {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	bv = D | bu
	bw = 1
	if 36028797018963965 < uint64(D) {
		goto K
	}
	ap = bv
L:
	bx = 2
	by = 1
	bz = ap + int64(uint64(ap)>>(uint(bx)%64))&by + by
	bA = int64(uint64(bz) >> (uint(bx) % 64))
	if bz&18014398509481984 != 0 {
		goto M
	}
	bB = bA
N:
	n = base.F64_reinterpret_i64(bB)
a:
	m.G0 = y + 16
	z = x
	aq = n
O:
	if Q != 0 {
		goto P
	}
	bD = aq
Q:
	*(*float64)(unsafe.Add(a, uint32(l1))) = bD
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		ah = z
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[95]))))
	if bM&1 != 0 {
		goto R
	}
i:
	ah = z | -16
h:
	return ah
j:
	c = aW
	a0 = aX
	u = aY
	v = aZ | 2
	B = bg
	goto d
q:
	aS = i + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 246 <= uint32((R-58)&255) {
		goto S
	}
	if t == 0 {
		aW = aS
		aX = R
		aY = j
		aZ = k
		bg = l
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
S:
	aT = aS
	aU = R
	S = j
	aV = k | 1
	A = l
T:
	if 1844674407370955159 < uint64(A) {
		goto U
	}
	T = S - 1
	U = aV
	ak = A*10 + base.I64_extend_i32_u(aU)&255 - 48
V:
	V = aT + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 246 <= uint32((W-58)&255) {
		aT = V
		aU = W
		S = T
		aV = U
		A = ak
		goto T
	}
	aW = V
	aX = W
	aY = T
	aZ = U
	bg = ak
	goto j
U:
	T = S
	U = 11
	ak = A
	goto V
z:
	d = c + 2
	Y = X
	goto g
A:
	d = c + 2
	Y = -1
	goto g
B:
	a1 = d + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	a2 = bI - 48
	if uint32(a2) <= 9 {
		goto W
	}
	a7 = a1
	a8 = Z
X:
	w = a7
	e = a8*Y + u
	x = v | 2
	goto f
W:
	a3 = a1
	a4 = a2
	aa = Z
Y:
	a5 = 10000
	if a5 <= aa {
		goto Z
	}
	ab = a4 + aa*10
aa:
	ac = a3 + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = bJ - 48
	if uint32(a6) < 10 {
		a3 = ac
		a4 = a6
		aa = ab
		goto Y
	}
	a7 = ac
	a8 = ab
	goto X
Z:
	ab = a5
	goto aa
C:
	z = x | 4
	aq = float64(0)
	goto O
D:
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
E:
	if 1129 < uint32(ad) {
		n = bC
		goto a
	}
	ae = 1074
	goto F
G:
	bt = ao
	bu = 1
	goto J
H:
	bb = af ^ -1
	goto I
K:
	ap = bv&bw | int64(uint64(D)>>(uint(bw)%64))
	goto L
M:
	bB = bA&4607182418800017407 | base.I64_extend_i32_u(1075-bc)<<52
	goto N
P:
	bD = base.F64_neg(aq)
	goto Q
R:
	ag = w + 1
ab:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bf = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[95]))))
	if bN&bf != 0 {
		ag = ag + bf
		goto ab
	}
	if be == 0 {
		ah = z
		goto h
	}
	goto i
	goto i
}
func Fn20194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, b, n, c, i, D, E, F, G, o, H, p, I, J, K int32
	var L, N, q, O, P, g, d, Q, R, S, T, r, U, s, V, W int32
	var X, Y, Z, t, aa, ab, u, ac, h, ad, ae, af, ag, v, ah, w int32
	var ai, aj, ak, al, am, x, y, j, an, k, l, ao, z, ap, aq, ar int32
	var e int32
	var A, B int64
	f = l1
	C = m.G0
	b = C - 160
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n <= f {
		e = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(n) {
		goto i
	}
j:
	if f == 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	e = 2058
	goto b
d:
	aq = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	e = 2314
	goto b
i:
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	if f != 1 {
		g = i
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	A = base.I64_extend_i32_s(i + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if D&3 == 1 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 8, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = L
n:
	if q != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = O
	d = P
e:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(g)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if Q&3 == 1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, 8, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = Y
p:
	if t != 0 {
		goto c
	}
q:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aa)
	goto j
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if E != 0 {
		g = i
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	o = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 8, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o < 0 {
		goto d
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(p)
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I + p
	q = o
	goto n
a:
	return 0
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if R != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(g + 2)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	r = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, 8, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r < 0 {
		goto c
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(s)
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + s
	t = r
	goto p
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	if u != 0 {
		goto r
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ac&3 == 1 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	ak = *(*int32)(unsafe.Add(a, _consts[97]))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, aj, 8, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = al
t:
	if x != 0 {
		goto f
	}
u:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(y)
	k = y
	l = 1
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	if z == 0 {
		goto v
	}
h:
	if l == 0 {
		e = k
		goto b
	}
	goto l
r:
	k = 0
	l = 1
	goto g
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	k = 2058
	l = j
	goto g
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+29)))
	if ad != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	ae = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(ae + 2)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	v = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, af, 8, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if v < 0 {
		goto f
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+29)) = uint8(w)
	ai = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ai + w
	x = v
	goto t
v:
	Fn20195(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var l, R, b, n, o, x, S, y, z, T, h, U, A, V, p, q int32
	var i, W, X, B, Y, C, j, D, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, E, r, F, an, ao, ap, aq, ar, G, s int32
	var k, t, u, as, at, v, H, e, au, I, J, K, f, L, N, c int32
	var av, d, aw, ax, w, g, ay, az, aA, aB, aC, O, P, aD, Q int64
	_, _, _, _ = ad, af, ao, aq
	l = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n <= l {
		goto d
	}
	if l3+base.I64_extend_i32_s(l2) <= base.I64_extend_i32_u(n) {
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	U = *(*int32)(unsafe.Add(a, uint32(o)+24))
	A = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, y, l0, x&17334143, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		E = A
		goto e
	}
	if h != 0 {
		goto f
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, l1, l2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
b:
	m.G0 = b + 32
	return c
d:
	if 0 < l3 {
		goto h
	}
	if l3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	c = l
	goto b
e:
	r = l0 + 24
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	c = E
	goto b
a:
	return 0
f:
	p = z
	g = 0
	q = h
m:
	if w < g+base.I64_extend_i32_s(p) {
		goto n
	}
	i = p
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	B = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, q+4, i, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B != 0 {
		E = B
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != 0 {
		p = i
		g = g + base.I64_extend_i32_s(i)
		q = C
		goto m
	}
	j = h
p:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z != 0 {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[ah].(func(*base.Module, int32))(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 0 {
		j = D
		goto p
	}
	goto g
n:
	i = base.I32_wrap_i64(w - g)
	goto o
q:
	aa = *(*int32)(unsafe.Add(a, _consts[100]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ag - 1
	goto r
k:
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto l
c:
	if l2 <= 0 {
		goto s
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = l1
	k = l2
	O = aC
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = base.I64_rem_s(O, base.I64_extend_i32_s(u))
	if P != 0 {
		goto u
	}
	as = Fn19928(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = 3082
	H = u + 4
	if H <= 0 {
		c = v
		goto b
	}
	if as != 0 {
		c = v
		goto b
	}
	e = Fn19930(m, base.I64_extend_i32_u(H))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		c = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if t != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	I = e
x:
	J = base.I32_wrap_i64(P)
	K = u - J
	if k < K {
		goto y
	}
	f = K
z:
	if f != 0 {
		goto A
	}
B:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Q = aD + base.I64_extend_i32_s(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	L = 0
	N = k - f
	if L < N {
		s = s + f
		k = N
		O = Q
		goto t
	}
	c = L
	goto b
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l3 == aB {
		goto c
	}
	aq = Fn20251(m, l0, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
i:
	base.MemoryCopy(m, G+4, l1, l2)
	goto j
s:
	c = l
	goto b
u:
	I = t
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	goto w
y:
	f = k
	goto z
A:
	base.MemoryCopy(m, I+J+4, s, f)
	goto B
}
func Fn20408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	H = Fn28022(m, l1)
	a = m.M
	h = H & 1073741823
	if uint32(h) < 2 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(q != 92)&base.B2i32(q != 47) != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	if r <= 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	i = I
	s = r
k:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+52))
	K = Fn28015(m, J, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23767320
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
	au = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	n = c
	goto f
h:
	o = A
	goto g
b:
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	if ab != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, _consts[106]))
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
	b = Fn19930(m, base.I64_extend_i32_u(h+59))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		A = 7
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	as = int64(*(*int32)(unsafe.Add(a, _consts[103])))
	j = Fn19932(m, O, as<<2+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	aa = 25704776
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(j+u<<2))) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, _consts[104])) = j
	v = 1
	*(*int32)(unsafe.Add(a, _consts[103])) = u + v
	w = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	at = *(*int64)(unsafe.Add(a, _consts[105]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[98]))
	if Q != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 7
	goto g
s:
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25704416
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = V - S
	W = 25704452
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = X - 1
	goto t
q:
	base.MemoryCopy(m, w, l1, x)
	goto r
o:
	ac = *(*int32)(unsafe.Add(a, _consts[107]))
	y = m.T0[ac].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(ae) <= 55 {
		goto u
	}
v:
	B = *(*int64)(unsafe.Add(a, _consts[109]))
	if B <= 0 {
		goto d
	}
	C = base.I64_extend_i32_s(y)
	D = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if B-C <= D {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
d:
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	g = m.T0[af].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[100]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[101]))
	k = ai + ak
	*(*int32)(unsafe.Add(a, _consts[101])) = k
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(al) < uint32(k) {
		goto x
	}
y:
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[102]))
	l = an + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	ao = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(l) <= uint32(ao) {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = l
	c = g
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[108])) = 56
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	E = *(*int64)(unsafe.Add(a, _consts[113]))
	if E == 0 {
		goto d
	}
	if D < E-C {
		goto d
	}
	goto i
x:
	*(*int32)(unsafe.Add(a, _consts[111])) = k
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 | 128
	goto n
}
func Fn20473(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[114]))))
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
	L = Fn20466(m, l0, l2+2)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[114]))))
	if R == 0 {
		b = d
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[114]))))
	if T == 0 {
		goto y
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[114]))))
	if V == 0 {
		goto z
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[114]))))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(z)%32)))+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+z))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[115]))))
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
	af = Fn20466(m, l0, g+3)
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
	am = Fn20466(m, l0, g+7)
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(ar+as+1))) = uint8(at)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J + 2
	goto d
}
func Fn20511(m *base.Module, l0 int32, l1 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[98]))
	if S != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn20133(m, b, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
g:
	Fn19984(m, l0, 8608454, 0)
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
	ak = Fn20582(m, l0, 14127, c)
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
	p = Fn19949(m, 40, c+100, 8632009, e)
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
	as = Fn20167(m, n+40, p, l)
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
	Fn19984(m, r, 8397351, 0)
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
	Q = Fn20126(m, b, 140)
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
	I = Fn20126(m, b, 140)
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
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	o = m.T0[T].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(V) <= 139 {
		goto s
	}
t:
	v = *(*int64)(unsafe.Add(a, _consts[109]))
	if v <= 0 {
		goto e
	}
	w = base.I64_extend_i32_s(o)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if v-w <= x {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
e:
	W = *(*int32)(unsafe.Add(a, _consts[106]))
	f = m.T0[W].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[100]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	j = Z + ab
	*(*int32)(unsafe.Add(a, _consts[101])) = j
	ac = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(ac) < uint32(j) {
		goto v
	}
w:
	ad = 25704452
	ae = *(*int32)(unsafe.Add(a, _consts[102]))
	k = ae + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = k
	af = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(k) <= uint32(af) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = k
	c = f
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[108])) = 140
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	y = *(*int64)(unsafe.Add(a, _consts[113]))
	if y == 0 {
		goto e
	}
	if x < y-w {
		goto e
	}
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[111])) = j
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto l
}
func Fn21047(m *base.Module, l0 int32) {
	a := m.M
	var c, n, o, p, f, q, r, g, z, A, B, C, D, E, F, G int32
	var H, I, J, h, s, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, b, i, t, j, at, u, d, v, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, e, w, x, y, aF, k int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, F, P, R, W, Z, ac, af, ai, al, ao, ar, ay, aA, aK, aM
	_, _, _, _, _, _ = aU, aW, a4, a6, be, bg
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = Fn19978(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Z = Fn19978(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = Fn19978(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = Fn19978(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ai = Fn19978(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = Fn19978(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = Fn19978(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ar = Fn19978(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto h
	}
i:
	ba = *(*int32)(unsafe.Add(a, _consts[98]))
	if ba != 0 {
		goto j
	}
k:
	bi = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n - o
	if n <= o {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < p {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
n:
	f = c + 40
	q = 0
	r = p
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto s
	}
	h = r
t:
	s = q + 1
	if s < h {
		f = f + 12
		q = s
		r = h
		goto r
	}
	goto o
s:
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	if z != 0 {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[H].(func(*base.Module, int32))(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = J
	goto t
u:
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 25704416
		E = *(*int32)(unsafe.Add(a, _consts[101]))
		*(*int32)(unsafe.Add(a, _consts[101])) = E - B
		F = 25704452
		G = *(*int32)(unsafe.Add(a, _consts[102]))
		*(*int32)(unsafe.Add(a, _consts[102])) = G - 1
		goto v
	}
a:
	return
p:
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = S - 1
	goto q
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < i {
		goto w
	}
	x = i
x:
	y = x << 2
	if y != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[98]))
	if aQ != 0 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[aY].(func(*base.Module, int32))(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto g
w:
	t = i
	j = 0
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(at+j<<2)))
	if u != 0 {
		goto F
	}
	e = t
G:
	w = j + 1
	if w < e {
		t = e
		j = w
		goto E
	}
	x = e
	goto x
F:
	d = u
H:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	if au != 0 {
		goto I
	}
J:
	aC = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[aC].(func(*base.Module, int32))(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = aE
	goto G
I:
	av = *(*int32)(unsafe.Add(a, _consts[100]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25704416
	az = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = az - aw
	aA = 25704452
	aB = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aB - 1
	goto J
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryFill(m, aF, int32(0), y)
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, _consts[98]))
	if aG != 0 {
		goto K
	}
L:
	aO = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[aO].(func(*base.Module, int32))(m, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
K:
	aH = *(*int32)(unsafe.Add(a, _consts[100]))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 25704416
	aL = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aL - aI
	aM = 25704452
	aN = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aN - 1
	goto L
C:
	aR = *(*int32)(unsafe.Add(a, _consts[100]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aX - 1
	goto D
h:
	a0 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a0 != 0 {
		goto M
	}
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[a8].(func(*base.Module, int32))(m, l)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto i
M:
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25704416
	a5 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = a5 - a2
	a6 = 25704452
	a7 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = a7 - 1
	goto N
j:
	bb = *(*int32)(unsafe.Add(a, _consts[100]))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 25704416
	bf = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bf - bc
	bg = 25704452
	bh = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = bh - 1
	goto k
}
func Fn21170(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn21098(m, ar, 9282409, b)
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
	bk = Fn19928(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	if bk != 0 {
		goto i
	}
	I = Fn19932(m, bj, r)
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
	Fn21098(m, a6, 9282409, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
	goto f
j:
	Fn21151(m, l0, l1)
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
func Fn21271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn21270(m, l0)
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
	aE = Fn19928(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto x
	}
	y = Fn19930(m, base.I64_extend_i32_s(l)+1)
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
	P = 9357320
A:
	base.MemoryCopy(m, y, P, O)
	g = e
	h = f
	i = x
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	R = Fn21165(m, Q, h, g, i, 0, l0+16)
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
	ac = Fn19937(m, b, 1)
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
	ai = Fn20054(m, b, 1)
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
	am = Fn19937(m, c, 1)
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
	as = Fn20054(m, c, 1)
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
	aw = Fn19937(m, d, 1)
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
	aC = Fn20054(m, d, 1)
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
	aR = Fn21273(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return aR
B:
	S = Fn21272(m, l0)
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
func Fn21792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, e, an, ao, C, ap, aq, ar, as, D, at, au, av, aw, E, ax int32
	var ay, b, az, F, aA, aB, j, aC, k, aD, G, H, I, J, l, K int32
	var L, aE, u, N, aF, v, aG, aH, O, n, g, P, Q, aI, w, R int32
	var S, T, U, V, W, X, Y, d, aJ, o, aK, aL, aM, p, Z, x int32
	var aa, aN, aO, aP, aQ, ab, q, h, aR, aS, ac, r, aT, ad, ae, y int32
	var f, z, i, af, A, ag, ah, s, t, ai, aj, aU, ak, aV, al, aW int32
	var aX, aY, B, aZ, c int32
	am = m.G0
	e = am - 16
	m.G0 = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	ao = an & 235
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	C = l1 + 104
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ap != 0 {
		goto k
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = Fn21543(m, aw, 0, C, e+12, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if E != 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	switch az - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	I = 1
	J = b
p:
	l = I - 1
	K = 47
	L = Fn28014(m, J, K)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aE == K {
		goto q
	}
	u = 0
r:
	if u != 0 {
		I = l
		J = u + 1
		goto p
	}
	N = 0 - l
	if 999 < uint32(N) {
		goto s
	}
	if l != 0 {
		goto t
	}
	if b == 0 {
		goto c
	}
	d = b
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = d
	p = d
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	x = Z & -9
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(x)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if aa != 2 {
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN != 47 {
		goto g
	}
	aO = Z | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(aO)
	c = 0
a:
	m.G0 = e + 16
	return c
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ar = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = D
	at = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[au].(func(*base.Module, int32))(m, at)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1)+100)) = 0
		goto l
	}
b:
	return 0
m:
	Fn21514(m, l0, 8517768, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = E
	goto a
c:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = o
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if aK&1 == o {
		p = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL != 0 {
		p = o
		goto f
	}
	Fn21514(m, l0, 8824388, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = 3
	goto a
o:
	aB = Fn28022(m, b)
	a = m.M
	j = Fn28010(m, b, 47, aB+1)
	a = m.M
	if j == 0 {
		d = b
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[118]))
	k = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 1, 8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = k
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(G)
	if j == b {
		goto v
	}
	H = j - b
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	d = j + 1
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F+b-1))))
	if aA != 47 {
		d = b
		goto d
	}
	goto c
u:
	c = 27
	goto a
v:
	H = G
	goto w
q:
	u = L
	goto r
s:
	c = 3
	goto a
t:
	aF = *(*int32)(unsafe.Add(a, _consts[118]))
	v = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, N, 8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = v
	if v == 0 {
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	O = l
	n = b
	g = aH
y:
	P = 47
	Q = Fn28014(m, n, P)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI == P {
		goto z
	}
	w = 0
A:
	R = w - n
	if R == 0 {
		goto B
	}
	S = R
C:
	T = g + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(T)
	U = v + g&65535<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U))) = n - b
	V = T
D:
	W = 1
	X = w + W
	Y = O + W
	if Y != 0 {
		O = Y
		n = X
		g = V
		goto y
	}
	d = X
	goto d
x:
	c = 27
	goto a
z:
	w = Q
	goto A
B:
	if g&65535 != 0 {
		V = g
		goto D
	}
	S = 1
	goto C
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+440)))
	if aQ&8 == 0 {
		q = 9357320
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if ab != 0 {
		q = ab
		goto h
	}
	c = 0
	goto a
h:
	h = 0
	if aa != 2 {
		goto E
	}
	r = h
F:
	aT = Fn28022(m, q)
	a = m.M
	if aT != r {
		c = h
		goto a
	}
	if b == 0 {
		c = h
		goto a
	}
	if r == 0 {
		goto G
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		goto H
	}
	ae = 1
	y = b + ae
	f = q
	z = r - ae
	i = ad
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != af {
		s = f
		t = i
		goto e
	}
	if af == 0 {
		s = f
		t = i
		goto e
	}
	if z == 0 {
		s = f
		t = i
		goto e
	}
	A = 1
	ag = f + A
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 0 {
		y = y + A
		f = ag
		z = z - A
		i = ah
		goto I
	}
	s = ag
	t = 0
e:
	ai = s
	aj = t
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - aU
K:
	if ak != 0 {
		c = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aV&8 == 0 {
		B = x
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if al != 0 {
		goto L
	}
j:
	Fn21517(m, l0, 8609286, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	B = aY
i:
	aZ = B | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(aZ)
	c = h
	goto a
E:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto M
	}
	ac = 0
N:
	r = aR - ac
	goto F
M:
	aS = Fn28022(m, p)
	a = m.M
	ac = aS
	goto N
G:
	ak = 0
	goto K
H:
	ai = q
	aj = 0
	goto J
L:
	aW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aW <= 0 {
		B = x
		goto i
	}
	goto j
	goto j
}
func Fn21814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, g, R, S, h, p, q, r, s, t, T, u int64
	var U, b, v, V, w, W, x, X, y, Y, Z, aa, ab, ac, ad, ae int32
	var i, z, A, c, e, j, af, B, C, D, E, ag, ah, ai, aj, F int32
	var k, f, ak, al, am, an, l, ao, ap, G, aq, ar, H, as, I, at int32
	var au, av, J, aw, K, ax, ay, az, aA, aB, L, aC, N, n, aD, O int32
	var aE, P, aF, Q, aG, aH, aI, aJ, aK, aL, d int32
	o = 0
	U = m.G0
	b = U - 4176
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if l3 != 0 {
		goto k
	}
	v = base.B2i32(g != o)
l:
	if v == 1 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if aC&2048 != 0 {
		goto n
	}
	N = 8569427
o:
	n = N
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	O = Fn21784(m, l0, l1, n, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if O != 0 {
		d = O
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if P == 35 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aF&8 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Q != 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, _consts[119]))
	if aI <= 0 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9055125
	aJ = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn21526(m, l0, 9006936, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	aL = 35
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aL)
r:
	d = 0
c:
	m.G0 = b + 4176
	return d
k:
	v = base.B2i32(o < g)
	goto l
m:
	if g < 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if ae == 0 {
		goto h
	}
	i = b + 80
	z = 0
	A = 16402
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(z)
	if l0 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if e == 0 {
		goto t
	}
	j = e << 1
u:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j+(c+84)))))
	if A == af {
		goto f
	}
	B = j - 2
	if B != 0 {
		j = B
		goto u
	}
	if 14 < uint32(e) {
		goto f
	}
	C = e
v:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c+C<<(uint(D)%32))+86)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	E = e + D
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(E)
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ai = m.T0[ah].(func(*base.Module, int32, int64, int32) int32)(m, ag, R, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = b + 80
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if k == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 764702 {
		goto g
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if uint32(al) < uint32(k) {
		goto g
	}
	am = k - 1
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(am)
g:
	switch ai {
	case 0:
		goto h
	default:
	case 2:
		goto w
	}
	Fn21514(m, l0, 8701525, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = 31
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	w = Fn21784(m, l0, l1, 8569593, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if x == 27 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if X&8 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	if aa <= 0 {
		goto d
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9102388
	ab = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn21526(m, l0, 9006936, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = 27
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(ad)
	goto r
a:
	return 0
x:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Y <= 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[119]))
	if 0 < Z {
		goto y
	}
	goto d
h:
	H = 8569601
	t = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if t <= 0 {
		n = H
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	u = t - T
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = u
	if 0 < u {
		n = H
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if I != 0 {
		goto z
	}
A:
	Fn21517(m, l0, 8936825, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	Fn21962(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if J == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aw&8 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if K != 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, _consts[119]))
	if az <= 0 {
		goto e
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9065370
	aA = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn21526(m, l0, 9006936, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(L)
	d = L
	goto c
t:
	C = z
	goto v
w:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	h = 0
	p = S
D:
	q = p - h
	if q <= 4096 {
		goto E
	}
	l = 4096
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	G = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+80, 1, l, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if uint32(l) <= uint32(G-1) {
		goto G
	}
	r = h + base.I64_extend_i32_u(G)
	s = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if r < s {
		h = r
		p = s
		goto D
	}
	goto h
E:
	l = base.I32_wrap_i64(q)
	goto F
G:
	Fn21514(m, l0, 8999536, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 31
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if at <= 0 {
		goto j
	}
	goto A
B:
	ax = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ax <= 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[119]))
	if 0 < ay {
		goto C
	}
	goto e
n:
	N = 8569601
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aG <= 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[119]))
	if 0 < aH {
		goto q
	}
	goto b
	goto b
}
func Fn22411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, at, k, d, G, H, l, I, au, av, J, aw, ax, ay, az, aA int32
	var K, L, N, O, P, aB, aC, f, Q, q, g, r, n, s, R, aD int32
	var o, S, T, h, t, U, V, W, e, aE, u, v, X, Y, i, w int32
	var x, aF, Z, y, z, aa, ab, A, ac, B, c, b, ad, ae, af, ag int32
	var ah, C, ai, aG, aH, aI, aJ, aj, ak, aK, D, al, am, an, aL, p int32
	var ao, E, ap, aM, j, aq, aN, aO, aP, aQ, ar, as int32
	F = 0
	at = m.G0
	k = at - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if F < G {
		goto d
	}
	N = G
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if O < P {
		goto f
	}
	p = l0
	ao = N
	E = d
	ap = k
g:
	aM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aM + 1
	j = *(*int32)(unsafe.Add(a, uint32(p)+344))
	if 2 <= ao {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+248))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+240))
	if uint32(aN) < uint32(aO-1) {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aQ
a:
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	ar = ap
	as = 1
j:
	m.G0 = ar + 16
	return as
d:
	H = 0
	l = F
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+l+248)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d+72+au<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, av, J*aw, J, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+k))) = az
	K = H + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if K < L {
		H = K
		l = l + 4
		goto k
	}
	N = L
	goto e
b:
	return 0
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = l0
	Q = P
	q = aB
	g = d
	r = aC
	n = O
	s = k
	R = d + 32
	aD = l0 + 248
l:
	if uint32(r) < uint32(q) {
		goto m
	}
	D = Q
	al = q
n:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	an = n + 1
	if an < D {
		Q = D
		q = al
		r = am
		n = an
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+244))
	p = f
	ao = aL
	E = g
	ap = s
	goto g
m:
	o = r
o:
	S = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if 0 < S {
		goto p
	}
q:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+364))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto r
	}
	aj = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+264))
	if uint32(aj) < uint32(ak) {
		o = aj
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	D = aK
	al = ak
	goto n
p:
	T = 0
	h = T
	t = T
s:
	U = t << 2
	V = *(*int32)(unsafe.Add(a, uint32(aD+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W <= 0 {
		C = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if e <= 0 {
		C = h
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+s)))
	u = 2
	v = 0
	X = 7
	Y = e & X
	i = h
	w = v
	x = R + h<<(uint(u)%32)
t:
	aF = *(*int32)(unsafe.Add(a, uint32(aE+n<<(uint(u)%32)+w<<2)))
	Z = aF + o*e<<(uint(X)%32)
	if Y != 0 {
		goto u
	}
	ac = Z
	B = i
v:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto w
	}
x:
	ag = i + e
	ah = w + 1
	if ah != W {
		i = ag
		w = ah
		x = x + e<<(uint(u)%32)
		goto t
	}
	C = ag
c:
	ai = t + 1
	if ai != S {
		h = C
		t = ai
		goto s
	}
	goto q
u:
	y = x
	z = Z
	aa = 0
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	ab = z + 128
	A = aa - 1
	if v-Y != A {
		y = y + 4
		z = ab
		aa = A
		goto y
	}
	ac = ab
	B = i - A
	goto v
w:
	c = g + B<<2
	b = ac
	ad = B + (v - e)
z:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = b + 896
	*(*int32)(unsafe.Add(a, uint32(c+56))) = b + 768
	*(*int32)(unsafe.Add(a, uint32(c+52))) = b + 640
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b + 512
	*(*int32)(unsafe.Add(a, uint32(c+44))) = b + 384
	*(*int32)(unsafe.Add(a, uint32(c+40))) = b + 256
	*(*int32)(unsafe.Add(a, uint32(c+36))) = b + 128
	ae = c + 32
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	af = ad + 8
	if i != af {
		c = ae
		b = b + 1024
		ad = af
		goto z
	}
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	ar = s
	as = 0
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 1
	goto a
i:
	aP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aP
	goto a
}
func Fn22500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, aF, aG, aH, L, N, n, c, b, O, P, Q, d, R, S, h int32
	var aI, T, aJ, aK, U, aL, aM, V, aN, aO, W, aP, o, X, p, Y int32
	var aQ, Z, aR, aa, aS, ab, e, f, ac, q, i, ad, ae, af, r, ag int32
	var s, t, u, aT, v, aU, ah, ai, aV, aW, aX, aj, aY, w, x, y int32
	var z, A, B, j, C, D, E, ak, F, al, G, am, g, H, aZ, a0 int32
	var a1, I, a2, an, ao, ap, a3, a4, J, k, aq, ar, as, at, au, K int32
	var av, aw, a5, a6, ax, ay, a7, a8, a9, az, aA, aB, ba, aC, aD, bb int32
	var aE, bc int32
	l = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if aH != 0 {
		goto c
	}
	L = 3
d:
	N = aF << (uint(L) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if n < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = N - c
	if b <= 0 {
		goto a
	}
	O = n + 2
	P = 3
	Q = O & P
	if uint32(P) <= uint32(n+1) {
		goto e
	}
	X = l
f:
	p = X<<2 + l2 - 4
	Y = Q
g:
	if b != 0 {
		goto h
	}
i:
	aa = Y - 1
	if aa != 0 {
		p = p + 4
		Y = aa
		goto g
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS <= 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	e = ab << 6
	f = 65536 - ab<<9
	ac = N - 2
	if ac != 0 {
		goto j
	}
	J = l3
	k = l2 - 4
	aq = 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	at = 4
	au = k + at
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ax = a5 + a6
	ay = ax + av
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	az = a7 + (a8 + a9)
	aA = 32768
	aB = 16
	ba = int32(uint32(f*av+(ay+ax+az)*e+aA) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ba)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	aD = 1
	bb = int32(uint32(f*aC+(az<<(uint(aD)%32)+ay-aC)*e+aA) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(bb)
	aE = aq + aD
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aE < bc {
		J = J + at
		k = au
		aq = aE
		goto k
	}
b:
	return
c:
	L = l
	goto d
e:
	d = l2 - 4
	R = l
l:
	S = 0
	h = base.B2i32(b == S)
	if h == S {
		goto m
	}
n:
	if h == 0 {
		goto o
	}
p:
	if h == 0 {
		goto q
	}
r:
	if h == 0 {
		goto s
	}
t:
	o = R + 4
	if O&-4 != o {
		d = d + 16
		R = o
		goto l
	}
	if Q == 0 {
		goto a
	}
	X = o
	goto f
m:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aI + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	base.MemoryFill(m, T, aJ, b)
	goto n
o:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = aK + c
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	base.MemoryFill(m, U, aL, b)
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aM + c
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	base.MemoryFill(m, V, aN, b)
	goto r
s:
	aO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = aO + c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	base.MemoryFill(m, W, aP, b)
	goto t
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aQ + c
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Z-1))))
	base.MemoryFill(m, Z, aR, b)
	goto i
j:
	q = 0
u:
	i = 2
	ad = q << (uint(i) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(l3+ad)))
	af = l2 + ad
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = 1
	t = q + s
	u = *(*int32)(unsafe.Add(a, uint32(l2+t<<(uint(i)%32))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = *(*int32)(unsafe.Add(a, uint32(af-4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = aT + aU
	ai = ah + ag
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aj = aV + (aW + aX)
	aY = int32(uint32(f*ag+(ai+ah+aj)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aY)
	x = r + s
	z = ae + s
	B = v + i
	C = aj
	E = u + i
	F = ac
	G = ai
	w = x
	y = z
	A = B
	j = C
	D = E
	ak = F
	al = G
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = 1
	H = w + g
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	I = aZ + (a0 + a1)
	a2 = int32(uint32(f*am+(al+j-am+I)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a2)
	an = y + g
	ao = ak - g
	if ao != 0 {
		x = H
		z = an
		B = A + g
		C = I
		E = D + g
		F = ao
		G = j
		w = x
		y = z
		A = B
		j = C
		D = E
		ak = F
		al = G
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a3 = int32(uint32(f*ap+(I<<1+j-ap)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < a4 {
		q = t
		goto u
	}
	goto b
	goto b
}
func Fn24135(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn24181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, i, P, b, Q, R, j, g, S, k, T, v, w, U, l, V int32
	var W, h, X, Y, Z, n, x, aa, y, ab, ac, o, ad, p, z, q int32
	var d, A, ae, B, af, C, r, ag, s, D, E, ah, F, ai, aj, G int32
	var ak, H, e, al, I, J, am, c, an, ao, f, ap, aq, K, ar, as int32
	var L, at, au, av, N, aw, ax, ay, t, u, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL int32
	_, _, _ = V, X, aK
	O = m.G0
	i = O + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23923052
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P <= 0 {
		goto h
	}
i:
	m.G0 = i - -64
	return l0
h:
	b = Fn26707(m, i, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if j < 0 {
		goto j
	}
	g = j >> 5
k:
	if 2 <= g {
		goto l
	}
	if g == 0 {
		goto f
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
b:
	aK = Fn26714(m, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto i
	}
a:
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto n
	}
	x = n >> 5
o:
	if x == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto q
	}
	y = aa
r:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	switch ab - 35 {
	case 0, 13:
		goto s
	default:
	case 2:
		goto t
	case 27:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
j:
	g = R
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if j&2 != 0 {
		goto v
	}
	k = S
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	v = 1
	w = g - v
	U = int32(*(*uint16)(unsafe.Add(a, uint32(k+w<<(uint(v)%32)))))
	if T != U {
		goto m
	}
	l = 0
	V = Fn26711(m, b, w, 1, l, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	X = Fn26711(m, b, h, 1, h, h, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
v:
	k = l3 + 6
	goto w
n:
	x = Z
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	I = *(*int32)(unsafe.Add(a, uint32(al)+168))
	if I == 0 {
		goto x
	}
	J = Fn25472(m, 116)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J == 0 {
		goto y
	}
	c = Fn23112(m, J, 0, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ao {
		goto d
	}
	f = Fn25472(m, 2436)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto z
	}
	K = Fn23097(m, f, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if as <= 0 {
		goto A
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if L != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	if f == N {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32))(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	o = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < ad {
		e = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if p == 0 {
		e = o
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto b
q:
	y = b + 6
	goto r
F:
	q = p + 4
	d = z
H:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if A&1 != 0 {
		goto I
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if B&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = base.I32_extend16_s(A)
	if C < 0 {
		goto J
	}
	r = C >> 5
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = base.I32_extend16_s(B)
	if s < 0 {
		goto L
	}
	D = s >> 5
M:
	if r != D {
		goto e
	}
	E = d + 4
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s&2 != 0 {
		goto N
	}
	F = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if aj&2 != 0 {
		goto P
	}
	G = ai
Q:
	ak = Fn28009(m, G, F, r<<1)
	a = m.M
	if ak == 0 {
		e = d
		goto c
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H != 0 {
		q = q + 4
		d = H
		goto H
	}
	goto G
I:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ae&1 == 0 {
		goto e
	}
	e = d
	goto c
J:
	r = af
	goto K
L:
	D = ag
	goto M
N:
	F = b + 6
	goto O
P:
	G = d + 10
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
d:
	goto D
A:
	t = *(*int32)(unsafe.Add(a, uint32(c)+112))
	u = *(*int32)(unsafe.Add(a, uint32(t)+744))
	if u == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, u)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aC {
		goto S
	}
T:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Fn23870(m, b, aD+8, 1, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
S:
	Fn23113(m, c, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
B:
	at = Fn23114(m, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn24939(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
R:
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = K
	goto T
E:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32))(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24309316
	if l2|l3 != 0 {
		goto k
	}
l:
	if l0 == 0 {
		goto e
	}
	c = Fn12170(m, l0, 23917656, 23894368, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	d = Fn12170(m, l0, 23917656, 23935392, 0)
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
	aU = Fn26714(m, b+88)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = l
	goto j
k:
	Fn26748(m, b+88, l2, l3)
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
	Fn26696(m, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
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
	Fn26754(m, b+24, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26722(m, b+88, b+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26714(m, b+24)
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
	ac = Fn26722(m, b+88, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26714(m, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
A:
	X = Fn23154(m, c, b+88)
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
	Fn26696(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
I:
	m.G0 = g + 16
	goto b
y:
	R = Fn23152(m, c, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	v = 1
	Fn23655(m, u+752, v, v, t, g+12)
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
	aD = Fn26753(m, b+88, b+24, A, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn26714(m, b+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aH)
	aI = Fn26695(m, b+88, b+24, 0, 1)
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
	as = Fn26722(m, b+88, b+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26714(m, b+24)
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
	Fn23655(m, F+752, 1, G, E, h+12)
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
	Fn26969(m, f, s, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	k = aR
d:
	aS = Fn26973(m, k, l3, e, l4)
	a = m.M
	I = aS
	goto s
M:
	s = b + 94
	goto N
}
func Fn25831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ao, bo, b, ap, bp, H, bq, aq, ar, as, at, y, I, aa, au, ab int32
	var g, J, K, br, av, aw, ax, ay, u, az, ac, ad, L, bs, ae, af int32
	var aA, ag, c, v, bt, l, bu, bv, bw, aB, aC, aD, bx, aE, N, O int32
	var e, f, aF, aG, aH, d, by, aI, aJ, k, bz, bA, bB, aK, aL, aM int32
	var bC, z, A, ah, aN, aO, P, aP, n, aQ, bD, aR, aS, aT, aU, B int32
	var aV, ai, C, bE, aW, aX, aY, aZ, o, bF, p, bG, bH, bI, a0, a1 int32
	var a2, bJ, D, a3, Q, R, a4, bK, q, h, S, a5, a6, a7, E, T int32
	var U, aj, V, ak, al, a8, w, W, X, Y, bL, a9, ba, bb, bc, x int32
	var bd, am, be, bf, bM, bg, F, r, bN, bh, bi, bj, s, bO, t, bP int32
	var bQ, bR, bk, bl, bm, bS, G, an, Z, bn, bT, i, j, bU, bV int32
	var bW, bX, bY int64
	_ = bU
	ao = 0
	bo = m.G0
	b = bo - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	bW = Fn26985(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	H = Fn26982(m, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if H < 0 {
		i = 0
		j = ao
		goto a
	}
	aq = base.I32_wrap_i64(bW)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar&2130706432 != 16777216 {
		goto t
	}
	switch H - 8204 {
	case 0:
		goto u
	case 1:
		y = 255
		goto j
	default:
	}
	as = H - ar&2097151
	if 253 < uint32(as) {
		goto v
	}
	at = as
w:
	y = at
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	I = int32(uint32(y)>>23)&256 + y
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 16 <= uint32(ab) {
		goto x
	}
	ad = ab
	L = au
y:
	if ad != 0 {
		goto z
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ae = bs
	af = L + 1
A:
	aA = ae + 1
	if 5 <= ae {
		goto B
	}
	aF = aA
	aG = af
C:
	aH = aF + 1
	d = aG
D:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by == I {
		goto E
	}
	aO = d + 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(P) < 162 {
		n = aO
		goto k
	}
	if uint32(P) <= 215 {
		n = d + 3
		goto k
	}
	if uint32(P) <= 251 {
		n = d + 4
		goto k
	}
	aP = 1
	n = aO + int32(uint32(P)>>(uint(aP)%32))&aP + 3
k:
	aQ = aH - 1
	if 2 < aQ {
		aH = aQ
		d = n
		goto D
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bD == I {
		goto F
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = aT
G:
	B = aU
e:
	C = B
q:
	bX = Fn26985(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	aW = base.I32_wrap_i64(bX) - aq
	if C <= 1 {
		goto H
	}
	if l3 <= 0 {
		goto I
	}
	if l6 != 0 {
		goto J
	}
K:
	if l4 != 0 {
		goto L
	}
M:
	a3 = 1
	if l5 == 0 {
		Q = a3
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	Q = a3
r:
	if C == 2 {
		i = Q
		j = 1
		goto a
	}
	R = Q
N:
	if l2 <= aW {
		goto O
	}
	a4 = Fn26982(m, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	if a4 < 0 {
		goto P
	}
	q = 2
	h = R
	S = a4
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5&2130706432 != 16777216 {
		goto R
	}
	switch S - 8204 {
	case 0:
		goto S
	case 1:
		E = 255
		goto l
	default:
	}
	a6 = S - a5&2097151
	if 253 < uint32(a6) {
		goto T
	}
	a7 = a6
U:
	E = a7
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto V
	}
	U = T + 1
	aj = int32(uint32(E)>>23)&256 + E
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= ak {
		goto W
	}
	if 16 <= uint32(V) {
		goto X
	}
	be = V
	bf = U
Y:
	bM = Fn25425(m, b, bf, be, aj)
	a = m.M
	r = bM
f:
	bY = Fn26985(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bh = base.I32_wrap_i64(bY) - aq
	if 2 <= r {
		goto Z
	}
	if r == 0 {
		i = h
		j = q
		goto a
	}
	Z = h
aa:
	if l2 <= bh {
		i = Z
		j = q
		goto a
	}
	bn = Fn26982(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if 0 <= bn {
		q = q + 1
		h = Z
		S = bn
		goto Q
	}
	i = Z
	j = q
a:
	if l7 != 0 {
		goto ab
	}
ac:
	bU = Fn23438(m, b)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		m.G0 = b + 16
		return i
	}
c:
	return 0
t:
	y = H
	goto j
u:
	y = 254
	goto j
v:
	at = -1
	goto w
m:
	C = ai
	goto q
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	ai = aV
	goto m
x:
	g = ab
	J = au
	K = aa
ad:
	if uint32(g) <= 31 {
		goto ae
	}
	if g&1 != 0 {
		goto s
	}
	if uint32(g) < 162 {
		u = J
		goto n
	}
	if uint32(g) <= 215 {
		u = K + 2
		goto n
	}
	if uint32(g) <= 251 {
		u = K + 3
		goto n
	}
	ay = 1
	u = J + int32(uint32(g)>>(uint(ay)%32))&ay + 3
n:
	az = u + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 16 <= uint32(ac) {
		g = ac
		J = az
		K = u
		goto ad
	}
	ad = ac
	L = az
	goto y
ae:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if I != br {
		goto s
	}
	av = K + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g - 17
	aw = 1
	if g != 16 {
		ai = aw
		goto m
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(ax) < 32 {
		ai = aw
		goto m
	}
	C = ax&1 ^ 3
	goto q
z:
	ae = ad
	af = L
	goto A
B:
	ag = aA
	c = af
af:
	v = int32(uint32(ag) >> 1)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I < bt {
		goto ag
	}
	aE = c + 2
	N = ag - v
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(O) < 192 {
		e = N
		f = aE
		goto b
	}
	if uint32(O) <= 239 {
		e = N
		f = c + 3
		goto b
	}
	if uint32(O) <= 253 {
		e = N
		f = c + 4
		goto b
	}
	e = N
	f = aE + O&1 + 3
b:
	if 5 < e {
		ag = e
		c = f
		goto af
	}
	aF = e
	aG = f
	goto C
ag:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(l) < 192 {
		goto ah
	}
	if uint32(l) <= 239 {
		goto ai
	}
	if uint32(l) <= 253 {
		goto aj
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if l == 254 {
		e = v
		f = c + 5 + (aC<<8 | aD<<16 | aB)
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = v
	f = c + 6 + (bx | (aC<<16 | aD<<24 | aB<<8))
	goto b
ah:
	e = v
	f = c + 2 + l
	goto b
ai:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = v
	f = bu | l<<8 + c - 49149
	goto b
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = v
	f = bv | (l<<16 | bw<<8) + c - 15728636
	goto b
E:
	aI = 1
	aJ = d + aI
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if k&aI != 0 {
		goto ak
	}
	if uint32(k) <= 161 {
		goto al
	}
	if uint32(k) <= 215 {
		goto am
	}
	if uint32(k) <= 251 {
		goto an
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if k == 252 {
		goto ao
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	z = bC | (aL<<16 | aM<<24 | aK<<8)
	A = d + 6
g:
	ah = z + A
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32(aN) < 32 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	B = aN&1 ^ 3
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	B = 2
	goto e
al:
	z = int32(uint32(k)>>1) - 16
	A = d + 2
	goto g
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	z = bz + k<<7 - 20736
	A = d + 3
	goto g
an:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	z = bA | (k<<15 + bB<<8) - 7077888
	A = d + 4
	goto g
ao:
	z = aL<<8 | aM<<16 | aK
	A = d + 5
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	B = 1
	goto e
F:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32(aS) < 32 {
		aU = aR
		goto G
	}
	B = aS&1 ^ 3
	goto e
H:
	aX = 0
	if C != 0 {
		R = aX
		goto N
	}
	i = aX
	j = 1
	goto a
I:
	Q = 0
	goto r
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = 1
	o = aY + aZ
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	p = int32(uint32(bF) >> (uint(aZ) % 32))
	if p <= 80 {
		goto aq
	}
	if uint32(p) <= 107 {
		goto ar
	}
	if uint32(p) <= 125 {
		goto as
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == 126 {
		goto at
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	D = bJ | (a1<<16 | a2<<24 | a0<<8)
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = D
	goto K
aq:
	D = p - 16
	goto h
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = bG | p<<8 - 20736
	goto h
as:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = bH | (p<<16 | bI<<8) - 7077888
	goto h
at:
	D = a1<<8 | a2<<16 | a0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aW
	goto M
O:
	i = R
	j = 1
	goto a
P:
	i = R
	j = 1
	goto a
R:
	E = S
	goto l
S:
	E = 254
	goto l
T:
	a7 = -1
	goto U
V:
	r = 0
	goto f
d:
	r = F
	goto f
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	F = bg
	goto d
W:
	if V != aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak - al
	if ak != 0 {
		F = al
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(a8) < 32 {
		F = al
		goto d
	}
	r = a8&1 ^ 3
	goto f
X:
	w = V
	W = T
	X = U
au:
	Y = w & 255
	if uint32(Y) <= 31 {
		goto av
	}
	if w&1 != 0 {
		goto o
	}
	if uint32(Y) < 162 {
		x = X
		goto p
	}
	if uint32(Y) <= 215 {
		x = W + 2
		goto p
	}
	if uint32(Y) <= 251 {
		x = W + 3
		goto p
	}
	bc = 1
	x = X + int32(uint32(w)>>(uint(bc)%32))&bc + 3
p:
	bd = x + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 16 <= uint32(am) {
		w = am
		W = x
		X = bd
		goto au
	}
	be = am
	bf = bd
	goto Y
av:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aj != bL {
		goto o
	}
	a9 = W + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w - 17
	ba = 1
	if w&255 != 16 {
		F = ba
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32(bb) < 32 {
		F = ba
		goto d
	}
	r = bb&1 ^ 3
	goto f
Z:
	if h < l3 {
		goto aw
	}
	an = h
ax:
	if r != 2 {
		Z = an
		goto aa
	}
	i = an
	j = q
	goto a
aw:
	if l6 != 0 {
		goto ay
	}
az:
	if l4 != 0 {
		goto aA
	}
aB:
	if l5 != 0 {
		goto aC
	}
aD:
	an = h + 1
	goto ax
ay:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = 1
	s = bi + bj
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	t = int32(uint32(bO) >> (uint(bj) % 32))
	if t <= 80 {
		goto aE
	}
	if uint32(t) <= 107 {
		goto aF
	}
	if uint32(t) <= 125 {
		goto aG
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 126 {
		goto aH
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	G = bS | (bl<<16 | bm<<24 | bk<<8)
i:
	*(*int32)(unsafe.Add(a, uint32(l6+h<<2))) = G
	goto az
aE:
	G = t - 16
	goto i
aF:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = bP | t<<8 - 20736
	goto i
aG:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = bQ | (t<<16 | bR<<8) - 7077888
	goto i
aH:
	G = bl<<8 | bm<<16 | bk
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(l4+h<<2))) = bh
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l5+h<<2))) = q
	goto aD
ab:
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	goto ac
}
func Fn26021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, ae, b, af, C, u, ag, e, ah, ai, c, aj, ak, D, al, E int32
	var F, am, an, f, g, i, h, o, G, d, H, p, I, v, J, ao int32
	var K, L, ap, N, w, aq, O, ar, P, x, y, z, A, Q, R, S int32
	var q, T, as, at, U, j, k, l, au, av, aw, ax, ay, V, W, X int32
	var Y, Z, B, aa, n, r, az, ab, ac, aA, s, ad, aB int32
	_, _, _, _ = am, as, av, ax
	t = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < af {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	u = base.I32_extend16_s(C)
	if C&17 != 0 {
		e = 0
		goto e
	}
	if u&2 != 0 {
		e = l1 + 6
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = ag
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ai)
	c = l0 + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&1 != 0 {
		goto l
	}
m:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if E < D {
		goto n
	}
	F = E >> 5
o:
	am = Fn26711(m, c, D, F, b+8, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if u < 0 {
		goto p
	}
	f = u >> 5
q:
	if f <= 0 {
		goto r
	}
	g = 0
	i = t
	h = t
	o = -1
s:
	G = 1
	d = g + G
	H = g << (uint(G) % 32)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	if p == 39 {
		goto t
	}
	if i&255 != 0 {
		j = d
		k = p
		l = i
		goto b
	}
	if p != 123 {
		j = d
		k = p
		l = i
		goto b
	}
	if 0 < h {
		goto u
	}
	N = h
v:
	w = g + 2
	if f <= w {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	O = aq - 48
	if 9 < uint32(O&65535) {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+w<<1))))
	if ar == 125 {
		S = g
		q = O
		goto w
	}
f:
	if f <= d {
		goto g
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	if 8 < uint32((P-49)&65535) {
		goto g
	}
	if w == f {
		goto d
	}
	x = H + (e + 4)
	y = g
	z = P - 48
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32((A-48)&65535) <= 9 {
		goto y
	}
	if A != 125 {
		goto d
	}
	S = y
	q = z
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(q)
	T = 0
	as = Fn26695(m, c, b+10, T, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o < q {
		goto z
	}
	U = o
A:
	B = S + 3
	aa = T
	n = N
	r = U
B:
	if B < f {
		g = B
		i = aa
		h = n
		o = r
		goto s
	}
	if n <= 0 {
		s = r
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if ab < 0 {
		goto C
	}
	ac = ab >> 5
D:
	Fn26749(m, c, n^-1+ac, (n+256)&65535)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = r
h:
	if s < l3 {
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	m.G0 = b + 16
	return
l:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ak)
	goto m
n:
	F = al
	goto o
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
F:
	Fn26749(m, c, 0, ad)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
p:
	f = ah
	goto q
r:
	s = -1
	goto h
j:
	B = X
	aa = Y
	n = Z
	r = o
	goto B
b:
	if h == 0 {
		goto G
	}
H:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(k)
	ax = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = h + 1
	if V != 65279 {
		goto I
	}
	W = 0
J:
	X = j
	Y = l
	Z = W
	goto j
K:
	j = g + 2
	k = v
	l = 1
	goto b
t:
	if f <= d {
		v = 39
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	if I != 39 {
		v = I
		goto k
	}
	j = g + 2
	k = 39
	l = i
	goto b
k:
	J = 0
	if i&255 != 0 {
		X = d
		Y = J
		Z = h
		goto j
	}
	switch v - 123 {
	case 0, 2:
		goto K
	default:
		j = d
		k = 39
		l = J
		goto b
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if K < 0 {
		goto L
	}
	L = K >> 5
M:
	Fn26749(m, c, h^-1+L, (h+256)&65535)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	goto v
L:
	L = ao
	goto M
y:
	Q = z*10 + A - 48
	if 255 < uint32(Q) {
		goto d
	}
	R = y + 1
	if R != f-2 {
		x = x + 2
		y = R
		z = Q
		goto x
	}
	goto d
z:
	U = q
	goto A
G:
	au = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(au)
	av = Fn26695(m, c, b+12, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	W = V
	goto J
C:
	ac = az
	goto D
E:
	ad = s + 1
	if l2 <= ad {
		goto F
	}
	goto i
	goto i
}
func Fn26654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, j, o, az, q, r, aA, s, I, d, J, K, L int32
	var f, N, aB, k, i, aC, O, P, aD, t, u, aE, v, Q, e, R int32
	var S, T, g, U, l, w, x, aF, V, aG, W, X, y, Y, z, aH int32
	var Z, aa, aI, ab, A, n, B, c, C, aJ, D, ac, aK, ad, ae, af int32
	var aL, aM, aN, E, aO, aP, ag, ah, aQ, aR, aS, aT, ai, aj, ak, aU int32
	var aV, p, aW, aX, aY, aZ, al, am, a0, a1, an, a2, a3, a4, a5, a6 int32
	var ao, a7, ap, F, a8, aq, a9, ar, as, G, ba, at, au, bb, av, H int32
	var bc, bd, be, bf, bg, bh, bi, h int32
	_, _, _, _, _, _, _ = aM, aX, a0, a5, bd, bf, bh
	aw = m.G0
	b = aw - 80
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		h = -1
		goto b
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if O < 0 {
		goto l
	}
	P = O >> 5
m:
	if P <= k {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if t < 0 {
		goto o
	}
	u = t >> 5
p:
	if uint32(u) <= uint32(k) {
		g = 65535
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t&2 != 0 {
		goto q
	}
	v = aE
r:
	Q = v + k<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if e&63488 != 55296 {
		g = e
		goto c
	}
	if e&1024 == 0 {
		goto s
	}
	if k <= 0 {
		g = e
		goto c
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if T&64512 != 55296 {
		g = e
		goto c
	}
	g = e + T<<10 - 56613888
c:
	U = g
t:
	l = U
u:
	if uint32(l) < 65536 {
		goto v
	}
	w = 2
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		y = l
		Y = w
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = aF + w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if W < 0 {
		goto x
	}
	X = W >> 5
y:
	if V != X {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	n = l
i:
	if n != 36 {
		c = n
		goto e
	}
	if l1&1 == 0 {
		c = n
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto z
	}
	c = 36
e:
	if l1&4 != 0 {
		goto A
	}
B:
	if c != 92 {
		h = c
		goto b
	}
	if l1&2 == 0 {
		h = 92
		goto b
	}
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == ad {
		goto C
	}
	af = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = Fn26751(m, b+16, af, af, ae, aL, 12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	ao = Fn26724(m, b+16, b+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+4))
	at = ba + ap
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(au)+4)))
	if av < 0 {
		goto F
	}
	H = av >> 5
G:
	if at <= H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
f:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bc)
	if ao < 0 {
		goto H
	}
	bf = Fn26714(m, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	h = ao
b:
	m.G0 = b + 80
	return h
I:
	bh = Fn26714(m, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	h = 36
	goto b
C:
	an = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = Fn26751(m, b+16, an, an, a2, a4, 12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if ag < 0 {
		goto J
	}
	ah = ag >> 5
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32))(m, b+16, B, E, aO, ah)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if ai < 0 {
		goto L
	}
	aj = ai >> 5
M:
	if aj == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	p = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ak, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	if p == 0 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if al < 0 {
		goto O
	}
	am = al >> 5
P:
	if am == 0 {
		goto Q
	}
R:
	a0 = Fn26714(m, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = aH + Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(aa)+4)))
	if ab < 0 {
		goto S
	}
	A = ab >> 5
T:
	if Z <= A {
		n = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	n = y
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if q < 0 {
		goto U
	}
	r = q >> 5
V:
	if uint32(r) <= uint32(o) {
		f = 65535
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if q&2 != 0 {
		goto W
	}
	s = aA
X:
	I = s + o<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if d&63488 != 55296 {
		f = d
		goto d
	}
	if d&1024 == 0 {
		goto Y
	}
	if o <= 0 {
		f = d
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if L&64512 != 55296 {
		f = d
		goto d
	}
	f = d + L<<10 - 56613888
d:
	N = f
Z:
	l = N
	goto u
U:
	r = az
	goto V
W:
	s = j + 6
	goto X
Y:
	J = o + 1
	if J == r {
		f = d
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(s+J<<1))))
	if K&64512 != 56320 {
		f = d
		goto d
	}
	N = d<<10 + K - 56613888
	goto Z
l:
	P = aC
	goto m
n:
	y = -1
	Y = 2
	goto h
o:
	u = aD
	goto p
q:
	v = i + 6
	goto r
s:
	R = k + 1
	if R == u {
		g = e
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(v+R<<1))))
	if S&64512 != 56320 {
		g = e
		goto c
	}
	U = e<<10 + S - 56613888
	goto t
v:
	w = 1
	goto w
x:
	X = aG
	goto y
S:
	A = aI
	goto T
A:
	C = 0
	if c < C {
		D = C
		goto j
	}
	if uint32(c) <= 255 {
		goto aa
	}
	if 27 < uint32(c-8206) {
		D = C
		goto j
	}
	D = base.B2i32(uint32(c-8232) < 4294967272)
j:
	ac = D
ab:
	if ac != 0 {
		goto g
	}
	goto B
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	ac = int32(uint32(aJ)>>2) & 1
	goto ab
a:
	return 0
J:
	ah = aP
	goto K
L:
	aj = aT
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65554
	aX = Fn26714(m, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = -1
	goto b
O:
	am = aZ
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto R
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = a8 + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if ar < 0 {
		goto ac
	}
	as = ar >> 5
ad:
	if aq != as {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
ac:
	as = a9
	goto ad
F:
	H = bb
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65540
	bd = Fn26714(m, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = -1
	goto b
}
func Fn27003(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, aT, h, aU, p, k, ab, u, ac, v, ad, ae, af, i, l, ag int32
	var w, ah, x, ai, aj, ak, j, y, e, b, al, D, J, n, o, am int32
	var K, c, an, aV, ao, L, aW, ap, N, aX, aq, ar, as, aY, O, aZ int32
	var at, a0, au, f, P, Q, z, a1, av, a2, a3, r, aw, E, s, t int32
	var A, R, S, ax, ay, T, q, d, az, a4, aA, U, a5, aB, V, a6 int32
	var aC, aD, aE, a7, W, a8, aF, a9, aG, g, X, Y, aH, aI, ba, Z int32
	var aa, aJ, B, aK, aL, aM, aN, bb, F int32
	var G, aO, aP, H, aQ, aR, I, aS int64
	_ = bb
	C = 0
	aT = m.G0
	h = aT - 16
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C < aU {
		F = C
		goto g
	}
	if 0 <= l4 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	F = C
g:
	m.G0 = h + 16
	return F
j:
	G = int64(*(*int32)(unsafe.Add(a, uint32(l0)+88)))
	if l1 < G {
		goto n
	}
	aO = G
o:
	aP = 0
	if aP <= l1 {
		goto p
	}
	H = aP
q:
	if l2 < G {
		goto r
	}
	aQ = G
s:
	aR = 0
	if aR <= l2 {
		goto t
	}
	I = aR
u:
	if I < H {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = base.I32_wrap_i64(H)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aS <= H {
		goto w
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k+p))))
	if 0 <= ab {
		goto x
	}
	if uint32((ab+62)&255) < 51 {
		goto y
	}
	if k == 0 {
		goto z
	}
	u = k - 1
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p+u))))
	if 0 <= ac {
		i = u
		goto c
	}
	if uint32((ac+62)&255) < 51 {
		i = u
		goto c
	}
	if u == 0 {
		i = u
		goto c
	}
	v = k - 2
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p+v))))
	if 0 <= ad {
		i = v
		goto c
	}
	if v != 0 {
		goto A
	}
	ae = v
B:
	if uint32((ad+62)&255) < 51 {
		goto C
	}
	af = ae
D:
	i = af
c:
	l = base.I32_wrap_i64(I)
	if aS <= I {
		goto E
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l+p))))
	if 0 <= ag {
		goto F
	}
	if uint32((ag+62)&255) < 51 {
		goto G
	}
	if l == 0 {
		goto H
	}
	w = l - 1
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p+w))))
	if 0 <= ah {
		j = w
		goto d
	}
	if uint32((ah+62)&255) < 51 {
		j = w
		goto d
	}
	if w == 0 {
		j = w
		goto d
	}
	x = l - 2
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p+x))))
	if 0 <= ai {
		j = x
		goto d
	}
	if x != 0 {
		goto I
	}
	aj = x
J:
	if uint32((ai+62)&255) < 51 {
		goto K
	}
	ak = aj
L:
	j = ak
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	e = i + p
	b = j - i
	if b <= y {
		goto M
	}
	al = 0
	if l3 != 0 {
		goto N
	}
	D = al
O:
	if uint32(D) <= uint32(l3) {
		s = y
		t = al
		A = l3
		goto e
	}
	J = y
	n = l3
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	am = base.I32_extend8_s(o)
	if 0 <= am {
		goto Q
	}
	K = h + 12
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	if 244 < o {
		f = c
		goto a
	}
	if b == c {
		f = c
		goto a
	}
	if 240 <= o {
		goto R
	}
	if 224 <= o {
		goto S
	}
	if o < 194 {
		f = c
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	au = (a0 ^ -128) & 255
	if 63 < uint32(au) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c + 1
	z = o<<6 + au - 12288
T:
	if uint32(z) <= 65535 {
		goto U
	}
	a1 = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a1)
	av = n + 2
	if uint32(D) <= uint32(av) {
		goto V
	}
	a3 = z&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(a3)
	r = n + 4
k:
	aw = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b <= E {
		s = E
		t = aw
		A = r
		goto e
	}
	if uint32(r) < uint32(D) {
		J = E
		n = r
		goto P
	}
	s = E
	t = aw
	A = r
e:
	if s < b {
		goto W
	}
	aJ = t
X:
	B = aJ + (A-l3)>>1
	if l5 == 0 {
		goto f
	}
	if B < 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aK {
		goto f
	}
	if B < l4 {
		goto Y
	}
	if l4 == B {
		goto Z
	}
	aM = 15
aa:
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN
f:
	bb = Fn27002(m, l0, base.I64_extend_i32_s(j), 1)
	a = m.M
	F = B
	goto g
l:
	if l3 != 0 {
		goto j
	}
	if l4 == 0 {
		goto j
	}
	goto m
n:
	aO = l1
	goto o
p:
	H = aO
	goto q
r:
	aQ = l2
	goto s
t:
	I = aQ
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	F = C
	goto g
w:
	i = k
	goto c
x:
	i = k
	goto c
y:
	i = k
	goto c
z:
	i = k
	goto c
A:
	ae = k - 3
	goto B
C:
	af = v
	goto D
E:
	j = l
	goto d
F:
	j = l
	goto d
G:
	j = l
	goto d
H:
	j = l
	goto d
I:
	aj = l - 3
	goto J
K:
	ak = x
	goto L
M:
	s = y
	t = 0
	A = l3
	goto e
N:
	D = l3 + l4<<1
	goto O
Q:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(am)
	r = n + 2
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	z = P
	goto T
ac:
	P = 65533
	Q = f
	goto h
a:
	goto ac
R:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>4))+uint32(_consts[122]))))
	ao = o & 7
	if int32(uint32(aV)>>(uint(ao)%32))&1 == 0 {
		f = c
		goto a
	}
	L = c + 1
	if b == L {
		goto ad
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	ap = aW ^ 128
	if 63 < uint32(ap) {
		f = L
		goto a
	}
	N = c + 2
	if b == N {
		f = b
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(N+e))))
	aq = (aX ^ -128) & 255
	if 63 < uint32(aq) {
		f = N
		goto a
	}
	P = ap<<6 | aq | (an<<12&258048 | ao<<18)
	Q = c + 3
	goto h
ad:
	f = b
	goto a
S:
	ar = o & 15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[123]))))
	if int32(uint32(aY)>>(uint(int32(uint32(as)>>5))%32))&1 == 0 {
		f = c
		goto a
	}
	O = c + 1
	if O == b {
		f = b
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+e))))
	at = (aZ ^ -128) & 255
	if 63 < uint32(at) {
		f = O
		goto a
	}
	P = as<<6&4032 | ar<<12 | at
	Q = c + 2
	goto h
U:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(z)
	r = n + 2
	goto k
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = a2
	t = 1
	A = av
	goto e
W:
	R = s
	S = t
ae:
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	ay = int32(*(*int8)(unsafe.Add(a, uint32(R+e))))
	if 0 <= ay {
		goto af
	}
	T = h + 12
	q = ay & 255
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	if 244 < q {
		g = d
		goto b
	}
	if b == d {
		g = d
		goto b
	}
	if 240 <= q {
		goto ag
	}
	if 224 <= q {
		goto ah
	}
	if q < 194 {
		g = d
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	aG = (a9 ^ -128) & 255
	if 63 < uint32(aG) {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = d + 1
	aH = q<<6 + aG - 12288
ai:
	if uint32(aH) < 65536 {
		goto aj
	}
	aI = 2
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = aI + S
	aa = ba
al:
	if aa < b {
		R = aa
		S = Z
		goto ae
	}
	aJ = Z
	goto X
af:
	Z = S + 1
	aa = ax
	goto al
i:
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	aH = X
	goto ai
am:
	X = 65533
	Y = g
	goto i
b:
	goto am
ag:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[122]))))
	aA = q & 7
	if int32(uint32(a4)>>(uint(aA)%32))&1 == 0 {
		g = d
		goto b
	}
	U = d + 1
	if b == U {
		goto an
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	aB = a5 ^ 128
	if 63 < uint32(aB) {
		g = U
		goto b
	}
	V = d + 2
	if b == V {
		g = b
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V+e))))
	aC = (a6 ^ -128) & 255
	if 63 < uint32(aC) {
		g = V
		goto b
	}
	X = aB<<6 | aC | (az<<12&258048 | aA<<18)
	Y = d + 3
	goto i
an:
	g = b
	goto b
ah:
	aD = q & 15
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[123]))))
	if int32(uint32(a7)>>(uint(int32(uint32(aE)>>5))%32))&1 == 0 {
		g = d
		goto b
	}
	W = d + 1
	if W == b {
		g = b
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+e))))
	aF = (a8 ^ -128) & 255
	if 63 < uint32(aF) {
		g = W
		goto b
	}
	X = aE<<6&4032 | aD<<12 | aF
	Y = d + 2
	goto i
aj:
	aI = 1
	goto ak
Y:
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+B<<1))) = uint16(aL)
	if aK == -124 {
		aN = aL
		goto ab
	}
	goto f
Z:
	aM = -124
	goto aa
}
func Fn27226(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, i, E, an, ao, q, o, F, G, ap, H, I, aq, J, r, ar int32
	var K, L, s, j, k, N, O, P, as, Q, at, R, c, au, S, av int32
	var T, d, aw, U, t, u, ax, ay, V, v, W, az, aA, w, aB, x int32
	var aC, y, X, aD, Y, aE, Z, aF, aG, z, aH, A, aI, aJ, aa, aK int32
	var g, h, aL, aM, ab, ac, B, l, n, ad, ae, af, aN, ag, aO, ah int32
	var e, aP, ai, aQ, aj, f, aR, ak, C, D, aS, aT, p, aU, aV, aW int32
	var al, aX, b int32
	am = m.G0
	i = am - 16
	m.G0 = i
	E = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if an == E {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if o < q {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
	J = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	r = J
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if 8191 < ar-r {
		goto l
	}
	K = r - -8192
	L = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(K) <= uint32(s) {
		t = L
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	k = K - j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if j < N {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
w:
	if uint32(k) <= uint32(s) {
		t = L
		goto f
	}
	R = s
x:
	c = R << 1
	if 0 < c {
		goto y
	}
z:
	if uint32(c) < uint32(k) {
		goto g
	}
	if c <= 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	S = Fn28047(m, au, c)
	a = m.M
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = S
	u = 0
m:
	if u == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if ax-ay < 100 {
		goto a
	}
l:
	V = 0
	v = 1
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	w = Fn27243(m, l0, W+az, aA-W)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if w < 0 {
		goto A
	}
	if w != 0 {
		goto B
	}
	X = 1
	if v&X == 0 {
		g = X
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if aD != 0 {
		goto C
	}
	Y = Fn27227(m, l0, 1, 0, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	switch Y {
	case 0:
		b = Y
		goto c
	case 1:
		goto o
	default:
	}
D:
	Fn27228(m, l0, 9217363, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
e:
	Fn27109(m, l0, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
a:
	b = -1
c:
	m.G0 = i + 16
	return b
q:
	Fn27228(m, l0, 8685800, 0)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		b = E
		goto c
	}
b:
	return 0
r:
	if o <= 0 {
		r = q
		goto t
	}
	F = q - o
	if F != 0 {
		goto E
	}
F:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	I = ap - H
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aq - H
	J = I
	goto s
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, G, o+G, F)
	goto F
f:
	u = t
	goto m
u:
	if j <= 0 {
		goto w
	}
	O = N - j
	if O != 0 {
		goto G
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = as - Q
	at = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = at - Q
	goto v
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, P, j+P, O)
	goto H
y:
	if uint32(c) < uint32(k) {
		R = c
		goto x
	}
	goto z
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	T = av
I:
	d = T - -8192
	if 0 < d {
		goto J
	}
K:
	if uint32(d) < uint32(k) {
		goto h
	}
	if d <= 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	U = Fn28047(m, aw, d)
	a = m.M
	if U == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = U
	u = 0
	goto m
J:
	if uint32(d) < uint32(k) {
		T = d
		goto I
	}
	goto K
h:
	Fn27260(m, l0+724, 9315895)
	a = m.M
	t = -1
	goto f
L:
	if x != 65536 {
		goto a
	}
	goto e
M:
	b = 0
	goto c
N:
	if A == 65536 {
		goto e
	}
	goto a
O:
	h = Fn27245(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if 0 < h {
		goto P
	}
	if h != 0 {
		goto Q
	}
	al = g
R:
	b = al
	goto c
d:
	goto O
S:
	aa = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if 8191 < aK-y {
		V = aa
		v = 0
		goto n
	}
	g = aa
	goto d
T:
	if v&1 == 0 {
		g = V
		goto d
	}
	b = 0
	goto c
A:
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	if x == 27 {
		goto n
	}
	switch x - 6 {
	case 0:
		goto T
	case 1, 2, 3, 4, 5, 6, 8, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66:
		goto a
	case 7, 9, 17, 32, 33, 34, 58, 67:
		goto e
	default:
		goto L
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	y = aC + w
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = y
	if 32769 <= y {
		goto S
	}
	g = 1
	goto d
C:
	b = 0
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	z = Fn27243(m, l0, Z+aF, aG-Z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if 0 <= z {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	if A == 27 {
		goto o
	}
	switch A - 6 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 8, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66:
		goto a
	case 7, 9, 17, 32, 33, 34, 58, 67:
		goto e
	default:
		goto N
	}
U:
	if z == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aI + z
	g = 1
	goto d
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ab = aM + h
	ac = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(ab) <= uint32(B) {
		C = ac
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	n = ab - l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if l < ad {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
X:
	if uint32(n) <= uint32(B) {
		C = ac
		goto i
	}
	ah = B
Y:
	e = ah << 1
	if 0 < e {
		goto Z
	}
aa:
	if uint32(e) < uint32(n) {
		goto j
	}
	if e <= 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	ai = Fn28047(m, aP, e)
	a = m.M
	if ai == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = ai
	D = 0
p:
	if D != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	p = Fn27243(m, l0, aS+aT, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if p < 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aV + p
	if h == p {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn27228(m, l0, 8609840, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
i:
	D = C
	goto p
V:
	if l <= 0 {
		goto X
	}
	ae = ad - l
	if ae != 0 {
		goto ab
	}
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aN - ag
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aO - ag
	goto W
ab:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, af, l+af, ae)
	goto ac
Z:
	if uint32(e) < uint32(n) {
		ah = e
		goto Y
	}
	goto aa
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	aj = aQ
ad:
	f = aj - -8192
	if 0 < f {
		goto ae
	}
af:
	if uint32(f) < uint32(n) {
		goto k
	}
	if f <= 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	ak = Fn28047(m, aR, f)
	a = m.M
	if ak == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = ak
	D = 0
	goto p
ae:
	if uint32(f) < uint32(n) {
		aj = f
		goto ad
	}
	goto af
k:
	Fn27260(m, l0+724, 9315895)
	a = m.M
	C = -1
	goto i
Q:
	al = -1
	goto R
}
func Fn27422(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var eS, b, cY, cZ, bA, bB, bC, eT, eU, eV, eW, c0, cq, cr, eX, c1 int32
	var e, bD, c2, aW, aX, aY, aZ, a0, a1, a2, f, c, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, cs, ct, cu, cv, cw, cx, cy, dc, dd, de, df int32
	var dg, dh, di, dj, cz, bE, dk, a3, a4, a5, a6, a7, a8, a9, g, d int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, cA, cB, cC, cD, cE, cF, cG int32
	var du, dv, dw, dx, dy, dz, dA, dB, cH, bF, bG, bH, eY, eZ, e0, e1 int32
	var dC, cI, cJ, e2, dD, e3, ba, aT, e4, bI, e5, e6, e7, dE, bJ, bK int32
	var bL, e8, e9, fa, fb, dF, cK, cL, fc, dG int32
	var cM, dH, dI, fd, bb, dJ, bc, dK, dL, dM, dN, cN, dO, dP, dQ, aH int64
	var dR, dS, dT, dU, dV, dW, dX, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, aI, h, i, j, bM, cO, dY, fp, af, ag, k, l, n, cP int64
	var bd, G, fq, fr, dZ, ah, H, fs, ft, d0, ai, I, fu, fv, d1, aj int64
	var J, fw, fx, d2, K, ak, fy, fz, d3, L, al, fA, fB, d4, N, am int64
	var fC, fD, d5, O, an, fE, fF, d6, P, ao, fG, fH, d7, Q, ap, fI int64
	var fJ, d8, R, aq, fK, fL, d9, S, ar, fM, fN, ea, as, aJ, fO, fP int64
	var eb, aP, aU, fQ, fR, ec, be, bf, fS, fT, ed, ee, fU, ef, bN, o int64
	var p, q, bO, r, s, t, aK, bP, aQ, bQ, bg, bR, bS, bh, bT, bU int64
	var bi, bV, bW, bj, bX, bY, bk, bZ, b0, bl, bm, b1, cQ, bn, fV, b2 int64
	var fW, b3, fX, b4, fY, b5, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, cR, eg, aL, eh, ei, ej, ek, el, em, en int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, aM, u, v, w, b6 int64
	var cS, eo, gr, at, au, x, y, z, cT, bo, T, gs, gt, ep, av, U int64
	var gu, gv, eq, aw, V, gw, gx, er, ax, W, gy, gz, es, X, ay, gA int64
	var gB, et, Y, az, gC, gD, eu, Z, aA, gE, gF, ev, aa, aB, gG, gH int64
	var ew, ab, aC, gI, gJ, ex, ac, aD, gK, gL, ey, ad, aE, gM, gN, ez int64
	var ae, aF, gO, gP, eA, aG, aN, gQ, gR, eB, aR, aV, gS, gT, eC, bp int64
	var bq, gU, gV, eD, eE, gW, eF, b7, A, B, C, b8, D, E, F, aO int64
	var b9, aS, ca, br, cb, cc, bs, cd, ce, bt, cf, cg, bu, ch, ci, bv int64
	var cj, ck, bw, bx, cl, cU, by, gX, cm, gY, cn, gZ, co, g0, cp, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, cV int64
	var bz, eG, eH, eI, cW, eJ, eK, eL, eM, eN, eO, cX, eP, eQ, eR int64
	eS = m.G0
	b = eS - 704
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	cY = l0 + 72
	cM = *(*int64)(unsafe.Add(a, uint32(cY)))
	dH = 3
	dI = cM + l2<<(uint(dH)%64)
	*(*int64)(unsafe.Add(a, uint32(cY))) = dI
	cZ = l0 - -64
	fd = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = fd + base.I64_extend_i32_u(base.B2i32(uint64(dI) < uint64(cM))) + int64(uint64(l2)>>61)
	bb = int64(uint64(cM) >> (uint(dH) % 64))
	dJ = bb & 127
	bc = 128 - dJ
	if uint64(bc) <= uint64(l2) {
		goto c
	}
	eM = l2 & 3
	eN = 0
	if 4 <= uint64(l2) {
		goto d
	}
	eP = eN
e:
	dF = base.I32_wrap_i64(eP)
	cK = base.I32_wrap_i64(bb)&127 + dF + l0 + 80
	cL = l1 + dF
	eQ = eM
f:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(fc)
	dG = 1
	eR = eQ - 1
	if eR != 0 {
		cK = cK + dG
		cL = cL + dG
		eQ = eR
		goto f
	}
a:
	m.G0 = b + 704
	return
c:
	dK = 3
	dL = bc & dK
	dM = 0
	if uint64(dK) <= uint64(dJ^127) {
		goto g
	}
	dO = dM
h:
	c0 = base.I32_wrap_i64(dO)
	cq = base.I32_wrap_i64(bb)&127 + c0 + l0 + 80
	cr = l1 + c0
	dP = dL
i:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(eX)
	c1 = 1
	dQ = dP - 1
	if dQ != 0 {
		cq = cq + c1
		cr = cr + c1
		dP = dQ
		goto i
	}
j:
	e = b + 640
	bD = 0
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+80+bD)))
	dR = 56
	dS = 65280
	dT = 40
	dU = 16711680
	dV = 24
	dW = 4278190080
	dX = 8
	*(*int64)(unsafe.Add(a, uint32(b+bD))) = aH<<(uint(dR)%64) | aH&dS<<(uint(dT)%64) | (aH&dU<<(uint(dV)%64) | aH&dW<<(uint(dX)%64)) | (int64(uint64(aH)>>(uint(dX)%64))&dW | int64(uint64(aH)>>(uint(dV)%64))&dU | (int64(uint64(aH)>>(uint(dT)%64))&dS | int64(uint64(aH)>>(uint(dR)%64))))
	c2 = bD + 8
	if c2 != 128 {
		bD = c2
		goto k
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = fl
	aW = b + 680
	aX = b + 688
	aY = b + 672
	aZ = b + 696
	a0 = b + 664
	a1 = b + 648
	a2 = b + 656
	f = -512
l:
	fm = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fn = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	c = b + f
	c3 = c + 512
	fo = *(*int64)(unsafe.Add(a, uint32(c3)))
	aI = *(*int64)(unsafe.Add(a, uint32(aY)))
	h = 50
	i = 46
	j = 23
	bM = *(*int64)(unsafe.Add(a, uint32(aW)))
	cO = *(*int64)(unsafe.Add(a, uint32(aX)))
	dY = fm + (fn + (fo + (base.I64_rotl(aI, h) ^ base.I64_rotl(aI, i) ^ base.I64_rotl(aI, j))) + (aI&(bM^cO) ^ cO))
	fp = *(*int64)(unsafe.Add(a, uint32(a0)))
	af = dY + fp
	*(*int64)(unsafe.Add(a, uint32(a0))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	k = 36
	l = 30
	n = 25
	cP = *(*int64)(unsafe.Add(a, uint32(a2)))
	bd = *(*int64)(unsafe.Add(a, uint32(a1)))
	G = base.I64_rotl(ag, k) ^ base.I64_rotl(ag, l) ^ base.I64_rotl(ag, n) + dY + ((cP|bd)&ag | cP&bd)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = G
	fq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	c4 = c + 520
	fr = *(*int64)(unsafe.Add(a, uint32(c4)))
	dZ = fq + (fr + (cO + (bM ^ af&(bM^aI)) + (base.I64_rotl(af, h) ^ base.I64_rotl(af, i) ^ base.I64_rotl(af, j))))
	ah = cP + dZ
	*(*int64)(unsafe.Add(a, uint32(a2))) = ah
	H = G&(ag|bd) | ag&bd + dZ + (base.I64_rotl(G, k) ^ base.I64_rotl(G, l) ^ base.I64_rotl(G, n))
	*(*int64)(unsafe.Add(a, uint32(aX))) = H
	fs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	c5 = c + 528
	ft = *(*int64)(unsafe.Add(a, uint32(c5)))
	d0 = fs + (bM + ft) + (aI ^ ah&(af^aI)) + (base.I64_rotl(ah, h) ^ base.I64_rotl(ah, i) ^ base.I64_rotl(ah, j))
	ai = bd + d0
	*(*int64)(unsafe.Add(a, uint32(a1))) = ai
	I = H&(ag|G) | ag&G + (base.I64_rotl(H, k) ^ base.I64_rotl(H, l) ^ base.I64_rotl(H, n)) + d0
	*(*int64)(unsafe.Add(a, uint32(aW))) = I
	fu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	c6 = c + 536
	fv = *(*int64)(unsafe.Add(a, uint32(c6)))
	d1 = fu + (aI + fv) + (ai&(af^ah) ^ af) + (base.I64_rotl(ai, h) ^ base.I64_rotl(ai, i) ^ base.I64_rotl(ai, j))
	aj = ag + d1
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	J = I&(G|H) | G&H + (base.I64_rotl(I, k) ^ base.I64_rotl(I, l) ^ base.I64_rotl(I, n)) + d1
	*(*int64)(unsafe.Add(a, uint32(aY))) = J
	fw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	c7 = c + 544
	fx = *(*int64)(unsafe.Add(a, uint32(c7)))
	d2 = fw + (fx + af) + (aj&(ah^ai) ^ ah) + (base.I64_rotl(aj, h) ^ base.I64_rotl(aj, i) ^ base.I64_rotl(aj, j))
	K = d2 + (J&(I|H) | I&H + (base.I64_rotl(J, k) ^ base.I64_rotl(J, l) ^ base.I64_rotl(J, n)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = K
	ak = G + d2
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ak
	fy = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	c8 = c + 552
	fz = *(*int64)(unsafe.Add(a, uint32(c8)))
	d3 = fy + (fz + ah) + (ak&(ai^aj) ^ ai) + (base.I64_rotl(ak, h) ^ base.I64_rotl(ak, i) ^ base.I64_rotl(ak, j))
	L = d3 + (K&(J|I) | J&I + (base.I64_rotl(K, k) ^ base.I64_rotl(K, l) ^ base.I64_rotl(K, n)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = L
	al = d3 + H
	*(*int64)(unsafe.Add(a, uint32(aX))) = al
	fA = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	c9 = c + 560
	fB = *(*int64)(unsafe.Add(a, uint32(c9)))
	d4 = fA + (fB + ai) + (al&(aj^ak) ^ aj) + (base.I64_rotl(al, h) ^ base.I64_rotl(al, i) ^ base.I64_rotl(al, j))
	N = d4 + (L&(J|K) | J&K + (base.I64_rotl(L, k) ^ base.I64_rotl(L, l) ^ base.I64_rotl(L, n)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = N
	am = I + d4
	*(*int64)(unsafe.Add(a, uint32(aW))) = am
	fC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	da = c + 568
	fD = *(*int64)(unsafe.Add(a, uint32(da)))
	d5 = fC + (fD + aj) + (am&(al^ak) ^ ak) + (base.I64_rotl(am, h) ^ base.I64_rotl(am, i) ^ base.I64_rotl(am, j))
	O = d5 + (N&(L|K) | L&K + (base.I64_rotl(N, k) ^ base.I64_rotl(N, l) ^ base.I64_rotl(N, n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	an = J + d5
	*(*int64)(unsafe.Add(a, uint32(aY))) = an
	fE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	db = c + 576
	fF = *(*int64)(unsafe.Add(a, uint32(db)))
	d6 = fE + (fF + ak) + (an&(al^am) ^ al) + (base.I64_rotl(an, h) ^ base.I64_rotl(an, i) ^ base.I64_rotl(an, j))
	P = d6 + (O&(L|N) | L&N + (base.I64_rotl(O, k) ^ base.I64_rotl(O, l) ^ base.I64_rotl(O, n)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = P
	ao = K + d6
	*(*int64)(unsafe.Add(a, uint32(a0))) = ao
	fG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	cs = c + 584
	fH = *(*int64)(unsafe.Add(a, uint32(cs)))
	d7 = fG + (fH + al) + (ao&(am^an) ^ am) + (base.I64_rotl(ao, h) ^ base.I64_rotl(ao, i) ^ base.I64_rotl(ao, j))
	Q = d7 + (P&(O|N) | O&N + (base.I64_rotl(P, k) ^ base.I64_rotl(P, l) ^ base.I64_rotl(P, n)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = Q
	ap = L + d7
	*(*int64)(unsafe.Add(a, uint32(a2))) = ap
	fI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	ct = c + 592
	fJ = *(*int64)(unsafe.Add(a, uint32(ct)))
	d8 = fI + (am + fJ) + (ap&(an^ao) ^ an) + (base.I64_rotl(ap, h) ^ base.I64_rotl(ap, i) ^ base.I64_rotl(ap, j))
	R = d8 + (Q&(P|O) | P&O + (base.I64_rotl(Q, k) ^ base.I64_rotl(Q, l) ^ base.I64_rotl(Q, n)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = R
	aq = d8 + N
	*(*int64)(unsafe.Add(a, uint32(a1))) = aq
	fK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	cu = c + 600
	fL = *(*int64)(unsafe.Add(a, uint32(cu)))
	d9 = fK + fL + an + (aq&(ap^ao) ^ ao) + (base.I64_rotl(aq, h) ^ base.I64_rotl(aq, i) ^ base.I64_rotl(aq, j))
	S = d9 + (R&(P|Q) | P&Q + (base.I64_rotl(R, k) ^ base.I64_rotl(R, l) ^ base.I64_rotl(R, n)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = S
	ar = O + d9
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	fM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	cv = c + 608
	fN = *(*int64)(unsafe.Add(a, uint32(cv)))
	ea = fM + fN + ao + (ar&(ap^aq) ^ ap) + (base.I64_rotl(ar, h) ^ base.I64_rotl(ar, i) ^ base.I64_rotl(ar, j))
	as = ea + (S&(R|Q) | R&Q + (base.I64_rotl(S, k) ^ base.I64_rotl(S, l) ^ base.I64_rotl(S, n)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = as
	aJ = P + ea
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aJ
	fO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	cw = c + 616
	fP = *(*int64)(unsafe.Add(a, uint32(cw)))
	eb = fO + fP + ap + (aJ&(ar^aq) ^ aq) + (base.I64_rotl(aJ, h) ^ base.I64_rotl(aJ, i) ^ base.I64_rotl(aJ, j))
	aP = eb + (as&(R|S) | R&S + (base.I64_rotl(as, k) ^ base.I64_rotl(as, l) ^ base.I64_rotl(as, n)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = aP
	aU = Q + eb
	*(*int64)(unsafe.Add(a, uint32(aX))) = aU
	fQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	cx = c + 624
	fR = *(*int64)(unsafe.Add(a, uint32(cx)))
	ec = fQ + fR + aq + (aU&(aJ^ar) ^ ar) + (base.I64_rotl(aU, h) ^ base.I64_rotl(aU, i) ^ base.I64_rotl(aU, j))
	be = ec + (aP&(S|as) | S&as + (base.I64_rotl(aP, k) ^ base.I64_rotl(aP, l) ^ base.I64_rotl(aP, n)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = be
	bf = R + ec
	*(*int64)(unsafe.Add(a, uint32(aW))) = bf
	fS = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	cy = c + 632
	fT = *(*int64)(unsafe.Add(a, uint32(cy)))
	ed = fS + fT + ar + (bf&(aJ^aU) ^ aJ) + (base.I64_rotl(bf, h) ^ base.I64_rotl(bf, i) ^ base.I64_rotl(bf, j))
	ee = ed + (be&(aP|as) | aP&as + (base.I64_rotl(be, k) ^ base.I64_rotl(be, l) ^ base.I64_rotl(be, n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ee
	*(*int64)(unsafe.Add(a, uint32(aY))) = ed + S
	if f != 0 {
		goto m
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f0 + ee
	dc = l0 + 8
	f1 = *(*int64)(unsafe.Add(a, uint32(dc)))
	f2 = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = f1 + f2
	dd = l0 + 16
	f3 = *(*int64)(unsafe.Add(a, uint32(dd)))
	f4 = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = f3 + f4
	de = l0 + 24
	f5 = *(*int64)(unsafe.Add(a, uint32(de)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(de))) = f5 + f6
	df = l0 + 32
	f7 = *(*int64)(unsafe.Add(a, uint32(df)))
	f8 = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(df))) = f7 + f8
	dg = l0 + 40
	f9 = *(*int64)(unsafe.Add(a, uint32(dg)))
	ga = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dg))) = f9 + ga
	dh = l0 + 48
	gb = *(*int64)(unsafe.Add(a, uint32(dh)))
	gc = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = gb + gc
	di = l0 + 56
	gd = *(*int64)(unsafe.Add(a, uint32(di)))
	ge = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(di))) = gd + ge
	dj = l1 + base.I32_wrap_i64(bc)
	cR = l2 - bc
	if 128 <= uint64(cR) {
		goto n
	}
	cH = dj
	bz = cR
o:
	if bz == 0 {
		goto b
	}
	eG = bz & 3
	eH = 0
	if 4 <= uint64(bz) {
		goto p
	}
	eJ = eH
q:
	dC = base.I32_wrap_i64(eJ)
	cI = l0 + dC + 80
	cJ = cH + dC
	eK = eG
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(e2)
	dD = 1
	eL = eK - 1
	if eL != 0 {
		cI = cI + dD
		cJ = cJ + dD
		eK = eL
		goto r
	}
b:
	e3 = m.G0
	ba = e3 - 16
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b
	aT = 0
s:
	e4 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(e4+aT))) = uint8(bI)
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e5+aT+1))) = uint8(bI)
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e6+aT+2))) = uint8(bI)
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e7+aT+3))) = uint8(bI)
	dE = aT + 4
	if 704 != dE {
		aT = dE
		goto s
	}
	goto a
g:
	bA = 0
	dN = dM
t:
	bB = bA + (l0 + base.I32_wrap_i64(bb)&127)
	bC = l1 + bA
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(bB+80))) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bC+1))))
	*(*uint8)(unsafe.Add(a, uint32(bB+81))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bC+2))))
	*(*uint8)(unsafe.Add(a, uint32(bB+82))) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bC+3))))
	*(*uint8)(unsafe.Add(a, uint32(bB+83))) = uint8(eW)
	cN = dN + 4
	if bc&252 != cN {
		bA = bA + 4
		dN = cN
		goto t
	}
	if dL == 0 {
		goto j
	}
	dO = cN
	goto h
m:
	fU = *(*int64)(unsafe.Add(a, uint32(c3)))
	ef = *(*int64)(unsafe.Add(a, uint32(cs)))
	bN = *(*int64)(unsafe.Add(a, uint32(cx)))
	o = 45
	p = 3
	q = 6
	bO = *(*int64)(unsafe.Add(a, uint32(c4)))
	r = 63
	s = 56
	t = 7
	aK = fU + (ef + (base.I64_rotl(bN, o) ^ base.I64_rotl(bN, p) ^ int64(uint64(bN)>>(uint(q)%64)))) + (base.I64_rotl(bO, r) ^ base.I64_rotl(bO, s) ^ int64(uint64(bO)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+640))) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(ct)))
	aQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	bQ = *(*int64)(unsafe.Add(a, uint32(c5)))
	bg = bO + bP + (base.I64_rotl(aQ, o) ^ base.I64_rotl(aQ, p) ^ int64(uint64(aQ)>>(uint(q)%64))) + (base.I64_rotl(bQ, r) ^ base.I64_rotl(bQ, s) ^ int64(uint64(bQ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+648))) = bg
	bR = *(*int64)(unsafe.Add(a, uint32(cu)))
	bS = *(*int64)(unsafe.Add(a, uint32(c6)))
	bh = bQ + (bR + (base.I64_rotl(aK, o) ^ base.I64_rotl(aK, p) ^ int64(uint64(aK)>>(uint(q)%64)))) + (base.I64_rotl(bS, r) ^ base.I64_rotl(bS, s) ^ int64(uint64(bS)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+656))) = bh
	bT = *(*int64)(unsafe.Add(a, uint32(cv)))
	bU = *(*int64)(unsafe.Add(a, uint32(c7)))
	bi = bS + (bT + (base.I64_rotl(bg, o) ^ base.I64_rotl(bg, p) ^ int64(uint64(bg)>>(uint(q)%64)))) + (base.I64_rotl(bU, r) ^ base.I64_rotl(bU, s) ^ int64(uint64(bU)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+664))) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(cw)))
	bW = *(*int64)(unsafe.Add(a, uint32(c8)))
	bj = bU + (bV + (base.I64_rotl(bh, o) ^ base.I64_rotl(bh, p) ^ int64(uint64(bh)>>(uint(q)%64)))) + (base.I64_rotl(bW, r) ^ base.I64_rotl(bW, s) ^ int64(uint64(bW)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+672))) = bj
	bX = *(*int64)(unsafe.Add(a, uint32(cx)))
	bY = *(*int64)(unsafe.Add(a, uint32(c9)))
	bk = bW + (bX + (base.I64_rotl(bi, o) ^ base.I64_rotl(bi, p) ^ int64(uint64(bi)>>(uint(q)%64)))) + (base.I64_rotl(bY, r) ^ base.I64_rotl(bY, s) ^ int64(uint64(bY)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+680))) = bk
	bZ = *(*int64)(unsafe.Add(a, uint32(da)))
	b0 = *(*int64)(unsafe.Add(a, uint32(db)))
	bl = bZ + aK + (base.I64_rotl(bk, o) ^ base.I64_rotl(bk, p) ^ int64(uint64(bk)>>(uint(q)%64))) + (base.I64_rotl(b0, r) ^ base.I64_rotl(b0, s) ^ int64(uint64(b0)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+696))) = bl
	bm = bY + (aQ + (base.I64_rotl(bj, o) ^ base.I64_rotl(bj, p) ^ int64(uint64(bj)>>(uint(q)%64)))) + (base.I64_rotl(bZ, r) ^ base.I64_rotl(bZ, s) ^ int64(uint64(bZ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+688))) = bm
	b1 = ef + (base.I64_rotl(bP, r) ^ base.I64_rotl(bP, s) ^ int64(uint64(bP)>>(uint(t)%64))) + bh + (base.I64_rotl(bl, o) ^ base.I64_rotl(bl, p) ^ int64(uint64(bl)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+712))) = b1
	cQ = *(*int64)(unsafe.Add(a, uint32(cs)))
	bn = bg + b0 + (base.I64_rotl(bm, o) ^ base.I64_rotl(bm, p) ^ int64(uint64(bm)>>(uint(q)%64))) + (base.I64_rotl(cQ, r) ^ base.I64_rotl(cQ, s) ^ int64(uint64(cQ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+704))) = bn
	fV = *(*int64)(unsafe.Add(a, uint32(cu)))
	b2 = fV + (bj + (base.I64_rotl(bT, r) ^ base.I64_rotl(bT, s) ^ int64(uint64(bT)>>(uint(t)%64)))) + (base.I64_rotl(b1, o) ^ base.I64_rotl(b1, p) ^ int64(uint64(b1)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+728))) = b2
	fW = *(*int64)(unsafe.Add(a, uint32(ct)))
	b3 = fW + (bi + (base.I64_rotl(bR, r) ^ base.I64_rotl(bR, s) ^ int64(uint64(bR)>>(uint(t)%64)))) + (base.I64_rotl(bn, o) ^ base.I64_rotl(bn, p) ^ int64(uint64(bn)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+720))) = b3
	fX = *(*int64)(unsafe.Add(a, uint32(cv)))
	b4 = fX + (bk + (base.I64_rotl(bV, r) ^ base.I64_rotl(bV, s) ^ int64(uint64(bV)>>(uint(t)%64)))) + (base.I64_rotl(b3, o) ^ base.I64_rotl(b3, p) ^ int64(uint64(b3)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+736))) = b4
	fY = *(*int64)(unsafe.Add(a, uint32(cw)))
	b5 = fY + (bm + (base.I64_rotl(bX, r) ^ base.I64_rotl(bX, s) ^ int64(uint64(bX)>>(uint(t)%64)))) + (base.I64_rotl(b2, o) ^ base.I64_rotl(b2, p) ^ int64(uint64(b2)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+744))) = b5
	*(*int64)(unsafe.Add(a, uint32(c+752))) = bN + (base.I64_rotl(aQ, r) ^ base.I64_rotl(aQ, s) ^ int64(uint64(aQ)>>(uint(t)%64))) + bl + (base.I64_rotl(b4, o) ^ base.I64_rotl(b4, p) ^ int64(uint64(b4)>>(uint(q)%64)))
	fZ = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(c+760))) = fZ + (bn + (base.I64_rotl(aK, r) ^ base.I64_rotl(aK, s) ^ int64(uint64(aK)>>(uint(t)%64)))) + (base.I64_rotl(b5, o) ^ base.I64_rotl(b5, p) ^ int64(uint64(b5)>>(uint(q)%64)))
	f = f + 128
	goto l
n:
	cz = dj
	eg = cR
u:
	bE = 0
v:
	aL = *(*int64)(unsafe.Add(a, uint32(cz+bE)))
	eh = 56
	ei = 65280
	ej = 40
	ek = 16711680
	el = 24
	em = 4278190080
	en = 8
	*(*int64)(unsafe.Add(a, uint32(b+bE))) = aL<<(uint(eh)%64) | aL&ei<<(uint(ej)%64) | (aL&ek<<(uint(el)%64) | aL&em<<(uint(en)%64)) | (int64(uint64(aL)>>(uint(en)%64))&em | int64(uint64(aL)>>(uint(el)%64))&ek | (int64(uint64(aL)>>(uint(ej)%64))&ei | int64(uint64(aL)>>(uint(eh)%64))))
	dk = bE + 8
	if dk != 128 {
		bE = dk
		goto v
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gm
	a3 = b + 680
	a4 = b + 688
	a5 = b + 672
	a6 = b + 696
	a7 = b + 664
	a8 = b + 648
	a9 = b + 656
	g = -512
w:
	gn = *(*int64)(unsafe.Add(a, uint32(a6)))
	gp = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	d = b + g
	dl = d + 512
	gq = *(*int64)(unsafe.Add(a, uint32(dl)))
	aM = *(*int64)(unsafe.Add(a, uint32(a5)))
	u = 50
	v = 46
	w = 23
	b6 = *(*int64)(unsafe.Add(a, uint32(a3)))
	cS = *(*int64)(unsafe.Add(a, uint32(a4)))
	eo = gn + (gp + (gq + (base.I64_rotl(aM, u) ^ base.I64_rotl(aM, v) ^ base.I64_rotl(aM, w))) + (aM&(b6^cS) ^ cS))
	gr = *(*int64)(unsafe.Add(a, uint32(a7)))
	at = eo + gr
	*(*int64)(unsafe.Add(a, uint32(a7))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	x = 36
	y = 30
	z = 25
	cT = *(*int64)(unsafe.Add(a, uint32(a9)))
	bo = *(*int64)(unsafe.Add(a, uint32(a8)))
	T = base.I64_rotl(au, x) ^ base.I64_rotl(au, y) ^ base.I64_rotl(au, z) + eo + ((cT|bo)&au | cT&bo)
	*(*int64)(unsafe.Add(a, uint32(a6))) = T
	gs = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	dm = d + 520
	gt = *(*int64)(unsafe.Add(a, uint32(dm)))
	ep = gs + (gt + (cS + (b6 ^ at&(b6^aM)) + (base.I64_rotl(at, u) ^ base.I64_rotl(at, v) ^ base.I64_rotl(at, w))))
	av = cT + ep
	*(*int64)(unsafe.Add(a, uint32(a9))) = av
	U = T&(au|bo) | au&bo + ep + (base.I64_rotl(T, x) ^ base.I64_rotl(T, y) ^ base.I64_rotl(T, z))
	*(*int64)(unsafe.Add(a, uint32(a4))) = U
	gu = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	dn = d + 528
	gv = *(*int64)(unsafe.Add(a, uint32(dn)))
	eq = gu + (b6 + gv) + (aM ^ av&(at^aM)) + (base.I64_rotl(av, u) ^ base.I64_rotl(av, v) ^ base.I64_rotl(av, w))
	aw = bo + eq
	*(*int64)(unsafe.Add(a, uint32(a8))) = aw
	V = U&(au|T) | au&T + (base.I64_rotl(U, x) ^ base.I64_rotl(U, y) ^ base.I64_rotl(U, z)) + eq
	*(*int64)(unsafe.Add(a, uint32(a3))) = V
	gw = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	do = d + 536
	gx = *(*int64)(unsafe.Add(a, uint32(do)))
	er = gw + (aM + gx) + (aw&(at^av) ^ at) + (base.I64_rotl(aw, u) ^ base.I64_rotl(aw, v) ^ base.I64_rotl(aw, w))
	ax = au + er
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	W = V&(T|U) | T&U + (base.I64_rotl(V, x) ^ base.I64_rotl(V, y) ^ base.I64_rotl(V, z)) + er
	*(*int64)(unsafe.Add(a, uint32(a5))) = W
	gy = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	dp = d + 544
	gz = *(*int64)(unsafe.Add(a, uint32(dp)))
	es = gy + (gz + at) + (ax&(av^aw) ^ av) + (base.I64_rotl(ax, u) ^ base.I64_rotl(ax, v) ^ base.I64_rotl(ax, w))
	X = es + (W&(V|U) | V&U + (base.I64_rotl(W, x) ^ base.I64_rotl(W, y) ^ base.I64_rotl(W, z)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = X
	ay = T + es
	*(*int64)(unsafe.Add(a, uint32(a6))) = ay
	gA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	dq = d + 552
	gB = *(*int64)(unsafe.Add(a, uint32(dq)))
	et = gA + (gB + av) + (ay&(aw^ax) ^ aw) + (base.I64_rotl(ay, u) ^ base.I64_rotl(ay, v) ^ base.I64_rotl(ay, w))
	Y = et + (X&(W|V) | W&V + (base.I64_rotl(X, x) ^ base.I64_rotl(X, y) ^ base.I64_rotl(X, z)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = Y
	az = et + U
	*(*int64)(unsafe.Add(a, uint32(a4))) = az
	gC = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	dr = d + 560
	gD = *(*int64)(unsafe.Add(a, uint32(dr)))
	eu = gC + (gD + aw) + (az&(ax^ay) ^ ax) + (base.I64_rotl(az, u) ^ base.I64_rotl(az, v) ^ base.I64_rotl(az, w))
	Z = eu + (Y&(W|X) | W&X + (base.I64_rotl(Y, x) ^ base.I64_rotl(Y, y) ^ base.I64_rotl(Y, z)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = Z
	aA = V + eu
	*(*int64)(unsafe.Add(a, uint32(a3))) = aA
	gE = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	ds = d + 568
	gF = *(*int64)(unsafe.Add(a, uint32(ds)))
	ev = gE + (gF + ax) + (aA&(az^ay) ^ ay) + (base.I64_rotl(aA, u) ^ base.I64_rotl(aA, v) ^ base.I64_rotl(aA, w))
	aa = ev + (Z&(Y|X) | Y&X + (base.I64_rotl(Z, x) ^ base.I64_rotl(Z, y) ^ base.I64_rotl(Z, z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	aB = W + ev
	*(*int64)(unsafe.Add(a, uint32(a5))) = aB
	gG = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	dt = d + 576
	gH = *(*int64)(unsafe.Add(a, uint32(dt)))
	ew = gG + (gH + ay) + (aB&(az^aA) ^ az) + (base.I64_rotl(aB, u) ^ base.I64_rotl(aB, v) ^ base.I64_rotl(aB, w))
	ab = ew + (aa&(Y|Z) | Y&Z + (base.I64_rotl(aa, x) ^ base.I64_rotl(aa, y) ^ base.I64_rotl(aa, z)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = ab
	aC = X + ew
	*(*int64)(unsafe.Add(a, uint32(a7))) = aC
	gI = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	cA = d + 584
	gJ = *(*int64)(unsafe.Add(a, uint32(cA)))
	ex = gI + (gJ + az) + (aC&(aA^aB) ^ aA) + (base.I64_rotl(aC, u) ^ base.I64_rotl(aC, v) ^ base.I64_rotl(aC, w))
	ac = ex + (ab&(aa|Z) | aa&Z + (base.I64_rotl(ab, x) ^ base.I64_rotl(ab, y) ^ base.I64_rotl(ab, z)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = ac
	aD = Y + ex
	*(*int64)(unsafe.Add(a, uint32(a9))) = aD
	gK = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	cB = d + 592
	gL = *(*int64)(unsafe.Add(a, uint32(cB)))
	ey = gK + (aA + gL) + (aD&(aB^aC) ^ aB) + (base.I64_rotl(aD, u) ^ base.I64_rotl(aD, v) ^ base.I64_rotl(aD, w))
	ad = ey + (ac&(ab|aa) | ab&aa + (base.I64_rotl(ac, x) ^ base.I64_rotl(ac, y) ^ base.I64_rotl(ac, z)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = ad
	aE = ey + Z
	*(*int64)(unsafe.Add(a, uint32(a8))) = aE
	gM = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	cC = d + 600
	gN = *(*int64)(unsafe.Add(a, uint32(cC)))
	ez = gM + gN + aB + (aE&(aD^aC) ^ aC) + (base.I64_rotl(aE, u) ^ base.I64_rotl(aE, v) ^ base.I64_rotl(aE, w))
	ae = ez + (ad&(ab|ac) | ab&ac + (base.I64_rotl(ad, x) ^ base.I64_rotl(ad, y) ^ base.I64_rotl(ad, z)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = ae
	aF = aa + ez
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	gO = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	cD = d + 608
	gP = *(*int64)(unsafe.Add(a, uint32(cD)))
	eA = gO + gP + aC + (aF&(aD^aE) ^ aD) + (base.I64_rotl(aF, u) ^ base.I64_rotl(aF, v) ^ base.I64_rotl(aF, w))
	aG = eA + (ae&(ad|ac) | ad&ac + (base.I64_rotl(ae, x) ^ base.I64_rotl(ae, y) ^ base.I64_rotl(ae, z)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = aG
	aN = ab + eA
	*(*int64)(unsafe.Add(a, uint32(a6))) = aN
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	cE = d + 616
	gR = *(*int64)(unsafe.Add(a, uint32(cE)))
	eB = gQ + gR + aD + (aN&(aF^aE) ^ aE) + (base.I64_rotl(aN, u) ^ base.I64_rotl(aN, v) ^ base.I64_rotl(aN, w))
	aR = eB + (aG&(ad|ae) | ad&ae + (base.I64_rotl(aG, x) ^ base.I64_rotl(aG, y) ^ base.I64_rotl(aG, z)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = aR
	aV = ac + eB
	*(*int64)(unsafe.Add(a, uint32(a4))) = aV
	gS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	cF = d + 624
	gT = *(*int64)(unsafe.Add(a, uint32(cF)))
	eC = gS + gT + aE + (aV&(aN^aF) ^ aF) + (base.I64_rotl(aV, u) ^ base.I64_rotl(aV, v) ^ base.I64_rotl(aV, w))
	bp = eC + (aR&(ae|aG) | ae&aG + (base.I64_rotl(aR, x) ^ base.I64_rotl(aR, y) ^ base.I64_rotl(aR, z)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = bp
	bq = ad + eC
	*(*int64)(unsafe.Add(a, uint32(a3))) = bq
	gU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	cG = d + 632
	gV = *(*int64)(unsafe.Add(a, uint32(cG)))
	eD = gU + gV + aF + (bq&(aN^aV) ^ aN) + (base.I64_rotl(bq, u) ^ base.I64_rotl(bq, v) ^ base.I64_rotl(bq, w))
	eE = eD + (bp&(aR|aG) | aR&aG + (base.I64_rotl(bp, x) ^ base.I64_rotl(bp, y) ^ base.I64_rotl(bp, z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eE
	*(*int64)(unsafe.Add(a, uint32(a5))) = eD + ae
	if g != 0 {
		goto x
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2 + eE
	du = l0 + 8
	g3 = *(*int64)(unsafe.Add(a, uint32(du)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(du))) = g3 + g4
	dv = l0 + 16
	g5 = *(*int64)(unsafe.Add(a, uint32(dv)))
	g6 = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dv))) = g5 + g6
	dw = l0 + 24
	g7 = *(*int64)(unsafe.Add(a, uint32(dw)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = g7 + g8
	dx = l0 + 32
	g9 = *(*int64)(unsafe.Add(a, uint32(dx)))
	ha = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(dx))) = g9 + ha
	dy = l0 + 40
	hb = *(*int64)(unsafe.Add(a, uint32(dy)))
	hc = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = hb + hc
	dz = l0 + 48
	hd = *(*int64)(unsafe.Add(a, uint32(dz)))
	he = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = hd + he
	dA = l0 + 56
	hf = *(*int64)(unsafe.Add(a, uint32(dA)))
	hg = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = hf + hg
	dB = cz + 128
	cV = eg - 128
	if 127 < uint64(cV) {
		cz = dB
		eg = cV
		goto u
	}
	cH = dB
	bz = cV
	goto o
x:
	gW = *(*int64)(unsafe.Add(a, uint32(dl)))
	eF = *(*int64)(unsafe.Add(a, uint32(cA)))
	b7 = *(*int64)(unsafe.Add(a, uint32(cF)))
	A = 45
	B = 3
	C = 6
	b8 = *(*int64)(unsafe.Add(a, uint32(dm)))
	D = 63
	E = 56
	F = 7
	aO = gW + (eF + (base.I64_rotl(b7, A) ^ base.I64_rotl(b7, B) ^ int64(uint64(b7)>>(uint(C)%64)))) + (base.I64_rotl(b8, D) ^ base.I64_rotl(b8, E) ^ int64(uint64(b8)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+640))) = aO
	b9 = *(*int64)(unsafe.Add(a, uint32(cB)))
	aS = *(*int64)(unsafe.Add(a, uint32(cG)))
	ca = *(*int64)(unsafe.Add(a, uint32(dn)))
	br = b8 + b9 + (base.I64_rotl(aS, A) ^ base.I64_rotl(aS, B) ^ int64(uint64(aS)>>(uint(C)%64))) + (base.I64_rotl(ca, D) ^ base.I64_rotl(ca, E) ^ int64(uint64(ca)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+648))) = br
	cb = *(*int64)(unsafe.Add(a, uint32(cC)))
	cc = *(*int64)(unsafe.Add(a, uint32(do)))
	bs = ca + (cb + (base.I64_rotl(aO, A) ^ base.I64_rotl(aO, B) ^ int64(uint64(aO)>>(uint(C)%64)))) + (base.I64_rotl(cc, D) ^ base.I64_rotl(cc, E) ^ int64(uint64(cc)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+656))) = bs
	cd = *(*int64)(unsafe.Add(a, uint32(cD)))
	ce = *(*int64)(unsafe.Add(a, uint32(dp)))
	bt = cc + (cd + (base.I64_rotl(br, A) ^ base.I64_rotl(br, B) ^ int64(uint64(br)>>(uint(C)%64)))) + (base.I64_rotl(ce, D) ^ base.I64_rotl(ce, E) ^ int64(uint64(ce)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+664))) = bt
	cf = *(*int64)(unsafe.Add(a, uint32(cE)))
	cg = *(*int64)(unsafe.Add(a, uint32(dq)))
	bu = ce + (cf + (base.I64_rotl(bs, A) ^ base.I64_rotl(bs, B) ^ int64(uint64(bs)>>(uint(C)%64)))) + (base.I64_rotl(cg, D) ^ base.I64_rotl(cg, E) ^ int64(uint64(cg)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+672))) = bu
	ch = *(*int64)(unsafe.Add(a, uint32(cF)))
	ci = *(*int64)(unsafe.Add(a, uint32(dr)))
	bv = cg + (ch + (base.I64_rotl(bt, A) ^ base.I64_rotl(bt, B) ^ int64(uint64(bt)>>(uint(C)%64)))) + (base.I64_rotl(ci, D) ^ base.I64_rotl(ci, E) ^ int64(uint64(ci)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+680))) = bv
	cj = *(*int64)(unsafe.Add(a, uint32(ds)))
	ck = *(*int64)(unsafe.Add(a, uint32(dt)))
	bw = cj + aO + (base.I64_rotl(bv, A) ^ base.I64_rotl(bv, B) ^ int64(uint64(bv)>>(uint(C)%64))) + (base.I64_rotl(ck, D) ^ base.I64_rotl(ck, E) ^ int64(uint64(ck)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+696))) = bw
	bx = ci + (aS + (base.I64_rotl(bu, A) ^ base.I64_rotl(bu, B) ^ int64(uint64(bu)>>(uint(C)%64)))) + (base.I64_rotl(cj, D) ^ base.I64_rotl(cj, E) ^ int64(uint64(cj)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+688))) = bx
	cl = eF + (base.I64_rotl(b9, D) ^ base.I64_rotl(b9, E) ^ int64(uint64(b9)>>(uint(F)%64))) + bs + (base.I64_rotl(bw, A) ^ base.I64_rotl(bw, B) ^ int64(uint64(bw)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+712))) = cl
	cU = *(*int64)(unsafe.Add(a, uint32(cA)))
	by = br + ck + (base.I64_rotl(bx, A) ^ base.I64_rotl(bx, B) ^ int64(uint64(bx)>>(uint(C)%64))) + (base.I64_rotl(cU, D) ^ base.I64_rotl(cU, E) ^ int64(uint64(cU)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+704))) = by
	gX = *(*int64)(unsafe.Add(a, uint32(cC)))
	cm = gX + (bu + (base.I64_rotl(cd, D) ^ base.I64_rotl(cd, E) ^ int64(uint64(cd)>>(uint(F)%64)))) + (base.I64_rotl(cl, A) ^ base.I64_rotl(cl, B) ^ int64(uint64(cl)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+728))) = cm
	gY = *(*int64)(unsafe.Add(a, uint32(cB)))
	cn = gY + (bt + (base.I64_rotl(cb, D) ^ base.I64_rotl(cb, E) ^ int64(uint64(cb)>>(uint(F)%64)))) + (base.I64_rotl(by, A) ^ base.I64_rotl(by, B) ^ int64(uint64(by)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+720))) = cn
	gZ = *(*int64)(unsafe.Add(a, uint32(cD)))
	co = gZ + (bv + (base.I64_rotl(cf, D) ^ base.I64_rotl(cf, E) ^ int64(uint64(cf)>>(uint(F)%64)))) + (base.I64_rotl(cn, A) ^ base.I64_rotl(cn, B) ^ int64(uint64(cn)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+736))) = co
	g0 = *(*int64)(unsafe.Add(a, uint32(cE)))
	cp = g0 + (bx + (base.I64_rotl(ch, D) ^ base.I64_rotl(ch, E) ^ int64(uint64(ch)>>(uint(F)%64)))) + (base.I64_rotl(cm, A) ^ base.I64_rotl(cm, B) ^ int64(uint64(cm)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+744))) = cp
	*(*int64)(unsafe.Add(a, uint32(d+752))) = b7 + (base.I64_rotl(aS, D) ^ base.I64_rotl(aS, E) ^ int64(uint64(aS)>>(uint(F)%64))) + bw + (base.I64_rotl(co, A) ^ base.I64_rotl(co, B) ^ int64(uint64(co)>>(uint(C)%64)))
	g1 = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(d+760))) = g1 + (by + (base.I64_rotl(aO, D) ^ base.I64_rotl(aO, E) ^ int64(uint64(aO)>>(uint(F)%64)))) + (base.I64_rotl(cp, A) ^ base.I64_rotl(cp, B) ^ int64(uint64(cp)>>(uint(C)%64)))
	g = g + 128
	goto w
p:
	bF = 0
	eI = eH
y:
	bG = l0 + bF
	bH = bF + cH
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	*(*uint8)(unsafe.Add(a, uint32(bG+80))) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	*(*uint8)(unsafe.Add(a, uint32(bG+81))) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+2))))
	*(*uint8)(unsafe.Add(a, uint32(bG+82))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+3))))
	*(*uint8)(unsafe.Add(a, uint32(bG+83))) = uint8(e1)
	cW = eI + 4
	if bz&124 != cW {
		bF = bF + 4
		eI = cW
		goto y
	}
	if eG == 0 {
		goto b
	}
	eJ = cW
	goto q
d:
	bJ = 0
	eO = eN
z:
	bK = bJ + (l0 + base.I32_wrap_i64(bb)&127)
	bL = l1 + bJ
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK+80))) = uint8(e8)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+1))))
	*(*uint8)(unsafe.Add(a, uint32(bK+81))) = uint8(e9)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bL+2))))
	*(*uint8)(unsafe.Add(a, uint32(bK+82))) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bL+3))))
	*(*uint8)(unsafe.Add(a, uint32(bK+83))) = uint8(fb)
	cX = eO + 4
	if l2&-4 != cX {
		bJ = bJ + 4
		eO = cX
		goto z
	}
	if eM == 0 {
		goto a
	}
	eP = cX
	goto e
}
func Fn27570(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var w, x, y, z, f, g, h, i, N, O, P, Q, R, S, T, U int32
	var V, b, j, c, A, d, W, k, B, X, e, C, l, n, o, D int32
	var p, E, Y, F, Z, G, q, r, H, aa, ab, I, s, t, J, ac int32
	var K, u, v, L, ad, ae, aK, af, aL, ag, aM, ah, aN, ai, aO, aj int32
	var aP, ak, aQ, al, aR, am, aS, an, aT, ao, aU, ap, aV, aq, aW, ar int32
	var aX, as, aY, at, aZ int32
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aD
	x = aI
	y = ax
	z = ay
	f = az
	g = aE
	h = aJ
	i = au
	N = aC
	O = aF
	P = aG
	Q = aH
	R = aB
	S = aw
	T = av
	U = aA
	V = -2
	for {
		b = 7
		j = base.I32_rotl(y+h, b) ^ O
		c = 9
		A = base.I32_rotl(j+h, c) ^ R
		d = 13
		W = base.I32_rotl(A+j, d) ^ y
		k = base.I32_rotl(z+i, b) ^ P
		B = base.I32_rotl(k+i, c) ^ N
		X = base.I32_rotl(B+k, d) ^ z
		e = 18
		C = base.I32_rotl(X+B, e) ^ i
		l = base.I32_rotl(w+f, b) ^ T
		n = W ^ base.I32_rotl(C+l, b)
		o = base.I32_rotl(x+g, b) ^ U
		D = base.I32_rotl(o+g, c) ^ S
		p = base.I32_rotl(n+C, c) ^ D
		E = base.I32_rotl(p+n, d) ^ l
		Y = base.I32_rotl(E+p, e) ^ C
		F = base.I32_rotl(l+f, c) ^ Q
		Z = base.I32_rotl(l+F, d) ^ w
		G = base.I32_rotl(Z+F, e) ^ f
		q = X ^ base.I32_rotl(G+o, b)
		r = base.I32_rotl(q+G, c) ^ A
		H = base.I32_rotl(r+q, d) ^ o
		aa = base.I32_rotl(H+r, e) ^ G
		ab = base.I32_rotl(o+D, d) ^ x
		I = base.I32_rotl(D+ab, e) ^ g
		s = Z ^ base.I32_rotl(I+j, b)
		t = B ^ base.I32_rotl(s+I, c)
		J = base.I32_rotl(t+s, d) ^ j
		ac = base.I32_rotl(J+t, e) ^ I
		K = base.I32_rotl(A+W, e) ^ h
		u = base.I32_rotl(k+K, b) ^ ab
		v = base.I32_rotl(u+K, c) ^ F
		L = base.I32_rotl(v+u, d) ^ k
		ad = base.I32_rotl(L+v, e) ^ K
		ae = V + 2
		if uint32(ae) < 6 {
			w = s
			x = u
			y = n
			z = q
			f = aa
			g = ac
			h = ad
			i = Y
			N = t
			O = J
			P = L
			Q = v
			R = r
			S = p
			T = E
			U = H
			V = ae
			continue
		}
		break
		break
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + ad
	af = l0 + 4
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + u
	ag = l0 + 8
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + v
	ah = l0 + 12
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + L
	ai = l0 + 16
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + J
	aj = l0 + 20
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + ac
	ak = l0 + 24
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + s
	al = l0 + 28
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + t
	am = l0 + 32
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + r
	an = l0 + 36
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + H
	ao = l0 + 40
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aU + aa
	ap = l0 + 44
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + q
	aq = l0 + 48
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + n
	ar = l0 + 52
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + p
	as = l0 + 56
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + E
	at = l0 + 60
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aZ + Y
	return
}
func Fn28000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var U, at, c, j, s, V, au, g, av, aw, W, ax, X, ay, az, aA int32
	var aB, t, Y, E, Z, F, k, G, u, aa, ab, ac, ad, d, h, e int32
	var v, l, i, ae, aC, f, aD, aE, aF, af, aG, aH, aI, aJ, w, ag int32
	var ah, ai, H, n, I, J, x, aj, K, ak, L, N, O, o, p, q int32
	var P, y, Q, al, z, am, an, b, ao, A, aK, r, R, ap, aq, S int32
	var T, B, ar, aL, as, C, D, aM int32
	U = 0
	at = m.G0
	c = at - 496
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == U)&base.B2i32(s == 1) != 0 {
		goto e
	}
	V = l6 + l4<<2
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	g = l0 - au
	av = Fn13480(m, g, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto e
	}
	W = 0 - l1
	if l5 != 0 {
		goto f
	}
	if l4 < 2 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(V-8)))
	X = l0 + W
	ay = Fn13480(m, X, g, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto b
	}
	aA = Fn13480(m, X-ax, g, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= aA {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	Y = base.I32_ctz(j)
	if Y == 0 {
		goto m
	}
	E = Y + 32
n:
	F = E
	k = E - 32
	G = j
	u = U
g:
	aa = l4 + F
	ab = int32(uint32(u) >> (uint(k) % 32))
	ac = 0
	ad = int32(int64(u<<(uint(32-k)%32)) | int64(int32(uint32(G)>>(uint(k)%32))))
	if base.B2i32(ab == ac)&base.B2i32(ad == 1) == ac {
		goto o
	}
	P = aa
	y = 2
	Q = g
p:
	al = c + y<<2
	*(*int32)(unsafe.Add(a, uint32(al))) = c + 240
	if l1 == 0 {
		C = P
		D = Q
		goto c
	}
	z = l1
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 256
	if uint32(an) <= uint32(z) {
		goto r
	}
	b = z
s:
	ao = 0
	A = base.B2i32(b == ao)
	if A == ao {
		goto t
	}
u:
	r = c
	R = am
	ap = y & -2
v:
	aq = r + 4
	S = *(*int32)(unsafe.Add(a, uint32(aq)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = b + R
	T = r + 8
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(aq))) = b + S
	ar = ap - 2
	if ar != 0 {
		r = T
		R = B
		ap = ar
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	as = z - b
	if as != 0 {
		z = as
		goto q
	}
	C = P
	D = Q
c:
	Fn27999(m, D, l1, l2, C, l6)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
C:
	m.G0 = c + 496
	return
m:
	Z = 0
	F = Z
	k = Z
	G = s
	u = j
	goto g
b:
	C = l4
	D = l0
	goto c
e:
	if l5 != 0 {
		goto C
	}
	goto b
a:
	return
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	k = t
	G = s
	u = j
	goto g
o:
	d = aa
	h = ab
	e = g
	v = c | 8
	l = ad
	i = 2
h:
	ae = l6 + d<<2
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = e - aC
	aD = Fn13480(m, f, l0, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		goto D
	}
	if d < 2 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	af = e + W
	aG = Fn13480(m, af, f, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 <= aG {
		goto E
	}
	aI = Fn13480(m, af-aF, f, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		goto i
	}
	o = d
	p = i
	q = e
d:
	if uint32(p) < 2 {
		C = o
		D = q
		goto c
	}
	P = o
	y = p
	Q = q
	goto p
D:
	o = d
	p = i
	q = e
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	w = base.I32_ctz(l - 1)
	if w == 0 {
		goto F
	}
	ai = 32
	if uint32(ai) <= uint32(w) {
		H = ai
		goto j
	}
	n = w
	I = l
	J = w
	x = h
k:
	aj = 1
	K = i + aj
	ak = v + 4
	L = d + J
	N = int32(uint32(x) >> (uint(n) % 32))
	O = int32(int64(int32(uint32(I)>>(uint(n)%32))) | int64(x<<(uint(32-n)%32)))
	if O != aj {
		d = L
		h = N
		e = f
		v = ak
		l = O
		i = K
		goto h
	}
	if N != 0 {
		d = L
		h = N
		e = f
		v = ak
		l = O
		i = K
		goto h
	}
	o = L
	p = K
	q = f
	goto d
E:
	o = d
	p = i
	q = e
	goto d
j:
	n = H - 32
	I = h
	J = H
	x = 0
	goto k
F:
	ag = base.I32_ctz(h)
	if ag == 0 {
		ah = 0
		n = ah
		I = l
		J = ah
		x = h
		goto k
	}
	H = ag + 32
	goto j
r:
	b = an
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	base.MemoryCopy(m, aK, am, b)
	goto u
w:
	base.MemoryCopy(m, R, S, b)
	goto x
y:
	base.MemoryCopy(m, S, B, b)
	goto z
A:
	if A == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(T))) = b + B
	goto B
G:
	aL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	base.MemoryCopy(m, B, aL, b)
	goto H
}
