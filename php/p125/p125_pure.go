//go:build !arm64 && !amd64

package p125

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p124"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var ac, ad, l, n, o, ae, af, ag, p, d, ah, ai, q, r, s, aj int32
	var ak, al, am, an, ao, e int32
	var ap, t, f, u, v, w, x, y, g, z, A, B, b, aq, C, ar int64
	var as, h, at, au, D, E, F, G, H, I, J, av, K, i, L, N int64
	var O, P, Q, j, R, S, T, c, aw, U, ax, ay, k, az, aA, V int64
	var W, X, Y, Z, aa, ab, aB int64
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ac - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		e = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	return
b:
	e = 1
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = Fn310(m, l1, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	K = l1 + base.I64_extend_i32_s(q)
	i = 86400
	L = base.I64_div_s(K, i)
	N = K - L*i
	O = N >> 63
	P = O&i + N
	r = base.I32_wrap_i64(P)
	s = 60
	aj = base.I32_rem_u_s(r, s)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aj)
	ak = base.I32_div_u_s(r, int32(3600))
	Q = base.I64_extend_i32_u(ak)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	al = base.I32_div_s(base.I32_wrap_i64(Q*4294963696+P), s)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(al)
	j = L + O
	R = j + 719468
	if j < -719468 {
		goto f
	}
	S = R
g:
	T = base.I64_div_s(S, int64(146097))
	c = T*-146097 + R
	aw = base.I64_div_u_s(c, int64(36524))
	U = 1460
	ax = base.I64_div_u_s(c, U)
	ay = base.I64_div_u_s(c, int64(146096))
	k = c + aw - (ax + ay)
	az = base.I64_div_u_s(k, U)
	aA = base.I64_div_u_s(k, int64(36500))
	V = base.I64_div_u_s(k, int64(365))
	W = c - az + aA + V*-365
	X = W*5 + 2
	if uint64(X) < 1530 {
		goto h
	}
	Y = -9
i:
	Z = 153
	aa = base.I64_div_u_s(X, Z)
	ab = Y + aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	aB = base.I64_div_u_s(aa*Z+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W - aB + 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(ab < 3)) + (V + T*400)
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn326(m, l0, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn328(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = 3600
	ap = int64(*(*int32)(unsafe.Add(a, uint32(l0)+56)))
	t = base.I64_extend_i32_s(ad*l) + (l1 + ap)
	f = 86400
	u = base.I64_div_s(t, f)
	v = t - u*f
	w = v >> 63
	x = w&f + v
	n = base.I32_wrap_i64(x)
	o = 60
	ae = base.I32_rem_u_s(n, o)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(ae)
	af = base.I32_div_u_s(n, l)
	y = base.I64_extend_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	ag = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), o)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(ag)
	g = u + w
	z = g + 719468
	if g < -719468 {
		goto j
	}
	A = z
k:
	B = base.I64_div_s(A, int64(146097))
	b = B*-146097 + z
	aq = base.I64_div_u_s(b, int64(36524))
	C = 1460
	ar = base.I64_div_u_s(b, C)
	as = base.I64_div_u_s(b, int64(146096))
	h = b + aq - (ar + as)
	at = base.I64_div_u_s(h, C)
	au = base.I64_div_u_s(h, int64(36500))
	D = base.I64_div_u_s(h, int64(365))
	E = b - at + au + D*-365
	F = E*5 + 2
	if uint64(F) < 1530 {
		goto l
	}
	G = -9
m:
	H = 153
	I = base.I64_div_u_s(F, H)
	J = G + I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	av = base.I64_div_u_s(I*H+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E - av + 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(J < 3)) + (D + B*400)
	goto b
j:
	A = g + 573372
	goto k
l:
	G = 3
	goto m
a:
	return
f:
	S = j + 573372
	goto g
h:
	Y = 3
	goto i
}
func Fn448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, W, b, X, Y, Z, aa, l, ab, y, ac, h, n, o, z, A int32
	var B, ad, C, ae, u, af, D, ag, E, F, ah, c, G, ai, p, aj int32
	var ak, H, al, I, am, an, ao, i, ap, J, aq, K, L, ar, d, N int32
	var as, q, at, au, O, av, v, aw, e, ax, ay, az, aA, aB, P, aC int32
	var j, k, aD, Q, aE, R, aF, S, T, aG, f, U, aH, r, aI, aJ int32
	var V, aK, s, t, aL, w, x, aM, aN, aO int32
	g = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	Y = Fn9560(m, X, 8580241, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn9485(m, aa+1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = ac
	n = l
	o = 0
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z {
	case 0:
		goto g
	default:
	case 10, 13:
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	A = 1
	h = h + A
	n = n + A
	goto f
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn14256(m, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15598(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn9438(m, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
i:
	if y == o {
		goto j
	}
	u = Fn16957(m, l, y-o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = Fn17006(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	e = Fn14229(m, 23329356)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ay = Fn16123(m, e, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto d
	}
	aA = Fn14237(m, e, 115, 0, b+20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Fn9485(m, j&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Q = k + 16
	if j != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(j+Q))) = uint8(aE)
	s = i
	t = e
e:
	Fn14205(m, u)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = s
	x = t
	goto c
g:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ad)
	goto i
h:
	B = 1
	h = h + B
	o = o + B
	goto f
j:
	C = 0
	Fn8924(m, C, 2, 9128722, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = g
	x = g
	goto c
k:
	D = Fn14949(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D != 0 {
		goto o
	}
p:
	I = 0
	Fn8924(m, I, 2, 9128736, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = g
	x = g
	goto c
o:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E == 0 {
		goto q
	}
	c = E
r:
	G = D
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = base.I32_rem_s(ai+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aj == p {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c+p<<2))) = G
	H = Fn14949(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H != 0 {
		G = H
		goto s
	}
	goto p
q:
	F = Fn9514(m, 1, 72)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	c = F
	goto r
t:
	ak = base.I32_rem_s(base.I32_extend8_s(p+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	goto u
l:
	J = Fn14949(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J != 0 {
		goto v
	}
w:
	v = 0
	Fn8924(m, v, 2, 8410176, v)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = v
	t = g
	goto e
v:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K == 0 {
		goto x
	}
	d = K
y:
	N = J
z:
	as = *(*int32)(unsafe.Add(a, uint32(d)+64))
	q = base.I32_rem_s(as+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q
	at = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if at == q {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d+q<<2))) = N
	O = Fn14949(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O != 0 {
		N = O
		goto z
	}
	goto w
x:
	L = Fn9514(m, 1, 72)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	d = L
	goto y
A:
	au = base.I32_rem_s(base.I32_extend8_s(q+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = au
	goto B
d:
	R = Fn14949(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R == 0 {
		s = i
		t = e
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == 0 {
		goto C
	}
	f = S
D:
	U = R
E:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+64))
	r = base.I32_rem_s(aH+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aI == r {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = U
	V = Fn14949(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if V != 0 {
		U = V
		goto E
	}
	s = i
	t = e
	goto e
m:
	base.MemoryCopy(m, Q, aC, j)
	goto n
C:
	T = Fn9514(m, 1, 72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	f = T
	goto D
F:
	aJ = base.I32_rem_s(base.I32_extend8_s(r+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aJ
	goto G
}
func Fn468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, A, b, B, C, D, o, E, F, G, f, H, I, p, J, q int32
	var K, r, L, N, O, s, t, P, Q, R, S, T, l, U, V, W int32
	var n, X, u, Y, v, w, Z, e, x, aa, g, ab, ac, y, ad, h int32
	var ae, z, af, i, j, ag, ah, ai, aj, k, ak, al, am, an int32
	var d int64
	_ = ak
	c = 0
	A = m.G0
	b = A - 4240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 4160
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 4168
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4164
	C = Fn9560(m, B, 9289527, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if o < 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	f = Fn526(m, F, 0, G, o, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	L = Fn27955(m, r)
	a = m.M
	if L != q {
		goto i
	}
	N = Fn8905(m, r, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	s = 2
	t = 8738233
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn443(m, 2, s, 8580213, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15598(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 4240
	return
a:
	return
f:
	Fn9533(m, 3, 8750114, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if I == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	p = 0
	Fn8924(m, p, 2, 9205539, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	V = Fn513(m, b+4176, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		k = l
		goto c
	}
	n = Fn14281(m, b+48, 8425703)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if h == 0 {
		i = h
		j = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ae == 0 {
		i = h
		j = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if z != 0 {
		i = h
		j = z
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	i = af
	j = 23372664
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ah = Fn16150(m, n, f, j, i, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto o
	}
	Fn441(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
p:
	k = n
c:
	ak = Fn14230(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15598(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn514(m, b+4176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(K)
	goto e
j:
	R = Fn8907(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
	Fn15598(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	s = 1
	t = 8540414
	goto k
n:
	u = Fn14949(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u == 0 {
		k = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == 0 {
		goto q
	}
	e = v
r:
	x = u
s:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+64))
	g = base.I32_rem_s(aa+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = g
	ab = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ab == g {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e+g<<2))) = x
	y = Fn14949(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if y != 0 {
		x = y
		goto s
	}
	k = 0
	goto c
q:
	w = Fn9514(m, 1, 72)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	e = w
	goto r
t:
	ac = base.I32_rem_s(base.I32_extend8_s(g+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ac
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto p
}
func Fn488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, l, k, J, K, n, L, d, N, O, P int32
	var Q, R, S, T, U, V, W, o, X, p, q, Y, e, r, Z, i int32
	var aa, ab, s, t, ac, u, c, ad, v, ae, af, ag, ah, w, ai, x int32
	var aj, y, ak, z, A, al, f, B, am, j, an, ao, C, D, ap, aq int32
	var ar, as, g, at, au, av, h, aw, ax int32
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	G = Fn9560(m, F, 8701570, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = 0
	k = Fn526(m, I, l, 9355702, l, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn15648(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	O = Fn15670(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = Fn16395(m, d, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = Fn15672(m, d, 0, b+24, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < V {
		goto h
	}
c:
	o = Fn14949(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p == 0 {
		goto j
	}
	e = p
k:
	r = o
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	i = base.I32_rem_s(Z+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = i
	aa = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aa == i {
		goto m
	}
n:
	s = 2
	*(*int32)(unsafe.Add(a, uint32(e+i<<(uint(s)%32)))) = r
	t = Fn14949(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t != 0 {
		r = t
		goto l
	}
	h = s
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	Fn15645(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15598(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
a:
	return
g:
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if K == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
o:
	n = 0
	Fn8924(m, n, 2, 8408926, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn9485(m, u&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = Fn15672(m, d, v, b+24, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aq))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if at != 0 {
		goto r
	}
	Fn11797(m, g+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
f:
	h = 3
	goto b
i:
	h = 2
	goto b
j:
	q = Fn9514(m, 1, 72)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	e = q
	goto k
m:
	ab = base.I32_rem_s(base.I32_extend8_s(i+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ab
	goto n
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto d
	}
	if w&128 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	y = Fn14949(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z == 0 {
		goto u
	}
	f = z
v:
	B = y
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)+64))
	j = base.I32_rem_s(am+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = j
	an = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if an == j {
		goto x
	}
y:
	C = 2
	*(*int32)(unsafe.Add(a, uint32(f+j<<(uint(C)%32)))) = B
	D = Fn14949(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if D != 0 {
		B = D
		goto w
	}
	h = C
	goto b
s:
	Fn27978(m, c)
	a = m.M
	goto d
t:
	h = 2
	goto b
u:
	A = Fn9514(m, 1, 72)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	f = A
	goto v
x:
	ao = base.I32_rem_s(base.I32_extend8_s(j+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ao
	goto y
r:
	Fn9637(m, g, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, W, b, r, X, s, Y, t, Z, u, v, w, x, aa, h, ab int32
	var ac, y, ad, ae, e, n, z, af, ag, ah, ai, A, B, aj, C, D int32
	var ak, al, am, E, c, an, ao, ap, i, o, F, d, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, g, aD, G, aE, aF, aG, H int32
	var aH, I, aI, J, K, j, aJ, aK, L, p, k, aL, N, aM, O, P int32
	var aN, l, Q, aO, aP, aQ, q, aR, R, S, aS, T, aT, aU, aV, aW int32
	var U, V, aX, aY, aZ, a0, a1 int32
	_, _, _, _ = ar, aD, aT, aX
	f = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	r = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != r {
		goto i
	}
	t = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 7 {
		goto j
	}
	u = 1
	v = t
	w = 9
	x = 6
k:
	Fn9525(m, w, u, 0, x, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.G0 = b + 80
	return
j:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ab == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if y != 0 {
		goto m
	}
	d = f
n:
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = Fn9569(m, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn11253(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	if d&1 != 0 {
		goto o
	}
p:
	if d&2 != 0 {
		goto q
	}
r:
	if d&4 != 0 {
		goto s
	}
t:
	if d&8 != 0 {
		goto u
	}
v:
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9645(m, az, aA, 8524245, 7, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aC - 8
	aD = 25531900
	G = 0
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aE&4 != 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
	J = *(*int32)(unsafe.Add(a, uint32(I+(aI|d)<<2)))
	if J == -1 {
		p = G
		goto e
	}
	K = J
x:
	j = K + I
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aJ != d {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aK != 0 {
		goto g
	}
	k = j
h:
	if k != 0 {
		goto y
	}
	N = Fn21426(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if P != 0 {
		goto z
	}
	T = N
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aT = Fn11299(m, 25531900, d, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
B:
	Fn11796(m, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
i:
	s = 1
	Fn9524(m, s, s)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		u = f
		v = f
		w = r
		x = 0
		goto k
	}
a:
	return
c:
	Fn11796(m, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
l:
	Fn9538(m, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
m:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = ae
	n = f
	z = y
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if af != 0 {
		goto D
	}
	o = n
E:
	F = z - 1
	if F != 0 {
		e = e + (ad<<1&8 ^ 24)
		n = o
		z = F
		goto C
	}
	d = o
	goto n
D:
	ag = Fn11630(m, e, b - -64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ai == 1 {
		goto F
	}
	switch ag - 2 {
	case 0:
		goto G
	case 1:
		i = 1
		goto d
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
	}
	Fn9533(m, 1, 8506524, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
F:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto K
	}
	C = e
	D = A
L:
	switch D&255 - 2 {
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
		E = 8710061
	}
ab:
	c = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn9532(m, 1, 8679313, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
Z:
	E = 8704188
	goto ab
N:
	c = 8779819
	goto b
M:
	c = 8799752
	goto b
U:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c = 8493834
	goto b
Y:
	c = 8894789
	goto b
X:
	c = 8890053
	goto b
R:
	c = 8414624
	goto b
W:
	c = 8837936
	goto b
V:
	c = 8838188
	goto b
T:
	c = 8868385
	goto b
Q:
	c = 8757634
	goto b
P:
	c = 8493975
	goto b
O:
	c = 8459706
	goto b
S:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c = am + 16
	goto b
K:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	D = aj
	goto L
d:
	o = n | i
	goto E
H:
	i = 2
	goto d
J:
	i = 8
	goto d
I:
	i = 4
	goto d
G:
	Fn9533(m, 1, 8849761, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
o:
	Fn9586(m, b+48, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
q:
	Fn9586(m, b+48, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
s:
	Fn9586(m, b+48, 5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto t
u:
	Fn9586(m, b+48, 6)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
ac:
	if uint32(q) <= 5 {
		goto ad
	}
	U = 8640581
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = 0
	aX = Fn10001(m, V, V, 8574485, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn21429(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
e:
	k = p
	goto h
w:
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(d) < uint32(aF) {
		goto af
	}
ag:
	k = 0
	goto h
af:
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	H = aG + d<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aH != 0 {
		p = H
		goto e
	}
	goto ag
ah:
	p = G
	goto e
g:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L != -1 {
		K = L
		goto x
	}
	goto ah
y:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	goto B
z:
	aN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	l = aN
	Q = P << 4
ai:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if aO != 0 {
		goto aj
	}
ak:
	R = 16
	S = Q - R
	if S != 0 {
		l = l + R
		Q = S
		goto ai
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	T = aS
	goto A
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	q = Fn21428(m, aP, 1, b+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if q != 0 {
		goto ac
	}
	goto ak
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[21])))
	U = aW
	goto ae
}
func Fn1145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, W, b, X, Y, Z, f, n, v, aa, ab, ac, j, w, k, ad int32
	var x, g, y, ae, af, ag, z, ah, A, B, ai, c, aj, ak, o, al int32
	var C, am, an, ao, p, D, E, F, G, ap, aq, ar, h, as, q, at int32
	var au, av, r, H, s, t, I, aw, J, l, K, ax, ay, L, az, aA int32
	var aB, aC, N, O, P, Q, aD, aE, aF, u, R, aG, aH, S, d, e int32
	var aI, aJ, aK, aL, aM, aN, aO, T, U, V, aP, aQ, aR int32
	i = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	Y = Fn9560(m, X, 9051825, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = f - 16
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w == 0 {
		goto e
	}
	k = w
k:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ad == 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if x != 0 {
		k = x
		goto k
	}
e:
	g = 0
m:
	if g == 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = Fn1549(m, af, ag, b+36, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	B = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c = Fn12426(m, j, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		d = B
		e = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if al == 0 {
		d = B
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if C == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if am != 2 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto r
	}
	D = Fn27955(m, p)
	a = m.M
	E = 0
	if E < D {
		goto s
	}
	F = E
t:
	G = F
u:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = Fn1345(m, ao+8, p, G, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	d = 0
	e = c
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[aJ].(func(*base.Module, int32))(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[aM].(func(*base.Module, int32))(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
	Fn1506(m, e, l1, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn11869(m, 0, 9034556, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if aH&65535 != 2 {
		goto x
	}
	S = z
y:
	d = S
	e = i
	goto b
g:
	R = 0
	Fn8924(m, R, 2, 8468991, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	g = k
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if y == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if ae != 2 {
		goto g
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if A != 0 {
		goto w
	}
	d = 14
	e = i
	goto b
q:
	Fn1201(m, 11, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
f:
	h = Fn12480(m, g, o+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if at == 5 {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 8708488
	if r == H {
		goto B
	}
	if r == 0 {
		goto C
	}
	s = r
	t = H
D:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I != aw {
		goto E
	}
	J = 1
	if I != 0 {
		s = s + J
		t = t + J
		goto D
	}
	l = 1
d:
	if l == 0 {
		goto F
	}
G:
	if h != 0 {
		goto H
	}
	K = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = Fn12404(m, K, ax+16, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn365(m, j, L)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	d = K
	e = c
	goto b
r:
	G = 0
	goto u
s:
	F = D
	goto t
F:
	if h == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aB == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	d = 0
	e = c
	goto b
z:
	au = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if au^1852599672|(av^115) == 0 {
		goto G
	}
	goto A
B:
	l = 1
	goto d
C:
	l = 0
	goto d
E:
	l = 0
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	d = 0
	e = c
	goto b
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = aC + 16
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 0 {
		goto I
	}
	P = 8472682
J:
	Q = Fn12404(m, g, N, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if Q == 0 {
		goto K
	}
	u = Q
L:
	if u != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	d = 14
	e = c
	goto b
I:
	P = O
	goto J
K:
	aE = Fn1551(m, g, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = aE
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	d = 0
	e = c
	goto b
x:
	S = 14
	goto y
v:
	Fn12414(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if T != 0 {
		goto N
	}
i:
	V = 9908232
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	Fn1201(m, d, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
N:
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U != 0 {
		V = U
		goto O
	}
	goto i
	goto i
}
func Fn1907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, Y, b, Z, B, aa, e, ab, f, c, ac, ad, g, ae, C, af int32
	var k, l, D, E, F, h, G, i, H, ag, n, ah, ai, aj, o, ak int32
	var al, am, an, I, ao, p, ap, aq, ar, as, J, at, q, au, av, aw int32
	var ax, K, ay, r, az, s, aA, t, aB, aC, u, aD, L, d, v, j int32
	var w, x, aE, aF, N, aG, O, aH, P, Q, R, S, T, U, V, W int32
	var y, X, z int32
	A = 0
	Y = m.G0
	b = Y - 48
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 4 {
		goto i
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto j
	}
	n = c
k:
	if n == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, ai+16, 0, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
i:
	B = 4
	Fn9524(m, B, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto b
	}
a:
	return
c:
	o = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto m
	}
	am = Fn9548(m, o, b+44, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	I = 0
	Fn9525(m, 9, 2, I, I, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if g == c {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ae&1 != 0 {
		goto n
	}
	F = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(h == c)
	if h == c {
		i = G
		goto d
	}
	if h != 0 {
		F = h
		goto o
	}
	i = G
d:
	H = i
p:
	if H != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	n = ag
	goto k
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if C == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = af
	l = C - 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = base.B2i32(D == c)
	if D == c {
		i = E
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	i = E
	goto d
q:
	H = 0
	goto p
l:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
e:
	p = l0 + 80
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap == 4 {
		goto s
	}
	ar = Fn9548(m, p, b+40, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	J = 0
	Fn9525(m, 9, 3, J, J, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	goto e
f:
	q = l0 + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if au == 4 {
		goto t
	}
	aw = Fn9548(m, q, b+36, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	K = 0
	Fn9525(m, 9, 4, K, K, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
s:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(r) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(s) {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(t) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if aD == 0 {
		goto x
	}
	z = s<<8 + r<<16 + t
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	d = u + 6200
	v = 1
	j = A
	w = A
	x = -1
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if aE == 0 {
		goto A
	}
	V = v
	W = j
	y = x
B:
	X = w + 1
	if L != X {
		d = d + 4
		v = V
		j = W
		w = X
		x = y
		goto z
	}
	z = y
	goto h
x:
	L = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 0 < L {
		goto y
	}
	z = -1
	goto h
A:
	aF = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	N = aF - s
	aG = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	O = aG - r
	aH = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	P = aH - t
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = N*N + O*O + P*P + Q*Q
	S = v | base.B2i32(R < j)
	if S != 0 {
		goto C
	}
	T = j
D:
	if S != 0 {
		goto E
	}
	U = x
F:
	V = 0
	W = T
	y = U
	goto B
C:
	T = R
	goto D
E:
	U = w
	goto F
}
func Fn1920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, v, Q, d, R, e, c, S, T, f, U, w, V, i int32
	var j, x, y, z, g, A, h, B, W, k, X, l, Y, Z, aa, ab int32
	var C, ac, ad, ae, n, af, ag, ah, ai, D, aj, o, ak, al, am, an int32
	var E, ao, p, ap, aq, ar, as, F, at, q, au, av, aw, ax, G, ay int32
	var r, az, aA, aB, aC, H, aD, s, aE, I, aF, aG, J, aH, aI, K int32
	var aJ, aK, aL, aM, aN, aO, t, aP, L, u, aQ, N, aR int32
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 8 {
		goto k
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto l
	}
	k = c
m:
	if k != 0 {
		goto n
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
k:
	v = 8
	Fn9524(m, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == 4 {
		goto o
	}
	ah = Fn9548(m, n, b+24, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	D = 0
	Fn9525(m, 9, 3, D, D, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, ad+16, 0, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto p
	}
	aa = Fn9548(m, l, b+28, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	C = 0
	Fn9525(m, 9, 2, C, C, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if f == c {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&1 != 0 {
		goto q
	}
	z = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto d
	}
	if g != 0 {
		z = g
		goto r
	}
	h = A
d:
	B = h
s:
	if B != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	k = W
	goto m
q:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = V
	j = w - 1
u:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = base.B2i32(x == c)
	if x == c {
		h = y
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto u
	}
	h = y
	goto d
t:
	B = 0
	goto s
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	goto e
f:
	o = l0 + 96
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == 4 {
		goto v
	}
	am = Fn9548(m, o, b+20, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	E = 0
	Fn9525(m, 9, 4, E, E, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	goto f
g:
	p = l0 + 112
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ap == 4 {
		goto w
	}
	ar = Fn9548(m, p, b+16, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto h
	}
	F = 0
	Fn9525(m, 9, 5, F, F, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
v:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	goto g
h:
	q = l0 + 128
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if au == 4 {
		goto x
	}
	aw = Fn9548(m, q, b+12, 6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto i
	}
	G = 0
	Fn9525(m, 9, 6, G, G, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
w:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	goto h
i:
	r = l0 + 144
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if az == 4 {
		goto y
	}
	aB = Fn9548(m, r, b+8, 7)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto j
	}
	H = 0
	Fn9525(m, 9, 7, H, H, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	goto i
j:
	s = l0 + 160
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aE == 4 {
		goto z
	}
	aF = Fn9548(m, s, b+4, 8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = aI
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = base.I32_rem_s(t, int32(360))
	if t < 0 {
		goto C
	}
	L = t
D:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = base.I32_rem_s(u, int32(360))
	if u < 0 {
		goto E
	}
	N = u
F:
	Fn2126(m, aK, aL, aM, aN, aO, L, N, K, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	goto j
z:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	K = I
	goto B
A:
	J = 0
	Fn9525(m, 9, 8, J, J, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	L = aP
	goto D
E:
	N = aQ
	goto F
}
func Fn2114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, f, am, an, u, v, ao, k, w, l, n, ap, x, aq, y, ar int32
	var c, z, A, B, C, D, E, as, F, G, H, b, o, p, g, q int32
	var at, au, I, av, J, aw, K, ax, L, N, O, P, Q, r, R, S int32
	var T, h, U, V, W, ay, X, s, Y, Z, aa, i, ab, d, ac, j int32
	var az, ad, aA, ae, aB, aC, af, ag, e, aD, ah, t, ai, aj, aE, aF int32
	var ak int32
	al = m.G0
	f = al - 1024
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if am != 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[24])))
		if an != 0 {
		} else {
			base.MemoryFill(m, f, int32(255), int32(1024))
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if 0 < u {
				v = 6200
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				k = ao
				w = u
				l = 0
				for {
					if 0 < k {
						n = 0
						for {
							ap = *(*int32)(unsafe.Add(a, uint32(l0)))
							x = 2
							aq = *(*int32)(unsafe.Add(a, uint32(ap+l<<(uint(x)%32))))
							y = aq + n
							ar = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
							c = ar << (uint(x) % 32)
							z = f + c
							A = *(*int32)(unsafe.Add(a, uint32(z)))
							if A == -1 {
								B = *(*int32)(unsafe.Add(a, uint32(c+(l0+v))))
								C = *(*int32)(unsafe.Add(a, uint32(c+(l0+2064))))
								D = *(*int32)(unsafe.Add(a, uint32(c+(l0+1040))))
								E = *(*int32)(unsafe.Add(a, uint32(c+(l0+16))))
								as = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[24])))
								if as == 0 {
									F = -1
									G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
									if G <= 0 {
										h = F
									} else {
										H = 0
										b = l1 + v
										o = H
										p = F
										g = H
										q = 1
										for {
											at = *(*int32)(unsafe.Add(a, uint32(b-3112)))
											if at == 0 {
												au = *(*int32)(unsafe.Add(a, uint32(b-5160)))
												I = au - D
												av = *(*int32)(unsafe.Add(a, uint32(b-6184)))
												J = av - E
												aw = *(*int32)(unsafe.Add(a, uint32(b-4136)))
												K = aw - C
												ax = *(*int32)(unsafe.Add(a, uint32(b)))
												L = ax - B
												N = I*I + J*J + K*K + L*L
												O = q | base.B2i32(N < g)
												if O != 0 {
													P = N
												} else {
													P = g
												}
												if O != 0 {
													Q = o
												} else {
													Q = p
												}
												r = Q
												R = P
												S = 0
											} else {
												r = p
												R = g
												S = q
											}
											T = o + 1
											if G != T {
												b = b + 4
												o = T
												p = r
												g = R
												q = S
												continue
											}
											break
											break
										}
										h = r
									}
								} else {
									h = D<<8 + E<<16 + C + B<<24
								}
								*(*int32)(unsafe.Add(a, uint32(z))) = h
								U = h
							} else {
								U = A
							}
							*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
							V = n + 1
							W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
							if V < W {
								n = V
								continue
							}
							break
							break
						}
						ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						X = W
						s = ay
					} else {
						X = k
						s = w
					}
					Y = l + 1
					if Y < s {
						k = X
						w = s
						l = Y
						continue
					}
					break
					break
				}
			} else {
			}
			Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			if 0 < Z {
				aa = 0
				i = aa
				ab = aa
				for {
					d = l0 + i
					ac = 16
					j = l1 + i
					az = *(*int32)(unsafe.Add(a, uint32(j+ac)))
					*(*int32)(unsafe.Add(a, uint32(d+ac))) = az
					ad = 2064
					aA = *(*int32)(unsafe.Add(a, uint32(j+ad)))
					*(*int32)(unsafe.Add(a, uint32(d+ad))) = aA
					ae = 1040
					aB = *(*int32)(unsafe.Add(a, uint32(j+ae)))
					*(*int32)(unsafe.Add(a, uint32(d+ae))) = aB
					aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
					*(*int32)(unsafe.Add(a, uint32(d+3088))) = 0
					*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = aC
					af = ab + 1
					ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					if af < ag {
						i = i + 4
						ab = af
						continue
					}
					break
					break
				}
				e = ag
			} else {
				e = Z
			}
			aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if e < aD {
				ah = e
				t = e<<2 + l0 + 3088
				for {
					ai = 1
					*(*int32)(unsafe.Add(a, uint32(t))) = ai
					aj = ah + ai
					aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					if aj < aE {
						ah = aj
						t = t + 4
						continue
					}
					break
					break
				}
				aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				ak = aF
			} else {
				ak = e
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
		}
	}
	m.G0 = f + 1024
	return
}
func Fn2336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, aF, aG, aH, ab, aI, ac, d, ad, ae, n, e, o, f, p int32
	var aJ, aK, q, af, ag, ah, j, k, aL, aM, aN, ai, aj, aO, r, ak int32
	var aP, al, am, g, h, an, ao, s, aQ, t, aR, u, aS, v, ap, w int32
	var aT, aq, l, aU, x, aV, y, aW, z, ar, A, aX, B, aY, C, aZ int32
	var D, E, F, a0, a1, a2, as, G, a3, H, a4, I, a5, J, at, a6 int32
	var a7, au, av, a8, a9, aw, c, ba, bb, bc, bd, ax, be, bf, K, bg int32
	var L, bh, N, bi, O, ay, P, bj, Q, bk, R, bl, S, az, bm, bn int32
	var T, bo, U, bp, V, bq, W, aA, X, br, Y, bs, Z, bt, aa, aB int32
	var bu, i, bv, bw, bx, by, bz, aC, aD int32
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF&1 == 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	if aH != 0 {
		goto q
	}
	ab = 0
r:
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	if aI != 0 {
		goto s
	}
	ac = 0
t:
	if (aG|ab|ac)&8 != 0 {
		aD = -1
		goto u
	}
	d = *(*int32)(unsafe.Add(a, _consts[29]))
	if d == 0 {
		goto f
	}
	ad = 9212259
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 0 {
		goto v
	}
	ah = ad
w:
	j = ah
	k = 0
d:
	aL = Fn27806(m, k)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aN = Fn27806(m, aM)
	a = m.M
	if aL-aN != 0 {
		goto f
	}
	ai = 59
	aj = Fn27947(m, d, ai)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aO == ai {
		goto x
	}
	r = 0
y:
	if r != 0 {
		goto z
	}
	ak = 0
A:
	g = d
	h = ak
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an&9 != 1 {
		goto C
	}
	ao = 0
D:
	if ao != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if s != 0 {
		goto E
	}
F:
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if t != 0 {
		goto G
	}
H:
	u = *(*int32)(unsafe.Add(a, _consts[32]))
	if u != 0 {
		goto I
	}
J:
	v = 9164328
g:
	ap = v
K:
	w = Fn27963(m, ap, 9215177)
	a = m.M
	if w != 0 {
		goto L
	}
	if h == 0 {
		goto M
	}
	as = h
N:
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	if G != 0 {
		goto O
	}
P:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	if H != 0 {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if I != 0 {
		goto S
	}
T:
	J = 9164328
h:
	at = J
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	a6 = Fn11843(m, b+44, 0, 8559865, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	au = a6
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto a
	}
	a8 = Fn9095(m, av, au, 0, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(aw)
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == aw {
		goto a
	}
	switch int32(3) {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	default:
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = be | 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, _consts[30]))
	if K != 0 {
		goto ab
	}
ac:
	L = *(*int32)(unsafe.Add(a, _consts[31]))
	if L != 0 {
		goto ad
	}
ae:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if N != 0 {
		goto af
	}
ag:
	O = 9164328
i:
	ay = O
ah:
	P = *(*int32)(unsafe.Add(a, _consts[34]))
	if P != 0 {
		goto ai
	}
aj:
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	if Q != 0 {
		goto ak
	}
al:
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	if R != 0 {
		goto am
	}
an:
	S = 9164328
j:
	az = S
ao:
	bm = Fn2337(m, bf, ax, b+40, ay, az)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	if T != 0 {
		goto ap
	}
aq:
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	if U != 0 {
		goto ar
	}
as:
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if V != 0 {
		goto at
	}
au:
	W = 9164328
k:
	aA = W
av:
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	if X != 0 {
		goto aw
	}
ax:
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
	if Y != 0 {
		goto ay
	}
az:
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	if Z != 0 {
		goto aA
	}
aB:
	aa = 9164328
l:
	aB = aa
aC:
	Fn2340(m, bm, aA, aB)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto aD
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC
e:
	aD = 0
u:
	m.G0 = b + 48
	return aD
q:
	ab = 16
	goto r
s:
	ac = 32
	goto t
f:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aP == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	if al != 0 {
		goto aE
	}
	am = 8708630
aF:
	g = am
	h = 0
	goto B
v:
	n = d + 1
	e = ad
	o = 4
	f = ae
aG:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p == 0 {
		j = e
		k = f
		goto d
	}
	if o == 0 {
		j = e
		k = f
		goto d
	}
	if f != p {
		goto aH
	}
aI:
	q = 1
	af = e + q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag != 0 {
		n = n + q
		e = af
		o = o - q
		f = ag
		goto aG
	}
	ah = af
	goto w
aH:
	aJ = Fn27806(m, f)
	a = m.M
	aK = Fn27806(m, p)
	a = m.M
	if aJ != aK {
		j = e
		k = f
		goto d
	}
	goto aI
x:
	r = aj
	goto y
z:
	ak = r - d
	goto A
aE:
	am = al
	goto aF
C:
	ao = an & 2
	goto D
E:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ != 0 {
		ap = s
		goto K
	}
	goto F
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR != 0 {
		v = t
		goto g
	}
	goto H
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aS != 0 {
		v = u
		goto g
	}
	goto J
L:
	if h == 0 {
		goto aJ
	}
	aq = h
aK:
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	if l == 0 {
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aU == 0 {
		goto m
	}
	E = l
	F = w - l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	a0 = Fn11843(m, b+44, 0, 8557568, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	au = a0
	goto V
aJ:
	aT = Fn27955(m, g)
	a = m.M
	aq = aT
	goto aK
m:
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	if x != 0 {
		goto aL
	}
aM:
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	if y != 0 {
		goto aN
	}
aO:
	z = 9164328
o:
	ar = w - z
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	if A != 0 {
		goto aP
	}
aQ:
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	if B != 0 {
		goto aR
	}
aS:
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	if C != 0 {
		goto aT
	}
aU:
	D = 9164328
p:
	E = D
	F = ar
	goto n
aL:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aV != 0 {
		z = x
		goto o
	}
	goto aM
aN:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aW != 0 {
		z = y
		goto o
	}
	goto aO
aP:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aX != 0 {
		E = A
		F = ar
		goto n
	}
	goto aQ
aR:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aY != 0 {
		D = B
		goto p
	}
	goto aS
aT:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aZ != 0 {
		D = C
		goto p
	}
	goto aU
b:
	return 0
M:
	a2 = Fn27955(m, g)
	a = m.M
	as = a2
	goto N
O:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 != 0 {
		at = G
		goto U
	}
	goto P
Q:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 != 0 {
		J = H
		goto h
	}
	goto R
S:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a5 != 0 {
		J = I
		goto h
	}
	goto T
c:
	goto a
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd | 8192
	goto c
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc & -81
	goto c
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, 0)) = bb
	goto c
X:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, 0)) = ba
	goto c
W:
	*(*int32)(unsafe.Add(a, 0)) = c + 32
	goto c
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bg != 0 {
		ay = K
		goto ah
	}
	goto ac
ad:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bh != 0 {
		O = L
		goto i
	}
	goto ae
af:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bi != 0 {
		O = N
		goto i
	}
	goto ag
ai:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bj != 0 {
		az = P
		goto ao
	}
	goto aj
ak:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bk != 0 {
		S = Q
		goto j
	}
	goto al
am:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bl != 0 {
		S = R
		goto j
	}
	goto an
ap:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bo != 0 {
		aA = T
		goto av
	}
	goto aq
ar:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bp != 0 {
		W = U
		goto k
	}
	goto as
at:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq != 0 {
		W = V
		goto k
	}
	goto au
aw:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if br != 0 {
		aB = X
		goto aC
	}
	goto ax
ay:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bs != 0 {
		aa = Y
		goto l
	}
	goto az
aA:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bt != 0 {
		aa = Z
		goto l
	}
	goto aB
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = Fn9495(m, i+16, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bw
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = by
	Fn9438(m, i)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, ab, ac, A, i, j, ad, B, ae, C, o, g, af, D, ag int32
	var u, v, E, F, G, p, H, q, I, w, J, ah, ai, aj, K, ak int32
	var L, al, r, h, am, N, an, x, y, O, P, Q, s, R, t, S int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, T, b, k, aA int32
	var l, U, V, aB, aC, aD, aE, aF, aG, W, e, aH, n, aI, aJ, aK int32
	var X, aL, aM, aN, aO, aP, aQ, aR, aS, aT, Y, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, Z, z, a2, d, a3, a4, f int32
	_, _ = aV, a3
	aa = m.G0
	c = aa - 80
	m.G0 = c
	if l0|l1 == 0 {
		goto k
	}
	C = 0
	if l0 == C {
		b = l1
		k = C
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if o != g {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if w == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	K = m.T0[aj].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto c
	}
	L = 0
	Fn2560(m, 8817622, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = L
c:
	m.G0 = c + 80
	return f
b:
	a3 = Fn26647(m, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = d
	goto c
d:
	Fn9438(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = z
	goto b
o:
	if k == 0 {
		d = e
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a0&64 != 0 {
		d = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		d = e
		goto b
	}
	z = e
	goto d
i:
	f = 0
	goto c
h:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24307284
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	U = 16
	V = b + U
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = Fn2390(m, c+U, V, aB, c+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == -1 {
		goto p
	}
	e = Fn24697(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	aL = Fn24691(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aL)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto o
	}
	Fn2560(m, 9296770, V)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aS&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aT - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = Fn26647(m, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	m.T0[aY].(func(*base.Module, int32))(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
j:
	b = T
	k = 1
	goto h
k:
	ab = Fn117(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = Fn27955(m, A)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	B = j + 16
	if i != 0 {
		goto r
	}
s:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(ae)
	T = j
	goto j
a:
	return 0
r:
	base.MemoryCopy(m, B, A, i)
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	if r != h {
		goto u
	}
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	ap = Fn2439(m, ao, l0-24, 0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = ap
	goto c
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if af&1 != 0 {
		goto w
	}
	G = o
x:
	p = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(p == g)
	if p == g {
		q = H
		goto f
	}
	if p != 0 {
		G = p
		goto x
	}
	q = H
f:
	I = q
y:
	if I == 0 {
		goto t
	}
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if D == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+288))
	u = ag
	v = D - 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	F = base.B2i32(E == g)
	if E == g {
		q = F
		goto f
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto A
	}
	q = F
	goto f
z:
	I = 0
	goto y
n:
	J = 0
	Fn2560(m, 8905265, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = J
	goto c
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+16, 6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = az
	goto j
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if am&1 != 0 {
		goto D
	}
	Q = r
E:
	s = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(s == h)
	if s == h {
		t = R
		goto g
	}
	if s != 0 {
		Q = s
		goto E
	}
	t = R
g:
	S = t
F:
	if S == 0 {
		goto B
	}
	goto v
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if N == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+288))
	x = an
	y = N - 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	P = base.B2i32(O == h)
	if O == h {
		t = P
		goto g
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto H
	}
	t = P
	goto g
G:
	S = 0
	goto F
C:
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if av != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 16
	Fn9532(m, l3, 8755462, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = 0
	goto c
p:
	Fn2560(m, 8757388, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if k == 0 {
		d = l
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aF&64 != 0 {
		d = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W == 0 {
		z = l
		goto d
	}
	d = l
	goto b
q:
	n = 0
	Fn2560(m, 8816974, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if k == 0 {
		d = n
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 != 0 {
		d = n
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aK - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		z = n
		goto d
	}
	d = n
	goto b
}
func Fn2806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, I, u, J, e, K, v, w, L, x, N, f, y, z, O int32
	var k, l, n, o, P, A, B, Q, R, g, S, b, c, C, T, U int32
	var p, V, q, W, X, Y, D, Z, E, aa, d, r, ab, ac, ad, ae int32
	var h, af, ag, ah, s, ai, aj, ak, al, F, am, an, G, i, ao, ap int32
	var aq, ar, as, at, H int32
	var au, av int64
	j = 0
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != t {
		goto h
	}
	e = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 6 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		f = x
		goto d
	}
	N = *(*int32)(unsafe.Add(a, 12))
	A = 0
	B = N
j:
	if B != 0 {
		goto k
	}
	Q = Fn2382(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
l:
	S = m.G0
	b = S - 224
	m.G0 = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	C = 40
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 165
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 109
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(c)
	if g == c {
		goto m
	}
	p = g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	V = Fn27955(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	au = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	q = 0
	Fn26434(m, b+16, b+156, b+100, q, q, q, b+212)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if X <= 0 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if D == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	E = Fn27963(m, 23951200, Z)
	a = m.M
	if E == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	switch aa - 43 {
	case 0:
		goto q
	default:
	case 2:
		i = 0
		goto b
	}
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 45
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(d)
	r = b + 216
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(r))) = 23948564
	Fn25568(m, g, r, b+212)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if 0 < ac {
		s = d
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	av = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	h = 0
	Fn26434(m, b+8, h, b+100, h, h, h, b+212)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if 0 < ag {
		s = d
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	s = base.B2i32(ah != 0)
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ai != 0 {
		goto r
	}
s:
	if s != 0 {
		goto g
	}
	i = 0
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ao != 0 {
		goto t
	}
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if ar != 0 {
		goto v
	}
w:
	m.G0 = b + 224
	if i != 0 {
		goto x
	}
	H = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	return
c:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
h:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		k = t
		l = j
		n = j
		o = j
		goto c
	}
a:
	return
d:
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = Fn27955(m, f+y)
	a = m.M
	if z == O {
		A = f
		B = z
		goto j
	}
	k = 9
	l = e
	n = 1
	o = y
	goto c
i:
	v = 1
	w = Fn9542(m, e, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto d
	}
	k = 9
	l = e
	n = v
	o = 16
	goto c
k:
	g = A + 16
	goto l
m:
	T = Fn25518(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = T
	goto n
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = Fn25714(m, 4106, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if uint32(F) <= 211 {
		goto z
	}
	G = 0
A:
	i = G
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y != 0 {
		goto g
	}
	goto p
q:
	i = 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[39]))))
	G = an & 1
	goto A
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn25407(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn25407(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	H = 3
	goto y
}
func Fn2924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, q, d, r, s, e, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, f, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, v, x, z, B, D, F, H, J, L, O, Q, S, U, W, Y
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aa, ac, ae, ag, ai, ak, am, ao, aq, as, au, aw, ay
	h = m.G0
	b = h - 336
	m.G0 = b
	base.MemoryFill(m, b+4, int32(0), int32(332))
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8835937, 16, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 20849344
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn9619(m, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 2084
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	base.MemoryFill(m, b+4, int32(0), int32(332))
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8647244, 13, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	r = Fn9617(m, b+4, n, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = r
	e = 1
	t = Fn9949(m, 9098134, 12, e, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9949(m, 9064341, 12, 2, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9949(m, 9041174, 13, 4, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9022031, 13, 8, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9029043, 17, 16, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9949(m, 9086420, 18, 32, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9050049, 22, 64, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9022749, 17, 128, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9115854, 22, 256, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9055244, 28, 512, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9949(m, 9070296, 27, 1024, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9039784, 31, 2048, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	S = Fn9949(m, 9011877, 20, f, f, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9949(m, 9094756, 21, 2, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9949(m, 9106730, 24, 1048576, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9949(m, 9103511, 28, 2097152, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9949(m, 9055224, 19, 4194304, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9949(m, 9108388, 15, 0, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = 1
	ae = Fn9949(m, 9089300, 16, g, g, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9949(m, 9092698, 25, 2, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9949(m, 9062050, 20, 3, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9949(m, 9013781, 17, 4, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9949(m, 9161485, 15, 5, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9949(m, 9071425, 20, 6, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9949(m, 9074671, 21, 7, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9949(m, 9107699, 27, 8, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9949(m, 9109739, 32, 9, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9949(m, 9172596, 16, 10, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9949(m, 9075636, 26, 11, 1, l1)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, ab, e, q, f, B, r, C, g, ac, D, E, ad, F, G int32
	var H, ae, I, af, J, h, s, i, K, t, L, j, ag, N, O, ah int32
	var P, Q, ai, k, u, R, v, w, x, l, d, S, y, T, n, aj int32
	var U, V, ak, W, o, X, z, Y, p, al, Z, aa, am, A, an int32
	c = l2
	b = l2
d:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ab - 9 {
	case 0, 1, 23:
		u = c
		R = b
		goto c
	default:
		w = c
		x = b
	case 3:
		goto e
	case 4:
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 10
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = x - w
	if 0 < d {
		goto h
	}
	o = l
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(X) <= uint32(o) {
		goto j
	}
	aa = o
k:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(am)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = an - A
	return x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
c:
	v = R + 1
	if uint32(v) < uint32(l3) {
		c = u
		b = v
		goto d
	}
	w = u
	x = v
	goto g
b:
	u = k + 1
	R = k
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = b - c
	if 0 <= s {
		goto p
	}
	Q = h
q:
	ai = 10
	*(*uint8)(unsafe.Add(a, uint32(Q-1))) = uint8(ai)
	k = b
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = b - c
	if 0 <= q {
		goto r
	}
	G = e
s:
	H = 1
	ae = 10
	*(*uint8)(unsafe.Add(a, uint32(G-H))) = uint8(ae)
	I = b + H
	if uint32(l3) <= uint32(I) {
		k = b
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af == 10 {
		goto t
	}
	J = b
u:
	k = J
	goto b
r:
	f = q + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(B-e) <= uint32(f) {
		goto v
	}
	E = e
w:
	if f != 0 {
		goto x
	}
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = ad + f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	G = F
	goto s
v:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = q + (B - r) + 1025
	g = Fn3530(m, r, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + C
	D = g + (e - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	E = D
	goto w
a:
	return 0
x:
	base.MemoryCopy(m, E, c, f)
	goto y
t:
	J = I
	goto u
p:
	i = s + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(K-h) <= uint32(i) {
		goto z
	}
	O = h
A:
	if i != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = ah + i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = P
	goto q
z:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = s + (K - t) + 1025
	j = Fn3530(m, t, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j + L
	N = j + (h - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = N
	goto A
B:
	base.MemoryCopy(m, O, c, i)
	goto C
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(S-l) <= uint32(d) {
		goto D
	}
	V = l
E:
	if d != 0 {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = ak + d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	o = W
	goto i
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = d + (S - y) + 1024
	n = Fn3530(m, y, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + T
	U = n + (l - y)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	V = U
	goto E
F:
	base.MemoryCopy(m, V, w, d)
	goto G
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = X - z + 1024
	p = Fn3530(m, z, Y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p + Y
	Z = p + (o - z)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = Z
	goto k
}
func Fn3593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, aa, ab, t, l, u, ac, J, d, e, K, v, w, L int32
	var N, ad, O, P, Q, n, x, y, z, ae, R, A, p, h, i, B int32
	var af, b, S, T, ag, C, ah, f, g, U, D, ai, aj, V, ak, W int32
	var X, Y, o, E, F, G, al, Z, H, q, j, k, I, am int32
	c = l1
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(r-9) < 5 {
		goto f
	}
	s = base.I32_extend8_s(r)
	switch r {
	case 0:
		goto l
	default:
	case 32:
		goto f
	case 34, 39:
		goto m
	}
	b = 0
	S = s
n:
	switch S & 255 {
	case 0, 9, 10, 11, 12, 13, 32:
		goto o
	default:
	}
	T = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+b+T))))
	b = b + T
	S = ag
	goto n
m:
	t = c + 1
	l = Fn27955(m, t)
	a = m.M
	u = Fn9485(m, l+2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if l == 0 {
		B = u
		goto g
	}
	J = s & 255
	d = 0
	e = u
p:
	K = d + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if v == J {
		B = e
		goto g
	}
	if v != 92 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if w != 92 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	h = d + 2
	i = e + 1
a:
	if uint32(h) < uint32(l) {
		d = h
		e = i
		goto p
	}
	B = i
g:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(af)
	return u
l:
	aa = Fn9494(m, 9355702)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	return aa
f:
	c = c + 1
	goto k
c:
	return 0
h:
	if l0 != 0 {
		goto s
	}
t:
	n = 1
d:
	if n == 0 {
		h = d
		i = e
		goto a
	}
	if uint32(l) <= uint32(d) {
		h = d
		i = e
		goto a
	}
	x = d
	y = n - 1
	z = e
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x+t))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ae)
	R = 1
	A = z + R
	p = x + R
	if y == 0 {
		h = p
		i = A
		goto a
	}
	if uint32(p) < uint32(l) {
		x = p
		y = y - 1
		z = A
		goto u
	}
	h = p
	i = A
	goto a
q:
	L = 0
	if base.B2i32(w == J)&base.B2i32(s != L) == L {
		goto h
	}
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto v
	}
	O = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P&O != 0 {
		n = O
		goto d
	}
	Q = 4
	if P&Q != 0 {
		n = Q
		goto d
	}
	goto t
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+v))))
	n = ad
	goto d
o:
	C = Fn9485(m, b+2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if b == 0 {
		I = C
		goto i
	}
	f = 0
	g = C
w:
	U = c + f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if D != 92 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	if ai != 92 {
		goto j
	}
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aj)
	j = f + 2
	k = g + 1
b:
	if uint32(j) < uint32(b) {
		f = j
		g = k
		goto w
	}
	I = k
i:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	return C
j:
	if l0 != 0 {
		goto y
	}
z:
	o = 1
e:
	if uint32(b) <= uint32(f) {
		j = f
		k = g
		goto b
	}
	if o == 0 {
		j = f
		k = g
		goto b
	}
	E = f
	F = o - 1
	G = g
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(al)
	Z = 1
	H = G + Z
	q = E + Z
	if F == 0 {
		j = q
		k = H
		goto b
	}
	if uint32(q) < uint32(b) {
		E = q
		F = F - 1
		G = H
		goto A
	}
	j = q
	k = H
	goto b
x:
	if D == 0 {
		I = g
		goto i
	}
	goto j
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 0 {
		goto B
	}
	W = 2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X&W != 0 {
		o = W
		goto e
	}
	Y = 4
	if X&Y != 0 {
		o = Y
		goto e
	}
	goto z
B:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D+V))))
	o = ak
	goto e
}
func Fn3664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, an, g, h, b, c, G, ao, q, H, I, J, K, L, N, r int32
	var ap, aq, O, P, s, t, f, Q, i, R, ar, l, S, T, as, u int32
	var v, at, U, au, av, V, W, w, d, X, j, Y, x, Z, aa, ab int32
	var ac, ad, ae, y, aw, ax, af, ag, z, A, e, B, n, C, ay, az int32
	var aA, aB, D, ah, ai, aj, aC, ak, al, am, aD, aE, aF, o, p, aG int32
	var E, F int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = an + 16
	h = k - g
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto f
	}
	x = h * 3
	if uint32(b-c) < uint32(x) {
		goto g
	}
	z = c
	A = b
h:
	if uint32(k) <= uint32(g) {
		o = z
		p = A
		goto a
	}
	e = z
	B = g
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = base.I32_extend8_s(n)
	if C < 0 {
		goto b
	}
	if C == 61 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))))
	if ay == 0 {
		goto j
	}
b:
	az = 61
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aB)
	D = e + 3
k:
	ah = B + 1
	if ah != k {
		e = D
		B = ah
		goto i
	}
	o = D
	p = A
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 16
	E = o
	F = p
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
d:
	aD = 61
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(am)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>2))+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	o = d + 4
	p = t
	goto a
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<2&60)+uint32(_consts[44]))))
	ak = aj
	al = int32(uint32(ai|aj<<8)>>4) & 63
	am = aC
	goto d
f:
	G = 2
	ao = base.I32_div_s(h+G, int32(3))
	q = ao << (uint(G) % 32)
	if uint32(b-c) < uint32(q) {
		goto m
	}
	s = c
	t = b
n:
	if 3 <= h {
		goto o
	}
	d = s
	X = h
	j = g
p:
	if j == k {
		o = d
		p = t
		goto a
	}
	if X != 1 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ak = Y
	al = Y << 4 & 48
	am = 61
	goto d
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = 1
	J = b - H - 16
	K = int32(uint32(J) >> (uint(I) % 32))
	if uint32(q) < uint32(K) {
		goto q
	}
	L = q
r:
	N = L + J
	r = Fn9502(m, H, I, N, 17)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	if r == 0 {
		E = c
		F = b
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r
	O = 16
	P = r + O
	s = P + (c - aq) - O
	t = P + N
	goto n
q:
	L = K
	goto r
e:
	return
o:
	f = s
	Q = h
	i = g
s:
	R = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+R))))
	l = 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(l)%32)))+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(as)
	u = 3
	v = 63
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S&v)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(at)
	U = ar << 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S|U)>>6)&v)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U|T<<16)>>12)&v)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(av)
	V = f + 4
	W = i + u
	w = Q - u
	if l < w {
		f = V
		Q = w
		i = W
		goto s
	}
	d = V
	X = w
	j = W
	goto p
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = 1
	ab = b - Z - 16
	ac = int32(uint32(ab) >> (uint(aa) % 32))
	if uint32(x) < uint32(ac) {
		goto t
	}
	ad = x
u:
	ae = ad + ab
	y = Fn9502(m, Z, aa, ae, 17)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	if y == 0 {
		E = c
		F = b
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = y
	af = 16
	ag = y + af
	z = ag + (c - ax) - af
	A = ag + ae
	goto h
t:
	ad = ac
	goto u
j:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	D = e + 1
	goto k
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, i, p, e, d, j, q, f, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, g, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, k, V, W, X, Y, Z, aa, ab int32
	var ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, b, l, au int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto j
	}
	if uint32(l0) <= 1119 {
		e = l0<<1 + 22085152
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22071008
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22056160
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	if l0 < i {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p <= l0 {
		goto f
	}
	e = (l0-i)<<1 + 22138080
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if d != 0 {
		goto k
	}
f:
	if l0 <= 65292 {
		goto l
	}
	switch l0 - 65504 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if l0 == 65293 {
		goto p
	}
	if l0 == 65340 {
		c = 8512
		goto c
	}
d:
	l = 0
q:
	au = m.G0
	m.G0 = au + 32
	return l
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = b
	goto q
g:
	b = -1
	goto b
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ad<<8 != 1024 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 92, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto d
	}
	goto g
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if H<<8 != 512 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	k = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8)&127, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		b = k
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c&127, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 <= ab {
		goto d
	}
	b = k
	goto b
p:
	c = 8541
	goto c
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if q != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, j, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		goto d
	}
	goto g
k:
	if 32896 < uint32(d) {
		goto d
	}
	if uint32((d-128)&65535) < 8353 {
		goto d
	}
	if 127 < uint32(d) {
		c = d
		goto c
	}
	j = d
	goto i
l:
	if l0 == 0 {
		goto x
	}
	if l0 == 165 {
		goto r
	}
	if l0 != 8741 {
		goto d
	}
	c = 8514
	goto c
x:
	j = l0
	goto i
o:
	c = 8780
	goto c
n:
	c = 8562
	goto c
m:
	c = 8561
	goto c
v:
	f = -1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 27, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 40, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		b = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 66, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		b = f
		goto b
	}
	goto w
a:
	return 0
t:
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 27, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		b = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 36, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		b = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 66, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = g
		goto b
	}
	goto u
s:
	h = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 27, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		b = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 40, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		b = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, 74, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		b = h
		goto b
	}
	goto h
	goto h
}
func Fn3944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, p, K, L, N, g, h, O, P, Q, R, S int32
	var T, U, i, V, q, W, X, Y, c, r, Z, aa, ab, ac, ad, s int32
	var ae, j, af, ag, t, ah, ai, d, aj, u, e, k, l, v, ak, n int32
	var w, al, o, x, am, y, z, A, an, ao, ap, aq, ar, B, as, at int32
	var au, f, av, C, aw, ax, ay, az, D, aA, aB, aC, aD, E, aE, aF int32
	var aG, aH, F, aI, aJ, aK, aL, aM int32
	var aN int64
	G = m.G0
	b = G - 80
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 60
	if I == 8 {
		goto e
	}
	p = 0
f:
	K = Fn9561(m, H, p, 9226000, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(R) <= 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != i {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != i {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s != 0 {
		goto l
	}
m:
	f = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	av = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if av&1 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+108))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+116))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn4094(m, aC, aG, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
e:
	p = l0 + 16
	goto f
a:
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11869(m, 0, 8914978, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto n
	}
	q = 2
o:
	Fn9538(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	q = 1
	goto o
j:
	Fn11872(m, 8548568, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	Fn11872(m, 8467690, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
d:
	Fn9533(m, u, 8519598, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+136))
	m.T0[at].(func(*base.Module, int32, int32))(m, B, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = j
	goto c
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = 2
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	d = m.T0[ai].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d == 0 {
		f = j
		goto c
	}
	if ae == 8 {
		goto p
	}
	u = 2
q:
	e = ag
	k = 0
	l = af
	v = s
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = (ak - 98) & 255
	if 17 < uint32(n) {
		goto d
	}
	if int32(base.Ui32(int32(131205))>>(uint(n)%32))&1 == 0 {
		goto d
	}
	w = 8
	al = *(*int32)(unsafe.Add(a, uint32(e+w)))
	aN = *(*int64)(unsafe.Add(a, uint32(e)))
	o = k + d
	x = 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(o+x))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(o+w))) = al
	*(*int64)(unsafe.Add(a, uint32(o))) = aN
	y = 1
	z = v - y
	if z != 0 {
		e = e + x
		k = k + 24
		l = l + y
		v = z
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, A, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = j
		goto c
	}
	goto m
p:
	u = 1
	goto q
}
func Fn3987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, D, b, E, F, G, l, H, I, J, e, g, K, L, N, O int32
	var P, Q, R, c, h, S, T, U, f, V, n, W, i, X, Y, Z int32
	var aa, ab, o, p, q, ac, r, ad, ae, af, ag, j, ah, ai, aj, ak int32
	var al, am, s, t, u, v, an, ao, ap, aq, ar, w, as, at, x, au int32
	var av, aw, ax, y, ay, az, z, aA, aB, aC, aD, aE, A, aF, aG, aH int32
	var aI, aJ, B, aK, aL, aM, aN, aO, C, aP, aQ, aR, aS, aT, d int32
	k = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 72
	if F == 8 {
		goto f
	}
	l = k
g:
	H = Fn9561(m, E, l, 8389712, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	g = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if g == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if O == 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	switch f {
	case 0, 1, 2, 8, 9, 11, 12, 21, 37:
		goto d
	case 3, 4, 5, 7, 35, 43:
		goto k
	case 6, 10, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 38, 39, 40, 41, 42:
		goto l
	default:
	}
	if uint32(f-201) < 3 {
		goto d
	}
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto m
	}
	n = 2
n:
	Fn9533(m, n, 8505804, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
f:
	l = l0 + 16
	goto g
a:
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn11869(m, 0, 8914978, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto c
e:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+856))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+856))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+856))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn4094(m, aH, aM, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = 2
	goto b
o:
	y = 2
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ay&1 == 0 {
		d = y
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+856))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		d = y
		goto b
	}
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ah != 6 {
		goto p
	}
	s = j
	t = f
	u = h
q:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+856))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, v, t, an+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto r
	}
	w = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if as&1 == 0 {
		d = w
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+856))
	av = *(*int32)(unsafe.Add(a, uint32(au)+68))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto e
	}
	d = w
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if X != 4 {
		goto s
	}
	o = f
	p = h
	q = i
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, r, o, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto o
	}
	d = 3
	goto b
m:
	n = 1
	goto n
s:
	Fn11632(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = aa
	p = Z
	q = ab
	goto t
p:
	ai = Fn11640(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = am
	t = al
	u = ak
	goto q
r:
	d = 3
	goto b
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, w, b, x, y, z, aa, ab, ac, ad, ae, af, ag, ah, g, A int32
	var B, C, i, d, e, D, ai, j, E, aj, k, F, ak, l, G, al int32
	var n, H, am, o, I, an, J, K, ao, L, p, q, ap, N, O, h int32
	var aq, ar, r, s, t, P, Q, R, u, S, v, T, as, at, au, av int32
	var aw, ax, ay, c, U, V, az, aA, aB, aC, aD, aE, aF, aG, f, W int32
	var X, aH, Y int32
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if Z == 1 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aC == 1 {
		goto n
	}
	aF = Fn9488(m, l1, 1, 24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = aF
b:
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	if l2 != 0 {
		goto p
	}
	W = 22
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	X = f + 16
	if l1 != 0 {
		goto r
	}
s:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+X))) = uint8(aH)
	Y = f
t:
	return Y
l:
	w = 5381
	if 8 <= uint32(l1) {
		goto u
	}
	d = l0
	e = w
	D = l1
v:
	switch D - 1 {
	case 0:
		J = d
		K = e
		goto c
	case 1:
		o = d
		I = e
		goto d
	case 2:
		n = d
		H = e
		goto e
	case 3:
		l = d
		G = e
		goto f
	case 4:
		k = d
		F = e
		goto g
	case 5:
		j = d
		E = e
		goto h
	case 6:
		goto w
	default:
		L = e
	}
x:
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	q = L | -2147483648
	ap = *(*int32)(unsafe.Add(a, uint32(p)+120))
	N = *(*int32)(unsafe.Add(a, uint32(p+q&ap)+144))
	if N != 0 {
		goto y
	}
z:
	if l2 != 0 {
		goto A
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if au == 1 {
		goto B
	}
	ax = Fn9488(m, l1, 1, 24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
i:
	if c == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	if l2 != 0 {
		goto D
	}
	U = 22
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = c + 16
	if l1 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+V))) = uint8(az)
	return c
u:
	b = l0
	x = w
	y = l1
H:
	z = 7
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+z))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = 33
	A = aa + (ab+(ac+(ad+(ae+(af+(ag+(ah+x*g)*g)*g)*g)*g)*g)*g)*g
	B = 8
	C = b + B
	i = y - B
	if uint32(z) < uint32(i) {
		b = C
		x = A
		y = i
		goto H
	}
	d = C
	e = A
	D = i
	goto v
c:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	L = ao + K*33
	goto x
d:
	an = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	J = o + 1
	K = an + I*33
	goto c
e:
	am = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = am + H*33
	goto d
f:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = al + G*33
	goto e
g:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	G = ak + F*33
	goto f
h:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	F = aj + E*33
	goto g
w:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = d + 1
	E = ai + e*33
	goto h
y:
	O = N
I:
	h = p + 120 + O<<3
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq != q {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ar != l1 {
		goto j
	}
	r = 0
	if l1 == r {
		v = r
		goto k
	}
	s = h + 16
	t = l0
	P = l1
J:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q == R {
		goto K
	}
	v = Q - R
k:
	if v == 0 {
		Y = h
		goto t
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if T != 0 {
		O = T
		goto I
	}
	goto z
K:
	u = 1
	S = P - u
	if S != 0 {
		s = s + u
		t = t + u
		P = S
		goto J
	}
	v = r
	goto k
A:
	as = Fn9489(m, l1, 1, 24)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = as
		goto i
	}
a:
	return 0
B:
	av = Fn9499(m, l1, 1, 24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	goto i
C:
	return 0
D:
	U = 150
	goto E
F:
	base.MemoryCopy(m, V, l0, l1)
	goto G
m:
	aA = Fn9489(m, l1, 1, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	goto b
n:
	aD = Fn9499(m, l1, 1, 24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = aD
	goto b
o:
	return 0
p:
	W = 150
	goto q
r:
	base.MemoryCopy(m, X, l0, l1)
	goto s
}
func Fn4426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, l, w, c, au, av, aw, I, ax, ay, az, aA, aB, aC, aD int32
	var aE, o, g, aF, J, K, x, L, N, y, O, P, z, Q, f, h int32
	var p, R, S, T, A, U, V, B, q, W, C, r, s, D, X, Y int32
	var Z, aa, aG, E, aH, ab, aI, aJ, t, aK, i, aL, j, ac, aM, ad int32
	var aN, aO, aP, aQ, aR, aS, b, ae, aT, af, aU, aV, ag, aW, aX, aY int32
	var aZ, ah, a0, a1, a2, a3, a4, a5, ai, a6, aj, a7, ak, a8, al, a9 int32
	var ba, am, bb, bc, bd, F, n, G, an, be, bf, bg, ao, bh, ap, bi int32
	var aq, ar, u, bj, bk, as, H, k, bl, bm, bn, bo, v, bp, bq, d int32
	_ = a2
	at = m.G0
	e = at - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = 1
	c = Fn9493(m, w, 48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22759780
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if av&8 != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+856))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 40100 {
		goto i
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	aC = aB&65523 | 8
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(aC)
	aD = Fn4413(m, l2, l1, e+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch aD + 1 {
	case 0:
		goto m
	default:
		E = l1
	case 2:
		goto n
	}
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+856))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	t = m.T0[aJ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if t == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, t, E+16, aO)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto q
	}
	if b == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae&64 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	af = aT - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto d
	}
	if ae&128 != 0 {
		goto r
	}
	Fn9438(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+856))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1295 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ah, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
i:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	a5 = a4 & 65523
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(a5)
	d = w
b:
	m.G0 = e + 16
	return d
a:
	return 0
q:
	if b == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj&64 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto e
	}
	if aj&128 != 0 {
		goto t
	}
	Fn9438(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+96))
	am = m.T0[ba].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	if am != 0 {
		goto u
	}
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	bd = bc | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bd)
	F = 0
	if l3 == F {
		v = F
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = 18
	an = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if be&4 != 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(bi|G)<<2)))
	if aq == -1 {
		H = an
		goto h
	}
	ar = aq
x:
	u = ar + ap
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bj != G {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bk != 0 {
		goto j
	}
	k = u
k:
	if k == 0 {
		v = F
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bl == 4 {
		goto y
	}
	bn = Fn11633(m, k, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	v = bn
g:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	bq = bp&254 | v&1
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bq)
	d = w
	goto b
s:
	ai = 0
	Fn4423(m, l0, ai, 8978037, 223)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = ai
	goto b
n:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = aG
	goto o
m:
	o = l0 + 32
	g = l2 + 8
	if (g^o)&3 != 0 {
		goto z
	}
	if g&3 == 0 {
		f = g
		h = o
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(J)
	if J == 0 {
		goto c
	}
	K = l0 + 33
	x = l2 + 9
	if x&3 == 0 {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	if L == 0 {
		goto c
	}
	N = l0 + 34
	y = l2 + 10
	if y&3 == 0 {
		goto B
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	if O == 0 {
		goto c
	}
	P = l0 + 35
	z = l2 + 11
	if z&3 == 0 {
		goto C
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	if Q == 0 {
		goto c
	}
	f = l2 + 12
	h = l0 + 36
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	R = -2139062144
	if (16843008-p|p)&R != R {
		C = f
		r = p
		s = h
		goto l
	}
	S = f
	T = p
	A = h
D:
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	U = 4
	V = A + U
	B = S + U
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	W = -2139062144
	if (16843008-q|q)&W == W {
		S = B
		T = q
		A = V
		goto D
	}
	C = B
	r = q
	s = V
l:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto c
	}
	D = C + 1
	X = s
E:
	Y = 1
	Z = X + Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	if aa != 0 {
		D = D + Y
		X = Z
		goto E
	}
c:
	d = 0
	goto b
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = g
	r = aF
	s = o
	goto l
A:
	f = x
	h = K
	goto f
B:
	f = y
	h = N
	goto f
C:
	f = z
	h = P
	goto f
p:
	i = 0
	Fn4423(m, l0, i, 8978037, 205)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		d = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&64 != 0 {
		d = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = aM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		d = i
		goto b
	}
	if ac&128 != 0 {
		goto F
	}
	Fn9438(m, j)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = i
	goto b
F:
	Fn27978(m, j)
	a = m.M
	d = i
	goto b
r:
	Fn27978(m, b)
	a = m.M
	goto d
t:
	Fn27978(m, b)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto v
h:
	k = H
	goto k
w:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(G) < uint32(bf) {
		goto G
	}
H:
	k = 0
	goto k
G:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ao = bg + 288
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bh != 0 {
		H = ao
		goto h
	}
	goto H
I:
	H = an
	goto h
j:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto x
	}
	goto I
y:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	v = bm
	goto g
}
func Fn4604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, O, b, f, P, g, Q, h, c, R, S, i, T, w, U, p int32
	var q, x, y, z, j, A, k, B, V, r, W, C, s, D, X, E int32
	var F, Y, Z, aa, ab, ac, l, G, ad, ae, H, af, I, ag, ah, ai int32
	var n, d, J, K, L, aj, ak, al, am, an, ao, t, ap, aq, ar, as int32
	var at, au, av, aw, N, ax, ay, e, az, aA, u, aB, aC, aD, aE, aF int32
	var aG, aH, o, aI, aJ, aK int32
	_ = ax
	v = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto i
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto j
	}
	r = c
k:
	if r != 0 {
		goto l
	}
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	Fn9524(m, 1, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto m
	}
	L = J
n:
	aj = Fn9569(m, l1, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = Fn4601(m, b+8, h, al, n, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ap != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+204))
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = as
	N = t
p:
	ax = 25636348
	ay = *(*int32)(unsafe.Add(a, _consts[57]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[57])) = N
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+64))
	u = m.T0[aA].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if aC != 0 {
		goto b
	}
	if u != 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aD == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	Fn9533(m, 4, 8584044, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	if uint32(f) < 3 {
		n = l
		d = 0
		goto c
	}
	G = l0 + 80
	ad = Fn9541(m, G, b+24, 3, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto q
	}
	if f != 4 {
		n = l
		d = 0
		goto c
	}
	I = l0 + 96
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ag != 7 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	n = l
	d = ai
	goto c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, ab+16, 0, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
d:
	C = 1
	if f == C {
		n = C
		d = 0
		goto c
	}
	s = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 4 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	E = 0
	F = X
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	l = E
	goto h
j:
	if c == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if i == c {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if T&1 != 0 {
		goto u
	}
	z = i
v:
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(j == c)
	if j == c {
		k = A
		goto e
	}
	if j != 0 {
		z = j
		goto v
	}
	k = A
e:
	B = k
w:
	if B != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	r = V
	goto k
u:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = U
	q = w - 1
y:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = base.B2i32(x == c)
	if x == c {
		k = y
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto y
	}
	k = y
	goto e
x:
	B = 0
	goto w
z:
	Y = Fn9548(m, s, b+28, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		l = 0
		goto h
	}
	Fn9525(m, 9, 2, 0, 1, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	if D != 1 {
		goto z
	}
	E = 1
	F = 0
	goto t
q:
	H = 0
	Fn9525(m, 1, 3, H, H, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	Fn9525(m, 9, 4, 0, 6, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = K
	goto n
o:
	Fn11796(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9562(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn11796(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = aw
	goto p
g:
	if u == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 0
	Fn10032(m, u, e, aH, o, o, o, d, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK | 256
	goto b
}
func Fn4640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, h, v, o, W, X, w, Y, Z, x, aa, i, ab, j, c, ac int32
	var ad, k, ae, y, af, p, q, z, A, B, l, C, n, D, ag, r int32
	var ah, ai, aj, s, ak, al, E, am, an, F, ao, G, ap, H, aq, I int32
	var J, K, ar, L, d, t, N, b, as, at, O, au, P, av, aw, ax int32
	var ay, az, Q, R, aA, aB, aC, S, aD, e, aE, aF, g, aG, aH, f int32
	var aI, T, U, aJ, aK, u int32
	V = m.G0
	h = V - 16
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch v {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if uint32(v) < 3 {
		goto l
	}
j:
	x = 2
	Fn9524(m, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn9488(m, N, 2, 24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if t != 0 {
		goto m
	}
	Q = 0
	R = 16
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	S = Fn27128(m, Q, b+R, d+R, aA, Q, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	e = S
n:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&64 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != 1 {
		goto f
	}
	g = Fn9490(m, b, 1, e, 24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH & -513
	u = g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
h:
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	K = 0
	Fn8924(m, K, 8192, 8910371, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J != 0 {
		goto o
	}
	L = 0
p:
	d = I
	t = L
	goto e
l:
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto q
	}
	r = c
r:
	if r == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, ai+16, 0, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	o = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto t
	}
	w = Fn9542(m, o, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w != 0 {
		I = w
		goto h
	}
	Fn9525(m, 9, 1, 0, 4, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	I = X
	goto h
a:
	return
c:
	s = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 6 {
		goto u
	}
	E = Fn9542(m, s, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto i
	}
	Fn9525(m, 9, 2, 0, 4, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	if c == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if k == c {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ae&1 != 0 {
		goto v
	}
	B = k
w:
	l = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(l == c)
	if l == c {
		n = C
		goto d
	}
	if l != 0 {
		B = l
		goto w
	}
	n = C
d:
	D = n
x:
	if D != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
	r = ag
	goto r
v:
	y = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if y == 0 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+288))
	p = af
	q = y - 1
z:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = base.B2i32(z == c)
	if z == c {
		n = A
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto z
	}
	n = A
	goto d
y:
	D = 0
	goto x
s:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
i:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	G = ao - 16
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if ap != 0 {
		d = F
		t = G
		goto e
	}
	H = 0
	Fn11869(m, H, 8915501, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	F = al
	goto i
o:
	L = J - 16
	goto p
m:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	O = 16
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = Fn27127(m, at, b+O, d+O, au, h+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aw == 0 {
		e = P
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn9533(m, ax, 8925512, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	f = Fn9485(m, e&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	T = e + 1
	if T != 0 {
		goto A
	}
B:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 != 0 {
		u = f
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK - 1
	u = f
	goto g
A:
	U = 16
	base.MemoryCopy(m, f+U, b+U, T)
	goto B
}
func Fn4745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, b, l, D, E, F, n, G, H, c, g, I, o, J, K int32
	var L, N, p, O, P, Q, R, h, i, q, r, j, e, S, d, T int32
	var s, U, V, W, t, X, Y, Z, aa, u, ab, ac, ad, v, ae, af int32
	var ag, ah, w, ai, aj, ak, al, f, x, y, am, an, ao, z, ap, A int32
	var aq, ar, as, B, at, au int32
	_, _, _, _, _, _, _, _ = J, O, U, X, ab, ae, ai, at
	k = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(l)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 30
	E = Fn9560(m, D, 9287377, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = n - H
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if L == 1 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if Q == 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch h {
	case 0:
		i = g
		goto d
	case 1, 2, 3:
		e = h
		goto i
	default:
	}
	if h != 9021976 {
		goto j
	}
	i = g
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+228)))
	if q&32 != 0 {
		goto k
	}
	r = 1
l:
	if q&64 != 0 {
		goto m
	}
	j = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	e = j
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if S != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d <= 8191 {
		goto o
	}
	if d == 8192 {
		goto p
	}
	if d == 9021976 {
		goto e
	}
q:
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	t = 0
	X = Fn10001(m, W, t, 9189839, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	o = 0
	J = Fn10001(m, I, o, 8490495, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	p = 0
	O = Fn10001(m, N, p, 8402359, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	B = 0
	at = Fn10001(m, as, B, 9064846, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	i = R
	goto d
k:
	r = 3
	goto l
m:
	j = 2
	goto n
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+228)))
	am = y & 65407
	*(*uint16)(unsafe.Add(a, uint32(x)+228)) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = Fn4746(m, an, e, ao, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+228)))
	ar = aq&65407 | y&128
	*(*uint16)(unsafe.Add(a, uint32(A)+228)) = uint16(ar)
	if z != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	f = al & 15728640
	goto c
p:
	if e == 3 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ag != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	w = 0
	ai = Fn10001(m, ah, w, 8727595, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if Z != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[63]))
	u = 0
	ab = Fn10001(m, aa, u, 8727453, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	if d == 0 {
		f = d
		goto c
	}
	if d != 4096 {
		goto q
	}
	if e != 3 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	s = 0
	U = Fn10001(m, T, s, 8667029, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
v:
	f = 1048576
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	v = 0
	ae = Fn10001(m, ad, v, 8667125, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	f = 2097152
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
}
func Fn5127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, b, Q, R, S, T, U, V, W, d, i, X, o int32
	var Y, Z, p, w, aa, x, ab, ac, y, e, j, ad, z, ae, A, af int32
	var ag, ah, q, B, ai, aj, ak, al, C, am, an, ao, k, ap, D, E int32
	var r, f, s, h, F, t, G, H, l, n, I, J, aq, ar, as, u int32
	var at, au, g, av, aw, K, ax, v, ay, L, az int32
	_, _ = R, an
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O == 8 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	R = Fn9980(m, Q, 8413189, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if X&8 != 0 {
		goto j
	}
	Fn5440(m, d, i, 9067433, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ac
	y = 0
m:
	m.G0 = d + 16
	if y == -1 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ad&2 != 0 {
		goto o
	}
	ai = Fn5446(m, b, j, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto d
	}
	Fn9438(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	T = Fn5545(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(P-8)))
	if b != 0 {
		goto p
	}
	goto g
a:
	return
j:
	o = 0
	Fn9525(m, 10, i, o, o, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = -1
	goto m
k:
	p = l0 + 48
	w = i
q:
	Fn5478(m, d, p, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = w - 1
	if x != 0 {
		p = p + 16
		w = x
		goto q
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if C == 0 {
		goto r
	}
	if C&2 != 0 {
		goto e
	}
	k = Fn5458(m, b, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z != 0 {
		goto u
	}
v:
	Fn11741(m, b+136, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = ah
	B = ag
w:
	if e != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + q
	goto d
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(ae-A) {
		q = A
		B = z
		goto w
	}
	goto v
x:
	base.MemoryCopy(m, q+B, j, e)
	goto y
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = Fn5491(m, l0, l1, b, 0, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn5549(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = 3841
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(au)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != 10 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L&65280 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	goto b
s:
	D = 9121617
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E == 0 {
		goto A
	}
	r = k + 1
	f = D
	s = 6
	h = E
B:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != F {
		l = f
		n = h
		goto c
	}
	if F == 0 {
		l = f
		n = h
		goto c
	}
	if s == 0 {
		l = f
		n = h
		goto c
	}
	t = 1
	G = f + t
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != 0 {
		r = r + t
		f = G
		s = s - t
		h = H
		goto B
	}
	l = G
	n = 0
c:
	I = l
	J = n
C:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Fn9438(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J-aq == 0 {
		goto e
	}
	goto t
A:
	I = D
	J = 0
	goto C
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if K&65280 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
	goto b
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, aa, b, B, c, g, ab, ac, C, D, o, ad, h, E, F, p int32
	var G, H, I, q, ae, r, J, K, af, s, d, e, ag, L, ah, t int32
	var N, ai, aj, O, i, j, ak, al, P, Q, u, k, R, v, w, am int32
	var S, T, x, y, an, U, V, z, A, W, l, n, ao, ap, aq, ar int32
	var as, at, X, au, Y int32
	var Z int64
	var av float64
	f = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	B = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l4 != 0 {
		goto j
	}
	g = B
k:
	if uint32(c) < uint32(g) {
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ac&8 == 0 {
		goto m
	}
	C = c
	D = 10
n:
	o = 0
	Fn9525(m, D, C, o, o, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	Y = -1
o:
	m.G0 = b + 32
	return Y
m:
	h = l0 + 48
	if c == g {
		goto p
	}
	F = 0
	if l4 == F {
		v = F
		w = f
		goto g
	}
q:
	p = h + c<<4
	G = p - 8
	H = p - 12
	I = p - 16
	q = 0
r:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	switch J&255 - 4 {
	case 0:
		s = q
		d = J
		e = r
		goto d
	case 1:
		goto s
	default:
	}
	K = 0
	Fn8924(m, K, 2, 8835314, K)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
j:
	g = 2
	goto k
l:
	Fn9524(m, g, -1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		C = f
		D = B
		goto n
	}
a:
	return 0
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	X = 0
	Fn8924(m, X, 2, 9286787, X)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
b:
	switch l&255 - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ar
	Y = 0
	goto o
g:
	Fn5440(m, b+8, c, l2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	S = c - l4
	if S == 0 {
		l = v
		n = w
		goto b
	}
	T = S
	x = 65535
	y = h
v:
	Fn5482(m, b+8, y, l1, l7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l7 == 0 {
		A = x
		goto i
	}
	U = 65535
	V = x & U
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l7))))
	if V == U {
		A = z
		goto i
	}
	if z&65535 != V {
		goto h
	}
	A = z
i:
	W = T - 1
	if W != 0 {
		T = W
		x = A
		y = y + 16
		goto v
	}
	l = v
	n = w
	goto b
d:
	if s == 0 {
		v = d
		w = e
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if L == 0 {
		goto c
	}
	Fn5440(m, b+8, L+l4, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == 0 {
		l = d
		n = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = N
	i = 65535
	j = aj
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ak == 0 {
		k = i
		goto f
	}
	Fn5482(m, b+8, j, l1, l7)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l7 == 0 {
		k = i
		goto f
	}
	P = 65535
	Q = i & P
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l7))))
	if Q == P {
		k = u
		goto f
	}
	if u&65535 != Q {
		goto h
	}
	k = u
f:
	R = O - 1
	if R != 0 {
		O = R
		i = k
		j = j + (ai<<1&8 ^ 24)
		goto w
	}
	l = d
	n = e
	goto b
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l4 == 0 {
		goto x
	}
	if E != 7 {
		goto q
	}
	G = l0 + 72
	H = l0 + 68
	I = l0 - -64
	q = 1
	goto r
x:
	s = base.B2i32(E == 7)
	d = 0
	e = f
	goto d
s:
	s = q
	d = 5
	e = r
	goto d
t:
	Fn5476(m, b+8, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
u:
	av = *(*float64)(unsafe.Add(a, uint32(b)+24))
	Fn5475(m, b+8, av)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, T, d, U, p, V, i, W, X, q, r, Y, s, j, Z, aa int32
	var t, u, ab, v, k, ac, w, ad, b, ae, c, af, ag, x, ah, ai int32
	var y, aj, z, ak, A, al, g, B, am, C, an, ao, D, ap, aq, ar int32
	var as, l, E, at, F, au, h, G, av, H, I, aw, J, K, L, N int32
	var O, P, Q, R, S, ax, e int32
	var ay, n, f float64
	o = 0
	T = m.G0
	d = T - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 3 {
		goto j
	}
	i = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	q = 1
	r = Fn9542(m, i, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if r == 0 {
		J = i
		K = q
		goto e
	}
	s = r
l:
	j = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 6 {
		goto m
	}
	t = 2
	u = Fn9542(m, j, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		J = j
		K = t
		goto e
	}
	v = u
n:
	k = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 5 {
		goto o
	}
	w = 3
	n = Fn9551(m, k, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if base.F64_eq(n, n) != 0 {
		f = n
		goto f
	}
	L = k
	N = w
	O = 20
p:
	P = O
	Q = L
	R = N
	S = 9
q:
	Fn9525(m, S, R, 0, P, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = d + 48
	return e
j:
	p = 3
	Fn9524(m, p, p)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		P = 0
		Q = o
		R = o
		S = 1
		goto q
	}
a:
	return 0
e:
	L = J
	N = K
	O = 4
	goto p
k:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	s = X
	goto l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	v = aa
	goto n
f:
	b = Fn5553(m, l1, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn5553(m, l1, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Fn5915(m, b+16, ag)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(x)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = Fn5915(m, c+16, ah)
	a = m.M
	if ai == base.I32_extend16_s(x) {
		goto g
	}
	y = 0
	Fn8924(m, y, 2, 8454582, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto r
	}
	Fn9438(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	g = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		e = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		e = g
		goto b
	}
	if B&128 == 0 {
		I = g
		goto h
	}
	Fn27978(m, c)
	a = m.M
	e = g
	goto b
o:
	ay = *(*float64)(unsafe.Add(a, uint32(k)))
	f = ay
	goto f
h:
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = I
	goto b
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto s
	}
	D = base.I32_trunc_sat_f64_s(f)
	if base.F64_lt(base.F64_abs(base.F64_sub(f, base.F64_convert_i32_s(D))), float64(0.0001)) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	ar = Fn5471(m, l1, l4, l2, 9090641, 8771520, d+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E&64 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	F = at - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto u
	}
	Fn9438(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	h = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		e = h
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		e = h
		goto b
	}
	if G&128 == 0 {
		I = h
		goto h
	}
	Fn27978(m, c)
	a = m.M
	e = h
	goto b
r:
	Fn27978(m, b)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	an = Fn5471(m, l1, l4, l2, 9090642, 9039558, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = an
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	ap = Fn5471(m, l1, l4, l2, 9090641, 8948477, d+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
	goto i
u:
	Fn27978(m, b)
	a = m.M
	goto d
}
func Fn5582(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, L, aH, aI, aJ, aK, s, d, aL, t, N, aM, aN, aO, c int32
	var e, aP, aQ, O, u, P, v, k, aR, Q, i, R, f, aS, S, T int32
	var l, U, w, x, aT, aU, V, n, W, aV, y, X, Y, Z, aa, z int32
	var aW, ab, aX, ac, o, ad, A, B, aY, aZ, ae, p, af, a0, C, ag int32
	var ah, ai, aj, D, a1, ak, a2, al, am, E, an, F, G, a3, ao, q int32
	var ap, aq, H, a4, a5, I, ar, as, J, a6, at, a7, g, au, a8, av int32
	var a9, aw, ax, K, ba, bb, bc, ay, bd, be, bf, bg, bh, bi, az, bj int32
	var bk, bl, aA, bm, aB, bn, bo, bp, bq, br, bs, bt, bu, r, bv, aC int32
	var bw, bx, by, bz, bA, aD, bB, bC, aE, bD, aF, bE, aG, bF, bG, j int32
	var bH int64
	h = m.G0
	b = h + -64
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto h
	}
	aJ = Fn11410(m, 8851467, 23)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto i
	}
	bF = Fn6305(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = bF
c:
	m.G0 = b - -64
	return j
h:
	aH = Fn6305(m)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		j = aH
		goto c
	}
a:
	return 0
i:
	s = 2
j:
	d = Fn6305(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+108))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	c = t + aO
	e = Fn9485(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	u = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if u != 0 {
		goto k
	}
l:
	P = d + 16
	if t != 0 {
		goto m
	}
n:
	v = 0
	if c <= v {
		i = v
		goto f
	}
	k = v
o:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if aR == 123 {
		i = k
		goto f
	}
	Q = k + 1
	if c != Q {
		k = Q
		goto o
	}
p:
	if c <= 0 {
		goto q
	}
	T = 0
	if c != 1 {
		goto r
	}
	aa = e
	z = T
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = 8
	aX = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(z&65280)>>(uint(ab)%32)))<<1)+uint32(_consts[69]))))
	g = aX ^ z<<(uint(ab)%32)
b:
	au = Fn11410(m, 8819475, 22)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if au <= 0 {
		goto t
	}
	aw = au
u:
	*(*int32)(unsafe.Add(a, uint32(h+-16))) = aw
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(h+-20))) = ax
	*(*int32)(unsafe.Add(a, uint32(h+-24))) = 9013672
	*(*int32)(unsafe.Add(a, uint32(h+-28))) = ax
	*(*int32)(unsafe.Add(a, uint32(h+-32))) = 9012780
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ba = Fn5471(m, K, K, h+-8, 9027697, 8876187, h+-48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+8)) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = Fn5927(m, ay, base.I32_extend16_s(g&16383), be, ba)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 <= bf {
		goto v
	}
w:
	az = 0
	Fn8924(m, az, 8, 8838658, az)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA&64 != 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto g
	}
	if aA&128 != 0 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
g:
	bq = Fn6305(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = bq
	goto c
y:
	j = 0
	goto c
k:
	base.MemoryCopy(m, e, O+16, u)
	goto l
m:
	base.MemoryCopy(m, e+u, P, t)
	goto n
z:
	if f <= 0 {
		goto A
	}
	al = e + i
	am = 0
	if f != 1 {
		goto B
	}
	as = al
	J = am
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	at = 8
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32((a6^int32(uint32(J&65280)>>(uint(at)%32)))<<1)+uint32(_consts[69]))))
	g = a7 ^ J<<(uint(at)%32)
	goto b
d:
	if c <= 0 {
		goto D
	}
	ac = 0
	if c != 1 {
		goto E
	}
	aj = e
	D = ac
F:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = 8
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32((a1^int32(uint32(D&65280)>>(uint(ak)%32)))<<1)+uint32(_consts[69]))))
	g = a2 ^ D<<(uint(ak)%32)
	goto b
G:
	if i^-1+c == f {
		goto d
	}
	if f != 0 {
		goto z
	}
	goto d
f:
	if c == i {
		goto p
	}
	R = i + 1
	if c <= R {
		goto d
	}
	f = 0
H:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+(e+R)))))
	if aS == 125 {
		goto G
	}
	S = f + 1
	if i^-1+c != S {
		f = S
		goto H
	}
	goto d
q:
	g = 0
	goto b
r:
	l = e
	U = c & 2147483646
	w = T
I:
	x = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	V = 65280
	n = 8
	W = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(w&V)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[69]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aT^int32(uint32((W^w<<(uint(n)%32))&V)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[69]))))
	y = aV ^ W<<(uint(n)%32)
	X = 2
	Y = l + X
	Z = U - X
	if Z != 0 {
		l = Y
		U = Z
		w = y
		goto I
	}
	if c&1 == 0 {
		g = y
		goto b
	}
	aa = Y
	z = y
	goto s
D:
	g = 0
	goto b
E:
	o = e
	ad = c & 2147483646
	A = ac
J:
	B = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ae = 65280
	p = 8
	af = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(A&ae)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[69]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aY^int32(uint32((af^A<<(uint(p)%32))&ae)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[69]))))
	C = a0 ^ af<<(uint(p)%32)
	ag = 2
	ah = o + ag
	ai = ad - ag
	if ai != 0 {
		o = ah
		ad = ai
		A = C
		goto J
	}
	if c&1 == 0 {
		g = C
		goto b
	}
	aj = ah
	D = C
	goto F
A:
	g = 0
	goto b
B:
	E = al
	an = f & 2147483646
	F = am
K:
	G = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E+G))))
	ao = 65280
	q = 8
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((a3^int32(uint32(F&ao)>>(uint(q)%32)))<<(uint(G)%32))+uint32(_consts[69]))))
	aq = 2
	H = E + aq
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ap^F<<(uint(q)%32))&ao)>>(uint(q)%32))^a4)<<(uint(G)%32))+uint32(_consts[69]))))
	I = a5 ^ ap<<(uint(q)%32)
	ar = an - aq
	if ar != 0 {
		E = H
		an = ar
		F = I
		goto K
	}
	if f&1 == 0 {
		g = I
		goto b
	}
	as = H
	J = I
	goto C
t:
	av = 0
	Fn8924(m, av, 8, 8553716, av)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aw = 1440
	goto u
L:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = Fn5906(m, bu, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if r == 0 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[70])))
	if by == 0 {
		goto N
	}
	aD = 0
	Fn8924(m, aD, 8, 8798510, aD)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
O:
	Fn5905(m, r, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
P:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE&64 != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = bD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto e
	}
	if aE&128 != 0 {
		goto Q
	}
	Fn9438(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
e:
	aG = s - 1
	if aG != -1 {
		s = aG
		goto j
	}
	goto y
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	if bi == 0 {
		goto L
	}
	goto w
x:
	Fn27978(m, d)
	a = m.M
	bn = Fn6305(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	j = bn
	goto c
M:
	aC = 0
	Fn8924(m, aC, 8, 8798510, aC)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto P
N:
	bH = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 0 < bH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn8924(m, 0, 8, 9231631, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto O
R:
	Fn5905(m, r, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = d
	goto c
Q:
	Fn27978(m, d)
	a = m.M
	goto e
}
func Fn5655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aU, b, al, aV, n, aW, aX, aY, c, am, aZ, A, v, a0, a1, B int32
	var C, a2, an, a3, D, E, a4, ao, F, w, a5, a6, ap, d, o, a7 int32
	var aq, a8, G, H, a9, ar, ba, I, J, bb, as, g, at, bc, bd, K int32
	var L, be, au, N, O, bf, av, p, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, aw, i, j, bs, ax, bt, P, Q, bu, ay, az, bv int32
	var R, S, bw, aA, q, bx, T, by, bz, aB, x, aC, U, V, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aD, aE, e, r, bS, aF, bT, W, X, bU, aG, bV, Y, Z, bW, aH int32
	var h, aI, bX, bY, aa, ab, bZ, aJ, ac, ad, b0, aK, s, k, l, b1 int32
	var aL, b2, ae, af, b3, aM, aN, b4, ag, ah, b5, aO, t, b6, ai, b7 int32
	var b8, aP, y, aQ, aR, b9, ca, cb, cc, cd, z, ce, cf, u, cg, ch int32
	var aS, ci, aj, cj, aT, ck, f int32
	var ak int64
	_, _ = bx, b6
	aU = m.G0
	b = aU - 112
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	n = -1
	aW = Fn9560(m, aV, 9004428, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		f = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if am == 0 {
		f = n
		goto b
	}
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(al-83304))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	A = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0&4 != 0 {
		goto r
	}
	if v != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
l:
	w = al - 83312
	a5 = Fn5656(m, w, c, b+16, b+60)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		f = n
		goto b
	}
	ap = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = a7 & 4
	if aq != 0 {
		goto t
	}
	if uint32(d) <= uint32(o) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = o
	J = ba + o*24 + 8
u:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bb != 0 {
		g = I
		goto m
	}
	as = I + 1
	if d != as {
		I = as
		J = J + 24
		goto u
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5917(m, b+24, bg, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5917(m, b+24, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bm != 0 {
		goto v
	}
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp != 0 {
		goto x
	}
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = bs & 4
	if ax == 0 {
		goto z
	}
	az = 3
	if uint32(i) <= uint32(j) {
		x = az
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = j
	S = bv + j<<4 + 8
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bw != 0 {
		q = R
		goto i
	}
	aA = R + 1
	if i != aA {
		R = aA
		S = S + 16
		goto A
	}
	x = az
g:
	aC = x
B:
	if aC != 3 {
		goto C
	}
	aR = aw
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b9 <= 0 {
		goto n
	}
	ca = Fn5653(m, l0, l1, w, base.I32_extend16_s(aR), b+24, l4, 1, l5)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= ca {
		goto n
	}
	Fn5916(m, b+24)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = n
b:
	m.G0 = b + 112
	return f
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = F
	goto l
o:
	F = v
	goto j
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = 0
	E = a3 + 8
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a4 != 0 {
		F = D
		goto j
	}
	ao = D + 1
	if v != ao {
		D = ao
		E = E + 24
		goto E
	}
	goto o
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	C = a1 + 8
G:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a2 != 0 {
		F = B
		goto j
	}
	an = B + 1
	if v != an {
		B = an
		C = C + 16
		goto G
	}
	goto o
r:
	if v != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto l
m:
	if uint32(d) <= uint32(g) {
		goto c
	}
	at = d - 1
	if aq != 0 {
		goto H
	}
	if g == at {
		p = d
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = bd + g*24 + 32
	O = g + 1
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf == 0 {
		goto J
	}
	p = O
d:
	*(*int32)(unsafe.Add(a, uint32(ap))) = p
	goto c
t:
	if uint32(d) <= uint32(o) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = o
	H = a8 + o<<4 + 8
K:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a9 != 0 {
		g = G
		goto m
	}
	ar = G + 1
	if d != ar {
		G = ar
		H = H + 16
		goto K
	}
	goto c
L:
	K = bc + g<<4 + 24
	L = g + 1
M:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be == 0 {
		goto N
	}
	p = L
	goto d
H:
	if g == at {
		p = d
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto L
N:
	au = L + 1
	if au != d {
		K = K + 16
		L = au
		goto M
	}
	p = d
	goto d
J:
	av = O + 1
	if av != d {
		N = N + 24
		O = av
		goto I
	}
	p = d
	goto d
v:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9438(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto y
i:
	bx = base.B2i32(uint32(i) <= uint32(q))
	if uint32(i) <= uint32(q) {
		goto O
	}
	T = 2
P:
	if ax != 0 {
		x = T
		goto g
	}
	if uint32(i) <= uint32(q) {
		x = T
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(by+q*24)+20))
	if bz != 0 {
		goto Q
	}
	aB = 2
R:
	x = aB
	goto g
z:
	if uint32(i) <= uint32(j) {
		q = j
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = j
	Q = bt + j*24 + 8
S:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bu != 0 {
		q = P
		goto i
	}
	ay = P + 1
	if i != ay {
		P = ay
		Q = Q + 24
		goto S
	}
	aC = 3
	goto B
O:
	T = 3
	goto P
Q:
	aB = 1
	goto R
C:
	U = am - 1
	V = aw
T:
	bA = Fn5656(m, w, c, b+16, b+60)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == -1 {
		f = n
		goto b
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if bC == V&65535 {
		goto p
	}
	bD = Fn5653(m, l0, l1, w, base.I32_extend16_s(V), b+24, l4, base.B2i32(U == 0), l5)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 <= bD {
		goto p
	}
	Fn5916(m, b+24)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = n
	goto b
U:
	aR = aD
	goto D
p:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5917(m, b+24, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5917(m, b+24, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bM != 0 {
		goto V
	}
W:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP != 0 {
		goto X
	}
Y:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	aE = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bS & 4
	if aF != 0 {
		goto Z
	}
	if uint32(e) <= uint32(r) {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = r
	Z = bV + r*24 + 8
aa:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bW != 0 {
		h = Y
		goto q
	}
	aH = Y + 1
	if e != aH {
		Y = aH
		Z = Z + 24
		goto aa
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = b1 & 4
	if aL == 0 {
		goto ab
	}
	aN = 3
	if uint32(k) <= uint32(l) {
		y = aN
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = l
	ah = b4 + l<<4 + 8
ac:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b5 != 0 {
		t = ag
		goto k
	}
	aO = ag + 1
	if k != aO {
		ag = aO
		ah = ah + 16
		goto ac
	}
	y = aN
h:
	aQ = y
ad:
	if aQ != 3 {
		U = U - 1
		V = aD
		goto T
	}
	goto U
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9438(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto W
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto Y
q:
	if uint32(e) <= uint32(h) {
		goto e
	}
	aI = e - 1
	if aF != 0 {
		goto ae
	}
	if h == aI {
		s = e
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = bY + h*24 + 32
	ad = h + 1
af:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b0 == 0 {
		goto ag
	}
	s = ad
f:
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	goto e
Z:
	if uint32(e) <= uint32(r) {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = r
	X = bT + r<<4 + 8
ah:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bU != 0 {
		h = W
		goto q
	}
	aG = W + 1
	if e != aG {
		W = aG
		X = X + 16
		goto ah
	}
	goto e
ai:
	aa = bX + h<<4 + 24
	ab = h + 1
aj:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bZ == 0 {
		goto ak
	}
	s = ab
	goto f
ae:
	if h == aI {
		s = e
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto ai
ak:
	aJ = ab + 1
	if aJ != e {
		aa = aa + 16
		ab = aJ
		goto aj
	}
	s = e
	goto f
ag:
	aK = ad + 1
	if aK != e {
		ac = ac + 24
		ad = aK
		goto af
	}
	s = e
	goto f
k:
	b6 = base.B2i32(uint32(k) <= uint32(t))
	if uint32(k) <= uint32(t) {
		goto al
	}
	ai = 2
am:
	if aL != 0 {
		y = ai
		goto h
	}
	if uint32(k) <= uint32(t) {
		y = ai
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+t*24)+20))
	if b8 != 0 {
		goto an
	}
	aP = 2
ao:
	y = aP
	goto h
ab:
	if uint32(k) <= uint32(l) {
		t = l
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = l
	af = b2 + l*24 + 8
ap:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if b3 != 0 {
		t = ae
		goto k
	}
	aM = ae + 1
	if k != aM {
		ae = aM
		af = af + 24
		goto ap
	}
	aQ = 3
	goto ad
al:
	ai = 3
	goto am
an:
	aP = 1
	goto ao
n:
	Fn5916(m, b+24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	z = 0
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+120)))
	if cf != 1 {
		f = z
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cg != 10 {
		goto aq
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aT&65280 == 0 {
		f = z
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck + 1
	f = z
	goto b
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if aS&65280 == 0 {
		f = z
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ci + 1
	f = z
	goto b
}
func Fn6189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, aJ, c, aK, ae, aL, h, af, aM, ag, ah, aN, aO, i, e, y int32
	var aP, aQ, ai, aj, aR, z, A, B, C, aS, b, D, j, aT, aU, aV int32
	var aW, k, ak, al, aX, aY, E, F, aZ, am, G, an, l, n, a0, ao int32
	var a1, a2, ap, H, aq, I, o, a3, a4, ar, a5, as, a6, a7, J, K int32
	var a8, at, L, au, p, q, a9, av, ba, bb, aw, N, ax, O, P, ay int32
	var az, bc, bd, Q, R, be, aA, S, aB, r, s, bf, aC, bg, bh, aD int32
	var T, aE, U, t, aF, f, u, bi, bj, v, w, V, W, bk, bl, bm int32
	var aG, X, bn, Y, bo, Z, bp, bq, br, bs, aa, bt, ab, bu, ac, aH int32
	var ad, x, bv, bw, aI, bx, by, g, bz, bA, bB int32
	_, _, _, _, _ = aV, aX, a6, bc, br
	d = 0
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto u
	}
	h = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 8 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	i = d
	e = aO
g:
	y = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 6 {
		goto w
	}
	ai = 2
	aj = Fn9542(m, y, ai)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aj != 0 {
		b = aj
		goto h
	}
	z = 4
	A = y
	B = ai
	C = 9
i:
	Fn9525(m, C, B, 0, z, A)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = k + 88
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al == 0 {
		goto y
	}
	E = al
z:
	F = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F+(aZ|E)<<2)))
	if am == -1 {
		goto A
	}
	G = am + F
	an = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if an == b {
		I = G
		goto j
	}
	l = G
	n = an
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a0 != E {
		goto c
	}
	if n == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao != a1 {
		goto c
	}
	a2 = Fn27942(m, n+16, b+16, ao)
	a = m.M
	if a2 == 0 {
		I = l
		goto j
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ap == -1 {
		goto C
	}
	H = ap + F
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq != b {
		l = H
		n = aq
		goto B
	}
	I = H
j:
	o = I
k:
	if o != 0 {
		aF = o
		f = k
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	ar = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		goto D
	}
	J = as
E:
	K = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K+(a8|J)<<2)))
	if at == -1 {
		goto F
	}
	L = at + K
	au = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if au == b {
		O = L
		goto m
	}
	p = L
	q = au
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != J {
		goto d
	}
	if q == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av != ba {
		goto d
	}
	bb = Fn27942(m, q+16, b+16, av)
	a = m.M
	if bb == 0 {
		O = p
		goto m
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aw == -1 {
		goto H
	}
	N = aw + K
	ax = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ax != b {
		p = N
		q = ax
		goto G
	}
	O = N
m:
	P = O
n:
	if P == 0 {
		Z = k
		goto e
	}
	v = 0
	w = k
	V = 1
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, W+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = b
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bl&64 != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 1
	aG = 262
J:
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = aG
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = Y
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if bo&64 == 0 {
		ab = Y
		goto p
	}
	ac = 6
q:
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = ac
	aH = D - 16
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ad != 0 {
		goto L
	}
M:
	g = Fn9459(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bA&64 == 0 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(D-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(D-12))) = w
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	goto b
u:
	ae = 2
	Fn9524(m, ae, ae)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		z = d
		A = d
		B = d
		C = 1
		goto i
	}
a:
	return
v:
	if af == 6 {
		goto P
	}
	ag = 1
	ah = Fn9542(m, h, ag)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ah != 0 {
		i = ah
		e = 0
		goto g
	}
	z = 34
	A = h
	B = ag
	C = 9
	goto i
P:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aM
	e = 0
	goto g
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	b = aQ
	goto h
p:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	ac = 262
	goto q
K:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = aa
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if bt&64 == 0 {
		ab = aa
		goto p
	}
	ac = 6
	goto q
e:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bq = *(*int32)(unsafe.Add(a, _consts[71]))
	br = Fn10001(m, bq, 0, 8440368, c+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bi&4 == 0 {
		v = u
		w = f
		V = d
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bj != f {
		Z = f
		goto e
	}
	v = u
	w = f
	V = d
	goto o
Q:
	ay = j + 88
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az == 0 {
		goto R
	}
	Q = az
S:
	R = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R+(be|Q)<<2)))
	if aA == -1 {
		goto T
	}
	S = aA + R
	aB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aB == b {
		U = S
		goto r
	}
	r = S
	s = aB
U:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bf != Q {
		goto f
	}
	if s == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != bg {
		goto f
	}
	bh = Fn27942(m, s+16, b+16, aC)
	a = m.M
	if bh == 0 {
		U = r
		goto r
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aD == -1 {
		goto V
	}
	T = aD + R
	aE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aE != b {
		r = T
		s = aE
		goto U
	}
	U = T
r:
	t = U
s:
	if t == 0 {
		Z = j
		goto e
	}
	aF = t
	f = j
	goto l
x:
	j = Fn10037(m, i)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aU = *(*int32)(unsafe.Add(a, _consts[71]))
	aV = Fn10001(m, aU, 0, 8440587, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
y:
	aX = Fn11765(m, b)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = aY
	goto z
A:
	o = 0
	goto k
C:
	o = 0
	goto k
D:
	a6 = Fn11765(m, b)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = a7
	goto E
F:
	P = 0
	goto n
H:
	P = 0
	goto n
R:
	bc = Fn11765(m, b)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = bd
	goto S
T:
	t = 0
	goto s
V:
	t = 0
	goto s
I:
	aG = 6
	goto J
L:
	x = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bv&64 != 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = bw - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto t
	}
	Fn9438(m, x)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
t:
	Fn9438(m, ad)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto M
N:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 1
	goto O
}
func Fn7384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, n, d, t, P, u, Q, q, R, v, w, S, x, T, o, y int32
	var z, U, A, B, C, D, E, F, V, G, b, c, W, e, X, H int32
	var Y, I, Z, f, g, aa, J, ab, ac, K, h, i, ad, L, ae, af int32
	var r, ag, j, k, ah, N, ai, aj, l, ak, O, al, s int32
	p = 0
	n = m.G0
	d = n + -64
	m.G0 = d
	t = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != t {
		goto g
	}
	q = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x != 0 {
		o = x
		goto d
	}
	T = *(*int32)(unsafe.Add(a, 12))
	G = 0
	b = T
i:
	c = G + 16
	if 256 <= uint32(b) {
		goto j
	}
	I = Fn12030(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(ac)))
	if K == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = af
	r = Fn27766(m, 1, n+-4, n+-32, 16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn8924(m, 0, 2, 8568553, n+-48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = Fn9485(m, b&248+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	O = l + 16
	if b != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b+O))) = uint8(al)
b:
	m.G0 = d - -64
	return
e:
	Fn9525(m, C, F, 0, E, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		C = t
		D = p
		E = p
		F = p
		goto e
	}
a:
	return
f:
	C = 9
	D = q
	E = A
	F = B
	goto e
d:
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	U = Fn27955(m, o+y)
	a = m.M
	if z == U {
		G = o
		b = z
		goto i
	}
	A = y
	B = 1
	goto f
h:
	v = 1
	w = Fn9542(m, q, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 0 {
		o = w
		goto d
	}
	A = 16
	B = v
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 255
	Fn8924(m, 0, 2, 8518059, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = Fn9485(m, b&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	H = e + 16
	if b != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(Y)
	goto b
p:
	base.MemoryCopy(m, H, c, b)
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto b
k:
	f = Fn27955(m, c)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	J = g + 16
	if f != 0 {
		goto r
	}
s:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(f+J))) = uint8(ab)
	s = g
	goto c
r:
	base.MemoryCopy(m, J, c, f)
	goto s
l:
	h = Fn27955(m, c)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	L = i + 16
	if h != 0 {
		goto t
	}
u:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(h+L))) = uint8(ae)
	s = i
	goto c
t:
	base.MemoryCopy(m, L, c, h)
	goto u
m:
	j = Fn27955(m, r)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	N = k + 16
	if j != 0 {
		goto v
	}
w:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(N+j))) = uint8(ai)
	s = k
	goto c
v:
	base.MemoryCopy(m, N, r, j)
	goto w
n:
	base.MemoryCopy(m, O, c, b)
	goto o
}
func Fn7438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, Y, z, Z, aa, n, ab, ac, ad, ae, A, B, C, D, E int32
	var j, af, F, o, ag, ah, G, H, ai, l, I, p, aj, ak, J, K int32
	var al, am, L, q, an, r, ao, ap, N, O, aq, k, s, P, Q, R int32
	var ar, b, c, d, e, as, at, f, g, au, av, t, u, S, aw, ax int32
	var T, U, V, W, ay, az, v, w, x, y, aA, X, aB, aC int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-7) <= 4294967290 {
		goto l
	}
	z = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 9 {
		goto m
	}
n:
	A = 1
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B != 0 {
		goto o
	}
	C = 9
p:
	if B != 0 {
		goto q
	}
	D = 14
r:
	b = z
	c = A
	d = C
	e = D
b:
	Fn9525(m, d, c, 0, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
e:
	return
d:
	Fn9208(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = Fn7439(m, F, E, base.I32_extend8_s(v), base.I32_extend8_s(w), y, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9211(m, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if X < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto e
f:
	W = 0
	Fn8924(m, W, 8192, 8846150, W)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if az != 0 {
		goto e
	}
	v = T
	w = U
	x = V
	y = 92
	goto d
t:
	if an != 1 {
		goto u
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if f == 0 {
		T = t
		U = u
		V = g
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 2 <= uint32(S) {
		goto v
	}
	if S == 0 {
		v = t
		w = u
		x = g
		y = -1
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	v = t
	w = u
	x = g
	y = ax
	goto d
g:
	Fn9533(m, 3, 8601750, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
c:
	if I == 1 {
		goto t
	}
	goto g
w:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	f = k
	g = at
	goto c
l:
	Fn9524(m, 2, 6)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		b = h
		c = h
		d = 1
		e = 0
		goto b
	}
a:
	return
h:
	E = l0 - -64
	j = 9
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af != 7 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == 2 {
		goto y
	}
	o = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag == 6 {
		goto z
	}
	G = 3
	H = Fn9542(m, o, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 0 {
		l = H
		goto i
	}
	b = o
	c = G
	d = j
	e = 4
	goto b
m:
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa == ab {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ac == ad {
		goto h
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
o:
	C = A
	goto p
q:
	D = 0
	goto r
x:
	b = E
	c = 2
	d = j
	e = 6
	goto b
j:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if i == 4 {
		goto A
	}
	r = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao == 6 {
		goto B
	}
	N = 5
	O = Fn9542(m, r, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if O != 0 {
		k = O
		goto k
	}
	b = r
	c = N
	d = j
	e = 4
	goto b
y:
	L = 44
C:
	T = L
	U = 34
	V = h
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 4 <= uint32(i) {
		goto D
	}
	if I != 1 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	L = am
	goto C
z:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	l = ah
	goto i
D:
	p = l0 + 96
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aj == 6 {
		goto E
	}
	J = 4
	K = Fn9542(m, p, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto j
	}
	b = p
	c = J
	d = j
	e = 4
	goto b
E:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ak
	goto j
A:
	f = 0
	g = h
	goto c
k:
	if i != 6 {
		f = k
		g = h
		goto c
	}
	s = l0 + 128
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if P == 6 {
		goto w
	}
	if P == 1 {
		f = k
		g = h
		goto c
	}
	Q = 6
	R = Fn9542(m, s, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if R != 0 {
		f = k
		g = R
		goto c
	}
	b = s
	c = Q
	d = j
	e = 5
	goto b
B:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	k = ap
	goto k
u:
	Fn9533(m, 4, 8601750, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
v:
	Fn9533(m, 5, 8601696, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, ah, c, s, ai, D, aj, ak, t, al, am, an, ao, E, F, G int32
	var H, u, g, ap, aq, I, J, ar, K, L, v, as, N, O, at, au int32
	var j, k, l, n, av, aw, o, w, x, y, h, P, Q, ax, R, S int32
	var T, ay, U, V, z, W, X, az, Y, Z, aa, aA, ab, ac, ad, aB int32
	var ae, af, A, p, ag, aC, d, aD, e, aE, aF, aG, B, aH, aI, aJ int32
	var aK, b, aL, f, aM, aN, aO, C, aP, q, aQ, r, aR, aS int32
	i = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(s-5) <= 4294967292 {
		goto k
	}
	D = l1 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aj == 9 {
		goto l
	}
m:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[6]))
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
	j = G
	k = D
	l = H
	n = E
c:
	Fn9525(m, j, n, 0, l, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	ag = K + 16
	if A&1 != 0 {
		goto r
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aJ&2 == 0 {
		goto s
	}
t:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	b = Fn9149(m, ag, p, aK&1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if b == 0 {
		goto u
	}
	f = g + 24
	if l0 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP + 1
	q = b
e:
	aQ = *(*int32)(unsafe.Add(a, _consts[74]))
	r = Fn11500(m, q, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto b
f:
	h = g + 66
	P = 114
	Q = Fn27947(m, h, P)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ax == P {
		goto y
	}
	R = 0
z:
	if R == 0 {
		goto A
	}
B:
	V = x | 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	z = V
C:
	W = 119
	X = Fn27947(m, h, W)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if az == W {
		goto D
	}
	Y = 0
E:
	if Y != 0 {
		goto g
	}
	Z = 43
	aa = Fn27947(m, h, Z)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aA == Z {
		goto F
	}
	ab = 0
G:
	if ab != 0 {
		goto g
	}
	ac = 97
	ad = Fn27947(m, h, ac)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aB == ac {
		goto H
	}
	ae = 0
I:
	if ae == 0 {
		A = z
		p = y
		goto d
	}
g:
	af = z | 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	A = af
	p = y
	goto d
h:
	if s == 4 {
		goto J
	}
	w = 0
K:
	if o&3 != 0 {
		A = o
		p = w
		goto d
	}
	x = o
	y = w
	goto f
L:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aw
	goto h
k:
	Fn9524(m, 2, 4)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		j = 1
		k = i
		l = i
		n = i
		goto c
	}
a:
	return
i:
	u = l1 - -64
	g = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if ap == 6 {
		goto M
	}
	I = 2
	J = Fn9542(m, u, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto j
	}
	j = 9
	k = u
	l = 4
	n = I
	goto c
l:
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ak == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == an {
		goto i
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
n:
	G = E
	goto o
p:
	H = 0
	goto q
j:
	if s == 2 {
		goto N
	}
	v = l1 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if as == 4 {
		goto O
	}
	O = 3
	at = Fn9548(m, v, c+12, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto L
	}
	j = 9
	k = v
	l = 0
	n = O
	goto c
M:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	K = aq
	goto j
N:
	L = 0
	x = L
	y = L
	goto f
O:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	o = N
	goto h
J:
	w = l1 + 96
	goto K
y:
	R = Q
	goto z
A:
	S = 43
	T = Fn27947(m, h, S)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ay == S {
		goto P
	}
	U = 0
Q:
	if U == 0 {
		z = x
		goto C
	}
	goto B
P:
	U = T
	goto Q
D:
	Y = X
	goto E
F:
	ab = aa
	goto G
H:
	ae = ad
	goto I
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	d = Fn9149(m, ag, p, aC&1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto R
	}
	e = g + 8
	if l0 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	if B != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH + 1
V:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aI&2 != 0 {
		goto t
	}
	q = d
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
S:
	aE = Fn9154(m, e, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto V
	}
	Fn9157(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = d
	goto U
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
v:
	aM = Fn9154(m, f, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		q = b
		goto e
	}
	Fn9157(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = b
	goto x
}
func Fn7835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, R, j, w, x, S, o, T, U, y, z, V, b, p, W, A int32
	var B, X, C, D, E, F, G, H, Y, I, q, r, J, e, K, Z int32
	var k, aa, L, ab, ac, l, ad, ae, s, af, f, n, t, u, N, O int32
	var ag, d, c, h, ah, ai, aj, g, ak, P, al, i, am, Q int32
	v = 0
	R = m.G0
	j = R - 256
	m.G0 = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto h
	}
	y = 1
	z = Fn9542(m, o, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if z == 0 {
		C = o
		D = y
		goto i
	}
	b = z
j:
	if w == 1 {
		goto d
	}
	p = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto k
	}
	A = 2
	B = Fn9542(m, p, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if B != 0 {
		q = B
		goto e
	}
	C = p
	D = A
i:
	E = 9
	F = C
	G = D
	H = 4
l:
	Fn9525(m, E, G, 0, H, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
m:
	m.G0 = j + 256
	return
a:
	h = c - 16
	if h == d {
		goto n
	}
	if c == 16 {
		goto o
	}
	g = Fn9485(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	if h != 0 {
		goto p
	}
q:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(al)
	i = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am&64 != 0 {
		goto r
	}
	Q = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto m
t:
	d = f
	c = n + 16
	goto a
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ag
	c = s + 16
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto v
	}
	n = f
	t = f + 16
w:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+15)))))
	if 32 < uint32(u) {
		d = f
		c = t
		goto a
	}
	if u&59 == 9 {
		goto f
	}
	switch u {
	case 0, 10, 11, 12, 32:
		goto f
	default:
		goto t
	}
e:
	r = 16
	J = q + r
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if K == 1 {
		goto x
	}
	Fn7831(m, J, K, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if e == 0 {
		goto y
	}
	l = e
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+(b+15)))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+ad))))
	if ae != 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = af
	c = l + 16
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == 0 {
		goto d
	}
	q = I
	goto e
g:
	x = 1
	Fn9524(m, x, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		E = x
		F = v
		G = v
		H = 0
		goto l
	}
b:
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	b = U
	goto j
x:
	if e == 0 {
		d = e
		c = r
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	k = e
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k+(b+15)))))
	if Z != aa {
		d = e
		c = k + 16
		goto a
	}
	L = k - 1
	if L != 0 {
		k = L
		goto B
	}
	d = e
	c = r
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ac
	c = e + 16
	goto a
A:
	s = l - 1
	if s != 0 {
		l = s
		goto z
	}
	goto u
v:
	d = 0
	c = 16
	goto a
C:
	d = f
	c = 16
	goto a
f:
	N = 1
	O = n - N
	if O != 0 {
		n = O
		t = t - N
		goto w
	}
	goto C
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 == 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ai + 1
		i = b
		goto c
	}
	i = b
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, _consts[75]))
	i = aj
	goto c
p:
	P = 16
	base.MemoryCopy(m, g+P, b+P, h)
	goto q
r:
	Q = 6
	goto s
}
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, h, K, p, L, N, O, w, P, x, y, Q, R, i, c int32
	var j, S, q, T, U, V, z, W, A, X, Y, r, k, B, d, C int32
	var Z, l, aa, D, ab, n, ac, ad, s, t, ae, E, o, f, af, ag int32
	var e, ah, F, ai, aj, g, ak, G, u, H, I, al, v, am int32
	J = m.G0
	b = J - 288
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		i = l1
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if p&65280 != 0 {
		goto i
	}
	w = p
j:
	if w&255 == 6 {
		goto k
	}
	x = b + 16
	y = Fn9554(m, x, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		i = x
		c = y
		goto b
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	H = b + 16
	I = l2
l:
	Fn11796(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = I
m:
	if v == b {
		goto n
	}
e:
	m.G0 = b + 288
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 6 {
		r = l2
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if q&65280 != 0 {
		goto o
	}
	z = q
p:
	if z&255 == 6 {
		goto q
	}
	A = Fn9554(m, b, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A != 0 {
		r = b
		k = A
		goto c
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = b
r:
	if i != b+16 {
		v = u
		goto m
	}
	H = i
	I = u
	goto l
i:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = O
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = b + 16
	c = P
	goto b
a:
	return
c:
	B = k + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C == 1 {
		goto s
	}
	Fn7831(m, B, C, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		t = d + 16
		goto f
	}
	n = d
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+(c+15)))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(b+32)))))
	if ad != 0 {
		goto u
	}
	t = n + 16
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ae
	o = t
v:
	f = o - 16
	if E == f {
		goto g
	}
	if o != 16 {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, _consts[75]))
	g = aj
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak&64 != 0 {
		goto y
	}
	G = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	u = r
	goto r
o:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = V
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	r = b
	k = W
	goto c
w:
	e = Fn9485(m, f&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if f != 0 {
		goto A
	}
B:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(ai)
	g = e
	goto d
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	g = c
	goto d
h:
	if d != 0 {
		goto x
	}
	goto g
s:
	if d == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	l = d
D:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+(c+15)))))
	if Z != aa {
		E = d
		o = l + 16
		goto v
	}
	D = l - 1
	if D != 0 {
		l = D
		goto D
	}
	goto h
E:
	t = s + 16
	goto f
u:
	s = n - 1
	if s != 0 {
		n = s
		goto t
	}
	goto E
C:
	g = c
	goto d
A:
	F = 16
	base.MemoryCopy(m, e+F, c+F, f)
	goto B
y:
	G = 6
	goto z
n:
	Fn11796(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, r, s, t, j, u, v, w, x, k, ad, ae, b int32
	var c, y, af, z, ag, A, ah, B, ai, C, aj, D, ak, E, al, F int32
	var am, G, an, ao, ap, aq, ar, as, at, au, H, e, f, I, l, J int32
	var av, g, K, h, L, d, N, aw, O, P, ax, Q, R, ay, S, T int32
	var U, az, i, V, aA, W, aB, X, aC, Y, aD, Z, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aa, ab, ac int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	r = 16
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	t = 24
	j = n | (o<<(uint(p)%32) | q<<(uint(r)%32) | s<<(uint(t)%32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = u | (v<<(uint(p)%32) | w<<(uint(r)%32) | x<<(uint(t)%32))
	if j|k == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if k != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if j == ae {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = k
	b = 1
	c = 508
	y = n << (uint(b) % 32) & c
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	z = o << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	A = q << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	B = v << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	C = w << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	D = x << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	E = u << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	F = s << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	G = af | (ag | (ah | (ai | (aj | ak) | al | am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	H = an | (ao | (ap | (aq | (ar | (as | (at | au))))))
	e = l1 + 264
	f = l1 + 76
	I = 0
	l = -16
c:
	J = -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))))
	g = I + av
	K = 28 - g
	h = int32(int64(int32(uint32(H)>>(uint(K)%32))) | int64(H<<(uint(g)%32)))
	L = 12
	d = 508
	N = int32(uint32(h)>>(uint(L)%32)) & d
	aw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	O = 19
	P = int32(uint32(h)>>(uint(O)%32)) & d
	ax = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	Q = 5
	R = int32(uint32(h)>>(uint(Q)%32)) & d
	ay = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	S = 127
	T = 2
	U = h & S << (uint(T) % 32)
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	i = int32(int64(G<<(uint(g)%32)) | int64(int32(uint32(G)>>(uint(K)%32))))
	V = int32(uint32(i)>>(uint(O)%32)) & d
	aA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[97])))
	W = int32(uint32(i)>>(uint(L)%32)) & d
	aB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[98])))
	X = int32(uint32(i)>>(uint(Q)%32)) & d
	aC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	Y = i & S << (uint(T) % 32)
	aD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
	Z = aw | ax | ay | az | aA | aB | aC | aD
	*(*int32)(unsafe.Add(a, uint32(f+J))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+J))) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[101])))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	aG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104])))
	aI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	aL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	aa = aE | (aF | (aG | (aH | (aI | (aJ | (aK | aL))))))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	ab = 4
	ac = l + 1
	if ac != 0 {
		e = e - ab
		f = f + ab
		I = g
		l = ac
		goto c
	}
b:
	return
}
func Fn9285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, l, f, c, w, x, y, z, A, B, C, D, n, E, o int32
	var i, F, G, H, I, J, K, L, p, q, g, N, O, P, r, Q int32
	var R, s, h, j, S, d, T, k, U, V, W, X, Y, Z, t, aa int32
	var ab, ac, ad, u, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e int32
	var ap int32
	var aq, ar int64
	v = m.G0
	b = v - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l | 128
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn9460(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(x)
	aq = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = Fn10034(m, z, c, b - -64, 1, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if o == 0 {
		goto g
	}
	i = -1
	if A == i {
		goto h
	}
	switch o - 2 {
	case 0:
		e = i
		goto b
	default:
	case 4:
		goto d
	}
	J = Fn11640(m, b - -64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	Fn11796(m, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = i
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ap&-129 | l&128
	m.G0 = b + 80
	return e
a:
	return 0
g:
	e = -1
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9289250, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = i
	goto b
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g == p {
		j = p
		goto e
	}
	if uint32(g) <= uint32(l2) {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g - l2
	r = 0
	Fn9216(m, l0, r, 2, r, 77, 8438557, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = R
	h = l2
j:
	if h == 0 {
		j = h
		goto e
	}
	base.MemoryCopy(m, l1, s+16, h)
	j = h
e:
	Fn11796(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = Fn9460(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(k)
	ar = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	U = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = Fn10034(m, V, d, b - -64, k, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	t = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	if W == -1 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ah == 0 {
		goto l
	}
	ak = Fn11659(m, b - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto m
	}
n:
	Fn11796(m, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = j
	goto b
i:
	s = q
	h = g
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + u
	Fn9216(m, l0, 0, 2, 1, 39, 9099105, b+u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ag = af | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ag)
	e = -1
	goto b
l:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aj = ai | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aj)
	e = -1
	goto b
m:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	an = am | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(an)
	goto n
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, ac, ad, r, ae, af, ag, ah, C, ai, aj, ak, j, al, D, k int32
	var E, am, s, an, F, ao, G, H, t, ap, g, I, aq, J, ar, as int32
	var f, d, at, e, u, l, v, K, L, au, w, N, av, O, aw, n int32
	var ax, P, ay, Q, R, az, aA, h, aB, aC, S, aD, aE, T, aF, aG int32
	var aH, U, V, aI, aJ, x, y, aK, W, z, X, o, p, aL, Y, aM int32
	var aN, Z, A, aa, B, q, aO, ab, aP, i, aQ, aR, aS, b int32
	var aT, aU, aV, aW, aX, aY, aZ, a0 int64
	_ = aI
	c = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch ac - 7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		b = c
	case 4:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	}
a:
	return b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = l1 + 19
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if aq^1852991844|(ar^1701667182) == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if aG^1600745065|(aH^1952802655) != 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto o
	}
	x = V
p:
	y = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(aK|x)<<2)))
	if W == -1 {
		goto q
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == l2 {
		B = z
		goto f
	}
	o = z
	p = X
r:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aL != x {
		goto e
	}
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if Y != aM {
		goto e
	}
	aN = Fn27942(m, p+16, l2+16, Y)
	a = m.M
	if aN == 0 {
		B = o
		goto f
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Z == -1 {
		goto s
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != l2 {
		o = A
		p = aa
		goto r
	}
	B = A
f:
	q = B
g:
	if q == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+36)))
	if aP != 4 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if i != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	b = 0
	goto a
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if aZ != 8389750308618530659 {
		b = c
		goto a
	}
	j = 0
	al = *(*int32)(unsafe.Add(a, _consts[114]))
	D = Fn11323(m, al, l2)
	a = m.M
	if D != 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if H&-2 != 4 {
		g = j
		goto b
	}
	t = Fn9947(m, l2+16, H)
	a = m.M
	if t == 0 {
		g = j
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	g = 1
b:
	I = g
w:
	return I - 1
m:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if aX^8028074728750348389|(aY^7234298746084548462) != 0 {
		b = c
		goto a
	}
	C = Fn11251(m, 25635220, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if C == 0 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+76)))
	if ak != 1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return 0
h:
	ad = *(*int32)(unsafe.Add(a, _consts[115]))
	r = Fn11251(m, ad, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if r == 0 {
		b = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af != 1 {
		b = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+60))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+76)))
	if ah != 1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return 0
k:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if aV^7020105084698588009|(aW^7308324465885864291) != 0 {
		b = c
		goto a
	}
	goto h
l:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int64)(unsafe.Add(a, uint32(l1+23)))
	if aT^7957695015192261990|(aU^8319401308488818542) == 0 {
		goto h
	}
	b = c
	goto a
c:
	return 0
x:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aj != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E&5 != 1 {
		g = j
		goto b
	}
	if E&2 != 0 {
		goto y
	}
z:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if F&65280 == 0 {
		g = 1
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + G
	I = G
	goto w
y:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if am&16 != 0 {
		g = j
		goto b
	}
	goto z
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if as != 47 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = Fn9485(m, f&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if f != 0 {
		goto A
	}
B:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(u)
	if f == u {
		goto C
	}
	l = e + f
	v = u
D:
	K = v + (l - 1)
	if uint32(K) < uint32(e) {
		goto E
	}
	L = v - 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au == 47 {
		v = L
		goto D
	}
	w = L
F:
	N = w + (l - 1)
	if uint32(N) < uint32(e) {
		goto G
	}
	O = w - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw != 47 {
		w = O
		goto F
	}
	n = O
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	if ax != 47 {
		goto I
	}
	P = n - 1
	if uint32(e) <= uint32(l+P) {
		n = P
		goto H
	}
	ay = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ay)
	h = 1
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aB == 47 {
		goto J
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = c
		goto a
	}
	Fn9438(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	return -1
A:
	base.MemoryCopy(m, e, l2+16, f)
	goto B
C:
	h = 0
	goto d
E:
	aA = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	h = 1
	goto d
G:
	av = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(av)
	h = 1
	goto d
I:
	Q = f + n
	R = 1
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e+R))) = uint8(az)
	h = Q + R
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC&64 != 0 {
		goto K
	}
	S = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	return 0
K:
	S = 6
	goto L
o:
	aI = Fn11765(m, l2)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = aJ
	goto p
q:
	q = 0
	goto g
s:
	q = 0
	goto g
t:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aO != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aQ&64 == 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	return 0
}
func Fn9663(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, d, g, e, h, i, f, b, o, c, j, k int32
	l = *(*int32)(unsafe.Add(a, _consts[118]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 24 <= uint32(g-e) {
		goto a
	}
	h = 40
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	b = Fn9485(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	j = 64
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if n&j != 0 {
		goto f
	}
	k = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 24
	c = e
	goto e
b:
	f = h
	goto c
d:
	return 0
f:
	k = 6
	goto g
}
func Fn9698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, Y, c, g, C, b, e, D, h, i, f, E, j, F, d int32
	var G, k, Z, l, aa, ab, H, ac, I, J, K, ad, L, n, ae, o int32
	var af, ag, N, ah, O, P, Q, ai, aj, ak, al, p, R, q, am, r int32
	var an, ao, S, ap, T, U, V, aq, ar, as, s, at, t, au, u, av int32
	var aw, ax, v, W, ay, az, aA, w, aB, x, aC, y, aD, aE, aF, z int32
	var X, aG, aH int32
	_, _, _, _, _ = aa, af, an, av, aD
	A = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if B != 256 {
		goto e
	}
	Fn9688(m, l0, l1, 0, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(au) {
		v = t
		W = s
		goto g
	}
	u = t
h:
	av = Fn11736(m, l0, u, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	W = ax
g:
	ay = 123
	*(*uint8)(unsafe.Add(a, uint32(v+W+15))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = v
	Fn9701(m, l0, l1, 0, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aC) {
		z = x
		X = w
		goto j
	}
	y = x
k:
	aD = Fn11736(m, l0, y, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	X = aF
j:
	aG = 125
	*(*uint8)(unsafe.Add(a, uint32(z+X+15))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = z
	return
e:
	if B != 64 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Y != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = g + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		d = A
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if e == 95 {
		goto c
	}
	if 126 < uint32(e) {
		goto c
	}
	if 229 < uint32((e-91)&255) {
		goto c
	}
	if uint32((e-123)&255) < 230 {
		d = A
		goto b
	}
c:
	D = 1
	if b == D {
		d = D
		goto b
	}
	h = g + 17
	i = b - 2
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	E = 255
	j = base.B2i32(f == 95) | base.B2i32(126 < uint32(f)) | base.B2i32(uint32((f-48)&E) < 10) | base.B2i32(uint32((f&223-65)&E) < 26)
	if j == 0 {
		d = j
		goto b
	}
	F = 1
	if i != 0 {
		h = h + F
		i = i - F
		goto l
	}
	d = j
b:
	if d != 0 {
		goto m
	}
	if c == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = L + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ae) {
		O = n
		P = c
		Q = L
		goto o
	}
	o = n
p:
	af = Fn11736(m, l0, o, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = o
	P = N
	Q = ah
o:
	ai = 10107
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9709(m, l0, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(am) {
		T = p
		U = q
		V = R
		goto r
	}
	r = q
s:
	an = Fn11736(m, l0, r, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = r
	V = ap
r:
	aq = 32039
	*(*uint16)(unsafe.Add(a, uint32(T+V)+16)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = U
	return
m:
	if c != 0 {
		goto t
	}
	l = b
u:
	aa = Fn11736(m, l0, l, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = l
	J = H
	K = ac
v:
	if b != 0 {
		goto w
	}
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = I
	return
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G + b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(Z) {
		I = k
		J = c
		K = G
		goto v
	}
	l = k
	goto u
a:
	return
w:
	base.MemoryCopy(m, J+K+16, C, b)
	goto x
n:
	o = 2
	goto p
q:
	r = 2
	goto s
f:
	u = 1
	goto h
i:
	y = 1
	goto k
}
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, j, k, S, T, u, U, v, b, w, V, x, d, e, l int32
	var y, z, A, n, W, B, X, Y, Z, C, D, aa, ab, h, ac, ad int32
	var ae, o, p, E, F, f, g, q, G, H, I, r, af, J, ag, ah int32
	var ai, K, L, aj, ak, i, al, am, an, s, t, N, O, P, Q, ao int32
	var ap, aq int64
	R = l1
	c = *(*int32)(unsafe.Add(a, _consts[120]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j + 1
	k = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(j) < uint32(k) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = k << 2
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = Fn9486(m, T, k*112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	v = u
g:
	b = v + j*28
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(R)
	V = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	return b
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v = S
	goto g
a:
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(x)
	if x == 1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = Y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	goto i
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aa != 6 {
		o = D
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	h = m.T0[ab].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&64 == 0 {
		o = h
		goto c
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(ae)
	o = h
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	p = C + e<<4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	E = e
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+124))
	C = Z
	goto b
n:
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(e) < uint32(l) {
		goto p
	}
	y = l << 4
	z = l
q:
	A = y + 256
	n = z + 16
	if uint32(n) <= uint32(e) {
		y = A
		z = n
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	W = *(*int32)(unsafe.Add(a, uint32(d)+124))
	B = Fn9486(m, W, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = B
	C = B
	goto b
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(F)
	if F == 1 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = ah
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	goto k
d:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aj != 6 {
		s = L
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	i = m.T0[ak].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 == 0 {
		s = i
		goto e
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(an)
	s = i
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	t = K + g<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	N = g
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+124))
	K = ai
	goto d
r:
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(g) < uint32(q) {
		goto t
	}
	G = q << 4
	H = q
u:
	I = G + 256
	r = H + 16
	if uint32(r) <= uint32(g) {
		G = I
		H = r
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = r
	af = *(*int32)(unsafe.Add(a, uint32(f)+124))
	J = Fn9486(m, af, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = J
	K = J
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[120]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(Q)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto m
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, j, k, S, T, u, U, v, b, w, V, x, d, e, l int32
	var y, z, A, n, W, B, X, Y, Z, C, D, aa, ab, h, ac, ad int32
	var ae, o, p, E, F, f, g, q, G, H, I, r, af, J, ag, ah int32
	var ai, K, L, aj, ak, i, al, am, an, s, t, N, O, P, Q, ao int32
	var ap, aq int64
	R = l1
	c = *(*int32)(unsafe.Add(a, _consts[120]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j + 1
	k = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(j) < uint32(k) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = k << 2
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = Fn9486(m, T, k*112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	v = u
g:
	b = v + j*28
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(R)
	V = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	return b
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v = S
	goto g
a:
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(x)
	if x == 1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = Y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	goto i
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aa != 6 {
		o = D
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	h = m.T0[ab].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&64 == 0 {
		o = h
		goto c
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(ae)
	o = h
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	p = C + e<<4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	E = e
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+124))
	C = Z
	goto b
n:
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(e) < uint32(l) {
		goto p
	}
	y = l << 4
	z = l
q:
	A = y + 256
	n = z + 16
	if uint32(n) <= uint32(e) {
		y = A
		z = n
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	W = *(*int32)(unsafe.Add(a, uint32(d)+124))
	B = Fn9486(m, W, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = B
	C = B
	goto b
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(F)
	if F == 1 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = ah
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	goto k
d:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aj != 6 {
		s = L
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	i = m.T0[ak].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 == 0 {
		s = i
		goto e
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(an)
	s = i
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	t = K + g<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	N = g
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+124))
	K = ai
	goto d
r:
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(g) < uint32(q) {
		goto t
	}
	G = q << 4
	H = q
u:
	I = G + 256
	r = H + 16
	if uint32(r) <= uint32(g) {
		G = I
		H = r
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = r
	af = *(*int32)(unsafe.Add(a, uint32(f)+124))
	J = Fn9486(m, af, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = J
	K = J
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[120]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(Q)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto m
}
func Fn10472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, e, af, g, ag, w, ah, ai, aj, ak, al, h, am, x, an int32
	var y, ao, ap, aq, z, i, f, ar, as, A, at, B, au, av, aw, ax int32
	var C, j, k, l, D, c, E, F, G, H, ay, I, az, J, K, aA int32
	var L, aB, n, aC, aD, aE, aF, o, p, N, O, P, q, Q, R, S int32
	var T, aG, U, aH, V, W, r, X, aI, d, aJ, Y, Z, s, t, aa int32
	var b, ab, aK, aL, aM, ac, aN, ad, ae, aO, aP int32
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag == 6 {
		goto e
	}
	ai = Fn11646(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+ak<<2))) = ai
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if am == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	y = an - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	if aq != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = ax
g:
	j = 1
	k = C + j
	if uint32(k) <= uint32(j) {
		goto h
	}
	l = k
i:
	D = l & 3
	if uint32(k) < 4 {
		goto j
	}
	c = e
	E = 0
	F = 512
	G = u
k:
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+J)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = ay + (az + (aA + (aB + E)))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = aC & (aD & (aE & (F & aF)))
	p = G + J
	if l&-4 != p {
		c = c + 16
		E = n
		F = o
		G = p
		goto k
	}
	if D == 0 {
		r = n
		X = o
		goto l
	}
	N = n
	O = o
	P = p
m:
	q = l0 + (v + P<<2)
	Q = N
	R = O
	S = D
n:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aG + Q
	aH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = R & aH
	W = S - 1
	if W != 0 {
		q = q + 4
		Q = U
		R = V
		S = W
		goto n
	}
	r = U
	X = V
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn9485(m, r&-8+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	Z = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X | 22
	s = d + 16
	t = e
	aa = Y
o:
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab != 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aL&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	ad = s + aK
	ae = aa + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ae) <= uint32(aO) {
		s = ad
		t = t + 4
		aa = ae
		goto o
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aP)
	return l1 + 28
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e+w<<2))) = ah
	C = w
	goto g
a:
	return 0
f:
	z = 0
	i = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	A = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	B = z + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(B) <= uint32(au) {
		z = B
		i = i + 4
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aw
h:
	l = j
	goto i
j:
	N = 0
	O = 512
	P = u
	goto m
p:
	base.MemoryCopy(m, s, b+16, ab)
	goto q
}
func Fn10662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, d, ak, al, am, f, an, g, ao, ap, j, aq, c, G, ar int32
	var as, k, l, at, au, r, av, H, s, t, u, I, J, K, v, L int32
	var w, aw, x, y, N, ax, O, z, P, n, o, ay, Q, az, aA, R int32
	var A, S, B, h, aB, aC, T, U, aD, e, V, W, X, aE, C, Y int32
	var aF, p, aG, Z, aH, aI, aJ, aK, aL, aM, b, aN, aO, aa, ab, ac int32
	var aP, D, ad, aQ, q, aR, ae, aS, aT, i, af, aU, aV, E, F, aW int32
	var ag, aX, aY, ah, aZ int32
	var a0, a1, a2 int64
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = al + am
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != an {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= g {
		T = g
		goto f
	}
	if 0 < g {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	if g != -1 {
		goto o
	}
	x = j
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y+(N|ax)<<2)))
	if O == -1 {
		goto q
	}
	z = O + y
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if P == c {
		B = z
		goto g
	}
	n = z
	o = P
r:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay != N {
		goto d
	}
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != az {
		goto d
	}
	aA = Fn27942(m, o+16, c+16, Q)
	a = m.M
	if aA == 0 {
		B = n
		goto g
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == -1 {
		goto s
	}
	A = R + y
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S != c {
		n = A
		o = S
		goto r
	}
	B = A
g:
	h = B
h:
	if h == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aC - h - 2
	e = h
e:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V&65280 == 0 {
		p = e
		goto i
	}
	if V&255 == 10 {
		goto t
	}
	C = e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	p = C
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aG
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(Z))) = a0
	ah = l1
v:
	aZ = m.G0
	m.G0 = aZ + 32
	return ah + 28
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	b = m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, aJ, 3, f, l0+aK)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+aO {
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aT != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af - 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if ag&65280 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aY
	goto v
f:
	U = T + d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aD == 0 {
		goto a
	}
	e = U
	goto e
n:
	if g&2 == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	T = ap
	goto f
o:
	G = -2 - g
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ar*24) <= uint32(G) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = as + G
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == c {
		e = k
		goto e
	}
	if l == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at != au {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != av {
		goto c
	}
	H = 16
	s = 0
	if r == s {
		w = s
		goto k
	}
	t = l + H
	u = c + H
	I = r
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J == K {
		goto z
	}
	w = J - K
k:
	if w == 0 {
		e = k
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = aw
	goto p
z:
	v = 1
	L = I - v
	if L != 0 {
		t = t + v
		u = u + v
		I = L
		goto y
	}
	w = s
	goto k
q:
	h = 0
	goto h
s:
	h = 0
	goto h
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = W + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if aE == 0 {
		p = X
		goto i
	}
	C = X
	goto u
j:
	return 0
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa&65280 == 0 {
		q = b
		goto l
	}
	if aa&255 == 10 {
		goto A
	}
	D = b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	q = D
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = l0 + aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(ae))) = a1
	goto b
A:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = ab + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aP == 0 {
		q = ac
		goto l
	}
	D = ac
	goto B
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn9481(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn10719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, U, V, b, z, W, o, A, B, X, C, c, Y, e int32
	var Z, p, f, aa, d, D, E, ab, q, ac, ad, ae, af, ag, r, ah int32
	var s, ai, F, aj, ak, al, am, an, g, G, ao, H, ap, t, i, u int32
	var I, aq, J, v, K, j, k, ar, L, as, at, N, w, O, x, l int32
	var P, au, av, y, aw, ax, ay, h, az, aA, n, aB, aC, aD, aE, aF int32
	var Q, aG, aH int32
	var aI int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + V
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + W
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A != 8 {
		goto j
	}
	C = o
k:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != Z {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p < 16 {
		goto m
	}
	f = p + c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&7296 == 0 {
		goto a
	}
	if D&128 == 0 {
		goto n
	}
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah != 8 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if F&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = m.G0
	m.G0 = aH + 32
	return aG + 28
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+36))
	y = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, P, 5, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if y == 0 {
		goto q
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	switch aF {
	case 0:
		goto r
	default:
		Q = y
	case 15:
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
m:
	if 0 < p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(G) {
		goto u
	}
	t = g
v:
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u+(I|aq)<<2)))
	if J == -1 {
		goto w
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == i {
		x = v
		goto f
	}
	j = v
	k = K
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ar != I {
		goto d
	}
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != as {
		goto d
	}
	at = Fn27942(m, k+16, i+16, L)
	a = m.M
	if at == 0 {
		x = j
		goto f
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto y
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != i {
		j = w
		k = O
		goto x
	}
	x = w
f:
	l = x
g:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto a
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&128 != 0 {
		goto z
	}
	Fn10064(m, d, 8405026)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
B:
	Fn10091(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
j:
	switch A {
	case 0:
		goto B
	default:
		goto e
	case 10:
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if X != 8 {
		goto e
	}
	C = B + 8
	goto k
n:
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	if E == 0 {
		goto C
	}
	q = E
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == ac {
		goto E
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&8 == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = Fn11543(m, af, q)
	a = m.M
	r = ag
h:
	if r != 0 {
		goto a
	}
	goto o
C:
	ab = Fn10026(m)
	a = m.M
	q = ab
	goto D
E:
	r = 1
	goto h
F:
	r = 0
	goto h
b:
	return 0
z:
	Fn10062(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto A
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ao&64 == 0 {
		goto G
	}
H:
	H = Fn11278(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	t = H
	goto v
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = G - 1
	goto H
w:
	l = 0
	goto g
y:
	l = 0
	goto g
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	h = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, P, 5, e, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if b == h {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	if aE == 0 {
		Q = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
I:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aA != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if aB != 1 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(h))) = aI
	Fn9481(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
}
func Fn10932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, C, D, E, F, G, e, o, H, I, J, c, p, K, L int32
	var g, N, q, O, r, P, Q, d, R, S, s, T, h, U, t, V int32
	var u, W, X, f, i, Y, v, Z, aa, j, ab, w, ac, x, ad, ae int32
	var k, l, af, n, ag, ah, y, z, ai, aj, ak, A int32
	var al, am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if B&2 != 0 {
		goto e
	}
	Fn11796(m, b+56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if I&16 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&255 == 10 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if n&65280 != 0 {
		goto h
	}
	y = n
i:
	if y&255 != 4 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z <= ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	C = Fn10924(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
a:
	return 0
f:
	if o&255 == 12 {
		goto l
	}
	c = e
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 1 {
		goto n
	}
	if p&255 != 10 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Q
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	c = J
	goto m
o:
	d = Fn9460(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
	goto q
n:
	if p&255 == 10 {
		goto p
	}
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if q&65280 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if v&65280 != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ab == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto s
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	y = ah
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	goto k
}
func Fn11356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, r, o, N, O, aA, aB, P, u, s, aC, aD, v, k, aE int32
	var Q, aF, t, w, R, S, T, U, aG, V, W, p, X, q, l, c int32
	var Y, aH, aI, aJ, Z, g, n, aK, aa, ab, ac, x, y, ad, aL, ae int32
	var aM, af, z, ag, A, B, aN, aO, ah, h, aP, ai, aj, ak, C, D int32
	var al, aQ, am, aR, an, E, ao, F, ap, aS, i, j, aT, aq, G, H int32
	var ar, aU, as, aV, at, I, au, J, aW, aX, d, av, K, aY, aZ, a0 int32
	var a1, a2, aw, b, e, ax, ay, a3, a4, f int32
	var a5 int64
	L = 0
	az = m.G0
	r = az - 16
	m.G0 = r
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	N = o & 256
	if N == L {
		goto g
	}
	O = Fn11353(m, l0, l1, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	Fn11383(m, O, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = 2
c:
	m.G0 = r + 16
	return f
g:
	P = int32(uint32(N) >> 8)
	u = 0
	if o&4096 == u {
		v = P
		k = u
		goto h
	}
	s = Fn11353(m, l0, l1, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if s == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[124]))
	if s == aD {
		goto t
	}
	v = P
	k = s
h:
	if o&32768 == 0 {
		w = k
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aE&32 == 0 {
		w = k
		goto d
	}
	if k != 0 {
		t = k
		goto i
	}
	Q = Fn11353(m, l0, l1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Q != 0 {
		t = Q
		goto i
	}
	R = 1
	S = L
u:
	if o&4194304 != 0 {
		goto v
	}
	V = l3
	W = l3 + 8
w:
	p = o & 524288
	X = l1 + 16
	q = V
	l = R
	c = S
x:
	Y = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if Y&524288 != 0 {
		goto y
	}
	if Y&16777216 == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[125]))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+264))
	g = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if g != aK {
		goto e
	}
	aa = 16
	ab = n + aa
	ac = Z + aa
	if ab == ac {
		goto A
	}
	if g == 0 {
		goto j
	}
	x = ab
	y = ac
	ad = g
B:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[126]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[126]))))
	if ae == af {
		goto C
	}
	A = ae - af
k:
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if aN&2 != 0 {
		ap = B
		goto l
	}
	i = B
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != aT {
		goto m
	}
	aq = i + 16
	if X == aq {
		goto D
	}
	if j == 0 {
		goto n
	}
	G = X
	H = aq
	ar = j
E:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[126]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[126]))))
	if as == at {
		goto F
	}
	J = as - at
o:
	if J != 0 {
		goto m
	}
	if p != 0 {
		b = l
		e = c
		goto b
	}
	f = 2
	goto c
a:
	return 0
t:
	Fn11383(m, s, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = 2
	goto c
s:
	v = 1
	k = u
	goto h
G:
	Fn11383(m, t, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = 2
	goto c
d:
	R = v
	S = w
	goto u
i:
	if l0 == t {
		goto G
	}
	w = t
	goto d
v:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = T + 4
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	V = U
	W = U + aG<<3
	goto w
H:
	if b&1 != 0 {
		goto I
	}
	ay = int32(uint32(p) >> 18)
J:
	f = ay
	goto c
b:
	ax = q + 8
	if uint32(ax) < uint32(W) {
		q = ax
		l = b
		c = e
		goto x
	}
	goto H
p:
	if p == 0 {
		b = l
		e = aw
		goto b
	}
	f = 0
	goto c
y:
	a5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a5
	aH = Fn11356(m, l0, l1, l2, r+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	switch aH {
	case 0:
		aw = c
		goto p
	case 1:
		goto K
	case 2:
	default:
		b = 1
		e = c
		goto b
	}
	if p != 0 {
		b = l
		e = c
		goto b
	}
	f = 2
	goto c
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = l
	e = c
	goto b
l:
	aS = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i = aS
	goto f
e:
	aO = *(*int32)(unsafe.Add(a, _consts[125]))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+260))
	h = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h != aP {
		i = n
		goto f
	}
	ai = 16
	aj = n + ai
	ak = ah + ai
	if aj == ak {
		goto L
	}
	if h == 0 {
		goto q
	}
	C = aj
	D = ak
	al = h
M:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[126]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[126]))))
	if am == an {
		goto N
	}
	F = am - an
r:
	if F != 0 {
		i = n
		goto f
	}
	ap = l2
	goto l
A:
	A = 0
	goto k
j:
	A = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto k
C:
	z = 1
	ag = ad - z
	if ag != 0 {
		x = x + z
		y = y + z
		ad = ag
		goto B
	}
	goto j
L:
	F = 0
	goto r
q:
	F = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto r
N:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto M
	}
	goto q
m:
	if c == 0 {
		goto O
	}
	d = c
P:
	av = 1
	K = Fn11353(m, l2, i, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if d == 0 {
		b = av
		e = d
		goto b
	}
	if K == 0 {
		b = av
		e = d
		goto b
	}
	aZ = Fn11354(m, d, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aw = d
		goto p
	}
	Fn11383(m, d, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11383(m, K, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if p != 0 {
		b = l
		e = d
		goto b
	}
	f = 2
	goto c
D:
	J = 0
	goto o
n:
	J = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto o
F:
	I = 1
	au = ar - I
	if au != 0 {
		G = G + I
		H = H + I
		ar = au
		goto E
	}
	goto n
O:
	aW = Fn11353(m, l0, l1, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = aW
	goto P
I:
	ay = -1
	goto J
}
func Fn12322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, e, u, p, q, l, f, v, h, r, i, w, x, G, H, I int32
	var y, J, s, K, L, N, b, O, z, d, n, o, P, c, A, j int32
	var k, Q, t, B, g, C, R, D, S, T, U, V, W, X, Y, Z int32
	var aa, ab int32
	var E int64
	F = m.G0
	e = F - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if u&524288 != 0 {
		goto h
	}
	p = 50000
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(a, uint32(q)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 26 <= uint32((v&223-65)&255) {
		goto j
	}
	if uint32(l) <= uint32(f) {
		goto d
	}
k:
	h = 1
l:
	r = f + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((i-48)&255) < 10 {
		goto g
	}
	if uint32((i&223-65)&255) < 26 {
		goto g
	}
	if uint32(i-45) < 2 {
		goto g
	}
	if i != 95 {
		goto m
	}
g:
	w = 1
	x = h + w
	if uint32(f+x-w) < uint32(l) {
		h = x
		goto l
	}
m:
	if uint32(l) <= uint32(r) {
		goto d
	}
	if base.I32_extend8_s(i) <= 0 {
		goto d
	}
	if uint32(p) < uint32(h) {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	Fn12160(m, e, H, f, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	K = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = K + h
	if y == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
b:
	m.G0 = e + 16
	return
h:
	p = 10000000
	goto i
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b = Fn12335(m, l1, e+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	switch b - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto q
	default:
	}
	if b == 32 {
		goto b
	}
q:
	z = int32(uint32(u)>>17) & 1
	if z == 0 {
		goto r
	}
	switch b - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto s
	default:
	}
	if b == 32 {
		goto e
	}
s:
	if b <= 255 {
		goto t
	}
	o = 1
	P = Fn12241(m, b, 23246836)
	a = m.M
	if P != 0 {
		c = o
		goto a
	}
	if b == 12295 {
		c = o
		goto a
	}
	if uint32(b-19968) < 20902 {
		c = o
		goto a
	}
	if uint32(b-12321) < 9 {
		c = o
		goto a
	}
e:
	c = 0
a:
	A = c
u:
	if b == 58 {
		goto b
	}
	if A == 0 {
		goto b
	}
	j = b
	k = 0
v:
	switch j - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto w
	default:
	}
	if j == 32 {
		goto f
	}
w:
	Q = Fn12258(m, j, z)
	a = m.M
	if j == 58 {
		goto f
	}
	if Q == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k <= t^2147483647 {
		goto x
	}
	B = 0
y:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R == 10 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = T + 1
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t + C
	U = Fn12335(m, l1, e+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	j = U
	k = k + B
	goto v
j:
	if v != 95 {
		goto d
	}
	if uint32(f) < uint32(l) {
		goto k
	}
	goto d
n:
	Fn12329(m, l1, 110, 8828122)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto b
	}
c:
	return
o:
	Fn12324(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto p
r:
	switch b - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto B
	default:
	}
	if b == 32 {
		goto e
	}
B:
	d = 1
	if uint32(b&-33-65) < 26 {
		c = d
		goto a
	}
	if b == 58 {
		c = d
		goto a
	}
	if b == 95 {
		c = d
		goto a
	}
	if uint32(b-65536) < 917504 {
		c = d
		goto a
	}
	if uint32(b-65008) < 526 {
		c = d
		goto a
	}
	if uint32(b-63744) < 1232 {
		c = d
		goto a
	}
	if uint32(b-12289) < 43007 {
		c = d
		goto a
	}
	if uint32(b-11264) < 1008 {
		c = d
		goto a
	}
	if uint32(b-8304) < 288 {
		c = d
		goto a
	}
	if b&-2 == 8204 {
		c = d
		goto a
	}
	if uint32(b-895) < 7297 {
		c = d
		goto a
	}
	if uint32(b-880) < 14 {
		c = d
		goto a
	}
	if uint32(b-248) < 520 {
		c = d
		goto a
	}
	if uint32(b-192) < 23 {
		c = d
		goto a
	}
	if 31 <= uint32(b-216) {
		goto e
	}
	c = d
	goto a
t:
	n = 1
	if uint32(b-192) < 23 {
		c = n
		goto a
	}
	if uint32(b&-33-65) < 26 {
		c = n
		goto a
	}
	if 247 < b {
		c = n
		goto a
	}
	if uint32(b-216) < 31 {
		c = n
		goto a
	}
	A = base.B2i32(b == 95) | base.B2i32(b == 58)
	goto u
C:
	if p < k {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn12160(m, e, X, Z+(f-N), k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	if 4294967295 < uint64(E) {
		goto b
	}
	Fn12324(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto b
f:
	goto C
x:
	B = t
	goto y
z:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	S = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = S + D
	goto A
D:
	Fn12329(m, l1, 110, 8828122)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aL, g, e, b, aM, aN, aO, d, aP, h, i, j, k, aQ, l int32
	var aR, K, L, N, O, r, P, Q, R, s, S, T, U, V, n, t int32
	var W, u, X, Y, Z, v, aa, ab, w, x, y, ac, ad, z, A, B int32
	var ae, aS, aT, aU, c, af, ag, f, aV, C, ah, o, aW, aX, ai, aY int32
	var aZ, a0, a1, a2, a3, aj, a4, ak, al, D, am, a5, a6, E, a7, a8 int32
	var a9, ba, an, ao, bb, p, ap, bc, bd, be, bf, bg, bh, aq, bi, ar int32
	var as, F, at, bj, bk, G, bl, bm, bn, bo, bp, bq, br, au, av, bs int32
	var aw, bt, ax, ay, az, aA, bu, bv, q, bw, aB, bx, by, bz, bA, bB int32
	var bC, aC, bD, H, aD, aE, aF, bE, I, bF, bG, bH, bI, bJ, bK, aG int32
	var aH, bL, bM, bN, bO, bP, bQ, bR, aI, bS, bT, bU, bV, aJ, aK int32
	_, _, _, _, _, _, _, _, _ = a2, a9, bg, bq, bB, bJ, bN, bQ, bU
	J = 0
	aL = m.G0
	g = aL - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == J {
		goto g
	}
	d = l3
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if h != 0 {
		goto i
	}
j:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag - 2 {
	case 0, 19, 20, 21, 22:
		goto k
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		C = af
		goto e
	case 2, 3, 12:
		f = 36
		goto b
	case 4, 5, 6:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15, 23:
		goto o
	case 24:
		goto p
	default:
	}
	if ag != 2000 {
		C = af
		goto e
	}
p:
	f = 20
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	C = aV
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	Fn12946(m, l0, C, 3069, 2, ah, o, o, 9341207, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aK = o
q:
	m.G0 = g + 16
	return aK
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = Fn12810(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		d = aN
		goto h
	}
a:
	return 0
r:
	if 0 <= l2 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p != 1073741824 {
		goto t
	}
	aw = p
u:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ay <= ax {
		goto v
	}
	az = ay
w:
	aA = Fn12812(m, bt, az-1, aw)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn12810(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bz = Fn12808(m, aB, e, 0, bx, by, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn12811(m, aB, bz, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if 0 < bD {
		goto x
	}
y:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bN = Fn12813(m, bM, q, e, aA)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bQ = Fn12814(m, bP, q, d, aA)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
c:
	aI = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bS == aI {
		goto z
	}
	aJ = aI
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	aK = aJ
	goto q
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = 0
	aQ = m.G0
	l = aQ - 16
	m.G0 = l
	if h == k {
		c = k
		goto d
	}
	if i == 0 {
		c = k
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aR == 0 {
		c = k
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = base.I32_rotl(K, int32(15))
	N = K ^ 15104
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O != 0 {
		goto B
	}
	U = L
	V = N
C:
	n = V * 9
	t = base.I32_rotl(U+n, int32(7)) * 5
	if j == 0 {
		w = t
		x = n
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		w = t
		x = n
		goto f
	}
	u = j + 1
	X = W
	Y = t
	Z = n
D:
	v = (Z + X&255) * 9
	aa = base.I32_rotl(v+Y, int32(7)) * 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ab != 0 {
		u = u + 1
		X = ab
		Y = aa
		Z = v
		goto D
	}
	w = aa
	x = v
f:
	y = 0
	ac = x * 9
	ad = 5
	z = base.I32_rotl(w+ac, int32(7)) * ad
	A = z ^ ac + base.I32_rotl(z, int32(14))
	B = A ^ z + base.I32_rotl(A, int32(26))
	ae = B ^ A + base.I32_rotl(B, ad)
	aS = Fn12225(m, h, i, j, y, ae^B+base.I32_rotl(ae, int32(24)), l+12)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aT == y {
		c = y
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	c = aU
d:
	m.G0 = l + 16
	if c != 0 {
		goto r
	}
	goto j
B:
	r = i + 1
	P = O
	Q = L
	R = N
E:
	s = (R + P&255) * 9
	S = base.I32_rotl(s+Q, int32(7)) * 5
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T != 0 {
		r = r + 1
		P = T
		Q = S
		R = s
		goto E
	}
	U = S
	V = s
	goto C
n:
	f = 32
	goto b
l:
	f = 16
	goto b
o:
	f = 24
	goto b
k:
	f = 12
	goto b
m:
	f = 52
	goto b
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = Fn12813(m, aX, e, 0, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2 = Fn12808(m, aZ, ai, d, a0, a1, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if a4 <= 0 {
		goto c
	}
	ak = 0
	al = aj
	D = ak
	am = ak
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	E = *(*int32)(unsafe.Add(a, uint32(a6+D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	a9 = Fn12808(m, a5, ai, d, a7, a8, E)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = am + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if an < bb {
		al = ao
		D = D + 4
		am = an
		goto F
	}
	goto c
t:
	if p != 1 {
		aw = p - 1
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = Fn12808(m, ap, e, 0, bc, bd, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn12811(m, ap, be, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bi <= 0 {
		goto c
	}
	ar = 0
	as = aq
	F = ar
	at = ar
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	G = *(*int32)(unsafe.Add(a, uint32(bk+F)))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+52))
	bn = Fn12808(m, bj, e, 0, bl, bm, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bq = Fn12811(m, bp, bn, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = at + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if au < bs {
		as = av
		F = F + 4
		at = au
		goto G
	}
	goto c
v:
	az = ax
	goto w
x:
	H = 0
	aD = aC
	aE = J
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = *(*int32)(unsafe.Add(a, uint32(bE+H)))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(I)+52))
	bH = Fn12808(m, aF, e, 0, bF, bG, I)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn12811(m, aF, bH, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aG = aE + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aG < bL {
		H = H + 4
		aD = aH
		aE = aG
		goto H
	}
	goto y
z:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bU = Fn12811(m, bT, e, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aJ = 1
	goto A
}
func Fn13579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, G, c, q, H, I, J, r, s, f, h, t, K, L, i, N int32
	var u, v, b, O, P, Q, j, R, S, T, U, V, w, W, X, Y int32
	var x, Z, aa, ab, k, ac, ad, ae, af, ag, l, ah, y, ai, aj, ak int32
	var al, z, n, am, an, A, ao, ap, B, aq, ar, C, as, at, D, au int32
	var av, aw, E, ax, ay, az, o, aA, aB, aC, aD, F, aE, aF, aG, aH int32
	var aI, aJ, d, e, aK, aL, aM, aN, p int32
	_ = aM
	g = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if l1 != 0 {
		goto e
	}
	if l0 == 0 {
		p = g
		goto c
	}
	Fn14946(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = l0
f:
	s = l0 + 124
	f = r
	h = g
	t = l0 + 128
g:
	if l2 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn14229(m, 23329300)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	S = Fn14237(m, b, 108, 3, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+672))
	x = Fn17031(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if x == 0 {
		goto k
	}
	ad = Fn16153(m, b, c+12, u, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto m
	}
	ak = Fn13571(m, l1, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = ak
n:
	n = 0
	am = Fn14951(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		d = n
		e = b
		goto b
	}
	if z == 0 {
		d = n
		e = b
		goto b
	}
	if h == 0 {
		goto o
	}
	B = 0
	aq = Fn13470(m, l1, 88, B, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = aq
p:
	if C == 0 {
		d = n
		e = b
		goto b
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+672))
	D = Fn17031(m, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	if D == 0 {
		goto r
	}
	ay = Fn16151(m, b, c+8, u, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		goto s
	}
	if h == 0 {
		goto t
	}
	aC = Fn13470(m, l1, 89, 0, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	F = aC
u:
	if F != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn17028(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = 0
	e = b
b:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn17028(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn14230(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = d
c:
	m.G0 = c + 16
	return p
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn14946(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l0 != 0 {
		r = q
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		p = g
		goto c
	}
	s = l1 + 4084
	f = q
	h = 1
	t = l1 + 4088
	goto g
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987616, 492, 8830364)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 786690, i, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = i
	e = 0
	goto b
i:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8987616, 498, 8830364)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 20, 524295, j, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = j
	e = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8987616, 503, 8830364)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 20, 524290, w, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = 0
	e = b
	goto b
k:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8987616, 509, 8830364)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 20, 524301, k, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = k
	e = b
	goto b
l:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8987616, 515, 8830364)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 20, 524297, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = l
	e = b
	goto b
m:
	ai = Fn13575(m, l0, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = ai
	goto n
o:
	A = 0
	ao = Fn13498(m, l0, 88, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = ao
	goto p
d:
	d = 1
	e = b
	goto b
s:
	Fn17028(m, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn14952(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 75497580 {
		goto v
	}
	Fn14946(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
r:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8987616, 549, 8830364)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 20, 524301, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
t:
	aA = Fn13498(m, l0, 89, 0, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = aA
	goto u
v:
	d = 0
	e = b
	goto b
}
func Fn13954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, e, r, s, D, i, E, F, j, G, H, I, t, f, J, g int32
	var u, K, L, v, N, k, O, l, h, P, Q, R, w, x, b, S int32
	var T, n, U, V, W, o, X, d, Y, Z, aa, p, ab, y, ac, ad int32
	var q, ae, af, z, A, ag, ah, ai, aj, B, ak, al, am, an, c int32
	_ = am
	C = m.G0
	e = C - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3303, 8411460)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 50, 329, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = j
b:
	m.G0 = e + 16
	return c
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15841(m, H, 8975438, 3308)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if t == 0 {
		goto g
	}
	g = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(u)+116))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if L&8 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 772 {
		goto c
	}
	if v != 65536 {
		goto i
	}
c:
	if g != 0 {
		goto j
	}
k:
	Fn16460(m, g, 9022)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = Fn16444(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = k
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		c = 1
		goto b
	}
	if 3 <= uint32(l) {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3326, 8411460)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 50, 159, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = n
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r - i
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + i
	if D == i {
		goto f
	}
	goto e
a:
	return 0
g:
	f = Fn16444(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = f
	g = f
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9357
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9357
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 9357
	goto m
r:
	if b == 0 {
		goto s
	}
	d = Fn15838(m, b, 8975438, 3335)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) < uint32(b) {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y - b
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	A = Fn16098(m, e+12, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15841(m, d, 8975438, 3347)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	am = Fn16452(m, al, A, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 1
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = 3
	x = l - w
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + w
	b = P | (Q<<8 | R<<16)
	if x == b {
		goto r
	}
	goto o
s:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3331, 8411460)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 50, 240, o, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = o
	goto b
t:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3336, 8411460)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 524303, p, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = p
	goto b
u:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3341, 8411460)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 0
	Fn13931(m, l0, 50, 159, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15841(m, d, 8975438, 3342)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = q
	goto b
v:
	base.MemoryCopy(m, d, z, b)
	goto w
x:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3350, 8411460)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 113, 1113, B, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn14127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, u, k, b, l, v, w, x, y, z, A, d, B, C int32
	var n, D, E, F, G, H, I, J, o, K, L, N, O, P, p, e int32
	var Q, R, f, S, T, q, U, r, g, s, V, h, W, X, Y, Z int32
	var t, aa, ab, ac, ad, ae, af int32
	_, _ = G, ab
	i = 0
	if l0 == i {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto g
	}
h:
	if c != 0 {
		goto i
	}
j:
	b = 0
k:
	switch j {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto d
	}
b:
	return
p:
	Fn15797(m, 9212184, 8984839, 90)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto b
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		b = k
		goto k
	}
	goto j
m:
	L = Fn14165(m, l0, -1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
s:
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&2 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = p + R
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15841(m, S, 8980729, 157)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < q {
		goto t
	}
u:
	if b != 0 {
		goto v
	}
e:
	if l2 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, ad, 8984839, 119)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto b
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
n:
	if b != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(z+A)))
	if d < 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B <= d {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = C + d*20
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn14128(m, D+E, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	if b != 0 {
		goto y
	}
z:
	if l2 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, I, 8984839, 75)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	Fn14129(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	Fn14128(m, l0, l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
w:
	x = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 2 {
		goto b
	}
	goto x
y:
	G = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto z
q:
	if l2 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
r:
	O = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 2 {
		goto b
	}
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 20
	g = U + q*r - r
	s = i
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn14167(m, V, g, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		goto B
	}
C:
	t = s + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < aa {
		g = g - 20
		s = t
		goto A
	}
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn14128(m, X+Y, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto C
v:
	ab = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, i, h, e, b, o, j, d, f, p, q, r, g, s, t int32
	var u, v, k, w, l, x, y, z, A, B int32
	n = m.G0
	c = n - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = i & 4096
	if h != 0 {
		goto c
	}
	e = l0
d:
	if i&6 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14127(m, e, z, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	e = c + 12
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	j = o
h:
	if 0 < j {
		goto i
	}
j:
	Fn16448(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto f
g:
	j = -1
	goto h
i:
	d = 0
k:
	f = 0
	if b == f {
		g = f
		goto b
	}
	if d < 0 {
		g = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= d {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+d<<2)))
	g = r
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14127(m, c+8, t, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = d + 1
	if b == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	l = w
m:
	if k < l {
		d = k
		goto k
	}
	goto j
a:
	return
l:
	l = -1
	goto m
}
func Fn14286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, c, e, E, F, G, H, I, l, i, J, K, L, N, O int32
	var P, n, Q, R, S, T, o, p, q, r, s, t, f, g, u, v int32
	var w, h, x, y, U, V, W, X, j, Y, z, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, ah, ai, aj, ak, al, am, B, an, ao, ap, aq, C int32
	var ar, as, at, k, au, b int32
	_, _, _ = O, S, V
	D = m.G0
	d = D - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = 1
	switch l1 - e {
	case 0:
		goto d
	case 1:
		goto i
	case 2:
		goto e
	case 3, 4, 5, 6, 9:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 10:
		goto m
	case 11:
		b = e
		goto b
	default:
	}
	switch l1 - 106 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 22:
		goto d
	case 27:
		goto e
	}
j:
	b = 0
b:
	m.G0 = d + 16
	return b
q:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8985122, 315, 8702798)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 32, 101, k, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = k
	goto b
m:
	aj = Fn27888(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != -1 {
		b = e
		goto b
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8985122, 371, 8702798)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	an = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn14961(m, 2, an, 9254531, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8985122, 373, 8702798)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 32, 524290, C, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = B
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	b = e
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = ai
	goto b
o:
	if l3 == 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = e
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 & 1
	p = d + 12
	if l2&2 != 0 {
		goto t
	}
	q = 9004428
u:
	if l2&8 != 0 {
		f = q
		goto f
	}
	r = 6
	s = l2 & r
	if s == r {
		f = 9225977
		goto f
	}
	if s == 0 {
		goto q
	}
	if l2&4 != 0 {
		goto v
	}
	t = 8622652
w:
	f = t
f:
	g = 0
x:
	u = p + g
	v = f + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(w)
	h = g + 1
	if 3 != h {
		g = h
		goto x
	}
	x = p + h
	y = f + h
z:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(U)
	V = Fn27955(m, y)
	a = m.M
	if l3 == 0 {
		goto A
	}
	z = Fn15851(m, l3, d+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah & -1
	b = e
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	O = Fn27885(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 & n
	b = e
	goto b
e:
	J = Fn27909(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if G < 0 {
		goto C
	}
	I = Fn27882(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		i = l
		goto g
	}
	Fn27883(m, c)
	a = m.M
	i = l
g:
	b = base.B2i32(int32(uint32(i)>>4)&1 != 0)
	goto b
d:
	E = Fn27908(m, c, l2, 0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = E
		goto b
	}
a:
	return 0
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = H
	goto g
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R == 0 {
		goto h
	}
	if c == 0 {
		goto h
	}
	S = Fn27885(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto s
t:
	q = 9225990
	goto u
v:
	t = 8425703
	goto w
y:
	x = u
	y = v
	goto z
A:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8985122, 329, 8702798)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 786690, j, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = j
	goto b
B:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8985122, 335, 8702798)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	ac = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn14961(m, 2, ac, 9234036, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8985122, 338, 8702798)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 32, 524290, A, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14319(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, aA, aB, t, aC, aD, b, aE, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, aF, d, aG, e, aH, f, aI, g, aJ int32
	var h, aK, i, aL, j, aM, k, aN, l, aO, n, aP, o, aQ, p, aR int32
	var q, aS, r, aT, s, aU, O, P, aV, aW, aX, aY, Q, R, aZ, J int32
	var K, S, c, T, a0, a1, L, a2, a3, U, a4 int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aA != 0 {
		L = N
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		L = N
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == aC {
		goto d
	}
	if t == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = t & 15
	if R != 0 {
		K = Q
		S = R
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+324))
	J = aZ
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = J
	S = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 1
	if K == 0 {
		goto c
	}
	c = K + S*20
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0 & -5
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1 + 1
	L = c
b:
	return L
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8973349, 231, 8486080)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 3, 109, U, U)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn15838(m, 328, 8973349, 324)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	if aD&8 == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF | 8
	d = b + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG | 8
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	am = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH | 8
	f = b + 60
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	an = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI | 8
	g = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aJ | 8
	h = b + 100
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(h))) = ap
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK | 8
	i = b + 120
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(i))) = aq
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aL | 8
	j = b + 140
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(j))) = ar
	aM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aM | 8
	k = b + 160
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aN | 8
	l = b + 180
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l))) = at
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aO | 8
	n = b + 200
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(n))) = au
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP | 8
	o = b + 220
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(o))) = av
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aQ | 8
	p = b + 240
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(p))) = aw
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aR | 8
	q = b + 260
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(q))) = ax
	aS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aS | 8
	r = b + 280
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(r))) = ay
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT | 8
	s = b + 300
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(s))) = az
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aU | 8
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == O {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P)+324)) = b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + 1
	c = b
	goto h
a:
	return 0
i:
	u = b + 20
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(u))) = W
	v = b + 40
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(v))) = X
	w = b + 60
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(w))) = Y
	x = b + 80
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(x))) = Z
	y = b + 100
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(y))) = aa
	z = b + 120
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(z))) = ab
	A = b + 140
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(A))) = ac
	B = b + 160
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(B))) = ad
	C = b + 180
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(C))) = ae
	D = b + 200
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	af = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(D))) = af
	E = b + 220
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(E))) = ag
	F = b + 240
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(F))) = ah
	G = b + 260
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(G))) = ai
	H = b + 280
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(H))) = aj
	I = b + 300
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(I))) = ak
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto l
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aY
	goto g
}
func Fn14409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, c, d, ai, E, aj, ak, al, am, k, an, F, ao, G, ap int32
	var H, aq, I, ar, J, as, K, L, at, au, av, l, n, o, p, g int32
	var q, aw, ax, ay, N, az, aA, aB, O, aC, r, s, t, P, aD, aE int32
	var aF, aG, Q, aH, aI, aJ, aK, aL, R, aM, S, e, T, U, aN, aO int32
	var aP, V, W, h, X, u, aQ, v, aR, Y, aS, aT, Z, aU, aV, aa int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, w, x, i, ab, y, a5, z int32
	var a6, ac, a7, a8, j, a9, ad, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var ae, af, ag, bm, A, f, B, bj, C, bn, bk, bo, bl, bp, ah, bq int32
	D = 0
	if l3 <= D {
		goto c
	}
	if 4 <= uint32(l3) {
		goto d
	}
	n = l0
	o = l1
	p = l2
	g = l3
	q = D
e:
	if g&1 != 0 {
		goto f
	}
	az = n
	aA = o
	aB = p
	O = q
	aC = g
g:
	if g == 1 {
		S = O
		goto b
	}
	r = az
	s = aA
	t = aB
	P = O
	aD = aC
h:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = aE - P
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF - aG
	Q = 4
	aH = *(*int32)(unsafe.Add(a, uint32(s+Q)))
	aI = base.B2i32(uint32(aF) < uint32(aG)) + base.B2i32(uint32(aE) < uint32(P))
	aJ = aH - aI
	aK = *(*int32)(unsafe.Add(a, uint32(t+Q)))
	*(*int32)(unsafe.Add(a, uint32(r+Q))) = aJ - aK
	aL = base.B2i32(uint32(aJ) < uint32(aK)) + base.B2i32(uint32(aH) < uint32(aI))
	R = 8
	aM = aD - 2
	if aM != 0 {
		r = r + R
		s = s + R
		t = t + R
		P = aL
		aD = aM
		goto h
	}
	S = aL
b:
	e = S
i:
	if l4 == 0 {
		goto a
	}
	T = l3 << 2
	U = l0 + T
	if l4 < 0 {
		goto j
	}
	a1 = l1 + T
	if e != 0 {
		goto k
	}
	ae = l4
	af = a1
	ag = U
l:
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	if ae == 1 {
		goto a
	}
	A = 0
	f = ae
m:
	B = A + ag
	bj = 4
	C = A + af
	bn = *(*int32)(unsafe.Add(a, uint32(C+bj)))
	*(*int32)(unsafe.Add(a, uint32(B+bj))) = bn
	if f == 2 {
		goto a
	}
	bk = 8
	bo = *(*int32)(unsafe.Add(a, uint32(C+bk)))
	*(*int32)(unsafe.Add(a, uint32(B+bk))) = bo
	if uint32(f) < 4 {
		goto a
	}
	bl = 12
	bp = *(*int32)(unsafe.Add(a, uint32(C+bl)))
	*(*int32)(unsafe.Add(a, uint32(B+bl))) = bp
	if f == 4 {
		goto a
	}
	ah = 16
	bq = *(*int32)(unsafe.Add(a, uint32(C+ah)))
	*(*int32)(unsafe.Add(a, uint32(B+ah))) = bq
	if 5 < uint32(f) {
		A = A + ah
		f = f - 4
		goto m
	}
a:
	return
c:
	e = 0
	goto i
d:
	b = l0
	c = l1
	d = l2
	ai = l3
	E = D
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = aj - E
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak - al
	if uint32(aj) < uint32(E) {
		goto o
	}
	am = 0
p:
	k = 4
	an = *(*int32)(unsafe.Add(a, uint32(c+k)))
	F = am - base.B2i32(uint32(ak) < uint32(al)) + an
	ao = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = F - ao
	G = 8
	ap = *(*int32)(unsafe.Add(a, uint32(c+G)))
	H = ap - base.B2i32(uint32(F) < uint32(ao)) - base.B2i32(uint32(an) < uint32(F))
	aq = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*int32)(unsafe.Add(a, uint32(b+G))) = H - aq
	I = 12
	ar = *(*int32)(unsafe.Add(a, uint32(c+I)))
	J = ar - base.B2i32(uint32(H) < uint32(aq)) - base.B2i32(uint32(ap) < uint32(H))
	as = *(*int32)(unsafe.Add(a, uint32(d+I)))
	*(*int32)(unsafe.Add(a, uint32(b+I))) = J - as
	K = base.B2i32(uint32(J) < uint32(as)) + base.B2i32(uint32(ar) < uint32(J))
	L = 16
	at = b + L
	au = d + L
	av = c + L
	l = ai - k
	if uint32(k) <= uint32(l) {
		b = at
		c = av
		d = au
		ai = l
		E = K
		goto n
	}
	if l == 0 {
		S = K
		goto b
	}
	n = at
	o = av
	p = au
	g = l
	q = K
	goto e
o:
	am = -1
	goto p
f:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = aw - q
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax - ay
	N = 4
	az = n + N
	aA = o + N
	aB = p + N
	O = base.B2i32(uint32(ax) < uint32(ay)) + base.B2i32(uint32(aw) < uint32(q))
	aC = g - 1
	goto g
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l2+T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - (e + aN)
	if aN != 0 {
		goto q
	}
	aO = e
r:
	if l4 == -1 {
		goto a
	}
	aP = l3 << 2
	V = l0
	W = l2
	h = l4
	X = aO
s:
	u = V + aP
	aQ = 4
	v = W + aP
	aR = *(*int32)(unsafe.Add(a, uint32(v+aQ)))
	*(*int32)(unsafe.Add(a, uint32(u+aQ))) = 0 - (X + aR)
	if aR != 0 {
		goto t
	}
	Y = X
u:
	if h == -2 {
		goto a
	}
	aS = 8
	aT = *(*int32)(unsafe.Add(a, uint32(v+aS)))
	*(*int32)(unsafe.Add(a, uint32(u+aS))) = 0 - (Y + aT)
	if aT != 0 {
		goto v
	}
	Z = Y
w:
	if 4294967292 < uint32(h) {
		goto a
	}
	aU = 12
	aV = *(*int32)(unsafe.Add(a, uint32(v+aU)))
	*(*int32)(unsafe.Add(a, uint32(u+aU))) = 0 - (Z + aV)
	if aV != 0 {
		goto x
	}
	aa = Z
y:
	if h == -4 {
		goto a
	}
	aW = 16
	aX = *(*int32)(unsafe.Add(a, uint32(v+aW)))
	*(*int32)(unsafe.Add(a, uint32(u+aW))) = 0 - (aa + aX)
	if aX != 0 {
		goto z
	}
	aY = aa
A:
	aZ = 16
	a0 = h + 4
	if a0 != -1 {
		V = V + aZ
		W = W + aZ
		h = a0
		X = aY
		goto s
	}
	goto a
q:
	aO = 1
	goto r
t:
	Y = 1
	goto u
v:
	Z = 1
	goto w
x:
	aa = 1
	goto y
z:
	aY = 1
	goto A
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 - e
	if a2 != 0 {
		goto B
	}
	a3 = e
C:
	if l4 < 2 {
		goto a
	}
	a4 = l3 << 2
	w = l0
	x = l1
	i = l4 + 4
	ab = a3
D:
	y = w + a4
	a5 = 4
	z = x + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(z+a5)))
	*(*int32)(unsafe.Add(a, uint32(y+a5))) = a6 - ab
	if a6 != 0 {
		goto E
	}
	ac = ab
F:
	if i == 6 {
		goto a
	}
	a7 = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(z+a7)))
	*(*int32)(unsafe.Add(a, uint32(y+a7))) = a8 - ac
	if a8 != 0 {
		goto G
	}
	j = ac
H:
	a9 = 4
	ad = i - a9
	if uint32(ad) < uint32(a9) {
		goto a
	}
	ba = 12
	bb = *(*int32)(unsafe.Add(a, uint32(z+ba)))
	*(*int32)(unsafe.Add(a, uint32(y+ba))) = bb - j
	if bb != 0 {
		goto I
	}
	bc = j
J:
	if i == 8 {
		goto K
	}
	if bc != 0 {
		goto L
	}
	bh = l3 << 2
	bi = 16
	ae = i - 8
	af = x + bh + bi
	ag = w + bh + bi
	goto l
B:
	a3 = 0
	goto C
E:
	ac = 0
	goto F
G:
	j = 0
	goto H
I:
	bc = 0
	goto J
K:
	return
L:
	bd = 16
	be = *(*int32)(unsafe.Add(a, uint32(z+bd)))
	*(*int32)(unsafe.Add(a, uint32(y+bd))) = be - j
	if be != 0 {
		goto M
	}
	bf = j
N:
	bg = 16
	if ad < 6 {
		goto a
	}
	w = w + bg
	x = x + bg
	i = ad
	ab = bf
	goto D
M:
	bf = 0
	goto N
}
func Fn14425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a5, d, a6, a7, a8, s, a9, f, g, ba, F, bb, bc, bd, be, bf int32
	var G, an, ao, ap, H, bg, aq, ar, bh, I, bi, J, K, as, bj, bk int32
	var bl, bm, t, bn, L, at, h, bo, e, i, bp, N, bq, br, bs, bt int32
	var bu, bv, bw, bx, O, u, P, v, by, bz, bA, bB, w, Q, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, j, k, l, bK, x, au, av, aw, bL, bM int32
	var bN, R, ax, ay, az, aA, y, bO, S, aB, bP, bQ, z, T, U, V int32
	var W, aC, aD, bR, bS, X, bT, aE, aF, bU, b, c, aG, bV, bW, bX int32
	var bY, bZ, b0, aH, aI, b1, b2, A, aJ, aK, b3, b4, aL, aM, b5, b6 int32
	var b7, b8, b9, ca, n, o, cb, cc, cd, ce, cf, cg, p, q, r, ch int32
	var B, aN, aO, aP, ci, cj, ck, Y, aQ, aR, aS, aT, C, cl, Z, aU int32
	var cm, cn, D, aa, ab, ac, ad, aV, aW, co int32
	var cp, ae, cq, dD, cr, dE, af, cs, dF, ct, dG, cu, aX, cv, E, cw int64
	var dH, cx, aY, cy, dI, cz, dJ, ag, cA, dK, cB, dL, cC, cD, aZ, cE int64
	var ah, cF, dM, dN, cG, dO, dP, ai, cH, dQ, dR, cI, dS, dT, cJ, a0 int64
	var a1, a2, dU, dV, cK, a3, cL, dW, dX, cM, dY, cN, dZ, cO, cP, a4 int64
	var cQ, cR, d0, d1, cS, d2, d3, aj, cT, d4, d5, cU, d6, d7, cV, cW int64
	var cX, cY, d8, d9, cZ, c0, c1, ea, eb, c2, ec, ed, ak, c3, ee, ef int64
	var c4, eg, eh, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, ei, ej, dp, ek, el, al, dq, em, en int64
	var dr, eo, ep, ds, dt, du, dv, eq, er, dw, dx, dy, es, et, dz, eu int64
	var ev, am, dA, ew, ex, dB, ey, ez, dC int64
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	*(*int32)(unsafe.Add(a, uint32(l0+l2<<3-4))) = a5
	d = l2 << 1
	if l2 < 2 {
		goto d
	}
	a6 = 4
	a7 = l0 + a6
	a8 = l1 + a6
	s = l2 - 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = 0
	if s <= 0 {
		goto g
	}
	if 4 <= uint32(s) {
		goto h
	}
	an = a7
	ao = a8
	ap = s
	cv = cp
i:
	E = base.I64_extend_i32_u(a9)
	H = 0
	cw = cv
	bg = ap
j:
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(ao+H))))
	cx = dH*E + cw
	*(*uint32)(unsafe.Add(a, uint32(an+H))) = uint32(cx)
	aq = H + 4
	aY = int64(uint64(cx) >> 32)
	ar = bg - 1
	if ar != 0 {
		H = aq
		cw = aY
		bg = ar
		goto j
	}
	if uint32(ap) < 4 {
		aZ = aY
		goto e
	}
	bh = 0
	I = bh
	bi = bh
	cy = aY
k:
	J = I + (an + aq)
	K = I + (ao + aq)
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	cz = dI*E + cy
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(cz)
	as = 4
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(K+as))))
	ag = 32
	cA = dJ*E + int64(uint64(cz)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+as))) = uint32(cA)
	bj = 8
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(K+bj))))
	cB = dK*E + int64(uint64(cA)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+bj))) = uint32(cB)
	bk = 12
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(K+bk))))
	cC = dL*E + int64(uint64(cB)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+bk))) = uint32(cC)
	cD = int64(uint64(cC) >> (uint(ag) % 64))
	bl = bi + as
	if ar != bl {
		I = I + 16
		bi = bl
		cy = cD
		goto k
	}
	aZ = cD
e:
	bm = base.I32_wrap_i64(aZ)
l:
	*(*int32)(unsafe.Add(a, uint32(l0+l2<<2))) = bm
	if l2 == 2 {
		goto d
	}
	t = l1 + 8
	bn = s
	L = l0 + 12
	at = l2<<2 + l0 + 4
m:
	h = bn - 1
	bo = *(*int32)(unsafe.Add(a, uint32(t-4)))
	cE = 0
	if h <= 0 {
		goto n
	}
	if 4 <= uint32(h) {
		goto o
	}
	u = L
	P = t
	v = h
	a1 = cE
p:
	a2 = base.I64_extend_i32_u(bo)
	if v&1 != 0 {
		goto q
	}
	bz = u
	bA = P
	a3 = a1
	bB = v
r:
	if v == 1 {
		a4 = a3
		goto f
	}
	w = bz
	Q = bA
	cL = a3
	bC = bB
s:
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	cM = cL + dW + dX*a2
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(cM)
	bD = 4
	bE = w + bD
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(bE))))
	cN = 32
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(Q+bD))))
	cO = dY + int64(uint64(cM)>>(uint(cN)%64)) + dZ*a2
	*(*uint32)(unsafe.Add(a, uint32(bE))) = uint32(cO)
	cP = int64(uint64(cO) >> (uint(cN) % 64))
	bF = 8
	bG = bC - 2
	if bG != 0 {
		w = w + bF
		Q = Q + bF
		cL = cP
		bC = bG
		goto s
	}
	a4 = cP
f:
	bH = base.I32_wrap_i64(a4)
t:
	*(*int32)(unsafe.Add(a, uint32(at))) = bH
	bI = 4
	if 1 < uint32(h) {
		t = t + bI
		bn = h
		L = L + 8
		at = at + bI
		goto m
	}
d:
	cQ = 0
	bJ = 0
	if d <= bJ {
		goto a
	}
	if 4 <= uint32(d) {
		goto u
	}
	ax = l0
	ay = l0
	az = l0
	aA = d
	cX = cQ
v:
	cY = cX
	y = bJ
	bO = aA
w:
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(az+y))))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(ay+y))))
	cZ = d8 + (cY + d9)
	*(*uint32)(unsafe.Add(a, uint32(ax+y))) = uint32(cZ)
	c0 = int64(uint64(cZ) >> 32)
	S = y + 4
	aB = bO - 1
	if aB != 0 {
		cY = c0
		y = S
		bO = aB
		goto w
	}
	if uint32(aA) < 4 {
		goto a
	}
	bP = 0
	bQ = bP
	c1 = c0
	z = bP
x:
	T = z + (ax + S)
	U = z + (az + S)
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	V = z + (ay + S)
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	c2 = ea + (c1 + eb)
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(c2)
	W = 4
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(U+W))))
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(V+W))))
	ak = 32
	c3 = ec + (ed + int64(uint64(c2)>>(uint(ak)%64)))
	*(*uint32)(unsafe.Add(a, uint32(T+W))) = uint32(c3)
	aC = 8
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(U+aC))))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(V+aC))))
	c4 = ee + (ef + int64(uint64(c3)>>(uint(ak)%64)))
	*(*uint32)(unsafe.Add(a, uint32(T+aC))) = uint32(c4)
	aD = 12
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(U+aD))))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(V+aD))))
	c5 = eg + (eh + int64(uint64(c4)>>(uint(ak)%64)))
	*(*uint32)(unsafe.Add(a, uint32(T+aD))) = uint32(c5)
	bR = bQ + W
	if aB != bR {
		bQ = bR
		c1 = int64(uint64(c5) >> (uint(ak) % 64))
		z = z + 16
		goto x
	}
a:
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto y
	}
	A = l2
	aJ = l3
	aK = l1
z:
	b3 = A & 3
	if b3 == 0 {
		goto A
	}
	b4 = b3
	aL = aJ
	aM = aK
B:
	di = int64(*(*uint32)(unsafe.Add(a, uint32(aM))))
	*(*int64)(unsafe.Add(a, uint32(aL))) = di * di
	b5 = aL + 8
	b6 = aM + 4
	b7 = b4 - 1
	if b7 != 0 {
		b4 = b7
		aL = b5
		aM = b6
		goto B
	}
	b8 = b5
	b9 = b6
	ca = A & -4
C:
	if uint32(A) < 4 {
		goto b
	}
	n = b8
	o = b9
	cb = ca
D:
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(n))) = dj * dj
	cc = 8
	cd = 4
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(o+cd))))
	*(*int64)(unsafe.Add(a, uint32(n+cc))) = dk * dk
	ce = 16
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(o+cc))))
	*(*int64)(unsafe.Add(a, uint32(n+ce))) = dl * dl
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(o+12))))
	*(*int64)(unsafe.Add(a, uint32(n+24))) = dm * dm
	cf = cb - cd
	if cf != 0 {
		n = n + 32
		o = o + ce
		cb = cf
		goto D
	}
b:
	dn = 0
	cg = 0
	if d <= cg {
		goto c
	}
	if 4 <= uint32(d) {
		goto E
	}
	aQ = l0
	aR = l0
	aS = l3
	aT = d
	du = dn
F:
	dv = du
	C = cg
	cl = aT
G:
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(aS+C))))
	er = int64(*(*uint32)(unsafe.Add(a, uint32(aR+C))))
	dw = eq + (dv + er)
	*(*uint32)(unsafe.Add(a, uint32(aQ+C))) = uint32(dw)
	dx = int64(uint64(dw) >> 32)
	Z = C + 4
	aU = cl - 1
	if aU != 0 {
		dv = dx
		C = Z
		cl = aU
		goto G
	}
	if uint32(aT) < 4 {
		goto c
	}
	cm = 0
	cn = cm
	dy = dx
	D = cm
H:
	aa = D + (aQ + Z)
	ab = D + (aS + Z)
	es = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	ac = D + (aR + Z)
	et = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	dz = es + (dy + et)
	*(*uint32)(unsafe.Add(a, uint32(aa))) = uint32(dz)
	ad = 4
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(ab+ad))))
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(ac+ad))))
	am = 32
	dA = eu + (ev + int64(uint64(dz)>>(uint(am)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aa+ad))) = uint32(dA)
	aV = 8
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(ab+aV))))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(ac+aV))))
	dB = ew + (ex + int64(uint64(dA)>>(uint(am)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aa+aV))) = uint32(dB)
	aW = 12
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(ab+aW))))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(ac+aW))))
	dC = ey + (ez + int64(uint64(dB)>>(uint(am)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aa+aW))) = uint32(dC)
	co = cn + ad
	if aU != co {
		cn = co
		dy = int64(uint64(dC) >> (uint(am) % 64))
		D = D + 16
		goto H
	}
c:
	return
g:
	bm = 0
	goto l
h:
	ae = base.I64_extend_i32_u(a9)
	f = a7
	g = a8
	ba = s
	cq = cp
I:
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	cr = dD*ae + cq
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(cr)
	F = 4
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(g+F))))
	af = 32
	cs = dE*ae + int64(uint64(cr)>>(uint(af)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+F))) = uint32(cs)
	bb = 8
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(g+bb))))
	ct = dF*ae + int64(uint64(cs)>>(uint(af)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+bb))) = uint32(ct)
	bc = 12
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(g+bc))))
	cu = dG*ae + int64(uint64(ct)>>(uint(af)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+bc))) = uint32(cu)
	aX = int64(uint64(cu) >> (uint(af) % 64))
	bd = 16
	be = f + bd
	bf = g + bd
	G = ba - F
	if uint32(F) <= uint32(G) {
		f = be
		g = bf
		ba = G
		cq = aX
		goto I
	}
	if G == 0 {
		aZ = aX
		goto e
	}
	an = be
	ao = bf
	ap = G
	cv = aX
	goto i
n:
	bH = 0
	goto t
o:
	ah = base.I64_extend_i32_u(bo)
	e = L
	i = t
	bp = h
	cF = cE
J:
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	cG = cF + dM + dN*ah
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(cG)
	N = 4
	bq = e + N
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(bq))))
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(i+N))))
	ai = 32
	cH = dO + dP*ah + int64(uint64(cG)>>(uint(ai)%64))
	*(*uint32)(unsafe.Add(a, uint32(bq))) = uint32(cH)
	br = 8
	bs = e + br
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(i+br))))
	cI = dQ + dR*ah + int64(uint64(cH)>>(uint(ai)%64))
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(cI)
	bt = 12
	bu = e + bt
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(i+bt))))
	cJ = dS + dT*ah + int64(uint64(cI)>>(uint(ai)%64))
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(cJ)
	a0 = int64(uint64(cJ) >> (uint(ai) % 64))
	bv = 16
	bw = e + bv
	bx = i + bv
	O = bp - N
	if uint32(N) <= uint32(O) {
		e = bw
		i = bx
		bp = O
		cF = a0
		goto J
	}
	if O == 0 {
		a4 = a0
		goto f
	}
	u = bw
	P = bx
	v = O
	a1 = a0
	goto p
q:
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	cK = a1 + dU + dV*a2
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(cK)
	by = 4
	bz = u + by
	bA = P + by
	a3 = int64(uint64(cK) >> 32)
	bB = v - 1
	goto r
u:
	j = l0
	k = l0
	l = l0
	bK = d
	cR = cQ
K:
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	cS = d0 + (cR + d1)
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(cS)
	x = 4
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(l+x))))
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(k+x))))
	aj = 32
	cT = d2 + d3 + int64(uint64(cS)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+x))) = uint32(cT)
	au = 8
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(l+au))))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(k+au))))
	cU = d4 + d5 + int64(uint64(cT)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+au))) = uint32(cU)
	av = 12
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(l+av))))
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(k+av))))
	cV = d6 + d7 + int64(uint64(cU)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+av))) = uint32(cV)
	cW = int64(uint64(cV) >> (uint(aj) % 64))
	aw = 16
	bL = j + aw
	bM = l + aw
	bN = k + aw
	R = bK - x
	if uint32(x) <= uint32(R) {
		j = bL
		k = bN
		l = bM
		bK = R
		cR = cW
		goto K
	}
	if R == 0 {
		goto a
	}
	ax = bL
	ay = bN
	az = bM
	aA = R
	cX = cW
	goto v
y:
	bS = 4
	X = l2 - bS
	if X&bS == 0 {
		goto L
	}
	bT = l2
	aE = l3
	aF = l1
M:
	if 4 <= uint32(X) {
		goto N
	}
	aI = X
	b1 = aE
	b2 = aF
O:
	if aI == 0 {
		goto b
	}
	A = aI
	aJ = b1
	aK = b2
	goto z
L:
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c6 * c6
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c7 * c7
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = c8 * c8
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = c9 * c9
	bT = X
	aE = l3 + 32
	aF = l1 + 16
	goto M
N:
	bU = bT
	b = aE
	c = aF
P:
	da = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b))) = da * da
	aG = 8
	bV = 4
	db = int64(*(*uint32)(unsafe.Add(a, uint32(c+bV))))
	*(*int64)(unsafe.Add(a, uint32(b+aG))) = db * db
	bW = 16
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(c+aG))))
	*(*int64)(unsafe.Add(a, uint32(b+bW))) = dc * dc
	bX = 24
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(c+12))))
	*(*int64)(unsafe.Add(a, uint32(b+bX))) = dd * dd
	bY = 32
	de = int64(*(*uint32)(unsafe.Add(a, uint32(c+bW))))
	*(*int64)(unsafe.Add(a, uint32(b+bY))) = de * de
	df = int64(*(*uint32)(unsafe.Add(a, uint32(c+20))))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = df * df
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(c+bX))))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = dg * dg
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(c+28))))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = dh * dh
	bZ = b - -64
	b0 = c + bY
	aH = bU - aG
	if uint32(bV) <= uint32(aH) {
		bU = aH
		b = bZ
		c = b0
		goto P
	}
	aI = aH
	b1 = bZ
	b2 = b0
	goto O
A:
	b8 = aJ
	b9 = aK
	ca = A
	goto C
E:
	p = l0
	q = l0
	r = l3
	ch = d
	do = dn
Q:
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	dp = ei + (do + ej)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(dp)
	B = 4
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(r+B))))
	el = int64(*(*uint32)(unsafe.Add(a, uint32(q+B))))
	al = 32
	dq = ek + el + int64(uint64(dp)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+B))) = uint32(dq)
	aN = 8
	em = int64(*(*uint32)(unsafe.Add(a, uint32(r+aN))))
	en = int64(*(*uint32)(unsafe.Add(a, uint32(q+aN))))
	dr = em + en + int64(uint64(dq)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+aN))) = uint32(dr)
	aO = 12
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(r+aO))))
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(q+aO))))
	ds = eo + ep + int64(uint64(dr)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+aO))) = uint32(ds)
	dt = int64(uint64(ds) >> (uint(al) % 64))
	aP = 16
	ci = p + aP
	cj = r + aP
	ck = q + aP
	Y = ch - B
	if uint32(B) <= uint32(Y) {
		p = ci
		q = ck
		r = cj
		ch = Y
		do = dt
		goto Q
	}
	if Y == 0 {
		goto c
	}
	aQ = ci
	aR = ck
	aS = cj
	aT = Y
	du = dt
	goto F
}
func Fn14762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, r, U, e, V, b, s, z, W, A, c, X, k, d, Y, Z int32
	var aa, ab, h, ac, ad, ae, af, ag, ah, B, C, ai, f, aj, ak, al int32
	var am, i, an, ao, ap, aq, ar, as, at, au, av, aw, D, ax, ay, E int32
	var az, aA, aB, F, G, t, l, aC, j, H, I, J, aD, aE, u, v int32
	var K, L, N, O, P, n, o, aF, aG, aH, aI, g, aJ, aK, aL, p int32
	var aM, aN, Q, aO, aP, w, aQ, aR, aS, aT, R, aU, aV, aW, aX, S int32
	var aY, aZ, q, T, a0, a1, a2, x int32
	_ = a1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	e = y
m:
	V = m.G0
	b = V - 176
	m.G0 = b
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	z = -2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(W)+16))
	switch A - 713 {
	case 0:
		goto n
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		k = s
		goto h
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	case 10:
		c = 23374192
		goto b
	case 13:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	default:
	}
	switch A - 409 {
	case 0:
		goto z
	default:
		k = s
	case 6:
		goto A
	}
h:
	if k == 0 {
		p = z
		goto f
	}
	d = Fn15723(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		p = z
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = Fn15730(m, 9100185, Z, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l2) < uint32(ad) {
		goto C
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	C = 8
	ai = B<<(uint(C)%32) | int32(uint32(B)>>(uint(C)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+174)) = uint16(ai)
	f = 0
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = Fn15728(m, h, b+96, aj, f, f, 23684552, b+174, 2, 8719810, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = Fn15729(m, h, b+16, an, b+96, ao, 23684552, b+174, 2, 8792786, b+15, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		g = f
		goto c
	}
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	at = ar & as
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = Fn14349(m, b+16, au, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		g = f
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if D == 255 {
		goto E
	}
	aA = D + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB == 0 {
		goto i
	}
	if i != 0 {
		goto F
	}
	F = 0
G:
	if F == 0 {
		goto H
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto I
	}
	l = 1
J:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if t != aC {
		n = l
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H < j {
		n = l
		goto e
	}
	if t != 0 {
		goto K
	}
	I = -1
L:
	if j < H {
		goto j
	}
	if j <= 0 {
		goto M
	}
	J = j<<2 - 4
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	u = J + aD
	v = aE + J
	K = j + 1
N:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(N) < uint32(L) {
		n = l
		goto e
	}
	if uint32(L) < uint32(N) {
		goto j
	}
	O = 4
	P = K - 1
	if 2 <= P {
		u = u - O
		v = v - O
		K = P
		goto N
	}
	o = 0
g:
	if 0 <= o {
		goto i
	}
	g = 1
c:
	Fn15844(m, b+96, 64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15844(m, b+16, 66)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15431(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = g
f:
	m.G0 = b + 176
	if p <= 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto O
	}
P:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Fn14312(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 0
	aU = Fn14812(m, aR, aS, aT, R, R, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14316(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aU {
	case 0:
		goto d
	case 1:
		goto Q
	default:
		x = 1
	}
k:
	return x
d:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14337(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T == q {
		x = q
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn14804(m, a0, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = q
	goto k
l:
	r = Fn14341(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if r == 0 {
		goto d
	}
	e = r
	goto m
a:
	return 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	k = X
	goto h
p:
	c = 23374304
	goto b
o:
	c = 23374296
	goto b
A:
	c = 23374288
	goto b
n:
	c = 23374280
	goto b
z:
	c = 23374272
	goto b
x:
	c = 23374264
	goto b
v:
	c = 23374256
	goto b
t:
	c = 23374248
	goto b
r:
	c = 23374240
	goto b
q:
	c = 23374232
	goto b
y:
	c = 23374224
	goto b
w:
	c = 23374216
	goto b
u:
	c = 23374208
	goto b
s:
	c = 23374200
	goto b
B:
	p = 0
	goto f
C:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8980145, 404, 8787688)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn14961(m, 57, 230, 8427590, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 0
	goto c
R:
	g = f
	goto c
E:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8980145, 430, 8787688)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 121, E, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = f
	goto c
i:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = Fn15729(m, h, b+16, aF, b+96, aG, 23684552, b+174, 2, 8792786, b+15, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto D
	}
	goto R
F:
	F = e
	goto G
H:
	if e != 0 {
		goto S
	}
	G = base.B2i32(i != 0)
T:
	o = G
	goto g
S:
	G = -1
	goto T
I:
	l = -1
	goto J
e:
	o = n
	goto g
K:
	I = 1
	goto L
j:
	n = I
	goto e
M:
	o = 0
	goto g
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn14790(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	if Q == 0 {
		goto d
	}
	goto P
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX + S
	return S
}
func Fn14793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d4, d5, bB, d6, bC, d7, d8, d9, ea, eb, bD, ec, ed, ee, u int32
	var v, w, ef, bE, eg, x, k, bF, bG, bH, y, bI, bJ, z, A, bK int32
	var bL, B, C, bM, D, E, bN, F, G, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, eh, H, bW, bX, I, bY, J, K, bZ, L, N, b0, O, P, b1 int32
	var b2, Q, f, R, S, T, ei, b3, ej, U, l, b4, b5, b6, V, b7 int32
	var b8, W, X, b9, ca, Y, Z, cb, aa, ab, cc, ac, ad, cd, ce, cf int32
	var cg, ch, ci, cj, ck, ek, ae, cl, cm, af, cn, ag, ah, co, ai, aj int32
	var cp, ak, al, cq, cr, am, el, em, cs, en, eo, ep, eq, ct, er, cu int32
	var an, es, cv, et, eu, ev, ew, ex, ey, ez, eA, eB, c, g, ao, ap int32
	var eC, cw, eD, aq, n, cx, cy, cz, ar, cA, cB, as, at, cC, cD, au int32
	var av, cE, aw, ax, cF, ay, az, cG, cH, cI, cJ, cK, cL, cM, cN, eE int32
	var aA, cO, cP, aB, cQ, aC, aD, cR, aE, aF, cS, aG, aH, cT, cU, aI int32
	var h, aJ, aK, aL, eF, cV, eG, aM, o, cW, cX, cY, aN, cZ, c0, aO int32
	var aP, c1, c2, aQ, aR, c3, aS, aT, c4, aU, aV, c5, c6, c7, c8, c9 int32
	var da, db, dc, eH, aW, dd, de, aX, df, aY, aZ, dg, a0, a1, dh, a2 int32
	var a3, di, dj, a4, eI, dk, dl, eJ, b, eK, eL, e, eM, eN, eO, dm int32
	var i, a5, a6, a7, eP, dn, eQ, a8, p, do, dp, dq, a9, dr, ds, ba int32
	var bb, dt, du, bc, bd, dv, be, bf, dw, bg, bh, dx, dy, dz, dA, dB int32
	var dC, dD, dE, eR, bi, dF, dG, bj, dH, bk, bl, dI, bm, bn, dJ, bo int32
	var bp, dK, dL, bq, eS, eT, eU, eV, eW, eX, eY, eZ, e0, dM, e1, e2 int32
	var dN, e3, e4, dO, e5, e6, e7, d, dP, e8, dQ, br, e9, q, dR, r int32
	var bs, bt, dS, dT, fa, fb, bu, bv, bw, dU, fc, fd, bx, fe, ff, dV int32
	var dW, fg, by, dX, dY, dZ, fh, fi, fj, d0, d1, fk, bz, fl, fm, fn int32
	var d2, bA, fo, fp, fq, fr, fs, ft, d3, s, fu, fv, fw, t int32
	j = 0
	if l1 == j {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bC == 0 {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if d7 == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if base.B2i32(d9 != 0) == 0 {
		goto t
	}
f:
	Fn14959(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn14960(m, 8987316, 381, 8586600)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bD = 0
	Fn14961(m, 16, 103, bD, bD)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	return 0
s:
	Fn14959(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn14960(m, 8987316, 374, 8586600)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bB = 0
	Fn14961(m, 16, 786690, bB, bB)
	a = m.M
	d6 = m.ExcPending
	if d6 == 0 {
		return 0
	}
a:
	return 0
t:
	if l2 == 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ed == 0 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ee != 0 {
		goto c
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = v - 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ef&4 != 0 {
		goto u
	}
	if v == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(eh+w<<2)))
	bW = 0
	bX = 16
	I = int32(uint32(H) >> (uint(bX) % 32))
	if I != 0 {
		goto w
	}
	bY = bW
x:
	if I != 0 {
		goto y
	}
	J = H
z:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto A
	}
	bZ = 0
B:
	if K != 0 {
		goto C
	}
	L = J
D:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto E
	}
	b0 = 0
F:
	if N != 0 {
		goto G
	}
	O = L
H:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto I
	}
	b1 = 0
J:
	if P != 0 {
		goto K
	}
	b2 = O
L:
	Q = w<<5 | base.B2i32(H != bW) | bY | bZ | b0 | b1 + base.B2i32(1 < uint32(b2))
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = S - 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ei&4 != 0 {
		goto M
	}
	if S == 0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ek+T<<2)))
	cl = 0
	cm = 16
	af = int32(uint32(ae) >> (uint(cm) % 32))
	if af != 0 {
		goto O
	}
	cn = cl
P:
	if af != 0 {
		goto Q
	}
	ag = ae
R:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto S
	}
	co = 0
T:
	if ah != 0 {
		goto U
	}
	ai = ag
V:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto W
	}
	cp = 0
X:
	if aj != 0 {
		goto Y
	}
	ak = ai
Z:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto aa
	}
	cq = 0
ab:
	if al != 0 {
		goto ac
	}
	cr = ak
ad:
	am = T<<5 | base.B2i32(ae != cl) | cn | co | cp | cq + base.B2i32(1 < uint32(cr))
h:
	if Q <= am+1 {
		goto ae
	}
c:
	Fn14959(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn14960(m, 8987316, 392, 8586600)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cs = 0
	Fn14961(m, 16, 122, cs, cs)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	return 0
ae:
	if l3 == 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(eo != 0) == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn14960(m, 8987316, 402, 8586600)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ct = 0
	Fn14961(m, 16, 164, ct, ct)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	return 0
u:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bE {
		goto af
	}
	bU = u
ag:
	if v != 0 {
		goto ah
	}
	bV = 0
ai:
	Q = bV
	goto g
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = eg
	k = w
	bF = u
	bG = bE
	bH = u
aj:
	if k != 0 {
		goto ak
	}
	y = -1
al:
	bI = 0
	bJ = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(bJ) % 32))
	if A != 0 {
		goto am
	}
	bK = bI
an:
	bL = 0
	if A != 0 {
		goto ao
	}
	B = z
ap:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto aq
	}
	bM = bL
ar:
	if C != 0 {
		goto as
	}
	D = B
at:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto au
	}
	bN = 0
av:
	if E != 0 {
		goto aw
	}
	F = D
ax:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto ay
	}
	bO = 0
az:
	if G != 0 {
		goto aA
	}
	bP = F
aB:
	if k != 0 {
		goto aC
	}
	bQ = bK | base.B2i32(z != bL) | bM | bN | bO + base.B2i32(1 < uint32(bP))
aD:
	bR = (y^-1)&32 + bF + bQ
	bS = 1
	bT = bG - bS
	if bT != 0 {
		x = x + 4
		k = k - bS
		bF = bR
		bG = bT
		bH = y
		goto aj
	}
	bU = bR
	goto ag
ak:
	y = bH
	goto al
am:
	bK = bJ
	goto an
ao:
	B = A
	goto ap
aq:
	bM = 8
	goto ar
as:
	D = C
	goto at
au:
	bN = 4
	goto av
aw:
	F = E
	goto ax
ay:
	bO = 2
	goto az
aA:
	bP = G
	goto aB
aC:
	bQ = bI
	goto aD
ah:
	bV = bU
	goto ai
v:
	Q = 0
	goto g
w:
	bY = bX
	goto x
y:
	J = I
	goto z
A:
	bZ = 8
	goto B
C:
	L = K
	goto D
E:
	b0 = 4
	goto F
G:
	O = N
	goto H
I:
	b1 = 2
	goto J
K:
	b2 = P
	goto L
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < b3 {
		goto aE
	}
	cj = R
aF:
	if S != 0 {
		goto aG
	}
	ck = 0
aH:
	am = ck
	goto h
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	U = ej
	l = T
	b4 = R
	b5 = b3
	b6 = R
aI:
	if l != 0 {
		goto aJ
	}
	V = -1
aK:
	b7 = 0
	b8 = 16
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	X = int32(uint32(W) >> (uint(b8) % 32))
	if X != 0 {
		goto aL
	}
	b9 = b7
aM:
	ca = 0
	if X != 0 {
		goto aN
	}
	Y = W
aO:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto aP
	}
	cb = ca
aQ:
	if Z != 0 {
		goto aR
	}
	aa = Y
aS:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto aT
	}
	cc = 0
aU:
	if ab != 0 {
		goto aV
	}
	ac = aa
aW:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto aX
	}
	cd = 0
aY:
	if ad != 0 {
		goto aZ
	}
	ce = ac
a0:
	if l != 0 {
		goto a1
	}
	cf = b9 | base.B2i32(W != ca) | cb | cc | cd + base.B2i32(1 < uint32(ce))
a2:
	cg = (V^-1)&32 + b4 + cf
	ch = 1
	ci = b5 - ch
	if ci != 0 {
		U = U + 4
		l = l - ch
		b4 = cg
		b5 = ci
		b6 = V
		goto aI
	}
	cj = cg
	goto aF
aJ:
	V = b6
	goto aK
aL:
	b9 = b8
	goto aM
aN:
	Y = X
	goto aO
aP:
	cb = 8
	goto aQ
aR:
	aa = Z
	goto aS
aT:
	cc = 4
	goto aU
aV:
	ac = ab
	goto aW
aX:
	cd = 2
	goto aY
aZ:
	ce = ad
	goto a0
a1:
	cf = b7
	goto a2
aG:
	ck = cj
	goto aH
N:
	am = 0
	goto h
O:
	cn = cm
	goto P
Q:
	ag = af
	goto R
S:
	co = 8
	goto T
U:
	ai = ah
	goto V
W:
	cp = 4
	goto X
Y:
	ak = aj
	goto Z
aa:
	cq = 2
	goto ab
ac:
	cr = al
	goto ad
i:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cu != 0 {
		cv = cu
		goto j
	}
	an = Fn14790(m, l0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	if an != 0 {
		cv = an
		goto j
	}
	return 0
j:
	et = Fn14791(m, cv, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		t = j
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = Fn14344(m, ev, l2)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		t = j
		goto d
	}
	if l3 == 0 {
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ey == 0 {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eA = Fn14344(m, ez, l3)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		t = j
		goto d
	}
a3:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if fh <= 0 {
		goto a4
	}
	fi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	d0 = fj & 1
a5:
	if d0 != 0 {
		goto a6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14405(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	t = 1
d:
	return t
k:
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = ao - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eC&4 != 0 {
		goto a7
	}
	if ao == 0 {
		goto a8
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(eE+ap<<2)))
	cO = 0
	cP = 16
	aB = int32(uint32(aA) >> (uint(cP) % 32))
	if aB != 0 {
		goto a9
	}
	cQ = cO
ba:
	if aB != 0 {
		goto bb
	}
	aC = aA
bc:
	aD = int32(uint32(aC) >> 8)
	if aD != 0 {
		goto bd
	}
	cR = 0
be:
	if aD != 0 {
		goto bf
	}
	aE = aC
bg:
	aF = int32(uint32(aE) >> 4)
	if aF != 0 {
		goto bh
	}
	cS = 0
bi:
	if aF != 0 {
		goto bj
	}
	aG = aE
bk:
	aH = int32(uint32(aG) >> 2)
	if aH != 0 {
		goto bl
	}
	cT = 0
bm:
	if aH != 0 {
		goto bn
	}
	cU = aG
bo:
	aI = ap<<5 | base.B2i32(aA != cO) | cQ | cR | cS | cT + base.B2i32(1 < uint32(cU))
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = aK - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if eF&4 != 0 {
		goto bp
	}
	if aK == 0 {
		goto bq
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(eH+aL<<2)))
	dd = 0
	de = 16
	aX = int32(uint32(aW) >> (uint(de) % 32))
	if aX != 0 {
		goto br
	}
	df = dd
bs:
	if aX != 0 {
		goto bt
	}
	aY = aW
bu:
	aZ = int32(uint32(aY) >> 8)
	if aZ != 0 {
		goto bv
	}
	dg = 0
bw:
	if aZ != 0 {
		goto bx
	}
	a0 = aY
by:
	a1 = int32(uint32(a0) >> 4)
	if a1 != 0 {
		goto bz
	}
	dh = 0
bA:
	if a1 != 0 {
		goto bB
	}
	a2 = a0
bC:
	a3 = int32(uint32(a2) >> 2)
	if a3 != 0 {
		goto bD
	}
	di = 0
bE:
	if a3 != 0 {
		goto bF
	}
	dj = a2
bG:
	a4 = aL<<5 | base.B2i32(aW != dd) | df | dg | dh | di + base.B2i32(1 < uint32(dj))
m:
	eI = base.I32_div_s(a4+1, int32(2))
	if aI <= eI+3 {
		goto bH
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = Fn14312(m, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if b == 0 {
		by = 0
		goto n
	}
	Fn14317(m, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 407 {
		goto bI
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eV = Fn14344(m, e, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		d = c
		goto b
	}
bJ:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eZ = Fn14418(m, eX, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		d = c
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e1 = Fn14380(m, dM, dM, e)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		d = c
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e3 = Fn14380(m, dN, dN, 23344248)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		d = c
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = Fn14329(m, dO, 0, dO, e5, b)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	d = base.B2i32(e6 != 0)
b:
	if b != 0 {
		goto bK
	}
o:
	Fn14316(m, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	by = d
n:
	if by != 0 {
		goto a3
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = dY
	return 0
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cw {
		goto bL
	}
	cM = c
bM:
	if ao != 0 {
		goto bN
	}
	cN = 0
bO:
	aI = cN
	goto l
bL:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = eD
	n = ap
	cx = c
	cy = cw
	cz = c
bP:
	if n != 0 {
		goto bQ
	}
	ar = -1
bR:
	cA = 0
	cB = 16
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = int32(uint32(as) >> (uint(cB) % 32))
	if at != 0 {
		goto bS
	}
	cC = cA
bT:
	cD = 0
	if at != 0 {
		goto bU
	}
	au = as
bV:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto bW
	}
	cE = cD
bX:
	if av != 0 {
		goto bY
	}
	aw = au
bZ:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto b0
	}
	cF = 0
b1:
	if ax != 0 {
		goto b2
	}
	ay = aw
b3:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto b4
	}
	cG = 0
b5:
	if az != 0 {
		goto b6
	}
	cH = ay
b7:
	if n != 0 {
		goto b8
	}
	cI = cC | base.B2i32(as != cD) | cE | cF | cG + base.B2i32(1 < uint32(cH))
b9:
	cJ = (ar^-1)&32 + cx + cI
	cK = 1
	cL = cy - cK
	if cL != 0 {
		aq = aq + 4
		n = n - cK
		cx = cJ
		cy = cL
		cz = ar
		goto bP
	}
	cM = cJ
	goto bM
bQ:
	ar = cz
	goto bR
bS:
	cC = cB
	goto bT
bU:
	au = at
	goto bV
bW:
	cE = 8
	goto bX
bY:
	aw = av
	goto bZ
b0:
	cF = 4
	goto b1
b2:
	ay = ax
	goto b3
b4:
	cG = 2
	goto b5
b6:
	cH = az
	goto b7
b8:
	cI = cA
	goto b9
bN:
	cN = cM
	goto bO
a8:
	aI = 0
	goto l
a9:
	cQ = cP
	goto ba
bb:
	aC = aB
	goto bc
bd:
	cR = 8
	goto be
bf:
	aE = aD
	goto bg
bh:
	cS = 4
	goto bi
bj:
	aG = aF
	goto bk
bl:
	cT = 2
	goto bm
bn:
	cU = aH
	goto bo
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < cV {
		goto ca
	}
	db = aJ
cb:
	if aK != 0 {
		goto cc
	}
	dc = 0
cd:
	a4 = dc
	goto m
ca:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = eG
	o = aL
	cW = aJ
	cX = cV
	cY = aJ
ce:
	if o != 0 {
		goto cf
	}
	aN = -1
cg:
	cZ = 0
	c0 = 16
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = int32(uint32(aO) >> (uint(c0) % 32))
	if aP != 0 {
		goto ch
	}
	c1 = cZ
ci:
	c2 = 0
	if aP != 0 {
		goto cj
	}
	aQ = aO
ck:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto cl
	}
	c3 = c2
cm:
	if aR != 0 {
		goto cn
	}
	aS = aQ
co:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto cp
	}
	c4 = 0
cq:
	if aT != 0 {
		goto cr
	}
	aU = aS
cs:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto ct
	}
	c5 = 0
cu:
	if aV != 0 {
		goto cv
	}
	c6 = aU
cw:
	if o != 0 {
		goto cx
	}
	c7 = c1 | base.B2i32(aO != c2) | c3 | c4 | c5 + base.B2i32(1 < uint32(c6))
cy:
	c8 = (aN^-1)&32 + cW + c7
	c9 = 1
	da = cX - c9
	if da != 0 {
		aM = aM + 4
		o = o - c9
		cW = c8
		cX = da
		cY = aN
		goto ce
	}
	db = c8
	goto cb
cf:
	aN = cY
	goto cg
ch:
	c1 = c0
	goto ci
cj:
	aQ = aP
	goto ck
cl:
	c3 = 8
	goto cm
cn:
	aS = aR
	goto co
cp:
	c4 = 4
	goto cq
cr:
	aU = aT
	goto cs
ct:
	c5 = 2
	goto cu
cv:
	c6 = aV
	goto cw
cx:
	c7 = cZ
	goto cy
cc:
	dc = db
	goto cd
bq:
	a4 = 0
	goto m
br:
	df = de
	goto bs
bt:
	aY = aX
	goto bu
bv:
	dg = 8
	goto bw
bx:
	a0 = aZ
	goto by
bz:
	dh = 4
	goto bA
bB:
	a2 = a1
	goto bC
bD:
	di = 2
	goto bE
bF:
	dj = a3
	goto bG
bH:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = dl
	by = 1
	goto n
bI:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dm
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = a6 - 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eP&4 != 0 {
		goto cz
	}
	if a6 == 0 {
		goto cA
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(eR+a7<<2)))
	dF = 0
	dG = 16
	bj = int32(uint32(bi) >> (uint(dG) % 32))
	if bj != 0 {
		goto cB
	}
	dH = dF
cC:
	if bj != 0 {
		goto cD
	}
	bk = bi
cE:
	bl = int32(uint32(bk) >> 8)
	if bl != 0 {
		goto cF
	}
	dI = 0
cG:
	if bl != 0 {
		goto cH
	}
	bm = bk
cI:
	bn = int32(uint32(bm) >> 4)
	if bn != 0 {
		goto cJ
	}
	dJ = 0
cK:
	if bn != 0 {
		goto cL
	}
	bo = bm
cM:
	bp = int32(uint32(bo) >> 2)
	if bp != 0 {
		goto cN
	}
	dK = 0
cO:
	if bp != 0 {
		goto cP
	}
	dL = bo
cQ:
	bq = a7<<5 | base.B2i32(bi != dF) | dH | dI | dJ | dK + base.B2i32(1 < uint32(dL))
p:
	eS = Fn14359(m, e, bq-1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS != 0 {
		goto bJ
	}
	d = c
	goto b
cz:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < dn {
		goto cR
	}
	dD = a5
cS:
	if a6 != 0 {
		goto cT
	}
	dE = 0
cU:
	bq = dE
	goto p
cR:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = eQ
	p = a7
	do = a5
	dp = dn
	dq = a5
cV:
	if p != 0 {
		goto cW
	}
	a9 = -1
cX:
	dr = 0
	ds = 16
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = int32(uint32(ba) >> (uint(ds) % 32))
	if bb != 0 {
		goto cY
	}
	dt = dr
cZ:
	du = 0
	if bb != 0 {
		goto c0
	}
	bc = ba
c1:
	bd = int32(uint32(bc) >> 8)
	if bd != 0 {
		goto c2
	}
	dv = du
c3:
	if bd != 0 {
		goto c4
	}
	be = bc
c5:
	bf = int32(uint32(be) >> 4)
	if bf != 0 {
		goto c6
	}
	dw = 0
c7:
	if bf != 0 {
		goto c8
	}
	bg = be
c9:
	bh = int32(uint32(bg) >> 2)
	if bh != 0 {
		goto da
	}
	dx = 0
db:
	if bh != 0 {
		goto dc
	}
	dy = bg
dd:
	if p != 0 {
		goto de
	}
	dz = dt | base.B2i32(ba != du) | dv | dw | dx + base.B2i32(1 < uint32(dy))
df:
	dA = (a9^-1)&32 + do + dz
	dB = 1
	dC = dp - dB
	if dC != 0 {
		a8 = a8 + 4
		p = p - dB
		do = dA
		dp = dC
		dq = a9
		goto cV
	}
	dD = dA
	goto cS
cW:
	a9 = dq
	goto cX
cY:
	dt = ds
	goto cZ
c0:
	bc = bb
	goto c1
c2:
	dv = 8
	goto c3
c4:
	be = bd
	goto c5
c6:
	dw = 4
	goto c7
c8:
	bg = bf
	goto c9
da:
	dx = 2
	goto db
dc:
	dy = bh
	goto dd
de:
	dz = dr
	goto df
cT:
	dE = dD
	goto cU
cA:
	bq = 0
	goto p
cB:
	dH = dG
	goto cC
cD:
	bk = bj
	goto cE
cF:
	dI = 8
	goto cG
cH:
	bm = bl
	goto cI
cJ:
	dJ = 4
	goto cK
cL:
	bo = bn
	goto cM
cN:
	dK = 2
	goto cO
cP:
	dL = bp
	goto cQ
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dP != 0 {
		goto dg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dQ = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dQ
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e9+dQ<<2)))
	if uint32(br) <= uint32(q) {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = br - q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dR - r
	bs = 1
	bt = (dR - bs) & 15
	if r&bs == 0 {
		bu = r
		bv = bt
		goto r
	}
	dS = 1
	dT = r - dS
	if bt != 0 {
		bu = dT
		bv = bt - dS
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bu = dT
	bv = 15
r:
	if br == q+bs {
		goto q
	}
	bw = bv
	dU = bu
dh:
	if bw == 0 {
		goto di
	}
	bx = bw - 1
dj:
	if bx != 0 {
		goto dk
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	dV = 15
dl:
	dW = dU - 2
	if dW != 0 {
		bw = dV
		dU = dW
		goto dh
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	goto o
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP - 1
	goto o
di:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	bx = 15
	goto dj
dk:
	dV = bx - 1
	goto dl
a4:
	d0 = 0
	goto a5
a6:
	d1 = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bz = Fn14312(m, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14405(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d2
	if bz == d2 {
		s = d1
		goto e
	}
	bA = Fn14404(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bA
	if bA == 0 {
		s = d1
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fq = Fn14406(m, bA, fp, bz)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		s = 1
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14405(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d3
	s = d3
e:
	Fn14316(m, bz)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	return s
}
func Fn14977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, y, b, c, z, A, B, i, C, D, E, h, F, G, H, I int32
	var J, K, j, L, t, N, O, P, Q, k, R, S, T, U, V, W int32
	var X, l, Y, u, Z, aa, ab, n, ac, g, ad, ae, af, o, ag, ah int32
	var v, ai, aj, ak, p, al, am, an, ao, ap, aq, ar, q, as, at, au int32
	var av, w, aw, ax, ay, az, r, aA, d, e, aB, aC, aD, x int32
	var f int64
	s = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64
	c = Fn14131(m, 23371768)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	D = Fn15101(m, l0, 9171314)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		t = s
		goto c
	}
	h = Fn14131(m, 23328664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	G = Fn14176(m, h, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		t = h
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986757, 190, 8473850)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 54, 524301, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = j
	e = h
b:
	Fn14172(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn16555(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14973(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 0
f:
	m.G0 = b + 80
	return x
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986757, 183, 8473850)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 54, 524342, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = i
	e = s
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	N = Fn16961(m, l1, l0, b+16, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = Fn14081(m, S, b+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	u = Fn14131(m, 23371608)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u == 0 {
		goto i
	}
	g = Fn14131(m, 23550984)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = Fn16988(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	if v == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = Fn16457(m, an, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Fn14084(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = Fn14082(m, l1+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = w
	if w != 0 {
		x = c
		goto f
	}
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8986757, 233, 8473850)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 54, 524301, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = 0
	e = r
	goto b
g:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8986757, 200, 8473850)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 54, 524299, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = k
	e = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8986757, 205, 8473850)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 54, 524301, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = l
	e = 0
	goto b
i:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8986757, 213, 8473850)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 54, 524342, n, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = n
	e = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8986757, 217, 8473850)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 54, 524301, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = o
	e = 0
	goto b
k:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8986757, 222, 8473850)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 54, 524301, p, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = g
	e = p
	goto b
l:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8986757, 226, 8473850)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 54, 524303, q, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = g
	e = q
	goto b
}
func Fn15081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, g, b, G, o, H, I, d, J, s, t, K, L, u, N, O int32
	var P, v, Q, j, c, R, S, T, p, U, V, W, X, Y, Z, aa int32
	var w, ab, x, ac, ad, ae, y, af, ag, ah, z, e, ai, aj, ak, h int32
	var al, A, i, B, q, k, am, an, ao, C, ap, D, aq, ar, l, r int32
	var as, at, au, av, aw, E, F, ax, ay, f int32
	var az, aA, aB int64
	_ = ar
	n = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn15762(m, G, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn15787(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if d != 0 {
		goto f
	}
	t = s
g:
	if t == 0 {
		goto h
	}
	if l2 <= 0 {
		goto i
	}
	if l4 != 0 {
		goto j
	}
	j = 9355702
k:
	c = Fn15786(m, d, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Y = X & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	az = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn15768(m, aa, l2, g+-4, g+-40, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if w == 0 {
		h = c
		goto c
	}
	if c != 0 {
		e = c
		goto e
	}
	x = Fn15786(m, d, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto e
	}
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8982970, 352, 8741300)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l3 != 0 {
		goto n
	}
	y = 9139326
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn14961(m, 6, 524557, 8881239, g+-48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.T0[l7].(func(*base.Module, int32))(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	h = z
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al&1 != 0 {
		goto p
	}
	A = 524556
q:
	i = h
	B = A
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l3|i == 0 {
		f = q
		goto b
	}
	if q != 0 {
		f = q
		goto b
	}
	if l3 == 0 {
		goto s
	}
	r = l3
t:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8982970, 376, 8741300)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = Fn15764(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l4 != 0 {
		goto u
	}
	E = 9139326
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if r != 0 {
		goto w
	}
	F = 9139326
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn14961(m, 6, B, 9232468, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = ay
b:
	m.G0 = b - -64
	return f
a:
	return 0
f:
	t = o
	goto g
h:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8982970, 278, 8741300)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 524550, u, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = n
	goto b
i:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8982970, 287, 8741300)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 6, 786691, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = n
	goto b
j:
	j = l4
	goto k
l:
	if base.B2i32(uint32(c) < 8388608)&base.B2i32(uint32(l2) <= 255) == 0 {
		goto y
	}
	V = Fn16243(m, o, l1, c<<8|l2, j, g+-8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		i = c
		B = 524557
		goto r
	}
	goto m
y:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8982970, 303, 8741300)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 6, 786691, p, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = p
	goto b
e:
	if 255 < uint32(l2) {
		h = e
		goto c
	}
	if 8388607 < uint32(e) {
		h = e
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn16244(m, o, ai, e<<8|l2, j, aj, l6, l7)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = e
	goto c
n:
	y = l3
	goto o
p:
	A = 524557
	goto q
s:
	k = 0
	if d == k {
		l = k
		goto d
	}
	if i <= 0 {
		l = k
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = Fn16042(m, am)
	a = m.M
	if an == 0 {
		l = k
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = Fn16462(m, ao, i-1)
	a = m.M
	if C != 0 {
		goto z
	}
	D = 0
A:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = Fn16042(m, aq)
	a = m.M
	l = D
d:
	r = l
	goto t
z:
	ap = Fn16462(m, C, 0)
	a = m.M
	D = ap
	goto A
u:
	E = l4
	goto v
w:
	F = r
	goto x
}
func Fn15343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, z, c, f, T, U, q, V, W, X, Y, Z, A, aa, g, ab int64
	var ac, r, ad, ae, af, ag, ah, B, ai, h, aj, ak, s, al, am, an int64
	var ao, ap, C, aq, i, ar, as, t, at, au, av, aw, ax, D, ay, j int64
	var az, aA, u, aB, aC, aD, aE, aF, E, aG, k, aH, aI, v, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, w, aR, l, F, bu, aS, G, aT, aU, aV int64
	var aW, aX, H, bv, aY, I, J, aZ, n, a0, a1, x, a2, a3, a4, a5 int64
	var a6, K, a7, o, a8, a9, y, ba, bb, bc, bd, be, bf, bw, d, bg int64
	var p, L, e, bh, bx, bi, N, by, bj, O, P, bz, bk, bl, Q, R int64
	var bm int64
	var bA, b, bn, bo, bp, bq, br, bs, bt int32
	S = 0
	bA = m.G0
	b = bA - 128
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_u(l2)
	f = 32
	T = int64(uint64(c) >> (uint(f) % 64))
	U = int64(uint64(z) >> (uint(f) % 64))
	q = 4294967295
	V = c & q
	W = z & q
	X = V * W
	Y = int64(uint64(X)>>(uint(f)%64)) + V*U
	Z = W*T + Y&q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z*S + S*c + T*U + int64(uint64(Y)>>(uint(f)%64)) + int64(uint64(Z)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = X&q | Z<<(uint(f)%64)
	bn = b + 16
	A = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aa = 0
	g = 32
	ab = int64(uint64(c) >> (uint(g) % 64))
	ac = int64(uint64(A) >> (uint(g) % 64))
	r = 4294967295
	ad = c & r
	ae = A & r
	af = ad * ae
	ag = int64(uint64(af)>>(uint(g)%64)) + ad*ac
	ah = ae*ab + ag&r
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = A*aa + aa*c + ab*ac + int64(uint64(ag)>>(uint(g)%64)) + int64(uint64(ah)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(bn))) = af&r | ah<<(uint(g)%64)
	bo = b + 32
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	h = 32
	aj = int64(uint64(c) >> (uint(h) % 64))
	ak = int64(uint64(B) >> (uint(h) % 64))
	s = 4294967295
	al = c & s
	am = B & s
	an = al * am
	ao = int64(uint64(an)>>(uint(h)%64)) + al*ak
	ap = am*aj + ao&s
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = B*ai + ai*c + aj*ak + int64(uint64(ao)>>(uint(h)%64)) + int64(uint64(ap)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(bo))) = an&s | ap<<(uint(h)%64)
	bp = b + 48
	C = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aq = 0
	i = 32
	ar = int64(uint64(c) >> (uint(i) % 64))
	as = int64(uint64(C) >> (uint(i) % 64))
	t = 4294967295
	at = c & t
	au = C & t
	av = at * au
	aw = int64(uint64(av)>>(uint(i)%64)) + at*as
	ax = au*ar + aw&t
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = C*aq + aq*c + ar*as + int64(uint64(aw)>>(uint(i)%64)) + int64(uint64(ax)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(bp))) = av&t | ax<<(uint(i)%64)
	bq = b - -64
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ay = 0
	j = 32
	az = int64(uint64(c) >> (uint(j) % 64))
	aA = int64(uint64(D) >> (uint(j) % 64))
	u = 4294967295
	aB = c & u
	aC = D & u
	aD = aB * aC
	aE = int64(uint64(aD)>>(uint(j)%64)) + aB*aA
	aF = aC*az + aE&u
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = D*ay + ay*c + az*aA + int64(uint64(aE)>>(uint(j)%64)) + int64(uint64(aF)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(bq))) = aD&u | aF<<(uint(j)%64)
	br = b + 80
	E = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aG = 0
	k = 32
	aH = int64(uint64(c) >> (uint(k) % 64))
	aI = int64(uint64(E) >> (uint(k) % 64))
	v = 4294967295
	aJ = c & v
	aK = E & v
	aL = aJ * aK
	aM = int64(uint64(aL)>>(uint(k)%64)) + aJ*aI
	aN = aK*aH + aM&v
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = E*aG + aG*c + aH*aI + int64(uint64(aM)>>(uint(k)%64)) + int64(uint64(aN)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(br))) = aL&v | aN<<(uint(k)%64)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = 8
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = 56
	F = aP + (aQ<<(uint(w)%64) | int64(uint64(aR)>>(uint(l)%64)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aS = base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(aP))) + (bu + int64(uint64(aQ)>>(uint(l)%64)))
	G = aO + (int64(uint64(F)>>(uint(l)%64)) | aS<<(uint(w)%64))
	aT = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G & aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	H = aV + (aW<<(uint(w)%64) | int64(uint64(aX)>>(uint(l)%64)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aY = base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(aV))) + (bv + int64(uint64(aW)>>(uint(l)%64)))
	I = aU + (int64(uint64(H)>>(uint(l)%64)) | aY<<(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I & aT
	bs = b + 96
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aZ = 0
	n = 32
	a0 = int64(uint64(c) >> (uint(n) % 64))
	a1 = int64(uint64(J) >> (uint(n) % 64))
	x = 4294967295
	a2 = c & x
	a3 = J & x
	a4 = a2 * a3
	a5 = int64(uint64(a4)>>(uint(n)%64)) + a2*a1
	a6 = a3*a0 + a5&x
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = J*aZ + aZ*c + a0*a1 + int64(uint64(a5)>>(uint(n)%64)) + int64(uint64(a6)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(bs))) = a4&x | a6<<(uint(n)%64)
	bt = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	a7 = 0
	o = 32
	a8 = int64(uint64(c) >> (uint(o) % 64))
	a9 = int64(uint64(K) >> (uint(o) % 64))
	y = 4294967295
	ba = c & y
	bb = K & y
	bc = ba * bb
	bd = int64(uint64(bc)>>(uint(o)%64)) + ba*a9
	be = bb*a8 + bd&y
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = K*a7 + a7*c + a8*a9 + int64(uint64(bd)>>(uint(o)%64)) + int64(uint64(be)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = bc&y | be<<(uint(o)%64)
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	d = 56
	bg = base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(aO))) + (bw + int64(uint64(aS)>>(uint(d)%64)))
	p = 8
	L = bf + (bg<<(uint(p)%64) | int64(uint64(G)>>(uint(d)%64)))
	e = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = L & e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bi = base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aU))) + (bx + int64(uint64(aY)>>(uint(d)%64)))
	N = bh + (bi<<(uint(p)%64) | int64(uint64(I)>>(uint(d)%64)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N & e
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bj = base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(bf))) + (by + int64(uint64(bg)>>(uint(d)%64)))
	O = bj<<(uint(p)%64) | int64(uint64(L)>>(uint(d)%64))
	P = O + aX&e
	*(*int64)(unsafe.Add(a, uint32(l0))) = P & e
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bk = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(bh))) + (bz + int64(uint64(bi)>>(uint(d)%64)))
	bl = bk<<(uint(p)%64) | int64(uint64(N)>>(uint(d)%64))
	Q = bl + O
	R = Q + aR&e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R & e
	bm = int64(uint64(bj) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H&e + ((bm+base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))))<<(uint(p)%64) | int64(uint64(P)>>(uint(d)%64)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = F&e + ((base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q)))+(base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(bl)))+(int64(uint64(bk)>>(uint(d)%64))+bm)))<<(uint(p)%64) | int64(uint64(R)>>(uint(d)%64)))
	m.G0 = b + 128
	return
}
func Fn15435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, g, p, e, q, r, h, f, d, b, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	var Z, aa, ab, ac int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15839(m, 72, 8982475, 50)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	e = Fn15767(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	h = 0
	f = h
	d = h
	b = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	switch s {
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
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	default:
	}
a:
	b = b + 8
	goto c
b:
	return 0
f:
	Fn15841(m, 0, 8982475, 52)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn14960(m, 8982475, 67, 8695638)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
	Fn14961(m, 6, 524294, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn15841(m, e, 8982475, 40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15975(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	Fn15841(m, c, 8982475, 43)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return 0
g:
	if base.B2i32(f == 1)&base.B2i32(d == 2) == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	return c
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	goto a
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	b = b + 8
	goto c
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	b = b + 8
	goto c
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	b = b + 8
	goto c
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	b = b + 8
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	b = b + 8
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	b = b + 8
	goto c
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	b = b + 8
	goto c
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	f = f + 1
	b = b + 8
	goto c
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	b = b + 8
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	d = d + 1
	b = b + 8
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	b = b + 8
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	d = d + 1
	b = b + 8
	goto c
u:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn14960(m, 8982475, 154, 8695638)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = 0
	Fn14961(m, 6, 193, i, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto d
v:
	X = Fn15978(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn15497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, p, i, q, h, r, s, j, f, g, b, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, e, V, W, k, X, Y int32
	var Z, aa, ab, ac, ad int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15839(m, 72, 8982523, 49)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	h = Fn15767(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	j = 0
	f = j
	g = j
	b = l
	d = 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	switch t {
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
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	default:
		e = d
	}
a:
	b = b + 8
	d = e
	goto c
b:
	return 0
g:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn14960(m, 8982523, 66, 8695736)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = 0
	Fn14961(m, 6, 524294, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn15841(m, h, 8982523, 39)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15975(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn15841(m, c, 8982523, 42)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return 0
h:
	if base.B2i32(g+d == 3)&base.B2i32(f == 2) == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	return c
f:
	e = 1
	goto a
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T != 0 {
		e = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if R != 0 {
		e = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	b = b + 8
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if P != 0 {
		e = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	b = b + 8
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if N != 0 {
		e = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	b = b + 8
	goto c
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K != 0 {
		e = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	b = b + 8
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I != 0 {
		e = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	b = b + 8
	goto c
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G != 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	b = b + 8
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E != 0 {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	g = g + 1
	b = b + 8
	goto c
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		e = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	g = g + 1
	b = b + 8
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A != 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	f = f + 1
	b = b + 8
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w != 0 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	b = b + 8
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	f = f + 1
	b = b + 8
	goto c
v:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn14960(m, 8982523, 159, 8695736)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = 0
	Fn14961(m, 6, 193, k, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto d
w:
	Y = Fn15978(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn15704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var as, l, at, c, au, h, av, O, aw, f, ax, d, ay, P, n, az int32
	var aA, x, aB, g, aC, aD, Q, o, y, R, aE, z, S, p, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, e, A, i, aN, T, aO, U, aP, V, aQ int32
	var j, W, aR, B, q, aS, X, C, Y, r, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Z, aa, D, s, a5, k, ab, ac, ad, a6 int32
	var a7, E, F, ae, af, ag, ah, ai, t, u, aj, a8, a9, b, ak, ba int32
	var al, G, bb, v, am, w, H, I, an, ao, bc, bd, J, K, L, ap int32
	var be, bf, N, bg, bh, aq, ar int32
	as = m.G0
	l = as + -64
	m.G0 = l
	Fn14317(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = Fn14319(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = Fn14319(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = Fn14319(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn14319(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = Fn14319(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	P = -1
	n = l8 - 1
	az = Fn14419(m, f, 23344248, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		b = P
		goto b
	}
	x = Fn15111(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if x <= 0 {
		b = P
		goto b
	}
	if 0 <= l2 {
		goto l
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l11)))
	*(*int32)(unsafe.Add(a, uint32(l11))) = a9 | 1
	b = 0
b:
	if l0 != 0 {
		goto n
	}
f:
	m.G0 = l - -64
	return b
a:
	return 0
k:
	b = -1
	goto b
l:
	g = 0
o:
	if g == 0 {
		goto p
	}
	aC = Fn15156(m, l9, 0, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = -1
		goto b
	}
p:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if 0 <= l3 {
		goto q
	}
r:
	e = -1
	A = 0
	if n < A {
		r = A
		goto d
	}
	i = int32(uint32(n) >> 5)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN <= i {
		r = A
		goto d
	}
	T = n & 31
	if T == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aO + i<<2
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aP & int32(int64(V<<(uint(T)%32))^int64(V))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aQ
t:
	W = 1
	if 0 < j {
		goto u
	}
	Y = j
v:
	if Y != 0 {
		r = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = W
d:
	if r == 0 {
		b = e
		goto b
	}
	aT = Fn14344(m, h, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = e
		goto b
	}
	aV = Fn14380(m, h, h, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		b = e
		goto b
	}
	aX = Fn14417(m, d, l6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = e
		goto b
	}
	aZ = Fn14329(m, 0, O, h, d, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		b = e
		goto b
	}
	a1 = Fn14383(m, d, O, 23344248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		b = e
		goto b
	}
	a3 = Fn14383(m, l7, h, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		b = e
		goto b
	}
	if f != 0 {
		goto w
	}
	Z = 0
x:
	if Z == 0 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if D != 0 {
		goto z
	}
	s = 1
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != a5 {
		t = s
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab < k {
		t = s
		goto c
	}
	if D != 0 {
		goto B
	}
	ac = -1
C:
	if k < ab {
		goto g
	}
	if k <= 0 {
		goto D
	}
	ad = k<<2 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ad + a6
	F = a7 + ad
	ae = k + 1
E:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ag) < uint32(af) {
		t = s
		goto c
	}
	if uint32(af) < uint32(ag) {
		goto g
	}
	ah = 4
	ai = ae - 1
	if 2 <= ai {
		E = E - ah
		F = F - ah
		ae = ai
		goto E
	}
	u = 0
e:
	if 0 <= u {
		goto F
	}
G:
	if l2 != g {
		g = g + 1
		goto o
	}
	goto m
q:
	o = 0
H:
	if l5 <= 0 {
		goto h
	}
	y = l5 + 1
I:
	R = l4 + y - 2
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	z = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(z)
	if z&255 == z {
		goto h
	}
	S = y - 1
	if 2 <= S {
		y = S
		goto I
	}
h:
	p = -1
	aF = Fn15032(m, l4, l5, l, 0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		b = p
		goto b
	}
	aH = Fn14349(m, l, x, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = p
		goto b
	}
	aJ = Fn14419(m, d, d, o*(x<<3))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = p
		goto b
	}
	aL = Fn14380(m, c, c, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = p
		goto b
	}
	if base.B2i32(l3 == o) == 0 {
		o = o + 1
		goto H
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = i
	goto t
u:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aR + j<<2 - 4
	q = j
J:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if aS != 0 {
		C = q
		goto K
	}
	X = 1
	if X < q {
		B = B - 4
		q = q - X
		goto J
	}
	C = 0
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	Y = C
	goto v
w:
	Z = l7
	goto x
y:
	if l7 != 0 {
		goto L
	}
	aa = base.B2i32(f != 0)
M:
	u = aa
	goto e
L:
	aa = -1
	goto M
z:
	s = -1
	goto A
c:
	u = t
	goto e
B:
	ac = 1
	goto C
g:
	t = ac
	goto c
D:
	u = 0
	goto e
F:
	aj = Fn15161(m, l7, l0, l9)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < aj {
		goto N
	}
	if aj != 0 {
		b = e
		goto b
	}
	goto G
N:
	*(*int32)(unsafe.Add(a, uint32(l10))) = g
	b = 1
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ak != 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = ba - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(bb+al<<2)))
	if uint32(G) <= uint32(v) {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = G - v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am - w
	H = 1
	I = (am - H) & 15
	if w&H == 0 {
		J = w
		K = I
		goto j
	}
	an = 1
	ao = w - an
	if I != 0 {
		J = ao
		K = I - an
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	J = ao
	K = 15
j:
	if G == v+H {
		goto i
	}
	L = K
	ap = J
P:
	if L == 0 {
		goto Q
	}
	N = L - 1
R:
	if N != 0 {
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	aq = 15
T:
	ar = ap - 2
	if ar != 0 {
		L = aq
		ap = ar
		goto P
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak - 1
	goto f
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	N = 15
	goto R
S:
	aq = N - 1
	goto T
}
func Fn16367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, B, e, c, C, h, D, E, F, i, G, H, j, I, J, k int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, f, b, X, l int32
	var Y, Z, n, aa, o, ab, p, ac, q, ad, ae, af, ag, r, ah, ai int32
	var aj, ak, al, am, s, an, ao, t, ap, u, v, w, aq, ar, as, at int32
	var x, au, av, aw, ax, y, z, ay, az, A, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, d int32
	g = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	if l0 == g {
		goto h
	}
	b = l0
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == 0 {
		goto j
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 != 0 {
		goto n
	}
	q = o
o:
	if q == 0 {
		goto b
	}
	if l4 != 0 {
		goto p
	}
q:
	if l5 != 0 {
		goto r
	}
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn14681(m, ad, ae, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	r = -33
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = Fn14395(m, ah, ai, aj, l3, e+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, w, w, aq, ar, l3, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto e
	}
b:
	if l0 == 0 {
		goto f
	}
	d = b
c:
	m.G0 = e + 16
	return d
h:
	c = Fn15839(m, 40, 8985575, 36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto v
	}
w:
	f = 0
g:
	if f == 0 {
		d = g
		goto c
	}
	b = f
	goto i
a:
	return 0
v:
	h = Fn16041(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if h == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = Fn14343(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14339(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14339(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn14339(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn14339(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn16043(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, c, 8985575, 88)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto w
x:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8985575, 41, 8425283)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 3, 524303, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15841(m, c, 8985575, 42)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	goto g
y:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if J&4 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	f = c
	goto g
z:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K | 4
	goto A
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14339(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14339(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14339(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14339(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn16043(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15841(m, b, 8985575, 88)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 0
	goto c
j:
	l = Fn14340(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	goto k
l:
	n = Fn14340(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n == 0 {
		goto b
	}
	goto m
n:
	Fn14339(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = Fn14343(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = p
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	goto s
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = Fn14681(m, aD, aE, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		r = s
		goto t
	}
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am == 0 {
		goto b
	}
	s = r + 1
	if s != 0 {
		goto B
	}
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8985575, 283, 8699611)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 3, 113, t, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = Fn14403(m, z, z, y, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = Fn14403(m, A, A, aA, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l0 != 0 {
		goto D
	}
	if aB == 0 {
		goto f
	}
	d = b
	goto c
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = Fn14330(m, x, x, au, av, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto e
C:
	d = b
	goto c
D:
	d = b
	goto c
}
func Fn16861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, S, b, e, T, U, w, x, V, W, X, Y, Z, y, z, aa int32
	var A, ab, ac, i, k, ad, l, ae, af, ag, n, o, p, ah, q, ai int32
	var aj, ak, r, c, B, C, al, D, j, t, s, am, an, ao, f, ap int32
	var u, v, aq, ar, E, as, at, au, av, F, G, H, aw, I, g, J int32
	var K, L, N, O, P, Q, ax, R, ay, h int32
	d = 0
	S = m.G0
	b = S - 384
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == d {
		h = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(e)+80))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(U == 1) == 0 {
		h = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	switch l1 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		c = d
	}
a:
	if c != 0 {
		goto o
	}
	B = 0
p:
	if B != 0 {
		g = c
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	D = al
r:
	if 0 < D {
		goto s
	}
t:
	if c == 0 {
		h = d
		goto b
	}
	g = c
g:
	J = 1
	if l3 == 0 {
		h = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	switch K - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		R = K
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay
	h = J
b:
	m.G0 = b + 384
	return h
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x != 0 {
		goto x
	}
y:
	W = Fn16986(m, l2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W < 0 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = Y
	z = Z
z:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 164
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	A = Fn15783(m, y, b+152)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if A == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	switch l1 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		c = d
		goto a
	}
x:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V == 0 {
		y = w
		z = x
		goto z
	}
	goto y
c:
	return 0
A:
	c = d
	goto a
h:
	k = Fn16456(m, i, b+376, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if k == -1 {
		c = d
		goto a
	}
	l = 0
	if i == l {
		n = l
		goto d
	}
	if k < 0 {
		n = l
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= k {
		n = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af+k<<2)))
	n = ag
d:
	c = n
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 8
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 152
	goto h
i:
	p = Fn16456(m, o, b+376, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if p == -1 {
		c = d
		goto a
	}
	q = 0
	if o == q {
		r = q
		goto e
	}
	if p < 0 {
		r = q
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if ai <= p {
		r = q
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p<<2)))
	r = ak
e:
	c = r
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 8
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 152
	goto i
o:
	B = base.B2i32(l1 != 2)
	goto p
q:
	D = -1
	goto r
s:
	j = 0
D:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = 0
	if t == s {
		f = s
		goto f
	}
	if j < 0 {
		f = s
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am <= j {
		f = s
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+j<<2)))
	f = ao
f:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ap != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u == 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	E = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if E == 0 {
		goto F
	}
	if v == 0 {
		goto G
	}
H:
	as = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, l1, l2, b, ar, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	F = as
I:
	if F != 0 {
		g = b
		goto g
	}
j:
	G = j + 1
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aw
K:
	if G < I {
		j = G
		goto D
	}
	goto t
E:
	h = -1
	goto b
G:
	au = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	F = au
	goto I
F:
	if v != 0 {
		goto H
	}
	goto j
J:
	I = -1
	goto K
k:
	if Q == 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	R = ax
	goto w
v:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = P + 1
	Q = base.B2i32(0 < P)
	goto k
u:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+112))
	*(*int32)(unsafe.Add(a, uint32(L)+112)) = N + 1
	Q = base.B2i32(0 < N)
	goto k
L:
	h = -1
	goto b
}
func Fn17655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, b, ad, j, k, v, w, l, ae, x, af, c, y, z, ag, d int32
	var i, A, B, e, n, f, C, g, h, D, E, o, F, G, H, p int32
	var I, J, K, q, L, N, O, P, r, Q, R, S, s, T, U, V int32
	var t, W, X, Y, u, Z, aa, ab int32
	ac = m.G0
	b = ac - 16
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ad
	k = 0
a:
	if uint32(j) < 3 {
		goto b
	}
	v = 3
	w = j - v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + v
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	x = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	c = ae | af<<16
	y = c & 9586980
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(y)>>1)|int32(uint32(y)>>(uint(x)%32)))&c != z)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag != 0 {
		ab = z
		goto c
	}
	d = 2
	i = 7
	A = c & i
	B = d - A
	e = 31
	n = B >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = -1
	C = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	g = l0 + k
	h = 8380419
	*(*int32)(unsafe.Add(a, uint32(g))) = C&B | n&(h-A)
	D = int32(uint32(c)>>3) & i
	E = d - D
	o = E >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	F = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F&E | o&(h-D)
	G = int32(uint32(c)>>6) & i
	H = d - G
	p = H >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	I = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I&H | p&(h-G)
	J = int32(uint32(c)>>9) & i
	K = d - J
	q = K >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	L = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = 12
	*(*int32)(unsafe.Add(a, uint32(g+N))) = L&K | q&(h-J)
	O = int32(uint32(c)>>(uint(N)%32)) & i
	P = d - O
	r = P >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Q = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g+16))) = Q&P | r&(h-O)
	R = int32(uint32(c)>>15) & i
	S = d - R
	s = S >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	T = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g+20))) = T&S | s&(h-R)
	U = int32(uint32(c)>>18) & i
	V = d - U
	t = V >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	W = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g+24))) = W&V | t&(h-U)
	X = int32(uint32(c) >> 21)
	Y = d - X
	u = Y >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	Z = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g+28))) = Z&Y | u&(h-X)
	aa = k + 32
	if aa != 1024 {
		j = w
		k = aa
		goto a
	}
	ab = 1
c:
	return ab
b:
	return 0
}
func Fn18080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, G, b, H, j, v, I, J, K, d, w, L, x, N, O, P int32
	var Q, R, S, k, T, c, n, y, o, U, V, W, X, Y, Z, z int32
	var aa, ab, p, ac, ad, A, ae, q, af, ag, ah, ai, e, r, B, aj int32
	var C, f, D, ak, al, g, E, am, an, h, ao, l, ap, s, aq, ar int32
	var as, t, u, at int32
	var au, av, aw, ax, ay, az, aA, aB, F, aC, aD int64
	i = 0
	G = m.G0
	b = G - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	H = m.G0
	j = H - 16
	m.G0 = j
	v = Fn15839(m, 24, 8972816, 69)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	if v != 0 {
		goto f
	}
	d = 0
g:
	m.G0 = j + 16
	if d == 0 {
		goto h
	}
	w = b + 216
	if w != 0 {
		goto i
	}
j:
	x = b + 212
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if x != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Q = Fn16077(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 408 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+216))
	k = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	n = c + 12
	y = c + 8
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if o == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if y == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch W - 6 {
	case 0:
		goto n
	default:
		q = k
	case 10:
		goto o
	}
d:
	m.G0 = c + 16
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3296595
p:
	Fn16999(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = b + 32
	r = b + 160
	B = 0
	if r == B {
		C = B
		goto q
	}
	aj = Fn27955(m, r)
	a = m.M
	C = aj
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8808780
	f = b + 8
	D = 9060949
	ak = Fn27955(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8808633
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	g = b + 8
	E = 8638432
	am = Fn27955(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8802118
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8998211
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = az
	l = b + 8
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = 8814154
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(s))) = F
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aD
	ar = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, b+32, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = ar
	u = i
e:
	Fn16999(m, u)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 224
		return t
	}
a:
	return 0
f:
	J = Fn14111(m, j+12, b+220, l1, 23565080, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto g
h:
	t = 1
	u = i
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	goto j
r:
	t = 0
	u = d
	goto e
k:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	goto l
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ag = Fn16076(m, b+160, 50, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto p
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	p = Fn14730(m, 0, c+4, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if p != 0 {
		goto s
	}
	A = k
t:
	Fn14786(m, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = A
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = Fn16077(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = base.B2i32(Y == 1172)
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = base.B2i32(ad == 1172)
	goto t
}
func Fn18496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, B, D, d, b, j, k, l, n, o, q, r, s, t, u int32
	var Q, R, S, T, U, V, W, X, Y, E, F, Z, C, A, aa, ab int32
	var ac, v, w, x, y, z, e, f, g, h, i, G, H, I, ad, ae int32
	var J, af, ag, K, ah, L, ai, aj, N, ak, al, O, am, an, ao, ap int32
	var aq, ar, as, at, au, p int32
	c = 0
	P = m.G0
	B = P - 16
	m.G0 = B
	if l0 == c {
		p = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto f
	}
	d = l1
	b = D
	j = c
	k = c
	l = c
	n = c
	o = c
	q = c
	r = c
	s = c
	t = c
	u = c
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Q - 101 {
	case 0:
		goto l
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
	case 6:
		goto m
	}
d:
	G = d + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		d = G
		b = H
		j = v
		k = w
		l = x
		n = y
		o = z
		q = e
		r = f
		s = g
		t = h
		u = i
		goto k
	}
	if e == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == -1 {
		goto n
	}
	J = I
o:
	af = Fn15909(m, e, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	p = 0
b:
	m.G0 = B + 16
	return p
f:
	p = 1
	goto b
c:
	v = j
	w = k
	x = l
	y = n
	z = o
	e = q
	f = r
	g = s
	h = t
	i = u
	goto d
e:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8965846, A, 8613143)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	Fn14961(m, 57, 252, 8908320, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = 0
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S != 100 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 102 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U != 45 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch V - 100 {
	case 0:
		goto p
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
		goto d
	case 11:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	}
l:
	R = Fn27948(m, 8852051, b+1)
	a = m.M
	if R != 0 {
		goto c
	}
	if j == 0 {
		v = d
		w = k
		x = l
		y = n
		z = o
		e = d
		f = r
		g = s
		h = t
		i = u
		goto d
	}
	A = 339
	goto e
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if E != 107 {
		goto t
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F != 109 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	C = Z
h:
	if C != 0 {
		goto c
	}
	if o == 0 {
		v = j
		w = k
		x = l
		y = n
		z = d
		e = q
		f = r
		g = s
		h = t
		i = d
		goto d
	}
	A = 412
	goto e
r:
	Y = Fn27948(m, 8815412, b+5)
	a = m.M
	if Y != 0 {
		goto c
	}
	if k == 0 {
		v = j
		w = d
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = d
		i = u
		goto d
	}
	A = 401
	goto e
q:
	X = Fn27948(m, 8685522, b+5)
	a = m.M
	if X != 0 {
		goto c
	}
	if l == 0 {
		v = j
		w = k
		x = d
		y = n
		z = o
		e = q
		f = r
		g = d
		h = t
		i = u
		goto d
	}
	A = 390
	goto e
p:
	W = Fn27948(m, 8445567, b+5)
	a = m.M
	if W != 0 {
		goto c
	}
	if n == 0 {
		v = j
		w = k
		x = l
		y = d
		z = o
		e = q
		f = d
		g = s
		h = t
		i = u
		goto d
	}
	A = 379
	goto e
t:
	C = 107 - E
	goto h
u:
	C = 109 - F
	goto h
a:
	return 0
g:
	if h != 0 {
		goto v
	}
w:
	if f == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != 0 {
		goto x
	}
	O = 9355702
y:
	am = Fn15927(m, f, O)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto i
	}
	p = 0
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	J = int32(uint32(ae)>>12) & 1
	goto o
v:
	K = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch ah {
	case 0:
		L = 9355702
	case 1:
		goto z
	default:
		p = K
		goto b
	}
A:
	ai = Fn15927(m, h, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		p = K
		goto b
	}
	goto w
z:
	L = 9100204
	goto A
i:
	if g == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = Fn15914(m, g, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto j
	}
	p = 0
	goto b
x:
	ak = Fn15109(m, N)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = ak
	goto y
j:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = Fn15936(m, i, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	p = 0
	goto b
}
func Fn19218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, I, b, C, e, d, k, l, n, o, p, q, r, s, t, u int32
	var J, K, L, N, O, P, Q, R, S, T, U, B, V, W, X, v int32
	var w, x, y, z, f, g, h, i, j, D, E, Y, Z, F, aa, ab int32
	var ac, ad, G, ae, af, H, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var A int32
	c = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		A = c
		goto c
	}
	if l1 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto f
	}
	e = l1
	d = C
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	s = c
	t = c
	u = c
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch J - 103 {
	case 0:
		goto j
	default:
		v = k
		w = l
		x = n
		y = o
		z = p
		f = q
		g = r
		h = s
		i = t
		j = u
	case 6:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	}
d:
	D = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		e = D
		d = E
		k = v
		l = w
		n = x
		o = y
		p = z
		q = f
		r = g
		s = h
		t = i
		u = j
		goto i
	}
	if h == 0 {
		goto g
	}
	Y = Fn15912(m, h, l0+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	A = 0
c:
	m.G0 = b + 16
	return A
f:
	A = 1
	goto c
b:
	v = k
	w = l
	x = n
	y = o
	z = p
	f = q
	g = r
	h = s
	i = t
	j = u
	goto d
e:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8965942, B, 8611639)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	goto c
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if O != 101 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if P != 115 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if Q != 116 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R != 95 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	switch S - 101 {
	case 0:
		goto n
	default:
		v = k
		w = l
		x = n
		y = o
		z = p
		f = q
		g = r
		h = s
		i = t
		j = u
		goto d
	case 9:
		goto o
	}
l:
	N = Fn27948(m, 8734849, d+1)
	a = m.M
	if N != 0 {
		goto b
	}
	if n == 0 {
		v = k
		w = l
		x = e
		y = o
		z = p
		f = q
		g = r
		h = e
		i = t
		j = u
		goto d
	}
	B = 182
	goto e
k:
	L = Fn27948(m, 8443726, d+1)
	a = m.M
	if L != 0 {
		goto b
	}
	if o == 0 {
		v = k
		w = l
		x = n
		y = e
		z = p
		f = q
		g = e
		h = s
		i = t
		j = u
		goto d
	}
	B = 171
	goto e
j:
	K = Fn27948(m, 8789406, d+1)
	a = m.M
	if K != 0 {
		goto b
	}
	if p == 0 {
		v = k
		w = l
		x = n
		y = o
		z = e
		f = e
		g = r
		h = s
		i = t
		j = u
		goto d
	}
	B = 160
	goto e
o:
	U = Fn27948(m, 8869169, d+6)
	a = m.M
	if U != 0 {
		goto b
	}
	if k == 0 {
		v = e
		w = l
		x = n
		y = o
		z = p
		f = q
		g = r
		h = s
		i = t
		j = e
		goto d
	}
	B = 224
	goto e
n:
	T = Fn27948(m, 8400518, d+6)
	a = m.M
	if T != 0 {
		goto b
	}
	if l == 0 {
		v = k
		w = e
		x = n
		y = o
		z = p
		f = q
		g = r
		h = s
		i = e
		j = u
		goto d
	}
	B = 213
	goto e
a:
	return 0
g:
	if i != 0 {
		goto p
	}
q:
	if j != 0 {
		goto r
	}
s:
	if g == 0 {
		goto h
	}
	am = Fn15912(m, g, l0+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
	A = 0
	goto c
p:
	F = 0
	aa = Fn15926(m, i, b+12, F, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		A = F
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, ac, 8983139, 236)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	goto q
r:
	H = 0
	ag = Fn15926(m, j, b+12, H, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		A = H
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, ai, 8983139, 246)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	goto s
h:
	if f == 0 {
		goto f
	}
	ao = Fn15912(m, f, l0+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	A = 0
	goto c
}
func Fn19977(m *base.Module, l0 int32) {
	a := m.M
	var h, b, s, t, u, i, j, k, v, d, l, w, x, y, z, n int32
	var o, A, e, B, C, D, E, F, G, H, I, J, K, p, c, L int32
	var N, O, P, Q, R, q, S, T, r, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, f, g, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _ = F, H, O, Q, S, Y, ae, ag, ao, aq, ay, aA
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	Fn19972(m, l0, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i - j
	if j < i {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if b == k {
		goto f
	}
	d = k
g:
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if l != b {
		d = l
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20232(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto c
	}
	m.T0[n].(func(*base.Module, int32))(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, _consts[133]))
	if ak != 0 {
		goto l
	}
m:
	as = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[as].(func(*base.Module, int32))(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
o:
	if f != 0 {
		goto p
	}
q:
	au = *(*int32)(unsafe.Add(a, _consts[133]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[aC].(func(*base.Module, int32))(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return
	}
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, _consts[132])) = v
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	if B != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
t:
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25702016
	G = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = G - D
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = I - 1
	goto u
j:
	c = p - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	L = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(c) < uint32(L) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(N) <= uint32(c) {
		goto d
	}
	O = 25702472
	P = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	Q = 25702020
	R = *(*int32)(unsafe.Add(a, _consts[141]))
	q = 1
	*(*int32)(unsafe.Add(a, _consts[141])) = R - q
	S = 25702476
	T = *(*int32)(unsafe.Add(a, _consts[142]))
	r = T + q
	*(*int32)(unsafe.Add(a, _consts[142])) = r
	U = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[144])) = base.B2i32(r < U)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto k
d:
	V = *(*int32)(unsafe.Add(a, _consts[135]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25702024
	Z = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = Z - W
	aa = *(*int32)(unsafe.Add(a, _consts[133]))
	if aa != 0 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25702016
	af = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = af - ac
	ag = 25702052
	ah = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ah - 1
	goto x
l:
	al = *(*int32)(unsafe.Add(a, _consts[135]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ar - 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[135]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25702016
	az = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = az - aw
	aA = 25702052
	aB = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aB - 1
	goto s
}
func Fn20233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, K, c, p, L, N, q, O, P, Q, d, r, R, s, t, S int32
	var T, U, u, V, v, W, e, f, h, w, X, x, Y, y, z, i int32
	var g, A, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, k int32
	var l, B, al, C, D, am, an, ao, ap, n, E, aq, ar, as, F, at int32
	var G, H, au, av, aw, I, ax, o, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, J int32
	var aS int64
	_, _, _, _, _, _, _, _, _, _ = T, ad, af, ao, ar, av, aC, aE, aM, aO
	b = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	if l0 == b {
		goto e
	}
	if l4 == 0 {
		e = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, p, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		f = b
		h = q
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if P == 0 {
		goto f
	}
g:
	d = 0
	r = Fn20102(m, l0, l1, d, d, d, l2, l3, l4, d, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		f = b
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, s, 10, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != u {
		e = u
		goto b
	}
	v = 0
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aS < 0 {
		e = v
		goto b
	}
	Fn20207(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = v
b:
	f = e
	h = 0
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if w != 2 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < x {
		goto k
	}
	C = w
l:
	if C&255 == 2 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+64))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, D, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E != 0 {
		goto o
	}
p:
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	if F != 0 {
		goto q
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if H != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	if I == 0 {
		goto d
	}
	m.T0[I].(func(*base.Module))(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto u
	}
v:
	aI = *(*int32)(unsafe.Add(a, _consts[133]))
	if aI != 0 {
		goto w
	}
x:
	aQ = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[aQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	J = h
y:
	m.G0 = c + 16
	return J
e:
	J = b
	goto y
a:
	return 0
f:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(Q)
	goto g
h:
	e = 1
	goto b
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if X == 0 {
		goto n
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = 0
	z = y
	i = Y
	g = y
	A = x
z:
	j = *(*int32)(unsafe.Add(a, uint32(i+g)))
	if j != 0 {
		goto A
	}
	k = i
	l = A
B:
	*(*int32)(unsafe.Add(a, uint32(k+g))) = 0
	B = z + 1
	if B < l {
		z = B
		i = k
		g = g + 4
		A = l
		goto z
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	C = al
	goto l
A:
	Z = *(*int32)(unsafe.Add(a, _consts[133]))
	if Z != 0 {
		goto C
	}
D:
	ah = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[ah].(func(*base.Module, int32))(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = ak
	l = aj
	goto B
C:
	aa = *(*int32)(unsafe.Add(a, _consts[135]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ag - 1
	goto D
o:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto p
q:
	m.T0[F].(func(*base.Module))(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto r
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	av = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, au, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, _consts[133]))
	if ay != 0 {
		goto E
	}
F:
	aG = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[aG].(func(*base.Module, int32))(m, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
E:
	az = *(*int32)(unsafe.Add(a, _consts[135]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25702016
	aD = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aD - aA
	aE = 25702052
	aF = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aF - 1
	goto F
w:
	aJ = *(*int32)(unsafe.Add(a, _consts[135]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25702016
	aN = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aN - aK
	aO = 25702052
	aP = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aP - 1
	goto x
}
func Fn20433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var A, h, B, i, C, b, D, c, E, o, F, G, H, I, J, p int32
	var K, L, N, q, r, O, P, Q, R, s, S, T, U, j, V, W int32
	var X, Y, Z, k, aa, ab, ac, l, ad, ae, af, ag, n, d, g, t int32
	var ah, ai, u int32
	var f, v, w, x, y, e, z int64
	_ = ab
	A = m.G0
	h = A - 80
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn19876(m, B, 68)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	b = h + 12
f:
	if l1 == 0 {
		goto g
	}
	p = l1
h:
	K = 139
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l7
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if l2 != 0 {
		g = l2
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[148]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
k:
	if n != 0 {
		d = n
		goto d
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ah != 0 {
		goto l
	}
	u = i
m:
	m.G0 = h + 80
	return u
a:
	return 0
e:
	b = i
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, D, 53)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn20442(m, H, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = I
	goto h
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(o)
	F = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(F)
	G = 180
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto o
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	g = d
	goto b
i:
	O = Fn19876(m, r, 56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto k
j:
	R = *(*int32)(unsafe.Add(a, _consts[149]))
	s = m.T0[R].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(T) <= 55 {
		goto p
	}
q:
	v = *(*int64)(unsafe.Add(a, _consts[151]))
	if v <= 0 {
		goto c
	}
	w = base.I64_extend_i32_s(s)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if v-w <= x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
c:
	U = *(*int32)(unsafe.Add(a, _consts[148]))
	j = m.T0[U].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == 0 {
		g = 0
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[136]))
	k = X + Z
	*(*int32)(unsafe.Add(a, _consts[136])) = k
	aa = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(aa) < uint32(k) {
		goto s
	}
t:
	ab = 25702052
	ac = *(*int32)(unsafe.Add(a, _consts[137]))
	l = ac + 1
	*(*int32)(unsafe.Add(a, _consts[137])) = l
	ad = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(ad) < uint32(l) {
		goto u
	}
v:
	d = j
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[150])) = 56
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	y = *(*int64)(unsafe.Add(a, _consts[155]))
	if y == 0 {
		goto c
	}
	if x < y-w {
		goto c
	}
	g = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[153])) = k
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[154])) = l
	goto v
l:
	Fn20320(m, t, b, base.B2i32(b != h+12))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 0
	goto m
}
func Fn20464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, x, b, o, y, z, A, B, C, p, D, c, E, i, F, G int32
	var H, q, I, J, K, j, e, r, L, N, s, O, t, P, Q, R int32
	var k, S, T, U, V, W, X, Y, l, Z, f, n, aa, ab, ac, ad int32
	var g, u, v, w, ae, af, ag, ah, ai, aj, ak, al int32
	var d int64
	_, _ = Q, ab
	h = 0
	x = m.G0
	b = x - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == h {
		goto f
	}
	c = o
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		goto b
	}
	if l1 != 0 {
		goto h
	}
	e = h
i:
	if l2 == 0 {
		f = h
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	L = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = L + N
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(O)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 80
	if t < s {
		goto j
	}
	Q = Fn20461(m, b+116, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	S = *(*int32)(unsafe.Add(a, uint32(k)+228))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+228)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = U | V&32784
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W <= 0 {
		goto k
	}
l:
	f = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aa <= n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = ad + n*20
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
n:
	v = 1
	w = v << (uint(e) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(int64(w) | int64(ae))
	if e == v {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+e<<4)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(int64(aj) | int64(w))
b:
	if l2 != 0 {
		goto o
	}
d:
	m.G0 = b + 144
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+80)))
	if A&8 != 0 {
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	C = B | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(C)
e:
	p = Fn20048(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
a:
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+180)))
	j = K
q:
	if j == 1 {
		goto b
	}
	e = j
	goto i
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+181)))
	if G != 0 {
		goto r
	}
	q = Fn20480(m, i, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= q {
		j = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn19917(m, l0, 9029876, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	Fn19917(m, l0, 8801117, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn19917(m, l0, 9242617, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	goto c
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	Fn20479(m, l0, l2, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = l
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if X <= 0 {
		goto s
	}
	goto l
m:
	ab = Fn20060(m, c, 5, e, f, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, ak, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, g, H, a8, a9, h, ai, ba, aj, bb, bc, bd, d, I, be, bf int32
	var v, w, b, bg, x, bh, ak, J, al, K, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, am, by, L, bz, bA, n int32
	var an, y, ao, bB, bC, ap, N, bD, bE, k, e, o, bF, aq, ar, as int32
	var z, at, O, au, av, bG, bH, aw, ax, ay, P, Q, az, aA, aB, aC int32
	var p, q, i, bI, R, bJ, bK, c, bL, A, bM, aD, S, aE, T, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aF int32
	var b3, U, b4, b5, r, aG, V, W, X, Y, aH, Z, b6, aI, aa, b7 int32
	var b8, l, f, s, b9, aJ, aK, aL, B, aM, ab, aN, aO, ca, cb, aP int32
	var aQ, aR, ac, ad, aS, aT, aU, aV, t, u, j, cc, aW, aX, cd, ae int32
	var C, aY, ce, aZ, cf, D, af, ag, cg, ch, ci, E, a0, F, a1, a2 int32
	var a3, ah, cj, ck, cl, a4, cm, cn, a5, co, cp, cq, a6, cr, cs int32
	var G int64
	a7 = m.G0
	g = a7 - 48
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if a8 != 0 {
		goto o
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(a9) {
		goto o
	}
	h = l2
A:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if ai != 0 {
		h = ai
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aj
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aj < bc {
		goto B
	}
C:
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+40)) = uint16(cs)
o:
	m.G0 = g + 48
	return
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = bd
	I = 0
D:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = be | bf&98
	v = I << 4
	w = *(*int32)(unsafe.Add(a, uint32(ba+8+v)))
	b = w
c:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = bg
E:
	switch x - 139 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto i
	case 29:
		goto G
	case 31:
		goto H
	case 33:
		goto I
	case 38:
		goto p
	case 39:
		goto J
	default:
	}
	if x == 36 {
		goto K
	}
i:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if bw&1056 != 0 {
		goto L
	}
	if x == 176 {
		goto M
	}
N:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	L = by
q:
	n = base.I32_extend8_s(L)
r:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(n)
	an = 0
	if n <= 64 {
		goto O
	}
	V = h
	W = an
	X = n
P:
	if X == 65 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if base.B2i32(Y == 0)&base.B2i32(V == h) != 0 {
		goto d
	}
	if Y != 0 {
		goto Q
	}
	ae = W
	C = X
R:
	aY = 65
	if ae&1&base.B2i32(C&255 == 66) != 0 {
		D = aY
		goto j
	}
	ce = base.B2i32(base.I32_extend8_s(C) < 67)
	if ae&2 != 0 {
		goto S
	}
	aZ = 1
T:
	if aZ == 0 {
		D = aY
		goto j
	}
	if base.I32_extend8_s(C) < 67 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cf != 36 {
		goto d
	}
	D = 70
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(D)
d:
	af = 0
	ag = Fn20697(m, g+8, w, af, af, af)
	a = m.M
	if ag != 0 {
		goto U
	}
V:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	switch ci - 65 {
	case 0:
		E = 1
		goto e
	case 1:
		goto W
	case 2, 5:
		F = 9075674
		goto k
	case 3:
		goto X
	case 4:
		goto Y
	default:
	}
l:
	a5 = Fn20086(m, l0, w)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto m
	}
	if a5 != 0 {
		goto Z
	}
s:
	a6 = I + 1
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if a6 < cr {
		d = d + 12
		I = a6
		goto D
	}
	goto C
K:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = Fn20414(m, bz, 0)
	a = m.M
	n = base.I32_extend8_s(bA)
	goto r
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	b = bv
	goto c
I:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bt != 88 {
		goto i
	}
	goto p
J:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	br = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br<<4+8)))
	b = bs
	goto c
F:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	b = bn
	goto c
t:
	al = 68
	K = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if K < 0 {
		L = al
		goto q
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(J)+34)))
	if bi <= K {
		L = al
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+K*12)+5)))
	n = base.I32_extend8_s(bk)
	goto r
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == 0 {
		goto i
	}
	J = ak
	goto t
G:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = bh
	goto t
L:
	bx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = bx
	goto c
M:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if am != 176 {
		x = am
		goto E
	}
	goto N
O:
	y = h
	ao = an
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if bB == 0 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(bC+v)+8))
	N = 0
	bD = m.G0
	m.G0 = bD - 32
	bE = m.G0
	if bE < N {
		goto ac
	}
	if ap == 0 {
		goto ad
	}
	k = ap
	e = N
	o = N
u:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bF - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto ae
	default:
	case 76:
		goto af
	case 78, 137, 143:
		goto ag
	case 82:
		goto ah
	case 86:
		p = e
		q = o
		goto f
	case 119:
		goto ai
	case 121, 133, 136:
		goto aj
	case 122:
		goto ak
	}
	p = e
	q = 1
f:
	i = p | q
a:
	bI = m.G0
	m.G0 = bI + 32
	R = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+v)+8))
	c = bK
g:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = bL
al:
	switch A - 139 {
	case 0:
		goto am
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto n
	case 29:
		goto an
	case 31:
		goto ao
	case 33:
		goto ap
	case 38:
		goto v
	case 39:
		goto aq
	default:
	}
	if A == 36 {
		goto ar
	}
n:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if b1&1056 != 0 {
		goto as
	}
	if A == 176 {
		goto at
	}
au:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	U = b3
w:
	r = base.I32_extend8_s(U)
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(r)
	aG = ao | i
	if r < 65 {
		y = R
		ao = aG
		goto aa
	}
	V = R
	W = aG
	X = r
	goto P
ab:
	D = l3
	goto j
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	i = 0
	goto a
aj:
	i = e | 7
	goto a
af:
	i = e | 6
	goto a
ai:
	i = e | 4
	goto a
ah:
	i = e | 2
	goto a
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aC != 0 {
		k = aC
		goto u
	}
	p = e
	q = o
	goto f
ak:
	z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 2 <= at {
		goto av
	}
	P = o
	Q = at
aw:
	if Q&1 == 0 {
		p = e
		q = P
		goto f
	}
	az = e | P
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(z+Q<<4-8)))
	if aB != 0 {
		k = aB
		e = az
		o = aA
		goto u
	}
	p = az
	q = aA
	goto f
ae:
	aq = Fn20571(m, k)
	a = m.M
	if aq == 66 {
		goto ax
	}
	ar = 7
ay:
	if 66 < aq {
		goto az
	}
	as = ar
aA:
	i = as | e
	goto a
ax:
	ar = 6
	goto ay
az:
	as = 5
	goto aA
av:
	O = z + 24
	au = o
	av = 1
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	bH = Fn20696(m, bG)
	a = m.M
	aw = bH | au
	ax = av + 2
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax < ay {
		O = O + 32
		au = aw
		av = ax
		goto aB
	}
	P = aw
	Q = ay
	goto aw
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = Fn20414(m, b4, 0)
	a = m.M
	r = base.I32_extend8_s(b5)
	goto x
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	c = b0
	goto g
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bY != 88 {
		goto n
	}
	goto v
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW<<4+8)))
	c = bX
	goto g
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	c = bS
	goto g
y:
	aE = 68
	T = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if T < 0 {
		U = aE
		goto w
	}
	bN = int32(*(*int16)(unsafe.Add(a, uint32(S)+34)))
	if bN <= T {
		U = aE
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+T*12)+5)))
	r = base.I32_extend8_s(bP)
	goto x
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aD == 0 {
		goto n
	}
	S = aD
	goto y
an:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = bM
	goto y
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = b2
	goto g
at:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aF != 176 {
		A = aF
		goto al
	}
	goto au
Q:
	aH = W
	Z = Y
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b6+v)+8))
	aa = 0
	b7 = m.G0
	m.G0 = b7 - 32
	b8 = m.G0
	if b8 < aa {
		goto aD
	}
	if aI == 0 {
		goto aE
	}
	l = aI
	f = aa
	s = aa
z:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch b9 - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto aF
	default:
	case 76:
		goto aG
	case 78, 137, 143:
		goto aH
	case 82:
		goto aI
	case 86:
		t = f
		u = s
		goto h
	case 119:
		goto aJ
	case 121, 133, 136:
		goto aK
	case 122:
		goto aL
	}
	t = f
	u = 1
h:
	j = t | u
b:
	cc = m.G0
	m.G0 = cc + 32
	aW = j | aH
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if aX != 0 {
		aH = aW
		Z = aX
		goto aC
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ae = aW
	C = cd
	goto R
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	j = 0
	goto b
aK:
	j = f | 7
	goto b
aG:
	j = f | 6
	goto b
aJ:
	j = f | 4
	goto b
aI:
	j = f | 2
	goto b
aH:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aV != 0 {
		l = aV
		goto z
	}
	t = f
	u = s
	goto h
aL:
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 2 <= aM {
		goto aM
	}
	ac = s
	ad = aM
aN:
	if ad&1 == 0 {
		t = f
		u = ac
		goto h
	}
	aS = f | ac
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(B+ad<<4-8)))
	if aU != 0 {
		l = aU
		f = aS
		s = aT
		goto z
	}
	t = aS
	u = aT
	goto h
aF:
	aJ = Fn20571(m, l)
	a = m.M
	if aJ == 66 {
		goto aO
	}
	aK = 7
aP:
	if 66 < aJ {
		goto aQ
	}
	aL = aK
aR:
	j = aL | f
	goto b
aO:
	aK = 6
	goto aP
aQ:
	aL = 5
	goto aR
aM:
	ab = B + 24
	aN = s
	aO = 1
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	cb = Fn20696(m, ca)
	a = m.M
	aP = cb | aN
	aQ = aO + 2
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ < aR {
		ab = ab + 32
		aN = aP
		aO = aQ
		goto aS
	}
	ac = aP
	ad = aR
	goto aN
S:
	aZ = ce
	goto T
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = Fn27955(m, F)
	a = m.M
	a3 = Fn27955(m, a1)
	a = m.M
	ah = Fn20237(m, H, a1, base.I64_extend_i32_u(a2)+base.I64_extend_i32_u(a3)+2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	cl = ck & 65019
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cl)
	if ah == 0 {
		goto l
	}
	a4 = a2 + 1
	if a4 != 0 {
		goto aT
	}
aU:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	cn = cm | 4
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cn)
	goto l
U:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ch = Fn20414(m, ag, 0)
	a = m.M
	if cg == ch {
		F = ag
		goto k
	}
	goto V
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[156])))
	if a0 == 0 {
		goto l
	}
	F = a0
	goto k
W:
	E = 5
	goto e
Y:
	E = 4
	goto e
X:
	E = 2
	goto e
m:
	return
aT:
	base.MemoryCopy(m, ah+a3+1, F, a4)
	goto aU
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn20509(m, H, d, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto m
	}
	goto s
	goto s
}
func Fn20683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, j, k, l, n, o, p, q, d, e, B, b, c, C, D, r int32
	var E, F, f, s, x, G, H, g, t, y, I, J, h, u, z, K int32
	var L, i, v, A, N, O int32
	w = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == w {
		goto e
	}
	if j&223 != 83 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k == 0 {
		goto g
	}
	if k&223 != 81 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l == 0 {
		goto i
	}
	if l&223 != 76 {
		goto j
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if n == 0 {
		goto k
	}
	if n&223 != 73 {
		goto l
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o == 0 {
		goto m
	}
	if o&223 != 84 {
		goto n
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if p == 0 {
		goto o
	}
	if p&223 != 69 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if q == 0 {
		goto q
	}
	if q == 95 {
		goto r
	}
	d = 9004821
	e = q + 23762144
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = d
	c = B
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[157]))))
	if c != D {
		goto c
	}
r:
	r = 7
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn27948(m, E+r, 8598267)
	a = m.M
	if F == 0 {
		goto s
	}
	i = r
t:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[158]))))
	if v == A {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[157]))))
	if N != O {
		goto c
	}
v:
	i = i + 1
	goto t
c:
	return w
e:
	b = 9004815
	c = 0
	goto a
f:
	d = 9004815
	e = j + 23762144
	goto b
g:
	b = 9004816
	c = 0
	goto a
h:
	d = 9004816
	e = k + 23762144
	goto b
i:
	b = 9004817
	c = 0
	goto a
j:
	d = 9004817
	e = l + 23762144
	goto b
k:
	b = 9004818
	c = 0
	goto a
l:
	d = 9004818
	e = n + 23762144
	goto b
m:
	b = 9004819
	c = 0
	goto a
n:
	d = 9004819
	e = o + 23762144
	goto b
o:
	b = 9004820
	c = 0
	goto a
p:
	d = 9004820
	e = p + 23762144
	goto b
q:
	b = 9004821
	c = 0
	goto a
s:
	f = r
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))))
	if s == x {
		goto x
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[157]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[157]))))
	if G != H {
		goto y
	}
z:
	f = f + 1
	goto w
y:
	if l2 == 0 {
		goto c
	}
	g = 7
A:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
	if t == y {
		goto B
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[157]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[157]))))
	if I == J {
		goto d
	}
	h = 7
C:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))))
	if u == z {
		goto D
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[157]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[157]))))
	if K != L {
		goto c
	}
E:
	h = h + 1
	goto C
x:
	if s != 0 {
		goto z
	}
	return 1
d:
	g = g + 1
	goto A
B:
	if t != 0 {
		goto d
	}
	return 1
D:
	if u != 0 {
		goto E
	}
	return 1
u:
	if v != 0 {
		goto v
	}
	return 1
}
func Fn20778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, z, b, P, p, Q, R, S, q, i, T, U, d, A, B, V int32
	var j, k, l, W, X, Y, r, s, C, D, t, E, F, Z, G, H int32
	var I, n, u, aa, v, o, ab, w, J, K, L, ac, N, ad, O, x int32
	var ae, h, af, c, ag, ah, ai, y, aj, ak int32
	var e, f int64
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, z, 53)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(p)
	Q = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(Q)
	R = 176
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	if l3 < p {
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if S == l3&65535 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = q + l3*12
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&32 == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	if 4 <= uint32(l3) {
		goto i
	}
	C = g
	D = g
j:
	t = D*12 + q + 10
	E = C
	F = l3 & 3
k:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	G = 1
	H = int32(uint32(Z^-1)>>5)&G + E
	I = F - G
	if I != 0 {
		t = t + 12
		E = H
		F = I
		goto k
	}
	n = H
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	if u&32 == 0 {
		goto l
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	v = aa + (l3 - n)
	o = u
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 + base.I32_extend16_s(v) + 1
	if o&512 != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)+8))
	O = *(*int32)(unsafe.Add(a, uint32(ad)))
	if O == 0 {
		goto a
	}
	x = O
n:
	ae = Fn27955(m, x)
	a = m.M
	h = ae & 1073741823
	if h == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, af, base.I64_extend_i32_u(h+53))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	ah = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(ah)
	ai = 114
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ai)
	y = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if h != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8704
	return c
b:
	return 0
f:
	return 0
a:
	return b
c:
	ak = 68
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto a
g:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	v = l3
	o = U
	goto e
h:
	n = g
	goto d
i:
	d = q + 46
	A = g
	B = g
q:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d-36))))
	j = -1
	k = 5
	l = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d-24))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d-12))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	r = int32(uint32(V^j)>>(uint(k)%32))&l + A + int32(uint32(W^j)>>(uint(k)%32))&l + int32(uint32(X^j)>>(uint(k)%32))&l + int32(uint32(Y^j)>>(uint(k)%32))&l
	s = B + 4
	if l3&32764 != s {
		d = d + 48
		A = r
		B = s
		goto q
	}
	if l3&3 == 0 {
		n = r
		goto d
	}
	C = r
	D = s
	goto j
l:
	v = n
	o = u
	goto e
m:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	J = Fn27955(m, w)
	a = m.M
	K = J + w
	if o&4 != 0 {
		goto r
	}
	N = K
s:
	x = N + 1
	goto n
r:
	L = 1
	ac = Fn27955(m, K+L)
	a = m.M
	N = ac + w + J + L
	goto s
o:
	base.MemoryCopy(m, y, x, h)
	goto p
}
func Fn21121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, p, l, G, q, H, am, an, ao, w, I, ap, aq, ar, J, as int32
	var x, r, g, h, f, i, y, j, K, k, L, N, s, at, O, t int32
	var b, z, au, A, av, aw, ax, P, Q, B, c, R, S, T, d, C int32
	var U, V, W, D, X, n, Y, u, Z, E, aa, ab, F, v, ac, ad int32
	var ae, af, ag, ah, ay, ai, e, az, aj, aA, aB, aC int32
	var aD, aE, ak, o, aF, aG, aH int64
	al = m.G0
	p = al - 16
	m.G0 = p
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = int64(*(*int32)(unsafe.Add(a, uint32(G)+8)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ak+base.I64_extend_i32_s(q) <= aE {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn21140(m, aB, l1, l, l0+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
b:
	m.G0 = p + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 2 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(q) <= uint32(w) {
		goto e
	}
	if w != 0 {
		goto i
	}
	I = 64
j:
	o = base.I64_extend_i32_s(I)
k:
	if uint64(o) < uint64(base.I64_extend_i32_u(q)) {
		o = o << 1
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = Fn19861(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		goto f
	}
	J = Fn19865(m, ap, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if J == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(o)
e:
	x = an + base.I32_wrap_i64(ak)
	r = x + q
	g = x
	h = 0
	f = x
	i = 0
c:
	y = l + 4 + h<<2
	j = h
l:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if i <= K {
		goto m
	}
	aj = j + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != aA {
		y = y + 4
		j = aj
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = 7
	goto b
i:
	I = w
	goto j
d:
	return
m:
	if uint32(r) <= uint32(g) {
		b = g
		z = 0
		goto g
	}
	k = g
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = base.B2i32(L == 1)
	if L == 1 {
		b = k
		z = N
		goto g
	}
	if uint32(k) < uint32(r) {
		goto o
	}
	t = k
p:
	if uint32(t) < uint32(r) {
		k = t
		goto n
	}
	b = t
	z = N
g:
	if i == K {
		goto q
	}
r:
	if z == 0 {
		goto s
	}
	P = b + 2
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	B = Q & 255
	if 0 <= Q {
		g = P
		h = j
		f = b
		i = B
		goto c
	}
	c = b + 1
	R = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	S = R & 255
	if 0 <= R {
		goto t
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= T {
		goto u
	}
	d = p + 8
	C = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= C {
		goto v
	}
	U = 255
	V = C & U
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	D = W & U
	if 0 <= W {
		goto w
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	n = (X&127 | V<<14) & 2080895
	if 0 <= X {
		goto x
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	u = (D<<14 | Y&127) & 2080895
	if 0 <= Y {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = Z | n<<14
	aa = base.I32_extend8_s(Z)
	if 0 <= aa {
		goto z
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	F = ab&255 | u<<14
	v = u | n<<7
	if 0 <= ab {
		goto A
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ad = ac&255 | E<<14
	if 0 <= ac {
		goto B
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = af&255 | F<<14
	ah = ad & 2080895
	if 0 <= af {
		goto C
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag<<8&532709120|(ay|ah<<(uint(ai)%32))) | base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|v<<4)<<32
	e = 9
a:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = e + c
	h = j
	f = b
	i = az & 2147483647
	goto c
o:
	s = k
D:
	at = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if at < 0 {
		goto E
	}
F:
	t = s + 1
	goto p
E:
	O = s + 1
	if uint32(O) < uint32(r) {
		s = O
		goto D
	}
	goto F
q:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au == 1 {
		goto G
	}
	A = b - f
	if A != 0 {
		goto H
	}
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax + A
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - f
	goto b
H:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, av+aw, f, A)
	goto I
s:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	goto b
t:
	g = b + 3
	h = j
	f = b
	i = B<<7&16256 | S
	goto c
u:
	g = b + 4
	h = j
	f = b
	i = S<<7&16256 | B<<14&2080768 | T
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C) & 255
	e = 1
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(V<<7&16256 | D)
	e = 2
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(n | D<<7&16256)
	e = 3
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u | n<<7)
	e = 4
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|u<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	e = 5
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	e = 6
	goto a
B:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad&-266354561|F<<(uint(ae)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
	e = ae
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag&-266354561|ah<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
	e = 8
	goto a
}
func Fn21185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, y, am, an, P, ao, ap, l, aq, n, ar, o, b, p, z int32
	var Q, q, A, R, S, T, U, V, e, f, B, r, g, s, d, W int32
	var X, Y, h, C, D, Z, aa, E, t, as, u, F, G, H, ab, ac int32
	var ad, ae, af, i, v, ag, c, at, au, ah, ai, I, J, K, av, aj int32
	var w, ak, L, al, j, k, x int32
	_, _ = as, au
	N = l2
	O = 0
	y = Fn27955(m, l1)
	a = m.M
	if y <= O {
		x = O
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	P = 7
	ao = Fn19861(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	if ao != 0 {
		x = P
		goto b
	}
	l = Fn19865(m, an, base.I64_extend_i32_u((y+am)<<2))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	if l == 0 {
		x = P
		goto b
	}
	n = l1 + y
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = l1
	b = ar
h:
	p = o + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(z) < 192 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[161]))))
	if uint32(n) <= uint32(p) {
		e = Q
		f = p
		goto f
	}
	q = p
	A = Q
	R = n - 1 - o
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if S&192 != 128 {
		e = A
		f = q
		goto f
	}
	T = S&63 | A<<6
	U = 1
	V = R - U
	if V != 0 {
		q = q + U
		A = T
		R = V
		goto j
	}
	e = T
	f = n
f:
	B = 65533
	if e&-2 == 65534 {
		s = f
		d = B
		goto c
	}
	if uint32(e) < 128 {
		s = f
		d = B
		goto c
	}
	if e&-2048 == 55296 {
		s = f
		d = B
		goto c
	}
	r = f
	g = e
k:
	if uint32(g) <= 127 {
		goto l
	}
	if 1048575 < uint32(g) {
		goto m
	}
	s = r
	d = g
c:
	W = int32(uint32(d)>>15) & 131070
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[162]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[163]))))
	if uint32(X) <= uint32(Y) {
		goto n
	}
	h = d & 65535
	C = Y
	D = X
	Z = -1
o:
	aa = C + D
	E = int32(uint32(aa) >> 1)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa&-2)+uint32(_consts[164]))))
	as = base.B2i32(uint32(h) < uint32(t))
	if uint32(h) < uint32(t) {
		goto p
	}
	u = E
q:
	if uint32(h) < uint32(t) {
		goto r
	}
	F = D
s:
	if uint32(h) < uint32(t) {
		goto t
	}
	G = E + 1
u:
	if G < F {
		C = G
		D = F
		Z = u
		goto o
	}
	H = 0
	if u < H {
		i = H
		goto a
	}
	ab = u << 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[165]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[164]))))
	if uint32(int32(uint32(ac)>>5)+ad) <= uint32(h) {
		i = H
		goto a
	}
	ae = ac & 31
	if ae != 30 {
		i = ae
		goto a
	}
	if (d-ad)&1 != 0 {
		goto v
	}
	af = 9
w:
	i = af
a:
	v = s
	ag = i
	c = d
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ag+(l0+148)))))
	if N == at {
		j = v
		k = b
		goto d
	}
	if 4294967246 <= uint32(c-818) {
		goto y
	}
z:
	I = 0
	if b <= I {
		w = I
		goto g
	}
	J = l
	K = I
A:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(c) < uint32(av) {
		w = K
		goto g
	}
	aj = K + 1
	if b != aj {
		J = J + 4
		K = aj
		goto A
	}
	w = b
g:
	ak = 2
	L = l + w<<(uint(ak)%32)
	al = (b - w) << (uint(ak) % 32)
	if al != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	j = v
	k = b + 1
d:
	if uint32(j) < uint32(n) {
		o = j
		b = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l
	x = 0
b:
	return x
e:
	return 0
m:
	v = r
	ag = 0
	c = g
	goto x
i:
	r = p
	g = z
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(N)
	j = r
	k = b
	goto d
n:
	i = 0
	goto a
p:
	u = Z
	goto q
r:
	F = E
	goto s
t:
	G = C
	goto u
v:
	af = 5
	goto w
y:
	au = base.B2i32(uint32(c) < 800)
	if uint32(c) < 800 {
		goto D
	}
	ah = 221688
E:
	if uint32(c) < 800 {
		goto F
	}
	ai = -800
G:
	if int32(uint32(ah)>>(uint(c+ai)%32))&1 != 0 {
		j = v
		k = b
		goto d
	}
	goto z
D:
	ah = 134389727
	goto E
F:
	ai = -768
	goto G
B:
	base.MemoryCopy(m, L+4, L, al)
	goto C
}
func Fn21349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, f, u, i, v, e, w, x, j, y, z, A, B int32
	var C, c, D, E, F, G, g, H, k, I, J, K, L, N, O, l int32
	var h, P, n, Q, R, S, T, U, V, W, o, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, q, af, ag, d int32
	r = m.G0
	b = r - 336
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&1 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(u)
	i = 7
	v = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if v != -1 {
		d = i
		goto a
	}
	e = Fn21340(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if C != 5 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = Fn12004(m, D, c+32, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == -1 {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+237)))
	O = N | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+237)) = uint8(O)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+178)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(l)+130)) = uint8(h)
	if l1 == h {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if P&8 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if n != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S <= 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+176)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = W
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	if T == 5 {
		goto n
	}
	o = 9065784
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn21452(m, l1, l0, 9005928, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Y&8 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto p
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab <= 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+178)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 130
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn21452(m, l1, l0, 9240123, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(q)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	ag = af | q
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ag)
q:
	d = 0
a:
	m.G0 = b + 336
	return d
i:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(t)
	goto q
b:
	return 0
j:
	if l1 == 0 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if x&8 == 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 0 < y {
		goto g
	}
	d = e
	goto a
r:
	d = e
	goto a
s:
	d = e
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn21452(m, l1, l0, 8959540, b - -64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = e
	goto a
t:
	d = e
	goto a
h:
	if l1 == 0 {
		goto c
	}
	goto d
k:
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	if g == 6 {
		goto h
	}
	if g == 26 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if H&8 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if k != 0 {
		goto u
	}
v:
	J = Fn22116(m, g, b+80, 256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 84
	Fn21450(m, l1, 8571104, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = g
	d = i
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I <= 0 {
		goto e
	}
	goto v
l:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Q <= 0 {
		goto d
	}
	goto m
n:
	o = 9126530
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, ah, b, N, ai, aj, ak, j, al, q, r, O, P, am, an, s int32
	var e, f, ao, ap, Q, t, aq, c, ar, k, as, R, at, au, av, aw int32
	var ax, S, l, T, ay, az, aA, aB, aC, n, aD, U, aE, aF, g, u int32
	var v, V, W, w, X, aG, h, x, Y, y, z, A, B, Z, aH, aI int32
	var aJ, aa, C, D, o, ab, E, F, G, aK, aL, aM, i, aN, ac, aO int32
	var H, ad, ae, aP, I, J, aQ, aR, p, aS, aT, aU, aV, d, aW, aX int32
	var aY, af, K, aZ, ag int32
	_, _ = aB, aU
	L = 0
	ah = m.G0
	b = ah - 176
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if N != 0 {
		goto j
	}
	ag = L
k:
	m.G0 = b + 176
	return ag
j:
	Fn21431(m, l0, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if aj == 0 {
		goto l
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = am | 4096
	an = *(*int32)(unsafe.Add(a, _consts[166]))
	s = N
n:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	ap = ao&252 | int32(uint32(l1)>>5)&2
	*(*uint8)(unsafe.Add(a, uint32(f)+1024)) = uint8(ap)
	Q = 0
	if e == Q {
		d = Q
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		d = t
		goto b
	}
	if t != 45 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aq != 0 {
		goto e
	}
	u = 0
	v = an
o:
	V = 0
	if v == V {
		d = V
		goto b
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(W)
	w = b + 32
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 5000
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
p:
	X = Fn21414(m, b+32, v, b+31)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if X != 0 {
		p = X
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = 9157781
	Y = 11
	if h == 0 {
		goto q
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y == 0 {
		goto r
	}
	z = h + 1
	A = x
	B = Y
	Z = y
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[167]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[167]))))
	if aH != aJ {
		goto t
	}
	aa = 1
	C = A + aa
	D = B - aa
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if o == 0 {
		E = C
		F = o
		G = D
		goto g
	}
	ab = 1
	if B != ab {
		z = z + ab
		A = C
		B = D
		Z = o
		goto s
	}
	E = C
	F = o
	G = D
g:
	if G == 0 {
		goto u
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[167]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[167]))))
	i = base.B2i32(aK == aM)
d:
	if i != 0 {
		goto v
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = 0
	J = Fn21416(m, l0, f, aP, I, I, base.B2i32(i != I)|(l1&8|6))
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J != 0 {
		p = J
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if aR&1 == 0 {
		goto p
	}
	p = J
f:
	Fn21905(m, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn21417(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		d = p
		goto b
	}
	aU = Fn27885(m, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = p
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = aW | 4096
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	aY = aX | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1024)) = uint8(aY)
	if d != 0 {
		K = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if af != 0 {
		s = af
		goto n
	}
	K = 0
h:
	Fn21433(m, l0, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		ag = K
		goto k
	}
a:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = 0
	K = 27
	goto h
l:
	ak = *(*int32)(unsafe.Add(a, _consts[168]))
	j = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, 1, 1032)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto x
	}
	q = L
y:
	r = q + j
	O = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	P = q + 16
	if P != 1008 {
		q = P
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(j)+1008)) = 9223372036854775807
	goto m
e:
	c = Fn27895(m, e, 8990680)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if av < 0 {
		goto A
	}
	ax = Fn27882(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax == 0 {
		l = S
		goto i
	}
	Fn27883(m, c)
	a = m.M
	l = S
i:
	if l < 0 {
		goto B
	}
	T = l
C:
	ay = Fn12035(m, T, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		g = c
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA&61440 != 16384 {
		g = c
		goto c
	}
	aB = Fn27885(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aD&8 == n {
		g = n
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if U != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn21450(m, l0, 9281131, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = n
c:
	u = g
	v = g
	goto o
z:
	k = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == k {
		d = k
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if R != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21450(m, l0, 9280136, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = k
	goto b
F:
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if at <= 0 {
		d = k
		goto b
	}
	goto G
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = aw
	goto i
B:
	*(*int32)(unsafe.Add(a, _consts[127])) = 8
	T = -1
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aE <= 0 {
		g = n
		goto c
	}
	goto E
q:
	i = base.B2i32(h|x == 0) & 1
	goto d
r:
	E = x
	F = y
	G = Y
	goto g
t:
	i = 0
	goto d
u:
	i = 1
	goto d
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN + 11
	ac = b + 24
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	H = aO
H:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(ad != 32)&base.B2i32(ad != 9) != 0 {
		goto w
	}
	ae = H + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	H = ae
	goto H
}
func Fn22238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, U, e, y, z, n, A, V, W, X, o, Y, b, h, B, C int32
	var D, i, Z, k, aa, E, F, G, ab, p, H, ac, f, g, c, I int32
	var q, ad, J, ae, K, d, l, af, ag, r, L, ah, s, ai, N, aj int32
	var t, ak, O, al, P, u, am, j, Q, v, an, R, S, w, T, ao int32
	var ap, aq int32
	_, _ = aa, an
	x = 0
	if l2 == x {
		goto b
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U-e <= 0 {
		goto f
	}
	o = x
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	b = l2
	h = e
	B = 1
h:
	C = b + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		w = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(i-3) <= 4294967291 {
		goto i
	}
	k = Fn27955(m, D)
	a = m.M
	aa = base.B2i32(i <= 0)
	if i <= 0 {
		goto j
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if G != 0 {
		goto k
	}
	p = F
l:
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if H == 0 {
		f = p
		g = F
		goto d
	}
	ac = Fn27955(m, H)
	a = m.M
	f = p
	g = ac
d:
	c = Y + h*28
	I = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if q != 0 {
		goto m
	}
n:
	if i <= 0 {
		goto o
	}
	J = 1
p:
	K = J
	d = 0
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	l = Fn22183(m, l0, f+k+g+d+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto r
	}
	if k != 0 {
		goto s
	}
t:
	r = l + k
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if L < ah {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	P = r
v:
	u = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	base.MemoryCopy(m, u, am, d)
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(u+d))) = uint8(j)
	Q = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = Q
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(j < v)
	if j < v {
		goto w
	}
	R = j
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if j < v {
		goto y
	}
	S = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	w = Q
c:
	T = B - 1
	if T != 0 {
		b = b + 28
		h = w
		B = T
		goto h
	}
	Fn22180(m, l0, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	return 0
r:
	Fn22176(m, l0, 8397300)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn22180(m, l0, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 1
f:
	if e^2147483647 != 0 {
		goto A
	}
B:
	Fn22176(m, l0, 8533458)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 1
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = n
	X = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = X | 16384
	o = y
	goto g
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	z = e + 1
	if 2147483639 <= z {
		goto D
	}
	n = z&-8 + 8
E:
	A = Fn22184(m, l0, y, e, n-e, 28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		goto C
	}
	goto B
D:
	n = 2147483647
	goto E
a:
	return 0
i:
	Fn22176(m, l0, 8844839)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = h
	goto c
j:
	E = 0
	f = E
	g = E
	goto d
k:
	ab = Fn27955(m, G)
	a = m.M
	p = ab
	goto l
F:
	ae = Fn27955(m, q)
	a = m.M
	K = i
	d = ae
	goto q
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		goto F
	}
	goto n
o:
	J = -1
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, l, ag, k)
	goto t
u:
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if f != 0 {
		goto G
	}
H:
	N = s + f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aj)
	t = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	if g != 0 {
		goto I
	}
J:
	O = t + g
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(al)
	P = O
	goto v
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	base.MemoryCopy(m, s, ai, f)
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+24)))
	base.MemoryCopy(m, t, ak, g)
	goto J
w:
	R = d
	goto x
y:
	S = 0
	goto z
}
func Fn22317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, b, s, K, L, l, t, N, d, g, O, n, c, o, P int32
	var Q, R, p, h, q, S, T, U, u, v, V, w, x, W, i, y int32
	var f, r, j, X, k, z, A, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, B, C, D, aj, ak, al, am, an, ao, ap, aq, E, F, ar int32
	var as, e, at, au, G, av, aw, ax, ay, H, az int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s < K {
		goto f
	}
	e = b
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= au {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(av) < uint32(aw-1) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ay
b:
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	H = 1
j:
	az = m.G0
	m.G0 = az + 32
	return H
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	l = b + 112
	t = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = N
	g = s
k:
	if d != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if O <= 0 {
		goto c
	}
	n = 0
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0+248+n<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(P) < uint32(L-1) {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = base.I32_rem_u_s(R, p)
	if h == 0 {
		i = p
		goto d
	}
	if h < p {
		goto n
	}
o:
	i = h
d:
	if 0 < i {
		goto p
	}
q:
	D = n + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D < aj {
		n = D
		goto l
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, g, d, ak-d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if an != ap-d {
		goto r
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = g + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F < ar {
		d = E
		g = F
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	e = as
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = Q
	goto d
n:
	q = h
s:
	S = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(S+q<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = U + u - 1
	V = base.I32_rem_s(v, u)
	w = (v - V) << 2
	if w != 0 {
		goto t
	}
u:
	x = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < W {
		q = x
		goto s
	}
	goto o
t:
	base.MemoryFill(m, T, int32(0), w)
	goto u
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = o << 2
	r = f + (b + 72)
	j = f + (b + 32)
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 0
	z = i
	A = X
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+92))
	m.T0[aa].(func(*base.Module, int32, int32, int32, int32))(m, l0, Z, A, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(l+f)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	ag = *(*int32)(unsafe.Add(a, uint32(f+(t+12))))
	m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, o, ac, ad, af, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	C = z - 1
	if C != 0 {
		k = k + 4
		z = C
		A = B
		goto v
	}
	goto q
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + d
	H = 0
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	goto b
i:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	goto b
}
func Fn22598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, ap, B, aq, C, ar, D, E, F, G, H, c, f, I, J, K int32
	var L, N, O, g, h, i, j, s, t, P, as, d, Q, at, au, R int32
	var av, k, u, aw, ax, l, ay, az, n, aA, e, v, aB, b, o, aC int32
	var p, q, aD, aE, aF, w, aG, aH, aI, x, aJ, aK, aL, aM, aN, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aO, ag, ah int32
	var aP, aQ, ai, aR, aj, y, aS, r, ak, aT, al, aU, am, an, aV, ao int32
	var aW, aX, z, aY, aZ, a0, a1 int32
	A = l2 << 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aq+A)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = ar + l2<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(f)+52))
	J = *(*int32)(unsafe.Add(a, uint32(f)+48))
	K = *(*int32)(unsafe.Add(a, uint32(f)+44))
	L = *(*int32)(unsafe.Add(a, uint32(f)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		g = E
		h = F
		i = H
		j = G
		s = B
		t = C
		P = O
		for {
			as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			d = 2
			Q = as << (uint(d) % 32)
			at = *(*int32)(unsafe.Add(a, uint32(J+Q)))
			au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = au << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(I+R)))
			k = c + (at+av)>>16
			u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			ax = *(*int32)(unsafe.Add(a, uint32(R+K)))
			l = c + ax
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
			az = *(*int32)(unsafe.Add(a, uint32(Q+L)))
			n = c + az
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
			e = 1
			v = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
			b = 3
			o = 2016
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			p = 8
			q = 63488
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
			aE = aB<<(uint(b)%32)&o | aC<<(uint(p)%32)&q | int32(uint32(aD)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(i+d))) = uint16(aE)
			aF = aw<<(uint(b)%32)&o | aA<<(uint(p)%32)&q | int32(uint32(ay)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aF)
			w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(w+n))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(g+e))))
			aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+n))))
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
			aM = aJ<<(uint(b)%32)&o | aK<<(uint(p)%32)&q | int32(uint32(aL)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(aM)
			aN = aG<<(uint(b)%32)&o | aI<<(uint(p)%32)&q | int32(uint32(aH)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aN)
			S = g + d
			T = 4
			U = i + T
			V = h + d
			W = j + T
			X = s + e
			Y = t + e
			Z = P - e
			if Z != 0 {
				g = S
				h = V
				i = U
				j = W
				s = X
				t = Y
				P = Z
				continue
			}
			break
			break
		}
		aa = S
		ab = V
		ac = U
		ad = W
		ae = X
		af = Y
	} else {
		aa = E
		ab = F
		ac = H
		ad = G
		ae = B
		af = C
	}
	if N&1 != 0 {
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		ag = 2
		ah = aO << (uint(ag) % 32)
		aP = *(*int32)(unsafe.Add(a, uint32(J+ah)))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ai = aQ << (uint(ag) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(I+ai)))
		aj = c + (aP+aR)>>16
		y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(aj+y))))
		r = 3
		ak = 2016
		aT = *(*int32)(unsafe.Add(a, uint32(ah+L)))
		al = c + aT
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+y))))
		am = 8
		an = 63488
		aV = *(*int32)(unsafe.Add(a, uint32(ai+K)))
		ao = c + aV
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+y))))
		aX = aS<<(uint(r)%32)&ak | aU<<(uint(am)%32)&an | int32(uint32(aW)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aX)
		z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj+z))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al+z))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+ao))))
		a1 = aY<<(uint(r)%32)&ak | aZ<<(uint(am)%32)&an | int32(uint32(a0)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(a1)
	} else {
	}
	return
}
func Fn22621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, al, E, am, F, an, G, H, I, s, t, d, h, J, K, L int32
	var N, O, P, i, j, k, u, v, Q, ao, e, l, ap, b, R, aq int32
	var c, n, ar, w, as, at, S, au, o, av, aw, p, ax, T, ay, x int32
	var az, U, aA, V, aB, f, aC, y, aD, aE, aF, aG, z, aH, aI, aJ int32
	var W, X, A, Y, Z, aa, ab, ac, q, r, ad, ae, aK, aL, af, ag int32
	var aM, g, ah, aN, B, aO, aP, ai, aQ, aj, aR, aS, ak, aT, aU, C int32
	var aV, aW, aX int32
	D = l2 << 2
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D+al)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(am+D)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = an + l2<<3
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	J = *(*int32)(unsafe.Add(a, uint32(h)+52))
	K = *(*int32)(unsafe.Add(a, uint32(h)+48))
	L = *(*int32)(unsafe.Add(a, uint32(h)+44))
	N = *(*int32)(unsafe.Add(a, uint32(h)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = int32(uint32(O) >> 1)
	if P != 0 {
		i = 0
		j = H
		k = I
		u = E
		v = F
		Q = P
		for {
			ao = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			e = i + t
			l = 4
			ap = int32(*(*int16)(unsafe.Add(a, uint32(u))))
			b = 2
			R = ap << (uint(b) % 32)
			aq = *(*int32)(unsafe.Add(a, uint32(N+R)))
			c = 1
			n = d + aq<<(uint(c)%32)
			ar = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			w = ar << (uint(c) % 32)
			as = int32(*(*uint16)(unsafe.Add(a, uint32(n+w))))
			*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(as)
			at = *(*int32)(unsafe.Add(a, uint32(R+K)))
			S = ao << (uint(b) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+S)))
			o = d + (at+au)>>16<<(uint(c)%32)
			av = int32(*(*uint16)(unsafe.Add(a, uint32(o+w))))
			*(*uint16)(unsafe.Add(a, uint32(e+b))) = uint16(av)
			aw = *(*int32)(unsafe.Add(a, uint32(S+L)))
			p = d + aw<<(uint(c)%32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(p+w))))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ax)
			T = 10
			ay = int32(*(*int16)(unsafe.Add(a, uint32(k+b))))
			x = ay << (uint(c) % 32)
			az = int32(*(*uint16)(unsafe.Add(a, uint32(n+x))))
			*(*uint16)(unsafe.Add(a, uint32(e+T))) = uint16(az)
			U = 8
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(x+o))))
			*(*uint16)(unsafe.Add(a, uint32(e+U))) = uint16(aA)
			V = 6
			aB = int32(*(*uint16)(unsafe.Add(a, uint32(x+p))))
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(aB)
			f = i + s
			aC = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			y = aC << (uint(c) % 32)
			aD = int32(*(*uint16)(unsafe.Add(a, uint32(n+y))))
			*(*uint16)(unsafe.Add(a, uint32(f+l))) = uint16(aD)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(y+o))))
			*(*uint16)(unsafe.Add(a, uint32(f+b))) = uint16(aE)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+p))))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aF)
			aG = int32(*(*int16)(unsafe.Add(a, uint32(j+b))))
			z = aG << (uint(c) % 32)
			aH = int32(*(*uint16)(unsafe.Add(a, uint32(n+z))))
			*(*uint16)(unsafe.Add(a, uint32(f+T))) = uint16(aH)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(z+o))))
			*(*uint16)(unsafe.Add(a, uint32(f+U))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+p))))
			*(*uint16)(unsafe.Add(a, uint32(f+V))) = uint16(aJ)
			W = j + l
			X = k + l
			A = i + 12
			Y = u + b
			Z = v + b
			aa = Q - c
			if aa != 0 {
				i = A
				j = W
				k = X
				u = Y
				v = Z
				Q = aa
				continue
			}
			break
			break
		}
		ab = W
		ac = X
		q = A + s
		r = A + t
		ad = Y
		ae = Z
	} else {
		ab = H
		ac = I
		q = s
		r = t
		ad = E
		ae = F
	}
	if O&1 != 0 {
		aK = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		aL = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
		af = 2
		ag = aL << (uint(af) % 32)
		aM = *(*int32)(unsafe.Add(a, uint32(N+ag)))
		g = 1
		ah = d + aM<<(uint(g)%32)
		aN = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
		B = aN << (uint(g) % 32)
		aO = int32(*(*uint16)(unsafe.Add(a, uint32(ah+B))))
		*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(aO)
		aP = *(*int32)(unsafe.Add(a, uint32(ag+K)))
		ai = aK << (uint(af) % 32)
		aQ = *(*int32)(unsafe.Add(a, uint32(J+ai)))
		aj = d + (aP+aQ)>>16<<(uint(g)%32)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32(aj+B))))
		*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aR)
		aS = *(*int32)(unsafe.Add(a, uint32(ai+L)))
		ak = d + aS<<(uint(g)%32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(ak+B))))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aT)
		aU = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
		C = aU << (uint(g) % 32)
		aV = int32(*(*uint16)(unsafe.Add(a, uint32(ah+C))))
		*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aV)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(C+aj))))
		*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aW)
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(C+ak))))
		*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aX)
	} else {
	}
	return
}
func Fn22741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, c, b, t, g, h, i, j, k, u, v, w, x, y, d int32
	var l, z, A, n, B, o, p, q, C, D, e, f, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 2
	if l1 != 0 {
		goto b
	}
	g = 15447
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15448
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if h <= 0 {
		goto g
	}
	if uint32(h) < 257 {
		goto h
	}
	i = 256
	j = 57
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if x != 2 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = y*6 + 12
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l == 0 {
		goto k
	}
	o = l
l:
	if d != 0 {
		goto m
	}
n:
	p = 0
	q = 40
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if C != 0 {
		e = p
		f = q
		goto c
	}
	Fn22742(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = p
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(c+f))) = e
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if E != 0 {
		goto o
	}
p:
	am = m.G0
	m.G0 = am + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15449
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15450
	e = 1
	f = 32
	goto c
e:
	if l1 != 0 {
		goto b
	}
	g = 15446
	goto f
g:
	i = 1
	j = 56
	goto i
a:
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	o = n
	goto l
m:
	base.MemoryFill(m, o, int32(0), d)
	goto n
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryFill(m, F, int32(0), int32(4096))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryFill(m, G, int32(0), int32(4096))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryFill(m, H, int32(0), int32(4096))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, I, int32(0), int32(4096))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, J, int32(0), int32(4096))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryFill(m, K, int32(0), int32(4096))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, L, int32(0), int32(4096))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryFill(m, N, int32(0), int32(4096))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, O, int32(0), int32(4096))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	base.MemoryFill(m, P, int32(0), int32(4096))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryFill(m, Q, int32(0), int32(4096))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryFill(m, R, int32(0), int32(4096))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	base.MemoryFill(m, S, int32(0), int32(4096))
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryFill(m, T, int32(0), int32(4096))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryFill(m, U, int32(0), int32(4096))
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryFill(m, V, int32(0), int32(4096))
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryFill(m, W, int32(0), int32(4096))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	base.MemoryFill(m, X, int32(0), int32(4096))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryFill(m, Y, int32(0), int32(4096))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryFill(m, Z, int32(0), int32(4096))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryFill(m, aa, int32(0), int32(4096))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	base.MemoryFill(m, ab, int32(0), int32(4096))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	base.MemoryFill(m, ac, int32(0), int32(4096))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryFill(m, ad, int32(0), int32(4096))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryFill(m, ae, int32(0), int32(4096))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryFill(m, af, int32(0), int32(4096))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryFill(m, ag, int32(0), int32(4096))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	base.MemoryFill(m, ah, int32(0), int32(4096))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	base.MemoryFill(m, ai, int32(0), int32(4096))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryFill(m, aj, int32(0), int32(4096))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryFill(m, ak, int32(0), int32(4096))
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	base.MemoryFill(m, al, int32(0), int32(4096))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto p
}
func Fn23213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, c, o, V, W, X, g, A, B, d, e, p, b, C, q, h int32
	var Y, r, i, Z, s, D, E, t, F, u, v, G, H, I, J, aa int32
	var ab, ac, ad, ae, af, ag, K, L, N, j, O, w, ah, x, y, P int32
	var Q, ai, k, R, aj, z, S, T, l, f, n int32
	U = m.G0
	c = U - 16
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	B = A + l2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	if base.B2i32(l2 < 0)^base.B2i32(B < A) != 0 {
		goto i
	}
	if o != 0 {
		goto j
	}
	d = l0 + 84
k:
	if o != 0 {
		goto l
	}
	e = l0 + 4
m:
	if o != 0 {
		goto n
	}
	p = 40
o:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p < b {
		goto p
	}
	K = p - b
	L = e + K&-2
	N = 1
	j = int32(uint32(K) >> (uint(N) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = O << (uint(N) % 32)
	if w != 0 {
		goto q
	}
	x = O
r:
	y = (x - l1) << 1
	if y != 0 {
		goto s
	}
	k = x
t:
	R = j + d
	if k != 0 {
		goto u
	}
	z = 0
v:
	if z == l1 {
		l = b
		f = j
		goto b
	}
	S = z - l1
	if S == 0 {
		l = b
		f = j
		goto b
	}
	T = l1 + R
	base.MemoryCopy(m, T+l2, T, S)
	l = b
	f = j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	n = l1 + f
c:
	m.G0 = c + 16
	return n
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	n = -1
	goto c
j:
	d = W
	goto k
l:
	e = X
	goto m
n:
	p = V
	goto o
p:
	if 1073741824 <= b {
		goto w
	}
	C = 2
	q = base.I32_div_s(b, C)
	h = Fn25405(m, b<<(uint(C)%32))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = b << 1
	i = Fn25405(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	s = 1
	D = e + g<<(uint(s)%32)
	E = h + q<<(uint(s)%32)
	t = l1 << (uint(s) % 32)
	if t == 0 {
		goto e
	}
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, E, D, t)
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = F - l1
	v = u << 1
	if v == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	G = 1
	H = l1 << (uint(G) % 32)
	base.MemoryCopy(m, E+H+l2<<(uint(G)%32), D+H, v)
f:
	I = d + g
	J = i + q
	if l1 == 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	base.MemoryCopy(m, J, I, l1)
g:
	if l1 == F {
		goto h
	}
	if u == 0 {
		goto h
	}
	base.MemoryCopy(m, l1+J+l2, l1+I, u)
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ae
	f = q
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	n = -1
	goto c
a:
	return 0
d:
	Fn25407(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn25407(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	n = -1
	goto c
x:
	Fn25407(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn25407(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto y
q:
	if w != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	x = ah
	goto r
z:
	base.MemoryCopy(m, L, e+g<<1, w)
	goto A
s:
	if y != 0 {
		goto B
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = ai
	goto t
B:
	P = 1
	Q = L + l1<<(uint(P)%32)
	base.MemoryCopy(m, Q+l2<<(uint(P)%32), Q, y)
	goto C
u:
	if k != 0 {
		goto D
	}
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = aj
	goto v
D:
	base.MemoryCopy(m, R, d+g, k)
	goto E
}
func Fn24435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, o, p, aw, ax, ay, az, c, aA, q, aB, j, I int32
	var J, aC, aD, r, K, f, s, L, aE, N, aF, O, t, aG, u, P int32
	var Q, aH, R, aI, aJ, S, aK, T, h, aL, aM, aN, d, aO, v, aP int32
	var k, U, V, aQ, W, X, Y, w, aR, x, e, aS, y, Z, z, aa int32
	var aT, A, l, B, ab, ac, ad, i, aU, ae, C, aV, af, ag, ah, ai int32
	var aW, D, n, aj, aX, aY, aZ, a0, a1, a2, a3, E, ak, g, F, al int32
	var a4, am, a5, an, G, a6, H, ao, ap, a7, aq, a8, a9, ar, ba, as int32
	_, _, _ = aL, aX, a0
	at = m.G0
	b = at - 96
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(av) <= 31 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23933188
	d = b + 32
	aO = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	v = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if v == 0 {
		goto k
	}
	k = Fn26892(m, v)
	a = m.M
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if k <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	V = U | -32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 1
n:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	W = 1
	X = aQ & W
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if Y&W != 0 {
		goto o
	}
	if X != 0 {
		goto p
	}
	w = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = base.I32_extend16_s(Y)
	if x < w {
		goto q
	}
	e = x >> 5
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&2 != 0 {
		goto s
	}
	y = aS
t:
	Z = 0
	if Z < e {
		goto u
	}
	z = Z
v:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aa&1 != 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = base.I32_extend16_s(aa)
	if A < 0 {
		goto x
	}
	l = A >> 5
y:
	if w < l {
		goto z
	}
	B = l
A:
	ab = l - B
	if e < ab {
		goto B
	}
	ac = ab
C:
	ad = 0
	if ad <= e {
		goto D
	}
	i = ad
E:
	if y == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = e & (e >> 31) << 1
	C = y + ae
	if z < 0 {
		goto G
	}
	af = z
H:
	if af != i {
		goto I
	}
	ag = 1
	if i == 0 {
		D = ag
		goto g
	}
	if A&2 != 0 {
		goto J
	}
	ah = aU
K:
	ai = B<<1 + ah
	if ai == C {
		D = ag
		goto g
	}
	aW = Fn26903(m, ai, C, i)
	a = m.M
	D = base.B2i32(aW == 0)
g:
	n = D
d:
	aj = base.B2i32(n == 0)
L:
	aX = Fn26647(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	if aj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 96
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if o != 0 {
		goto M
	}
	Fn24410(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
M:
	p = 0
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, o, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	c = b + 32
	aA = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if q == 0 {
		goto N
	}
	j = Fn26892(m, q)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if j <= 1023 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	J = I | -32
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aD {
		h = p
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		h = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	aL = Fn26647(m, c)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		goto a
	}
b:
	return
N:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aB)
	goto Q
O:
	J = I&31 | j<<5
	goto P
R:
	f = K
	s = r + 4
T:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if L&1 != 0 {
		goto U
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if N&1 != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = base.I32_extend16_s(L)
	if O < 0 {
		goto V
	}
	t = O >> 5
W:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = base.I32_extend16_s(N)
	if u < 0 {
		goto X
	}
	P = u >> 5
Y:
	if t != P {
		goto e
	}
	Q = f + 4
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u&2 != 0 {
		goto Z
	}
	R = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if aJ&2 != 0 {
		goto ab
	}
	S = aI
ac:
	aK = Fn27942(m, S, R, t<<1)
	a = m.M
	if aK == 0 {
		h = f
		goto c
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if T != 0 {
		f = T
		s = s + 4
		goto T
	}
	goto S
U:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aE&1 == 0 {
		goto e
	}
	h = f
	goto c
V:
	t = aF
	goto W
X:
	P = aG
	goto Y
Z:
	R = b + 38
	goto aa
ab:
	S = f + 10
	goto ac
k:
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aP)
	goto n
l:
	V = U&31 | k<<5
	goto m
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a3 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if E == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if ak != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
p:
	a0 = Fn26647(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	goto h
o:
	aj = base.B2i32(X == 0)
	goto L
q:
	e = aR
	goto r
s:
	y = b + 38
	goto t
u:
	z = e
	goto v
w:
	n = 0
	goto d
x:
	l = aT
	goto y
z:
	B = w
	goto A
B:
	ac = e
	goto C
D:
	i = ac
	goto E
F:
	n = base.B2i32(i == 0)
	goto d
G:
	aV = Fn26892(m, C+ae)
	a = m.M
	af = aV
	goto H
I:
	n = 0
	goto d
J:
	ah = l1 + 6
	goto K
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	goto a
ad:
	g = ak
	F = E + 4
af:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if al&1 != 0 {
		goto ag
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if am&1 != 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = base.I32_extend16_s(al)
	if an < 0 {
		goto ah
	}
	G = an >> 5
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_extend16_s(am)
	if H < 0 {
		goto aj
	}
	ao = H >> 5
ak:
	if G != ao {
		goto f
	}
	ap = g + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H&2 != 0 {
		goto al
	}
	aq = a7
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	if a9&2 != 0 {
		goto an
	}
	ar = a8
ao:
	ba = Fn27942(m, ar, aq, G<<1)
	a = m.M
	if ba == 0 {
		goto i
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if as != 0 {
		g = as
		F = F + 4
		goto af
	}
	goto ae
ag:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if a4&1 == 0 {
		goto f
	}
	goto i
ah:
	G = a5
	goto ai
aj:
	ao = a6
	goto ak
al:
	aq = l1 + 6
	goto am
an:
	ar = g + 10
	goto ao
}
func Fn24619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, B, e, C, f, g, D, q, h, i, r, s, j, t, u, k int32
	var E, F, v, G, w, H, I, J, K, L, x, c, N, O, P, Q int32
	var b, R, y, S, T, U, l, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, n, ak, al, am, an, ao, ap, z, o, aq int32
	var ar, as, A, at, p, au, av int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < B {
		goto c
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+336)) = uint16(e)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if f < e {
		goto i
	}
	g = f >> 5
j:
	if g <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if f&2 != 0 {
		goto k
	}
	q = D
l:
	h = q
	i = d
	r = g
	s = d
m:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	t = base.B2i32(j == 39)
	if j == 24180 {
		goto n
	}
	k = s
o:
	if i&255 != t {
		goto d
	}
	switch j - 109 {
	case 0:
		goto p
	default:
	case 6:
		goto q
	}
d:
	v = r - 1
	if v != 0 {
		h = h + 2
		i = i ^ t
		r = v
		s = k
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if G&1 == 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	I = *(*int32)(unsafe.Add(a, uint32(H-4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, _consts[169]))
	if J != K {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+284)+4)))
	switch L {
	case 0:
		x = 9355702
		goto f
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
b:
	b = Fn23918(m, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto t
	}
	if 0 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto c
i:
	g = C
	goto j
k:
	q = l0 + 98
	goto l
n:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(u)
	k = u
	goto o
q:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(F)
	goto d
p:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+336)) = uint8(E)
	goto d
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 106 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if O != 97 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P != 0 {
		goto b
	}
	Fn23932(m, l0+156, 23937248, -1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	c = x
	goto g
r:
	x = l0 + 289
	goto f
s:
	c = l0 + 289
	goto g
a:
	return
t:
	if 0 < y {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+104))
	m.T0[T].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn12103(m, b, 23915624, 23892336, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	m.T0[aa].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+120))
	m.T0[ad].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if ag&1 != 0 {
		goto w
	}
x:
	Fn26494(m, 25704444)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aj != 0 {
		goto h
	}
	n = Fn25405(m, 152)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
h:
	al = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn27779(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		goto e
	}
	Fn24620(m, l0, l1, l0+156, 0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn24620(m, l0, l1, l0+220, 1, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if z == 0 {
		goto c
	}
	o = Fn12103(m, z, 23915624, 23892336, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+156))
	A = m.T0[as].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	p = Fn25405(m, 16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	return
u:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+264))
	m.T0[X].(func(*base.Module, int32, int32))(m, l, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto v
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if ah&1 != 0 {
		goto e
	}
	goto x
y:
	base.MemoryFill(m, n, int32(0), int32(152))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = n
	goto h
z:
	Fn24608(m, p, l0+284, A, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = p
	return
}
func Fn24802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, r, aM, aN, i, aO, aP, O, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var P, Q, R, b, aY, j, aZ, d, a0, a1, a2, g, S, a3, s, a4 int32
	var a5, c, a6, a7, T, U, V, C, W, X, Y, D, Z, E, aa, F int32
	var ab, ac, e, h, t, ad, ae, af, G, ag, ah, H, u, ai, I, v int32
	var w, J, aj, ak, al, am, an, a8, f, a9, ba, ao, k, bb, bc, bd int32
	var be, ap, l, n, bf, bg, bh, bi, bj, bk, bl, aq, o, bm, p, bn int32
	var ar, bo, as, q, bp, at, au, av, aw, ax, bq, ay, x, K, br, az int32
	var y, L, aA, bs, bt, bu, aB, aC, aD, aE, aF, bv, aG, z, N, bw int32
	var aH, A, bx, by int32
	var B, bz, bA, aI, bB, bC, bD, aJ, bE, bF, bG, aK, bH int64
	var bI float64
	_, _, _, _, _ = a1, bb, bm, bn, bp
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aL {
		goto g
	}
	r = Fn25405(m, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if r != 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < by {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
g:
	return 0
a:
	return 0
o:
	aN = m.G0
	i = aN - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(r))) = 23939596
	Fn26494(m, 25705056)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if aP == 0 {
		goto p
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aV {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aW {
	case 0:
		R = 9355702
		goto h
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn27779(m, bx)
	a = m.M
	m.G0 = i + 16
	return r
p:
	O = Fn26366(m, 15808, 15809, 0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = O
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aR {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 16950
	aS = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 16968
	aT = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(aT)
	Fn24923(m, 18, 16969)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto q
i:
	aY = *(*int32)(unsafe.Add(a, _consts[173]))
	j = Fn26376(m, aY, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if j == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bk + 1
	bl = m.G0
	aq = 16
	o = bl - aq
	m.G0 = o
	bm = Fn27704(m, o)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(o)))
	bD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aq
	aJ = 1000
	bE = base.I64_div_s(bD, aJ)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_convert_i64_s(bC*aJ + bE)
	p = j
c:
	bn = 25705052
	ar = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = ar + 1
	if 99 <= ar {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	goto f
h:
	b = R
	goto i
r:
	R = l0 + 19
	goto h
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if P != 0 {
		goto w
	}
	Q = 9355702
x:
	b = Q
	goto i
w:
	Q = P
	goto x
t:
	d = Fn25405(m, 88)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if d != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	p = 0
	goto c
d:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.T0[bg].(func(*base.Module, int32))(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
A:
	if l == 0 {
		goto B
	}
	Fn25407(m, l)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	p = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	l = 0
	n = ap
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23939928
	a1 = Fn25528(m, d+4, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+46)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	g = d + 56
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 16989
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23939836
	Fn24831(m, d, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < a4 {
		l = s
		n = s
		goto d
	}
	a5 = Fn27955(m, b)
	a = m.M
	c = Fn25405(m, a5+1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		ap = s
		goto j
	}
	if (b^c)&3 != 0 {
		goto C
	}
	if b&3 == 0 {
		e = b
		h = c
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	if T == 0 {
		goto b
	}
	U = 1
	V = c + U
	C = b + U
	if C&3 == 0 {
		goto D
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto b
	}
	X = 2
	Y = c + X
	D = b + X
	if D&3 == 0 {
		goto E
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto b
	}
	E = 3
	aa = c + E
	F = b + E
	if F&E == 0 {
		goto F
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	if ab == 0 {
		goto b
	}
	ac = 4
	e = b + ac
	h = c + ac
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = -2139062144
	if (16843008-t|t)&ad != ad {
		I = e
		v = t
		w = h
		goto k
	}
	ae = e
	af = t
	G = h
G:
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	ag = 4
	ah = G + ag
	H = ae + ag
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = -2139062144
	if (16843008-u|u)&ai == ai {
		ae = H
		af = u
		G = ah
		goto G
	}
	I = H
	v = u
	w = ah
k:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto b
	}
	J = I + 1
	aj = w
H:
	ak = 1
	al = aj + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am != 0 {
		J = J + ak
		aj = al
		goto H
	}
b:
	an = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an < a8 {
		l = an
		n = c
		goto d
	}
	f = Fn25405(m, 16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if f == 0 {
		ap = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ba = m.G0
	ao = 16
	k = ba - ao
	m.G0 = k
	bb = Fn27704(m, k)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(k)))
	bA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + ao
	aI = 1000
	bB = base.I64_div_s(bA, aI)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i64_s(bz*aI + bB)
	bc = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn26378(m, bc, c, f, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		l = f
		n = c
		goto d
	}
	p = f
	goto c
C:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = b
	v = a7
	w = c
	goto k
D:
	e = C
	h = V
	goto e
E:
	e = D
	h = Y
	goto e
F:
	e = F
	h = aa
	goto e
z:
	Fn25407(m, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto A
B:
	p = 0
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = -1
	bo = m.G0
	as = 16
	q = bo - as
	m.G0 = q
	bp = Fn27704(m, q)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(q)))
	bG = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + as
	aK = 1000
	bH = base.I64_div_s(bG, aK)
	at = *(*int32)(unsafe.Add(a, _consts[173]))
	au = i + 12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if ax <= aw {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	ay = 12
	x = bq + av*ay + ay
	K = aw
J:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= br {
		goto K
	}
	az = K + 1
	if az < ax {
		x = x + 12
		K = az
		goto J
	}
	y = 0
l:
	if y != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	goto v
I:
	y = 0
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	y = x
	goto l
L:
	L = y
N:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if 0 < bs {
		goto m
	}
	bI = *(*float64)(unsafe.Add(a, uint32(aA)+8))
	if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(bF*aK+bH), bI), float64(180000)) == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn26387(m, bt, L)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
m:
	aB = *(*int32)(unsafe.Add(a, _consts[173]))
	aC = i + 12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = aD + 1
	aF = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if aF <= aE {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aG = 12
	z = bv + aD*aG + aG
	N = aE
P:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= bw {
		goto Q
	}
	aH = N + 1
	if aH < aF {
		z = z + 12
		N = aH
		goto P
	}
	A = 0
n:
	if A != 0 {
		L = A
		goto N
	}
	goto M
O:
	A = 0
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(aC))) = N
	A = z
	goto n
}
func Fn26252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, c, d, h, e, k, v, w, J, i, j, x, l, y, z int32
	var K, L, n, A, B, o, N, p, q, r, g, O, C, P, D, E int32
	var f, s, t, Q, F, G, H, R, I int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) <= uint32(b) {
		goto d
	}
	c = b + 1
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = d & 255
	if 0 <= d {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32((d+62)&255) <= 50 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(d)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	return 65535
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	return 65535
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	I = 255
	return (g+r)<<12 + D&I<<6 + E&I - 63447168
f:
	k = 1
	v = base.B2i32(4294967263 < uint32(d)) + base.B2i32(4294967279 < uint32(d))
	w = v + k
	if uint32(u) < uint32(c+w) {
		goto h
	}
	r = h << 6
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch w - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[175]))))
	if int32(uint32(P)>>(uint(h&7)%32))&1 == 0 {
		f = c
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < D {
		goto k
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if E <= -65 {
		goto g
	}
	f = b + 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	s = 0
	t = b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(e+37+base.I32_extend8_s(s)))) = uint8(Q)
	F = 1
	G = s + F
	H = t + F
	if uint32(H) < uint32(f) {
		s = G
		t = H
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	return 65535
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(J) <= uint32(c) {
		p = c
		q = k
		goto b
	}
	i = c
	j = k
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = base.I32_extend8_s(x)
	y = base.I32_extend8_s(j)
	if y < 2 {
		goto n
	}
	z = 0
o:
	if z == 0 {
		n = base.B2i32(l < -64)
		goto c
	}
	if base.B2i32(4294967263 < uint32(d))^base.B2i32(4294967279 < uint32(d)) != 0 {
		goto p
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[175]))))
	n = L & (int32(1) << (uint(d&7) % 32))
c:
	if n == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(y+(e+37)))) = uint8(l)
	A = 1
	B = j + A
	o = i + A
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(o) < uint32(N) {
		i = o
		j = B
		goto m
	}
	p = o
	q = B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(q)
	return 65535
n:
	z = v
	goto o
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[176]))))
	n = K & (int32(1) << (uint(int32(uint32(l&224)>>5)) % 32))
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	p = i
	q = j
	goto b
i:
	if -65 < base.I32_extend8_s(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 2
	return g + r - 12416
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[176]))))
	if int32(uint32(O)>>(uint(int32(uint32(g)>>5))%32))&1 == 0 {
		f = c
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if !(-65 < C) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 3
		return C&255 + (g+r)<<6 - 925824
	}
	f = b + 2
	goto a
k:
	f = b + 2
	goto a
}
func Fn27403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, a0, b, aa, ab, ac, ad, ae, af, ag, z, k, A, n, ah, B int32
	var ai, aj, q, r, ak, al, a1, am, an, C, l, D, o, ao, E, ap int32
	var aq, s, t, ar, as, a2, g, a3, a4, a5, F, G, at, H, au, av int32
	var aw, u, I, J, a6, a7, K, h, L, N, ax, O, ay, az, aA, aB int32
	var v, aC, d, aD, a8, a9, ba, bb, P, i, Q, R, aE, S, aF, aG int32
	var aH, aI, w, aJ, e, bc, bd, be, bf, T, j, U, V, aK, W, aL int32
	var aM, aN, aO, x, aP, f, aQ, bg, bh, aR, bi, bj, bk, bl, aS, bm int32
	var bn, aT, bo, bp, bq, br, bs, bt, bu, bv, bw, aU, bx, aV, by, bz int32
	var bA, bB, X, aW, Y, bC, aX, aY, Z, c, bD, aZ, p int32
	y = 0
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	aa = l0 + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = y
	ac = l0 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	ae = -26
	switch l2 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		p = ae
	}
f:
	m.G0 = b + 16
	return p
a:
	p = -32
	goto f
i:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a3 != 36 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a4 != 118 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if a5 != 61 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if uint32((F-58)&255) < 246 {
		goto a
	}
	G = 0
	at = F
	H = y
p:
	if 429496729 < uint32(G) {
		goto a
	}
	au = at&255 - 48
	av = G * 10
	if uint32(av^-1) < uint32(au) {
		goto a
	}
	aw = av + au
	u = H + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+H+4))))
	if 245 < uint32((I-58)&255) {
		G = aw
		at = I
		H = u
		goto p
	}
	if u == 0 {
		goto a
	}
	if base.B2i32(F == 48)&base.B2i32(u != 1) != 0 {
		goto a
	}
	if aw != 19 {
		p = ae
		goto f
	}
	if I&255 != 36 {
		goto a
	}
	J = g + u
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J+4))))
	if a6 != 109 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	if a7 != 61 {
		goto a
	}
	K = J + 6
	h = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((L-58)&255) < 246 {
		d = h
		goto c
	}
	N = h
	ax = L
	O = h
q:
	if 429496729 < uint32(O) {
		d = h
		goto c
	}
	ay = ax&255 - 48
	az = O * 10
	if uint32(az^-1) < uint32(ay) {
		d = h
		goto c
	}
	aA = ay + az
	aB = 1
	v = N + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K+N+aB))))
	if 245 < uint32((aC-58)&255) {
		N = v
		ax = aC
		O = aA
		goto q
	}
	if v == 0 {
		d = h
		goto c
	}
	if base.B2i32(L == 48)&base.B2i32(v != 1) != 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aA
	d = K + v
c:
	if d == 0 {
		goto a
	}
	aD = 44
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD))) = a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a9 != aD {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ba != 116 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bb != 61 {
		goto a
	}
	P = d + 3
	i = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((Q-58)&255) < 246 {
		e = i
		goto d
	}
	R = i
	aE = Q
	S = i
r:
	if 429496729 < uint32(S) {
		e = i
		goto d
	}
	aF = aE&255 - 48
	aG = S * 10
	if uint32(aG^-1) < uint32(aF) {
		e = i
		goto d
	}
	aH = aF + aG
	aI = 1
	w = R + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+R+aI))))
	if 245 < uint32((aJ-58)&255) {
		R = w
		aE = aJ
		S = aH
		goto r
	}
	if w == 0 {
		e = i
		goto d
	}
	if base.B2i32(Q == 48)&base.B2i32(w != 1) != 0 {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aH
	e = P + w
d:
	if e == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bd != 44 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if be != 112 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bf != 61 {
		goto a
	}
	T = e + 3
	j = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((U-58)&255) < 246 {
		f = j
		goto e
	}
	V = j
	aK = U
	W = j
s:
	if 429496729 < uint32(W) {
		f = j
		goto e
	}
	aL = aK&255 - 48
	aM = W * 10
	if uint32(aM^-1) < uint32(aL) {
		f = j
		goto e
	}
	aN = aL + aM
	aO = 1
	x = V + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T+V+aO))))
	if 245 < uint32((aP-58)&255) {
		V = x
		aK = aP
		W = aN
		goto s
	}
	if x == 0 {
		f = j
		goto e
	}
	if base.B2i32(U == 48)&base.B2i32(x != 1) != 0 {
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aN
	f = T + x
e:
	if f == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aQ
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bg != 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bh = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aR = f + 1
	bi = Fn27955(m, aR)
	a = m.M
	bj = Fn27478(m, bh, ab, aR, bi, 0, b+12, b+8, 3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto j
	}
	if bj != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bl
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bm != 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = aS + 1
	bo = Fn27955(m, aT)
	a = m.M
	bp = Fn27478(m, bn, ad, aT, bo, 0, b+12, b+8, 3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto j
	}
	if bp != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bu) < 16 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bv != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw == 0 {
		goto k
	}
	c = -18
b:
	if c != 0 {
		p = c
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bD != 0 {
		goto w
	}
	aZ = 0
x:
	p = aZ
	goto f
n:
	am = 8733120
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an == 0 {
		goto y
	}
	C = l1 + 1
	l = am
	D = 7
	o = an
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o != ao {
		s = l
		t = o
		goto g
	}
	if ao == 0 {
		s = l
		t = o
		goto g
	}
	if D == 0 {
		s = l
		t = o
		goto g
	}
	E = 1
	ap = l + E
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aq != 0 {
		C = C + E
		l = ap
		D = D - E
		o = aq
		goto z
	}
	s = ap
	t = 0
g:
	ar = s
	as = t
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-a2 != 0 {
		goto a
	}
	g = l1 + 8
	goto i
o:
	af = 8892975
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag == 0 {
		goto B
	}
	z = l1 + 1
	k = af
	A = 8
	n = ag
C:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n != ah {
		q = k
		r = n
		goto h
	}
	if ah == 0 {
		q = k
		r = n
		goto h
	}
	if A == 0 {
		q = k
		r = n
		goto h
	}
	B = 1
	ai = k + B
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aj != 0 {
		z = z + B
		k = ai
		A = A - B
		n = aj
		goto C
	}
	q = ai
	r = 0
h:
	ak = q
	al = r
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al-a1 != 0 {
		goto a
	}
	g = l1 + 9
	goto i
B:
	ak = af
	al = 0
	goto D
y:
	ar = am
	as = 0
	goto A
j:
	return 0
t:
	c = -25
	goto b
u:
	c = -1
	goto b
v:
	c = -2
	goto b
k:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bx == 0 {
		goto E
	}
	if uint32(aU) < 8 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if by != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bz == 0 {
		goto l
	}
	c = -20
	goto b
E:
	if aU != 0 {
		goto G
	}
	aV = -6
H:
	c = aV
	goto b
G:
	aV = -19
	goto H
F:
	c = -6
	goto b
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bA != 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bB != 0 {
		c = -21
		goto b
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if X == 0 {
		goto J
	}
	if 16777215 < uint32(X) {
		goto K
	}
	aW = -14
	Y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(Y) < 8 {
		Z = aW
		goto m
	}
	if 2097152 < uint32(Y) {
		goto L
	}
	if uint32(Y) < uint32(X<<3) {
		Z = aW
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bC == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aX == 0 {
		goto N
	}
	if 16777215 < uint32(aX) {
		goto O
	}
	aY = 0
P:
	Z = aY
m:
	c = Z
	goto b
J:
	c = -16
	goto b
K:
	c = -17
	goto b
L:
	c = -15
	goto b
M:
	c = -12
	goto b
N:
	c = -28
	goto b
O:
	aY = -29
	goto P
w:
	aZ = -32
	goto x
}
func Fn27820(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
