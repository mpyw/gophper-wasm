//go:build !arm64 && !amd64

package p125

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p124"
	"unsafe"
)

func Fn347(m *base.Module, l0 int32, l1 int64) {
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
	d = Fn315(m, l1, p)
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
	Fn331(m, l0, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn333(m, d)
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
func Fn453(m *base.Module, l0 int32, l1 int32) {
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
	Y = Fn9565(m, X, 8580701, b)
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
	l = Fn9490(m, aa+1)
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
	Fn14323(m, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15665(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn9443(m, l)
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
	u = Fn17024(m, l, y-o)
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
	i = Fn17073(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	e = Fn14296(m, 23331388)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ay = Fn16190(m, e, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto d
	}
	aA = Fn14304(m, e, 115, 0, b+20)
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
	k = Fn9490(m, j&-8+24)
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
	Fn14272(m, u)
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
	Fn8929(m, C, 2, 9130274, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = g
	x = g
	goto c
k:
	D = Fn15016(m)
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
	Fn8929(m, I, 2, 9130288, I)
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
	H = Fn15016(m)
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
	F = Fn9519(m, 1, 72)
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
	J = Fn15016(m)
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
	Fn8929(m, v, 2, 8410186, v)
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
	O = Fn15016(m)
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
	L = Fn9519(m, 1, 72)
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
	R = Fn15016(m)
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
	V = Fn15016(m)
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
	T = Fn9519(m, 1, 72)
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
func Fn460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ae, f, q, af, c, z, r, b, j, ag, A, ah, s, t, B int32
	var C, D, k, E, l, F, ai, aj, G, ak, H, al, I, am, an, ao int32
	var J, n, g, u, ap, aq, K, ar, as, L, N, O, P, at, Q, h int32
	var au, av, v, R, S, aw, ax, T, o, w, ay, U, V, az, p, W int32
	var X, x, aA, y, aB, Y, d, aC, aD, Z, aE, aF, aG, aH, aI, aa int32
	var aJ, aK, aL, aM, ab, aN, aO, aP, i, ac, ad, aQ, aR, aS int32
	e = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967292 {
		goto m
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto n
	}
	G = z
o:
	if G&255 == 6 {
		goto p
	}
	H = Fn9547(m, c, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H != 0 {
		J = H
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9530(m, 5, 1, an+16, 0, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
g:
	Q = 0
	if q == 2 {
		o = Q
		goto d
	}
	h = l0 + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if au != 7 {
		goto r
	}
	if q != 4 {
		o = h
		goto d
	}
	v = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R != 6 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T != 0 {
		w = T
		goto h
	}
	o = h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	p = Q
	W = o
	X = l1 + 8
t:
	x = Fn526(m, W, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x != 0 {
		goto u
	}
v:
	if p == 0 {
		goto b
	}
	Fn16527(m, p, 219)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
i:
	P = 0
	Fn9530(m, O, N, P, P, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	Fn9529(m, 2, 4)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		L = e
		N = e
		O = 1
		goto i
	}
a:
	return
c:
	u = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto w
	}
	K = 2
	ar = Fn9553(m, u, f+12, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	L = u
	N = K
	O = 9
	goto i
f:
	n = 0
	g = J
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		n = r
		g = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j == b {
		n = r
		g = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ag&1 != 0 {
		goto x
	}
	D = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(k == b)
	if k == b {
		l = E
		goto e
	}
	if k != 0 {
		D = k
		goto y
	}
	l = E
e:
	F = l
z:
	if F != 0 {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	G = aj
	goto o
x:
	A = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if A == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+288))
	s = ah
	t = A - 1
C:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = base.B2i32(B == b)
	if B == b {
		l = C
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto C
	}
	l = C
	goto e
B:
	F = 0
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	n = ai
	g = e
	goto c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ak
	goto f
q:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
w:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	V = Fn524(m, w+16, ay, U)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	p = V
	W = h
	X = l1 + 8
	goto t
r:
	Fn9530(m, 9, 3, 0, 6, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	if R == 1 {
		o = h
		goto d
	}
	S = Fn9547(m, v, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S != 0 {
		w = S
		goto h
	}
	Fn9530(m, 9, 4, 0, 5, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
u:
	y = Fn521(m, n, g, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn16991(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto D
	}
	aF = Fn16993(m, d, x, y, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto E
	}
	if Y < 0 {
		goto k
	}
	aK = Fn16988(m, d, Y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto k
	}
	Fn446(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
k:
	ab = Fn16978(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ab < 0 {
		goto F
	}
G:
	Fn16992(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = ab
l:
	if 2 <= uint32(i) {
		goto H
	}
	if i != 0 {
		goto I
	}
	ac = 2
J:
	ad = ac
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = ad
	if g == 0 {
		goto j
	}
	Fn17095(m, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	Fn16925(m, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto v
D:
	Fn446(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 0
	Fn8929(m, Z, 2, 8805387, Z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	i = 0
	goto l
E:
	Fn16992(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn8929(m, aa, 2, 8925619, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	i = 0
	goto l
F:
	Fn446(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ad = 4
	goto K
I:
	ac = 3
	goto J
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 4160
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 4168
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4164
	C = Fn9565(m, B, 9291145, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if o < 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	f = Fn531(m, F, 0, G, o, 1)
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	L = Fn28022(m, r)
	a = m.M
	if L != q {
		goto i
	}
	N = Fn8910(m, r, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	s = 2
	t = 8739154
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn448(m, 2, s, 8580673, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15665(m, f)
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
	Fn9538(m, 3, 8751035, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if I == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	p = 0
	Fn8929(m, p, 2, 9207091, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	V = Fn518(m, b+4176, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		k = l
		goto c
	}
	n = Fn14348(m, b+48, 8425811)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if h == 0 {
		i = h
		j = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ae == 0 {
		i = h
		j = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if z != 0 {
		i = h
		j = z
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	i = af
	j = 23374696
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ah = Fn16217(m, n, f, j, i, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto o
	}
	Fn446(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
p:
	k = n
c:
	ak = Fn14297(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15665(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn519(m, b+4176)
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
	R = Fn8912(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
	Fn15665(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	s = 1
	t = 8540610
	goto k
n:
	u = Fn15016(m)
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
	y = Fn15016(m)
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
	w = Fn9519(m, 1, 72)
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
func Fn493(m *base.Module, l0 int32, l1 int32) {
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
	G = Fn9565(m, F, 8702491, b)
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
	k = Fn531(m, I, l, 9357320, l, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn15715(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	O = Fn15737(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = Fn16462(m, d, Q)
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
	V = Fn15739(m, d, 0, b+24, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < V {
		goto h
	}
c:
	o = Fn15016(m)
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
	t = Fn15016(m)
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
	Fn15712(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15665(m, k)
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
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
o:
	n = 0
	Fn8929(m, n, 2, 8408936, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn9490(m, u&-8+24)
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
	ag = Fn15739(m, d, v, b+24, ae, af)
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
	Fn11806(m, g+8)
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
	q = Fn9519(m, 1, 72)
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
	Fn9443(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	y = Fn15016(m)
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
	D = Fn15016(m)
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
	Fn28045(m, c)
	a = m.M
	goto d
t:
	h = 2
	goto b
u:
	A = Fn9519(m, 1, 72)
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
	Fn9643(m, g, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, G, H, I, f, b, q, g, J, i, K, c, r, s, L, t int32
	var u, e, N, O, P, v, l, Q, w, R, S, T, x, U, h, V int32
	var W, X, y, n, j, Y, z, A, Z, aa, ab, ac, ad, ae, B, d int32
	var af, C, k, ag, ah, D, o, E, F, ai int32
	p = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < p {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = p
j:
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	q = l2 - f
	if q < 0 {
		goto k
	}
	g = q
l:
	J = m.G0
	i = J - 16
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if K != 4 {
		goto m
	}
	k = 0
n:
	m.G0 = i + 16
	if k <= 0 {
		goto o
	}
	o = k + f
	if uint32(o) < uint32(l2) {
		f = o
		goto j
	}
	E = o
p:
	F = E
q:
	ai = m.G0
	m.G0 = ai + 32
	return F
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = 2147483647
	goto l
m:
	c = i + 12
	if c != 0 {
		goto r
	}
s:
	if b == 0 {
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = r
	if l1 == r {
		goto c
	}
	if 0 <= g {
		goto t
	}
c:
	if c != 0 {
		goto u
	}
v:
	s = 0
	if b == s {
		B = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = -2
	d = 0
a:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if af&-5 != 0 {
		goto w
	}
	C = d
x:
	k = C
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto s
d:
	d = B
	goto a
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	if L != 0 {
		goto y
	}
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	u = b + 4
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if N < 0 {
		goto B
	}
	P = Fn27949(m, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		l = v
		goto e
	}
	Fn27950(m, e)
	a = m.M
	l = v
e:
	if int32(uint32(l)>>5)&1 != 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if Q != 0 {
		goto f
	}
	w = Fn27959(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w == -1 {
		goto f
	}
	Fn27988(m, w, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn27972(m, u, 1, 5000, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if V < 0 {
		goto D
	}
	X = Fn27949(m, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 0 {
		n = y
		goto g
	}
	Fn27950(m, h)
	a = m.M
	n = y
g:
	if int32(uint32(n)>>5)&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
f:
	j = Fn12193(m, b+5012)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if j&-5 != 0 {
		goto F
	}
	switch j {
	case 0:
		goto G
	default:
	case 4:
		goto H
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if ae != 0 {
		goto A
	}
I:
	if c != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 0
	d = g
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2
	goto v
y:
	if c != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = -1
	d = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto M
z:
	if c != 0 {
		goto N
	}
O:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = t
	d = t
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto O
B:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	l = O
	goto e
C:
	if c != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = -6
	d = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto Q
b:
	return 0
D:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	n = W
	goto g
E:
	if c != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = -6
	d = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto S
F:
	if c != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	d = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto U
H:
	if c != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	B = g - ad
	goto d
G:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn27959(m, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if A != -1 {
		goto X
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if ab != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if ac == 0 {
		goto I
	}
	if c != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = -7
	d = 0
	goto a
X:
	Fn27988(m, A, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -7
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	goto W
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto K
w:
	C = -1
	goto x
o:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ah = ag | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ah)
	if 0 <= k {
		E = f
		goto p
	}
	if f != 0 {
		goto aa
	}
	D = -1
ab:
	F = D
	goto q
aa:
	D = f
	goto ab
}
func Fn1066(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, w, u, 0, x, v)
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
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = Fn9574(m, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn11261(m)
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
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9651(m, az, aA, 8524441, 7, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aC - 8
	aD = 25533932
	G = 0
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aE&4 != 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	aI = *(*int32)(unsafe.Add(a, _consts[27]))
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
	N = Fn21493(m)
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
	aT = Fn11307(m, 25533932, d, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
B:
	Fn11805(m, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
i:
	s = 1
	Fn9529(m, s, s)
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
	Fn11805(m, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
l:
	Fn9543(m, 1)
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
	ag = Fn11639(m, e, b - -64)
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
	Fn9538(m, 1, 8506682, 0)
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
		E = 8710982
	}
ab:
	c = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn9537(m, 1, 8680094, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
Z:
	E = 8705109
	goto ab
N:
	c = 8780740
	goto b
M:
	c = 8800673
	goto b
U:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c = 8493992
	goto b
Y:
	c = 8896023
	goto b
X:
	c = 8891287
	goto b
R:
	c = 8414685
	goto b
W:
	c = 8839066
	goto b
V:
	c = 8839331
	goto b
T:
	c = 8869551
	goto b
Q:
	c = 8758555
	goto b
P:
	c = 8494133
	goto b
O:
	c = 8459864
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
	Fn9538(m, 1, 8850927, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
o:
	Fn9591(m, b+48, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
q:
	Fn9591(m, b+48, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
s:
	Fn9591(m, b+48, 5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto t
u:
	Fn9591(m, b+48, 6)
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
	U = 8641286
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = 0
	aX = Fn10008(m, V, V, 8574902, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn21496(m, aZ)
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
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(d) < uint32(aF) {
		goto af
	}
ag:
	k = 0
	goto h
af:
	aG = *(*int32)(unsafe.Add(a, _consts[26]))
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
	q = Fn21495(m, aP, 1, b+16)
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
	aW = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[29])))
	U = aW
	goto ae
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, d, P, Q, n, v, h, R, S, T, U, V, W, w, X, x int32
	var Y, c, Z, aa, ab, i, ac, y, o, ad, ae, af, ag, ah, p, j int32
	var ai, q, aj, ak, al, am, an, z, b, ao, r, A, ap, aq, B, s int32
	var C, ar, as, at, D, au, av, aw, ax, t, u, E, F, G, e, ay int32
	var f, H, I, J, az, K, L, aA, aB, g, aC, aD, N, aE, aF, aG int32
	var k, aH, l int32
	_, _ = az, aA
	O = m.G0
	d = O - 4112
	m.G0 = d
	if l0 != 0 {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
l:
	h = 9909848
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if l1 == 1 {
		goto n
	}
	if l3 < 0 {
		goto d
	}
	j = Fn12423(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	q = Fn12415(m, j, l2, l3, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
p:
	Fn12422(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	z = 0
q:
	b = z
r:
	if b == 0 {
		goto s
	}
	if l5 != 0 {
		goto t
	}
u:
	if l1 == 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if d == 0 {
		goto v
	}
	ap = Fn28022(m, r)
	a = m.M
	if 4096 < uint32(ap+1) {
		goto w
	}
	aq = Fn28016(m, d, r)
	a = m.M
	B = aq
x:
	s = B
f:
	if s == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if C != 0 {
		goto y
	}
z:
	at = Fn28022(m, d)
	a = m.M
	D = at + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if au != 47 {
		goto A
	}
B:
	aw = Fn12583(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
e:
	t = l4 | R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 707
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 708
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto C
	}
D:
	E = l4 | (U<<3|V<<4|S<<1)&254
	if T != 0 {
		goto E
	}
	F = E | 256
F:
	G = t & 1
	e = F | G
	if b == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay != 0 {
		goto G
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e & f
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e & 133921791
	H = int32(uint32(e) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H & f
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(e)>>7) & f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(e)>>4) & f
	I = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = H&6 | int32(uint32(e)>>24)&I
	J = e ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(J)>>12) & f
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(J)>>(uint(I)%32)) & f
g:
	if G != 0 {
		goto H
	}
	L = 0
I:
	aA = Fn12369(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (base.B2i32(aC != 0)|t)&1 != 0 {
		goto J
	}
	Fn12484(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = -1
b:
	Fn12422(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = k
c:
	m.G0 = d + 4112
	return l
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-12)))
	n = Q
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		h = v
		goto m
	}
	goto l
n:
	W = Fn28022(m, l2)
	a = m.M
	if W != l3 {
		goto K
	}
	x = Fn1159(m, l2, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto L
	}
	c = Fn12423(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		p = 0
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto M
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	ac = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ac & 8087648
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = i
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = y
N:
	o = Fn12412(m, c, x, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto O
	}
P:
	Fn12422(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = 0
h:
	b = p
	goto r
K:
	w = 0
	Fn9538(m, 1, 8540610, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		l = w
		goto c
	}
a:
	return 0
L:
	l = 0
	goto c
M:
	if c == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ab&6889572 | 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
Q:
	goto N
O:
	ae = Fn12312(m, c, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		p = c
		goto h
	}
	Fn12410(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto P
o:
	ak = Fn12312(m, j, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		z = j
		goto q
	}
	Fn12410(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto p
s:
	l = 0
	goto c
t:
	Fn12406(m, b, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
v:
	A = Fn28018(m, r)
	a = m.M
	if A != 0 {
		B = A
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
	s = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, _consts[31])) = 68
	s = 0
	goto f
y:
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	av = 47
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(av)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = 707
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 708
	goto D
E:
	F = E
	goto F
G:
	Fn12754(m, b, e)
	a = m.M
	goto g
H:
	az = 25638316
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = K | 2
	L = K
	goto I
J:
	if t&1 != 0 {
		goto R
	}
S:
	if g == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aD != 0 {
		k = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if N == 0 {
		k = g
		goto b
	}
	aE = Fn12689(m, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = aE
	k = g
	goto b
R:
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	goto S
T:
	k = 0
	goto b
}
func Fn1912(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn9530(m, 3, 1, ai+16, 0, f)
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
	Fn9529(m, B, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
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
	am = Fn9553(m, o, b+44, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	I = 0
	Fn9530(m, 9, 2, I, I, o)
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
	ag = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn9530(m, 9, 1, 0, 18, f)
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
	ar = Fn9553(m, p, b+40, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	J = 0
	Fn9530(m, 9, 3, J, J, p)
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
	aw = Fn9553(m, q, b+36, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	K = 0
	Fn9530(m, 9, 4, K, K, q)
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
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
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
	Fn9538(m, 2, 9238263, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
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
func Fn1925(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto l
	}
	k = c
m:
	if k != 0 {
		goto n
	}
	Fn9530(m, 9, 1, 0, 18, e)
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
	Fn9529(m, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	ah = Fn9553(m, n, b+24, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	D = 0
	Fn9530(m, 9, 3, D, D, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, ad+16, 0, e)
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
	aa = Fn9553(m, l, b+28, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	C = 0
	Fn9530(m, 9, 2, C, C, l)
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
	W = *(*int32)(unsafe.Add(a, _consts[34]))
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
	am = Fn9553(m, o, b+20, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	E = 0
	Fn9530(m, 9, 4, E, E, o)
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
	ar = Fn9553(m, p, b+16, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto h
	}
	F = 0
	Fn9530(m, 9, 5, F, F, p)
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
	aw = Fn9553(m, q, b+12, 6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto i
	}
	G = 0
	Fn9530(m, 9, 6, G, G, q)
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
	aB = Fn9553(m, r, b+8, 7)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto j
	}
	H = 0
	Fn9530(m, 9, 7, H, H, r)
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
	aF = Fn9553(m, s, b+4, 8)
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
	Fn2131(m, aK, aL, aM, aN, aO, L, N, K, 2)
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
	Fn9530(m, 9, 8, J, J, s)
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
func Fn2119(m *base.Module, l0 int32, l1 int32) {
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
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if am != 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[35])))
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
								as = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[35])))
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
					aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
					*(*int32)(unsafe.Add(a, uint32(d+3088))) = 0
					*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = aC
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
func Fn2251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, e, A, f, B, g, h, C, j, D, E, w, F, k, G, l int32
	var x, H, y, I, n, d, J, o, K, L, i, N, O int32
	var b, P, Q, p, q, r, s, t, u, v, c, z, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	R = m.G0
	e = R - 16
	m.G0 = e
	A = 112
	b = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	f = int32(uint32(base.I32_wrap_i64(b))>>3) & 127
	if uint32(f) < uint32(A) {
		B = A
	} else {
		B = 240
	}
	g = B - f
	P = base.I64_extend_i32_u(g) << 3
	Q = P + b
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = Q
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b<<(uint(p)%64) | b&q<<(uint(r)%64) | (b&s<<(uint(t)%64) | b&u<<(uint(v)%64)) | (int64(uint64(b)>>(uint(v)%64))&u | int64(uint64(b)>>(uint(t)%64))&s | (int64(uint64(b)>>(uint(r)%64))&q | int64(uint64(b)>>(uint(p)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	if uint64(Q) < uint64(P) {
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c + 1
	} else {
	}
	h = 128 - f
	if uint32(h) <= uint32(g) {
		C = l1 + 80
		if h != 0 {
			base.MemoryCopy(m, C+f, int32(20768272), h)
		} else {
		}
		Fn2250(m, l1, C)
		a = m.M
		if uint32(f^255) < uint32(g) {
			j = h
			for {
				Fn2250(m, l1, j+20768272)
				a = m.M
				D = j + 128
				if uint32(j+255) < uint32(g) {
					j = D
					continue
				}
				break
				break
			}
			E = D
		} else {
			E = h
		}
		w = E
		F = 0
	} else {
		w = 0
		F = f
	}
	k = l1 + 80
	G = g - w
	if G != 0 {
		base.MemoryCopy(m, F+k, w+20768272, G)
	} else {
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z + 128
	l = int32(uint32(base.I32_wrap_i64(z))>>3) & 127
	if 18446744073709551488 <= uint64(z) {
		S = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S + 1
	} else {
	}
	if 112 <= uint32(l) {
		x = 128 - l
		if x != 0 {
			base.MemoryCopy(m, l+k, e, x)
		} else {
		}
		Fn2250(m, l1, k)
		a = m.M
		H = 0
		y = x
	} else {
		H = l
		y = 0
	}
	I = 16 - y
	if I != 0 {
		base.MemoryCopy(m, H+k, y+e, I)
	} else {
	}
	n = -48
	for {
		d = l0 + n
		J = 48
		o = l1 + n
		K = 55
		T = int64(*(*uint8)(unsafe.Add(a, uint32(o+K))))
		*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(T)
		L = 54
		U = int64(*(*uint16)(unsafe.Add(a, uint32(o+L))))
		*(*uint8)(unsafe.Add(a, uint32(d+49))) = uint8(U)
		i = o + J
		V = *(*int64)(unsafe.Add(a, uint32(i)))
		W = int64(uint64(V) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+50))) = uint8(W)
		N = 52
		X = int64(*(*uint32)(unsafe.Add(a, uint32(o+N))))
		*(*uint8)(unsafe.Add(a, uint32(d+51))) = uint8(X)
		Y = *(*int64)(unsafe.Add(a, uint32(i)))
		Z = int64(uint64(Y) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(Z)
		aa = *(*int64)(unsafe.Add(a, uint32(i)))
		ab = int64(uint64(aa) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+53))) = uint8(ab)
		ac = *(*int64)(unsafe.Add(a, uint32(i)))
		ad = int64(uint64(ac) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(ad)
		ae = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(ae)
		O = n + 8
		if O != 0 {
			n = O
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = e + 16
	return
}
func Fn2811(m *base.Module, l0 int32, l1 int32) {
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
	Q = Fn2387(m)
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
	V = Fn28022(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	au = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	q = 0
	Fn26501(m, b+16, b+156, b+100, q, q, q, b+212)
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
	E = Fn28030(m, 23953232, Z)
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 23950596
	Fn25635(m, g, r, b+212)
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
	Fn26501(m, b+8, h, b+100, h, h, h, b+212)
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
	Fn9530(m, k, n, 0, o, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
h:
	u = 1
	Fn9529(m, u, u)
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
	O = Fn28022(m, f+y)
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
	w = Fn9547(m, e, v)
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
	T = Fn25585(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = T
	goto n
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = Fn25781(m, 4106, al)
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
	Fn25474(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[37]))))
	G = an & 1
	goto A
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn25474(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn25474(m, as)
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
func Fn2929(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8837067, 16, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 20851008
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn9625(m, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 2084
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	base.MemoryFill(m, b+4, int32(0), int32(332))
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8647949, 13, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	r = Fn9623(m, b+4, n, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = r
	e = 1
	t = Fn9955(m, 9099686, 12, e, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9955(m, 9065893, 12, 2, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9955(m, 9042726, 13, 4, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9955(m, 9023583, 13, 8, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9030595, 17, 16, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9955(m, 9087972, 18, 32, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9051601, 22, 64, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9024301, 17, 128, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9117406, 22, 256, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9056796, 28, 512, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9071848, 27, 1024, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9041336, 31, 2048, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	S = Fn9955(m, 9013429, 20, f, f, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9096308, 21, 2, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9108282, 24, 1048576, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9105063, 28, 2097152, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9955(m, 9056776, 19, 4194304, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9109940, 15, 0, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = 1
	ae = Fn9955(m, 9090852, 16, g, g, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9094250, 25, 2, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9063602, 20, 3, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9955(m, 9015333, 17, 4, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9163037, 15, 5, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9072977, 20, 6, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9955(m, 9076223, 21, 7, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9109251, 27, 8, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9111291, 32, 9, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9955(m, 9174148, 16, 10, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9955(m, 9077188, 26, 11, 1, l1)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))))
	if ay == 0 {
		goto j
	}
b:
	az = 61
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[44]))))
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>2))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	o = d + 4
	p = t
	goto a
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<2&60)+uint32(_consts[42]))))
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
	r = Fn9507(m, H, I, N, 17)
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(l)%32)))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(as)
	u = 3
	v = 63
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S&v)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(at)
	U = ar << 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S|U)>>6)&v)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U|T<<16)>>12)&v)+uint32(_consts[42]))))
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
	y = Fn9507(m, Z, aa, ae, 17)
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
func Fn3949(m *base.Module, l0 int32, l1 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[45]))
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
	K = Fn9566(m, H, p, 9227552, b+32)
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
	av = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	Fn4099(m, aC, aG, aK)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn9543(m, q)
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
	Fn11881(m, 8548764, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	Fn11881(m, 8467848, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
d:
	Fn9538(m, u, 8519756, 0)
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))))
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
func Fn3992(m *base.Module, l0 int32, l1 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 72
	if F == 8 {
		goto f
	}
	l = k
g:
	H = Fn9566(m, E, l, 8389722, b+48)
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
	Fn9538(m, n, 8505962, 0)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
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
	Fn4099(m, aH, aM, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = 2
	goto b
o:
	y = 2
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	Fn11641(m, i)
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
	ai = Fn11649(m, j)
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
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, w, b, x, y, z, aa, ab, ac, ad, ae, af, ag, ah, g, A int32
	var B, C, i, d, e, D, ai, j, E, aj, k, F, ak, l, G, al int32
	var n, H, am, o, I, an, J, K, ao, L, p, q, ap, N, O, h int32
	var aq, ar, r, s, t, P, Q, R, u, S, v, T, as, at, au, av int32
	var aw, ax, ay, c, U, V, az, aA, aB, aC, aD, aE, aF, aG, f, W int32
	var X, aH, Y int32
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if Z == 1 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aC == 1 {
		goto n
	}
	aF = Fn9493(m, l1, 1, 24)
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
	p = *(*int32)(unsafe.Add(a, _consts[51]))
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if au == 1 {
		goto B
	}
	ax = Fn9493(m, l1, 1, 24)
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
	as = Fn9494(m, l1, 1, 24)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = as
		goto i
	}
a:
	return 0
B:
	av = Fn9504(m, l1, 1, 24)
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
	aA = Fn9494(m, l1, 1, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	goto b
n:
	aD = Fn9504(m, l1, 1, 24)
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
func Fn4645(m *base.Module, l0 int32, l1 int32) {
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
	Fn9529(m, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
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
	b = Fn9493(m, N, 2, 24)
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
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	S = Fn27195(m, Q, b+R, d+R, aA, Q, aB, aC)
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
	g = Fn9495(m, b, 1, e, 24)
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
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	K = 0
	Fn8929(m, K, 8192, 8911708, K)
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
	c = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn9530(m, 3, 1, ai+16, 0, j)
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
	w = Fn9547(m, o, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w != 0 {
		I = w
		goto h
	}
	Fn9530(m, 9, 1, 0, 4, o)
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
	E = Fn9547(m, s, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto i
	}
	Fn9530(m, 9, 2, 0, 4, s)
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
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn9530(m, 9, 1, 0, 18, j)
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
	Fn11878(m, H, 8916859, H)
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
	P = Fn27194(m, at, b+O, d+O, au, h+12)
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
	Fn9538(m, ax, 8926997, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	f = Fn9490(m, e&-8+24)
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
func Fn5042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, d, L, N, b, O, P, Q, R, S, T, U, c, V, W, X int32
	var t, Y, Z, aa, u, ab, ac, v, w, e, i, ad, x, ae, y, af int32
	var ag, ah, n, z, ai, aj, ak, al, A, am, an, ao, j, ap, B, C int32
	var o, f, p, h, D, q, E, F, k, l, G, H, aq, ar, as, r int32
	var at, au, g, av, aw, I, ax, s, ay, J, az int32
	_, _ = P, an
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	P = Fn9987(m, O, 8413250, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
i:
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	W = Fn9565(m, V, 9288489, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto j
	}
	w = -1
k:
	m.G0 = c + 32
	if w == -1 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ad&2 != 0 {
		goto m
	}
	ai = Fn5451(m, b, i, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto d
	}
	Fn9443(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	R = Fn5550(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(N-8)))
	if b != 0 {
		goto n
	}
	goto g
a:
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t != 0 {
		goto o
	}
	u = 0
	ab = Fn5476(m, b, u, d, 9097785, 9357320, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = ab
p:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = v
	w = 0
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	Z = Fn5476(m, b, 0, d, 9097785, 8580701, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = Z
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if A == 0 {
		goto q
	}
	if A&2 != 0 {
		goto e
	}
	j = Fn5463(m, b, d+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 0 {
		goto t
	}
u:
	Fn11750(m, b+136, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = ah
	z = ag
v:
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + n
	goto d
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(ae-y) {
		n = y
		z = x
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, n+z, i, e)
	goto x
q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = Fn5470(m, l0, l1, b, 0, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = Fn5554(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = 3825
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(au)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != 10 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if J&65280 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	goto b
r:
	B = 9123169
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == 0 {
		goto z
	}
	o = j + 1
	f = B
	p = 6
	h = C
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != D {
		k = f
		l = h
		goto c
	}
	if D == 0 {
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
	E = f + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		o = o + q
		f = E
		p = p - q
		h = F
		goto A
	}
	k = E
	l = 0
c:
	G = k
	H = l
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Fn9443(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H-aq == 0 {
		goto e
	}
	goto s
z:
	G = B
	H = 0
	goto B
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if I&65280 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
	goto b
}
func Fn5132(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	R = Fn9987(m, Q, 8413250, 0)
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
	Fn5445(m, d, i, 9068985, 4)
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
	ai = Fn5451(m, b, j, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto d
	}
	Fn9443(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	T = Fn5550(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto i
	}
	Fn5017(m, b)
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
	Fn9530(m, 10, i, o, o, o)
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
	Fn5483(m, d, p, 0)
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
	Fn9443(m, j)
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
	k = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, e)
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
	an = Fn5496(m, l0, l1, b, 0, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn5554(m, b)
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
	D = 9123169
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
	Fn9443(m, k)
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
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn9530(m, D, C, o, o, o)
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
	Fn8929(m, K, 2, 8836444, K)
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
	Fn9529(m, g, -1)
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
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	X = 0
	Fn8929(m, X, 2, 9288405, X)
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
	Fn5445(m, b+8, c, l2, l3)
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
	Fn5487(m, b+8, y, l1, l7)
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
	Fn5445(m, b+8, L+l4, l2, l3)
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
	Fn5487(m, b+8, j, l1, l7)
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
	Fn5481(m, b+8, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
u:
	av = *(*float64)(unsafe.Add(a, uint32(b)+24))
	Fn5480(m, b+8, av)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, b, E, F, G, o, i, H, I, J, K, j, k, e, L int32
	var N, p, O, P, q, r, s, g, l, Q, R, h, S, T, U, t int32
	var V, W, X, Y, Z, aa, ab, u, ac, v, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, w, ao, ap, aq, ar, as, d, at, x, au, y int32
	var av, aw, ax, z, ay, A, az, aA, B, aB, n int32
	var C, D, aC int64
	_, _ = aj, ap
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = l1
	k = f
	e = 0
h:
	L = Fn11261(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if 0 < j {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = as
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aC
l:
	n = 0
c:
	m.G0 = b - -64
	return n
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if at == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	y = au - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if ax == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ay - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn11804(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	B = -1
	if d == 0 {
		n = B
		goto c
	}
	Fn9443(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = B
	goto c
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	j = K
	k = o
	e = i
	goto h
g:
	E = Fn5456(m, l0, c+-36, c+-60)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		d = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G != 36 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = Fn5457(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		d = f
		goto b
	}
	I = Fn5461(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto m
	}
	d = i
	goto b
a:
	return 0
i:
	p = j
n:
	O = Fn5456(m, l0, c+-20, c+-32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch q - 36 {
	case 0, 6:
		goto o
	default:
		d = e
		goto b
	}
p:
	goto j
o:
	r = base.B2i32(q != 36)
	s = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(r == s)&base.B2i32(g <= s) != 0 {
		d = e
		goto b
	}
	if r == 0 {
		goto q
	}
	if g != 2 {
		d = e
		goto b
	}
	h = Fn5463(m, l0, c+-28)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	T = Fn5461(m, l0, c+-24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto r
	}
s:
	Fn9443(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = e
	goto b
f:
	Fn9443(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = p - 1
	if v != 0 {
		p = v
		goto n
	}
	goto p
q:
	l = Fn5457(m, l0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		d = e
		goto b
	}
	Fn9598(m, c+-56, l, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = l
	goto f
t:
	W = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	Fn5462(m, l0, c+-16, t, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn5511(m, c+-16, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9584(m, c+-56, h, aa, c+-16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = h
	goto f
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t&1 == 0 {
		goto t
	}
	goto s
k:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	if l1 == 3 {
		goto u
	}
	al = Fn11261(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	Fn9598(m, l3, e, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = c + -56
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = Fn11308(m, ao, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
u:
	ad = Fn5472(m, l0, c+-16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = e
		goto b
	}
	af = Fn11261(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	Fn9598(m, l3, e, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = Fn11308(m, ai, c+-56)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = c + -16
	goto v
}
func Fn5587(m *base.Module, l0 int32) int32 {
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
	aJ = Fn11418(m, 8852633, 23)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto i
	}
	bF = Fn6310(m)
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
	aH = Fn6310(m)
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
	d = Fn6310(m)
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
	e = Fn9490(m, c)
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
	aX = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(z&65280)>>(uint(ab)%32)))<<1)+uint32(_consts[57]))))
	g = aX ^ z<<(uint(ab)%32)
b:
	au = Fn11418(m, 8820396, 22)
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
	*(*int32)(unsafe.Add(a, uint32(h+-24))) = 9015224
	*(*int32)(unsafe.Add(a, uint32(h+-28))) = ax
	*(*int32)(unsafe.Add(a, uint32(h+-32))) = 9014332
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ba = Fn5476(m, K, K, h+-8, 9029249, 8877353, h+-48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+8)) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = Fn5932(m, ay, base.I32_extend16_s(g&16383), be, ba)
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
	Fn8929(m, az, 8, 8839801, az)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, bk)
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
	Fn9443(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
g:
	bq = Fn6310(m)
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
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32((a6^int32(uint32(J&65280)>>(uint(at)%32)))<<1)+uint32(_consts[57]))))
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
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32((a1^int32(uint32(D&65280)>>(uint(ak)%32)))<<1)+uint32(_consts[57]))))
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(w&V)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[57]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aT^int32(uint32((W^w<<(uint(n)%32))&V)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[57]))))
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
	af = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(A&ae)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[57]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aY^int32(uint32((af^A<<(uint(p)%32))&ae)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[57]))))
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
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((a3^int32(uint32(F&ao)>>(uint(q)%32)))<<(uint(G)%32))+uint32(_consts[57]))))
	aq = 2
	H = E + aq
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ap^F<<(uint(q)%32))&ao)>>(uint(q)%32))^a4)<<(uint(G)%32))+uint32(_consts[57]))))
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
	Fn8929(m, av, 8, 8553912, av)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aw = 1440
	goto u
L:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = Fn5911(m, bu, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if r == 0 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[58])))
	if by == 0 {
		goto N
	}
	aD = 0
	Fn8929(m, aD, 8, 8799431, aD)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
O:
	Fn5910(m, r, 1)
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
	Fn9443(m, d)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	if bi == 0 {
		goto L
	}
	goto w
x:
	Fn28045(m, d)
	a = m.M
	bn = Fn6310(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	j = bn
	goto c
M:
	aC = 0
	Fn8929(m, aC, 8, 8799431, aC)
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
	Fn8929(m, 0, 8, 9233183, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto O
R:
	Fn5910(m, r, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = d
	goto c
Q:
	Fn28045(m, d)
	a = m.M
	goto e
}
func Fn6194(m *base.Module, l0 int32, l1 int32) {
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
	aj = Fn9547(m, y, ai)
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
	Fn9530(m, C, B, 0, z, A)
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
	a2 = Fn28009(m, n+16, b+16, ao)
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
	bb = Fn28009(m, q+16, b+16, av)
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
	Fn11805(m, W+32)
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
	g = Fn9464(m)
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
	Fn9529(m, ae, ae)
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
	ah = Fn9547(m, h, ag)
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
	bq = *(*int32)(unsafe.Add(a, _consts[59]))
	br = Fn10008(m, bq, 0, 8440476, c+16)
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
	bh = Fn28009(m, s+16, b+16, aC)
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
	j = Fn10044(m, i)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = Fn10008(m, aU, 0, 8440695, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
y:
	aX = Fn11774(m, b)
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
	a6 = Fn11774(m, b)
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
	bc = Fn11774(m, b)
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
	Fn9443(m, x)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
t:
	Fn9443(m, ad)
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
func Fn7389(m *base.Module, l0 int32, l1 int32) {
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
	I = Fn12039(m, c)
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
	r = Fn27833(m, 1, n+-4, n+-32, 16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn8929(m, 0, 2, 8568889, n+-48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = Fn9490(m, b&248+24)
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
	Fn9530(m, C, F, 0, E, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	u = 1
	Fn9529(m, u, u)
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
	U = Fn28022(m, o+y)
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
	w = Fn9547(m, q, v)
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
	Fn8929(m, 0, 2, 8518217, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = Fn9490(m, b&-8+24)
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
	f = Fn28022(m, c)
	a = m.M
	g = Fn9490(m, f&-8+24)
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
	h = Fn28022(m, c)
	a = m.M
	i = Fn9490(m, h&-8+24)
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
	j = Fn28022(m, r)
	a = m.M
	k = Fn9490(m, j&-8+24)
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
func Fn7443(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9530(m, d, c, 0, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
e:
	return
d:
	Fn9213(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = Fn7444(m, F, E, base.I32_extend8_s(v), base.I32_extend8_s(w), y, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9216(m, F)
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
	Fn8929(m, W, 8192, 8847316, W)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9538(m, 3, 8602337, 0)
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
	Fn9529(m, 2, 6)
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
	H = Fn9547(m, o, G)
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
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa == ab {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ac == ad {
		goto h
	}
	Fn9537(m, 1, 8869335, 0)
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
	O = Fn9547(m, r, N)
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
	K = Fn9547(m, p, J)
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
	R = Fn9547(m, s, Q)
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
	Fn9538(m, 4, 8602337, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
v:
	Fn9538(m, 5, 8602283, 0)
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
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9530(m, j, n, 0, l, k)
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
	b = Fn9154(m, ag, p, aK&1)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[62]))
	r = Fn11508(m, q, aQ)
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
	Q = Fn28014(m, h, P)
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
	X = Fn28014(m, h, W)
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
	aa = Fn28014(m, h, Z)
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
	ad = Fn28014(m, h, ac)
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
	Fn9529(m, 2, 4)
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
	J = Fn9547(m, u, I)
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
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ak == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[61]))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == an {
		goto i
	}
	Fn9537(m, 1, 8869335, 0)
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
	at = Fn9553(m, v, c+12, O)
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
	T = Fn28014(m, h, S)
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
	d = Fn9154(m, ag, p, aC&1)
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
	aE = Fn9159(m, e, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto V
	}
	Fn9162(m, d)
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
	aM = Fn9159(m, f, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		q = b
		goto e
	}
	Fn9162(m, b)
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
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn9559(m, x, 1)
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
	Fn9535(m, 1, 4, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	H = b + 16
	I = l2
l:
	Fn11805(m, H)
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
	A = Fn9559(m, b, 2)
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
	Fn9535(m, 2, 4, b)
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
	Fn7836(m, B, C, b+32)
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
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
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
	e = Fn9490(m, f&-8+24)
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
	Fn11805(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var e, I, c, J, K, L, N, O, P, Q, R, S, p, T, n, q int32
	var h, r, b, U, V, W, s, i, t, u, v, w, X, o, x, Y int32
	var Z, aa, d, ab, j, ac, ad, ae, y, af, f, z, A, ag, ah, ai int32
	var aj, k, B, ak, al, l, g, am, an, ao, C, ap, D, aq, ar, E int32
	var as, F, at, au, G, av, H, aw, ax int32
	_, _ = ag, ai
	e = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	if l2 == e {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	Fn9537(m, 2, 8757762, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	if l1 == 0 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if K&64 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
g:
	if l3 == 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if N&64 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O + 1
h:
	if l5 != 0 {
		goto l
	}
	ak = Fn7917(m, l2, l1, l4, l3, l6, l0, l8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
i:
	if l7 == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l7)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if am != 0 {
		goto m
	}
	Fn11806(m, g+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
j:
	if l1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D == 0 {
		goto n
	}
	if C&-1008 != 0 {
		goto c
	}
	Fn11215(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	if l3 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if E&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = as - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F == 0 {
		goto o
	}
	if E&-1008 != 0 {
		goto d
	}
	Fn11215(m, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	if l5 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if G&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = H
	if H == 0 {
		goto p
	}
	if G&-1008 != 0 {
		goto b
	}
	Fn11215(m, l5)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	return
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if P&64 == 0 {
		goto q
	}
r:
	R = Fn11261(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	p = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if p == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	n = e
	q = e
	h = e
	r = p
	b = T
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if U&4 != 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = W
	i = V
	t = h
	u = b + 24
v:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch v {
	case 0:
		k = n
		goto k
	default:
		o = b
		x = v
	case 10:
		goto w
	}
x:
	if x&255 == 6 {
		goto y
	}
	d = Fn11655(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = Fn7917(m, l2, l1, l4, l3, d, c, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		f = j
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		f = j
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = j
		goto e
	}
	Fn9443(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = j
e:
	z = f + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto z
	}
	ai = Fn11307(m, A, s, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = z
k:
	B = r - 1
	if B != 0 {
		n = k
		q = i
		h = t
		r = B
		b = u
		goto t
	}
	l = k
	goto i
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q + 1
	goto r
s:
	l = e
	goto i
u:
	s = h
	i = q
	t = h + 1
	u = b + 16
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	o = w + 8
	x = X
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = Fn7917(m, l2, l1, l4, l3, Y, c, l8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
	goto e
z:
	ag = Fn11292(m, A, i, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = z
	goto k
m:
	Fn9640(m, g, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
n:
	Fn11804(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	Fn11804(m, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
p:
	Fn11804(m, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8055(m *base.Module, l0 int32, l1 int32) {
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
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	z = o << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	A = q << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	B = v << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	C = w << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	D = x << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	E = u << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	F = s << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	G = af | (ag | (ah | (ai | (aj | ak) | al | am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	H = an | (ao | (ap | (aq | (ar | (as | (at | au))))))
	e = l1 + 264
	f = l1 + 76
	I = 0
	l = -16
c:
	J = -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))))
	g = I + av
	K = 28 - g
	h = int32(int64(int32(uint32(H)>>(uint(K)%32))) | int64(H<<(uint(g)%32)))
	L = 12
	d = 508
	N = int32(uint32(h)>>(uint(L)%32)) & d
	aw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	O = 19
	P = int32(uint32(h)>>(uint(O)%32)) & d
	ax = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	Q = 5
	R = int32(uint32(h)>>(uint(Q)%32)) & d
	ay = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	S = 127
	T = 2
	U = h & S << (uint(T) % 32)
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[84])))
	i = int32(int64(G<<(uint(g)%32)) | int64(int32(uint32(G)>>(uint(K)%32))))
	V = int32(uint32(i)>>(uint(O)%32)) & d
	aA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	W = int32(uint32(i)>>(uint(L)%32)) & d
	aB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	X = int32(uint32(i)>>(uint(Q)%32)) & d
	aC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	Y = i & S << (uint(T) % 32)
	aD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	Z = aw | ax | ay | az | aA | aB | aC | aD
	*(*int32)(unsafe.Add(a, uint32(f+J))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+J))) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[89])))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	aG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	aI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	aL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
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
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, i, t, T, U, V, W, u, c, k, v, X, Y, Z, aa, w int32
	var d, l, x, ab, ac, ad, ae, y, e, n, z, af, ag, ah, ai, A int32
	var f, o, B, C, aj, ak, al, D, am, an, E, F, G, ao, j, ap int32
	var H, aq, ar, as, at, I, au, g, b, J, av, aw, ax, K, h, L int32
	var p, ay, az, aA, aB, aC, q, N, aD, aE, O, aF, P, Q, R, aG int32
	var S, aH, aI, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		c = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(t) {
		c = i
		goto b
	}
	U = Fn8232(m, l0, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = W | 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	c = u
b:
	if c&2 != 0 {
		d = c
		goto c
	}
	k = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		d = c
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) <= uint32(v) {
		d = c
		goto c
	}
	Y = Fn8232(m, k, k, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = aa | 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	d = w
c:
	if d&16 != 0 {
		e = d
		goto d
	}
	l = l0 + 56
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x == 0 {
		e = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(ab) <= uint32(x) {
		e = d
		goto d
	}
	ac = Fn8232(m, l, l, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ae | 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	e = y
d:
	if e&32 != 0 {
		f = e
		goto e
	}
	n = l0 - -64
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 0 {
		f = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(af) <= uint32(z) {
		f = e
		goto e
	}
	ag = Fn8232(m, n, n, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = ai | 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	f = A
e:
	if f&4 != 0 {
		g = f
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		g = f
		goto f
	}
	j = l0 + 16
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap&4 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(H) {
		goto g
	}
	ar = Fn8232(m, j, j, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		I = 0
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at | 4
g:
	I = 1
q:
	if I == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = au
f:
	if g&8 == 0 {
		goto s
	}
t:
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if R == 0 {
		r = Q
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aG) <= uint32(R) {
		r = Q
		goto i
	}
	S = l0 + 40
	aH = Fn8232(m, S, S, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = base.B2i32(aH != 0)
i:
	return r
a:
	return 0
l:
	return 0
m:
	return 0
n:
	return 0
o:
	return 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(o) < uint32(B) {
		goto u
	}
	E = f
	F = o
	G = B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	g = E
	goto f
u:
	C = l0 + 32
	aj = Fn8232(m, C, C, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		D = al | 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = D
		am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		E = D
		F = an
		G = am
		goto v
	}
	return 0
r:
	return 0
s:
	if s != 0 {
		goto w
	}
	P = g
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P | 8
	goto t
w:
	b = s
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(av) <= uint32(J) {
		goto h
	}
	aw = Fn8232(m, b, b, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != K {
		goto z
	}
j:
	q = b
A:
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[aD].(func(*base.Module, int32, int32))(m, l2, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if N != 0 {
		q = N
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	return 0
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aF
	goto x
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		b = O
		goto y
	}
	goto B
z:
	h = K
C:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ay) <= uint32(p) {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[az].(func(*base.Module, int32, int32))(m, l2, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[aB].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if L != b {
		h = L
		goto C
	}
	goto j
	goto j
}
func Fn8339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, c, h, Q, r, s, R, d, t, S int32
	var T, i, U, e, V, W, X, j, u, Y, Z, k, aa, f, ab, ac int32
	var ad, v, ae, l, n, af, w, ag, ah, x, ai, o, p, aj, y, ak int32
	var g, z, A, al, B, am, an, C, ao, ap, q, aq, D, E, ar, as int32
	var F, G, H, at, au, av, aw, I int32
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	N = Fn9565(m, K, 8389276, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	h = c - 10
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto c
	}
	t = Fn11261(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 10 {
		goto g
	}
	e = d
h:
	Fn11806(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = t
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z == 10 {
		goto i
	}
	f = j
j:
	Fn11806(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = u
k:
	v = c + -64
	Fn11805(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c-56))) = w
	*(*int32)(unsafe.Add(a, uint32(c-60))) = af
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	if w&65280 != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah == 0 {
		goto d
	}
	x = c - 48
	Fn11805(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c-40))) = y
	*(*int32)(unsafe.Add(a, uint32(c-44))) = aj
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	if y&65280 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
d:
	g = c - 280
	*(*int32)(unsafe.Add(a, uint32(c-32))) = 0
	z = c - 16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto n
	}
o:
	B = 4
	am = Fn9498(m, 255, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 6516
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 6515
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 6517
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+360))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if D != 0 {
		goto p
	}
	E = 0
q:
	*(*int32)(unsafe.Add(a, uint32(q)+360)) = aq&-524289 | E
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if D != 0 {
		goto r
	}
	G = 100000000
s:
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = G
e:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(H)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = Fn8352(m, at, as, ar, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	I = B
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
b:
	m.G0 = b + 48
	return
a:
	return
f:
	r = 2
	s = 0
	Fn8929(m, s, r, 8403597, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = r
	goto t
u:
	W = Fn9646(m, i, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if U != 0 {
		goto u
	}
	e = i + 8
	goto h
v:
	ac = Fn9646(m, k, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	goto k
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aa != 0 {
		goto v
	}
	f = k + 8
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	goto m
n:
	Fn9443(m, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	E = 524288
	goto q
r:
	G = 0
	goto s
	goto e
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9465(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(x)
	aq = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = Fn10041(m, z, c, b - -64, 1, b+48)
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
	Fn9443(m, c)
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
	J = Fn11649(m, b - -64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	Fn11805(m, b - -64)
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
	Fn9221(m, l0, 0, 2, 1, 39, 9290868, b)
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
	Fn9221(m, l0, r, 2, r, 77, 8438665, b+32)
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
	Fn11805(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = Fn9465(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(k)
	ar = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	U = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = Fn10041(m, V, d, b - -64, k, k)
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
	Fn9443(m, d)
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
	ak = Fn11668(m, b - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto m
	}
n:
	Fn11805(m, b - -64)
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
	Fn9221(m, l0, 0, 2, 1, 39, 9100657, b+u)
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
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, j, k, S, T, u, U, v, b, w, V, x, d, e, l int32
	var y, z, A, n, W, B, X, Y, Z, C, D, aa, ab, h, ac, ad int32
	var ae, o, p, E, F, f, g, q, G, H, I, r, af, J, ag, ah int32
	var ai, K, L, aj, ak, i, al, am, an, s, t, N, O, P, Q, ao int32
	var ap, aq int64
	R = l1
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j + 1
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(j) < uint32(k) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = k << 2
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = Fn9491(m, T, k*112)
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
	V = *(*int32)(unsafe.Add(a, _consts[104]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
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
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	l = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = n
	W = *(*int32)(unsafe.Add(a, uint32(d)+124))
	B = Fn9491(m, W, A)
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
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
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
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = r
	af = *(*int32)(unsafe.Add(a, uint32(f)+124))
	J = Fn9491(m, af, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = J
	K = J
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[102]))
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
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, j, k, S, T, u, U, v, b, w, V, x, d, e, l int32
	var y, z, A, n, W, B, X, Y, Z, C, D, aa, ab, h, ac, ad int32
	var ae, o, p, E, F, f, g, q, G, H, I, r, af, J, ag, ah int32
	var ai, K, L, aj, ak, i, al, am, an, s, t, N, O, P, Q, ao int32
	var ap, aq int64
	R = l1
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j + 1
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(j) < uint32(k) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = k << 2
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = Fn9491(m, T, k*112)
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
	V = *(*int32)(unsafe.Add(a, _consts[104]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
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
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	l = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = n
	W = *(*int32)(unsafe.Add(a, uint32(d)+124))
	B = Fn9491(m, W, A)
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
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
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
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = r
	af = *(*int32)(unsafe.Add(a, uint32(f)+124))
	J = Fn9491(m, af, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = J
	K = J
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[102]))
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
func Fn10103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, O, g, h, y, P, z, Q, R, r, S, A, T, B, U, V int32
	var C, W, D, X, Y, o, Z, aa, s, ab, E, ac, F, ad, ae, af int32
	var ag, ah, p, ai, t, aj, ak, al, u, am, an, ao, ap, d, v, G int32
	var j, H, aq, ar, as, at, au, i, av, q, aw, ax, ay, I, az, e int32
	var k, aA, w, aB, J, aC, K, aD, aE, f, l, n, x, aF, L, aG int32
	var aH, aI, N, aJ, aK, b int32
	c = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	if y != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h&255 != 1 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+16))
	o = Fn10055(m, X, Y, 512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if o == 0 {
		goto o
	}
	if h&255 == 1 {
		u = o
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(af+l1))) = o
	d = o
g:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if G&6 != 0 {
		goto h
	}
	if G != 1 {
		goto h
	}
	j = v
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if H != 6 {
		goto q
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = Fn11586(m, d, as, l2, g+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	e = at
c:
	k = 0
	if h&6 == k {
		f = e
		l = d
		n = k
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = l4 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aB == 0 {
		f = e
		l = d
		n = k
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		f = e
		l = d
		n = k
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	f = e
	l = d
	n = k
d:
	x = 0
	if f == x {
		b = x
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF != 0 {
		goto r
	}
	switch l2 - 3 {
	case 0, 2:
		b = x
		goto a
	default:
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if n == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&2 != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	N = aI + l1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ+l1+8))) = aK
j:
	b = f
a:
	m.G0 = g + 16
	return b
f:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = Fn11586(m, u, an, l2, g+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	f = ao
	l = u
	n = 1
	goto d
k:
	if h&255 != 1 {
		d = p
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	t = ai + l1
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if aj != p {
		u = p
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+4)))
	al = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	b = ak
	goto a
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+ag)))
	p = ah
	goto k
l:
	if y != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = Fn10051(m, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if z != 0 {
		p = z
		goto k
	}
	if h&6 == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = l4 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if S == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	B = T - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = c
		goto a
	}
b:
	return 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	D = *(*int32)(unsafe.Add(a, uint32(W+l1)))
	if D != 0 {
		d = D
		goto g
	}
	goto n
o:
	if h&6 == 0 {
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = l4 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ab == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ac - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = c
	goto a
e:
	i = Fn11655(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	q = Fn11586(m, d, i, l2, g+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if i == 0 {
		e = q
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ax&64 != 0 {
		e = q
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		e = q
		goto c
	}
	Fn9443(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	e = q
	goto c
h:
	j = l4 + v
	goto p
q:
	if h&255 != 8 {
		goto e
	}
	if H != 0 {
		goto e
	}
	Fn10105(m, v, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar != 6 {
		goto e
	}
	goto i
	goto i
}
func Fn10667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, ai, aj, q, G, H, ak, I, e, al, am, an, f, ao, g, ap int32
	var aq, j, ar, c, J, as, at, k, l, au, av, r, aw, K, s, t int32
	var u, L, N, O, v, P, w, ax, x, y, Q, ay, R, z, S, n int32
	var o, az, T, aA, aB, U, A, V, B, h, aC, aD, aE, W, X, aF int32
	var aG, aH, aI, aJ, aK, b, aL, aM, aN, i, Y, aO, aP, d, Z, aa int32
	var ab, aQ, C, ac, aR, p, aS, ad, aT, D, E, aU, ae, aV, aW, F int32
	var aX, af, aY, ag, aZ, a0, a1, a2 int32
	var a3, a4 int64
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aj
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if G != 8 {
		goto o
	}
	I = q
p:
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if al != ao {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= g {
		W = g
		goto g
	}
	if 0 < g {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	if g != -1 {
		goto r
	}
	x = j
s:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(Q|ay)<<2)))
	if R == -1 {
		goto t
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == c {
		B = z
		goto h
	}
	n = z
	o = S
u:
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if az != Q {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aA {
		goto e
	}
	aB = Fn28009(m, o+16, c+16, T)
	a = m.M
	if aB == 0 {
		B = n
		goto h
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto v
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != c {
		n = A
		o = V
		goto u
	}
	B = A
h:
	h = B
i:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD - h - 2
	d = h
c:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z&65280 == 0 {
		p = d
		goto j
	}
	if Z&255 == 10 {
		goto w
	}
	C = d
x:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
	p = C
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ad))) = a4
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aX == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = aY - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn11804(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = m.G0
	m.G0 = a2 + 32
	return a1 + 28
n:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if ae&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	goto b
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	b = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aH, 3, f, l0+aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+aM {
		d = b
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aN != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto y
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn9486(m, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	goto b
g:
	X = W + e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aF != 0 {
		d = X
		goto c
	}
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 1
	goto b
o:
	if G != 10 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ak != 8 {
		goto l
	}
	I = H + 8
	goto p
q:
	if g&2 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	W = aq
	goto g
r:
	J = -2 - g
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(as*24) <= uint32(J) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = at + J
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == c {
		d = k
		goto c
	}
	if l == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != av {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != aw {
		goto d
	}
	K = 16
	s = 0
	if r == s {
		w = s
		goto m
	}
	t = l + K
	u = c + K
	L = r
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto A
	}
	w = N - O
m:
	if w == 0 {
		d = k
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = ax
	goto s
A:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto z
	}
	w = s
	goto m
t:
	h = 0
	goto i
v:
	h = 0
	goto i
f:
	return 0
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aa + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aQ == 0 {
		p = ab
		goto j
	}
	C = ab
	goto x
}
func Fn10670(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = Fn28009(m, o+16, c+16, Q)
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
	Fn9486(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn10727(m *base.Module, l0 int32, l1 int32) int32 {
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
	at = Fn28009(m, k+16, i+16, L)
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
	Fn10071(m, d, 8405036)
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
	Fn10099(m, l0)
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
	E = *(*int32)(unsafe.Add(a, _consts[107]))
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
	ag = Fn11551(m, af, q)
	a = m.M
	r = ag
h:
	if r != 0 {
		goto a
	}
	goto o
C:
	ab = Fn10033(m)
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
	Fn10069(m, d)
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
	H = Fn11286(m, g)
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
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9486(m, n)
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
func Fn11316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, as, e, L, at, N, r, O, s, au, k, t, u, i, v, P int32
	var w, f, x, Q, y, av, z, aw, A, B, C, R, S, T, D, U int32
	var E, V, l, F, G, d, H, b, n, W, ax, X, ay, Y, az, aA int32
	var aB, aC, Z, aa, j, aD, aE, I, J, aF, o, c, ab, ac, aG, ad int32
	var g, K, ae, af, aH, aI, ag, ah, ai, h, aJ, aj, ak, al, aK, am int32
	var an, ao, ap, aL, aM, aN, aO, aq, aP, aQ, ar, p int32
	q = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == q {
		goto i
	}
	r = L
j:
	O = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(s+(au|r)<<2)))
	if k == O {
		p = O
		goto c
	}
	t = k + s
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == u {
		d = u
		H = k
		b = t
		n = q
		goto e
	}
	v = u
	w = k
	x = t
	y = q
	i = v
	P = w
	f = x
	Q = y
k:
	if i == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if av != r {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != aw {
		goto a
	}
	A = 0
	if z == A {
		E = A
		goto f
	}
	B = i + 16
	C = l1 + 16
	R = z
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S == T {
		goto m
	}
	E = S - T
f:
	if E != 0 {
		goto a
	}
	d = i
	H = P
	b = f
	n = Q
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W&64 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	X = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto d
	}
	if W&128 != 0 {
		goto n
	}
	Fn9443(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(az+(aA|aB)<<2))) = Y
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = aa - Z
	aD = base.I32_div_u_s(H, int32(24))
	if j != aD {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j == 0 {
		c = j
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = j
	J = aE + aa*24 - 40
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aF != 0 {
		c = I
		goto h
	}
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if o != 0 {
		I = o
		J = J - 24
		goto q
	}
	c = o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ab) < uint32(c) {
		goto r
	}
	ac = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aG == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[108]))
	if ad == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[109]))
	K = 12
	ae = ad * K
	af = ae - K
	aH = base.I32_div_u_s(af, K)
	if aH&1 == 0 {
		goto t
	}
	ai = g
u:
	if uint32(af) < 12 {
		goto b
	}
	h = ai
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aJ {
		goto w
	}
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aK {
		goto y
	}
z:
	ap = h + 24
	if ap != g+ae {
		h = ap
		goto v
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto A
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	p = ar
c:
	m.G0 = e + 16
	return p
i:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11775(m, l1+16, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	r = N
	goto j
B:
	d = G
	H = l
	b = F
	n = f
	goto e
a:
	V = -1
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == V {
		p = V
		goto c
	}
	F = l + s
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != l1 {
		v = G
		w = l
		x = F
		y = f
		i = v
		P = w
		f = x
		Q = y
		goto k
	}
	goto B
m:
	D = 1
	U = R - D
	if U != 0 {
		B = B + D
		C = C + D
		R = U
		goto l
	}
	E = A
	goto f
n:
	Fn28045(m, d)
	a = m.M
	goto d
g:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	goto p
r:
	ac = ab
	goto s
t:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aI {
		goto C
	}
D:
	ai = g + 12
	goto u
C:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ag) < uint32(c) {
		goto E
	}
	ah = c
F:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	goto D
E:
	ah = ag
	goto F
w:
	aj = h + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ak) < uint32(c) {
		goto G
	}
	al = c
H:
	*(*int32)(unsafe.Add(a, uint32(aj))) = al
	goto x
G:
	al = ak
	goto H
y:
	am = h + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(an) < uint32(c) {
		goto I
	}
	ao = c
J:
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	goto z
I:
	ao = an
	goto J
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aP].(func(*base.Module, int32))(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	p = aq
	goto c
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn11361(m, l0, l1, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	Fn11391(m, O, l1)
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
	s = Fn11361(m, l0, l1, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if s == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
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
	Q = Fn11361(m, l0, l1, 0)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[111]))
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[112]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[112]))))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[112]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[112]))))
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
	Fn11391(m, s, l1)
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
	Fn11391(m, t, l1)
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
	aH = Fn11364(m, l0, l1, l2, r+8)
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
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[112]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[112]))))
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
	K = Fn11361(m, l2, i, 0)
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
	aZ = Fn11362(m, d, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aw = d
		goto p
	}
	Fn11391(m, d, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11391(m, K, i)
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
	aW = Fn11361(m, l0, l1, 0)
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
func Fn11567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, d, g, j, k, l, E, h, n, F, e, G, H, I, o int32
	var J, K, p, L, q, N, r, O, P, Q, R, s, c, t, u, S int32
	var T, v, w, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var x, ah, y, ai, aj, z, ak, al, am, an, ao, A, ap, aq, ar, as int32
	var at, B, au, av, aw, ax, ay, f int32
	var i, az, C float64
	D = m.G0
	b = D - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if g != 0 {
		goto i
	}
	Fn11569(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	f = 0
d:
	m.G0 = b + 32
	return f
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if av&-1008 != 0 {
		goto e
	}
	Fn11215(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	Fn11805(m, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11805(m, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = 25638056
	goto d
i:
	if l1 != 0 {
		goto l
	}
	o = 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if l2 == 3 {
		goto n
	}
	x = d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 0
	Fn10039(m, ah, l0, x, l3, 1, b+16, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	if z == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if al&-1008 != 0 {
		goto f
	}
	Fn11215(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	Fn11805(m, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ao != 0 {
		f = l3
		goto d
	}
	A = 0
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap != 0 {
		f = A
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn11878(m, 0, 8413821, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = A
	goto d
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&65280 == 0 {
		e = l1
		goto g
	}
	if j&255 == 10 {
		goto q
	}
	h = l1
r:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	e = h
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = I
	goto m
q:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if E == 0 {
		e = l
		goto g
	}
	h = l
	goto r
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = 0
	Fn10039(m, K, l0, d, l3, 1, b+16, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if q != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P&-1008 != 0 {
		goto h
	}
	Fn11215(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	Fn11805(m, b+16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto j
	}
a:
	return 0
u:
	s = q
	c = l3
v:
	t = s & 255
	if base.B2i32(t != 10) == 0 {
		goto w
	}
	switch t - 3 {
	case 0:
		goto b
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	default:
		goto c
	}
s:
	goto u
t:
	Fn11600(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	s = S
	c = u + 8
	goto v
b:
	Fn11805(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = ag
	goto o
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == 0 {
		goto c
	}
	goto b
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if ad != 0 {
		goto b
	}
	goto c
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab == 0 {
		goto c
	}
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if X == 3283 {
		goto b
	}
	Y = Fn11669(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	goto b
z:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 1 < uint32(w) {
		goto b
	}
	if w == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U == 48 {
		goto c
	}
	goto b
y:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto D
	}
	C = i
E:
	if base.F64_eq(C, float64(0)) != 0 {
		goto c
	}
	goto b
D:
	Fn11645(m, 18)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)))
	C = az
	goto E
p:
	Fn11600(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
k:
	Fn11600(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, av, aw, ax, G, ay, az, u, H, I, aA, J, v, K, L int32
	var N, aB, aC, w, O, aD, aE, x, P, Q, aF, R, y, S, T, z int32
	var aG, aH, aI, i, d, aJ, U, aK, e, aL, V, aM, W, aN, aO, aP int32
	var g, aQ, X, aR, A, B, Y, Z, aa, l, ab, n, ac, aS, aT, aU int32
	var aV, aW, aX, aY, o, h, aZ, ad, a0, C, D, ae, af, ag, p, ah int32
	var q, ai, a1, a2, aj, a3, j, k, a4, ak, a5, al, r, f, a6, am int32
	var a7, E, F, an, ao, ap, s, aq, t, ar, as, a8, a9, at, au, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi int32
	_ = aV
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if l0 == 88 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l0 == 120 {
		goto m
	}
	aB = Fn12128(m, l1, c+-16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	w = 9357320
n:
	O = c + -40
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aD != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aE-x) < 4 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = x + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(P) < uint32(aF-Q) {
		y = P
		S = 0
		goto o
	}
g:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(R)
	y = 0
	S = R
o:
	if O != 0 {
		goto p
	}
q:
	if S == 0 {
		goto r
	}
	z = 9357320
s:
	aG = Fn12128(m, l1, c+-32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto t
	}
	if l0 == 120 {
		goto u
	}
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aX == 8 {
		goto w
	}
x:
	Fn11805(m, c+-16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11805(m, c+-32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aj = 0
	Fn11878(m, aj, 8652735, aj)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
l:
	av = Fn12128(m, l1, c+-16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	Fn10011(m, c+-16)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	return
m:
	G = c + -36
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ay != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(az-u) < 4 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = u + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(H) < uint32(aA-I) {
		v = H
		K = 0
		goto y
	}
h:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(J)
	v = 0
	K = J
y:
	if G != 0 {
		goto z
	}
A:
	if K == 0 {
		goto B
	}
	N = 9357320
C:
	w = N
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(G))) = v
	goto A
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + v + 1
	N = L
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	goto q
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + y + 1
	z = T
	goto s
t:
	Fn11805(m, c+-16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9490(m, i&-8+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	U = d + 16
	if i != 0 {
		goto D
	}
E:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(i+U))) = uint8(aK)
	e = Fn10044(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto c
	}
	if V&128 != 0 {
		goto F
	}
	Fn9443(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	if aO != 0 {
		goto G
	}
	if e == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	if g != e {
		goto H
	}
I:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aS&268435539 == 0 {
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 8571002, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn11805(m, c+-32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
D:
	base.MemoryCopy(m, U, w, i)
	goto E
F:
	Fn28045(m, d)
	a = m.M
	goto c
G:
	Fn11805(m, c+-32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
J:
	aV = Fn9574(m, c+-16, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto v
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aQ&1 != 0 {
		goto K
	}
	aa = e
L:
	l = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(l == g)
	if l == g {
		n = ab
		goto d
	}
	if l != 0 {
		aa = l
		goto L
	}
	n = ab
d:
	ac = n
M:
	if ac == 0 {
		goto i
	}
	goto I
K:
	X = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if X == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	A = aR
	B = X - 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = base.B2i32(Y == g)
	if Y == g {
		n = Z
		goto d
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto O
	}
	n = Z
	goto d
N:
	ac = 0
	goto M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Fn9490(m, j&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ak = k + 16
	if j != 0 {
		goto P
	}
Q:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ak))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = *(*int32)(unsafe.Add(a, uint32(al)+16))
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	if r != f {
		goto R
	}
	at = al
	au = f
S:
	ba = *(*int32)(unsafe.Add(a, _consts[111]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	Fn9650(m, au, at, bb, c+-56)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn11805(m, c+-56)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if be == 8 {
		goto T
	}
k:
	Fn10011(m, c+-16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	if o == h {
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aZ&1 != 0 {
		goto U
	}
	ag = o
V:
	p = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(p == h)
	if p == h {
		q = ah
		goto e
	}
	if p != 0 {
		ag = p
		goto V
	}
	q = ah
e:
	ai = q
W:
	if ai != 0 {
		goto j
	}
	goto x
U:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if ad == 0 {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+288))
	C = a0
	D = ad - 1
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	af = base.B2i32(ae == h)
	if ae == h {
		q = af
		goto e
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto Y
	}
	q = af
	goto e
X:
	ai = 0
	goto W
P:
	base.MemoryCopy(m, ak, z, j)
	goto Q
R:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a6&1 != 0 {
		goto Z
	}
	ap = r
aa:
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == f)
	if s == f {
		t = aq
		goto f
	}
	if s != 0 {
		ap = s
		goto aa
	}
	t = aq
f:
	ar = t
ab:
	if ar&1 != 0 {
		goto ac
	}
	as = 25640016
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = a9
	au = a8
	goto S
Z:
	am = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if am == 0 {
		goto ae
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	E = a7
	F = am - 1
af:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = base.B2i32(an == f)
	if an == f {
		t = ao
		goto f
	}
	if F != 0 {
		E = E + 4
		F = F - 1
		goto af
	}
	t = ao
	goto f
ae:
	ar = 0
	goto ab
ac:
	as = 25639892
	goto ad
T:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9979(m, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn12389(m *base.Module, l0 int32, l1 int32) {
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
	Fn12227(m, e, H, f, h)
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
	b = Fn12402(m, l1, e+12)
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
	P = Fn12308(m, b, 23248868)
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
	Q = Fn12325(m, j, z)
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
	U = Fn12402(m, l1, e+12)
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
	Fn12396(m, l1, 110, 8829252)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto b
	}
c:
	return
o:
	Fn12391(m, l1)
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
	Fn12227(m, e, X, Z+(f-N), k)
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
	Fn12391(m, l1)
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
	Fn12396(m, l1, 110, 8829252)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn13013(m, l0, C, 3069, 2, ah, o, o, 9342825, g)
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
	aN = Fn12877(m, aM)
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
	aA = Fn12879(m, bt, az-1, aw)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn12877(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bz = Fn12875(m, aB, e, 0, bx, by, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn12878(m, aB, bz, q)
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
	bN = Fn12880(m, bM, q, e, aA)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bQ = Fn12881(m, bP, q, d, aA)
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
	aS = Fn12292(m, h, i, j, y, ae^B+base.I32_rotl(ae, int32(24)), l+12)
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
	ai = Fn12880(m, aX, e, 0, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2 = Fn12875(m, aZ, ai, d, a0, a1, b)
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
	a9 = Fn12875(m, a5, ai, d, a7, a8, E)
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
	be = Fn12875(m, ap, e, 0, bc, bd, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn12878(m, ap, be, d)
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
	bn = Fn12875(m, bj, e, 0, bl, bm, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bq = Fn12878(m, bp, bn, d)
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
	bH = Fn12875(m, aF, e, 0, bF, bG, I)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn12878(m, aF, bH, q)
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
	bU = Fn12878(m, bT, e, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aJ = 1
	goto A
}
func Fn14021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3303, 8411470)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 50, 329, j, j)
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
	Fn15908(m, H, 8976964, 3308)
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
	Fn16527(m, g, 9045)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3326, 8411470)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 50, 159, n, n)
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
	f = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9380
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9380
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 9380
	goto m
r:
	if b == 0 {
		goto s
	}
	d = Fn15905(m, b, 8976964, 3335)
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
	A = Fn16165(m, e+12, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15908(m, d, 8976964, 3347)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	am = Fn16519(m, al, A, l1)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3331, 8411470)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 50, 240, o, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = o
	goto b
t:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3336, 8411470)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 524303, p, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = p
	goto b
u:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3341, 8411470)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 0
	Fn13998(m, l0, 50, 159, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15908(m, d, 8976964, 3342)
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
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3350, 8411470)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 113, 1113, B, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn14353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8986674, 315, 8703719)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 32, 101, k, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = k
	goto b
m:
	aj = Fn27955(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != -1 {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8986674, 371, 8703719)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn15028(m, 2, an, 9256149, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8986674, 373, 8703719)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 32, 524290, C, C)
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
	q = 9005980
u:
	if l2&8 != 0 {
		f = q
		goto f
	}
	r = 6
	s = l2 & r
	if s == r {
		f = 9227529
		goto f
	}
	if s == 0 {
		goto q
	}
	if l2&4 != 0 {
		goto v
	}
	t = 8623239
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
	V = Fn28022(m, y)
	a = m.M
	if l3 == 0 {
		goto A
	}
	z = Fn15918(m, l3, d+12)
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
	O = Fn27952(m, c)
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
	J = Fn27976(m, c)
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
	I = Fn27949(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		i = l
		goto g
	}
	Fn27950(m, c)
	a = m.M
	i = l
g:
	b = base.B2i32(int32(uint32(i)>>4)&1 != 0)
	goto b
d:
	E = Fn27975(m, c, l2, 0)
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
	S = Fn27952(m, c)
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
	q = 9227542
	goto u
v:
	t = 8425811
	goto w
y:
	x = u
	y = v
	goto z
A:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8986674, 329, 8703719)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786690, j, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = j
	goto b
B:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8986674, 335, 8703719)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn15028(m, 2, ac, 9235588, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8986674, 338, 8703719)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 32, 524290, A, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14386(m *base.Module, l0 int32) int32 {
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
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8974875, 231, 8486238)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 3, 109, U, U)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn15905(m, 328, 8974875, 324)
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
func Fn14467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, bU, bV, bW, bX, t, as, Q, d, R, bY, u, v, at int32
	var au, bZ, av, b0, aw, b1, S, T, w, U, b2, ax, b3, V, g, ay int32
	var az, b4, aA, e, h, aB, x, aC, aD, aE, aF, aG, aH, aI, aJ, y int32
	var l, z, n, aK, aL, aM, aN, o, A, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, b5, b6, b7, B, b8, C, W, i, j, k, a0 int32
	var X, a1, a2, a3, a4, D, a5, Y, a6, Z, a7, aa, a8, ab, a9, ac int32
	var ba, ad, ae, bb, bc, bd, E, F, G, H, p, I, be, bf, bg, af int32
	var bh, bi, bj, ag, bk, J, K, L, ah, bl, bm, bn, bo, ai, bp, bq int32
	var br, bs, bt, aj, bu, ak, bv, bw, N, al, bx, q, r, by, b9, ca int32
	var bz, bA, bB, cb, bC, cc, bD, am, bE, bF, bG, cd, bH, ce, s int32
	var bI, O, bJ, cf, cg, bK, ch, ci, P, bL, cj, ck, bM, cl, cm, bN int64
	var an, ao, ap, cn, co, bO, aq, bP, cp, cq, bQ, cr, bR, cs, bS, bT int64
	var ar int64
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if b == c {
		goto e
	}
	f = b << 1
	bU = Fn14412(m, l1, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if bU == 0 {
		s = c
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bW ^ bX
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 < b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	aZ = c
g:
	b5 = Fn14412(m, l0, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 == 0 {
		s = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b7
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = b8 + b<<2
	W = 0
	if b <= W {
		goto h
	}
	if 4 <= uint32(b) {
		goto i
	}
	F = B
	G = C
	H = t
	p = b
	I = W
j:
	if p&1 != 0 {
		goto k
	}
	bh = F
	bi = G
	bj = H
	ag = I
	bk = p
l:
	if p == 1 {
		ak = ag
		goto c
	}
	J = bh
	K = bi
	L = bj
	ah = ag
	bl = bk
m:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = bm - ah
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bn - bo
	ai = 4
	bp = *(*int32)(unsafe.Add(a, uint32(K+ai)))
	bq = base.B2i32(uint32(bn) < uint32(bo)) + base.B2i32(uint32(bm) < uint32(ah))
	br = bp - bq
	bs = *(*int32)(unsafe.Add(a, uint32(L+ai)))
	*(*int32)(unsafe.Add(a, uint32(J+ai))) = br - bs
	bt = base.B2i32(uint32(br) < uint32(bs)) + base.B2i32(uint32(bp) < uint32(bq))
	aj = 8
	bu = bl - 2
	if bu != 0 {
		J = J + aj
		K = K + aj
		L = L + aj
		ah = bt
		bl = bu
		goto m
	}
	ak = bt
c:
	bv = ak
n:
	bw = 1
	if b <= 0 {
		s = bw
		goto a
	}
	N = aZ - bv
	al = N ^ -1
	bx = 0
	if b != 1 {
		goto o
	}
	bE = bx
p:
	bF = bE << 2
	bG = B + bF
	cd = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = bF + C
	ce = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cd&al | ce&N
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
q:
	s = 1
a:
	return s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto q
b:
	return 0
f:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4 <= uint32(f) {
		goto r
	}
	T = c
s:
	w = Q + T<<2
	U = c
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b2 & ((T - as + U) >> 31)
	ax = U + 1
	if ax != 2 {
		w = w + 4
		U = ax
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	V = 0
	g = Q
	ay = b
v:
	az = g + b<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = b4 * b3
	bI = 0
	if b <= 0 {
		goto w
	}
	if 4 <= uint32(b) {
		goto x
	}
	l = g
	z = t
	n = b
	ao = bI
y:
	ap = base.I64_extend_i32_u(aA)
	if n&1 != 0 {
		goto z
	}
	aL = l
	aM = z
	aq = ao
	aN = n
A:
	if n == 1 {
		ar = aq
		goto d
	}
	o = aL
	A = aM
	bP = aq
	aO = aN
B:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bQ = bP + cp + cq*ap
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(bQ)
	aP = 4
	aQ = o + aP
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	bR = 32
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(A+aP))))
	bS = cr + int64(uint64(bQ)>>(uint(bR)%64)) + cs*ap
	*(*uint32)(unsafe.Add(a, uint32(aQ))) = uint32(bS)
	bT = int64(uint64(bS) >> (uint(bR) % 64))
	aR = 8
	aS = aO - 2
	if aS != 0 {
		o = o + aR
		A = A + aR
		bP = bT
		aO = aS
		goto B
	}
	ar = bT
d:
	aT = base.I32_wrap_i64(ar)
C:
	aU = aT + V
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	aW = aU + aV
	*(*int32)(unsafe.Add(a, uint32(az))) = aW
	aX = (base.B2i32(aU != 0) | V) & base.B2i32(uint32(aW) <= uint32(aV))
	aY = ay - 1
	if aY != 0 {
		V = aX
		g = g + 4
		ay = aY
		goto v
	}
	aZ = aX
	goto g
r:
	d = Q
	R = c
D:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	u = R + (0 - as)
	v = 31
	*(*int32)(unsafe.Add(a, uint32(d))) = bY & (u >> (uint(v) % 32))
	at = 4
	au = d + at
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ & ((u + 1) >> (uint(v) % 32))
	av = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 & ((u + 2) >> (uint(v) % 32))
	aw = d + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 & ((u + 3) >> (uint(v) % 32))
	S = R + at
	if f&2147483644 != S {
		d = d + 16
		R = S
		goto D
	}
	if f&2 == 0 {
		goto u
	}
	T = S
	goto s
w:
	aT = 0
	goto C
x:
	O = base.I64_extend_i32_u(aA)
	e = g
	h = t
	aB = b
	bJ = bI
E:
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	bK = bJ + cf + cg*O
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(bK)
	x = 4
	aC = e + x
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(h+x))))
	P = 32
	bL = ch + ci*O + int64(uint64(bK)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aC))) = uint32(bL)
	aD = 8
	aE = e + aD
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(h+aD))))
	bM = cj + ck*O + int64(uint64(bL)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bM)
	aF = 12
	aG = e + aF
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(h+aF))))
	bN = cl + cm*O + int64(uint64(bM)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(bN)
	an = int64(uint64(bN) >> (uint(P) % 64))
	aH = 16
	aI = e + aH
	aJ = h + aH
	y = aB - x
	if uint32(x) <= uint32(y) {
		e = aI
		h = aJ
		aB = y
		bJ = an
		goto E
	}
	if y == 0 {
		ar = an
		goto d
	}
	l = aI
	z = aJ
	n = y
	ao = an
	goto y
z:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bO = ao + cn + co*ap
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(bO)
	aK = 4
	aL = l + aK
	aM = z + aK
	aq = int64(uint64(bO) >> 32)
	aN = n - 1
	goto A
h:
	bv = 0
	goto n
i:
	i = B
	j = C
	k = t
	a0 = b
	X = W
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = a1 - X
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 - a3
	if uint32(a1) < uint32(X) {
		goto G
	}
	a4 = 0
H:
	D = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(j+D)))
	Y = a4 - base.B2i32(uint32(a2) < uint32(a3)) + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k+D)))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Y - a6
	Z = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	aa = a7 - base.B2i32(uint32(Y) < uint32(a6)) - base.B2i32(uint32(a5) < uint32(Y))
	a8 = *(*int32)(unsafe.Add(a, uint32(k+Z)))
	*(*int32)(unsafe.Add(a, uint32(i+Z))) = aa - a8
	ab = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ab)))
	ac = a9 - base.B2i32(uint32(aa) < uint32(a8)) - base.B2i32(uint32(a7) < uint32(aa))
	ba = *(*int32)(unsafe.Add(a, uint32(k+ab)))
	*(*int32)(unsafe.Add(a, uint32(i+ab))) = ac - ba
	ad = base.B2i32(uint32(ac) < uint32(ba)) + base.B2i32(uint32(a9) < uint32(ac))
	ae = 16
	bb = i + ae
	bc = k + ae
	bd = j + ae
	E = a0 - D
	if uint32(D) <= uint32(E) {
		i = bb
		j = bd
		k = bc
		a0 = E
		X = ad
		goto F
	}
	if E == 0 {
		ak = ad
		goto c
	}
	F = bb
	G = bd
	H = bc
	p = E
	I = ad
	goto j
G:
	a4 = -1
	goto H
k:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	bf = be - I
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bf - bg
	af = 4
	bh = F + af
	bi = G + af
	bj = H + af
	ag = base.B2i32(uint32(bf) < uint32(bg)) + base.B2i32(uint32(be) < uint32(I))
	bk = p - 1
	goto l
o:
	q = C
	r = B
	by = bx
I:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b9&al | ca&N
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	bA = 4
	bB = r + bA
	cb = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = q + bA
	cc = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cb&al | cc&N
	*(*int32)(unsafe.Add(a, uint32(bC))) = bz
	bD = 8
	am = by + 2
	if b&2147483646 != am {
		q = q + bD
		r = r + bD
		by = am
		goto I
	}
	if b&1 == 0 {
		s = bw
		goto a
	}
	bE = am
	goto p
}
func Fn14476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn14492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn15044(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn14198(m, 23373800)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	D = Fn15168(m, l0, 9172866)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		t = s
		goto c
	}
	h = Fn14198(m, 23330696)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	G = Fn14243(m, h, l0)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988309, 190, 8474008)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 54, 524301, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = j
	e = h
b:
	Fn14239(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn16622(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15040(m, c)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988309, 183, 8474008)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 54, 524342, i, i)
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
	N = Fn17028(m, l1, l0, b+16, b+12)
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
	U = Fn14148(m, S, b+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	u = Fn14198(m, 23373640)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u == 0 {
		goto i
	}
	g = Fn14198(m, 23553016)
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
	v = Fn17055(m, ah)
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
	ao = Fn16524(m, an, g)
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
	Fn14151(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = Fn14149(m, l1+4)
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
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8988309, 233, 8474008)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 54, 524301, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = 0
	e = r
	goto b
g:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8988309, 200, 8474008)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 54, 524299, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = k
	e = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8988309, 205, 8474008)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 54, 524301, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = l
	e = 0
	goto b
i:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8988309, 213, 8474008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 54, 524342, n, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = n
	e = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8988309, 217, 8474008)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 54, 524301, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = o
	e = 0
	goto b
k:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8988309, 222, 8474008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 54, 524301, p, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = g
	e = p
	goto b
l:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8988309, 226, 8474008)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 54, 524303, q, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = g
	e = q
	goto b
}
func Fn15063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, al, n, b, am, o, P, Q, R, c, an, S, T, U, ao, w int32
	var p, q, V, x, W, ap, j, X, y, z, k, g, f, aq, A, Y int32
	var r, ar, as, at, B, C, au, av, aw, ax, ay, Z, l, D, az, s int32
	var aa, aA, aB, aC, E, ab, ac, ad, ae, aD, af, F, G, H, ag, I int32
	var aE, ah, J, aF, aG, aH, ai, aI, aj, K, t, L, N, d, aJ, O int32
	var u, v, h, aK, ak, aL, aM, aN, aO, e int32
	i = 0
	al = m.G0
	n = al - 16
	m.G0 = n
	if l1 == i {
		e = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = am
j:
	if b == 0 {
		e = i
		goto a
	}
	if o == 0 {
		e = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = P - Q
	if R < l2 {
		goto l
	}
	c = l2
m:
	if c != 0 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = an + c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = l2 - c
	U = l1 + c
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != S {
		w = U
		p = T
		q = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	w = U
	p = T
	q = c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = 0
	if V == x {
		j = x
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		j = x
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j = ap
f:
	if j == 0 {
		e = i
		goto a
	}
	if p <= 0 {
		goto p
	}
	if j != 1 {
		goto q
	}
	X = 0
r:
	y = b + 32
	z = b + 320
	k = w
	g = p
	f = q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= 0 {
		h = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A == Y {
		goto t
	}
	B = Y - A
	if 0 < B {
		l = B
		D = A
		goto g
	}
	C = B
u:
	au = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if au&8 == 0 {
		goto v
	}
	if f != 0 {
		goto w
	}
	Z = C
x:
	h = Z
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK & -16
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aM | aN&15
	if h != 0 {
		e = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aO
a:
	m.G0 = n + 16
	return e
i:
	o = 0
	goto j
k:
	w = l1
	p = l2
	q = 0
	goto e
l:
	c = R
	goto m
n:
	base.MemoryCopy(m, l1, b+Q+32, c)
	goto o
p:
	h = q
	goto b
q:
	X = j
	goto r
y:
	h = v
	goto b
d:
	if 0 < u {
		k = O
		g = u
		f = v
		goto s
	}
	goto y
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	O = ac
	u = ab
	v = ad
	goto d
h:
	if L < t {
		goto A
	}
	d = t
B:
	if d <= 0 {
		h = N
		goto b
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	O = K + d
	u = t - d
	v = d + N
	goto d
g:
	if 257 <= uint32(g) {
		goto E
	}
	F = k
	G = g
	H = l
	ag = D
	I = f
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 256
	if uint32(ah) <= uint32(H) {
		goto G
	}
	J = H
H:
	aF = Fn15131(m, aE, y, b, ag, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + J
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == 0 {
		O = F
		u = G
		v = I
		goto d
	}
	K = F
	t = G
	L = aj
	N = I
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	r = Fn14306(m, o, z, 8192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if r <= 0 {
		C = r
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + r
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = r
	D = at
	goto g
c:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = Fn15134(m, av, y, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	K = k
	t = g
	L = ay
	N = f
	goto h
w:
	Z = f
	goto x
E:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = g - X
	if l < s {
		goto J
	}
	aa = s
K:
	aA = Fn15131(m, az, k, n+12, D, aa)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		goto L
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = g - E
	ac = k + E
	ad = E + f
	ae = l - s
	if ae <= 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = aD + s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	F = ac
	G = ab
	H = ae
	ag = af
	I = ad
	goto F
J:
	aa = l
	goto K
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC & -16
	e = 0
	goto a
G:
	J = ah
	goto H
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aH & -16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	e = ai
	goto a
A:
	d = L
	goto B
C:
	base.MemoryCopy(m, K, y, d)
	goto D
}
func Fn15148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	o = Fn15829(m, G, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn15854(m, I)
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
	j = 9357320
k:
	c = Fn15853(m, d, l3)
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
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	az = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn15835(m, aa, l2, g+-4, g+-40, l0)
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
	x = Fn15853(m, d, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto e
	}
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8984522, 352, 8742221)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l3 != 0 {
		goto n
	}
	y = 9140878
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn15028(m, 6, 524557, 8882426, g+-48)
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
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8984522, 376, 8742221)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = Fn15831(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l4 != 0 {
		goto u
	}
	E = 9140878
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if r != 0 {
		goto w
	}
	F = 9140878
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn15028(m, 6, B, 9234020, b)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8984522, 278, 8742221)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 524550, u, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = n
	goto b
i:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8984522, 287, 8742221)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 6, 786691, v, v)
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
	V = Fn16310(m, o, l1, c<<8|l2, j, g+-8)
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8984522, 303, 8742221)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 6, 786691, p, p)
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
	Fn16311(m, o, ai, e<<8|l2, j, aj, l6, l7)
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
	an = Fn16109(m, am)
	a = m.M
	if an == 0 {
		l = k
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = Fn16529(m, ao, i-1)
	a = m.M
	if C != 0 {
		goto z
	}
	D = 0
A:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = Fn16109(m, aq)
	a = m.M
	l = D
d:
	r = l
	goto t
z:
	ap = Fn16529(m, C, 0)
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
func Fn15410(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn15502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, g, p, e, q, r, h, f, d, b, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	var Z, aa, ab, ac int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15906(m, 72, 8984027, 50)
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
	e = Fn15834(m, l1)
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
	Fn15908(m, 0, 8984027, 52)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn15027(m, 8984027, 67, 8696496)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 6, 524294, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn15908(m, e, 8984027, 40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn16042(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	Fn15908(m, c, 8984027, 43)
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
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn15027(m, 8984027, 154, 8696496)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = 0
	Fn15028(m, 6, 193, i, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto d
v:
	X = Fn16045(m, l2)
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
func Fn15564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, p, i, q, h, r, s, j, f, g, b, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, e, V, W, k, X, Y int32
	var Z, aa, ab, ac, ad int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15906(m, 72, 8984075, 49)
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
	h = Fn15834(m, l1)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn15027(m, 8984075, 66, 8696594)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = 0
	Fn15028(m, 6, 524294, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn15908(m, h, 8984075, 39)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn16042(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn15908(m, c, 8984075, 42)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn15027(m, 8984075, 159, 8696594)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = 0
	Fn15028(m, 6, 193, k, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto d
w:
	Y = Fn16045(m, l2)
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
func Fn15771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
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
	Fn14384(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = Fn14386(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = Fn14386(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = Fn14386(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn14386(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = Fn14386(m, l0)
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
	az = Fn14486(m, f, 23346280, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		b = P
		goto b
	}
	x = Fn15178(m, l1)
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
	aC = Fn15223(m, l9, 0, g)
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
	aT = Fn14411(m, h, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = e
		goto b
	}
	aV = Fn14447(m, h, h, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		b = e
		goto b
	}
	aX = Fn14484(m, d, l6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = e
		goto b
	}
	aZ = Fn14396(m, 0, O, h, d, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		b = e
		goto b
	}
	a1 = Fn14450(m, d, O, 23346280)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		b = e
		goto b
	}
	a3 = Fn14450(m, l7, h, d)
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
	aF = Fn15099(m, l4, l5, l, 0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		b = p
		goto b
	}
	aH = Fn14416(m, l, x, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = p
		goto b
	}
	aJ = Fn14486(m, d, d, o*(x<<3))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = p
		goto b
	}
	aL = Fn14447(m, c, c, d)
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
	aj = Fn15228(m, l7, l0, l9)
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
func Fn16928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = Fn17053(m, l2, 0)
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
	A = Fn15850(m, y, b+152)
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
	k = Fn16523(m, i, b+376, 0)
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
	p = Fn16523(m, o, b+376, 0)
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
func Fn18563(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn15976(m, e, J)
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
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8967372, A, 8613730)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	Fn15028(m, 57, 252, 8909657, B)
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
	R = Fn28015(m, 8853217, b+1)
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
	Y = Fn28015(m, 8816333, b+5)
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
	X = Fn28015(m, 8686303, b+5)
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
	W = Fn28015(m, 8445725, b+5)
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
	O = 9357320
y:
	am = Fn15994(m, f, O)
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
		L = 9357320
	case 1:
		goto z
	default:
		p = K
		goto b
	}
A:
	ai = Fn15994(m, h, L)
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
	L = 9101756
	goto A
i:
	if g == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = Fn15981(m, g, ao)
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
	ak = Fn15176(m, N)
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
	at = Fn16003(m, i, ar, as)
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
func Fn18609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, o, b, j, f, d, c, p, q, r, s, t, u, v, w, x int32
	var y, k, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, e, l, n, W, X, g int32
	var h int64
	i = 0
	o = m.G0
	b = o - 144
	m.G0 = b
	if l0 == i {
		g = i
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	f = l1
	d = j
	c = i
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch p - 100 {
	case 0:
		goto f
	default:
		e = c
	case 5:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 12:
		goto j
	case 15:
		goto k
	}
b:
	l = f + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		d = n
		c = e
		goto e
	}
d:
	W = Fn18613(m, l0, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
c:
	m.G0 = b + 144
	return g
k:
	R = Fn28015(m, 8473307, d+1)
	a = m.M
	if R != 0 {
		e = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	e = c
	goto b
j:
	L = Fn28015(m, 8549721, d+1)
	a = m.M
	if L != 0 {
		e = c
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	e = c
	goto b
i:
	G = Fn28015(m, 8868462, d+1)
	a = m.M
	if G != 0 {
		e = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	e = c
	goto b
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if z != 101 {
		e = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if A != 121 {
		e = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if B != 0 {
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	e = c
	goto b
g:
	v = Fn28015(m, 8640225, d+1)
	a = m.M
	if v != 0 {
		e = c
		goto b
	}
	if 5 <= c {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+120+c<<2))) = f
	k = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	e = k
	goto b
f:
	q = Fn28015(m, 8445725, d+1)
	a = m.M
	if q != 0 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
		e = c
		goto b
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8968115, 60, 8612420)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		goto c
	}
a:
	return 0
p:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8968115, 71, 8612420)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn15028(m, 57, 126, 8546604, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
o:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8968115, 105, 8612420)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	goto c
n:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8968115, 118, 8612420)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn15028(m, 57, 252, 8909657, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	goto c
m:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8968115, 129, 8612420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn15028(m, 57, 252, 8909657, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	goto c
l:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8968115, 140, 8612420)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn15028(m, 57, 252, 8909657, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn19285(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn15979(m, h, l0+12)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8967468, B, 8612226)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn15028(m, 57, 252, 8909657, b)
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
	N = Fn28015(m, 8735770, d+1)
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
	L = Fn28015(m, 8443834, d+1)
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
	K = Fn28015(m, 8790327, d+1)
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
	U = Fn28015(m, 8870335, d+6)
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
	T = Fn28015(m, 8400528, d+6)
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
	am = Fn15979(m, g, l0+16)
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
	aa = Fn15993(m, i, b+12, F, b+8)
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
	Fn15908(m, ac, 8984691, 236)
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
	ag = Fn15993(m, j, b+12, H, b+8)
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
	Fn15908(m, ai, 8984691, 246)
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
	ao = Fn15979(m, f, l0+4)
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
func Fn19784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cY, b, D, E, F, G, aq, aT, aU, cZ, c0, H, aV, aW, aX, d int32
	var w, ar, I, e, aY, as, c1, c2, J, K, aZ, a0, f, c3, c4, a1 int32
	var o, a2, x, a3, L, a4, a5, at, a6, N, O, c5, a7, c6, a8, c7 int32
	var a9, c8, ba, bb, au, av, aw, bc, bd, be, bf, ax, P, Q, c, g int32
	var y, bg, c9, bh, bi, bj, da, bk, bl, bm, db, bn, bo, bp, dc, bq int32
	var br, bs, bt, dd, bu, bv, bw, bx, de, by, bz, bA, df, bB, bC, R int32
	var bD, bE, bF, h, z, ay, S, i, bG, az, dg, dh, T, U, bH, bI int32
	var j, di, dj, bJ, p, bK, A, bL, V, bM, bN, aA, bO, W, X, dk int32
	var bP, dl, bQ, dm, bR, dn, bS, bT, bU, bV, Y, Z, aB, bW, bX, aC int32
	var aD, aa, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, k, ab, B int32
	var q, aE, b9, do, dp, r, dq, s, ac, ad, ca, cb, dr, aF, aG, cc int32
	var cd, ce, cf, aH, cg, ae, af, ds, dt, ch, du, ci, dv, cj, dw, dx int32
	var aI, ck, cl, cm, aJ, cn, ag, aK, aL, aM, aN, ah, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, l, ai, C, t, aO, cz, dy, dz, u int32
	var dA, v, aj, ak, cA, cB, dB, aP, aQ, cC, cD, cE, cF, aR, cG, al int32
	var am, dC, dD, cH, dE, cI, dF, cJ, n, dG, aS, dH, an, cK, dI, cL int32
	var cM, dJ, cN, cO, cP, cQ, dK, cR, cS, dL, cT, cU, dM, cV, cW, cX int32
	var ao, ap int32
	cY = m.G0
	b = cY - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto q
	}
	if 8 <= l2 {
		goto r
	}
	aJ = l0
	cn = l1
	ag = l2
	aK = E
	aL = D
s:
	if ag == 0 {
		cW = aK
		cX = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	ah = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cp = 16
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	cr = cq
	cs = co
	ct = int32(uint32(cq) >> (uint(cp) % 32))
	cu = l3 + 252
	cv = int32(uint32(co) >> (uint(cp) % 32))
	cw = 3
	cx = 5
t:
	cy = 65535
	l = cr & cy
	ai = cs & cy
	C = ct
	t = cu
	aO = cv
	cz = cx
u:
	dy = *(*int32)(unsafe.Add(a, uint32(t-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aO<<11 | int32(uint32(aO)>>5) - (dz + ((l^C)&ai ^ l))
	dA = *(*int32)(unsafe.Add(a, uint32(t-4)))
	v = ai<<13 | int32(uint32(ai)>>3) - (dA + (u ^ (l^u)&C))
	aj = C<<14 | int32(uint32(C)>>2) - (dy + ((u^v)&l ^ v))
	ak = 65535
	cA = aj & ak
	cB = 1
	dB = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aP = u & ak
	aQ = l<<15 | int32(uint32(l)>>(uint(cB)%32)) - (dB + (aj&(aP^-1) | u&v))
	cC = aQ & ak
	cD = v & ak
	cE = t - 16
	cF = cz - cB
	if cF != 0 {
		l = cC
		ai = cD
		C = cA
		t = cE
		aO = aP
		cz = cF
		goto u
	}
	aR = cw - 1
	if aR != 0 {
		goto v
	}
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cD | aP<<(uint(cJ)%32)
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC | cA<<(uint(cJ)%32)
	n = cn + ag
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = dG ^ aL
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = dH ^ aK
	switch ag - 1 {
	case 0:
		cV = n
		goto c
	case 1:
		cT = n
		goto d
	case 2:
		cR = n
		goto e
	case 3:
		cP = n
		goto f
	case 4:
		cN = n
		goto g
	case 5:
		cL = n
		goto h
	case 6:
		goto w
	default:
		ao = aN
		ap = aM
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	m.G0 = b + 16
	return
b:
	ao = cX
	ap = cW
	goto a
q:
	if 8 <= l2 {
		goto x
	}
	bf = l0
	ax = l1
	P = l2
	Q = E
	c = D
y:
	if P == 0 {
		cW = Q
		cX = c
		goto b
	}
	g = bf + P
	y = 0
	switch P - 1 {
	case 0:
		by = g
		bz = y
		bA = c
		goto i
	case 1:
		bu = g
		bv = y
		bw = c
		goto j
	case 2:
		bq = g
		br = y
		bs = c
		goto k
	case 3:
		bn = g
		bo = c
		goto l
	case 4:
		bk = g
		bl = y
		goto m
	case 5:
		bh = g
		bi = y
		goto n
	case 6:
		goto z
	default:
		bB = Q
		bC = c
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	R = b + 8
	bD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bE = 16
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	h = int32(uint32(bD) >> (uint(bE) % 32))
	z = bD
	ay = bF
	S = int32(uint32(bF) >> (uint(bE) % 32))
	i = l3
	bG = 3
	az = 5
o:
	dg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	T = -1
	U = 65535
	bH = (dh + (S&(h^T) + ay + h&z)) & U
	bI = 1
	j = bH<<(uint(bI)%32) | int32(uint32(bH)>>15)
	di = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bJ = (dj + S + z&(j^T) + h&j) & U
	p = bJ<<2 | int32(uint32(bJ)>>14)
	bK = (di + z + h&(p^T) + j&p) & U
	A = bK<<3 | int32(uint32(bK)>>13)
	bL = (dg + h + j&(A^T) + A&p) & U
	V = bL<<5 | int32(uint32(bL)>>11)
	bM = i + 16
	bN = az - bI
	if bN != 0 {
		h = V
		z = A
		ay = j
		S = p
		i = bM
		az = bN
		goto o
	}
	aA = bG - 1
	if aA != 0 {
		goto B
	}
	bS = 65535
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = A&bS | V<<(uint(bT)%32)
	*(*int32)(unsafe.Add(a, uint32(R))) = j&bS | p<<(uint(bT)%32)
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	ao = bV
	ap = bU
	goto a
x:
	F = l0
	G = l1
	aq = l2
	aT = E
	aU = D
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ ^ aT
	c0 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0 ^ aU
	H = b + 8
	aV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aW = 16
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	d = int32(uint32(aV) >> (uint(aW) % 32))
	w = aV
	ar = aX
	I = int32(uint32(aX) >> (uint(aW) % 32))
	e = l3
	aY = 3
	as = 5
p:
	c1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	J = -1
	K = 65535
	aZ = (c2 + (I&(d^J) + ar + d&w)) & K
	a0 = 1
	f = aZ<<(uint(a0)%32) | int32(uint32(aZ)>>15)
	c3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a1 = (c4 + I + w&(f^J) + d&f) & K
	o = a1<<2 | int32(uint32(a1)>>14)
	a2 = (c3 + w + d&(o^J) + f&o) & K
	x = a2<<3 | int32(uint32(a2)>>13)
	a3 = (c1 + d + f&(x^J) + x&o) & K
	L = a3<<5 | int32(uint32(a3)>>11)
	a4 = e + 16
	a5 = as - a0
	if a5 != 0 {
		d = L
		w = x
		ar = f
		I = o
		e = a4
		as = a5
		goto p
	}
	at = aY - 1
	if at != 0 {
		goto D
	}
	ba = 65535
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = x&ba | L<<(uint(bb)%32)
	*(*int32)(unsafe.Add(a, uint32(H))) = f&ba | o<<(uint(bb)%32)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = av
	aw = 8
	bc = F + aw
	bd = G + aw
	be = aq - aw
	if 15 < uint32(aq) {
		F = bc
		G = bd
		aq = be
		aT = au
		aU = av
		goto C
	}
	bf = bc
	ax = bd
	P = be
	Q = au
	c = av
	goto y
D:
	if at == 2 {
		goto E
	}
	a6 = 5
F:
	N = 63
	O = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(l3+L&N<<(uint(O)%32))))
	a7 = c5 + f
	c6 = *(*int32)(unsafe.Add(a, uint32(l3+a7&N<<(uint(O)%32))))
	a8 = c6 + o
	c7 = *(*int32)(unsafe.Add(a, uint32(l3+a8&N<<(uint(O)%32))))
	a9 = c7 + x
	c8 = *(*int32)(unsafe.Add(a, uint32(l3+a9&N<<(uint(O)%32))))
	d = c8 + L
	w = a9
	ar = a7
	I = a8
	e = a4
	aY = at
	as = a6
	goto p
E:
	a6 = 6
	goto F
i:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(by-1))))
	bB = bz | df ^ Q
	bC = bA
	goto A
j:
	bx = bu - 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = bx
	bz = de<<8 | bv
	bA = bw
	goto i
k:
	bt = bq - 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = bt
	bv = dd<<16 | br
	bw = bs
	goto j
l:
	bp = bn - 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = bp
	br = dc << 24
	bs = bo
	goto k
m:
	bm = bk - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bn = bm
	bo = bl | db ^ c
	goto l
n:
	bj = bh - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = bj
	bl = da<<8 | bi
	goto m
z:
	bg = g - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = c9 << 16
	goto n
B:
	if aA == 2 {
		goto G
	}
	bO = 5
H:
	W = 63
	X = 2
	dk = *(*int32)(unsafe.Add(a, uint32(l3+V&W<<(uint(X)%32))))
	bP = dk + j
	dl = *(*int32)(unsafe.Add(a, uint32(l3+bP&W<<(uint(X)%32))))
	bQ = dl + p
	dm = *(*int32)(unsafe.Add(a, uint32(l3+bQ&W<<(uint(X)%32))))
	bR = dm + A
	dn = *(*int32)(unsafe.Add(a, uint32(l3+bR&W<<(uint(X)%32))))
	h = dn + V
	z = bR
	ay = bP
	S = bQ
	i = bM
	bG = aA
	az = bO
	goto o
G:
	bO = 6
	goto H
r:
	Y = l0
	Z = l1
	aB = l2
	bW = E
	bX = D
I:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	aa = b + 8
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bZ = 16
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b1 = b0
	b2 = bY
	b3 = int32(uint32(b0) >> (uint(bZ) % 32))
	b4 = l3 + 252
	b5 = int32(uint32(bY) >> (uint(bZ) % 32))
	b6 = 3
	b7 = 5
J:
	b8 = 65535
	k = b1 & b8
	ab = b2 & b8
	B = b3
	q = b4
	aE = b5
	b9 = b7
K:
	do = *(*int32)(unsafe.Add(a, uint32(q-8)))
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aE<<11 | int32(uint32(aE)>>5) - (dp + ((k^B)&ab ^ k))
	dq = *(*int32)(unsafe.Add(a, uint32(q-4)))
	s = ab<<13 | int32(uint32(ab)>>3) - (dq + (r ^ (k^r)&B))
	ac = B<<14 | int32(uint32(B)>>2) - (do + ((r^s)&k ^ s))
	ad = 65535
	ca = ac & ad
	cb = 1
	dr = *(*int32)(unsafe.Add(a, uint32(q-12)))
	aF = r & ad
	aG = k<<15 | int32(uint32(k)>>(uint(cb)%32)) - (dr + (ac&(aF^-1) | r&s))
	cc = aG & ad
	cd = s & ad
	ce = q - 16
	cf = b9 - cb
	if cf != 0 {
		k = cc
		ab = cd
		B = ca
		q = ce
		aE = aF
		b9 = cf
		goto K
	}
	aH = b6 - 1
	if aH != 0 {
		goto L
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cd | aF<<(uint(cj)%32)
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc | ca<<(uint(cj)%32)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = bX ^ dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW ^ dx
	aI = 8
	ck = Y + aI
	cl = Z + aI
	cm = aB - aI
	if 15 < uint32(aB) {
		Y = ck
		Z = cl
		aB = cm
		bW = aC
		bX = aD
		goto I
	}
	aJ = ck
	cn = cl
	ag = cm
	aK = aC
	aL = aD
	goto s
L:
	if aH == 2 {
		goto M
	}
	cg = 5
N:
	ae = 63
	af = 2
	ds = *(*int32)(unsafe.Add(a, uint32(l3+ac&ae<<(uint(af)%32))))
	dt = *(*int32)(unsafe.Add(a, uint32(l3+aG&ae<<(uint(af)%32))))
	ch = 65535
	du = *(*int32)(unsafe.Add(a, uint32(l3+s&ae<<(uint(af)%32))))
	ci = r - du
	dv = *(*int32)(unsafe.Add(a, uint32(l3+ci&ae<<(uint(af)%32))))
	b1 = aG - dv
	b2 = s - ds
	b3 = (ac - dt) & ch
	b4 = ce
	b5 = ci & ch
	b6 = aH
	b7 = cg
	goto J
M:
	cg = 6
	goto N
v:
	if aR == 2 {
		goto O
	}
	cG = 5
P:
	al = 63
	am = 2
	dC = *(*int32)(unsafe.Add(a, uint32(l3+aj&al<<(uint(am)%32))))
	dD = *(*int32)(unsafe.Add(a, uint32(l3+aQ&al<<(uint(am)%32))))
	cH = 65535
	dE = *(*int32)(unsafe.Add(a, uint32(l3+v&al<<(uint(am)%32))))
	cI = u - dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3+cI&al<<(uint(am)%32))))
	cr = aQ - dF
	cs = v - dC
	ct = (aj - dD) & cH
	cu = cE
	cv = cI & cH
	cw = aR
	cx = cG
	goto t
O:
	cG = 6
	goto P
c:
	*(*uint8)(unsafe.Add(a, uint32(cV-1))) = uint8(an)
	ao = aN
	ap = aM
	goto a
d:
	cU = cT - 1
	dM = int32(uint32(an) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(dM)
	cV = cU
	goto c
e:
	cS = cR - 1
	dL = int32(uint32(an) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(dL)
	cT = cS
	goto d
f:
	cQ = cP - 1
	dK = int32(uint32(an) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(dK)
	cR = cQ
	goto e
g:
	cO = cN - 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(aS)
	cP = cO
	goto f
h:
	cM = cL - 1
	dJ = int32(uint32(aS) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(dJ)
	cN = cM
	goto g
w:
	cK = n - 1
	dI = int32(uint32(aS) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(dI)
	cL = cK
	goto h
}
func Fn20044(m *base.Module, l0 int32) {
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
	Fn20039(m, l0, h, h)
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
	k = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn20299(m, x, y)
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
	ak = *(*int32)(unsafe.Add(a, _consts[119]))
	if ak != 0 {
		goto l
	}
m:
	as = *(*int32)(unsafe.Add(a, _consts[120]))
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
	au = *(*int32)(unsafe.Add(a, _consts[119]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[120]))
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
	*(*int32)(unsafe.Add(a, _consts[118])) = v
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	if B != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
t:
	C = *(*int32)(unsafe.Add(a, _consts[121]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25704416
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = G - D
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = I - 1
	goto u
j:
	c = p - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	L = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(c) < uint32(L) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(N) <= uint32(c) {
		goto d
	}
	O = 25704872
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, _consts[126])) = c
	Q = 25704420
	R = *(*int32)(unsafe.Add(a, _consts[127]))
	q = 1
	*(*int32)(unsafe.Add(a, _consts[127])) = R - q
	S = 25704876
	T = *(*int32)(unsafe.Add(a, _consts[128]))
	r = T + q
	*(*int32)(unsafe.Add(a, _consts[128])) = r
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = base.B2i32(r < U)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto k
d:
	V = *(*int32)(unsafe.Add(a, _consts[121]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704424
	Z = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = Z - W
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	if aa != 0 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25704416
	af = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = af - ac
	ag = 25704452
	ah = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = ah - 1
	goto x
l:
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = ar - 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[121]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25704416
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = az - aw
	aA = 25704452
	aB = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = aB - 1
	goto s
}
func Fn20146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, A, j, c, B, g, C, D, E, F, n, G, o, H, p, q int32
	var h, I, r, k, s, d, t, b, J, K, L, N, O, u, P, v int32
	var Q, w, x, i, R, y, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, f, aj, ak, al, z, am, an, e int32
	_, _ = ad, af
	l = 0
	if l2 == l {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	j = 0
h:
	c = Fn19930(m, base.I64_extend_i32_u(j+25))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	k = c + 24
	s = j + 1
	if s != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	t = k
l:
	b = Fn20167(m, l0+388, t, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	if b == d {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto n
	}
o:
	Fn20046(m, l0, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = d
b:
	return e
f:
	d = l
	t = l1
	goto l
g:
	A = Fn28022(m, l1)
	a = m.M
	j = A & 1073741823
	goto h
a:
	return 0
i:
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C != 0 {
		e = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D != 0 {
		e = g
		goto b
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < F {
		goto p
	}
q:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(n)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = G + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if o == n {
		e = g
		goto b
	}
	Fn19984(m, o, 8397351, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if q == 0 {
		e = g
		goto b
	}
	h = q
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	I = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = I + 1
	r = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if r != 0 {
		h = r
		goto r
	}
	e = g
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto q
j:
	base.MemoryCopy(m, k, l1, s)
	goto k
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L != 0 {
		goto c
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < O {
		goto s
	}
t:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(u)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = P + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if v == u {
		goto c
	}
	Fn19984(m, v, 8397351, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	x = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if x == 0 {
		goto c
	}
	i = x
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	R = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = R + 1
	y = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if y != 0 {
		i = y
		goto u
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(S) <= uint32(d) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(T) <= uint32(d) {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(V) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto t
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X != 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, _consts[119]))
	if Z != 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return 0
w:
	Fn19923(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
x:
	aa = *(*int32)(unsafe.Add(a, _consts[121]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = ag - 1
	goto y
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj | 16384
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ak == 0 {
		goto z
	}
e:
	Fn19920(m, l0, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto o
z:
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	z = al - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	if z != 0 {
		goto A
	}
	goto e
	goto e
}
func Fn20500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	i = Fn19943(m, B, 68)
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
	Q = *(*int32)(unsafe.Add(a, _consts[119]))
	if Q != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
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
	c = Fn19943(m, D, 53)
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
	I = Fn20509(m, H, c)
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
	O = Fn19943(m, r, 56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto k
j:
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	s = m.T0[R].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(T) <= 55 {
		goto p
	}
q:
	v = *(*int64)(unsafe.Add(a, _consts[135]))
	if v <= 0 {
		goto c
	}
	w = base.I64_extend_i32_s(s)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if v-w <= x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
c:
	U = *(*int32)(unsafe.Add(a, _consts[132]))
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
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[122]))
	k = X + Z
	*(*int32)(unsafe.Add(a, _consts[122])) = k
	aa = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(aa) < uint32(k) {
		goto s
	}
t:
	ab = 25704452
	ac = *(*int32)(unsafe.Add(a, _consts[123]))
	l = ac + 1
	*(*int32)(unsafe.Add(a, _consts[123])) = l
	ad = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(ad) < uint32(l) {
		goto u
	}
v:
	d = j
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[134])) = 56
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
	y = *(*int64)(unsafe.Add(a, _consts[139]))
	if y == 0 {
		goto c
	}
	if x < y-w {
		goto c
	}
	g = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[137])) = k
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[138])) = l
	goto v
l:
	Fn20387(m, t, b, base.B2i32(b != h+12))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 0
	goto m
}
func Fn20517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, H, I, J, K, u, L, N, O, g, P, Q, R, S, T int32
	var o, U, V, W, p, X, Y, Z, aa, h, q, r, ab, ac, ad, ae int32
	var s, af, ag, ah, b, e, v, i, d, ai, w, t, aj, j, k, l int32
	var x, y, ak, z, A, B, al, C, am, an, n int32
	var D, E, F, G int64
	_ = V
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == f {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q<<2 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(ab) <= uint32(l1) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(ac) <= uint32(l1) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(l1) < uint32(ad) {
		goto b
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint32(ae) < uint32(r) {
		goto b
	}
	b = l1
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	if l2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = Fn19943(m, c, base.I64_extend_i32_u(i)+1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if i != 0 {
		goto j
	}
k:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(w)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))))
	if w <= aj {
		goto g
	}
	if t == 91 {
		goto l
	}
	j = t
m:
	k = 1
	l = d
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	if j == x {
		goto o
	}
	z = k
	A = x
p:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(A)
	B = 1
	k = z + B
	l = l + B
	goto n
d:
	return n
q:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	b = h
	e = f
	goto c
h:
	if c != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[132]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
t:
	if h != 0 {
		goto q
	}
	return 0
r:
	H = Fn19943(m, c, 8)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		h = H
		goto t
	}
a:
	return 0
s:
	K = *(*int32)(unsafe.Add(a, _consts[133]))
	u = m.T0[K].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(N) <= 7 {
		goto u
	}
v:
	D = *(*int64)(unsafe.Add(a, _consts[135]))
	if D <= 0 {
		goto f
	}
	E = base.I64_extend_i32_s(u)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if D-E <= F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
f:
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	g = m.T0[O].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		n = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[121]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[122]))
	o = R + T
	*(*int32)(unsafe.Add(a, _consts[122])) = o
	U = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(U) < uint32(o) {
		goto x
	}
y:
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[123]))
	p = W + 1
	*(*int32)(unsafe.Add(a, _consts[123])) = p
	X = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(X) < uint32(p) {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	b = g
	e = f
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[134])) = 8
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
	G = *(*int64)(unsafe.Add(a, _consts[139]))
	if G == 0 {
		goto f
	}
	if F < G-E {
		goto f
	}
	n = f
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[137])) = o
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[138])) = p
	goto A
b:
	s = Fn19944(m, c, l1, base.I64_extend_i32_u(r))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	Fn19925(m, c, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
i:
	if 129 <= uint32(r) {
		goto b
	}
	b = l1
	e = q
	goto c
B:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	b = s
	e = ag
	goto c
g:
	C = 2
	*(*int32)(unsafe.Add(a, uint32(b+e<<(uint(C)%32)+4))) = d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(am) < uint32(C) {
		n = b
		goto d
	}
	Fn20506(m, l0, d, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = b
	goto d
C:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2+4))) = 0
	return b
j:
	base.MemoryCopy(m, d, v, i)
	goto k
l:
	j = 93
	goto m
o:
	y = k + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	if j != ak {
		goto C
	}
	z = y
	A = j
	goto p
}
func Fn20744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ag = Fn20764(m, g+8, w, af, af, af)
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
		F = 9077226
		goto k
	case 3:
		goto X
	case 4:
		goto Y
	default:
	}
l:
	a5 = Fn20153(m, l0, w)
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
	bA = Fn20481(m, bz, 0)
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
	aq = Fn20638(m, k)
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
	bH = Fn20763(m, bG)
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
	b5 = Fn20481(m, b4, 0)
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
	aJ = Fn20638(m, l)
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
	cb = Fn20763(m, ca)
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
	a2 = Fn28022(m, F)
	a = m.M
	a3 = Fn28022(m, a1)
	a = m.M
	ah = Fn20304(m, H, a1, base.I64_extend_i32_u(a2)+base.I64_extend_i32_u(a3)+2)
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
	ch = Fn20481(m, ag, 0)
	a = m.M
	if cg == ch {
		F = ag
		goto k
	}
	goto V
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[141])))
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
	Fn20576(m, H, d, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto m
	}
	goto s
	goto s
}
func Fn20750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 9006373
	e = q + 23764176
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = d
	c = B
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[142]))))
	if c != D {
		goto c
	}
r:
	r = 7
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn28015(m, E+r, 8598854)
	a = m.M
	if F == 0 {
		goto s
	}
	i = r
t:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))))
	if v == A {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[142]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[142]))))
	if N != O {
		goto c
	}
v:
	i = i + 1
	goto t
c:
	return w
e:
	b = 9006367
	c = 0
	goto a
f:
	d = 9006367
	e = j + 23764176
	goto b
g:
	b = 9006368
	c = 0
	goto a
h:
	d = 9006368
	e = k + 23764176
	goto b
i:
	b = 9006369
	c = 0
	goto a
j:
	d = 9006369
	e = l + 23764176
	goto b
k:
	b = 9006370
	c = 0
	goto a
l:
	d = 9006370
	e = n + 23764176
	goto b
m:
	b = 9006371
	c = 0
	goto a
n:
	d = 9006371
	e = o + 23764176
	goto b
o:
	b = 9006372
	c = 0
	goto a
p:
	d = 9006372
	e = p + 23764176
	goto b
q:
	b = 9006373
	c = 0
	goto a
s:
	f = r
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
	if s == x {
		goto x
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[142]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[142]))))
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))))
	if t == y {
		goto B
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[142]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[142]))))
	if I == J {
		goto d
	}
	h = 7
C:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))))
	if u == z {
		goto D
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[142]))))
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
func Fn20845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, z, b, P, p, Q, R, S, q, i, T, U, d, A, B, V int32
	var j, k, l, W, X, Y, r, s, C, D, t, E, F, Z, G, H int32
	var I, n, u, aa, v, o, ab, w, J, K, L, ac, N, ad, O, x int32
	var ae, h, af, c, ag, ah, ai, y, aj, ak int32
	var e, f int64
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, z, 53)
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
	ae = Fn28022(m, x)
	a = m.M
	h = ae & 1073741823
	if h == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, af, base.I64_extend_i32_u(h+53))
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
	J = Fn28022(m, w)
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
	ac = Fn28022(m, K+L)
	a = m.M
	N = ac + w + J + L
	goto s
o:
	base.MemoryCopy(m, y, x, h)
	goto p
}
func Fn20853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, K, L, c, N, O, d, A, P, B, Q, e, R, C, S, f int64
	var T, q, g, r, U, V, D, k, W, X, Y, Z, E, h, s, aa int32
	var ab, F, l, ac, ad, ae, af, t, ag, ah, ai, aj, b, ak, i, u int32
	var al, am, G, n, an, ao, ap, aq, j, v, ar, as, H, o, at, au int32
	var av, aw, I, J, ax int32
	var w, x, y, z float64
	_, _, _, _ = Z, af, aq, aw
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(T)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if r&36 != 0 {
		goto f
	}
	if r&8 != 0 {
		goto g
	}
	if r&18 == 0 {
		c = p
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U == 0 {
		c = p
		goto a
	}
	V = m.G0
	D = 16
	k = V - D
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	Z = Fn20109(m, W, k+8, X, Y)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + D
	c = L
a:
	E = base.I32_wrap_i64(c)
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if s&36 != 0 {
		goto h
	}
	if s&8 != 0 {
		goto i
	}
	if s&18 == 0 {
		d = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa == 0 {
		d = p
		goto b
	}
	ab = m.G0
	F = 16
	l = ab - F
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	af = Fn20109(m, ac, l+8, ad, ae)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + F
	d = O
b:
	t = E<<3 + 48
	A = base.I64_extend_i32_u(t)
	if q != 0 {
		goto j
	}
	ai = Fn19930(m, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	b = ai
k:
	if b == 0 {
		goto l
	}
	if t != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if u&36 != 0 {
		goto o
	}
	if u&8 != 0 {
		goto p
	}
	B = 0
	if u&18 == 0 {
		e = B
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if al == 0 {
		e = B
		goto c
	}
	am = m.G0
	G = 16
	n = am - G
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aq = Fn20109(m, an, n+8, ao, ap)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + G
	e = Q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if v&36 != 0 {
		goto q
	}
	if v&8 != 0 {
		goto r
	}
	C = 0
	if v&18 == 0 {
		f = C
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ar == 0 {
		f = C
		goto d
	}
	as = m.G0
	H = 16
	o = as - H
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aw = Fn20109(m, at, o+8, au, av)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + H
	f = S
d:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_wrap_i64(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(f)
	J = 48
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + J
	Fn20062(m, l0, b, J, I, 14167)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	c = K
	goto a
g:
	w = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(w, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(w, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	c = base.I64_trunc_sat_f64_s(w)
	goto a
s:
	c = int64(-9223372036854775807 - 1)
	goto a
t:
	c = 9223372036854775807
	goto a
h:
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	d = N
	goto b
i:
	x = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	d = base.I64_trunc_sat_f64_s(x)
	goto b
u:
	d = int64(-9223372036854775807 - 1)
	goto b
v:
	d = 9223372036854775807
	goto b
j:
	ag = Fn19943(m, q, A)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		b = ag
		goto k
	}
e:
	return
l:
	Fn20064(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	return
m:
	base.MemoryFill(m, b, int32(0), t)
	goto n
o:
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	e = P
	goto c
p:
	y = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		goto w
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	e = base.I64_trunc_sat_f64_s(y)
	goto c
w:
	e = int64(-9223372036854775807 - 1)
	goto c
x:
	e = 9223372036854775807
	goto c
q:
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	f = R
	goto d
r:
	z = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(z, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(z, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	f = base.I64_trunc_sat_f64_s(z)
	goto d
y:
	f = int64(-9223372036854775807 - 1)
	goto d
z:
	f = 9223372036854775807
	goto d
}
func Fn21194(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var aF, k, aG, d, L, q, aH, e, N, aI, O, aJ, aK, aL, aM, aN int32
	var aO, P, r, aP, aQ, aR, s, aS, aT, Q, R, S, aU, b, aV, aW int32
	var c, f, A, T, U, V, B, W, l, X, t, Y, C, Z, aa, D int32
	var u, ab, ac, ad, ae, af, ag, aX, ah, g, h, i, E, ai, aj, ak int32
	var F, al, n, am, v, an, G, ao, ap, H, w, aq, ar, as, at, au int32
	var aY, av, aZ, x, I, a0, aw, a1, a2, a3, J, a4, a5, ax, ay, a6 int32
	var a7, a8, a9, ba, j, K, bb, y, az, aA, aB, bc, bd, z, aC, be int32
	var bf int32
	var o, bg, bh, aD, p, bi, bj, bk, aE int64
	aF = m.G0
	k = aF - 16
	m.G0 = k
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto h
	}
i:
	m.G0 = k + 16
	return
h:
	d = l0 + 44
	o = 0
j:
	L = base.I32_wrap_i64(o)
	q = L << 5
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	e = q + aH
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+120))
	if O <= N {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 != 0 {
		goto l
	}
	y = e
	az = 1
m:
	if o == 0 {
		goto n
	}
	aA = y - 32
o:
	bk = int64(*(*int32)(unsafe.Add(a, uint32(aA))))
	aB = y + 16
	Fn21123(m, d, aB, base.I64_extend_i32_u(base.B2i32(O <= N)))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn21123(m, d, aB, bk)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = y
	aC = az
	aE = l2
p:
	Fn21123(m, d, z+16, aE)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf|aC == 0 {
		o = o + 1
		goto j
	}
	goto i
d:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
	y = j
	az = K
	goto m
e:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	Fn21123(m, d, x, bj)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn21123(m, d, x, aD)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	j = b
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	z = e
	aC = 1
	aE = l2 - bi
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto e
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	bg = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn21122(m, l0, bg+(o<<31+bh<<37)+68719476736, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aO == 0 {
		goto q
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	j = aT + q
	goto d
a:
	return
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV != 0 {
		j = b
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aW + 1
	f = k + 8
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= A {
		goto s
	}
	T = 255
	U = A & T
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	B = V & T
	if 0 <= V {
		goto t
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	l = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto u
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (B<<14 | X&127) & 2080895
	if 0 <= X {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = Y | l<<14
	Z = base.I32_extend8_s(Y)
	if 0 <= Z {
		goto w
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	D = aa&255 | t<<14
	u = t | l<<7
	if 0 <= aa {
		goto x
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ac = ab&255 | C<<14
	if 0 <= ab {
		goto y
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	af = ae&255 | D<<14
	ag = ac & 2080895
	if 0 <= ae {
		goto z
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ah = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(af<<8&532709120|(aX|ag<<(uint(ah)%32))) | base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|u<<4)<<32
	g = 9
b:
	h = g + c
	i = k + 8
	E = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= E {
		goto A
	}
	ai = 255
	aj = E & ai
	ak = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	F = ak & ai
	if 0 <= ak {
		goto B
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	n = (al&127 | aj<<14) & 2080895
	if 0 <= al {
		goto C
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	v = (F<<14 | am&127) & 2080895
	if 0 <= am {
		goto D
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	G = an | n<<14
	ao = base.I32_extend8_s(an)
	if 0 <= ao {
		goto E
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	H = ap&255 | v<<14
	w = v | n<<7
	if 0 <= ap {
		goto F
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ar = aq&255 | G<<14
	if 0 <= aq {
		goto G
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	at = as&255 | H<<14
	au = ar & 2080895
	if 0 <= as {
		goto H
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	av = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(at<<8&532709120|(aY|au<<(uint(av)%32))) | base.I64_extend_i32_u(int32(uint32(ao)>>3)&av|w<<4)<<32
c:
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	x = b + 48
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 9 <= uint32(I) {
		goto I
	}
	if I != 0 {
		goto J
	}
	aw = 64
K:
	p = base.I64_extend_i32_u(aw)
L:
	if uint64(p) < 9 {
		p = p << 1
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = Fn19928(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto f
	}
	J = Fn19932(m, a1, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(p)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = J
	ay = a5
M:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+ay))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7 + 1
	goto e
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	R = (r - Q) << 5
	if R != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = s
	S = s + q
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
		j = S
		goto d
	}
	b = S
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	r = L + 2
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if r < aP {
		goto Q
	}
	aQ = Fn19928(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto r
Q:
	b = P + q
	goto g
R:
	s = Fn19932(m, P, base.I64_extend_i32_u(r<<5))
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if s != 0 {
		goto N
	}
	goto S
O:
	base.MemoryFill(m, s+Q<<5, int32(0), R)
	goto P
s:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(A) & 255
	g = 1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(U<<7&16256 | B)
	g = 2
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | B<<7&16256)
	g = 3
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(t | l<<7)
	g = 4
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(C|t<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	g = 5
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(D|C<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	g = 6
	goto b
y:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ac&-266354561|D<<(uint(ad)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	g = ad
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(af&-266354561|ag<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	g = 8
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(E) & 255
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aj<<7&16256 | F)
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(n | F<<7&16256)
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(v | n<<7)
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(G|v<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(H|G<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ar&-266354561|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(at&-266354561|au<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	goto c
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = a0
	ay = 0
	goto M
J:
	aw = I
	goto K
n:
	aA = l1 + 4
	goto o
}
func Fn21252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, y, am, an, P, ao, ap, l, aq, n, ar, o, b, p, z int32
	var Q, q, A, R, S, T, U, V, e, f, B, r, g, s, d, W int32
	var X, Y, h, C, D, Z, aa, E, t, as, u, F, G, H, ab, ac int32
	var ad, ae, af, i, v, ag, c, at, au, ah, ai, I, J, K, av, aj int32
	var w, ak, L, al, j, k, x int32
	_, _ = as, au
	N = l2
	O = 0
	y = Fn28022(m, l1)
	a = m.M
	if y <= O {
		x = O
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	P = 7
	ao = Fn19928(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	if ao != 0 {
		x = P
		goto b
	}
	l = Fn19932(m, an, base.I64_extend_i32_u((y+am)<<2))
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[146]))))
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
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[147]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[148]))))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa&-2)+uint32(_consts[149]))))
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
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[150]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[149]))))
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
func Fn21416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn21407(m, l0, l1)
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
	F = Fn12013(m, D, c+32, E)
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
	o = 9067336
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn21519(m, l1, l0, 9007480, b+32)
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
	Fn21519(m, l1, l0, 9241675, b+16)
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
	Fn21519(m, l1, l0, 8961066, b - -64)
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
	g = *(*int32)(unsafe.Add(a, _consts[31]))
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
	J = Fn22183(m, g, b+80, 256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 84
	Fn21517(m, l1, 8571521, b)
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
	o = 9128082
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21487(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn21498(m, l0, 2)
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
	an = *(*int32)(unsafe.Add(a, _consts[151]))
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
	X = Fn21481(m, b+32, v, b+31)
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
	x = 9159333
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
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[152]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[152]))))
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[152]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[152]))))
	i = base.B2i32(aK == aM)
d:
	if i != 0 {
		goto v
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = 0
	J = Fn21483(m, l0, f, aP, I, I, base.B2i32(i != I)|(l1&8|6))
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
	Fn21972(m, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn21484(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		d = p
		goto b
	}
	aU = Fn27952(m, u)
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
	Fn21500(m, l0, 2)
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
	ak = *(*int32)(unsafe.Add(a, _consts[153]))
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
	c = Fn27962(m, e, 8992232)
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
	ax = Fn27949(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax == 0 {
		l = S
		goto i
	}
	Fn27950(m, c)
	a = m.M
	l = S
i:
	if l < 0 {
		goto B
	}
	T = l
C:
	ay = Fn12044(m, T, b+32)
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
	aB = Fn27952(m, c)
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
	Fn21517(m, l0, 9282749, b+16)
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
	Fn21517(m, l0, 9281754, b)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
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
func Fn22287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, N, b, v, O, P, w, x, Q, R, S, g, T, s, U, V int32
	var k, W, c, X, y, z, Y, A, Z, aa, B, ab, ac, C, l, ad int32
	var D, i, ae, E, F, n, af, o, p, ag, G, t, q, r, ah, H int32
	var u, j, I, ai, aj, ak, J, h, K, al, am, L, an, ao, ap, d int32
	var aq, ar, as, at, e int32
	_, _, _ = O, Q, ar
	f = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch v {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	w = 1
	x = v - w
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = x
	if x != w {
		goto d
	}
	Q = Fn22261(m, l0, l2, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22242(m, l0, 8844093)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = f
c:
	m.G0 = b + 32
	return e
d:
	g = l2 + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(T) < uint32(g) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if s != 0 {
		goto m
	}
n:
	k = Fn22250(m, l0, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = k
	c = k
q:
	Fn22254(m, l0, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = 768
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Y&32 != 0 {
		goto r
	}
	A = base.B2i32(y&2048 == 0)
s:
	if A == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aa = Fn13342(m, Z, c, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aa
f:
	B = 0
	ab = Fn22261(m, l0, B, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = f
		goto c
	}
	C = 8877797
	if l2 == 0 {
		d = C
		goto b
	}
	l = 0
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	if ad == 0 {
		i = l
		goto u
	}
	D = l + 1
	if l2 != D {
		l = D
		goto t
	}
	i = l2
u:
	if uint32(i-80) < 4294967217 {
		d = C
		goto b
	}
	if uint32(l2) < uint32(i+5) {
		goto v
	}
	E = 8636759
	F = i + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	switch n {
	case 0:
		goto g
	case 1:
		goto w
	default:
		d = E
	}
b:
	Fn22242(m, l0, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = f
	goto c
l:
	O = Fn22261(m, l0, l2, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		e = f
		goto c
	}
a:
	return 0
e:
	ar = Fn22261(m, l0, l2, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = f
	goto c
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(g) <= uint32(U) {
		c = s
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
o:
	base.MemoryFill(m, k, int32(0), g)
	goto p
r:
	A = base.B2i32(y&z != z)
	goto s
x:
	e = 3
	goto c
v:
	Fn22242(m, l0, 8910231)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = f
	goto c
g:
	o = i + 3
	if uint32(l2) <= uint32(o) {
		t = o
		goto h
	}
	p = o
y:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if ag == 0 {
		t = p
		goto h
	}
	G = p + 1
	if l2 != G {
		p = G
		goto y
	}
	t = l2
h:
	q = t + 1
	if uint32(l2) <= uint32(q) {
		u = q
		goto i
	}
	r = q
z:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r+c))))
	if ah == 0 {
		u = r
		goto i
	}
	H = r + 1
	if l2 != H {
		r = H
		goto z
	}
	u = l2
i:
	j = u + 1
	if n != 0 {
		goto j
	}
	if uint32(l2) < uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 - j
	h = c
k:
	K = j + h
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(K+al))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if n != 0 {
		goto A
	}
	L = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ao = Fn22305(m, l0, l1, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto x
	}
	d = 8397351
	goto b
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if af != 0 {
		d = E
		goto b
	}
	goto g
j:
	I = 8910231
	if n == 0 {
		d = I
		goto b
	}
	if uint32(l2) <= uint32(j) {
		d = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	ai = Fn22288(m, l0, l2, j, b+28)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 1 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if J != 0 {
		d = J
		goto b
	}
	h = c
	goto k
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	h = ak
	goto k
A:
	L = 2
	goto B
}
func Fn22384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22808(m *base.Module, l0 int32, l1 int32) {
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
	g = 15470
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15471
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
	Fn22809(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15473
	e = 1
	f = 32
	goto c
e:
	if l1 != 0 {
		goto b
	}
	g = 15469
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
func Fn24110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, P, b, Q, r, s, n, R, t, u, v, S, T, U, w, V int32
	var W, x, y, z, A, e, X, c, Y, Z, B, aa, ab, ac, f, d int32
	var C, D, g, ad, E, F, G, H, h, i, I, j, ae, J, k, af int32
	var K, o, L, ag, ah, ai, aj, ak, al, N, am, an, ao, ap, aq, ar int32
	var as, at, au, p, av, aw, l int32
	var O, ax, ay, az, aA, aB int64
	q = 0
	P = m.G0
	b = P - 112
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < Q {
		l = q
		goto b
	}
	r = b + 16
	s = 96
	base.MemoryFill(m, r, int32(0), s)
	n = Fn25613(m, l0, 8521144, r, s, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	if base.B2i32(t <= u)&base.B2i32(t != -124) == u {
		goto l
	}
	if n <= 0 {
		goto e
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+n))) = uint8(S)
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if O == 32770348699510116 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if T^1769234798|(U^6649449) == 0 {
		goto c
	}
	if O == 28538298379954534 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if ax^8028075806769115764|(ay^7102830) != 0 {
		goto f
	}
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch V {
	case 0:
		z = 9357320
		goto g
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
	m.G0 = b + 112
	return l
a:
	return 0
d:
	l = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -128
	p = Fn25472(m, 84)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if p != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto d
f:
	at = Fn24111(m, b+16, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
	goto c
l:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto e
h:
	e = Fn26851(m, w, A, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = Fn26859(m, e, 23921525, 0, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 7 {
		goto i
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	aa = Fn26852(m, c, b+16, b+12, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 7 {
		goto i
	}
	f = aa
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = d - 1
	if uint32(C) <= 94 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if ai^1769234798|(aj^6649449) != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
u:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = Fn26852(m, c, b+16, b+12, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != 7 {
		f = am
		goto q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if c != 0 {
		goto v
	}
w:
	if e == 0 {
		goto d
	}
	Fn26834(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
g:
	A = z
	goto h
m:
	z = l0 + 19
	goto g
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if x != 0 {
		goto x
	}
	y = 9357320
y:
	A = y
	goto h
x:
	y = x
	goto y
j:
	if c != 0 {
		goto z
	}
A:
	if e != 0 {
		goto B
	}
C:
	if 95 <= uint32(C) {
		goto o
	}
	goto f
r:
	D = b + 16
	if d <= 0 {
		goto k
	}
	if d&1 != 0 {
		goto D
	}
	F = f
	G = D
	H = d
E:
	if d == 1 {
		goto k
	}
	h = F
	i = G
	I = H + 2
F:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto G
	}
H:
	J = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto J
	}
K:
	K = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(K)
	o = 2
	L = I - o
	if o < L {
		h = h + 4
		i = i + o
		I = L
		goto F
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+(b+16)))) = uint8(ah)
	goto j
D:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(g) <= 127 {
		goto M
	}
N:
	E = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = f + 2
	G = b + 17
	H = d - 1
	goto E
M:
	ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[154])))
	if int32(uint32(ad)>>(uint(g)%32))&1 != 0 {
		E = g
		goto O
	}
	goto N
G:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[154])))
	if int32(uint32(ae)>>(uint(j)%32))&1 != 0 {
		J = j
		goto I
	}
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[154])))
	if int32(uint32(af)>>(uint(k)%32))&1 != 0 {
		K = k
		goto L
	}
	goto K
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if aA^8028075806769115764|(aB^7102830) != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	goto u
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if az != 28538298379954534 {
		goto P
	}
	goto t
v:
	Fn26834(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
z:
	Fn26834(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	Fn26834(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto C
p:
	Fn24108(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = p
	goto b
}
func Fn24477(m *base.Module, l0 int32) {
	a := m.M
	var al, b, am, c, an, s, ao, l, G, H, ap, d, aq, t, ar, n int32
	var I, J, as, e, at, u, au, o, K, L, av, v, N, f, j, O int32
	var aw, p, P, ax, w, ay, x, Q, R, az, S, aA, aB, T, aC, U int32
	var y, aD, h, g, aE, V, aF, W, z, aG, A, X, Y, aH, Z, aI int32
	var aJ, aa, aK, ab, B, aL, q, k, aM, ac, aN, ad, C, aO, D, ae int32
	var af, aP, ag, aQ, aR, ah, aS, aT, E, ai, F, aj, aU, aV, r, ak int32
	var aW, i, aX, aY, aZ, a0, a1, a2 int32
	_, _, _ = aX, aZ, a1
	al = m.G0
	b = al - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am != 0 {
		goto g
	}
h:
	m.G0 = b + 224
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 23935226
	c = b + 160
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	s = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if s == 0 {
		goto i
	}
	l = Fn26959(m, s)
	a = m.M
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	H = G | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23935266
	d = b + 92
	aq = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if t == 0 {
		goto m
	}
	n = Fn26959(m, t)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if n <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	J = I | -32
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 1
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23935298
	e = b + 24
	at = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	u = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if u == 0 {
		goto q
	}
	o = Fn26959(m, u)
	a = m.M
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if o <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	L = K | -32
s:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 1
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N != 0 {
		goto u
	}
	F = v
v:
	aj = *(*int32)(unsafe.Add(a, uint32(F-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aj
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+121)))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = F - 8
w:
	if r+4 == aV {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+121)))
	if aW == 0 {
		r = r - 4
		goto w
	}
	i = ak
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = i
d:
	aX = Fn26714(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = Fn26714(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a1 = Fn26714(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	goto h
i:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ao)
	goto l
j:
	H = G&31 | l<<5
	goto k
m:
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ar)
	goto p
n:
	J = I&31 | n<<5
	goto o
q:
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(au)
	goto t
r:
	L = K&31 | o<<5
	goto s
u:
	f = N
	j = v
x:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if O&1 != 0 {
		goto y
	}
	p = base.I32_extend16_s(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if P&1 != 0 {
		h = p
		g = f
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p < 0 {
		goto z
	}
	w = p >> 5
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = base.I32_extend16_s(P)
	if x < 0 {
		goto B
	}
	Q = x >> 5
C:
	if w != Q {
		h = p
		g = f
		goto e
	}
	R = f + 4
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&2 != 0 {
		goto D
	}
	S = az
E:
	aA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if aB&2 != 0 {
		goto F
	}
	T = aA
G:
	aC = Fn28009(m, T, S, w<<1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if aC == 0 {
		i = U
		goto a
	}
	y = U
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	h = aD
	g = y
e:
	if h&1 != 0 {
		goto I
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if V&1 != 0 {
		q = h
		k = g
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = base.I32_extend16_s(h)
	if W < 0 {
		goto J
	}
	z = W >> 5
K:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = base.I32_extend16_s(V)
	if A < 0 {
		goto L
	}
	X = A >> 5
M:
	if z != X {
		q = h
		k = g
		goto f
	}
	Y = g + 4
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 != 0 {
		goto N
	}
	Z = aH
O:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if aJ&2 != 0 {
		goto P
	}
	aa = aI
Q:
	aK = Fn28009(m, aa, Z, z<<1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		i = ab
		goto a
	}
	B = ab
R:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	q = aL
	k = B
f:
	if q&1 != 0 {
		goto S
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ac&1 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = base.I32_extend16_s(q)
	if ad < 0 {
		goto T
	}
	C = ad >> 5
U:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = base.I32_extend16_s(ac)
	if D < 0 {
		goto V
	}
	ae = D >> 5
W:
	if C != ae {
		goto b
	}
	af = k + 4
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&2 != 0 {
		goto X
	}
	ag = aP
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if aR&2 != 0 {
		goto Z
	}
	ah = aQ
aa:
	aS = Fn28009(m, ah, ag, C<<1)
	a = m.M
	if base.B2i32(aS == 0) == 0 {
		goto b
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	i = aT
	goto a
ac:
	F = E
	goto v
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aw&1 == 0 {
		y = f
		goto H
	}
	i = f
	goto a
z:
	w = ax
	goto A
B:
	Q = ay
	goto C
D:
	S = b + 166
	goto E
F:
	T = f + 10
	goto G
I:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aE&1 == 0 {
		B = g
		goto R
	}
	i = g
	goto a
J:
	z = aF
	goto K
L:
	X = aG
	goto M
N:
	Z = b + 98
	goto O
P:
	aa = g + 10
	goto Q
b:
	E = j + 4
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai != 0 {
		f = ai
		j = E
		goto x
	}
	goto ac
S:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aM&1 != 0 {
		goto ab
	}
	goto b
T:
	C = aN
	goto U
V:
	ae = aO
	goto W
X:
	ag = b + 30
	goto Y
Z:
	ah = k + 10
	goto aa
c:
	return
}
func Fn24502(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23935220
	d = b + 32
	aO = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	v = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if v == 0 {
		goto k
	}
	k = Fn26959(m, v)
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
	aW = Fn26970(m, ai, C, i)
	a = m.M
	D = base.B2i32(aW == 0)
g:
	n = D
d:
	aj = base.B2i32(n == 0)
L:
	aX = Fn26714(m, d)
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
	Fn24477(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	q = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if q == 0 {
		goto N
	}
	j = Fn26959(m, q)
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
	aL = Fn26714(m, c)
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
	aK = Fn28009(m, S, R, t<<1)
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
	a0 = Fn26714(m, d)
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
	aV = Fn26959(m, C+ae)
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
	ba = Fn28009(m, ar, aq, G<<1)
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
func Fn24686(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[157]))
	if J != K {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+284)+4)))
	switch L {
	case 0:
		x = 9357320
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
	b = Fn23985(m, l1, l2)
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
	Fn23999(m, l0+156, 23939280, -1)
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
	l = Fn12170(m, b, 23917656, 23894368, 0)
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
	Fn26561(m, 25706844)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aj != 0 {
		goto h
	}
	n = Fn25472(m, 152)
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
	al = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn27846(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		goto e
	}
	Fn24687(m, l0, l1, l0+156, 0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn24687(m, l0, l1, l0+220, 1, l2)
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
	o = Fn12170(m, z, 23917656, 23894368, 0)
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
	p = Fn25472(m, 16)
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
	Fn24675(m, p, l0+284, A, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = p
	return
}
func Fn24808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, l, P, Q, R, o, e, p, q, c, r, s, f, t, u, v int32
	var w, x, h, i, S, T, U, b, y, z, A, d, B, V, j, W int32
	var X, C, Y, Z, D, g, n, aa, ab, ac, k, ad, E, ae, af, ag int32
	var ah, ai, aj, ak, al, F, am, an, ao, G, ap, aq, ar, as, at, au int32
	var H, av, aw, ax, I, ay, az, aA, aB, aC, aD, J, aE, K, aF, L int32
	var N, aG, aH int32
	_, _, _, _, _, _, _, _, _, _, _ = S, ae, ah, ak, an, aq, at, aw, az, aC, aG
	O = m.G0
	l = O - 16
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < P {
		goto f
	}
	if uint32(l1-86400000) <= 4122167296 {
		goto g
	}
	o = l1 >> 31
	e = l1 ^ o - o
	p = 3600000
	q = base.I32_div_u_s(e, p)
	c = e - q*p
	r = 60000
	s = base.I32_div_u_s(c, r)
	f = c - s*r
	t = base.I32_div_u_s(f&65535, int32(1000))
	if 0 <= l1 {
		goto h
	}
	if 999 < uint32(f) {
		h = 820
		goto c
	}
	if uint32(c) < 60000 {
		goto i
	}
	w = 816
j:
	if l2 != 0 {
		goto k
	}
	x = 816
l:
	h = x
c:
	i = *(*int32)(unsafe.Add(a, uint32(h+l0)))
	S = Fn26708(m, l3, l0+680, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < U {
		goto m
	}
n:
	K = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if L < K {
		goto o
	}
	N = L >> 5
p:
	aG = Fn26753(m, l3, l0+744, K, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = l + 16
	return l3
f:
	Fn26696(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
a:
	return 0
g:
	Fn26696(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto d
h:
	if 999 < uint32(f) {
		h = 812
		goto c
	}
	if uint32(c) < 60000 {
		goto q
	}
	u = 808
r:
	if l2 != 0 {
		goto s
	}
	v = 808
t:
	h = v
	goto c
q:
	u = 824
	goto r
s:
	v = u
	goto t
i:
	w = 828
	goto j
k:
	x = w
	goto l
m:
	b = l0 + 572
	y = base.I32_div_u_s(e, int32(36000000))
	if l2 != 0 {
		goto u
	}
	z = 0
v:
	if uint32(e) < 36000000 {
		goto w
	}
	A = y
x:
	d = 2
	B = 600000
	V = base.I32_div_u_s(c, B)
	j = 10
	W = base.I32_rem_u_s(t, j)
	X = base.I32_div_u_s(t, j)
	C = 255
	Y = base.I32_rem_u_s(q&C, j)
	Z = base.I32_rem_u_s(s&C, j)
	D = 0
	g = D
y:
	n = 0
	if g < n {
		k = n
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa <= g {
		k = n
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+g<<2)))
	k = ac
e:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch ad {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	case 4:
		goto C
	}
b:
	J = g + 1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if J < aE {
		g = J
		goto y
	}
	goto n
u:
	z = y
	goto v
w:
	A = z
	goto x
C:
	if base.B2i32(9999 < uint32(f)) == 0 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+X<<(uint(d)%32))))
	az = Fn26725(m, l3, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b+W<<(uint(d)%32))))
	aC = Fn26725(m, l3, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
B:
	if base.B2i32(599999 < uint32(c)) == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+V<<(uint(d)%32))))
	aq = Fn26725(m, l3, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
G:
	as = *(*int32)(unsafe.Add(a, uint32(b+Z<<(uint(d)%32))))
	at = Fn26725(m, l3, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	if base.B2i32(l2 == D)|base.B2i32(35999999 < uint32(e)) != 0 {
		goto H
	}
I:
	aj = *(*int32)(unsafe.Add(a, uint32(b+Y<<(uint(d)%32))))
	ak = Fn26725(m, l3, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = Fn26695(m, l3, E, 0, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	goto b
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b+A<<(uint(d)%32))))
	ah = Fn26725(m, l3, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto I
F:
	F = base.B2i32(uint32(c) < uint32(B))
J:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = Fn26725(m, l3, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = F - 1
	if G != 0 {
		F = G
		goto J
	}
	goto G
D:
	H = base.B2i32(uint32(f) < 10000)
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = Fn26725(m, l3, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = H - 1
	if I != 0 {
		H = I
		goto K
	}
	goto E
o:
	N = aF
	goto p
}
func Fn25350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, d, w, x, c, e, G, H, I, l, J, p, K, L, at, au int32
	var y, n, av, aw, ax, ay, az, aA, N, q, z, O, aB, aC, aD, aE int32
	var aF, aG, P, Q, R, A, B, S, g, r, s, aH, aI, b, aJ, T int32
	var aK, U, aL, aM, aN, t, V, W, X, h, Y, C, Z, aa, ab, ac int32
	var i, D, f, ad, ae, u, E, af, aO, aP, aQ, aR, aS, aT, ag, ah int32
	var ai, F, aU, aV, aj, ak, al, aW, aX, aY, aZ, am, a0, a1, an, a2 int32
	var ao, ap, aq, j, a3, a4, a5, a6, ar, v, o, k, a7, a8 int32
	_ = a0
	as = m.G0
	d = as + -64
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x <= w {
		o = w
		k = x
		goto d
	}
	c = w
	e = x
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if H == 65535 {
		j = e
		goto e
	}
	I = c + 1
	l = G
	J = H
	p = 0
l:
	K = p + 5
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l+8))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	n = J & 65535
	if n == 0 {
		A = c
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az+K<<1))))
	if ax != aA {
		goto b
	}
	if n == 1 {
		A = I
		goto g
	}
	N = 1
	q = I
	z = p<<(uint(N)%32) + 12
	O = n - N
m:
	if e <= q {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+z))))
	if aD != aG {
		goto b
	}
	P = 1
	Q = q + P
	R = O - P
	if R != 0 {
		q = Q
		z = z + 2
		O = R
		goto m
	}
	A = Q
g:
	B = base.I32_extend8_s(au)
	S = 0
	g = A
	r = S
	s = S
o:
	if e <= g {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	b = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = -1
	if 34 < uint32((B-2)&255) {
		h = T
		goto c
	}
	if uint32(b) <= 55295 {
		goto q
	}
	if uint32(b) <= 65535 {
		goto r
	}
	if 1114111 < uint32(b) {
		t = 4756
		goto f
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[159]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aM<<1)+uint32(_consts[160]))))
	t = b&31 + aN<<2
f:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[160]))))
	if 703 < uint32(V) {
		goto h
	}
	W = int32(uint32(V) >> 6)
	if W == 0 {
		goto h
	}
	h = W - 1
c:
	Y = base.I32_extend8_s(h)
	if B <= Y {
		goto s
	}
	C = Y
t:
	if C < 0 {
		i = g
		D = r
		f = s
		goto i
	}
	Z = C + B*s
	if uint32(b) < 65536 {
		goto u
	}
	aa = 2
v:
	ab = aa + g
	ac = r + 1
	if L != ac {
		g = ab
		r = ac
		s = Z
		goto o
	}
	i = ab
	D = L
	f = Z
i:
	if uint32(D) < uint32(at) {
		goto b
	}
	if y == 0 {
		F = i
		goto j
	}
	ad = 1
	if e < i {
		goto w
	}
	ae = e
x:
	u = i
	E = p<<(uint(ad)%32) + n<<(uint(ad)%32) + 10
	af = y
y:
	if u != ae {
		goto z
	}
	if l3 == 0 {
		goto b
	}
	o = c
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8 + (k - a7)
	m.G0 = d - -64
	return
A:
	o = v
	k = j
	goto d
e:
	if c < j {
		goto B
	}
	v = c
C:
	if v < j {
		c = v
		e = j
		goto k
	}
	goto A
D:
	j = e
	goto e
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ao = n + K + y
	ap = a2 + ao<<1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aq != 65535 {
		l = ap
		J = aq
		p = ao
		goto l
	}
	goto D
a:
	return
n:
	if l3 == 0 {
		goto b
	}
	o = c
	k = e
	goto d
p:
	if l3 == 0 {
		i = g
		D = r
		f = s
		goto i
	}
	o = c
	k = e
	goto d
h:
	if uint32(b-97) <= 25 {
		h = b - 87
		goto c
	}
	if uint32(b-65) <= 25 {
		h = b - 55
		goto c
	}
	if uint32(b-65345) <= 25 {
		h = b - 55
		goto c
	}
	if 26 <= uint32(b-65313) {
		goto E
	}
	X = b - 23
F:
	h = X
	goto c
q:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[160]))))
	t = b&31 + aK<<2
	goto f
r:
	if uint32(b) < 56320 {
		goto G
	}
	U = 0
H:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+U)+uint32(_consts[160]))))
	t = b&31 + aL<<2
	goto f
G:
	U = 640
	goto H
E:
	X = -1
	goto F
s:
	C = T
	goto t
u:
	aa = 1
	goto v
j:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	if uint32(f) <= 65535 {
		goto I
	}
	if 1114111 < uint32(f) {
		goto J
	}
	aV = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aV)
	aj = f&1023 | -9216
	ak = 8
	al = 66
K:
	*(*uint16)(unsafe.Add(a, uint32(d+ak))) = uint16(aj)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(al)
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	m.T0[aX].(func(*base.Module, int32, int32, int32, int32))(m, l1, c, F, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	a0 = Fn26714(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if am < 0 {
		goto L
	}
	an = am >> 5
M:
	j = c + e - F + an
	goto e
w:
	ae = i
	goto x
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l1, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+E))))
	if aQ != aT {
		goto b
	}
	ag = 1
	ah = u + ag
	ai = af - ag
	if ai != 0 {
		u = ah
		E = E + 2
		af = ai
		goto y
	}
	F = ah
	goto j
I:
	aj = f
	ak = 6
	al = 34
	goto K
L:
	an = aZ
	goto M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if uint32(a5) < 65536 {
		goto N
	}
	ar = 2
O:
	v = ar + c
	goto C
N:
	ar = 1
	goto O
}
func Fn25427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, ab, ac, aU, ad, ae, aV, y, j, n, d, af, ag, z, A, F int32
	var G, ah, aW, s, ai, H, I, aj, ak, J, al, K, am, L, N, B int32
	var an, aX, O, P, ao, ap, aq, Q, R, S, T, U, t, q, e, u int32
	var v, g, aY, V, W, ar, X, b, r, aZ, o, a0, a1, a2, as, at int32
	var au, a3, av, C, D, f, h, aw, ax, ay, c, a4, az, aA, k, a5 int32
	var a6, a7, aB, aC, aD, a8, w, x, Y, aE, aF, E, aG, p, aH, a9 int32
	var aI, aJ, aK, aL, l, aM, ba, aN, aO, bb, bc, aP, aQ, Z, aa, aR int32
	var aS, i int32
	if l2 < 0 {
		goto k
	}
	if l2 != 0 {
		goto h
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab == 0 {
		goto m
	}
	ac = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aU {
		i = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(ad) < 32 {
		i = ac
		goto a
	}
	return ad&1 ^ 3
a:
	return i
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = l1
	j = l2
	n = ae
	d = aV
o:
	if 0 <= j {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if J == 0 {
		Z = n
		aa = d
		goto i
	}
	al = -1
	if al <= d {
		goto q
	}
	K = d
r:
	am = y + 1
	if d < 0 {
		goto s
	}
	L = am
	N = d + 1
	B = n
	an = J
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an != aX {
		goto c
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if O == 0 {
		goto u
	}
	P = 1
	ao = B + P
	ap = L + P
	aq = N - P
	if 0 < aq {
		L = ap
		N = aq
		B = ao
		an = O
		goto t
	}
	Q = ap
	R = j
	S = ao
	T = O
	U = K
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	t = Q
	q = R
	e = S
	u = T
d:
	v = e + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g) <= 15 {
		goto v
	}
	if uint32(g) <= 31 {
		goto w
	}
	if g&1 != 0 {
		goto c
	}
	if uint32(g) < 162 {
		e = v
		goto d
	}
	if uint32(g) <= 215 {
		goto x
	}
	if uint32(g) <= 251 {
		goto y
	}
	aP = 1
	e = v + int32(uint32(g)>>(uint(aP)%32))&aP + 3
	goto d
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 0 {
		goto l
	}
	goto h
m:
	return 0
n:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	aR = 1
	if 0 <= aa {
		i = aR
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(aS) < 32 {
		i = aR
		goto a
	}
	return aS&1 ^ 3
u:
	Z = B + 1
	aa = N - 2
	goto i
z:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	i = aQ
	goto a
c:
	goto z
A:
	Q = z + 1
	R = 0 - G
	S = A
	T = ah
	U = ag
	goto j
p:
	if j != 0 {
		goto B
	}
	H = n
	I = d
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	aj = 1
	if 0 <= I {
		i = aj
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(ak) < 32 {
		i = aj
		goto a
	}
	return ak&1 ^ 3
B:
	af = -1
	if af <= d {
		goto D
	}
	ag = d
E:
	z = y
	A = n
	F = d
	G = 1 - j
F:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if F < 0 {
		goto A
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != aW {
		goto c
	}
	s = 1
	ai = G + s
	if ai != s {
		z = z + s
		A = A + s
		F = F - s
		G = ai
		goto F
	}
	H = j + n
	I = d - j
	goto C
D:
	ag = af
	goto E
q:
	K = al
	goto r
s:
	Q = am
	R = j
	S = n
	T = J
	U = K
	goto j
v:
	if g != 0 {
		goto G
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	V = aY
	W = e + 2
H:
	ar = V + 1
	if 5 <= V {
		goto I
	}
	aw = ar
	ax = W
J:
	ay = aw + 1
	c = ax
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 == u {
		goto L
	}
	aF = c + 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(E) < 162 {
		p = aF
		goto g
	}
	if uint32(E) <= 215 {
		p = c + 3
		goto g
	}
	if uint32(E) <= 251 {
		p = c + 4
		goto g
	}
	aG = 1
	p = aF + int32(uint32(E)>>(uint(aG)%32))&aG + 3
g:
	aH = ay - 1
	if 2 < aH {
		ay = aH
		c = p
		goto K
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == u {
		goto M
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = aK
N:
	l = aL
e:
	if l == 0 {
		goto O
	}
	if q < 0 {
		goto P
	}
	if q == 0 {
		i = l
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aN = q - 1
	aO = ba
Q:
	if l == 2 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = t + 1
	q = aN
	e = bb
	u = base.I32_extend8_s(aO)
	goto d
G:
	V = g
	W = v
	goto H
I:
	X = ar
	b = W
R:
	r = int32(uint32(X) >> 1)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u < aZ {
		goto S
	}
	av = b + 2
	C = X - r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(D) < 192 {
		f = C
		h = av
		goto b
	}
	if uint32(D) <= 239 {
		f = C
		h = b + 3
		goto b
	}
	if uint32(D) <= 253 {
		f = C
		h = b + 4
		goto b
	}
	f = C
	h = av + D&1 + 3
b:
	if 5 < f {
		X = f
		b = h
		goto R
	}
	aw = f
	ax = h
	goto J
S:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(o) < 192 {
		goto T
	}
	if uint32(o) <= 239 {
		goto U
	}
	if uint32(o) <= 253 {
		goto V
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o == 254 {
		f = r
		h = b + 5 + (at<<8 | au<<16 | as)
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	f = r
	h = b + 6 + (a3 | (at<<16 | au<<24 | as<<8))
	goto b
T:
	f = r
	h = b + 2 + o
	goto b
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = r
	h = a0 | o<<8 + b - 49149
	goto b
V:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = r
	h = a1 | (o<<16 | a2<<8) + b - 15728636
	goto b
L:
	az = 1
	aA = c + az
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if k&az != 0 {
		goto W
	}
	if uint32(k) <= 161 {
		goto X
	}
	if uint32(k) <= 215 {
		goto Y
	}
	if uint32(k) <= 251 {
		goto Z
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if k == 252 {
		goto aa
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	w = a8 | (aC<<16 | aD<<24 | aB<<8)
	x = c + 6
f:
	Y = w + x
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32(aE) < 32 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	l = aE&1 ^ 3
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	l = 2
	goto e
X:
	w = int32(uint32(k)>>1) - 16
	x = c + 2
	goto f
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = a5 + k<<7 - 20736
	x = c + 3
	goto f
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = a6 | (k<<15 + a7<<8) - 7077888
	x = c + 4
	goto f
aa:
	w = aC<<8 | aD<<16 | aB
	x = c + 5
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	l = 1
	goto e
M:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aJ) < 32 {
		aL = aI
		goto N
	}
	l = aJ&1 ^ 3
	goto e
O:
	return 0
P:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		i = l
		goto a
	}
	aN = q
	aO = aM
	goto Q
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u != bc {
		goto c
	}
	y = t
	j = q
	n = e + 2
	d = g - 17
	goto o
x:
	e = e + 2
	goto d
y:
	e = e + 3
	goto d
}
func Fn26319(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[161]))))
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[161]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[162]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[162]))))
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
func Fn26394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, S, T, f, g, h, j, b, v, w, e, U, ar, as, V, n int32
	var x, o, W, at, au, y, av, X, Y, z, p, c, A, q, r, Z int32
	var aw, ax, B, ay, aa, ab, s, C, D, ac, az, aA, aB, t, ad, i int32
	var ae, E, F, af, k, G, d, aC, aD, ag, H, I, J, ah, ai, aj int32
	var K, ak, L, al, am, N, aE, an, O, P, aF, aG, ao, u, ap, aq int32
	var Q, R int32
	_, _ = av, ay
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	if l3 <= l {
		goto a
	}
	S = 0
	if S < l3 {
		goto g
	}
	T = S
h:
	f = l
	g = l1 - 1
	h = l
i:
	if g < f {
		goto a
	}
	j = h << 1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	v = f
	w = g
j:
	e = base.I32_div_s(v+w, int32(2))
	U = l0 + e<<4
	ar = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if ar <= h {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(as+j))))
	if uint32(V) < uint32(b) {
		goto d
	}
	if uint32(b) < uint32(V) {
		goto k
	}
	if f < e {
		goto l
	}
	c = f
m:
	if e < g {
		goto n
	}
	D = g
o:
	if c == -1 {
		goto a
	}
	ac = 4
	az = *(*int32)(unsafe.Add(a, uint32(l0+c<<(uint(ac)%32))+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+D<<(uint(ac)%32))+4))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+j))))
	t = D - base.B2i32(uint32(b) < uint32(aB))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = h + 1
	if i < ad {
		goto p
	}
	ae = i
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	if az != i {
		goto r
	}
	E = c
s:
	if E != -1 {
		goto t
	}
u:
	if 9 < t-c {
		goto v
	}
	if t < c {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = F << 1
	k = c
w:
	G = l0 + k<<4
	d = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if l3 < d {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d <= aC {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ag = d << 1
	H = 0
	if ag == H {
		L = H
		goto e
	}
	I = aD
	J = l2
	ah = ag
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai == aj {
		goto y
	}
	L = ai - aj
e:
	if L != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < al {
		goto z
	}
	am = d
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
c:
	if t != k {
		k = k + 1
		goto w
	}
a:
	return
g:
	T = l3
	goto h
f:
	if Q <= R {
		v = Q
		w = R
		goto j
	}
	goto a
d:
	Q = e + 1
	R = w
	goto f
k:
	Q = v
	R = e - 1
	goto f
l:
	n = e
	x = f
B:
	o = base.I32_div_s(n+x, int32(2))
	W = l0 + o<<4
	at = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if at <= h {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(au+j))))
	av = base.B2i32(uint32(y) < uint32(b))
	if uint32(y) < uint32(b) {
		goto D
	}
	X = o
E:
	if uint32(y) < uint32(b) {
		goto F
	}
	Y = x
G:
	z = X
	p = Y
H:
	if p < z {
		n = z
		x = p
		goto B
	}
	c = p
	goto m
C:
	z = n
	p = o + 1
	goto H
D:
	X = n
	goto E
F:
	Y = o + 1
	goto G
n:
	A = e
	q = g
I:
	r = base.I32_div_s(A+q, int32(2))
	Z = l0 + r<<4
	aw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aw < h {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ax+j))))
	ay = base.B2i32(uint32(b) < uint32(B))
	if uint32(b) < uint32(B) {
		goto K
	}
	aa = q
L:
	if uint32(b) < uint32(B) {
		goto M
	}
	ab = r + 1
N:
	s = aa
	C = ab
O:
	if C < s {
		A = C
		q = s
		goto I
	}
	D = s
	goto o
J:
	s = q
	C = r + 1
	goto O
K:
	aa = r
	goto L
M:
	ab = A
	goto N
p:
	ae = ad
	goto q
r:
	E = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	goto u
v:
	if i == T {
		goto a
	}
	f = c
	g = t
	h = i
	goto i
b:
	if d < l3 {
		goto P
	}
	N = l3
Q:
	if N <= F {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	an = F
	O = aE + af
	P = l2 + af
R:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aF != aG {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = an + 1
	if u < ao {
		goto S
	}
	ap = u
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	aq = 2
	if u != N {
		an = u
		O = O + aq
		P = P + aq
		goto R
	}
	goto c
y:
	K = 1
	ak = ah - K
	if ak != 0 {
		I = I + K
		J = J + K
		ah = ak
		goto x
	}
	L = H
	goto e
z:
	am = al
	goto A
P:
	N = d
	goto Q
S:
	ap = ao
	goto T
}
func Fn27623(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, a3, q, a4, l, a5, a6, a7, ai, a8, aj, n, a9, ak, al int32
	var am, an, ao, ba, bb, bc, ap, c, b, bd, aq, ar, be, as, r, bf int32
	var s, bg, bh, bi, bj, K, at, au, bk, t, bl, bm, bn, bo, bp, bq int32
	var L, av, aw, ax, ay, az, br, bs, e, aA, aB, aC, N, O, u, aD int32
	var P, aE, Q, R, v, aF, S, aG, w, T, x, aH, U, aI, V, aJ int32
	var g, h, i, o, bt, W, y, z, X, aK, Y, aL, aM, Z, A, B int32
	var aa, aN, aO, aP, ab, C, ac, aQ, ad, aR, aS, ae, j, k, aT, aU int32
	var aV, aW, aX, aY, bu, bv, bw, D, E, F, af, aZ, bx, ag, G, ah int32
	var H, I, a0, J, by, a1, a2, bz, bA, f int32
	_, _, _, _, _ = a6, bh, bn, bw, bz
	p = m.G0
	d = p + -64
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn28045(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= q {
		goto o
	}
p:
	l = Fn28044(m, 128)
	a = m.M
	if l == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q
	a6 = Fn27984(m, l, 128, 8956117, p+-16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+127)) = uint8(ai)
	a8 = Fn28022(m, l)
	a = m.M
	ag = l
	G = a8
	ah = ai
	H = 1
	I = l
f:
	if G != -1 {
		goto r
	}
s:
	Fn28045(m, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[163]))
	f = by
a:
	m.G0 = d - -64
	return f
t:
	aj = q << 3
	n = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[165])))
	switch a9 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		f = n
		goto a
	}
o:
	a4 = *(*int32)(unsafe.Add(a, _consts[166]))
	if q < a4 {
		goto t
	}
	goto p
q:
	a5 = *(*int32)(unsafe.Add(a, _consts[163]))
	f = a5
	goto a
d:
	return 0
g:
	af = Fn28022(m, E)
	a = m.M
	if n == 0 {
		goto x
	}
	aZ = Fn28022(m, n)
	a = m.M
	if uint32(-3-aZ) < uint32(af) {
		goto y
	}
	ag = E
	G = af + aZ + 2
	ah = n
	H = 0
	I = F
	goto f
e:
	E = D
	F = D
	goto g
z:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, _consts[167]))
	if aw == 0 {
		goto A
	}
	ay = aw
B:
	if uint32(av) <= 76 {
		goto C
	}
	az = 0
D:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[168]))))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	e = Fn27883(m, br+24459168, bs)
	a = m.M
	if (b^e)&3 != 0 {
		goto E
	}
	aA = 0
	aB = base.B2i32(c != aA)
	if e&3 == aA {
		goto F
	}
	if c == 0 {
		goto G
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	if aC == 0 {
		goto H
	}
	N = 1
	O = b + N
	u = c - N
	aD = 0
	P = e + N
	if P&3 == aD {
		goto h
	}
	if u == 0 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aE)
	if aE == 0 {
		j = u
		k = O
		goto b
	}
	Q = 2
	R = b + Q
	v = c - Q
	aF = 0
	S = e + Q
	if S&3 == aF {
		goto i
	}
	if v == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aG)
	if aG == 0 {
		j = v
		k = R
		goto b
	}
	w = 3
	T = b + w
	x = c - w
	aH = 0
	U = e + w
	if U&w == aH {
		goto j
	}
	if x == 0 {
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	if aI == 0 {
		j = x
		k = T
		goto b
	}
	V = 4
	aJ = c - V
	g = aJ
	h = b + V
	i = e + V
	o = base.B2i32(aJ != 0)
c:
	if o == 0 {
		ae = h
		goto k
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bt == 0 {
		goto I
	}
	if uint32(g) < 4 {
		A = g
		B = h
		aa = i
		goto l
	}
	W = g
	y = h
	z = i
J:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = -2139062144
	if (16843008-X|X)&aK != aK {
		aN = W
		aO = y
		aP = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	Y = 4
	aL = y + Y
	aM = z + Y
	Z = W - Y
	if 3 < uint32(Z) {
		W = Z
		y = aL
		z = aM
		goto J
	}
	A = Z
	B = aL
	aa = aM
l:
	if A == 0 {
		ae = B
		goto k
	}
	aN = A
	aO = B
	aP = aa
K:
	ab = aN
	C = aO
	ac = aP
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aQ)
	if aQ == 0 {
		goto M
	}
	ad = 1
	aR = C + ad
	aS = ab - ad
	if aS != 0 {
		ab = aS
		C = aR
		ac = ac + ad
		goto L
	}
	ae = aR
k:
	j = 0
	k = ae
b:
	if j != 0 {
		goto N
	}
O:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ap))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, _consts[167]))
	if aV == aT {
		goto P
	}
	aX = aV
Q:
	if uint32(aU) <= 76 {
		goto R
	}
	aY = 0
S:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[168]))))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	bw = Fn27883(m, bu+24459168, bv)
	a = m.M
	D = b
	goto e
m:
	if L != 0 {
		E = L
		F = 0
		goto g
	}
	f = n
	goto a
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = as & 255
	if r == 0 {
		f = n
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[169]))
	if bf <= r {
		goto T
	}
	K = r << 3
	at = 8388607
	au = int32(uint32(as)>>8) & at
	if au == at {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	if bk != 1 {
		goto n
	}
	t = Fn28044(m, 128)
	a = m.M
	if t == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm
	bn = Fn27984(m, t, 128, 8577272, p+-48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto d
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+127)) = uint8(bp)
	D = t
	goto e
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq-3) < 4294967287 {
		goto V
	}
	ar = 2 - aq
W:
	be = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[172])))
	L = be
	goto m
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, _consts[167]))
	if al == 0 {
		goto X
	}
	an = al
Y:
	if uint32(ak) <= 76 {
		goto Z
	}
	ao = 0
aa:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[168]))))
	bb = *(*int32)(unsafe.Add(a, uint32(an)+20))
	bc = Fn27883(m, ba+24459168, bb)
	a = m.M
	ap = Fn28022(m, bc)
	a = m.M
	c = ap + 1
	b = Fn28044(m, c)
	a = m.M
	if b != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, _consts[163]))
	f = bd
	goto a
X:
	am = 25711880
	*(*int32)(unsafe.Add(a, _consts[167])) = am
	an = am
	goto Y
Z:
	ao = ak
	goto aa
V:
	ar = 9
	goto W
T:
	s = Fn28044(m, 128)
	a = m.M
	if s == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	bh = Fn27984(m, s, 128, 8431643, p+-32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+127)) = uint8(bj)
	D = s
	goto e
ab:
	bg = *(*int32)(unsafe.Add(a, _consts[163]))
	f = bg
	goto a
n:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	L = bq
	goto m
U:
	bl = *(*int32)(unsafe.Add(a, _consts[163]))
	f = bl
	goto a
A:
	ax = 25711880
	*(*int32)(unsafe.Add(a, _consts[167])) = ax
	ay = ax
	goto B
C:
	az = av
	goto D
E:
	A = c
	B = b
	aa = e
	goto l
F:
	g = c
	h = b
	i = e
	o = aB
	goto c
G:
	g = c
	h = b
	i = e
	o = aB
	goto c
H:
	j = c
	k = b
	goto b
h:
	g = u
	h = O
	i = P
	o = base.B2i32(u != aD)
	goto c
i:
	g = v
	h = R
	i = S
	o = base.B2i32(v != aF)
	goto c
j:
	g = x
	h = T
	i = U
	o = base.B2i32(x != aH)
	goto c
I:
	j = g
	k = h
	goto b
M:
	j = ab
	k = C
	goto b
N:
	base.MemoryFill(m, k, int32(0), j)
	goto O
P:
	aW = 25711880
	*(*int32)(unsafe.Add(a, _consts[167])) = aW
	aX = aW
	goto Q
R:
	aY = aU
	goto S
x:
	ag = E
	G = af
	ah = 0
	H = 1
	I = F
	goto f
y:
	Fn28045(m, F)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[163]))
	f = bx
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	if H != 0 {
		goto ad
	}
	a1 = 9299296
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	if H != 0 {
		goto af
	}
	a2 = ah
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	bz = Fn27984(m, J, a0, 8559066, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	Fn28045(m, I)
	a = m.M
	f = J
	goto a
r:
	a0 = G + 1
	J = Fn28044(m, a0)
	a = m.M
	if J != 0 {
		goto ac
	}
	goto s
ad:
	a1 = 9357320
	goto ae
af:
	a2 = 9357320
	goto ag
}
func Fn27673(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var z, ag, f, b, q, r, A, g, B, C, ah, D, E, s, F, G int32
	var H, ai, I, J, t, K, aj, u, ak, al, am, an, h, v, L, N int32
	var O, ao, w, ap, aq, ar, as, at, P, au, av, d int32
	var Q, c, R, S, i, aw, T, U, j, ax, ay, az, V, W, x, k int64
	var aA, X, Y, aB, Z, l, n, aa, aC, ab, ac, y, o, aD, ad, ae int64
	var aE, aF, e, p, af int64
	z = 0
	Q = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	b = Fn28044(m, 72)
	a = m.M
	if b == z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	q = b + 4
	if l1 == c {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	g = b + 16
	R = 16
	B = 0
	if l1 != 0 {
		goto g
	}
h:
	s = 1
b:
	if s != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(W) < uint64(V) {
		goto n
	}
	x = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	k = x
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(k) < uint64(aA) {
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, an)
	a = m.M
s:
	Fn28045(m, b)
	a = m.M
	d = 0
a:
	m.G0 = f + 16
	return d
e:
	d = 0
	goto a
f:
	r = Fn28044(m, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(r))) = 0
		d = b
		goto a
	}
	Fn28045(m, b)
	a = m.M
	A = 0
	if l2 != 0 {
		goto t
	}
u:
	d = A
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto u
v:
	h = l0
	Z = l1
	l = Q
	n = Q
	v = z
w:
	L = h + 8
	aa = *(*int64)(unsafe.Add(a, uint32(L)))
	if aa != 0 {
		goto x
	}
	e = l
	p = n
y:
	af = Z - 1
	if af != 0 {
		h = h + 16
		Z = af
		l = e
		n = p
		v = v + 8
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(av+base.I32_wrap_i64(e)<<3))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	d = b
	goto a
g:
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	i = S + l1
	if uint64(S) <= uint64(i) {
		goto z
	}
A:
	C = 0
	Fn27619(m, B, 14, C)
	a = m.M
	s = C
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn28047(m, ah, base.I32_wrap_i64(R*i))
	a = m.M
	if D == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto h
z:
	aw = base.I64_div_u_s(int64(4294967295), R)
	if uint64(i) <= uint64(aw) {
		goto B
	}
	goto A
C:
	E = 0
	Fn27619(m, B, 14, E)
	a = m.M
	s = E
	goto b
i:
	F = f + 8
	T = 8
	G = 0
	if l1 != 0 {
		goto D
	}
E:
	t = 1
c:
	if t != 0 {
		goto v
	}
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ay - l1
	goto j
D:
	U = *(*int64)(unsafe.Add(a, uint32(F)))
	j = U + l1
	if uint64(U) <= uint64(j) {
		goto F
	}
G:
	H = 0
	Fn27619(m, G, 14, H)
	a = m.M
	t = H
	goto c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	I = Fn28047(m, ai, base.I32_wrap_i64(T*j))
	a = m.M
	if I == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	goto E
F:
	ax = base.I64_div_u_s(int64(4294967295), T)
	if uint64(j) <= uint64(ax) {
		goto H
	}
	goto G
I:
	J = 0
	Fn27619(m, G, 14, J)
	a = m.M
	t = J
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto l
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k = az
	goto p
n:
	x = V
	goto o
q:
	u = base.I32_wrap_i64(k) << 4
	X = k
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+u)))
	Fn28045(m, al)
	a = m.M
	Y = X + 1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(Y) < uint64(aB) {
		u = u + 16
		X = Y
		goto J
	}
	goto r
x:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)))
		P = at + base.I32_wrap_i64(l)<<4
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = aa
		au = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(au+v))) = n
		*(*int32)(unsafe.Add(a, uint32(P))) = N
		aF = *(*int64)(unsafe.Add(a, uint32(L)))
		e = l + 1
		p = aF + n
		goto y
	}
	if l2 != 0 {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = 0
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	y = ac
O:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	o = y
P:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(o) < uint64(aD) {
		goto Q
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, as)
	a = m.M
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto L
M:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = aC
	goto P
N:
	y = ab
	goto O
Q:
	w = base.I32_wrap_i64(o) << 4
	ad = o
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+w)))
	Fn28045(m, aq)
	a = m.M
	ae = ad + 1
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ae) < uint64(aE) {
		w = w + 16
		ad = ae
		goto R
	}
	goto d
	goto d
}
func Fn27731(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var az, k, r, N, O, P, Q, R, S, s, aA, t, b, T, U, aB int32
	var aC, u, aD, v, V, W, aE, aF, w, x, aG, aH, aI, X, aJ, aK int32
	var d, aL, y, z, Y, A, aM, aN, e, aO, B, C, Z, D, aP, aQ int32
	var aR, aa, aS, aT, aU, c, ab, E, F, ac, ad, g, f, ae, af, ag int32
	var aV, ah, ai, aW, aX, aY, l int32
	var aZ, i, aj, ak, al, G, j, am, an, a0, n, a1, H, ao, ap, a2 int64
	var aq, o, a3, a4, I, ar, as, a5, p, J, h, at, q, a6, au, av int64
	var aw, a7, a8, a9, ba, bb, bc, bd, K, be, ax, ay, L int64
	az = m.G0
	k = az - 16
	m.G0 = k
	r = -1
	N = 18
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(aZ) <= uint64(l1) {
		t = N
		goto d
	}
	O = base.I32_wrap_i64(l1)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = l2 & 8
	if Q == 0 {
		goto h
	}
i:
	S = P + O<<4
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	if s == 0 {
		t = N
		goto d
	}
	if Q != 0 {
		b = s
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if aA&1 == 0 {
		b = s
		goto b
	}
	t = 23
d:
	Fn27619(m, l0+8, t, 0)
	a = m.M
	b = 0
b:
	if b == 0 {
		l = r
		goto c
	}
	T = l0 + 8
	U = Fn27608(m, l0, l1, l2, T)
	a = m.M
	if U == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U)+48))
	aC = Fn27738(m, aB, 0, l2, T)
	a = m.M
	u = aC
k:
	if u == 0 {
		l = r
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = aD + base.I32_wrap_i64(l1)<<4
	V = l2 & 8
	if V != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if W == 0 {
		goto e
	}
	aE = Fn27723(m, W, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	if aE < 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	aj = i & 64
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 4294967294 <= uint32(x) {
		goto n
	}
	if aj != 0 {
		goto o
	}
	al = i
p:
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(x)
	G = al | 64
q:
	*(*int64)(unsafe.Add(a, uint32(l3))) = G
	j = G
r:
	am = 68
	if j&am != am {
		n = j
		goto f
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aI != 0 {
		n = j
		goto f
	}
	an = j | 8
	*(*int64)(unsafe.Add(a, uint32(l3))) = an
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a0
	n = an
f:
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X == 0 {
		h = n
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ&32 == 0 {
		h = n
		goto a
	}
	aK = m.G0
	d = aK - 48
	m.G0 = d
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aL == 1 {
		goto s
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y & 31
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(z) >> 11)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = int32(uint32(y)>>9) + 80
	Y = 5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(z)>>(uint(Y)%32)) & 63
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z << (uint(A) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32(y)>>(uint(Y)%32))&15 - A
	ao = Fn27855(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = ao
t:
	m.G0 = d + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ap
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	J = a2 | 16
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	h = J
a:
	if V != 0 {
		L = h
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT&8 == 0 {
		L = h
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	if at == 0 {
		goto v
	}
	ax = h
	ay = at
w:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ay
	aY = 8
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(aY)
	L = ax&4294967207 | 80
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l3))) = L | 3
	l = 0
c:
	m.G0 = k + 16
	return l
h:
	R = *(*int32)(unsafe.Add(a, uint32(P+O<<4)+4))
	if R != 0 {
		b = R
		goto b
	}
	goto i
j:
	u = 0
	goto k
e:
	aq = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = o
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = aM
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = a3
	aN = m.G0
	e = aN - 48
	m.G0 = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aO == 1 {
		goto x
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B & 31
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(C) >> 11)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = int32(uint32(B)>>9) + 80
	Z = 5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(C)>>(uint(Z)%32)) & 63
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C << (uint(D) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = int32(uint32(B)>>(uint(Z)%32))&15 - D
	ar = Fn27855(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = ar
y:
	m.G0 = e + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = as
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a5
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	*(*uint16)(unsafe.Add(a, uint32(l3)+54)) = uint16(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	p = base.I64_extend_i32_u(aR<<5|220) & 252
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa == 0 {
		h = p
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aS&1 == 0 {
		h = p
		goto a
	}
	J = p & 244
	goto u
l:
	return 0
m:
	w = l0 + 8
	if w != 0 {
		goto z
	}
A:
	l = r
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 15
	goto A
n:
	if aj != 0 {
		goto B
	}
C:
	G = i & 4294967223
	goto q
B:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aG != 0 {
		j = i
		goto r
	}
	goto C
o:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if x == aH {
		goto D
	}
	ak = i & 4294967287
E:
	al = ak
	goto p
D:
	ak = i
	goto E
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ap = a1
	goto t
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	as = a4
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 563657728
	aU = m.G0
	c = aU - 48
	m.G0 = c
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	ab = k + 12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E & 31
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(F) >> 11)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32(E)>>9) + 80
	ac = 5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(F)>>(uint(ac)%32)) & 63
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F << (uint(ad) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(E)>>(uint(ac)%32))&15 - ad
	g = m.G0
	f = g + -64
	m.G0 = f
	a6 = Fn27854(m, c)
	a = m.M
	ae = g + -16
	af = g + -12
	ag = g + -8
	Fn27852(m, ae, af, g+-52, ag)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ai != aW {
		goto F
	}
	au = q
G:
	if 0 <= ai {
		goto H
	}
	av = 0
I:
	aw = a6 - (av + base.I64_extend_i32_s(ah))
	Fn27852(m, ae, af, g+-52, ag)
	a = m.M
	a7 = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	aX = Fn27849(m, aw+a7, g+-48)
	a = m.M
	if 0 <= aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
	K = -1
K:
	m.G0 = f - -64
	m.G0 = c + 48
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = K
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	ax = be
	ay = K
	goto w
F:
	au = base.I64_extend_i32_s(aV - ah)
	goto G
H:
	av = au
	goto I
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	K = aw
	goto K
}
func Fn28049(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn28044(m, u+G+12)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[173]))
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
	*(*int32)(unsafe.Add(a, _consts[174])) = o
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
	cw = *(*int32)(unsafe.Add(a, _consts[173]))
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
	*(*int32)(unsafe.Add(a, _consts[174])) = p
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	bo = *(*int32)(unsafe.Add(a, _consts[175]))
	bp = int32(1) << (uint(I) % 32)
	if bo&bp == 0 {
		goto L
	}
	if I != 31 {
		goto M
	}
	bq = 0
N:
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[176])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[176])))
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
	ca = 25714460
	cb = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = cb & base.I32_rotl(int32(-2), int32(uint32(ag)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[176]))) = j
	if j != 0 {
		goto T
	}
	cd = 25714464
	ce = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[175])) = ce & base.I32_rotl(int32(-2), a5)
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
	*(*int32)(unsafe.Add(a, _consts[174])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bi = bh << 2
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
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
	cg = *(*int32)(unsafe.Add(a, _consts[178]))
	if cg == f {
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[173]))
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
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	ch = 25714472
	ci = *(*int32)(unsafe.Add(a, _consts[179]))
	a7 = ci + h
	*(*int32)(unsafe.Add(a, _consts[179])) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 | 1
	cj = *(*int32)(unsafe.Add(a, _consts[173]))
	if b != cj {
		goto g
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = a8
	*(*int32)(unsafe.Add(a, _consts[173])) = a8
	goto d
ak:
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	ck = 25714468
	cl = *(*int32)(unsafe.Add(a, _consts[174]))
	ah = cl + h
	*(*int32)(unsafe.Add(a, _consts[174])) = ah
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
	cm = 25714460
	cn = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = cn & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176]))) = k
	if k != 0 {
		goto af
	}
	cp = 25714464
	cq = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[175])) = cq & base.I32_rotl(int32(-2), bh)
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
	bj = av + 25714500
	bk = *(*int32)(unsafe.Add(a, _consts[177]))
	bl = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if bk&bl == 0 {
		goto ap
	}
	cs = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	aw = cs
aq:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
ap:
	*(*int32)(unsafe.Add(a, _consts[177])) = int32(int64(bl) | int64(bk))
	aw = bj
	goto aq
J:
	bm = base.I32_clz(int32(uint32(r) >> 8))
	bn = 1
	I = int32(uint32(r)>>(uint(38-bm)%32))&bn | bm<<(uint(bn)%32) ^ 62
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[176]))) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = int32(int64(bp) | int64(bo))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 25714764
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
	bY = *(*int32)(unsafe.Add(a, _consts[175]))
	bZ = int32(1) << (uint(K) % 32)
	if bY&bZ == 0 {
		goto aw
	}
	if K != 31 {
		goto ax
	}
	b0 = 0
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[176])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[176])))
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
	cx = 25714460
	cy = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = cy & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[176]))) = l
	if l != 0 {
		goto aE
	}
	cA = 25714464
	cB = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[175])) = cB & base.I32_rotl(int32(-2), bF)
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
	*(*int32)(unsafe.Add(a, _consts[174])) = ab
	goto b
l:
	if ac == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bS = bR << 2
	cL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[176])))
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
	cD = *(*int32)(unsafe.Add(a, _consts[178]))
	if cD == g {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[173]))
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
	*(*int32)(unsafe.Add(a, _consts[178])) = c
	cE = 25714472
	cF = *(*int32)(unsafe.Add(a, _consts[179]))
	bH = cF + i
	*(*int32)(unsafe.Add(a, _consts[179])) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH | 1
	cG = *(*int32)(unsafe.Add(a, _consts[173]))
	if c != cG {
		goto h
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = bI
	*(*int32)(unsafe.Add(a, _consts[173])) = bI
	goto b
aV:
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	cH = 25714468
	cI = *(*int32)(unsafe.Add(a, _consts[174]))
	ak = cI + i
	*(*int32)(unsafe.Add(a, _consts[174])) = ak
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
	cJ = 25714460
	cK = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = cK & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[176]))) = n
	if n != 0 {
		goto aQ
	}
	cM = 25714464
	cN = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[175])) = cN & base.I32_rotl(int32(-2), bR)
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
	bT = aK + 25714500
	bU = *(*int32)(unsafe.Add(a, _consts[177]))
	bV = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bU&bV == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[180])))
	aL = cP
a1:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[180]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto b
a0:
	*(*int32)(unsafe.Add(a, _consts[177])) = int32(int64(bV) | int64(bU))
	aL = bT
	goto a1
au:
	bW = base.I32_clz(int32(uint32(s) >> 8))
	bX = 1
	K = int32(uint32(s)>>(uint(38-bW)%32))&bX | bW<<(uint(bX)%32) ^ 62
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[176]))) = c
	*(*int32)(unsafe.Add(a, _consts[175])) = int32(int64(bZ) | int64(bY))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 25714764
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
