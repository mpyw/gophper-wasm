//go:build !arm64 && !amd64

package p135

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p134"
	"unsafe"
)

func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, r, s, t, u, v, w, f, x, y, z, A, B, g, C int32
	var D, E, F, G, h, H, I, J, K, L, i, N, O, P, Q, R int32
	var j, S, T, U, V, W, k, X, Y, Z, aa, ab, d, ac, ad, ae int32
	var af, ag, ah, ai, l, aj, ak, al int32
	var am, an, n, b, o, e, p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q == 0 {
		goto b
	}
	c = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r - 1 {
	case 0:
		goto d
	default:
	case 5:
		goto e
	}
b:
	ak = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return ak
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if ad^1702260329|(ae^29810) != 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af == 4 {
		goto f
	}
	ah = Fn11633(m, l2, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = ah
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = l
	return l2
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch s - 100 {
	case 0:
		goto h
	default:
		goto b
	case 2:
	case 4:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 15:
		goto l
	case 21:
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 5 {
		goto n
	}
	an = Fn11645(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = an
o:
	b = base.F64_mul(n, float64(1e+06))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto p
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto q
	}
	d = base.I32_trunc_sat_f64_s(b)
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = base.I64_extend_i32_s(d)
	return l2
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 4 {
		goto r
	}
	V = Fn11633(m, l2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = base.I64_extend_i32_s(k)
	return l2
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 4 {
		goto t
	}
	Q = Fn11633(m, l2, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = Q
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = base.I64_extend_i32_s(j)
	return l2
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I == 4 {
		goto v
	}
	K = Fn11633(m, l2, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_s(i)
	return l2
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if D == 4 {
		goto x
	}
	F = Fn11633(m, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_s(h)
	return l2
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if y == 4 {
		goto z
	}
	A = Fn11633(m, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(g)
	return l2
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 4 {
		goto B
	}
	v = Fn11633(m, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
C:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_s(f)
	return l2
B:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = u
	goto C
a:
	return 0
z:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = z
	goto A
x:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = E
	goto y
v:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = J
	goto w
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = P
	goto u
r:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = U
	goto s
n:
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = am
	goto o
p:
	Fn11644(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = 0
	goto c
q:
	Fn11644(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), o)), b)
	if base.F64_lt(e, float64(0)) != 0 {
		goto D
	}
	p = e
E:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
D:
	p = base.F64_add(base.F64_ceil(e), o)
	goto E
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = ag
	goto g
}
func Fn271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, g, t, Z, u, aa, ab, k, ac, v, ad, ae, af, l, w, ag int32
	var x, y, z, A, B, ah, ai, aj, ak, b, n, c, o, al, h, C int32
	var D, E, am, F, e, an, ao, ap, aq, p, ar, q, as, at, au, av int32
	var G int32
	var d, H, i, f, I, J, j, K, L, N, O, P, aw, Q, r, R int64
	var S, T, U, V, s, W, X int64
	_, _ = aj, ap
	Y = m.G0
	g = Y - 16
	m.G0 = g
	t = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != t {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 4 {
		goto e
	}
	ad = Fn9548(m, k, g+12, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		x = 9
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = af
g:
	if 0 <= l {
		goto h
	}
	w = 1
	Fn9533(m, w, 9211118, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = w
f:
	y = k
	z = x
	A = 1
i:
	B = 0
	Fn9525(m, z, A, B, B, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = g + 16
	return
h:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn9569(m, l1, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 16
	c = b - n
	o = ab - n
	al = m.G0
	h = al - n
	m.G0 = h
	d = base.I64_extend_i32_u(l)
	if d == 0 {
		goto j
	}
	H = 0
	i = *(*int64)(unsafe.Add(a, uint32(o)))
	f = 32
	I = int64(uint64(i) >> (uint(f) % 64))
	J = int64(uint64(d) >> (uint(f) % 64))
	j = 4294967295
	K = i & j
	L = d & j
	N = K * L
	O = int64(uint64(N)>>(uint(f)%64)) + K*J
	P = L*I + O&j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d*H + H*i + I*J + int64(uint64(O)>>(uint(f)%64)) + int64(uint64(P)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(h))) = N&j | P<<(uint(f)%64)
	D = 13
	aw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if aw != 0 {
		e = D
		goto b
	}
	Q = d * i
	r = 1000000000
	R = base.I64_div_u_s(d, r)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(o)+8)))
	T = (d - R*r) * S
	U = base.I64_div_u_s(T, r)
	V = U + S*R
	if uint64(V^-1) < uint64(Q) {
		e = D
		goto b
	}
	s = V + Q
	if 9223372035 < uint64(s) {
		e = 10
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	W = T - U*1000000000
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(W)
	E = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if s|W == 0 {
		goto k
	}
	F = am
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(F)
	e = E
b:
	m.G0 = h + 16
	if e != 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(X) {
		goto n
	}
	p = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(X)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar & q
	as = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at & q
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au & q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b-p))))
	if av != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto c
d:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		y = 0
		z = t
		A = 0
		goto i
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	l = v
	goto g
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	e = 0
	goto b
k:
	F = E
	goto l
m:
	Fn258(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
n:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn9980(m, ao, 9230319, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	G = 3
	goto p
}
func Fn1266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, au, av, aw, s, H, I, ax, ay, az, c, J, t, K int32
	var L, u, aA, v, N, aB, O, P, aC, w, f, Q, aD, x, y, R int32
	var z, A, S, aE, T, l, aF, aG, B, aH, d, aI, aJ, U, aK, V int32
	var aL, W, aM, aN, aO, n, X, i, Y, j, Z, aa, aP, ab, aQ, o int32
	var ac, e, ad, ae, af, ag, ah, C, g, D, k, ai, E, aj, ak, p int32
	var q, al, am, aR, an, ao, F, G, ap, aS, aq, r, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, ar, h, a3 int32
	_, _, _, _ = aN, aT, aV, aX
	as = m.G0
	b = as - 48
	m.G0 = b
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 39
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 38
	av = Fn9560(m, au, 9289433, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = s - 16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == J {
		goto n
	}
	K = 1
	L = 0
	u = Fn12257(m, t, -1, L)
	a = m.M
	if u == L {
		v = K
		goto i
	}
	if t == u {
		v = K
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = base.B2i32(aA&255 != 0)
i:
	N = v
o:
	if N != 0 {
		goto p
	}
	O = s - 12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto q
	}
	w = J
r:
	f = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q == f {
		d = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aD != 13 {
		d = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w == 0 {
		goto s
	}
	if x == 0 {
		d = f
		goto b
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	R = 8708595
	if y == R {
		goto u
	}
	if y == 0 {
		goto v
	}
	z = y
	A = R
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != aE {
		goto x
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto w
	}
	l = 1
f:
	if l == 0 {
		d = f
		goto b
	}
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = Fn11702(m, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if B == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	d = B
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = Fn1218(m, H, c, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if U == 0 {
		goto z
	}
	if V&1 != 0 {
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if aZ&1 == 0 {
		goto j
	}
	h = 3
c:
	if d != 0 {
		goto A
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
e:
	m.G0 = b + 48
	return
a:
	return
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn11869(m, 0, 9034556, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
n:
	N = -1
	goto o
p:
	Fn1201(m, 5, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	w = base.B2i32(aC == 2)
	goto r
s:
	if x != 0 {
		goto t
	}
	goto y
u:
	l = 1
	goto f
v:
	l = 0
	goto f
x:
	l = 0
	goto f
z:
	if V&1 != 0 {
		goto B
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if aL&1 == 0 {
		h = 2
		goto c
	}
B:
	if w != 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = b + 32
	i = 0
	if n == i {
		o = i
		goto d
	}
	if X == 0 {
		o = i
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y == 58 {
		o = i
		goto d
	}
	j = i
	Z = Y
D:
	aa = Z & 255
	if aa == 0 {
		goto l
	}
	if aa != 58 {
		goto E
	}
	ab = n + j + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = j
	ac = ab
F:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != 0 {
		goto G
	}
H:
	ao = 8527451
	if e == ao {
		goto I
	}
	if e == 0 {
		goto J
	}
	F = e
	G = ao
K:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ap != aS {
		goto L
	}
	aq = 1
	if ap != 0 {
		F = F + aq
		G = G + aq
		goto K
	}
	r = 1
g:
	if r != 0 {
		goto M
	}
	aV = Fn12488(m, c, e, 9355702)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
N:
	h = 3
	goto c
C:
	W = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = Fn12467(m, c, W, aM, W)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = 3
	goto c
d:
	ac = o
	goto F
l:
	o = 0
	goto d
E:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j+(n+1)))))
	j = j + 1
	Z = aP
	goto D
O:
	aX = Fn12404(m, c, 9355702, e+ae+1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = 3
	goto c
G:
	ad = 9157050
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = ae + 1
	if af == 0 {
		goto P
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ag == 0 {
		goto Q
	}
	ah = 1
	C = e + ah
	g = ad
	D = af - ah
	k = ag
R:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != ai {
		p = g
		q = k
		goto h
	}
	if ai == 0 {
		p = g
		q = k
		goto h
	}
	if D == 0 {
		p = g
		q = k
		goto h
	}
	E = 1
	aj = g + E
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak != 0 {
		C = C + E
		g = aj
		D = D - E
		k = ak
		goto R
	}
	p = aj
	q = 0
h:
	al = p
	am = q
S:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	an = am - aR
T:
	if an == 0 {
		goto O
	}
	goto H
P:
	an = 0
	goto T
Q:
	al = ad
	am = 0
	goto S
I:
	r = 1
	goto g
J:
	r = 0
	goto g
L:
	r = 0
	goto g
M:
	aT = Fn12404(m, c, 9355702, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto N
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	a1 = Fn1222(m, c, U, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto U
	}
	ar = 3
V:
	h = ar
	goto c
U:
	ar = 2
	goto V
A:
	Fn9438(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var H, b, I, x, y, d, J, K, z, L, N, q, O, r, s, A int32
	var t, u, e, v, w, j, k, o, B, P, C, f, l, g, c, Q int32
	var R, S, n, h, i, D, E, T, F, U, V, p, W, G int32
	H = m.G0
	b = H - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = I + (x-base.B2i32(x != 0))*432
	d = y + l4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J != 0 {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+160)))
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	Fn1771(m, 8810652, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	G = -1
k:
	m.G0 = b + 80
	return G
i:
	if l8 != 0 {
		goto l
	}
	z = l5
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	Fn1771(m, 9260049, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
l:
	K = Fn27955(m, d)
	a = m.M
	z = K
	goto m
a:
	return 0
d:
	w = 0
	if e&255 == w {
		n = e
		h = w
		goto b
	}
	if l3 == 0 {
		n = e
		h = w
		goto b
	}
	j = e
	k = 0
n:
	o = j & 255
	if 0 <= base.I32_extend8_s(j) {
		goto o
	}
p:
	B = Fn27947(m, l7, o)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if P == o&255 {
		goto q
	}
	C = 0
r:
	if C != 0 {
		goto h
	}
	g = j
	c = k
e:
	if c != l5 {
		n = g
		h = c
		goto b
	}
	if g&255 == 0 {
		n = g
		h = c
		goto b
	}
	if l8 != 0 {
		goto s
	}
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if R&64 == 0 {
		p = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	Fn1771(m, 8428137, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = c
f:
	if p != 0 {
		G = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn1746(m, l0, 9260946, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
u:
	r = q
	s = l2
v:
	A = r & 255
	if base.B2i32(5 <= uint32(A-9))&base.B2i32(A != 32) != 0 {
		e = r
		v = s
		goto d
	}
	t = s + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 < u {
		r = u
		s = t
		goto v
	}
	e = u
	v = t
	goto d
j:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 < q {
		goto u
	}
	e = q
	v = l2
	goto d
b:
	i = n & 255
	if uint32(i-9) < 5 {
		goto c
	}
	if i == 32 {
		goto c
	}
	D = base.I32_extend8_s(n)
	if 0 <= D {
		goto w
	}
x:
	E = Fn27947(m, l7, i)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if T == i&255 {
		goto y
	}
	F = 0
z:
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1771(m, 9267437, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	if l8 == 0 {
		p = h
		goto f
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(V)
	p = h
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(j)
	f = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+(v+1)))))
	if l == 0 {
		g = l
		c = f
		goto e
	}
	if uint32(l3) <= uint32(f) {
		g = l
		c = f
		goto e
	}
	if uint32(f) < uint32(l5) {
		j = l
		k = f
		goto n
	}
	g = l
	c = f
	goto e
o:
	if base.B2i32(uint32(o-48) < 10)|base.B2i32(uint32(o|32-97) < 26) != 0 {
		goto h
	}
	goto p
q:
	C = B
	goto r
s:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+d-1))) = uint8(Q)
	goto t
w:
	if base.B2i32(uint32(i-48) < 10)|base.B2i32(uint32(i|32-97) < 26) != 0 {
		goto c
	}
	goto x
y:
	F = E
	goto z
}
func Fn2656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, s, c, t, u, v, w, l, x, y, f, z, e, n, A, b int32
	var o, B, C, g, D, E, F, G, H, I, J, K, L, N, O, P int32
	var p, i, Q, R, S, T, U, d, j, V, W, X, Y, q, Z, aa int32
	var ab int32
	var r, ac, h float64
	k = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	Fn2371(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if v == 8 {
		goto f
	}
	l = 0
g:
	x = Fn9561(m, u, l, 8719011, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	n = e - 16
	Fn2371(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if b == 0 {
		goto h
	}
	if uint32(f) <= 19 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 16
c:
	q = e - 12
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[3])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa <= 0 {
		goto d
	}
	Fn2379(m, n, 8782789)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = c + 32
	return
a:
	return
f:
	l = l0 + 16
	goto g
h:
	o = 0
	Fn11869(m, o, 8597536, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
i:
	if f != 12 {
		goto j
	}
	r = float64(-1)
	if b == 0 {
		h = r
		goto e
	}
	j = Fn12103(m, b, 23915624, 23892336, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == 0 {
		h = r
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+200))
	ac = m.T0[X].(func(*base.Module, int32) float64)(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = ac
e:
	if base.F64_eq(h, float64(-1)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	goto c
j:
	C = m.G0
	g = C - 16
	m.G0 = g
	switch f - 3 {
	case 0:
		goto l
	case 1, 2:
		goto m
	case 3:
		goto n
	case 4, 5:
		goto o
	default:
	case 8:
		goto p
	case 16:
		goto q
	}
	p = -1
	if b == 0 {
		d = p
		goto b
	}
	i = Fn12103(m, b, 23915624, 23892336, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+152))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, i, f, g+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
b:
	m.G0 = g + 16
	if d == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+136))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = K
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = J
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = I
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = H
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+100))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 16
	goto c
}
func Fn2934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, af, b, i, A, ag, j, ah, ai, B, C, aj, k, D, l, ak int32
	var al, E, am, an, n, ao, F, G, ap, aq, ar, o, as, p, H, I int32
	var at, J, c, K, q, au, av, g, aw, ax, f, r, L, N, d, O int32
	var ay, h, az, aA, aB, P, Q, R, S, T, s, aC, U, V, W, X int32
	var Y, t, u, v, w, aD int32
	var Z, aa, aE, aF, aG, aH, aI, x, ab, y, ac, ad, ae, z int64
	_ = aw
	e = 0
	af = m.G0
	b = af - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto h
	}
	j = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 6 {
		goto i
	}
	B = 1
	C = Fn9542(m, j, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto d
	}
	t = 9
	u = j
	v = B
	w = 4
e:
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
h:
	A = 1
	Fn9524(m, A, 3)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		t = A
		u = e
		v = e
		w = 0
		goto e
	}
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i == 1 {
		p = e
		goto c
	}
	l = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto j
	}
	E = 2
	am = Fn9548(m, l, b+12, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		X = l
		Y = E
		goto f
	}
k:
	if i != 3 {
		p = e
		goto c
	}
	n = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto l
	}
	G = 3
	ap = Fn9548(m, n, b+8, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		X = n
		Y = G
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ar
m:
	if o&-1048577 == 0 {
		p = o
		goto c
	}
	Fn9533(m, 3, 9246082, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
i:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	k = ai
	goto d
f:
	t = 9
	u = X
	v = Y
	w = 0
	goto e
c:
	if D == 0 {
		goto n
	}
	aa = 0
	*(*int64)(unsafe.Add(a, _consts[4])) = aa
	H = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = H
	*(*int64)(unsafe.Add(a, _consts[6])) = aa
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I <= H {
		goto o
	}
	J = 16
	c = b + 32
	K = 0
	base.MemoryFill(m, c, K, int32(128))
	q = k + J
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + D
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b + J
	aE = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aH
	au = Fn2914(m, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto p
	}
	W = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	o = F
	goto m
n:
	Z = 0
	*(*int64)(unsafe.Add(a, _consts[11])) = Z
	*(*int32)(unsafe.Add(a, _consts[5])) = 4
	*(*int64)(unsafe.Add(a, _consts[12])) = Z
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	g = b + 32
	aw = 25538024
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, _consts[5])) = ax
	aI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, _consts[4])) = aI
	x = 1
	f = *(*int32)(unsafe.Add(a, uint32(g)+28))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(r) <= uint32(f) {
		z = x
		goto g
	}
	L = r - f
	N = L & 3
	if uint32(f-r) <= 4294967292 {
		goto r
	}
	S = f
	ac = x
s:
	T = N
	s = S
	ad = ac
t:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	ae = ad + base.I64_extend_i32_u(base.B2i32(-65 < aC))
	U = 1
	V = T - U
	if V != 0 {
		T = V
		s = s + U
		ad = ae
		goto t
	}
	z = ae
g:
	*(*int64)(unsafe.Add(a, _consts[6])) = z
	W = 2
	goto q
r:
	d = f
	ab = x
	O = L & -4
u:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	h = -65
	az = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	y = base.I64_extend_i32_u(base.B2i32(h < ay)) + (base.I64_extend_i32_u(base.B2i32(h < az)) + (base.I64_extend_i32_u(base.B2i32(h < aA)) + (ab + base.I64_extend_i32_u(base.B2i32(h < aB)))))
	P = 4
	Q = d + P
	R = O - P
	if R != 0 {
		d = Q
		ab = y
		O = R
		goto u
	}
	if N == 0 {
		z = y
		goto g
	}
	S = Q
	ac = y
	goto s
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, i, v, w, x, y, j, g, h, k int32
	var l, d, z, A, B, C, n, D, E, F, G, H, I, J, K, o int32
	var L, N, O, P, Q, c, e, f, R int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b&15 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 == 126 {
		c = b + 2
		goto a
	}
	if b == 16 {
		goto o
	}
	if 127 < uint32(l0) {
		goto g
	}
	if b != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
	f = -1
h:
	R = m.G0
	m.G0 = R + 32
	return f
l:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	goto h
c:
	e = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	goto c
n:
	if l0 != 125 {
		goto j
	}
	if b != 18 {
		goto j
	}
	c = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	if 93 < uint32(l0-33) {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto k
	}
	g = l0 + j*192
	switch g - 6372 {
	case 0:
		d = 12539
		goto e
	default:
	case 6:
		goto p
	case 8:
		goto q
	}
	h = g - 192
	if h&32736 == 7200 {
		goto f
	}
	if uint32(h-6368) < 11 {
		goto f
	}
	k = g - 128
	if k == 6499 {
		goto f
	}
	if uint32(h-7547) < 10 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[14]))))
	if l != 0 {
		d = l
		goto e
	}
f:
	d = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto c
	}
	f = -1
	goto h
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	e = i
	goto d
o:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	c = 17
	goto a
b:
	return 0
k:
	n = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, n, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	e = n
	goto d
q:
	d = 8741
	goto e
p:
	d = 8213
	goto e
j:
	switch l0 - 123 {
	case 0:
		goto r
	case 1, 2:
		goto i
	case 3:
		goto s
	default:
	}
	if l0 == 10 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b - 2
	o = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, o, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if 0 <= O {
		goto c
	}
	e = o
	goto d
t:
	c = b - 2
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = Q - 2
	goto a
s:
	if b != 2 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto u
	}
	f = -1
	goto h
r:
	if b != 2 {
		goto i
	}
	c = 16
	goto a
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, z, n, j, A, o, p, q, B, c, r, b, C, f, D int32
	var E, F, G, H, I, J, s, K, L, N, O, t, P, u, v, Q int32
	var R, g, S, w, T, U, x, k, V, W, X, Y, l, Z, aa, ab int32
	var ac, y, ad, ae, af, ag, i, d int32
	e = -1
	if 49 < uint32(l2) {
		goto i
	}
	switch l3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(q-46) < 2 {
		d = e
		goto b
	}
	if q == 0 {
		d = e
		goto b
	}
e:
	B = m.G0
	c = B - 144
	m.G0 = c
	r = l1 - l0 + l2
	b = Fn9495(m, l0, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = Fn8905(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
m:
	s = 0
	K = Fn9261(m, b, s, c, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	if l4 == 0 {
		goto c
	}
	P = Fn27955(m, b)
	a = m.M
	u = Fn27943(m, b, 47, P+1)
	a = m.M
	if u == 0 {
		goto o
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(l)
	Z = Fn9261(m, b, l, c, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
p:
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = 1
	i = int32(uint32(ac)>>14)&y - y
d:
	m.G0 = c + 144
	d = i
b:
	return d
i:
	return -1
j:
	j = Fn27963(m, l1, 8620502)
	a = m.M
	if j == 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if A == 47 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if uint32(o-46) < 2 {
		d = e
		goto b
	}
	if o == 0 {
		d = e
		goto b
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(p-46) < 2 {
		goto q
	}
	if p != 0 {
		goto e
	}
	d = e
	goto b
k:
	h = Fn27963(m, l1, 8620502)
	a = m.M
	if h == 0 {
		goto r
	}
	if l1 != h {
		goto s
	}
t:
	if uint32(l1+l2-h) < 5 {
		goto u
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32(n-46) < 2 {
		goto e
	}
	if n == 0 {
		goto e
	}
	d = e
	goto b
r:
	return -1
s:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	if z == 47 {
		d = e
		goto b
	}
	goto t
u:
	return -1
q:
	return -1
g:
	Fn9438(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = 0
	goto d
h:
	Fn9438(m, f)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto g
	}
a:
	return 0
l:
	E = Fn27955(m, f)
	a = m.M
	F = Fn11250(m, 25545332, f, E)
	a = m.M
	if F != 0 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if G == 1 {
		goto v
	}
w:
	Fn9438(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
v:
	H = Fn27955(m, f)
	a = m.M
	I = Fn11250(m, 25545656, f, H)
	a = m.M
	if I != 0 {
		goto h
	}
	goto w
n:
	Fn9438(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if O&64 != 0 {
		i = -1
		goto d
	}
	if l4 == 1 {
		goto x
	}
	t = 0
y:
	i = t
	goto d
x:
	t = -1
	goto y
c:
	Fn9438(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = -1
	goto d
z:
	Fn9438(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
o:
	v = 0
	Q = Fn9261(m, b, v, c, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto p
	}
	g = Fn8905(m, b, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	w = Fn27963(m, g, b)
	a = m.M
	if w != 0 {
		goto A
	}
B:
	U = Fn27955(m, g)
	a = m.M
	x = Fn27943(m, g, 47, U+1)
	a = m.M
	if x == 0 {
		goto z
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(k)
	V = Fn9261(m, g, k, c, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Y&64 == 0 {
		goto c
	}
	goto g
A:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(r+w))) = uint8(T)
	goto B
}
func Fn5028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9009709, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5541(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3823
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9037432, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9092390, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9082570, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9085591, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5347(m, l0, b, 9064096, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5499(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3837
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5347(m, l0, b, 9064076, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5499(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3837
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5377(m, l0, b, 9061265, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5489(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3839
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9058511, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5454(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9106626, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9072462, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5454(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9106650, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9099567, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5454(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5397(m, l0, l1, b, 9106688, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5379(m, l0, b, 9020198, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5379(m, l0, b, 9066257, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, H, I, b, J, K, L, N, O, P, s, Q, R, d, h int32
	var S, t, T, u, U, V, W, l, v, X, Y, Z, aa, w, ab, ac int32
	var ad, i, ae, x, y, n, e, o, g, z, p, A, B, j, k, C int32
	var D, af, ag, ah, q, ai, aj, f, ak, al, E, am, r, an, F, ao int32
	_, _ = K, ac
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto f
	}
g:
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	K = Fn9980(m, J, 8413189, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	s = 0
	Q = Fn5417(m, l0, b, 9029322, 14, s, c, c+4, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if S&2 != 0 {
		goto k
	}
	X = Fn5446(m, b, h, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	N = Fn5545(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 <= N {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if w == 0 {
		goto m
	}
	if w&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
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
	base.MemoryCopy(m, l+v, h, d)
	goto t
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = Fn5463(m, l0, l1, b, 0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aj)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if F&65280 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	goto b
n:
	x = 9121617
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y == 0 {
		goto v
	}
	n = i + 1
	e = x
	o = 6
	g = y
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != z {
		j = e
		k = g
		goto c
	}
	if z == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	A = e + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 0 {
		n = n + p
		e = A
		o = o - p
		g = B
		goto w
	}
	j = A
	k = 0
c:
	C = j
	D = k
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Fn9438(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D-af == 0 {
		goto e
	}
	goto o
v:
	C = x
	D = 0
	goto x
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if E&65280 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	goto b
}
func Fn5115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9102762, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9102760, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9102751, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9101224, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5323(m, l0, b, 9114367, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5323(m, l0, b, 9106707, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5463(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5323(m, l0, b, 9114381, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5323(m, l0, b, 9106933, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5323(m, l0, b, 9106947, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5330(m, l0, b, 9058504, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5496(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3847
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5330(m, l0, b, 9072455, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5496(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3847
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5344(m, l0, b, 9064089, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5507(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5344(m, l0, b, 9064088, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5507(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5344(m, l0, b, 9064082, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5507(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5344(m, l0, b, 9064081, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5507(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5334(m, l0, b, 9117465, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5466(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5334(m, l0, b, 9117454, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5466(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5334(m, l0, b, 9117492, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5466(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5335(m, l0, b, 9117490, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5335(m, l0, b, 9117489, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5335(m, l0, b, 9117476, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9099186, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5486(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9109568, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5453(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3834
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5306(m, l0, l1, b, 9111642, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5465(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn9980(m, I, 8413189, 0)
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
	P = Fn5377(m, l0, b, 9061253, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5446(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5489(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5549(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3839
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9121617
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var v, a, f, i, w, j, x, y, g, c, k, l, n, h, d, o int32
	var p, q, r, z, s, t, A, B, C, D, E, F, u, e int32
	v = m.G0
	a = v - 144
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch f - 3 {
	case 0, 2:
		goto e
	default:
	}
	i = 0
	Fn8924(m, i, 2, 8504016, i)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = a + 144
	return e
e:
	*(*int32)(unsafe.Add(b, uint32(a+108))) = a + 112
	*(*int32)(unsafe.Add(b, uint32(a+104))) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a+100))) = a + 120
	*(*int32)(unsafe.Add(b, uint32(a+96))) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = a + 124
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = a + 136
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 128
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = a + 140
	j = -1
	x = Fn9560(m, f, 8709023, a+80)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		e = j
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+136))
	c = *(*int32)(unsafe.Add(b, uint32(a)+124))
	if 1 < uint32(c) {
		goto f
	}
	if c != 1 {
		goto c
	}
	k = 43
	l = 45
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(k != n)&base.B2i32(n != l) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+132))
	d = *(*int32)(unsafe.Add(b, uint32(a)+120))
	if 1 < uint32(d) {
		goto h
	}
	if d != 1 {
		goto c
	}
	o = 45
	p = 43
i:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if p == q {
		goto d
	}
	if q == o {
		goto d
	}
c:
	r = 0
	Fn8924(m, r, 2, 9270856, r)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		e = j
		goto b
	}
a:
	return 0
d:
	s = *(*int32)(unsafe.Add(b, uint32(a)+128))
	t = *(*int32)(unsafe.Add(b, uint32(a)+140))
	if f == 3 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(a+48))) = h
	*(*int32)(unsafe.Add(b, uint32(a+52))) = d
	*(*int32)(unsafe.Add(b, uint32(a+56))) = 9026684
	*(*int32)(unsafe.Add(b, uint32(a+60))) = 5
	C = *(*int32)(unsafe.Add(b, uint32(a)+116))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = C
	D = *(*int32)(unsafe.Add(b, uint32(a)+112))
	*(*int32)(unsafe.Add(b, uint32(a+68))) = D
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = t
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = s
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	E = Fn5471(m, l1, l5, l3, l2, 8710242, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = E
k:
	*(*int32)(unsafe.Add(b, uint32(l4))) = u
	e = 0
	goto b
f:
	k = 91
	l = 40
	goto g
h:
	o = 40
	p = 91
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(a+20))) = d
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(a))) = t
	A = Fn5471(m, l1, l5, l3, l2, 8509586, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = A
	goto k
}
func Fn6521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, d, D, E int32
	var F, c, G, h, i, j, H, I, J, g, k, K, L, N, e, O int32
	var P, Q, R, S, l, T int32
	var n, f, o, p, q int64
	_, _ = E, R
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	t = Fn9560(m, s, 8509542, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x != 16 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A != 16 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d) <= 31 {
		goto g
	}
	if 4294967271 <= uint32(d) {
		goto h
	}
	c = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	i = b + 56
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = -1
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(f) < 32 {
		e = g
		goto c
	}
	o = f - 32
	if 4294967263 < uint64(o) {
		e = g
		goto c
	}
	if 4294967263 < uint64(n) {
		e = g
		goto c
	}
	k = 32
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, j, base.I32_wrap_i64(o), j+base.I32_wrap_i64(f)-k, k, H, base.I32_wrap_i64(n), I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
c:
	if i != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(d)) < uint64(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h))) = uint8(T)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn6476(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn9536(m, y, 3, 8749280, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn9536(m, B, 4, 8746746, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	E = Fn9980(m, D, 8424405, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	if e != 0 {
		goto m
	}
	p = f - 32
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	goto j
m:
	p = 0
	goto n
k:
	Fn9438(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = Fn9980(m, Q, 8424405, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, d, D, E int32
	var F, c, G, h, i, j, H, I, J, g, k, K, L, N, e, O int32
	var P, Q, R, S, l, T int32
	var n, f, o, p, q int64
	_, _ = E, R
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	t = Fn9560(m, s, 8509542, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x != 32 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A != 32 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d) <= 31 {
		goto g
	}
	if 4294967271 <= uint32(d) {
		goto h
	}
	c = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	i = b + 56
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = -1
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(f) < 32 {
		e = g
		goto c
	}
	o = f - 32
	if 4294967263 < uint64(o) {
		e = g
		goto c
	}
	if 4294967263 < uint64(n) {
		e = g
		goto c
	}
	k = 32
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, j, base.I32_wrap_i64(o), j+base.I32_wrap_i64(f)-k, k, H, base.I32_wrap_i64(n), I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
c:
	if i != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(d)) < uint64(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h))) = uint8(T)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn6476(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn9536(m, y, 3, 8749479, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn9536(m, B, 4, 8747140, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	E = Fn9980(m, D, 8424405, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	if e != 0 {
		goto m
	}
	p = f - 32
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	goto j
m:
	p = 0
	goto n
k:
	Fn9438(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = Fn9980(m, Q, 8424405, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bM, c, bN, bO, bP, bQ, bR, bS, bT, bU, w, aw, g, bV, bW, b int32
	var ax, x, bX, d, Y, f, y, bY, bZ, b0, b1, ay, Z, z, b2, b3 int32
	var b4, b5, az, aa, A, b6, b7, b8, b9, aA, ab, aB, e, aC, ca, cb int32
	var aD, cc, cd, ce, ac, aE, cf, aF, ad, B, cg, aG, ae, C, aH, aI int32
	var ch, af, aJ, aK, aL, D, ci, aM, aN, ag, aO, cj, aP, ah, E, ck int32
	var aQ, ai, F, aR, aS, cl, aj, aT, aU, aV, G, cm, aW, aX, ak, aY int32
	var cn, aZ, al, H, co, a0, am, I, a1, a2, cp, an, a3, a4, a5, J int32
	var cq, a6, a7, ao, a8, cr, a9, ap, K, cs, ba, aq, L, bb, bc, ct int32
	var ar, bd, be, bf, N, cu, bg, bh, as, bi, cv, bj, at, O, cw, bk int32
	var au, P, bl, bm, cx, av, bn, bo, bp, Q, cy, bq, br, i, cz, h int32
	var cA, bs, bt, bu, bv, bw, cB, R, bx, cC, cD, by, cE, cF, bz, bA int32
	var cG, cH, cI, q, j, cJ, S, cK, cL, cM, bB, cN, r, k, cO, T int32
	var cP, cQ, cR, bC, bD, bE, cS, s, l, cT, U, cU, cV, cW, bF, bG int32
	var cX, t, n, cY, V, cZ, c0, c1, bH, bI, c2, u, o, c3, W, c4 int32
	var c5, c6, bJ, c7, c8, c9, da, db, dc, dd, bK, de, v, p, df, X int32
	var dg, dh, di, bL int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	_, _ = ca, c8
	bM = m.G0
	c = bM - 1168
	m.G0 = c
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	bO = Fn9560(m, bN, 8580241, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bO == -1 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 1216 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = m.G0
	g = aw + -64
	m.G0 = g
	Fn27474(m, g, 64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = m.G0
	b = bW - 1440
	m.G0 = b
	ax = -1
	x = b - -64
	bX = m.G0
	d = bX - 1664
	m.G0 = d
	Fn27383(m, d+128, w)
	a = m.M
	Y = 0
f:
	f = -1
	y = d + 128 + Y
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 3328 < uint32(bY) {
		e = f
		goto a
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if 3328 < uint32(bZ) {
		e = f
		goto a
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(y+4))))
	if 3328 < uint32(b0) {
		e = f
		goto a
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	if 3328 < uint32(b1) {
		e = f
		goto a
	}
	ay = Y + 8
	if ay != 512 {
		Y = ay
		goto f
	}
	Z = 0
g:
	z = d + 128 + Z
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(z+512))))
	if 3328 < uint32(b2) {
		e = f
		goto a
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(z+514))))
	if 3328 < uint32(b3) {
		e = f
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(z+516))))
	if 3328 < uint32(b4) {
		e = f
		goto a
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+518))))
	if 3328 < uint32(b5) {
		e = f
		goto a
	}
	az = Z + 8
	if az != 512 {
		Z = az
		goto g
	}
	aa = 0
h:
	A = d + 128 + aa
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+1024))))
	if 3328 < uint32(b6) {
		e = f
		goto a
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(A+1026))))
	if 3328 < uint32(b7) {
		e = f
		goto a
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(A+1028))))
	if 3328 < uint32(b8) {
		e = f
		goto a
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(A+1030))))
	if 3328 < uint32(b9) {
		e = f
		goto a
	}
	aA = aa + 8
	if aA != 512 {
		aa = aA
		goto h
	}
	dj = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dm
	Fn27375(m, d+96, w)
	a = m.M
	ab = d - -64
	Fn27376(m, d, ab, 64)
	a = m.M
	Fn27384(m, b+96, ab, w, d+32)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = dq
	aB = 64
	Fn27483(m, ab, aB)
	a = m.M
	Fn27483(m, d, aB)
	a = m.M
	e = 0
a:
	m.G0 = d + 1664
	if e == 0 {
		goto i
	}
	bG = ax
j:
	m.G0 = b + 1440
	cX = m.G0
	t = cX - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	n = 0
k:
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(cY+n))) = uint8(V)
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cZ+n+1))) = uint8(V)
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(c0+n+2))) = uint8(V)
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(c1+n+3))) = uint8(V)
	bH = n + 4
	if 64 != bH {
		n = bH
		goto k
	}
	m.G0 = g - -64
	if bG != 0 {
		goto l
	}
	da = Fn11253(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	Fn9593(m, l1, c+48, 1120)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	Fn9593(m, l1, c+16, 32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	bK = 16
	de = m.G0
	v = de - bK
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c + bK
	p = 0
m:
	df = *(*int32)(unsafe.Add(a, uint32(v)+12))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(df+p))) = uint8(X)
	dg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(dg+p+1))) = uint8(X)
	dh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(dh+p+2))) = uint8(X)
	di = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(di+p+3))) = uint8(X)
	bL = p + 4
	if 32 != bL {
		p = bL
		goto m
	}
c:
	m.G0 = c + 1168
	return
b:
	return
d:
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn6476(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto c
e:
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn9536(m, bT, 1, 8747766, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto c
i:
	aC = aw + -32
	ca = Fn27443(m, b+32, aC)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	aD = w + 1184
	cc = Fn27442(m, b, aC, aD)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if cc != 0 {
		goto n
	}
	base.MemoryCopy(m, c+48, b+96, int32(1088))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c+1160))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c+1152))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c+1144))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c+1136))) = du
	Fn2143(m, b+1184)
	a = m.M
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1420))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b+1416))) = 32
	*(*int64)(unsafe.Add(a, uint32(b+1408))) = 584115552256
	ac = b + 1184
	aE = b + 1420
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cf != 0 {
		goto o
	}
p:
	ad = base.I32_wrap_i64(int64(32))
	if ad != 0 {
		goto q
	}
r:
	ag = b + 1184
	aO = b + 1420
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cj != 0 {
		goto s
	}
t:
	ah = base.I32_wrap_i64(int64(32))
	if ah != 0 {
		goto u
	}
v:
	ak = b + 1184
	aY = b + 1420
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cn != 0 {
		goto w
	}
x:
	al = base.I32_wrap_i64(int64(32))
	if al != 0 {
		goto y
	}
z:
	ao = b + 1184
	a8 = b + 1420
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cr != 0 {
		goto A
	}
B:
	ap = base.I32_wrap_i64(int64(32))
	if ap != 0 {
		goto C
	}
D:
	as = b + 1184
	bi = b + 1420
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cv != 0 {
		goto E
	}
F:
	at = base.I32_wrap_i64(int64(6))
	if at != 0 {
		goto G
	}
H:
	i = b + 1184
	cz = m.G0
	h = cz - 16
	m.G0 = h
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b+1420))))
	if cA != 0 {
		goto I
	}
	bs = b + 1408
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = b + 1412
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bt == bv {
		goto J
	}
	R = bt
	bx = bv
K:
	if bx-1 == R {
		goto L
	}
	cD = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(cD)
	by = 1
	Fn27369(m, i, h+15, R, by)
	a = m.M
	cE = 128
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b+1412)))
	bz = cF - by
M:
	Fn27369(m, i, h+15, bz, 1)
	a = m.M
	Fn27368(m, i)
	a = m.M
N:
	bA = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b+1416)))
	Fn27370(m, i, c+16, bA, cG)
	a = m.M
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(b+1420))) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = bA
	m.G0 = h + 16
	cI = m.G0
	q = cI - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 1184
	j = 0
O:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ+j))) = uint8(S)
	cK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cK+j+1))) = uint8(S)
	cL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cL+j+2))) = uint8(S)
	cM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cM+j+3))) = uint8(S)
	bB = j + 4
	if 256 != bB {
		j = bB
		goto O
	}
	cN = m.G0
	r = cN - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b - -64
	k = 0
P:
	cO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+k))) = uint8(T)
	cP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cP+k+1))) = uint8(T)
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cQ+k+2))) = uint8(T)
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cR+k+3))) = uint8(T)
	bC = k + 4
	if 32 != bC {
		k = bC
		goto P
	}
	bD = 0
	bE = b
Q:
	cS = m.G0
	s = cS - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bE
	l = 0
R:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(cT+l))) = uint8(U)
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cU+l+1))) = uint8(U)
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cV+l+2))) = uint8(U)
	cW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cW+l+3))) = uint8(U)
	bF = l + 4
	if 32 != bF {
		l = bF
		goto R
	}
	bG = bD
	goto j
n:
	bD = ax
	bE = b - -64
	goto Q
o:
	Fn27368(m, ac)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = aF
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	goto p
q:
	B = b + 1408
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = b + 1412
	ae = cg
	C = 0
S:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == ae {
		goto T
	}
	af = ae
	aJ = aH
U:
	aK = aJ - af
	aL = ad - C
	if uint32(aK) < uint32(aL) {
		goto V
	}
	D = aL
W:
	Fn27369(m, ac, b - -64 + C, af, D)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = ci + D
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	aN = D + C
	if uint32(aN) < uint32(ad) {
		ae = aM
		C = aN
		goto S
	}
	goto r
T:
	Fn27368(m, ac)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	af = aI
	aJ = ch
	goto U
V:
	D = aK
	goto W
s:
	Fn27368(m, ag)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = aP
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aP)
	goto t
u:
	E = b + 1408
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = b + 1412
	ai = ck
	F = 0
X:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == ai {
		goto Y
	}
	aj = ai
	aT = aR
Z:
	aU = aT - aj
	aV = ah - F
	if uint32(aU) < uint32(aV) {
		goto aa
	}
	G = aV
ab:
	Fn27369(m, ag, b+F, aj, G)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	aW = cm + G
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	aX = G + F
	if uint32(aX) < uint32(ah) {
		ai = aW
		F = aX
		goto X
	}
	goto v
Y:
	Fn27368(m, ag)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aj = aS
	aT = cl
	goto Z
aa:
	G = aU
	goto ab
w:
	Fn27368(m, ak)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = aZ
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	goto x
y:
	H = b + 1408
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = b + 1412
	am = co
	I = 0
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == am {
		goto ad
	}
	an = am
	a3 = a1
ae:
	a4 = a3 - an
	a5 = al - I
	if uint32(a4) < uint32(a5) {
		goto af
	}
	J = a5
ag:
	Fn27369(m, ak, b+32+I, an, J)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = cq + J
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	a7 = J + I
	if uint32(a7) < uint32(al) {
		am = a6
		I = a7
		goto ac
	}
	goto z
ad:
	Fn27368(m, ak)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	an = a2
	a3 = cp
	goto ae
af:
	J = a4
	goto ag
A:
	Fn27368(m, ao)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = a9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	goto B
C:
	K = b + 1408
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = b + 1412
	aq = cs
	L = 0
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb == aq {
		goto ai
	}
	ar = aq
	bd = bb
aj:
	be = bd - ar
	bf = ap - L
	if uint32(be) < uint32(bf) {
		goto ak
	}
	N = bf
al:
	Fn27369(m, ao, aD+L, ar, N)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	bg = cu + N
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	bh = N + L
	if uint32(bh) < uint32(ap) {
		aq = bg
		L = bh
		goto ah
	}
	goto D
ai:
	Fn27368(m, ao)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	ar = bc
	bd = ct
	goto aj
ak:
	N = be
	goto al
E:
	Fn27368(m, as)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b+1408))) = bj
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	goto F
G:
	O = b + 1408
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	bk = b + 1412
	au = cw
	P = 0
am:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == au {
		goto an
	}
	av = au
	bn = bl
ao:
	bo = bn - av
	bp = at - P
	if uint32(bo) < uint32(bp) {
		goto ap
	}
	Q = bp
aq:
	Fn27369(m, as, 24422832+P, av, Q)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	bq = cy + Q
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	br = Q + P
	if uint32(br) < uint32(at) {
		au = bq
		P = br
		goto am
	}
	goto H
an:
	Fn27368(m, as)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	cx = *(*int32)(unsafe.Add(a, uint32(bk)))
	av = bm
	bn = cx
	goto ao
ap:
	Q = bo
	goto aq
I:
	Fn27368(m, i)
	a = m.M
	goto N
J:
	Fn27368(m, i)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = bw
	cB = *(*int32)(unsafe.Add(a, uint32(bu)))
	R = bw
	bx = cB
	goto K
L:
	cC = 134
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(cC)
	bz = R
	goto M
l:
	bI = 16
	c2 = m.G0
	u = c2 - bI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c + bI
	o = 0
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c3+o))) = uint8(W)
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c4+o+1))) = uint8(W)
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c5+o+2))) = uint8(W)
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c6+o+3))) = uint8(W)
	bJ = o + 4
	if 32 != bJ {
		o = bJ
		goto ar
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[19]))
	c8 = Fn9980(m, c7, 8590594, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, n, aC, aD, aE, o, aF, i, aG, J, aH, z, A, K, L int32
	var N, q, O, r, P, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, s, j int32
	var c, aR, d, B, C, t, D, Q, R, aS, E, S, aT, T, aU, u int32
	var aV, U, aW, V, W, aX, aY, p, e, aZ, a0, h, a1, a2, a3, F int32
	var a4, X, v, G, a5, Y, a6, a7, Z, w, aa, a8, k, l, ab, a9 int32
	var H, ac, ad, ba, ae, bb, af, ag, ah, x, ai, y, aj, ak, al, am int32
	var an, ao, f, g, ap, aq, ar, as, at, au, av, aw, ax, bc, bd, be int32
	var ay, I, bf, bg, az, bh, aA, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	_ = aP
	aB = m.G0
	b = aB - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	aD = Fn9560(m, aC, 9289697, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if o == i {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aG&1 != 0 {
		goto j
	}
	N = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(q == i)
	if q == i {
		r = O
		goto e
	}
	if q != 0 {
		N = q
		goto k
	}
	r = O
e:
	P = r
l:
	if P != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[21]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	Fn9532(m, 1, 8683186, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	aN = *(*int32)(unsafe.Add(a, uint32(n-4148)))
	switch aN {
	case 0, 2:
		goto g
	case 1:
		goto m
	default:
		goto b
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(n-4136)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if J == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+288))
	z = aH
	A = J - 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = base.B2i32(K == i)
	if K == i {
		r = L
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto o
	}
	r = L
	goto e
n:
	P = 0
	goto l
g:
	s = *(*int32)(unsafe.Add(a, uint32(n-4152)))
	if s == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if j == 0 {
		goto b
	}
	c = Fn9485(m, j&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if j != 0 {
		goto p
	}
q:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if C == B {
		goto r
	}
	t = d + C
	D = B
s:
	Q = D + (t - 1)
	if uint32(Q) < uint32(d) {
		goto t
	}
	R = D - 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aS == 47 {
		D = R
		goto s
	}
	E = R
u:
	S = E + (t - 1)
	if uint32(S) < uint32(d) {
		goto v
	}
	T = E - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU != 47 {
		E = T
		goto u
	}
	u = T
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	if aV != 47 {
		goto x
	}
	U = u - 1
	if uint32(d) <= uint32(t+U) {
		u = U
		goto w
	}
	aW = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn9485(m, (aZ-int32(uint32(a0^-1)>>30)&1)<<4+4216)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.MemoryFill(m, h, int32(0), int32(116))
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a3
	F = h + 4168
	Fn11593(m, F, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = X
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v == X {
		goto f
	}
	G = h + 4200
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a5&2 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if Y == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+Y)))
	Z = a7
y:
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = w + v<<4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a8 != 1 {
		goto z
	}
	ah = v & 3
	if ah != 0 {
		goto A
	}
	an = G
	ao = w
B:
	if uint32((v-1)&268435455) < 3 {
		goto f
	}
	f = an
	g = ao
C:
	bl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	ap = 24
	bn = *(*int64)(unsafe.Add(a, uint32(g+ap)))
	*(*int64)(unsafe.Add(a, uint32(f+ap))) = bn
	aq = 16
	bo = *(*int64)(unsafe.Add(a, uint32(g+aq)))
	*(*int64)(unsafe.Add(a, uint32(f+aq))) = bo
	ar = 40
	bp = *(*int64)(unsafe.Add(a, uint32(g+ar)))
	*(*int64)(unsafe.Add(a, uint32(f+ar))) = bp
	as = 32
	bq = *(*int64)(unsafe.Add(a, uint32(g+as)))
	*(*int64)(unsafe.Add(a, uint32(f+as))) = bq
	at = 48
	br = *(*int64)(unsafe.Add(a, uint32(g+at)))
	*(*int64)(unsafe.Add(a, uint32(f+at))) = br
	au = 56
	bs = *(*int64)(unsafe.Add(a, uint32(g+au)))
	*(*int64)(unsafe.Add(a, uint32(f+au))) = bs
	av = -64
	aw = g - av
	if aw != aa {
		f = f - av
		g = aw
		goto C
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ax = *(*int32)(unsafe.Add(a, uint32(e)+188))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	if bc != bd {
		goto D
	}
	Fn6728(m, h, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bh - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto b
	}
	if az&128 != 0 {
		goto F
	}
	Fn9438(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
m:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n-4104))))
	if aO == 0 {
		goto b
	}
	aP = Fn6721(m, n-4168)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
p:
	base.MemoryCopy(m, d, s+16, j)
	goto q
r:
	p = 0
	goto c
t:
	aY = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aY)
	p = 1
	goto c
v:
	aT = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
	p = 1
	goto c
x:
	V = C + u
	W = 1
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(V+d+W))) = uint8(aX)
	p = V + W
	goto c
h:
	Z = e + 32
	goto y
z:
	k = G
	l = w
G:
	ab = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(l+ab)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(l+ac)))
	*(*int32)(unsafe.Add(a, uint32(k+ac))) = ad
	*(*int32)(unsafe.Add(a, uint32(k+ab))) = a9
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if ad&65280 != 0 {
		goto H
	}
I:
	ae = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+ae)))
	*(*int32)(unsafe.Add(a, uint32(k+ae))) = bb
	af = 16
	ag = l + af
	if ag != aa {
		k = k + af
		l = ag
		goto G
	}
	goto f
H:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
	goto I
A:
	x = G
	ai = ah
	y = w
J:
	bj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bk
	aj = 16
	ak = x + aj
	al = y + aj
	am = ai - 1
	if am != 0 {
		x = ak
		ai = am
		y = al
		goto J
	}
	an = ak
	ao = al
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be&64 != 0 {
		goto K
	}
	ay = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	I = 0
	Fn10032(m, ax, F, e, I, 1, b+32, I, I)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto E
K:
	ay = 6
	goto L
F:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn6801(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, ah, ai, e, aj, ak, b, al, am, an, q, ao, v, k, r, ap int32
	var w, aq, ar, x, l, y, as, f, g, z, at, s, A, B, au, C int32
	var av, D, E, F, n, G, o, H, I, J, K, L, N, c, d, O int32
	var P, Q, R, S, T, U, V, W, aw, X, ax, i, ay, az, j, aA int32
	var aB, aC, aD, Y, aE, aF, t, Z, h, aa, aG, ab, aH, ac, aI, aJ int32
	var aK, aL, ad, aM, u, aN, ae, aO, aP, aQ, af, ag, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	p = 0
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < p {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4+4216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(116))
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	q = b + 4168
	Fn11593(m, q, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = v
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k == v {
		goto b
	}
	r = b + 4200
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if ap&2 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if w == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+w)))
	x = ar
k:
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l + k<<4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as != 1 {
		goto l
	}
	F = k & 3
	if F != 0 {
		goto m
	}
	L = r
	N = l
n:
	if uint32((k-1)&268435455) < 3 {
		goto b
	}
	c = L
	d = N
o:
	aV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aW
	O = 24
	aX = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aX
	P = 16
	aY = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aY
	Q = 40
	aZ = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = aZ
	R = 32
	a0 = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = a0
	S = 48
	a1 = *(*int64)(unsafe.Add(a, uint32(d+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = a1
	T = 56
	a2 = *(*int64)(unsafe.Add(a, uint32(d+T)))
	*(*int64)(unsafe.Add(a, uint32(c+T))) = a2
	U = -64
	V = d - U
	if V != y {
		c = c - U
		d = V
		goto o
	}
b:
	W = l0 - 4144
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	X = l0 - 4168
	ax = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch ax {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
c:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	a3 = *(*int64)(unsafe.Add(a, uint32(l0-4140)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a3
	aP = *(*int32)(unsafe.Add(a, uint32(l0-4164)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	Fn11599(m, q, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto h
	}
	m.T0[ag].(func(*base.Module, int32, int32))(m, X, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = m.G0
	m.G0 = aS + 32
	return q
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	x = e + 32
	goto k
l:
	f = r
	g = l
r:
	z = 4
	at = *(*int32)(unsafe.Add(a, uint32(g+z)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = B
	*(*int32)(unsafe.Add(a, uint32(f+z))) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if B&65280 != 0 {
		goto s
	}
t:
	C = 12
	av = *(*int32)(unsafe.Add(a, uint32(g+C)))
	*(*int32)(unsafe.Add(a, uint32(f+C))) = av
	D = 16
	E = g + D
	if E != y {
		f = f + D
		g = E
		goto r
	}
	goto b
s:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	goto t
m:
	n = r
	G = F
	o = l
u:
	aT = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aU
	H = 16
	I = n + H
	J = o + H
	K = G - 1
	if K != 0 {
		n = I
		G = K
		o = J
		goto u
	}
	L = I
	N = J
	goto n
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	Fn6706(m, b, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = l0 - 4120
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < aE {
		goto v
	}
	ae = p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	goto c
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if i != 0 {
		goto x
	}
y:
	j = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if j == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	goto c
x:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ay&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	goto y
B:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
	goto C
z:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	goto A
v:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	t = b - -64
	Z = p
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != 0 {
		goto F
	}
i:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aK)
G:
	if aF&4096 == 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aL != 46 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ad == 0 {
		goto d
	}
	if ad != 46 {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if aM == 0 {
		goto d
	}
e:
	u = Z + 1
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if u < aN {
		Z = u
		goto d
	}
	ae = u
	goto w
D:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto f
	}
	if aa&128 != 0 {
		goto H
	}
	Fn9438(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto E
H:
	Fn27978(m, h)
	a = m.M
	goto f
F:
	aI = Fn9263(m, ac, t)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto G
	}
	goto i
	goto i
}
func Fn7215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ab, b, A, ac, B, ad, l, ae, C, D, E, F, af, ag, ah int32
	var ai, aj, n, G, ak, H, I, h, d, al, am, an, c, o, J, K int32
	var L, N, ao, p, O, ap, aq, q, ar, as, at, au, av, aw, r, P int32
	var g, s, i, ax, t, u, f, Q, v, R, w, S, x, T, U, V int32
	var y, ay, W, z, X, Y, j, az, e, aA, aB, aC, aD, aE, Z, aF int32
	var aa int32
	_, _, _ = at, aB, aD
	k = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	A = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != A {
		goto h
	}
	l = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 7 {
		goto i
	}
	C = l
	D = 9
	E = 1
	F = 6
j:
	Fn9525(m, D, E, 0, F, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	ai = Fn11256(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if G == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = 0
	I = G
	h = k
	d = ak
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if al&4 != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = am
	o = an
	J = h
	K = d + 24
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch L {
	case 0:
		goto c
	default:
		p = d
		O = L
	case 10:
		goto n
	}
o:
	switch O&255 - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	Z = 0
	Fn8924(m, Z, 2, 8919029, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	aa = I - 1
	if aa != 0 {
		H = c
		I = aa
		h = J
		d = K
		goto k
	}
	goto e
h:
	B = 1
	Fn9524(m, B, B)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		C = k
		D = A
		E = k
		F = 0
		goto j
	}
a:
	return
l:
	c = H
	o = h
	J = h + 1
	K = d + 16
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	p = N + 8
	O = ao
	goto o
q:
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	r = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < s {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s <= 47 {
		goto s
	}
t:
	t = g + 16
	u = b + 28
	f = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(Q == 45)
	R = t + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		e = f
		goto b
	}
	S = i - v
	if 10 < S {
		e = f
		goto b
	}
	if base.B2i32(S == 10)&base.B2i32(51 <= w) != 0 {
		e = f
		goto b
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	if Q == 45 {
		goto u
	}
	T = 1
v:
	if i != T {
		goto w
	}
	j = x
x:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if az == 45 {
		goto y
	}
	if j < 0 {
		e = f
		goto b
	}
z:
	e = 1
b:
	if e == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = Fn11302(m, P, aA, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
p:
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = Fn11302(m, ar, as, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		q = 6
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	q = 262
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		r = 6
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	r = 262
	goto f
d:
	aD = Fn11285(m, P, g, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
s:
	if s != 45 {
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((ax-58)&255) < 246 {
		goto d
	}
	goto t
u:
	T = 2
	goto v
w:
	U = v ^ -1 + i
	V = x
	y = R + 1
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	W = (ay - 48) & 255
	if 9 < uint32(W) {
		e = f
		goto b
	}
	z = V*10 + W
	*(*int32)(unsafe.Add(a, uint32(u))) = z
	X = 1
	Y = U - X
	if Y != 0 {
		U = Y
		V = z
		y = y + X
		goto B
	}
	j = z
	goto x
y:
	if j-1 < 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - j
	goto z
}
func Fn7427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, h, o, Q, i, R, p, q, S, r, j, s, T, U, t int32
	var k, u, V, v, w, W, x, l, X, Y, y, z, A, B, c, d int32
	var e, f, Z, aa, ab, ac, ad, ae, C, D, af, b, E, F, g, ag int32
	var G, ah, H, ai, aj, ak, al, I, J, am, K, L, an, ao, ap, N int32
	var aq, ar, as, at, au, O, av int32
	n = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto h
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 0 {
		j = r
		goto e
	}
	t = 0
j:
	k = l0 - -64
	u = 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x != 0 {
		l = x
		goto f
	}
	y = 0
l:
	if o == 2 {
		goto g
	}
	z = l0 + 80
	A = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B == A {
		goto m
	}
	if B == 1 {
		goto g
	}
	c = z
	d = A
	e = 15
	f = 3
b:
	Fn9525(m, d, f, 0, e, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = h + 16
	return
d:
	E = t + 16
	F = 0
	g = Fn9259(m, E, F, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
o:
	Fn9209(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = 0
	Fn8924(m, H, 2, 8602498, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	Fn9208(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	if C != 0 {
		b = C
		goto d
	}
	D = Fn9266(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = D
	b = D
	goto d
m:
	Fn9208(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	ac = Fn11503(m, z, 8435288, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = ac
	goto d
h:
	Fn9524(m, 2, 3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = n
		d = 1
		e = n
		f = n
		goto b
	}
a:
	return
e:
	s = 16
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = Fn27955(m, j+s)
	a = m.M
	if T == U {
		t = j
		goto j
	}
	c = i
	d = 9
	e = s
	f = 1
	goto b
i:
	p = 1
	q = Fn9542(m, i, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q != 0 {
		j = q
		goto e
	}
	c = i
	d = 9
	e = 16
	f = p
	goto b
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = Fn27955(m, l+16)
	a = m.M
	if X == Y {
		y = l
		goto l
	}
	c = k
	d = 9
	e = u
	f = 2
	goto b
k:
	v = 2
	w = Fn9542(m, k, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto f
	}
	c = k
	d = 9
	e = u
	f = v
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if aj == 0 {
		goto q
	}
	K = y + 16
	L = 0
	an = Fn9259(m, K, L, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != g {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, E, K, 8, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto s
	}
	O = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	Fn9209(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 0 {
		goto p
	}
	goto o
q:
	Fn9209(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if I != 0 {
		goto u
	}
	J = 8868683
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	Fn8924(m, 0, 2, 8759840, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
u:
	J = I
	goto v
r:
	Fn9209(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	Fn8924(m, N, 2, 8544785, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	O = 3
	goto t
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, n, y, i, j, z, o, a, p, q, A, e, N, O, P, Q int32
	var R, S, c, r, g, d, s, t, h, B, u, k, C, D, E, T int32
	var v, w, F, G, H, I, U, J int32
	var l, K, x, L float64
	f = 0
	n = l0 + 16
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = n + y
	if y == f {
		a = n
		goto b
	}
	j = n
j:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(5 <= uint32(z-9))&base.B2i32(z != 32) != 0 {
		a = j
		goto b
	}
	o = j + 1
	if uint32(o) < uint32(i) {
		j = o
		goto j
	}
	a = o
b:
	if uint32(i) <= uint32(a) {
		e = i
		goto c
	}
	p = i
k:
	q = p - 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(5 <= uint32(A-9))&base.B2i32(A != 32) != 0 {
		e = p
		goto c
	}
	if uint32(a) < uint32(q) {
		p = q
		goto k
	}
	e = a
c:
	if e-a < 2 {
		c = a
		goto a
	}
	switch l1 - 2 {
	case 0:
		goto l
	default:
		c = a
	case 6:
		goto m
	case 14:
		goto n
	}
a:
	r = base.I32_div_s(int32(2147483647), l1)
	if uint32(e) <= uint32(c) {
		J = f
		goto d
	}
	g = c
	d = f
	l = float64(0)
	s = f
	t = f
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = h - 48
	if uint32(B&255) < 10 {
		u = B
		goto f
	}
	if uint32((h-65)&255) <= 25 {
		goto o
	}
	if 25 < uint32((h-97)&255) {
		goto p
	}
	u = h - 87
f:
	k = u & 255
	if k < l1 {
		goto q
	}
p:
	C = 1
	D = s + C
	E = g + C
	if uint32(E) < uint32(e) {
		g = E
		s = D
		goto e
	}
	G = d
	L = l
	H = D
	I = t
r:
	if 0 < H {
		goto s
	}
g:
	if I == 0 {
		J = G
		goto d
	}
	*(*float64)(unsafe.Add(b, uint32(l2))) = L
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 5
	return
l:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if R != 48 {
		c = a
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if S|32 != 98 {
		c = a
		goto a
	}
	c = a + 2
	goto a
m:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if P != 48 {
		c = a
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if Q|32 != 111 {
		c = a
		goto a
	}
	c = a + 2
	goto a
n:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if N != 48 {
		c = a
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if O|32 != 120 {
		c = a
		goto a
	}
	c = a + 2
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 4
	return
q:
	if t != 0 {
		goto t
	}
	if r <= d {
		goto u
	}
v:
	v = l1*d + k
	x = l
	w = 0
w:
	F = g + 1
	if uint32(F) < uint32(e) {
		g = F
		d = v
		l = x
		t = w
		goto e
	}
	G = v
	L = x
	H = s
	I = w
	goto r
o:
	u = h - 55
	goto f
t:
	K = l
x:
	v = d
	x = base.F64_add(base.F64_mul(K, base.F64_convert_i32_u(l1)), base.F64_convert_i32_u(k))
	w = 1
	goto w
h:
	Fn11863(m, 8, 8667908, 0)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	K = base.F64_convert_i32_u(d)
	goto x
u:
	if d != r {
		goto h
	}
	if uint32(l1*r^2147483647) < uint32(k) {
		goto h
	}
	goto v
i:
	return
s:
	Fn11863(m, 8192, 8916253, 0)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	goto g
	goto g
}
func Fn8500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, d, aP, aQ, aR, aS, F, b, aT, aU, al, aV, n, G, aW, H int32
	var aX, aY, c, aZ, a0, I, J, e, a1, f, K, am, an, ao, L, N int32
	var t, ap, O, aq, P, Q, u, ar, R, as, v, S, w, at, T, au int32
	var U, av, g, h, i, o, a2, V, x, y, W, aw, X, ax, ay, Y int32
	var z, A, Z, az, aA, aB, aa, B, ab, aC, ac, aD, aE, ad, j, l int32
	var a3, r, a4, aF, a5, a6, C, aG, a7, a8, aH, ae, af, a9, aI, ba int32
	var D, E, bb, bc, aJ, ag, k, ah, s, bd, ai, be, aK, aL, aj, p int32
	var bf, bg, bh, aM, bi, bj int32
	var q, aN, ak int64
	_ = bf
	aO = m.G0
	d = aO - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	aQ = Fn9560(m, aP, 8701594, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(aS-32)))
	if F != 0 {
		goto n
	}
o:
	Fn11873(m, 8490889, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
a:
	return
p:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+14)))
	if aU == 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G+n-1))))
	if aW == 47 {
		goto s
	}
	H = Fn9488(m, n, 1, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if n != 0 {
		goto t
	}
u:
	aY = 47
	*(*uint16)(unsafe.Add(a, uint32(H+n))) = uint16(aY)
	c = H
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a0&2 != 0 {
		goto w
	}
	if c == 0 {
		goto x
	}
	e = Fn27955(m, c)
	a = m.M
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+e-1))))
	if a1 != 47 {
		goto y
	}
	r = 0
z:
	a4 = m.G0
	aF = a4 - 16
	m.G0 = aF
	if b != 0 {
		goto A
	}
	C = 0
B:
	m.G0 = aF + 16
	if C == 0 {
		goto C
	}
	if r != 0 {
		goto D
	}
	aG = c
E:
	q = Fn27572(m, b, -1, aG, C, aZ)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn27978(m, r)
	a = m.M
	if q < 0 {
		goto F
	}
	aH = 3
	ae = 1107230720
	af = 0
	a9 = Fn27541(m, b, q, af, af)
	a = m.M
	if a9 == af {
		aj = -1
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI&2 != 0 {
		goto G
	}
	if aI&8 != 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = ba + base.I32_wrap_i64(q)<<4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)+68))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	aJ = bb
	ag = bc
J:
	k = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if base.B2i32(aH == ag)&base.B2i32(ae == aJ) == 0 {
		goto K
	}
	ai = 0
	if k == ai {
		aj = ai
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = be & -17
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = ae
	*(*uint8)(unsafe.Add(a, uint32(k+9))) = uint8(ag)
	aj = ai
g:
	p = aj
d:
	if 0 <= p {
		aN = q
		goto M
	}
	bf = Fn27530(m, b, q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	aN = -1
M:
	ak = aN
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(bh-16))) = ak
	if ak == -1 {
		goto O
	}
	if b != 0 {
		goto P
	}
Q:
	aM = 3
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == bi {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
n:
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	if b != 0 {
		goto p
	}
	goto o
q:
	al = 0
	Fn11869(m, al, 8915667, al)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	c = G
	goto v
t:
	base.MemoryCopy(m, H, G, n)
	goto u
w:
	I = b + 8
	if I != 0 {
		goto S
	}
T:
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = 25
	goto T
x:
	J = b + 8
	if J != 0 {
		goto U
	}
V:
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 18
	goto V
y:
	if uint32(e) <= 4294967293 {
		goto W
	}
X:
	K = b + 8
	if K != 0 {
		goto Y
	}
Z:
	goto f
aa:
	if (f^c)&3 != 0 {
		goto ab
	}
	am = 0
	an = base.B2i32(e != am)
	if c&3 == am {
		goto ac
	}
	if e == 0 {
		goto ad
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	if ao == 0 {
		goto ae
	}
	L = 1
	N = f + L
	t = e - L
	ap = 0
	O = c + L
	if O&3 == ap {
		goto h
	}
	if t == 0 {
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aq)
	if aq == 0 {
		j = t
		l = N
		goto b
	}
	P = 2
	Q = f + P
	u = e - P
	ar = 0
	R = c + P
	if R&3 == ar {
		goto i
	}
	if u == 0 {
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(as)
	if as == 0 {
		j = u
		l = Q
		goto b
	}
	v = 3
	S = f + v
	w = e - v
	at = 0
	T = c + v
	if T&v == at {
		goto j
	}
	if w == 0 {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(au)
	if au == 0 {
		j = w
		l = S
		goto b
	}
	U = 4
	av = e - U
	g = av
	h = f + U
	i = c + U
	o = base.B2i32(av != 0)
e:
	if o == 0 {
		ad = h
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a2 == 0 {
		goto af
	}
	if uint32(g) < 4 {
		z = g
		A = h
		Z = i
		goto l
	}
	V = g
	x = h
	y = i
ag:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = -2139062144
	if (16843008-W|W)&aw != aw {
		az = V
		aA = x
		aB = y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	X = 4
	ax = x + X
	ay = y + X
	Y = V - X
	if 3 < uint32(Y) {
		V = Y
		x = ax
		y = ay
		goto ag
	}
	z = Y
	A = ax
	Z = ay
l:
	if z == 0 {
		ad = A
		goto k
	}
	az = z
	aA = A
	aB = Z
ah:
	aa = az
	B = aA
	ab = aB
ai:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aC)
	if aC == 0 {
		goto aj
	}
	ac = 1
	aD = B + ac
	aE = aa - ac
	if aE != 0 {
		aa = aE
		B = aD
		ab = ab + ac
		goto ai
	}
	ad = aD
k:
	j = 0
	l = ad
b:
	if j != 0 {
		goto ak
	}
al:
	a3 = 47
	*(*uint16)(unsafe.Add(a, uint32(f+e))) = uint16(a3)
	r = f
	goto z
W:
	f = Fn27977(m, e+2)
	a = m.M
	if f != 0 {
		goto aa
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = 14
	goto Z
ab:
	z = e
	A = f
	Z = c
	goto l
ac:
	g = e
	h = f
	i = c
	o = an
	goto e
ad:
	g = e
	h = f
	i = c
	o = an
	goto e
ae:
	j = e
	l = f
	goto b
h:
	g = t
	h = N
	i = O
	o = base.B2i32(t != ap)
	goto e
i:
	g = u
	h = Q
	i = R
	o = base.B2i32(u != ar)
	goto e
j:
	g = w
	h = S
	i = T
	o = base.B2i32(w != at)
	goto e
af:
	j = g
	l = h
	goto b
aj:
	j = aa
	l = B
	goto b
ak:
	base.MemoryFill(m, l, int32(0), j)
	goto al
A:
	a5 = Fn27605(m, 0, b+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = a5
	goto B
C:
	Fn27978(m, r)
	a = m.M
	goto f
D:
	aG = r
	goto E
F:
	Fn27633(m, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = q
	goto N
G:
	Fn27552(m, b+8, 25, 0)
	a = m.M
	p = -1
	goto d
H:
	Fn27552(m, b+8, 34, 0)
	a = m.M
	p = -1
	goto d
I:
	aJ = -2118778880
	ag = 3
	goto J
K:
	if k != 0 {
		s = k
		goto m
	}
	ah = Fn27535(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah
	if ah != 0 {
		s = ah
		goto m
	}
	Fn27552(m, b+8, 14, 0)
	a = m.M
	p = -1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = ae
	*(*uint8)(unsafe.Add(a, uint32(s+9))) = uint8(aH)
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bd | 16
	p = 0
	goto d
L:
	Fn27537(m, k)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	p = aL
	goto d
O:
	aM = 2
	goto R
P:
	Fn27550(m, b+8)
	a = m.M
	goto Q
}
func Fn8894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, j, H, I, J, b, K, L, N, d, t, e, k, O int32
	var P, u, l, Q, R, v, S, T, n, w, o, x, f, g, y, z int32
	var p, A, U, V, W, X, B, q, i, Y, C, Z, D, aa, ab, E int32
	var r, ac, F, ad, c int32
	G = m.G0
	h = G - 16
	m.G0 = h
	s = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = Fn8872(m, l1, j, H, I, J, l0+692, b, K, 15)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		c = s
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(t)
	if d == 1 {
		goto f
	}
	e = b + 1
	switch t - 254 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(aa)
	if 3 <= uint32(d) {
		goto i
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(E)
	c = E
a:
	m.G0 = h + 16
	return c
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	Fn8924(m, 0, 2, 9228565, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	F = 0
	Fn8924(m, F, 2, 8906527, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	c = s
	goto a
e:
	r = 2199
	goto d
f:
	r = 2203
	goto d
g:
	z = 0
	p = Fn27941(m, e, z, d-1)
	a = m.M
	if p == z {
		goto j
	}
	A = p - e
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = A
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, e, A, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = V
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = p + 1
	q = X + (b - B)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = q
	i = 0
	if q == i {
		c = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	C = m.T0[Y].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if D == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, C, B, D)
	c = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = 2000
	k = 0
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1)+553)) = O
	P = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+557)) = uint8(P)
	u = l1 + 40
	l = d - 1
	if uint32(l) < 3 {
		g = k
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if R != 35 {
		goto k
	}
	if uint32(l) < 8 {
		g = k
		goto c
	}
	v = l1 + 553
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	n = b + 9
l:
	w = 0
	o = e - n + l
	if o == w {
		g = w
		goto c
	}
	x = 512
	if x <= o {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, u, n, f)
	g = f
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+558)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(y)
	c = k
	goto a
k:
	n = b + 3
	goto l
m:
	f = x
	goto n
j:
	r = 2218
	goto d
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(ab)
	c = 0
	goto a
}
func Fn8990(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, c, j, F, k, G, H, s, t, I, u, v, w, x int32
	var J, K, L, l, N, n, o, y, z, d, O, P, Q, A, R, S int32
	var p, T, B, q, r, C, U, V, W, X, Y, Z, g, aa, D, ab int32
	var ac, E, ad, e int32
	var h int64
	_, _, _, _ = J, O, Q, W
	f = 0
	i = m.G0
	b = i + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	if c == f {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0&1|k&64 == 0 {
		goto i
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	if k&8192 != 0 {
		goto e
	}
	u = k & 4096
	if uint32(l0) < 16 {
		goto j
	}
	v = 0
k:
	if v == 0 {
		goto l
	}
m:
	J = Fn8988(m, c, i+-36)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[31]))
	if L != 0 {
		goto e
	}
	d = f
c:
	O = 25633856
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = P - 1
	Q = 25633856
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	if A <= 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[33]))
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	p = R + S*(A-1)
o:
	if p != 0 {
		goto p
	}
	B = 0
q:
	*(*int32)(unsafe.Add(a, _consts[31])) = B
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto b
	}
	if 15 < uint32(l0) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	if C&1048576 != 0 {
		goto r
	}
	if C&2 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[36]))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, q, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	if d != 0 {
		goto s
	}
f:
	g = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if aa&g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		goto g
	}
	Fn9438(m, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ac&1 == 0 {
		e = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if E == 0 {
		e = g
		goto d
	}
	Fn9438(m, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = g
d:
	m.G0 = b - -64
	return e
h:
	if uint32(l0) < 16 {
		goto t
	}
	j = 8877977
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8924(m, 8703817, 8, 8565479, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto d
t:
	j = 8883336
	goto u
a:
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	s = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + s
	if uint32(l0) < uint32(s) {
		goto v
	}
	t = 8877977
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn8924(m, 8703817, 8, 9241106, i+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	goto d
v:
	t = 8883336
	goto w
e:
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	if l == 0 {
		d = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	if l <= 0 {
		d = f
		goto c
	}
	n = N
	o = l - 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = base.B2i32(y == c)
	if y == c {
		d = z
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto x
	}
	d = z
	goto c
j:
	v = u
	goto k
l:
	if u != 0 {
		goto y
	}
	w = 11
z:
	if uint32(l0) <= 15 {
		goto A
	}
	x = w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	goto m
y:
	w = 10
	goto z
A:
	x = 9
	goto B
n:
	p = 0
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	B = T
	goto q
r:
	Fn8986(m, q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
s:
	Fn8981(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, Q, f, R, S, T, g, B, C, U, V, l, W, n, c, h int32
	var q, X, Y, D, r, s, E, d, b, e, t, F, u, v, G, w int32
	var x, Z, H, I, J, K, y, z, L, N, O, aa, i, j, k, P int32
	var A, o int32
	p = 0
	Q = m.G0
	f = Q + -8192
	m.G0 = f
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if R != 123 {
		goto f
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if S != 125 {
		goto f
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if T == 0 {
		goto h
	}
f:
	g = p
i:
	B = l0 + g
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if C == 123 {
		goto j
	}
	if C != 0 {
		g = g + 2
		goto i
	}
h:
	U = Fn9041(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	o = U
c:
	m.G0 = f - -8192
	return o
j:
	if g != 0 {
		goto k
	}
	l = f
l:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(W)
	n = B + 2
	c = n
	h = p
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch q - 123 {
	case 0:
		goto m
	case 1:
		A = h
		goto e
	case 2:
		goto n
	default:
	}
	if q != 91 {
		goto o
	}
	D = c
p:
	r = D + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if s != 93 {
		goto q
	}
r:
	if s != 0 {
		goto s
	}
	E = c
t:
	c = E + 2
	goto d
b:
	return 0
k:
	if g != 0 {
		goto u
	}
v:
	l = g + f
	goto l
u:
	base.MemoryCopy(m, f, l0, g)
	goto v
e:
	c = c + 2
	h = A
	goto d
n:
	if h == 0 {
		goto w
	}
	A = h - 1
	goto e
m:
	c = c + 2
	h = h + 1
	goto d
o:
	if q != 0 {
		A = h
		goto e
	}
	X = Fn9041(m, f, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	o = X
	goto c
q:
	if s != 0 {
		D = r
		goto p
	}
	goto r
s:
	E = r
	goto t
w:
	if uint32(n) <= uint32(c) {
		goto x
	}
y:
	o = 0
	goto c
x:
	d = n
	b = n
	e = p
z:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch t - 123 {
	case 0:
		goto A
	case 1:
		i = d
		j = b
		k = e
		goto a
	case 2:
		goto B
	default:
	}
	if t == 44 {
		goto C
	}
	if t != 91 {
		i = d
		j = b
		k = e
		goto a
	}
	F = b
D:
	u = F + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v != 93 {
		goto E
	}
F:
	if v != 0 {
		goto G
	}
	G = b
H:
	i = d
	j = G
	k = e
a:
	P = j + 2
	if uint32(P) <= uint32(c) {
		d = i
		b = P
		e = k
		goto z
	}
	goto y
g:
	if uint32(d) < uint32(b) {
		goto I
	}
	K = l
J:
	y = K
	z = c + 2
K:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(L)
	N = 2
	if L != 0 {
		y = y + N
		z = z + N
		goto K
	}
	O = Fn9040(m, f, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	switch O + 3 {
	case 0, 3:
		goto L
	default:
		o = O
		goto c
	}
C:
	if e != 0 {
		i = d
		j = b
		k = e
		goto a
	}
	goto g
B:
	if e == 0 {
		goto g
	}
	i = d
	j = b
	k = e - 1
	goto a
A:
	i = d
	j = b
	k = e + 1
	goto a
E:
	if v != 0 {
		F = u
		goto D
	}
	goto F
G:
	G = u
	goto H
I:
	w = l
	x = d
M:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(Z)
	H = 2
	I = w + H
	J = x + H
	if uint32(J) < uint32(b) {
		w = I
		x = J
		goto M
	}
	K = I
	goto J
L:
	i = b + 2
	j = b
	k = 0
	goto a
}
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, I, q, j, r, J, K, s, k, L, N, O, P, Q, R int32
	var S, T, U, V, l, c, W, f, t, g, X, u, v, Y, w, Z int32
	var aa, x, ab, ac, ad, n, y, ae, af, ag, ah, o, z, ai, aj, h int32
	var ak, d, e, al, A, am, i, an, ao, ap, B, C, aq, D int32
	var ar, E, p, F, G int64
	_, _ = ag, aj
	H = m.G0
	b = H - 8240
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 0 {
		goto e
	}
	q = b + 32
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if q == 0 {
		goto f
	}
	J = Fn27955(m, j)
	a = m.M
	if 4096 < uint32(J+1) {
		goto g
	}
	K = Fn27949(m, q, j)
	a = m.M
	s = K
h:
	k = s
c:
	if k == 0 {
		goto i
	}
j:
	N = Fn9494(m, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	P = Fn27955(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = Fn11805(m, b+24, l0, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	S = Fn4936(m, b+4136, 8, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto k
	}
l:
	V = Fn27955(m, l1)
	a = m.M
	l = V + 14
	c = Fn9485(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = Fn27955(m, l1)
	a = m.M
	if f != 0 {
		goto m
	}
n:
	t = f + c
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if f+1 < l {
		goto o
	}
	v = t
	G = E
p:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = G
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w+Z-1))))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if aa == 47 {
		goto q
	}
	x = 9215187
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	ab = Fn9111(m, b+4144, 4096, 9012534, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 4096 <= ab {
		goto s
	}
	n = b + 4144
	y = Fn11995(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y < 0 {
		goto t
	}
	ag = Fn12021(m, y)
	a = m.M
	ah = m.G0
	o = ah - 16
	m.G0 = o
	z = Fn27732(m, n, o+12, 25709156, 25709160, 1)
	a = m.M
	if z == -1 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	aj = Fn27728(m, z, ai)
	a = m.M
v:
	m.G0 = o + 16
w:
	if n == 0 {
		i = -1
		goto b
	}
	h = Fn12033(m, b+4144, 335581184, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l2 == 0 {
		i = h
		goto b
	}
	if h == -1 {
		i = h
		goto b
	}
	d = Fn27955(m, b+4144)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = e + 16
	if d != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(am)
	i = h
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = i
	C = c
z:
	Fn9438(m, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = B
A:
	m.G0 = b + 8240
	return D
e:
	D = -1
	goto A
f:
	r = Fn27951(m, j)
	a = m.M
	if r != 0 {
		s = r
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	k = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	k = 0
	goto c
i:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(L)
	goto j
a:
	return 0
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = -1
	C = ap
	goto z
k:
	ar = Fn4975(m, 25545718)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ar
	goto l
m:
	base.MemoryCopy(m, c, l1, f)
	goto n
o:
	g = t
	p = E
B:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&31)+uint32(_consts[41]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(X)
	u = g + 1
	F = int64(uint64(p) >> 5)
	if uint32(g+2) < uint32(l+c) {
		g = u
		p = F
		goto B
	}
	v = u
	G = F
	goto p
q:
	x = 9355702
	goto r
s:
	Fn9438(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
t:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uint8(af)
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[38])) = 44
	goto v
x:
	base.MemoryCopy(m, A, b+4144, d)
	goto y
}
func Fn9684(m *base.Module, l0 int32) {
	a := m.M
	var B, C, b, c, n, k, o, D, E, p, F, q, G, r, H, I int32
	var s, J, l, t, K, L, u, N, O, P, i, Q, R, v, S, e int32
	var T, U, w, V, f, W, X, x, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, g, ah, ai, y, aj, j, h, ak, al, z, am, d, A, an int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto h
	}
	if l0 == 0 {
		goto b
	}
	b = l0
i:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(c) {
		goto j
	}
	if c == 64 {
		goto k
	}
	if 128 <= uint32(c) {
		goto l
	}
	if c != 65 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto b
	}
	Fn9438(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	an = m.G0
	m.G0 = an + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(b+d)))
	if A != 0 {
		b = A
		goto i
	}
	goto b
j:
	n = 8
	if uint32(c) < 512 {
		d = n
		goto c
	}
	k = b + 12
	o = int32(uint32(c)>>8) - 1
n:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn9684(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = o - 1
	if p != 0 {
		k = k + 4
		o = p
		goto n
	}
	d = n
	goto c
a:
	return
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if F == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
l:
	s = 12
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch J {
	case 0:
		goto b
	case 1:
		d = s
		goto c
	default:
	}
	l = b + 16
	t = 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9684(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = t + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(u) < uint32(N) {
		l = l + 4
		t = u
		goto o
	}
	d = s
	goto c
p:
	if 64 <= uint32(c) {
		goto q
	}
	if c != 3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ai - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	j = 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		d = j
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ak&64 != 0 {
		d = j
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	z = al - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		d = j
		goto c
	}
	Fn9438(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = j
	goto c
m:
	if c != 66 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11612(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	if uint32(c) < 68 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if W&64 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9684(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9684(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9684(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9684(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = 40
	goto c
}
func Fn10340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, L, d, k, l, N, n, o, p, q, r, O, P, f int32
	var s, Q, t, u, R, S, v, T, U, g, V, W, h, X, w, Y int32
	var x, Z, aa, ab, ac, b, y, ad, ae, z, af, ag, ah, A, ai, aj int32
	var c, B, C, D, ak, i, E, al, e, am, F, an, ao, j, ap, G int32
	var aq, H, ar, as, at, au int32
	var av int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + L
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 8 {
		goto i
	}
	n = d
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r == 0 {
		goto k
	}
	f = q
	s = r
l:
	if s&255 != 6 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	y = Q
n:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+K, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto d
	}
	if z == 0 {
		goto d
	}
	c = z
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&65280 == 0 {
		e = c
		goto e
	}
	if B&255 == 10 {
		goto p
	}
	i = c
q:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
	e = i
e:
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(F))) = av
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ap == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aq - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = m.G0
	m.G0 = au + 32
	return at + 56
h:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = Fn11641(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g != 0 {
		b = g
		y = g
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if X == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto r
	}
	Fn10097(m, t, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 25636024
s:
	Fn10314(m, d, v, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto d
	}
	c = 25636024
	goto o
i:
	if k != 10 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto g
	}
	n = l + 8
	goto j
k:
	Fn10097(m, p, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
		f = 25636024
		s = P
		goto l
	}
a:
	return 0
r:
	v = u
	goto s
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = C + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ak == 0 {
		e = D
		goto e
	}
	i = D
	goto q
}
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, k, E, F, f, r, s, G, H, g, I, b, t, u int32
	var J, v, i, K, L, w, N, d, l, O, P, n, Q, R, S, e int32
	var T, U, j, V, W, X, Y, Z, x, aa, ab, y, ac, ad, ae, z int32
	var af, o, ag, A, ah, h, ai, p, q, aj, B, ak, al, am int32
	var an int64
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E == 12 {
		goto h
	}
	f = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto j
	}
	g = s
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + I
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 8 {
		goto l
	}
	v = f
m:
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K == 6 {
		goto n
	}
	w = Fn11646(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = w
	l = w
o:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	n = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 2, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto p
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Z != 15 {
		x = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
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
	Fn9438(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if af == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if A != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ai != 12 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if B&65280 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
f:
	Fn11795(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return am + 28
h:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	f = F
	goto i
j:
	Fn10097(m, r, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		g = 25636024
		goto k
	}
a:
	return 0
g:
	Fn10314(m, f, g, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto b
l:
	if t != 10 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if J != 8 {
		goto g
	}
	v = u + 8
	goto m
n:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	l = L
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	e = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 2, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == e {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y == 0 {
		x = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = an
	Fn9481(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, w, x, d, y, l, z, n, A, B, C, D, f, E, F int32
	var o, h, G, H, c, I, J, g, K, L, N, i, O, p, P, q int32
	var Q, R, S, r, T, U, e, V, W, s, X, t, j, Y, u, Z int32
	var v, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k == 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 12 {
		goto e
	}
	c = h
f:
	if k != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I == 10 {
		goto c
	}
	Fn11863(m, 8, 8870582, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	Fn10755(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn10483(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	return ad
d:
	Fn11863(m, 8, 8870582, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	if b == 0 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto i
	}
	f = Fn9460(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
		ag = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		goto a
	}
b:
	return 0
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
i:
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	c = H
	goto f
c:
	if b != 0 {
		goto j
	}
	t = o
k:
	j = t + l0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
g:
	g = Fn9460(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	goto a
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 10 {
		goto l
	}
	e = Fn9460(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ai = *(*int64)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	s = e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = X
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	s = U
	goto m
}
func Fn10957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, ab, b, ac, q, ad, ae, F, af, ag, j, k, ah, ai, r int32
	var aj, G, s, t, u, H, I, J, v, K, w, x, L, ak, N, y int32
	var O, l, n, al, P, am, an, Q, z, R, A, g, B, ao, ap, aq int32
	var ar, as, at, au, av, h, S, o, T, p, C, D, aw, i, f, ax int32
	var ay, E, az, d, aA, e, aB, U, aC, aD, aE, V, aF, W, aG, X int32
	var Y, aH, Z, aI int32
	var aJ int64
	aa = 25636192
	c = l1
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = c + 16
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	F = ae - 1
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(af*24) <= uint32(F) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[45]))
	j = ag + F
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == b {
		h = j
		goto f
	}
	if k == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah != ai {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != aj {
		goto a
	}
	G = 16
	s = 0
	if r == s {
		w = s
		goto g
	}
	t = k + G
	u = b + G
	H = r
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I == J {
		goto l
	}
	w = I - J
g:
	if w == 0 {
		h = j
		goto f
	}
a:
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[46]))
	N = *(*int32)(unsafe.Add(a, uint32(x+(L|ak)<<2)))
	if N == -1 {
		goto m
	}
	y = N + x
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O == b {
		A = y
		goto h
	}
	l = y
	n = O
n:
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if al != L {
		goto c
	}
	if n == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != am {
		goto c
	}
	an = Fn27942(m, n+16, b+16, P)
	a = m.M
	if an == 0 {
		A = l
		goto h
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q == -1 {
		goto o
	}
	z = Q + x
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R != b {
		l = z
		n = R
		goto n
	}
	A = z
h:
	g = A
i:
	if g == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(at+au))) = g - av + 1
	h = g
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S != 12 {
		p = h
		C = S
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if T != 0 {
		p = o
		C = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	i = o
q:
	f = Fn9460(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149698
	aJ = *(*int64)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	E = f
r:
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aA != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = E
b:
	Z = c + 28
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+52))))
	if aI == 168 {
		c = Z
		goto j
	}
	return Z
d:
	if C&255 != 10 {
		i = p
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
	E = D
	goto r
l:
	v = 1
	K = H - v
	if K != 0 {
		t = t + v
		u = u + v
		H = K
		goto k
	}
	w = s
	goto g
m:
	g = 0
	goto i
o:
	g = 0
	goto i
p:
	B = Fn11284(m, aa, b, 25636024)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		aq = *(*int32)(unsafe.Add(a, uint32(q)))
		ar = *(*int32)(unsafe.Add(a, _consts[45]))
		*(*int32)(unsafe.Add(a, uint32(ap+aq))) = B - ar + 1
		as = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
		p = B
		C = as
		goto d
	}
e:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	U = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V == 26 {
		goto u
	}
	X = e
	Y = V
v:
	if Y&-1008 != 0 {
		goto b
	}
	Fn11207(m, X)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto b
t:
	Fn11795(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	if aD == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aE
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aF&2 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = W
	Y = aG
	goto v
}
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, F, G, r, H, I, J, j, K, L, s, t, N, O, P, k int32
	var Q, R, u, S, T, U, l, V, W, f, X, Y, v, b, c, Z int32
	var w, aa, ab, ac, n, x, ad, ae, o, af, ag, p, y, ah, ai, e int32
	var z, A, aj, g, ak, B, al, am, an, q, ao, ap, C, h, D, i int32
	var E, aq int32
	var ar, as, at int64
	d = 25637248
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+129)))
	if G != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s != 0 {
		goto i
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if R != 0 {
		goto k
	}
l:
	f = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if X != 2 {
		i = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if Y != 0 {
		i = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if v == 0 {
		i = f
		goto b
	}
	b = f
	c = v
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if Z&1 != 0 {
		goto n
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == n {
		o = n
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ad == 1 {
		o = n
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ae
c:
	af = Fn10115(m, c, o, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = af
o:
	if p == 0 {
		h = b
		goto d
	}
	if b == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = ai
	z = y
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if A != 12 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = aj
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ak == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	if B == al {
		goto s
	}
	q = B
t:
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(q))) = at
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ap + 16
f:
	C = z - 1
	if C != 0 {
		e = e + (ah<<1&8 ^ 24)
		z = C
		goto p
	}
e:
	h = p
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D != 0 {
		b = h
		c = D
		goto m
	}
	i = h
b:
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	aq = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aq - E) >> 4
	return i
g:
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	if r == H {
		goto u
	}
	j = r
v:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = ar
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = L + 16
	goto h
u:
	Fn11217(m, d)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[48]))
		j = J
		goto v
	}
a:
	return 0
i:
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	N = *(*int32)(unsafe.Add(a, _consts[49]))
	if t == N {
		goto w
	}
	k = t
x:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Q + 16
	goto j
w:
	Fn11217(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	k = P
	goto x
k:
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	if u == S {
		goto y
	}
	l = u
z:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l))) = as
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = W + 16
	goto l
y:
	Fn11217(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[48]))
	l = U
	goto z
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+196)))
	if aa&1 == 0 {
		h = b
		goto d
	}
	ab = Fn11222(m, d, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = ab
	goto o
q:
	if A != 0 {
		g = e
		goto r
	}
	goto f
s:
	Fn11217(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	q = an
	goto t
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, O, c, P, Q, x, y, r, z, A, s, t, B, R, C, k int32
	var S, l, u, e, n, f, o, T, D, U, E, d, V, W, F, h int32
	var G, X, v, Y, p, H, Z, aa, i, j, I, ab, J, K, q, ac int32
	var ad, ae, L, af, ag, N, w, ah, ai, aj, b int32
	var ak, al, am, an int64
	g = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(P) < uint32(Q) {
		b = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = 4096
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r&y != 0 {
		goto i
	}
	z = 1
j:
	if z == 0 {
		b = g
		goto a
	}
	A = 16384
	s = x & A
	t = r & A
	if t != 0 {
		goto k
	}
	B = 1
l:
	if B == 0 {
		b = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = 14
	k = R + int32(uint32(t)>>(uint(C)%32))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = S + int32(uint32(s)>>(uint(C)%32))
	if uint32(l) < uint32(k) {
		goto m
	}
	u = l
n:
	if u == 0 {
		goto o
	}
	e = g
	n = 0
	f = 2
	o = g
p:
	if uint32(n) < uint32(k) {
		goto q
	}
	D = 0
	if t == D {
		d = D
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = 20
	d = U + k*E - E
d:
	if uint32(n) < uint32(l) {
		goto r
	}
	if s != 0 {
		goto s
	}
	if d == 0 {
		i = e
		j = f
		goto b
	}
	b = e
a:
	m.G0 = c + 32
	return b
i:
	z = x & y
	goto j
k:
	B = s
	goto l
e:
	if K&8192 == 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ac&32 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = 16
	am = *(*int64)(unsafe.Add(a, uint32(ag-N)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(af-N)))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	w = Fn11352(m, l1, c+8, l3, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	if w == 2 {
		goto f
	}
	if w != 0 {
		b = w
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-12)))
	b = int32(uint32(aj)>>29) & 1
	goto a
m:
	u = k
	goto n
o:
	J = g
	K = r
	q = 2
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = i
	K = ab
	q = j
	goto e
q:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	d = T + o
	goto d
b:
	I = n + 1
	if u != I {
		e = i
		n = I
		f = j
		o = o + 20
		goto p
	}
	goto u
h:
	if h == 0 {
		b = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G&33554431 == 0 {
		p = f
		goto c
	}
	if G&262143 == 1022 {
		p = f
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X&33554431 == 0 {
		b = e
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	v = Fn11352(m, l3, c+24, l1, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	if v == 2 {
		p = f
		goto c
	}
	if v == 0 {
		b = v
		goto a
	}
	p = -1
c:
	H = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if (Z^aa)&100663296 != 0 {
		b = H
		goto a
	}
	i = H
	j = p
	goto b
r:
	if d == 0 {
		i = e
		j = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = V + o
	goto h
s:
	if d == 0 {
		i = e
		j = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = 20
	h = W + l*F - F
	goto h
g:
	return 0
f:
	b = q
	goto a
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad-9))))
	if ae&32 == 0 {
		b = J
		goto a
	}
	if q == 2 {
		goto v
	}
	L = q
w:
	b = L
	goto a
v:
	L = 1
	goto w
}
func Fn11642(m *base.Module, l0 int32) {
	a := m.M
	var j, c, u, v, k, w, x, y, z, l, A, B, C, D, E, d int32
	var F, n, G, H, I, f, b, J, o, K, L, N, O, g, P, Q int32
	var R, S, T, p, U, V, W, X, Y, Z, e, q, aa, ab, h, i int32
	var ac, r, ad, ae, s, af, ag, ah int32
	var ai int64
	var t float64
	_, _ = x, ag
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 10 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if r&65280 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	goto b
c:
	return
e:
	s = Fn11253(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn11299(m, s, 0, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto c
j:
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(t, t) != 0 {
		goto e
	}
	Fn11636(m, 7)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
h:
	switch j - 1 {
	case 0:
	default:
		goto e
	case 4:
		goto j
	case 6:
		goto c
	case 7:
		goto k
	}
	Y = Fn11253(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	if u == v {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if A != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if B != 2075 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C&-1073741824 == 1073741824 {
		goto d
	}
	D = Fn11535(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&-1008 != 0 {
		goto f
	}
	Fn11207(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	return
l:
	k = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn11299(m, k, 0, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		return
	}
a:
	return
d:
	f = 1
	b = Fn11588(m, l0, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
	Fn11796(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	return
m:
	Fn11591(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L != 0 {
		g = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != 23221520 {
		g = f
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	g = int32(uint32(O&32) >> 5)
g:
	P = Fn11343(m, b, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn11314(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
i:
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	Fn9481(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11854(m *base.Module) {
	a := m.M
	var u, Z, c, v, w, x, aa, ab, i, y, j, z, A, ac, d, B int32
	var C, D, ad, ae, af, k, E, F, e, ag, G, ah, H, ai, aj, I int32
	var ak, al, l, J, am, b, K, an, L, ao, ap, aq, ar, as, N, at int32
	var au, f, g, O, n, av, P, h, o, aw, p, ax, Q, ay, R, S int32
	var q, T, U, az, r, aA, aB, V, W, s, X, Y, aC, t, aD int32
	var aE, aF int64
	_, _, _, _ = aa, ae, ai, au
	u = 0
	Z = m.G0
	c = Z - 192
	m.G0 = c
	v = u
	w = -1
	x = u
g:
	if w != 1 {
		goto h
	}
	j = x
	z = v
i:
	if z == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[51])) = j
	m.G0 = c + 192
	return
h:
	aa = 25636280
	ab = *(*int32)(unsafe.Add(a, _consts[51]))
	i = c + 16
	*(*int32)(unsafe.Add(a, _consts[51])) = i
	y = c + 12
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(i))) = y
		j = ab
		z = 0
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = 0
	ac = m.G0
	d = ac - 192
	m.G0 = d
	B = -1
	C = A
	D = A
l:
	if B != 1 {
		goto m
	}
	F = C
	e = D
n:
	if F == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = e
	au = 25636644
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(g) < 2 {
		goto a
	}
	O = f + 4
	if g&1 == 0 {
		goto p
	}
	P = O
q:
	if g&1073741823 == 2 {
		goto a
	}
	h = P
r:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o&1 == 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p&1 == 0 {
		goto u
	}
v:
	Q = h + 8
	if Q != f+g<<2 {
		h = Q
		goto r
	}
a:
	*(*int32)(unsafe.Add(a, _consts[51])) = e
	m.G0 = d + 192
	goto k
c:
	aB = int32(m.ExcTag)
	aF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aB == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
m:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ad == 1 {
		goto y
	}
z:
	ae = 25636280
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	k = d + 16
	*(*int32)(unsafe.Add(a, _consts[51])) = k
	E = d + 12
	if E == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	F = 0
	e = af
	goto n
y:
	*(*int32)(unsafe.Add(a, _consts[55])) = 7437
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = int32(m.ExcTag)
	aE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ay == 0 {
		goto B
	}
	m.ExcPending = 1
	goto c
o:
	ag = *(*int32)(unsafe.Add(a, _consts[56]))
	G = ag
C:
	Fn11319(m, 25636192, 7438)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	if G != H {
		G = H
		goto C
	}
	ai = 25636801
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	I = 2
	ak = aj | I
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(I) <= uint32(al) {
		goto D
	}
E:
	goto a
D:
	l = 4
	J = 1
F:
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	b = *(*int32)(unsafe.Add(a, uint32(am+l)))
	if b&1 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K&256 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K | 256
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if L == 7275 {
		goto G
	}
H:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as - 1
b:
	N = J + 1
	at = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(N) < uint32(at) {
		l = l + 4
		J = N
		goto F
	}
	goto E
G:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+192))
	if ap == 0 {
		goto b
	}
	goto H
p:
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if n&1 == 0 {
		goto I
	}
J:
	P = f + 8
	goto q
I:
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = av | 256
	goto J
s:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw | 256
	goto t
u:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ax | 256
	goto v
B:
	R = int32(aE)
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	T = d + 12
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if U == 0 {
		goto e
	}
	if T == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == T {
		goto K
	}
	r = 0
L:
	if r == 0 {
		goto M
	}
	B = r
	C = S
	D = e
	goto l
e:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	r = U
	goto L
M:
	Fn12098(m, q, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = int32(aF)
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	X = c + 12
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Y == 0 {
		goto f
	}
	if X == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC == X {
		goto N
	}
	t = 0
O:
	if t == 0 {
		goto P
	}
	v = W
	w = t
	x = j
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	t = Y
	goto O
P:
	Fn12098(m, s, W)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11855(m *base.Module) {
	a := m.M
	var j, F, b, c, g, h, p, q, G, H, r, s, t, d, I, e int32
	var J, K, u, L, N, O, P, Q, R, S, T, U, v, w, k, x int32
	var l, V, y, z, f, A, i, W, X, Y, Z, aa, ab, B, C, n int32
	var D, E, ac, o, ad, ae, af int32
	var ag int64
	_, _ = G, T
	j = 0
	F = m.G0
	b = F - 544
	m.G0 = b
	c = j
	g = j
	h = j
	p = -1
d:
	switch p - 1 {
	case 0:
		f = c
		A = g
		i = h
		goto e
	case 1:
		k = c
		x = g
		l = h
		goto f
	case 2:
		t = g
		d = h
		goto g
	default:
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = q
	G = 25636280
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b + 368
	r = b + 368
	s = b + 12
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = q
	d = H
g:
	if t == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = d
	Fn10012(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25636280
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b + 192
	v = b + 192
	w = b + 12
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	k = U
	x = 0
	l = d
f:
	if x == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[51])) = b + 16
	y = b + 16
	z = b + 12
	if z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	f = k
	A = 0
	i = l
e:
	if A == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i
	Fn11316(m, 25636440)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[59]))
	if Y != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f
	Fn9437(m, 25637500)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 544
		return
	}
a:
	ab = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = c
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(I)
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e != 0 {
		goto u
	}
v:
	Fn11750(m, 25640724)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11750(m, 25640760)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11735(m, 25640740, 8524, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11734(m, 25640740)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(R)
	goto j
u:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto v
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = k
	Fn11400(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f
	Fn9835(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[65])) = Z
	goto r
s:
	B = int32(ag)
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	D = b + 12
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if E == 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac == D {
		goto w
	}
	o = 0
x:
	if o != 0 {
		goto y
	}
	Fn12098(m, n, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	o = E
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+540))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+536))
	c = ae
	g = C
	h = ad
	p = o
	goto d
}
func Fn12281(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, e, h, f, g, o, u, v, w, x, y, z, d, c int32
	var A, B, C, D, E, F, G, H, p, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, q, aa, ab, ac, ad, ae int32
	var af, ag, ah, r, ai, aj, ak, al, am, an, ao, ap, i, aq, ar, as int32
	var s, j, t, k, at, au, av int32
	_, _, _, _, _ = x, K, N, U, au
	l = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = n
	h = n
	f = l
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 32 {
		goto c
	}
	if 2 <= uint32((g-9)&255) {
		goto h
	}
	if g != 10 {
		goto c
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + o
i:
	s = f + 1
	if s < f {
		goto j
	}
	j = s
k:
	t = 1
	k = e + t
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if at != 0 {
		e = k
		h = h + t
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	au = Fn12331(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = j
	goto f
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if f < 5 {
		d = b
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if v&64 != 0 {
		d = b
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < w-h {
		d = b
		goto d
	}
	x = Fn12331(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 101 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if B != 110 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if C != 99 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if D != 111 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E != 100 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if F != 105 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if G != 110 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if H != 103 {
		goto b
	}
	p = 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + p
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I + p
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J == 0 {
		goto m
	}
n:
	N = Fn12249(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 61 {
		goto o
	}
	Fn12334(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12249(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch Y - 34 {
	case 0:
		goto p
	default:
	case 5:
		goto q
	}
	Fn12329(m, l0, 33, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
h:
	if g != 13 {
		goto l
	}
	goto c
a:
	return
b:
	return
m:
	K = Fn12331(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	Fn12329(m, l0, 75, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	Fn12334(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	Fn12342(m, l0, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	Fn12334(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = Fn12283(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al == 39 {
		i = r
		goto e
	}
	Fn12329(m, l0, 34, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[an].(func(*base.Module, int32))(m, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
p:
	Fn12334(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = Fn12283(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 34 {
		i = q
		goto e
	}
	Fn12329(m, l0, 34, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[af].(func(*base.Module, int32))(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
j:
	j = 2147483647
	goto k
}
func Fn12424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, v, w, b, x, f, p, y, z, k, A, B, i, l, C, c int32
	var D, q, E, F, G, H, I, g, r, J, n, s, K, L, N, t int32
	var O, j, u, P, Q, R, S, o, T int32
	var e, d int64
	h = 0
	if l0 == h {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 1 {
		goto d
	}
	o = h
e:
	return o
b:
	Fn12414(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	b = m.T0[w].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		o = h
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	if l0 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	k = h
f:
	A = Fn12622(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = k
	l = A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[67]))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	q = Fn12622(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	g = c
n:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = J
p:
	if n != 0 {
		g = n
		goto n
	}
	if i == 0 {
		goto c
	}
	s = Fn12554(m, i, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s < 0 {
		goto b
	}
	if s != 1 {
		goto c
	}
	L = Fn12549(m, b, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto b
	}
c:
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
i:
	P = *(*int32)(unsafe.Add(a, _consts[68]))
	if P == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
	if Q == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	o = b
	goto e
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if p == 0 {
		k = f
		goto f
	}
	y = Fn12158(m, p, l2, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f
	l = y
	goto l
r:
	k = 0
	goto f
q:
	j = t
s:
	u = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if u != 0 {
		j = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
m:
	Fn12410(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
o:
	n = r
	goto p
}
func Fn12505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, k, l, e, d, f, n, o, z, A, b, g, p, q, r int32
	var s, B, C, h, t, D, E, F, G, H, i, u, v, I, J, w int32
	var x, K, j int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = y
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = 0
	if l0 == l {
		goto i
	}
	e = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((d-48)&255) < 10 {
		b = e
		goto a
	}
	if uint32((d&223-65)&255) < 26 {
		b = e
		goto a
	}
	if uint32(d-45) < 2 {
		b = e
		goto a
	}
	if d == 95 {
		b = e
		goto a
	}
	if d == 126 {
		b = e
		goto a
	}
	f = base.I32_extend8_s(d)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n&1 != 0 {
		goto j
	}
	if n&4 == 0 {
		goto k
	}
	if f < 33 {
		b = 1
		goto a
	}
	if f == 33 {
		b = 0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))))
	b = A
a:
	if b&255 != 0 {
		goto b
	}
	g = k - 33
	if 31 < uint32(g) {
		goto d
	}
	if int32(1)<<(uint(g)%32)&-704622615 != 0 {
		goto b
	}
	if g != 4 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((p-48)&255) < 10 {
		goto e
	}
	switch p&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
	}
d:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
f:
	return j
b:
	if k == 37 {
		goto n
	}
	r = 1
o:
	c = c + r
	goto h
i:
	b = l
	goto a
j:
	o = (f - 91) & 255
	if 35 <= uint32(o) {
		b = 0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))))
	b = z
	goto a
k:
	b = 0
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((q-48)&255) < 10 {
		goto b
	}
	switch q&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
n:
	r = 3
	goto o
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c - h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if D&2 != 0 {
		goto r
	}
	G = Fn12504(m, h, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	i = G
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	u = -1
	if i == 0 {
		j = u
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto t
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn12621(m, w, c-w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	if x == 0 {
		j = u
		goto f
	}
	goto m
p:
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[B].(func(*base.Module, int32))(m, s)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto q
	}
c:
	return 0
r:
	E = Fn12621(m, h, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	i = E
	goto s
t:
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[I].(func(*base.Module, int32))(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn12899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, g, l, n, o, v, U, w, d, V, W, X, e, p, Y int32
	var Z, x, aa, q, r, s, y, ab, z, f, ac, ad, ae, A, af, B int32
	var ag, ah, C, D, E, ai, h, aj, F, i, G, t, H, ak, I, J int32
	var K, L, N, u, O, al, P, Q, R, j, am, an, k, c, b, ao int32
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == g {
		goto l
	}
	if l == 0 {
		goto m
	}
	if g == 0 {
		goto n
	}
	n = l
	o = g
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v != U {
		goto p
	}
	w = 1
	if v != 0 {
		n = n + w
		o = o + w
		goto o
	}
	d = 1
d:
	if d != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12864(m, l0, 13, V, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	b = 0
a:
	ao = m.G0
	m.G0 = ao + 32
	return b
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ah == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto e
	}
	D = C
r:
	E = 0
	Fn12864(m, l0, 19, D, E, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	b = 0
	goto a
l:
	d = 1
	goto d
m:
	d = 0
	goto d
n:
	d = 0
	goto d
p:
	d = 0
	goto d
b:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aj - 2 {
	case 0:
		goto t
	default:
		c = -1
	case 15:
		goto u
	}
c:
	b = c
	goto a
q:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y != 0 {
		goto v
	}
	if p == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		D = A
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = 0
	Fn12864(m, l0, 19, af, B, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = 0
	goto a
v:
	if p == 0 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == e {
		goto x
	}
	if q == 0 {
		goto y
	}
	if e == 0 {
		goto z
	}
	r = q
	s = e
A:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if y != ab {
		goto B
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto A
	}
	f = 1
f:
	if f != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn12864(m, l0, 17, ac, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = 0
	goto a
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = 0
	Fn12864(m, l0, 15, Z, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	b = 0
	goto a
x:
	f = 1
	goto f
y:
	f = 0
	goto f
z:
	f = 0
	goto f
B:
	f = 0
	goto f
s:
	b = 1
	goto a
u:
	if l0 == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K | 1
	L = K
D:
	N = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if N == 0 {
		goto i
	}
	u = N
E:
	O = Fn12899(m, l0, u, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if O == 1 {
		goto F
	}
	if 0 <= O {
		goto G
	}
	R = -1
	if l0 != 0 {
		k = R
		goto g
	}
	c = R
	goto c
t:
	if l0 == 0 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F | 1
	i = F
I:
	G = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if G == 0 {
		goto j
	}
	t = G
J:
	H = Fn12899(m, l0, t, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if H == 1 {
		goto K
	}
	if 0 <= H {
		goto L
	}
	if l0 == 0 {
		c = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	b = -1
	goto a
H:
	i = 0
	goto I
j:
	if l0 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	b = 1
	goto a
K:
	I = 0
	if l0 == I {
		c = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	b = 0
	goto a
L:
	J = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if J == 0 {
		goto j
	}
	t = J
	goto J
M:
	b = 1
	goto a
C:
	L = 0
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	c = k
	goto c
i:
	j = 0
	if l0 == j {
		c = j
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if am <= 0 {
		k = j
		goto g
	}
	Fn12881(m, l0, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	k = j
	goto g
F:
	P = 1
	if l0 != 0 {
		k = P
		goto g
	}
	c = P
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if Q == 0 {
		goto i
	}
	u = Q
	goto E
}
func Fn13146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, J, e, K, n, L, N, i, O, j, o, P, Q, l, R, S int32
	var T, p, U, q, g, V, h, W, X, c, Y, Z, r, aa, ab, d int32
	var ac, ad, ae, af, s, ag, ah, ai, aj, t, u, v, w, x, y, k int32
	var z, A, ak, al, am, an, B, C, D, ao, E, ap, F, aq, G, ar int32
	var H, as, I, at, b int32
	_, _, _ = Y, ac, ah
	f = 0
	J = m.G0
	e = J - 32
	m.G0 = e
	if l0 == f {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if K == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	i = N
h:
	if i == 0 {
		g = f
		goto c
	}
	if i == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = O
j:
	if j == 0 {
		g = f
		goto c
	}
	o = -1
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch P {
	case 0, 8:
		g = f
		goto c
	default:
		b = o
	case 7:
		goto k
	}
a:
	m.G0 = e + 32
	return b
d:
	b = -1
	goto a
e:
	b = -1
	goto a
f:
	b = -1
	goto a
c:
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	h = m.T0[V].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if h == 0 {
		goto l
	}
	r = Fn12622(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r == 0 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	s = 13
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = Fn12526(m, ag, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 0 {
		goto p
	}
	D = g
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12618(m, ao, 9293610)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if E < 0 {
		goto r
	}
	F = E + D
	if l1 != 0 {
		goto s
	}
	H = F
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn12618(m, as, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if I < 0 {
		b = -1
		goto a
	}
	b = I + H
	goto a
g:
	i = 0
	goto h
i:
	j = 0
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12618(m, Q, 9006303)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if l < 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		goto v
	}
	q = l
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8
	g = q
	goto c
b:
	return 0
u:
	b = o
	goto a
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12618(m, T, 9355080)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if !(p < 0) {
		q = p + l
		goto w
	}
	b = -1
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e))) = 9347913
	c = 0
	Y = Fn12213(m, c, c, c, X, c, 25, 2, 3, c, c, c, c, c, 8580213, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = -1
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9347913
	d = 0
	ac = Fn12213(m, d, d, d, ab, d, 25, 2, 3, d, d, d, d, d, 8580213, e+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ae].(func(*base.Module, int32))(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	b = -1
	goto a
n:
	s = 15
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
y:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto y
	}
	k = x
z:
	if k <= 0 {
		goto A
	}
	if k != 1 {
		goto B
	}
	C = f
C:
	D = g + C
	goto q
x:
	k = -1
	goto z
A:
	b = -1
	goto a
B:
	z = k - 1
	A = z
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = Fn12618(m, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == -1 {
		b = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto D
	}
	C = z
	goto C
r:
	b = -1
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn12618(m, aq, 9298215)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if !(G < 0) {
		H = G + F
		goto t
	}
	b = -1
	goto a
}
func Fn13632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, D, E, t, F, l, G, e, H, f, I, n, o, p, j, u int32
	var b, g, q, J, K, L, N, O, v, w, c, k, x, y, P, r int32
	var z, A, B, C, Q, R, S, T, U, V, s, W, h, i, X, Y int32
	var Z int32
	_ = P
	d = 0
	if l7 == d {
		goto d
	}
	l = Fn15743(m, l7, 2, 8987455, 1125)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		h = d
		i = d
		goto b
	}
	e = Fn15743(m, 1, 2, 8987455, 1127)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		h = d
		i = d
		goto b
	}
	f = Fn15743(m, 1, 4, 8987455, 1129)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	n = d
	o = d
	p = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l6+n<<2)))
	u = 0
	b = u
	g = u
	q = 4
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if J == j {
		c = g
		k = b + 23321680
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if K == j {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if L == j {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if N == j {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if O == j {
		goto k
	}
	v = 5
	w = b + 40
	if w != 360 {
		b = w
		g = g + v
		q = q + v
		goto g
	}
	h = e
	i = f
b:
	Fn15841(m, l, 8987455, 1163)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15841(m, h, 8987455, 1164)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15841(m, i, 8987455, 1165)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8987455, 1122, 8521759)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 20, 271, t, t)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
e:
	h = e
	i = 0
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, Q, 8987455, 1144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15841(m, S, 8987455, 1145)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn15841(m, U, 8987455, 1146)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l7
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(f))) = l7
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	return s
c:
	if uint32(c-31) < 9 {
		goto m
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	y = int32(1) << (uint(x) % 32)
	P = base.B2i32(uint32(c) < 40)
	if uint32(c) < 40 {
		goto n
	}
	r = o
o:
	if y&r != 0 {
		goto p
	}
	*(*uint16)(unsafe.Add(a, uint32(l+n<<1))) = uint16(x)
	z = int32(int64(r) | int64(y))
	if uint32(c) < 40 {
		goto q
	}
	A = z
r:
	if uint32(c) < 40 {
		goto s
	}
	B = p
t:
	C = n + 1
	if C != l7 {
		n = C
		o = A
		p = B
		goto f
	}
	goto l
k:
	c = q
	k = b + 23321712
	goto c
j:
	c = g + 3
	k = b + 23321704
	goto c
i:
	c = g + 2
	k = b + 23321696
	goto c
h:
	c = g + 1
	k = b + 23321688
	goto c
m:
	h = e
	i = f
	goto b
n:
	r = p
	goto o
p:
	h = e
	i = f
	goto b
q:
	A = o
	goto r
s:
	B = z
	goto t
}
func Fn13676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, l, D, s, E, F, t, G, n, H, I, J, K, o, L int32
	var p, N, O, P, u, Q, j, e, v, R, w, S, k, f, T, d int32
	var g, U, c, h, V, i, W, q, X, x, Y, y, Z, aa, z, ab int32
	var r, ac, A int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, B, an, ao int64
	C = m.G0
	b = C - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	l = Fn15109(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(s)+672))
	t = Fn15434(m, E, 9100257, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = Fn15430(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15436(m, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = Fn15111(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p <= 0 {
		goto d
	}
	j = b + 32
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8854400
	e = b + 8
	v = 0
	if l == v {
		w = v
		goto e
	}
	R = Fn27955(m, l)
	a = m.M
	w = R
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445505
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae
	k = b + 72
	if l3 != 0 {
		goto f
	}
	d = k
g:
	if l2 != 0 {
		goto h
	}
	c = d
i:
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23324114
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8417330
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23324133
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8714720
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = am
	q = b + 8
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(q))) = B
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	x = Fn15432(m, n, l5, p, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = base.B2i32(0 < x)
	if 0 < x {
		r = y
		goto b
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8986401, 224, 8483418)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 80, 786691, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = y
b:
	Fn15431(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = r
j:
	m.G0 = b + 176
	return A
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986401, 190, 8483418)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = o
	goto j
d:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8986401, 197, 8483418)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	goto b
f:
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 23324110
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ag
	d = b + 92
	goto g
h:
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8473094
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	c = d + 20
	goto i
}
func Fn13987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, H, I, p, J, g, q, h, n, K, L, r, s, b, t int32
	var N, u, O, P, c, Q, R, S, v, T, U, V, W, X, Y, w int32
	var Z, aa, ab, ac, d, x, ad, ae, af, ag, y, ah, ai, o, e, i int32
	var aj, ak, al, j, am, an, z, ao, ap, aq, A, ar, B, as, at, f int32
	var au, C, k, av, aw, ax, l, D, ay, az, aA, aB, aC, aD, aE, E int32
	var aF int32
	_ = aa
	F = Fn15871(m, l1, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		b = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+168))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if K&8 != 0 {
		b = n
		goto c
	}
	if n != 0 {
		b = n
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	r = *(*int32)(unsafe.Add(a, uint32(L)+60))
	if r != 0 {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		u = s
		goto f
	}
	b = 0
c:
	t = Fn13671(m, l0, b, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t == 1 {
		goto j
	}
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1087, 8675585)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 80, t, A, A)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return 0
	}
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1395, 8675517)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
g:
	return 0
b:
	aB = Fn15872(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1404, 8675517)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
h:
	Fn16925(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
j:
	B = 0
	as = Fn13988(m, l0, l1, g, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto g
	}
	f = B
l:
	if b == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	C = au
n:
	if C <= f {
		goto b
	}
	k = 0
	if b == k {
		l = k
		goto d
	}
	if f < 0 {
		l = k
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av <= f {
		l = k
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+f<<2)))
	l = ax
d:
	D = f + 1
	ay = Fn13988(m, l0, l1, l, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		f = D
		goto l
	}
	return 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+672))
	c = Fn16923(m, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	U = Fn16926(m, c, u, g, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	aa = Fn16911(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14946(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	x = Fn13671(m, l0, d, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 1 {
		goto q
	}
	if d == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ai
s:
	if o <= 0 {
		goto h
	}
	e = 0
t:
	i = 0
	if d == i {
		j = i
		goto e
	}
	if e < 0 {
		j = i
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= e {
		j = i
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+e<<2)))
	j = al
e:
	am = Fn13988(m, l0, l1, j, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto u
	}
	Fn16925(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
o:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1040, 8675585)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 80, 524299, v, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
p:
	Fn16925(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1046, 8675585)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 524299, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
q:
	Fn16925(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1069, 8675585)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, x, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
r:
	o = -1
	goto s
u:
	z = e + 1
	if z != o {
		e = z
		goto t
	}
	goto h
m:
	C = -1
	goto n
k:
	return 1
}
func Fn14028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ah, q, ai, h, i, r, s, aj, t, u, v, w, x, y, z int32
	var c, d, ak, al, am, A, an, j, B, C, D, E, k, F, ao, G int32
	var H, I, J, ap, l, b, K, L, N, O, n, o, P, Q, aq, R int32
	var S, T, U, V, W, e, X, f, Y, Z, ar, aa, ab, as, ac, ad int32
	var p, ae, g, at, au, af, av int32
	if l3 == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	i = h & -128
	if l1 != 0 {
		goto f
	}
g:
	r = 1
	if l3 == r {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if t == 0 {
		goto c
	}
	if t != 255 {
		l = 0
		goto d
	}
	u = 1
	v = l3 - u
	w = 3
	x = v & w
	y = 0
	if uint32(w) <= uint32(l3-2) {
		goto i
	}
	C = y
	D = u
j:
	E = C
	k = D + l2
	F = x
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = E | ao
	H = 1
	I = F - H
	if I != 0 {
		E = G
		k = k + H
		F = I
		goto k
	}
	J = G
l:
	if J != 0 {
		goto c
	}
	l = 0
d:
	b = l + l3
	if l0 == 0 {
		g = b
		goto b
	}
	K = l0 + b
	L = l2 + l3
	N = 7
	O = int32(uint32(h&128) >> (uint(N) % 32))
	n = base.I32_extend8_s(h) >> (uint(N) % 32)
	if b&1 != 0 {
		goto m
	}
	S = L
	T = K
	U = O
	V = b
n:
	if b == 1 {
		g = b
		goto b
	}
	W = 2
	e = S - W
	X = V
	f = T - W
	Y = U
o:
	Z = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+Z))))
	aa = 255
	ab = Y + (ar^n)&aa
	*(*uint8)(unsafe.Add(a, uint32(f+Z))) = uint8(ab)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = 8
	ad = (as^n)&aa + int32(uint32(ab)>>(uint(ac)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	p = 2
	ae = X - p
	if ae != 0 {
		e = e - p
		X = ae
		f = f - p
		Y = int32(uint32(ad) >> (uint(ac) % 32))
		goto o
	}
	g = b
b:
	return g
e:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8975506, 160, 8767786)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 222, q, q)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		return 0
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto g
p:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8975506, 193, 8767786)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 13, 221, af, af)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return 0
h:
	if l0 == 0 {
		g = r
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i == 0 {
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
		return 1
	}
	aj = 0 - s
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	return 1
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if i == ap&128 {
		goto p
	}
	l = -1
	goto d
i:
	z = y
	c = 0
q:
	d = l2 + c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	A = 4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
	j = z | ak | al | am | an
	B = c + A
	if v&-4 != B {
		z = j
		c = B
		goto q
	}
	if x == 0 {
		J = j
		goto l
	}
	C = j
	D = c + 5
	goto j
m:
	o = 1
	P = K - o
	Q = L - o
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = O + (aq ^ n&255)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(R)
	S = Q
	T = P
	U = int32(uint32(R) >> 8)
	V = b - o
	goto n
}
func Fn14076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, v, w, f, T, U, x, y, d, z, n, V, A, B, C, o int32
	var p, W, q, D, E, g, h, i, j, X, F, Y, Z, G, aa, H int32
	var b, ab, I, r, J, K, c, L, ac, N, s, t, O, u, P, Q int32
	var k, l, R, S int32
	e = l2
	if l1 != 0 {
		v = 32
	} else {
		v = 0
	}
	w = l4&192 | v
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 <= 30 {
		T = w | l3&31
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
		b = f + 1
	} else {
		U = w | 31
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(U)
		x = -1
		y = l3
		for {
			d = x + 1
			z = int32(uint32(y) >> 7)
			if z != 0 {
				x = d
				y = z
				continue
			}
			break
			break
		}
		n = d + f
		V = l3 & 127
		*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(V)
		if d == 0 {
		} else {
			A = d & 3
			if A != 0 {
				B = 0
				C = l3
				o = B
				for {
					p = int32(uint32(C) >> 7)
					W = p | 128
					*(*uint8)(unsafe.Add(a, uint32(o+n))) = uint8(W)
					q = o - 1
					if B-A != q {
						C = p
						o = q
						continue
					}
					break
					break
				}
				D = p
				E = d + q
			} else {
				D = l3
				E = d
			}
			if uint32(d) < 4 {
			} else {
				g = D
				h = E - 3
				for {
					i = h + f
					j = 128
					X = int32(uint32(g)>>14) | j
					*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(X)
					F = 3
					Y = int32(uint32(g)>>7) | j
					*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(Y)
					Z = int32(uint32(g)>>21) | j
					*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(Z)
					G = int32(uint32(g) >> 28)
					aa = G | j
					*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
					H = 4
					if H < h+F {
						g = G
						h = h - H
						continue
					}
					break
					break
				}
			}
		}
		b = n + 2
	}
	if l1 == 2 {
		ab = 128
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
		return
	}
	if 128 <= e {
		I = 0
		r = 1
		J = e
		for {
			K = 1
			c = I + K
			L = int32(uint32(J) >> 8)
			if L != 0 {
				I = c
				r = r + K
				J = L
				continue
			}
			break
			break
		}
		ac = c | 128
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
		if c&3 != 0 {
			N = 0
			s = e
			t = N
			for {
				*(*uint8)(unsafe.Add(a, uint32(t+(c+b)))) = uint8(s)
				O = int32(uint32(s) >> 8)
				u = t - 1
				if N-r&3 != u {
					s = O
					t = u
					continue
				}
				break
				break
			}
			P = O
			Q = c + u
		} else {
			P = e
			Q = c
		}
		if 3 <= uint32(c-1) {
			k = P
			l = Q - 3
			for {
				R = 8
				*(*int32)(unsafe.Add(a, uint32(l+b))) = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(k, R)
				S = 4
				if S < l+3 {
					k = 0
					l = l - S
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + b + 1
		return
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return
}
func Fn14115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var p, b, d, q, r, g, s, t, u, v, w, x, y, z, A, e int32
	var B, C, h, D, E, F, i, G, H, j, I, c, J, K, k, L int32
	var N, O, P, l, Q, R, S, T, U, V, W, X, n, Y, o, f int32
	p = m.G0
	b = p - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l6 <= 0 {
		goto f
	}
	if l10 == 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l10))))
	if v != 0 {
		goto h
	}
	e = Fn14075(m, b, b+4, b+12, b+8, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = e
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(C)
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = h
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l10)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l10)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	i = F - d
	*(*int32)(unsafe.Add(a, uint32(l10)+20)) = i
	if e&129 != 0 {
		c = e
		goto b
	}
	if h+i <= l6 {
		c = e
		goto b
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1219, 8685770)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 13, 155, j, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(o)
	f = o
c:
	m.G0 = b + 16
	return f
d:
	if l10 != 0 {
		goto i
	}
	f = 0
	goto c
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1196, 8685770)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 224, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
a:
	return 0
b:
	if c&128 != 0 {
		goto j
	}
	if l7 < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N == l7 {
		goto k
	}
l:
	if l9 == 0 {
		goto m
	}
	f = -1
	goto c
g:
	t = Fn14075(m, b, b+4, b+12, b+8, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(l10)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l10)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l10)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l10)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + z
	A = *(*int32)(unsafe.Add(a, uint32(l10)+4))
	c = A
	goto b
j:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1226, 8685770)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 13, 102, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
m:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1236, 8685770)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 13, 168, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
e:
	l = c & 1
	if l != 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
q:
	if l4 != 0 {
		goto r
	}
s:
	if l0 != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
w:
	if l1 != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = V
	f = 1
	goto c
z:
	if l10 == 0 {
		goto e
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(P)
	goto e
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l8 == O {
		goto z
	}
	goto l
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l6 + d - Q
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(l)
	goto q
r:
	R = c & 32
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(R)
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto u
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(T)
	goto w
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	goto y
}
func Fn14686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, bB, e, bC, bD, bE, i, bF, bG, bH, v, bI, bJ, aa, bK, ab int32
	var ac, I, w, J, ad, bL, f, ae, g, h, bM, bN, af, x, ag, K int32
	var ah, o, bO, n, q, bP, b, y, ai, z, aj, L, ak, bQ, al, bR int32
	var am, an, ao, ap, j, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var r, bS, c, A, aB, B, aC, N, aD, bT, aE, bU, aF, aG, aH, aI int32
	var k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p, s, bV, d int32
	var C, aU, D, aV, O, aW, bW, aX, bX, aY, aZ, a0, a1, l, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bY, bg, bh, bZ int32
	var bi, t, b0, bj, b1, bk, bl, b2, bm, b3, bn, bo, b4, P, bp, E int32
	var b5, F, Q, b6, bq, R, br, b7, b8, S, bs, b9, bt, T, ca, G int32
	var bu, H, U, V, bv, bw, cb, cc, W, X, Y, bx, cd, ce, Z, cf int32
	var cg, by, bz, bA int32
	_, _, _ = bR, bU, bX
	u = 0
	bB = m.G0
	e = bB - 32
	m.G0 = e
	if l1 == l2 {
		goto g
	}
	Fn14317(m, l4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = Fn14319(m, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if i == 0 {
		S = u
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = bG + bH + 4
	bI = Fn14345(m, i, v)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		S = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	if v <= 0 {
		goto c
	}
	aa = v << 2
	if aa == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryFill(m, bK, int32(0), aa)
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 < ab {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < E {
		goto j
	}
	br = E
k:
	if br == 0 {
		goto l
	}
m:
	b7 = Fn14685(m, l0, i, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	S = b7
b:
	if l4 != 0 {
		goto n
	}
d:
	bA = S
o:
	m.G0 = e + 32
	return bA
g:
	bC = Fn14687(m, l0, l1, l3, l4)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		bA = bC
		goto o
	}
a:
	return 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = ab
	w = u
	J = u
p:
	ad = w | 1
	if I != ad {
		goto q
	}
	f = 0
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ae {
		goto s
	}
	P = I
t:
	bp = w + 2
	if bp < P {
		I = P
		w = bp
		J = J + 8
		goto p
	}
	goto i
q:
	bL = *(*int32)(unsafe.Add(a, uint32(ac+ad<<2)))
	f = bL
	goto r
s:
	g = *(*int32)(unsafe.Add(a, uint32(ac+w<<2)))
	h = f ^ g
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = 0
	x = af
	ag = ae
	K = af
u:
	ah = x + bN
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ag != K+1 {
		goto v
	}
	n = 0
w:
	q = 0
	bP = m.G0
	b = bP - 32
	y = n & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	ai = 2
	z = n << (uint(ai) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y ^ z
	aj = 1
	L = y << (uint(aj) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z ^ L
	ak = y ^ L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak ^ z
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	bQ = *(*int32)(unsafe.Add(a, uint32(b+f&7<<(uint(ai)%32))))
	al = int32(uint32(f) >> (uint(aj) % 32))
	bR = base.B2i32(q <= n)
	if q <= n {
		goto x
	}
	am = al
y:
	an = 31
	ao = n << 1 >> (uint(an) % 32)
	ap = 2
	j = 28
	aq = *(*int32)(unsafe.Add(a, uint32(b+al&j)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>4)&j)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>7)&j)))
	at = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>10)&j)))
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>13)&j)))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>16)&j)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>19)&j)))
	ax = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>22)&j)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>25)&j)))
	az = *(*int32)(unsafe.Add(a, uint32(b|int32(uint32(f)>>(uint(j)%32))&12)))
	*(*int32)(unsafe.Add(a, uint32(e|12))) = am ^ ao&int32(uint32(f)>>(uint(ap)%32)) ^ int32(uint32(aq)>>29) ^ int32(uint32(ar)>>26) ^ int32(uint32(as)>>23) ^ int32(uint32(at)>>20) ^ int32(uint32(au)>>17) ^ int32(uint32(av)>>14) ^ int32(uint32(aw)>>11) ^ int32(uint32(ax)>>8) ^ int32(uint32(ay)>>5) ^ int32(uint32(az)>>(uint(ap)%32))
	if q <= n {
		goto z
	}
	aA = f << (uint(an) % 32)
A:
	*(*int32)(unsafe.Add(a, uint32(e|8))) = bQ ^ (ao&(f<<30) ^ aA) ^ aq<<3 ^ ar<<6 ^ as<<9 ^ at<<12 ^ au<<15 ^ av<<18 ^ aw<<21 ^ ax<<24 ^ ay<<27 ^ az<<30
	r = 0
	bS = m.G0
	c = bS - 32
	A = o & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	aB = 2
	B = o << (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A ^ B
	aC = 1
	N = A << (uint(aC) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B ^ N
	aD = A ^ N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD ^ B
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	bT = *(*int32)(unsafe.Add(a, uint32(c+g&7<<(uint(aB)%32))))
	aE = int32(uint32(g) >> (uint(aC) % 32))
	bU = base.B2i32(r <= o)
	if r <= o {
		goto B
	}
	aF = aE
C:
	aG = 31
	aH = o << 1 >> (uint(aG) % 32)
	aI = 2
	k = 28
	aJ = *(*int32)(unsafe.Add(a, uint32(c+aE&k)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>4)&k)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>7)&k)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>10)&k)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>13)&k)))
	aO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>16)&k)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>19)&k)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>22)&k)))
	aR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>25)&k)))
	aS = *(*int32)(unsafe.Add(a, uint32(c|int32(uint32(g)>>(uint(k)%32))&12)))
	*(*int32)(unsafe.Add(a, uint32(e|4))) = aF ^ aH&int32(uint32(g)>>(uint(aI)%32)) ^ int32(uint32(aJ)>>29) ^ int32(uint32(aK)>>26) ^ int32(uint32(aL)>>23) ^ int32(uint32(aM)>>20) ^ int32(uint32(aN)>>17) ^ int32(uint32(aO)>>14) ^ int32(uint32(aP)>>11) ^ int32(uint32(aQ)>>8) ^ int32(uint32(aR)>>5) ^ int32(uint32(aS)>>(uint(aI)%32))
	if r <= o {
		goto D
	}
	aT = g << (uint(aG) % 32)
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = bT ^ (aH&(g<<30) ^ aT) ^ aJ<<3 ^ aK<<6 ^ aL<<9 ^ aM<<12 ^ aN<<15 ^ aO<<18 ^ aP<<21 ^ aQ<<24 ^ aR<<27 ^ aS<<30
	p = n ^ o
	s = 0
	bV = m.G0
	d = bV - 32
	C = p & 1073741823
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	aU = 2
	D = p << (uint(aU) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C ^ D
	aV = 1
	O = C << (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D ^ O
	aW = C ^ O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aW ^ D
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	bW = *(*int32)(unsafe.Add(a, uint32(d+h&7<<(uint(aU)%32))))
	aX = int32(uint32(h) >> (uint(aV) % 32))
	bX = base.B2i32(s <= p)
	if s <= p {
		goto F
	}
	aY = aX
G:
	aZ = 31
	a0 = p << 1 >> (uint(aZ) % 32)
	a1 = 2
	l = 28
	a2 = *(*int32)(unsafe.Add(a, uint32(d+aX&l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>4)&l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>7)&l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>10)&l)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>13)&l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>16)&l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>19)&l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>22)&l)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>25)&l)))
	bb = *(*int32)(unsafe.Add(a, uint32(d|int32(uint32(h)>>(uint(l)%32))&12)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aY ^ a0&int32(uint32(h)>>(uint(a1)%32)) ^ int32(uint32(a2)>>29) ^ int32(uint32(a3)>>26) ^ int32(uint32(a4)>>23) ^ int32(uint32(a5)>>20) ^ int32(uint32(a6)>>17) ^ int32(uint32(a7)>>14) ^ int32(uint32(a8)>>11) ^ int32(uint32(a9)>>8) ^ int32(uint32(ba)>>5) ^ int32(uint32(bb)>>(uint(a1)%32))
	if s <= p {
		goto H
	}
	bc = h << (uint(aZ) % 32)
I:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bW ^ (a0&(h<<30) ^ bc) ^ a2<<3 ^ a3<<6 ^ a4<<9 ^ a5<<12 ^ a6<<15 ^ a7<<18 ^ a8<<21 ^ a9<<24 ^ ba<<27 ^ bb<<30
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = bd ^ (be ^ (bf ^ bY))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = bd ^ (be ^ (bh ^ bZ))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bi
	t = x + (bM + J)
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bh ^ b0
	bj = t + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 ^ bi
	bk = 8
	bl = t + bk
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = b2 ^ bg
	bm = t + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bf ^ b3
	bn = K + 2
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bn < bo {
		x = x + bk
		ag = bo
		K = bn
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = b4
	goto t
v:
	bO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	n = bO
	goto w
x:
	am = q
	goto y
z:
	aA = 0
	goto A
B:
	aF = r
	goto C
D:
	aT = 0
	goto E
F:
	aY = s
	goto G
H:
	bc = 0
	goto I
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	F = E
	Q = b5 + E<<2 - 4
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b6 != 0 {
		R = F
		goto K
	}
	bq = 1
	if bq < F {
		F = F - bq
		Q = Q - 4
		goto J
	}
	R = 0
K:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	br = R
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto m
n:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if bs != 0 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bt = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = bt
	T = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	G = *(*int32)(unsafe.Add(a, uint32(ca+bt<<2)))
	if uint32(T) <= uint32(G) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	H = T - G
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bu - H
	U = 1
	V = (bu - U) & 15
	if H&U == 0 {
		W = H
		X = V
		goto f
	}
	bv = 1
	bw = H - bv
	if V != 0 {
		W = bw
		X = V - bv
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cc
	W = bw
	X = 15
f:
	if T == G+U {
		goto e
	}
	Y = X
	bx = W
M:
	if Y == 0 {
		goto N
	}
	Z = Y - 1
O:
	if Z != 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cg
	by = 15
Q:
	bz = bx - 2
	if bz != 0 {
		Y = by
		bx = bz
		goto M
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = G
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = bs - 1
	goto d
N:
	cd = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ce
	Z = 15
	goto O
P:
	by = Z - 1
	goto Q
}
func Fn14865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, P, Q, R, S, T, U, v, V, W, k, X, b, w, Y, x int32
	var Z, e, aa, f, ab, h, ac, y, ad, z, ae, af, g, A, ag, ah int32
	var ai, aj, l, B, C, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, D, aD, E, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, d, G, a2, H, n, a3, i, I, j, o, p, J int32
	var K, a4, a5, q, r, s, L, a6, a7, t, a8, a9, N, O, ba, u int32
	var bb int32
	c = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < c {
		goto j
	}
	R = Fn14808(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
	if l4 != 0 {
		b = l4
		w = c
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k = Fn14312(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k != 0 {
		b = k
		w = k
		goto d
	}
	u = 0
e:
	bb = m.G0
	m.G0 = bb + 32
	return u
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8981101, 511, 8542912)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 16, 106, v, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = 0
	goto e
d:
	Fn14317(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = Fn14319(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn14319(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+148))
	if z == 0 {
		goto l
	}
	ae = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, y, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = c
		goto b
	}
	g = x
m:
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag != 1 {
		l = A
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 1 {
		l = A
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = base.B2i32(aj == 0)
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)+140))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, g, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)+144))
	if aE == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = Fn14392(m, f, e, aI, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		d = c
		goto b
	}
q:
	if l2 != 0 {
		goto r
	}
s:
	if l3 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+144))
	if aQ == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = Fn14391(m, h, f, e, aU, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		d = c
		goto b
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l3, aX, h, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		d = c
		goto b
	}
c:
	d = 1
b:
	if b != 0 {
		goto v
	}
g:
	Fn14316(m, w)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	u = d
	goto e
l:
	g = y
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if C != 0 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
y:
	if l3 == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = Fn14344(m, l3, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	d = c
	goto b
w:
	if l2 != 0 {
		goto z
	}
A:
	if l3 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+148))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, an, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto c
	}
	d = c
	goto b
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, ak, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		d = c
		goto b
	}
	goto A
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = Fn14344(m, l2, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		d = c
		goto b
	}
	goto y
o:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8981101, 561, 8542912)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 16, 524291, D, D)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = c
	goto b
p:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+132))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, e, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto q
	}
	d = c
	goto b
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aL, f, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		d = c
		goto b
	}
	goto s
t:
	aR = *(*int32)(unsafe.Add(a, uint32(F)+128))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, f, e, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto u
	}
	d = c
	goto b
v:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G != 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(a3+H<<2)))
	if uint32(n) <= uint32(i) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = n - i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I - j
	o = 1
	p = (I - o) & 15
	if j&o == 0 {
		q = j
		r = p
		goto i
	}
	J = 1
	K = j - J
	if p != 0 {
		q = K
		r = p - J
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	q = K
	r = 15
i:
	if n == i+o {
		goto h
	}
	s = r
	L = q
C:
	if s == 0 {
		goto D
	}
	t = s - 1
E:
	if t != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	N = 15
G:
	O = L - 2
	if O != 0 {
		s = N
		L = O
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G - 1
	goto g
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	t = 15
	goto E
F:
	N = t - 1
	goto G
}
func Fn15055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, D, b, E, F, r, e, h, G, H, I, c, s, J, K int32
	var L, N, j, f, k, O, P, t, l, Q, R, S, u, T, U, V int32
	var W, n, X, Y, Z, v, aa, ab, o, ac, ad, ae, af, w, ag, ah int32
	var ai, aj, p, i, ak, al, x, am, an, ao, ap, aq, ar, as, at, q int32
	var au, y, z, av, A, aw, ax, ay, az, aA, B, aB, g int32
	var aC int64
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn14623(m, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8983827, 33, 8474597)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 6, 165, B, B)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = d + 16
	return g
a:
	return 0
h:
	if b == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	r = F
j:
	if r <= 0 {
		g = 1
		goto b
	}
	e = 0
k:
	h = 0
	if b == h {
		c = h
		goto c
	}
	if e < 0 {
		c = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G <= e {
		c = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	c = I
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = Fn27948(m, s, 8851500)
	a = m.M
	if J == 0 {
		goto l
	}
	an = Fn27948(m, s, 8548937)
	a = m.M
	if an != 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = Fn15083(m, ao, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8983827, 57, 8474597)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 6, 209, q, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = q
	goto b
i:
	r = -1
	goto j
d:
	g = 0
	goto b
m:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8983827, 61, 8474597)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Fn14961(m, 6, 169, 8560212, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	y = 1
	z = e + y
	if b == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	A = av
o:
	if z < A {
		e = z
		goto k
	}
	g = y
	goto b
l:
	K = Fn16794(m, c, d+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < N {
		goto p
	}
	j = 8522785
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = Fn16224(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto r
	}
s:
	t = 1
	l = Fn16254(m, f, j, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto t
	}
	U = Fn15084(m, f, l, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		p = t
		goto g
	}
	Fn16256(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
u:
	p = 0
g:
	i = p
e:
	if i != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8983827, 51, 8474597)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 6, 209, x, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
p:
	j = 8537788
	goto q
v:
	n = Fn16254(m, f, j, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	o = Fn16257(m, n, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn16256(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o == 0 {
		goto x
	}
	ah = Fn15084(m, f, o, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		p = 1
		goto g
	}
	Fn16256(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto u
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != 0 {
		goto v
	}
	goto s
t:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8982970, 517, 8458830)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 210, u, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	goto e
w:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8982970, 543, 8843157)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 6, 210, v, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	goto e
x:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8982970, 549, 8843157)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 524303, w, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = 0
	goto e
n:
	A = -1
	goto o
}
func Fn15362(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cf, b, aJ, y, z, A, r, s, c, C, t, D, E, B, u, d int32
	var F, aK, aL, aM, U, cg, N, O, V, x, P, ch, v, K, L, W int32
	var X, Y, aN, G, ci, aO, w, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, Z, cs, ct, aa, cu, cv, ab, cw, cx, ac, cy, cz, aP, cA int64
	var cB, ad, cC, cD, ae, cE, cF, e, f, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, cG, cH, af, cI, cJ, ag, cK, cL, ah, cM, cN int64
	var ai, cO, cP, a2, cQ, cR, aj, cS, cT, ak, cU, cV, g, h, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, cW, cX, H, al, cY, cZ int64
	var am, c0, c1, an, c2, c3, ao, c4, c5, bf, c6, c7, ap, c8, c9, aq int64
	var da, db, i, j, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var dc, dd, I, ar, de, df, as, dg, dh, at, di, dj, au, dk, dl, bs int64
	var dm, dn, av, do, dp, aw, dq, dr, k, l, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, ax, bG, ay, bH, az, bI, aA, bJ, bK int64
	var bL, aB, bM, aC, bN, n, o, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, ds, dt, J, aD, du, dv, aE, dw, dx, aF, dy, dz, aG int64
	var dA, dB, b0, dC, dD, aH, dE, dF, aI, dG, dH, p, q, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, cd, dR, dS, dT, dU, dV, dW, dX, dY, Q, R, dZ, d0, d1 int64
	var S, T, ce, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	_ = dI
	cf = m.G0
	b = cf - 640
	m.G0 = b
	aJ = 256
	base.MemoryCopy(m, b, l1, aJ)
	y = b + 448
	Fn15344(m, y, b)
	a = m.M
	z = b + aJ
	A = b - -64
	Fn15344(m, z, A)
	a = m.M
	r = b + 576
	cq = *(*int64)(unsafe.Add(a, uint32(z)))
	cr = *(*int64)(unsafe.Add(a, uint32(y)))
	Z = cq + cr
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	cs = *(*int64)(unsafe.Add(a, uint32(z)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aa = cs + ct
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aa
	cu = *(*int64)(unsafe.Add(a, uint32(z)+16))
	cv = *(*int64)(unsafe.Add(a, uint32(y)+16))
	ab = cu + cv
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ab
	cw = *(*int64)(unsafe.Add(a, uint32(z)+24))
	cx = *(*int64)(unsafe.Add(a, uint32(y)+24))
	ac = cw + cx
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ac
	cy = *(*int64)(unsafe.Add(a, uint32(z)+32))
	cz = *(*int64)(unsafe.Add(a, uint32(y)+32))
	aP = cy + cz
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = aP
	cA = *(*int64)(unsafe.Add(a, uint32(z)+40))
	cB = *(*int64)(unsafe.Add(a, uint32(y)+40))
	ad = cA + cB
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(z)+48))
	cD = *(*int64)(unsafe.Add(a, uint32(y)+48))
	ae = cC + cD
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = ae
	cE = *(*int64)(unsafe.Add(a, uint32(z)+56))
	cF = *(*int64)(unsafe.Add(a, uint32(y)+56))
	e = 72057594037927935
	f = 56
	aQ = ab&e + int64(uint64(aa)>>(uint(f)%64))
	aR = ac&e + int64(uint64(ab)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = int64(uint64(aQ)>>(uint(f)%64)) + aR&e
	aS = aa&e + int64(uint64(Z)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aQ&e + int64(uint64(aS)>>(uint(f)%64))
	aT = ae&e + int64(uint64(ad)>>(uint(f)%64))
	aU = cE + cF
	aV = int64(uint64(ae)>>(uint(f)%64)) + aU&e
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = int64(uint64(aT)>>(uint(f)%64)) + aV&e
	aW = int64(uint64(aU) >> (uint(f) % 64))
	aX = Z&e + aW
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aS&e + int64(uint64(aX)>>(uint(f)%64))
	aY = int64(uint64(aV) >> (uint(f) % 64))
	*(*int64)(unsafe.Add(a, uint32(r))) = aY + aX&e
	aZ = aW + aP
	a0 = ad&e + int64(uint64(aZ)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = aT&e + int64(uint64(a0)>>(uint(f)%64))
	a1 = aZ&e + int64(uint64(ac)>>(uint(f)%64)) + aY
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = a0&e + int64(uint64(a1)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = a1&e + int64(uint64(aR)>>(uint(f)%64))
	s = b + 320
	cG = *(*int64)(unsafe.Add(a, uint32(b)))
	cH = *(*int64)(unsafe.Add(a, uint32(A)))
	af = cG + cH
	*(*int64)(unsafe.Add(a, uint32(s))) = af
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	ag = cI + cJ
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ag
	cK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	ah = cK + cL
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ah
	cM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cN = *(*int64)(unsafe.Add(a, uint32(A)+24))
	ai = cM + cN
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ai
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cP = *(*int64)(unsafe.Add(a, uint32(A)+32))
	a2 = cO + cP
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = a2
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cR = *(*int64)(unsafe.Add(a, uint32(A)+40))
	aj = cQ + cR
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = aj
	cS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cT = *(*int64)(unsafe.Add(a, uint32(A)+48))
	ak = cS + cT
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = ak
	cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cV = *(*int64)(unsafe.Add(a, uint32(A)+56))
	g = 72057594037927935
	h = 56
	a3 = ah&g + int64(uint64(ag)>>(uint(h)%64))
	a4 = ai&g + int64(uint64(ah)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = int64(uint64(a3)>>(uint(h)%64)) + a4&g
	a5 = ag&g + int64(uint64(af)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = a3&g + int64(uint64(a5)>>(uint(h)%64))
	a6 = ak&g + int64(uint64(aj)>>(uint(h)%64))
	a7 = cU + cV
	a8 = int64(uint64(ak)>>(uint(h)%64)) + a7&g
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = int64(uint64(a6)>>(uint(h)%64)) + a8&g
	a9 = int64(uint64(a7) >> (uint(h) % 64))
	ba = af&g + a9
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a5&g + int64(uint64(ba)>>(uint(h)%64))
	bb = int64(uint64(a8) >> (uint(h) % 64))
	*(*int64)(unsafe.Add(a, uint32(s))) = bb + ba&g
	bc = a9 + a2
	bd = aj&g + int64(uint64(bc)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = a6&g + int64(uint64(bd)>>(uint(h)%64))
	be = bc&g + int64(uint64(ai)>>(uint(h)%64)) + bb
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = bd&g + int64(uint64(be)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = be&g + int64(uint64(a4)>>(uint(h)%64))
	c = b + 384
	Fn15344(m, c, b+320)
	a = m.M
	C = b + 576
	cW = *(*int64)(unsafe.Add(a, uint32(c)))
	cX = *(*int64)(unsafe.Add(a, uint32(C)))
	H = 144115188075855870
	al = cW - cX + H
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	cY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	am = cY - cZ + H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	c1 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	an = c0 - c1 + H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c3 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	ao = c2 - c3 + H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	c5 = *(*int64)(unsafe.Add(a, uint32(C)+32))
	bf = c4 - c5 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bf
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	c7 = *(*int64)(unsafe.Add(a, uint32(C)+40))
	ap = c6 - c7 + H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	c9 = *(*int64)(unsafe.Add(a, uint32(C)+48))
	aq = c8 - c9 + H
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aq
	da = *(*int64)(unsafe.Add(a, uint32(C)+56))
	db = *(*int64)(unsafe.Add(a, uint32(c)+56))
	i = 72057594037927935
	j = 56
	bg = an&i + int64(uint64(am)>>(uint(j)%64))
	bh = ao&i + int64(uint64(an)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(bg)>>(uint(j)%64)) + bh&i
	bi = am&i + int64(uint64(al)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg&i + int64(uint64(bi)>>(uint(j)%64))
	bj = aq&i + int64(uint64(ap)>>(uint(j)%64))
	bk = db - da + H
	bl = int64(uint64(aq)>>(uint(j)%64)) + bk&i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = int64(uint64(bj)>>(uint(j)%64)) + bl&i
	bm = int64(uint64(bk) >> (uint(j) % 64))
	bn = al&i + bm
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi&i + int64(uint64(bn)>>(uint(j)%64))
	bo = int64(uint64(bl) >> (uint(j) % 64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bo + bn&i
	bp = bm + bf
	bq = ap&i + int64(uint64(bp)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bj&i + int64(uint64(bq)>>(uint(j)%64))
	br = bp&i + int64(uint64(ao)>>(uint(j)%64)) + bo
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bq&i + int64(uint64(br)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = br&i + int64(uint64(bh)>>(uint(j)%64))
	t = b + 320
	D = b + 256
	E = b + 448
	dc = *(*int64)(unsafe.Add(a, uint32(D)))
	dd = *(*int64)(unsafe.Add(a, uint32(E)))
	I = 144115188075855870
	ar = dc - dd + I
	*(*int64)(unsafe.Add(a, uint32(t))) = ar
	de = *(*int64)(unsafe.Add(a, uint32(D)+8))
	df = *(*int64)(unsafe.Add(a, uint32(E)+8))
	as = de - df + I
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = as
	dg = *(*int64)(unsafe.Add(a, uint32(D)+16))
	dh = *(*int64)(unsafe.Add(a, uint32(E)+16))
	at = dg - dh + I
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = at
	di = *(*int64)(unsafe.Add(a, uint32(D)+24))
	dj = *(*int64)(unsafe.Add(a, uint32(E)+24))
	au = di - dj + I
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = au
	dk = *(*int64)(unsafe.Add(a, uint32(D)+32))
	dl = *(*int64)(unsafe.Add(a, uint32(E)+32))
	bs = dk - dl + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = bs
	dm = *(*int64)(unsafe.Add(a, uint32(D)+40))
	dn = *(*int64)(unsafe.Add(a, uint32(E)+40))
	av = dm - dn + I
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = av
	do = *(*int64)(unsafe.Add(a, uint32(D)+48))
	dp = *(*int64)(unsafe.Add(a, uint32(E)+48))
	aw = do - dp + I
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aw
	dq = *(*int64)(unsafe.Add(a, uint32(E)+56))
	dr = *(*int64)(unsafe.Add(a, uint32(D)+56))
	k = 72057594037927935
	l = 56
	bt = at&k + int64(uint64(as)>>(uint(l)%64))
	bu = au&k + int64(uint64(at)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = int64(uint64(bt)>>(uint(l)%64)) + bu&k
	bv = as&k + int64(uint64(ar)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bt&k + int64(uint64(bv)>>(uint(l)%64))
	bw = aw&k + int64(uint64(av)>>(uint(l)%64))
	bx = dr - dq + I
	by = int64(uint64(aw)>>(uint(l)%64)) + bx&k
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = int64(uint64(bw)>>(uint(l)%64)) + by&k
	bz = int64(uint64(bx) >> (uint(l) % 64))
	bA = ar&k + bz
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bv&k + int64(uint64(bA)>>(uint(l)%64))
	bB = int64(uint64(by) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(t))) = bB + bA&k
	bC = bz + bs
	bD = av&k + int64(uint64(bC)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = bw&k + int64(uint64(bD)>>(uint(l)%64))
	bE = bC&k + int64(uint64(au)>>(uint(l)%64)) + bB
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = bD&k + int64(uint64(bE)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = bE&k + int64(uint64(bu)>>(uint(l)%64))
	B = b + 448
	Fn15344(m, B, b+128)
	a = m.M
	u = b + 256
	bF = *(*int64)(unsafe.Add(a, uint32(B)))
	ax = bF + bF
	*(*int64)(unsafe.Add(a, uint32(u))) = ax
	bG = *(*int64)(unsafe.Add(a, uint32(B)+8))
	ay = bG + bG
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ay
	bH = *(*int64)(unsafe.Add(a, uint32(B)+16))
	az = bH + bH
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = az
	bI = *(*int64)(unsafe.Add(a, uint32(B)+24))
	aA = bI + bI
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aA
	bJ = *(*int64)(unsafe.Add(a, uint32(B)+32))
	bK = bJ + bJ
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(B)+40))
	aB = bL + bL
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aB
	bM = *(*int64)(unsafe.Add(a, uint32(B)+48))
	aC = bM + bM
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aC
	bN = *(*int64)(unsafe.Add(a, uint32(B)+56))
	n = 72057594037927935
	o = 56
	bO = az&n + int64(uint64(ay)>>(uint(o)%64))
	bP = aA&n + int64(uint64(az)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = int64(uint64(bO)>>(uint(o)%64)) + bP&n
	bQ = ay&n + int64(uint64(ax)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bO&n + int64(uint64(bQ)>>(uint(o)%64))
	bR = aC&n + int64(uint64(aB)>>(uint(o)%64))
	bS = bN + bN
	bT = int64(uint64(aC)>>(uint(o)%64)) + bS&n
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = int64(uint64(bR)>>(uint(o)%64)) + bT&n
	bU = int64(uint64(bS) >> (uint(o) % 64))
	bV = ax&n + bU
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bQ&n + int64(uint64(bV)>>(uint(o)%64))
	bW = int64(uint64(bT) >> (uint(o) % 64))
	*(*int64)(unsafe.Add(a, uint32(u))) = bW + bV&n
	bX = bU + bK
	bY = aB&n + int64(uint64(bX)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = bR&n + int64(uint64(bY)>>(uint(o)%64))
	bZ = bX&n + int64(uint64(aA)>>(uint(o)%64)) + bW
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = bY&n + int64(uint64(bZ)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = bZ&n + int64(uint64(bP)>>(uint(o)%64))
	d = b + 256
	F = b + 320
	ds = *(*int64)(unsafe.Add(a, uint32(d)))
	dt = *(*int64)(unsafe.Add(a, uint32(F)))
	J = 144115188075855870
	aD = ds - dt + J
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	du = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aE = du - dv + J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	dw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dx = *(*int64)(unsafe.Add(a, uint32(F)+16))
	aF = dw - dx + J
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	dy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(F)+24))
	aG = dy - dz + J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	dA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	dB = *(*int64)(unsafe.Add(a, uint32(F)+32))
	b0 = dA - dB + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b0
	dC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	dD = *(*int64)(unsafe.Add(a, uint32(F)+40))
	aH = dC - dD + J
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
	dE = *(*int64)(unsafe.Add(a, uint32(d)+48))
	dF = *(*int64)(unsafe.Add(a, uint32(F)+48))
	aI = dE - dF + J
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aI
	dG = *(*int64)(unsafe.Add(a, uint32(F)+56))
	dH = *(*int64)(unsafe.Add(a, uint32(d)+56))
	p = 72057594037927935
	q = 56
	b1 = aF&p + int64(uint64(aE)>>(uint(q)%64))
	b2 = aG&p + int64(uint64(aF)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(b1)>>(uint(q)%64)) + b2&p
	b3 = aE&p + int64(uint64(aD)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b1&p + int64(uint64(b3)>>(uint(q)%64))
	b4 = aI&p + int64(uint64(aH)>>(uint(q)%64))
	b5 = dH - dG + J
	b6 = int64(uint64(aI)>>(uint(q)%64)) + b5&p
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(b4)>>(uint(q)%64)) + b6&p
	b7 = int64(uint64(b5) >> (uint(q) % 64))
	b8 = aD&p + b7
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b3&p + int64(uint64(b8)>>(uint(q)%64))
	b9 = int64(uint64(b6) >> (uint(q) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = b9 + b8&p
	ca = b7 + b0
	cb = aH&p + int64(uint64(ca)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = b4&p + int64(uint64(cb)>>(uint(q)%64))
	cc = ca&p + int64(uint64(aG)>>(uint(q)%64)) + b9
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cb&p + int64(uint64(cc)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cc&p + int64(uint64(b2)>>(uint(q)%64))
	aK = b + 256
	aL = b + 384
	Fn15342(m, b+448, aK, aL)
	a = m.M
	aM = b + 320
	U = b + 576
	Fn15342(m, aL, aM, U)
	a = m.M
	Fn15342(m, aM, U, aK)
	a = m.M
	Fn15844(m, U, 64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	N = b + 576
	O = b + 320
	Fn15344(m, N, O)
	a = m.M
	V = b + 512
	dI = Fn15352(m, V, N)
	a = m.M
	Fn15344(m, N, V)
	a = m.M
	Fn15342(m, V, N, O)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dQ
	x = b + 448
	Fn15342(m, b+256, x, O)
	a = m.M
	Fn15342(m, x, b+384, O)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(P)
	cd = 0
	ch = m.G0
	v = ch - 80
	m.G0 = v
	dR = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dY
	Fn15346(m, v+16)
	a = m.M
	K = P
	Q = cd
	R = cd
	L = P
	W = P
c:
	if 7 < uint32(K) {
		X = K
		S = Q
		T = R
		Y = L
		goto b
	}
	if 7 < uint32(L) {
		X = K
		S = Q
		T = R
		Y = L
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(v+16+L<<3)))
	Fn27986(m, v, dZ, 0, K)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	X = K | 56
	S = d0 | Q
	T = d1 | R
	Y = L + 1
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(T)
	ce = 8
	aN = W + 1
	if aN != 56 {
		K = X - 8
		Q = int64(uint64(S) >> (uint(ce) % 64))
		R = S<<56 | int64(uint64(T)>>(uint(ce)%64))
		L = Y
		W = aN
		goto c
	}
	m.G0 = v + 80
	G = b + 256
	ci = m.G0
	aO = -64
	w = ci + aO
	m.G0 = w
	d2 = *(*int64)(unsafe.Add(a, uint32(G)+56))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(G)+48))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w))) = d9
	Fn15346(m, w)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(w)))
	m.G0 = w - aO
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ck = base.I32_wrap_i64(0-ea&1)&128 | cj
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ck)
	Fn15844(m, b+448, 64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15844(m, b+384, 64)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15844(m, b+320, 64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15844(m, b+256, 64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15844(m, b, 256)
	a = m.M
	cp = m.ExcPending
	if cp == 0 {
		m.G0 = b + 640
		return
	}
a:
	return
}
func Fn16679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, p, q, r, h, G, H, j, I, J, K, e, s int32
	var L, t, d, i, N, O, l, k, P, Q, R, f, S, T, U, V int32
	var W, X, Y, Z, g, u, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, v, n, al, am, an, ao, ap, aq, w, ar, as, x, y, z, at int32
	var A, au, av, aw, ax, ay, az, aA, B, C, aB, D, c int32
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	if l1 == o {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = F
g:
	if p <= 0 {
		c = 1
		goto b
	}
	q = l3 + 8
	r = l3 + 4
	h = o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	G = Fn14268(m, l2, 9336908, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto i
	}
	j = 0
	if l1 == j {
		e = j
		goto c
	}
	if h < 0 {
		e = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= h {
		e = j
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	e = K
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L
k:
	if 0 < t {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	au = Fn14268(m, l2, 9296240, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = Fn16751(m, l2, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto o
	}
	az = Fn14245(m, l2, 9355080)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		c = 0
		goto b
	}
	B = 1
	C = h + B
	if l1 == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aB
q:
	if C < D {
		h = C
		goto h
	}
	c = B
b:
	m.G0 = b + 80
	return c
f:
	p = -1
	goto g
a:
	return 0
i:
	c = 0
	goto b
j:
	t = -1
	goto k
l:
	d = 0
	i = d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	N = Fn14268(m, l2, 9336854, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 0
	if l == k {
		f = k
		goto d
	}
	if i < 0 {
		f = k
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P <= i {
		f = k
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+i<<2)))
	f = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	switch S {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
		goto b
	}
u:
	goto m
e:
	y = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	A = at
w:
	if y < A {
		i = y
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = Fn16821(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn16077(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	ad = Fn14268(m, l2, 9295580, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		c = d
		goto b
	}
	af = Fn14043(m, l2, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		c = d
		goto b
	}
	ah = Fn14245(m, l2, 9355080)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		c = d
		goto b
	}
	if g == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = Fn16461(m, aj)
	a = m.M
	v = ak
y:
	if v <= 0 {
		goto e
	}
	n = 0
z:
	al = Fn16822(m, g, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn16967(m, l2, ab, al, l3+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		c = d
		goto b
	}
	ap = Fn14245(m, l2, 9355080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < ap {
		goto A
	}
	c = d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	T = Fn14268(m, l2, 9296750, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		c = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = Fn14043(m, l2, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		c = d
		goto b
	}
	Y = Fn14245(m, l2, 9355080)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		c = d
		goto b
	}
	goto e
x:
	v = 0
	goto y
A:
	w = n + 1
	if g == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = Fn16461(m, ar)
	a = m.M
	x = as
C:
	if x <= w {
		goto e
	}
	n = w
	goto z
B:
	x = 0
	goto C
v:
	A = -1
	goto w
n:
	c = 0
	goto b
o:
	c = 0
	goto b
p:
	D = -1
	goto q
}
func Fn17194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, s, y, z, e, i, b, l, j, k, n, o, I, J, K int32
	var L, A, B, C, N, t, u, O, P, Q, p, c, q, r, g, h int32
	var D, E, R, S, F, T, U, V, W, X, v, Y, Z, aa, ab, ac int32
	var w, ad, G, ae, af, ag, ah, ai, x, aj, d int32
	f = 0
	H = m.G0
	s = H - 16
	m.G0 = s
	if l0 == f {
		d = f
		goto b
	}
	y = 1
	if l1 == 0 {
		d = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		d = y
		goto b
	}
	e = l1
	i = 0
	b = z
	l = f
	j = f
	k = f
	n = f
	o = f
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch I - 107 {
	case 0:
		goto k
	default:
		p = i
		c = l
		q = j
		r = k
		g = n
		h = o
	case 9:
		goto l
	}
d:
	D = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		e = D
		i = p
		b = E
		l = c
		j = q
		k = r
		n = g
		o = h
		goto j
	}
	if c == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R != 5 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	F = 5
	if S&F != F {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 16 {
		goto g
	}
	U = Fn15929(m, c, l0+108, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
g:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8974729, 189, 8530138)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 104, v, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = v
b:
	m.G0 = s + 16
	return d
c:
	p = i
	c = l
	q = j
	r = k
	g = n
	h = o
	goto d
f:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8964196, u, 8612755)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K != 97 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L != 103 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if A != 0 {
		goto m
	}
	if j == 0 {
		p = i
		c = e
		q = e
		r = k
		g = n
		h = o
		goto d
	}
	u = 78
	goto f
k:
	J = Fn27948(m, 8685434, b+1)
	a = m.M
	if J != 0 {
		goto c
	}
	if i == 0 {
		p = e
		c = l
		q = j
		r = k
		g = e
		h = o
		goto d
	}
	u = 46
	goto f
m:
	if A != 108 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B != 101 {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if C != 110 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	t = N
h:
	if t != 0 {
		goto c
	}
	if k == 0 {
		p = i
		c = l
		q = j
		r = e
		g = n
		h = e
		goto d
	}
	u = 69
	goto f
n:
	t = 101 - B
	goto h
o:
	t = 110 - C
	goto h
a:
	return 0
e:
	if h == 0 {
		goto i
	}
	Z = Fn15914(m, h, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8974729, 195, 8530138)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 104, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = w
	goto b
i:
	G = 1
	if g == 0 {
		d = G
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = Fn15914(m, g, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = G
		goto b
	}
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8974729, 200, 8530138)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 104, x, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn17250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, s, y, z, e, i, b, l, j, k, n, o, I, J, K int32
	var L, A, B, C, N, t, u, O, P, Q, p, c, q, r, g, h int32
	var D, E, R, S, F, T, U, V, W, X, v, Y, Z, aa, ab, ac int32
	var ad, w, ae, G, af, ag, ah, ai, aj, x, ak, d int32
	f = 0
	H = m.G0
	s = H - 16
	m.G0 = s
	if l0 == f {
		d = f
		goto b
	}
	y = 1
	if l1 == 0 {
		d = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		d = y
		goto b
	}
	e = l1
	i = 0
	b = z
	l = f
	j = f
	k = f
	n = f
	o = f
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch I - 107 {
	case 0:
		goto k
	default:
		p = i
		c = l
		q = j
		r = k
		g = n
		h = o
	case 9:
		goto l
	}
d:
	D = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		e = D
		i = p
		b = E
		l = c
		j = q
		k = r
		n = g
		o = h
		goto j
	}
	if c == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&1 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 5 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != T {
		goto e
	}
	U = Fn15929(m, c, l0+32, F)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto g
	}
e:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8974678, 168, 8530115)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 104, v, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = v
b:
	m.G0 = s + 16
	return d
c:
	p = i
	c = l
	q = j
	r = k
	g = n
	h = o
	goto d
f:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8964143, u, 8612724)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K != 97 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L != 103 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if A != 0 {
		goto m
	}
	if j == 0 {
		p = i
		c = e
		q = e
		r = k
		g = n
		h = o
		goto d
	}
	u = 78
	goto f
k:
	J = Fn27948(m, 8685434, b+1)
	a = m.M
	if J != 0 {
		goto c
	}
	if i == 0 {
		p = e
		c = l
		q = j
		r = k
		g = e
		h = o
		goto d
	}
	u = 46
	goto f
m:
	if A != 108 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B != 101 {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if C != 110 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	t = N
h:
	if t != 0 {
		goto c
	}
	if k == 0 {
		p = i
		c = l
		q = j
		r = e
		g = n
		h = e
		goto d
	}
	u = 69
	goto f
n:
	t = 101 - B
	goto h
o:
	t = 110 - C
	goto h
a:
	return 0
g:
	if h == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = Fn15914(m, h, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8974678, 174, 8530115)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 104, w, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = w
	goto b
i:
	G = 1
	if g == 0 {
		d = G
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn15914(m, g, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = G
		goto b
	}
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8974678, 179, 8530115)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 104, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn17540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, d, D, E, F, c, f, b, g, h, i, j, q, r, s int32
	var t, u, L, G, H, N, C, O, P, Q, R, S, T, U, V, A int32
	var W, X, Y, v, w, x, y, z, k, l, n, o, p, I, J, Z int32
	var aa, B int32
	e = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	D = 1
	if l1 == e {
		B = D
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		B = D
		goto e
	}
	if l0 == 0 {
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	c = l1
	f = F
	b = E
	g = e
	h = e
	i = e
	j = e
	q = e
	r = e
	s = e
	t = e
	u = e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch L - 110 {
	case 0:
		goto i
	default:
		v = f
		w = g
		x = h
		y = i
		z = j
		k = q
		l = r
		n = s
		o = t
		p = u
	case 2:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
b:
	I = c + 20
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		c = I
		f = v
		b = J
		g = w
		h = x
		i = y
		j = z
		q = k
		r = l
		s = n
		t = o
		u = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	Z = Fn17536(m, l0, d+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	B = Z
e:
	m.G0 = d + 32
	return B
f:
	B = 0
	goto e
c:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	Fn14960(m, 8965235, A, 8612076)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto f
m:
	if j == 0 {
		v = f
		w = g
		x = h
		y = i
		z = c
		k = q
		l = r
		n = s
		o = t
		p = c
		goto b
	}
	A = 417
	goto c
a:
	v = f
	w = g
	x = h
	y = i
	z = j
	k = q
	l = r
	n = s
	o = t
	p = u
	goto b
l:
	V = Fn27948(m, 8507710, b+1)
	a = m.M
	if V == 0 {
		goto m
	}
	goto a
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 108 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q != 115 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if R != 45 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch S - 109 {
	case 0:
		goto n
	default:
		v = f
		w = g
		x = h
		y = i
		z = j
		k = q
		l = r
		n = s
		o = t
		p = u
		goto b
	case 9:
		goto o
	}
j:
	O = Fn27948(m, 8764248, b+1)
	a = m.M
	if O != 0 {
		goto a
	}
	if g == 0 {
		v = f
		w = c
		x = h
		y = i
		z = j
		k = q
		l = c
		n = s
		o = t
		p = u
		goto b
	}
	A = 364
	goto c
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if G != 117 {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H != 109 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = N
g:
	if C != 0 {
		goto a
	}
	if f == 0 {
		v = c
		w = g
		x = h
		y = i
		z = j
		k = c
		l = r
		n = s
		o = t
		p = u
		goto b
	}
	A = 353
	goto c
p:
	C = 117 - G
	goto g
q:
	C = 109 - H
	goto g
o:
	U = Fn27948(m, 8671077, b+5)
	a = m.M
	if U != 0 {
		goto a
	}
	if i == 0 {
		v = f
		w = g
		x = h
		y = c
		z = j
		k = q
		l = r
		n = s
		o = c
		p = u
		goto b
	}
	A = 402
	goto c
n:
	T = Fn27948(m, 8773016, b+5)
	a = m.M
	if T != 0 {
		goto a
	}
	if h == 0 {
		v = f
		w = g
		x = c
		y = i
		z = j
		k = q
		l = r
		n = c
		o = t
		p = u
		goto b
	}
	A = 391
	goto c
d:
	return 0
}
func Fn17899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, u, v, w, x, y, z, A, B, C, D, E, i, c, b int32
	var F, G, g, H, d, j, e, k, l, I, n, J, o, K, p, q int32
	var r, s, f, L, N, O, P, Q, R, S, T, U int32
	h = 0
	if l2 == h {
		c = h
		goto a
	}
	t = Fn27948(m, 8557173, l2)
	a = m.M
	if t == 0 {
		c = 23646272
		goto a
	}
	u = Fn27948(m, 8557127, l2)
	a = m.M
	if u == 0 {
		c = 23646328
		goto a
	}
	v = Fn27948(m, 8771673, l2)
	a = m.M
	if v == 0 {
		c = 23646384
		goto a
	}
	w = Fn27948(m, 8771627, l2)
	a = m.M
	if w == 0 {
		c = 23646440
		goto a
	}
	x = Fn27948(m, 8557392, l2)
	a = m.M
	if x == 0 {
		c = 23646496
		goto a
	}
	y = Fn27948(m, 8557346, l2)
	a = m.M
	if y == 0 {
		c = 23646552
		goto a
	}
	z = Fn27948(m, 8771939, l2)
	a = m.M
	if z == 0 {
		c = 23646608
		goto a
	}
	A = Fn27948(m, 8771893, l2)
	a = m.M
	if A == 0 {
		c = 23646664
		goto a
	}
	B = Fn27948(m, 8557280, l2)
	a = m.M
	if B == 0 {
		c = 23646720
		goto a
	}
	C = Fn27948(m, 8557234, l2)
	a = m.M
	if C == 0 {
		c = 23646776
		goto a
	}
	D = Fn27948(m, 8771795, l2)
	a = m.M
	if D == 0 {
		c = 23646832
		goto a
	}
	E = Fn27948(m, 8771749, l2)
	a = m.M
	if E != 0 {
		goto f
	}
	i = 23646888
g:
	c = i
a:
	if c == 0 {
		goto d
	}
	b = Fn15839(m, 168, 8972980, 102)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	if l1 == 0 {
		goto h
	}
	g = Fn15852(m, l1, 8972980, 107)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	if g != 0 {
		d = g
		goto e
	}
	f = 0
c:
	Fn15841(m, f, 8972980, 25)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15012(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15012(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn15498(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	Fn15844(m, b, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn15841(m, b, 8972980, 130)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	return 0
f:
	i = 0
	goto g
b:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto i
	}
	k = 9171683
j:
	l = Fn15034(m, l0, k, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	if l == 0 {
		f = d
		goto c
	}
	if e == 0 {
		goto k
	}
l:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(e == p)*44 + 23647008
	q = 1
	if j == q {
		goto m
	}
	r = 2
n:
	if e != 0 {
		goto o
	}
	s = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s*36 + 23647104
	return b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = G
	goto e
i:
	k = 9171497
	goto j
k:
	if j != 1 {
		goto q
	}
r:
	o = Fn15496(m, l0, 9128487, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o == 0 {
		f = d
		goto c
	}
	goto l
q:
	n = Fn15034(m, l0, 9193378, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	if n == 0 {
		f = d
		goto c
	}
	goto r
m:
	r = q
	goto n
o:
	s = p
	goto p
}
func Fn19127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, f, x, aC, aD, y, z, A, B, C, D, aE, E, F, G int32
	var e, H int32
	var aF, c, aG, aH, I, aI, J, aJ, K, aK, L, aL, N, aM, O, aN int64
	var j, aO, aP, aQ, k, l, P, Q, R, S, T, U, n, V, W, o int64
	var p, X, Y, Z, aa, q, r, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var s, ak, al, g, t, h, i, am, u, v, an, ao, ap, aq, ar, as int64
	var at, au, av, w, aw, ax, ay, az, aA, aB int64
	b = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d) <= uint32(l3) {
		goto h
	}
	H = 0
i:
	return H
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	f = 0
	if d == f {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x == 0 {
		e = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != aC {
		e = f
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)))
	c = aF << 56
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch aD - 1 {
	case 0:
		O = c
		goto b
	case 1:
		N = c
		goto c
	case 2:
		L = c
		goto d
	case 3:
		K = c
		goto e
	case 4:
		J = c
		goto f
	case 5:
		I = c
		goto g
	case 6:
		goto j
	default:
		j = c
	}
k:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	y = x
	k = aG ^ j
	l = aP
	P = aO
	Q = aQ
l:
	R = k + P
	S = l + Q
	T = S ^ base.I64_rotl(l, int64(13))
	U = R + T
	n = U ^ base.I64_rotl(T, int64(17))
	V = base.I64_rotl(k, int64(16)) ^ R
	W = 32
	o = V + base.I64_rotl(S, W)
	p = base.I64_rotl(V, int64(21)) ^ o
	X = base.I64_rotl(U, W)
	z = y - 1
	if z != 0 {
		y = z
		k = p
		l = n
		P = X
		Q = o
		goto l
	}
	Y = j ^ o
	if d == 16 {
		goto m
	}
	Z = 255
n:
	aa = X ^ Z
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A != 0 {
		goto o
	}
	g = p
	t = n
	h = aa
	i = Y
p:
	*(*int64)(unsafe.Add(a, uint32(l1))) = t ^ i ^ h ^ g
	D = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aE == 8 {
		e = D
		goto a
	}
	am = t ^ 221
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E != 0 {
		goto q
	}
	ay = g
	az = am
	aA = h
	aB = i
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = az ^ aB ^ aA ^ ay
	e = D
a:
	H = e
	goto i
b:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	j = O | aN
	goto k
c:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	O = aM<<8 | N
	goto b
d:
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	N = aL<<16 | L
	goto c
e:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	L = aK<<24 | K
	goto d
f:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	K = aJ<<32 | J
	goto e
g:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	J = aI<<40 | I
	goto f
j:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	I = aH<<48 | c
	goto g
m:
	Z = 238
	goto n
o:
	B = A
	q = p
	r = n
	ab = aa
	ac = Y
s:
	ad = q + ab
	ae = r + ac
	af = ae ^ base.I64_rotl(r, int64(13))
	ag = ad + af
	ah = ag ^ base.I64_rotl(af, int64(17))
	ai = base.I64_rotl(q, int64(16)) ^ ad
	aj = 32
	s = ai + base.I64_rotl(ae, aj)
	ak = base.I64_rotl(ai, int64(21)) ^ s
	al = base.I64_rotl(ag, aj)
	C = B - 1
	if C != 0 {
		B = C
		q = ak
		r = ah
		ab = al
		ac = s
		goto s
	}
	g = ak
	t = ah
	h = al
	i = s
	goto p
q:
	F = E
	u = g
	v = am
	an = h
	ao = i
t:
	ap = u + an
	aq = v + ao
	ar = aq ^ base.I64_rotl(v, int64(13))
	as = ap + ar
	at = as ^ base.I64_rotl(ar, int64(17))
	au = base.I64_rotl(u, int64(16)) ^ ap
	av = 32
	w = au + base.I64_rotl(aq, av)
	aw = base.I64_rotl(au, int64(21)) ^ w
	ax = base.I64_rotl(as, av)
	G = F - 1
	if G != 0 {
		F = G
		u = aw
		v = at
		an = ax
		ao = w
		goto t
	}
	ay = aw
	az = at
	aA = ax
	aB = w
	goto r
}
func Fn19156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, z, s, v, w, p, o, b, c, d, e, f, g, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, h, i int32
	var j, k, l, n, x, y, r, S, T, U, t int32
	var u int64
	q = 0
	z = m.G0
	s = z - 16
	m.G0 = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	v = 1
	if l0 == q {
		t = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		t = v
		goto c
	}
	p = l0
	o = w
	b = 0
	c = q
	d = q
	e = q
	f = q
	g = q
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch A - 99 {
	case 0:
		goto f
	default:
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
	case 13:
		goto g
	case 15:
		goto h
	case 18:
		goto i
	}
a:
	x = p + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		p = x
		o = y
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto e
	}
	t = 1
c:
	m.G0 = s + 16
	return t
b:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	Fn14960(m, 8965027, r, 8610990)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	t = 0
	goto c
i:
	R = Fn27948(m, 8651431, o+1)
	a = m.M
	if R != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	h = b
	i = c
	j = d
	k = e
	l = f
	n = p
	goto a
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if H != 101 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if I != 115 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if J != 101 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if K != 101 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if L != 100 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if N != 95 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	switch O - 114 {
	case 0:
		goto k
	default:
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	case 2:
		goto l
	}
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if C != 114 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if D != 111 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	switch E - 112 {
	case 0:
		goto m
	default:
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	case 6:
		goto n
	}
f:
	B = Fn27948(m, 8607484, o+1)
	a = m.M
	if B != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
		h = p
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	r = 396
	goto b
n:
	G = Fn27948(m, 8824594, o+4)
	a = m.M
	if G != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	h = b
	i = c
	j = p
	k = e
	l = f
	n = g
	goto a
m:
	F = Fn27948(m, 8549528, o+4)
	a = m.M
	if F != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = p
		h = b
		i = p
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	r = 419
	goto b
o:
	r = 430
	goto b
l:
	Q = Fn27948(m, 8715157, o+8)
	a = m.M
	if Q != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	h = b
	i = c
	j = d
	k = e
	l = p
	n = g
	goto a
k:
	P = Fn27948(m, 8501187, o+8)
	a = m.M
	if P != 0 {
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = p
		h = b
		i = c
		j = d
		k = p
		l = f
		n = g
		goto a
	}
	r = 472
	goto b
p:
	r = 483
	goto b
j:
	r = 502
	goto b
d:
	return 0
}
func Fn20368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, w, f, x, y, g, z, A, B, C, D int32
	var E, F, j, G, H, I, d, J, K, L, N, O, h, P, Q, R int32
	var i, S, T, U, V, W, X, e, c, k, Y, Z, aa, ab, l, ac int32
	var n, o, p, q int64
	_ = Q
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	if E != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
e:
	if e != 0 {
		c = e
		goto b
	}
c:
	l = 7
j:
	ac = m.G0
	m.G0 = ac + 32
	return l
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	base.MemoryFill(m, c, k, int32(224))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 66
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ab)
	l = k
	goto j
f:
	W = Fn20059(m, b, 224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = W
	goto e
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	if uint32(t) <= 223 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if f != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if g != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B + 1
	C = Fn20059(m, b, 224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if u == 0 {
		goto n
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if w == 0 {
		goto f
	}
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = v + 1
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = y + 1
	c = f
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = A + 1
	c = g
	goto b
a:
	return 0
i:
	F = *(*int32)(unsafe.Add(a, _consts[79]))
	j = m.T0[F].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(H) <= 223 {
		goto o
	}
p:
	n = *(*int64)(unsafe.Add(a, _consts[81]))
	if n <= 0 {
		goto d
	}
	o = base.I64_extend_i32_s(j)
	p = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	if n-o <= p {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	h = L + O
	*(*int32)(unsafe.Add(a, _consts[82])) = h
	P = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(P) < uint32(h) {
		goto r
	}
s:
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	i = R + 1
	*(*int32)(unsafe.Add(a, _consts[86])) = i
	S = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(i) <= uint32(S) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = i
	c = d
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[80])) = 224
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[83])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[88]))
	if q == 0 {
		goto d
	}
	if p < q-o {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[85])) = h
	goto s
}
func Fn20583(m *base.Module, l0 int32) {
	a := m.M
	var o, c, p, z, e, A, B, f, q, C, r, s, D, g, t, i int32
	var u, E, F, G, H, h, I, J, K, L, N, v, O, P, Q, k int32
	var R, b, j, w, S, T, U, V, x, l, W, n, X, y int32
	var d int64
	_ = F
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = l0 + 136
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if q == 0 {
		goto e
	}
	s = q - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(s)
	D = *(*int32)(unsafe.Add(a, uint32(p+s&255<<2)))
	g = D
f:
	t = f + 2
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	u = i + 7
	E = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if E <= i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i + 1
	H = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = H + i*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(A<<4+B)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	Fn20478(m, l0, 0, I, K, 116)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if N < v+5 {
		goto i
	}
	k = v
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b = R + k*20
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 425201762304
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = d
	w = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + w
	S = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	T = 130
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(T)
	U = 124
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = V + 5
	x = 1
	l = f + x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f - x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	W = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(W)
	if g == j {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(n) {
		goto c
	}
	X = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(p+n<<2))) = g
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		e = y
		goto d
	}
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	g = r
	goto f
g:
	F = Fn20060(m, c, 56, t, u, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto h
	}
b:
	return
i:
	O = Fn20050(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	k = Q
	goto j
}
func Fn20912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, p, q, ao, ap, aq, ar, as, at, r, f, s, au, av int64
	var g, t, u, aw, ax, ay, v, az, aA, aB, aC, w, x, aD, aE int64
	var aF, b, aG, aH, y, z, aI, aJ, A, B, h, C, aK, aL, aM, D int32
	var E, aN, F, G, aO, H, aP, aQ, aR, aS, aT, I, J, aU, aV, aW int32
	var aX, K, aY, L, N, aZ, O, j, P, Q, R, S, T, a0, a1, a2 int32
	var a3, a4, k, a5, U, V, a6, a7, W, a8, X, a9, ba, Y, Z, bb int32
	var bc, aa, ab, i, ac, bd, be, bf, ad, ae, bg, af, ag, bh, ah, bi int32
	var bj, bk, bl, bm, ai, aj, bn, ak, al, bo, am, bp, bq, l, br, bs int32
	var bt, c, bu, bv, bw, bx, by, n, bz, bA, an int32
	var bB, bC float64
	_ = bs
	d = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if aH == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z-10000) < 4294952583 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = z
	B = aI
	h = aJ
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if C&1 == 0 {
		goto j
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(aK)
k:
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(q-213014145600001) <= 18446741926323951614 {
		goto l
	}
	ay = base.I64_div_u_s(q, int64(1000))
	ak = 1900
	v = ay
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = v - 210866760000
	al = Fn27786(m, b, 25709692)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[89]))
	if bo != 0 {
		goto n
	}
	if al != 0 {
		c = al
		goto c
	}
d:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = Fn19921(m, br, 8838333, -1, l, -1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	an = l
o:
	m.G0 = b + 96
	return an
a:
	goto k
j:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aL)
	aM = base.B2i32(h < 3)
	if h < 3 {
		goto p
	}
	D = h
q:
	E = 306001
	aN = base.I32_div_s(D*E+E, int32(10000))
	F = A - aM
	G = 100
	aO = base.I32_div_u_s(F*36525+172251900, G)
	H = (F + 4800) & 65535
	aP = base.I32_div_u_s(H, G)
	aQ = base.I32_div_u_s(H, int32(400))
	o = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(B+aN+aO-aP+aQ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if aR == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = base.I64_extend_i32_s(aS*60000+aT*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bB, float64(1000)), float64(0.5))) + o)
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto a
	}
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	aU = C&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(l0))) = p - base.I64_extend_i32_s(I*60000)
	goto a
g:
	y = 1
	A = 2000
	B = y
	h = y
	goto i
p:
	D = h + 12
	goto q
l:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aV != 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aW == 0 {
		goto r
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	if 464269060800000 <= uint64(r) {
		goto s
	}
	s = base.I64_div_u_s(r+43200000, int64(86400000))
	K = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(s), float64(32044.75)), float64(36524.25)))
	aY = base.I32_div_s(K+48, int32(-4))
	L = base.I32_wrap_i64(s) + K + aY + 1498
	N = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(L), float64(-122.1)), float64(365.25)))
	aZ = base.I32_div_u_s(N&32767*36525, int32(100))
	O = L - aZ
	j = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(O), float64(30.6001)))
	if j < 14 {
		goto t
	}
	P = -13
u:
	Q = P + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(j), float64(30.6001)))
	if 2 < Q {
		goto v
	}
	R = -4715
w:
	S = R + N
	T = 8
x:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b+T))) = S
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if a1 == 0 {
		goto y
	}
z:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(a7)
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = base.I32_rem_s(W, int32(4))
	X = a8 + 2000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a9 != 0 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ba == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(Z-10000) < 4294952583 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Z
	ab = bb
	i = bc
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ac&1 == 0 {
		goto D
	}
B:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	bd = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bd)
E:
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	ax = base.I64_div_s(aw, int64(1000))
	ak = W - X + 1900
	v = ax
	goto m
r:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294969296
	S = 1
	T = 16
	goto x
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aX)
	goto f
t:
	P = -1
	goto u
v:
	R = -4716
	goto w
y:
	Fn20898(m, b)
	a = m.M
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	a4 = a3 & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a4)
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	av = base.I64_rem_s(au+43200000, int64(86400000))
	k = base.I32_wrap_i64(av)
	a5 = base.I32_div_s(k, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	U = 60000
	V = base.I32_div_s(k, U)
	a6 = base.I32_rem_s(base.I32_extend16_s(V), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_div(base.F64_convert_i32_s(k-V*U), float64(1000))
	goto z
b:
	goto E
D:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(be)
	bf = base.B2i32(i < 3)
	if i < 3 {
		goto F
	}
	ad = i
G:
	ae = 306001
	bg = base.I32_div_s(ad*ae+ae, int32(10000))
	af = aa - bf
	ag = 100
	bh = base.I32_div_u_s(af*36525+172251900, ag)
	ah = (af + 4800) & 65535
	bi = base.I32_div_u_s(ah, ag)
	bj = base.I32_div_u_s(ah, int32(400))
	t = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ab+bg+bh-bi+bj+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+32))
	u = base.I64_extend_i32_s(bl*60000+bm*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bC, float64(1000)), float64(0.5))) + t)
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == 0 {
		goto b
	}
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	bn = ac&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(b))) = u - base.I64_extend_i32_s(ai*60000)
	goto b
A:
	Y = 1
	aa = 2000
	ab = Y
	i = Y
	goto C
F:
	ad = i + 12
	goto G
c:
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	w = *(*int64)(unsafe.Add(a, uint32(c)+16))
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(w) + 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak + bv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bw
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	by = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(by)
	aE = base.I64_rem_s(aD, int64(1000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aE), float64(0.001)), base.F64_convert_i32_s(bx))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(n)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	bA = bz & 252
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bA)
	an = n
	goto o
n:
	am = *(*int32)(unsafe.Add(a, _consts[90]))
	if am == 0 {
		goto d
	}
	bp = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	if bp != 0 {
		goto d
	}
	c = b + 48
	goto c
e:
	return 0
}
func Fn21037(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, C, D, o, b, p, E, F, G, d, h, i, q, H, r, e int32
	var s, I, J, K, L, N, O, P, Q, R, S, T, f, t, u, v int32
	var U, g, c, w, x, y, j, z, A, k, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, l, B, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _ = N, P, Z, ab, ak, am
	n = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < n {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	E = Fn20067(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c != 0 {
		goto f
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ar = m.G0
	m.G0 = ar + 32
	return aq
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < h {
		goto h
	}
	u = h
i:
	v = u << 2
	if v != 0 {
		goto j
	}
k:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto e
h:
	i = n
	q = h
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	if r != 0 {
		goto m
	}
	f = q
n:
	t = i + 1
	if t < f {
		i = t
		q = f
		goto l
	}
	u = f
	goto i
m:
	e = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	if I != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = T
	goto n
p:
	J = *(*int32)(unsafe.Add(a, _consts[84]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25702016
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = O - K
	P = 25702052
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = Q - 1
	goto q
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryFill(m, U, int32(0), v)
	goto k
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w - x
	if w <= x {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto g
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < y {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	if ag != 0 {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	j = c + 40
	z = y
	A = 0
x:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto y
	}
	l = z
z:
	B = A + 1
	if B < l {
		j = j + 12
		z = l
		A = B
		goto x
	}
	goto u
y:
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	if V != 0 {
		goto A
	}
B:
	ad = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[ad].(func(*base.Module, int32))(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = af
	goto z
A:
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25702016
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aa - X
	ab = 25702052
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ac - 1
	goto B
v:
	ah = *(*int32)(unsafe.Add(a, _consts[84]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25702016
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = al - ai
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = an - 1
	goto w
}
func Fn21225(m *base.Module, l0 int32) {
	a := m.M
	var c, k, l, e, n, o, v, d, p, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, f, q, r, g, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, h, aj, ak, al, am, an, ao, ap, aq, ar, as, b, s int32
	var i, at, t, au, j, av, aw, ax, ay, az int32
	var aA, u int64
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, O, Q, V, Y, ab, ae, ah, an, ap, ay
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto d
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = Fn21231(m, c, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = Fn21231(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ab = Fn21231(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = Fn21231(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = Fn21231(m, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = 0
	base.MemoryFill(m, l0, s, int32(256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if b == s {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aA {
		goto h
	}
i:
	t = Fn19915(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(av)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	aw = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if t == j {
		goto j
	}
c:
	ay = Fn19916(m, i, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < l {
		goto k
	}
	g = k
l:
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	if J != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[S].(func(*base.Module, int32))(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
k:
	e = 16
	n = l
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(v+e)))
	if d != 0 {
		goto q
	}
	f = n
r:
	q = o + 1
	if q < f {
		e = e + 24
		n = f
		o = q
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto o
	}
	g = r
	goto l
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p != 0 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	if y != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = I
	goto r
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.T0[p].(func(*base.Module, int32))(m, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto t
	}
a:
	return
u:
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = F - 1
	goto v
m:
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = P - L
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = R - 1
	goto n
f:
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	if aj != 0 {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[ar].(func(*base.Module, int32))(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
w:
	ak = *(*int32)(unsafe.Add(a, _consts[84]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25702016
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ao - al
	ap = 25702052
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = aq - 1
	goto x
h:
	Fn19914(m, i, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto i
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ax == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, g, f, aC, h, aD, aE, aF, aG, d, aH, aI, aJ, b, D, E int32
	var F, aK, G, H, I, aL, aM, i, J, K, aN, j, k, L, aO, N int32
	var l, O, aP, P, Q, R, aQ, S, T, U, aR, aS, n, V, W, aT int32
	var o, p, X, aU, Y, q, Z, aa, aV, aW, ab, ac, ad, aX, ae, af int32
	var ag, aY, aZ, r, ah, ai, a0, s, t, aj, a1, ak, u, al, a2, am int32
	var an, ao, a3, ap, aq, ar, a4, a5, v, as, at, a6, w, x, au, a7 int32
	var av, y, aw, ax, a8, a9, ba, bb, bc, bd, z, ay, az, A, be, bf int32
	var bg, B, bh, bi, C, e, bj, bk, bl, aA, bm, bn, bo, bp, bq, br int32
	var c int32
	aB = m.G0
	g = aB - 16
	m.G0 = g
	f = 27
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	h = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 1, 24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto b
	}
	aE = Fn21471(m, l0, 8394622, h, 14705)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[92]))
	d = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 1, 160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	aI = Fn21939(m, l1, 8673079, d, 14706)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = f
		goto b
	}
	b = l0 + 780
	D = 34
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[93]))))
	H = G & D
	I = *(*int32)(unsafe.Add(a, uint32(F+H<<2)))
	if I == E {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = H
	J = I
	K = E
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	if aN == D {
		l = J
		goto c
	}
	j = 0
	k = (i + 1) & G
	L = *(*int32)(unsafe.Add(a, uint32(F+k<<2)))
	if L == j {
		l = j
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+aM))))
	N = K + 1
	if uint32(N&255) <= uint32(aO) {
		i = k
		J = L
		K = N
		goto l
	}
	l = j
c:
	O = l
m:
	if O == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	P = 34
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93]))))
	T = S & P
	U = *(*int32)(unsafe.Add(a, uint32(R+T<<2)))
	if U == Q {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = T
	V = U
	W = Q
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n+aR))))
	if aT == P {
		q = V
		goto e
	}
	o = 0
	p = (n + 1) & S
	X = *(*int32)(unsafe.Add(a, uint32(R+p<<2)))
	if X == o {
		q = o
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+aS))))
	Y = W + 1
	if uint32(Y&255) <= uint32(aU) {
		n = p
		V = X
		W = Y
		goto o
	}
	q = o
e:
	Z = q
p:
	aa = m.T0[aP].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aa
	if aa != 0 {
		goto d
	}
	Fn21940(m, l1, 8673079)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = f
b:
	m.G0 = g + 16
	return c
a:
	return 0
d:
	ab = 35
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[93]))))
	af = ae & ab
	ag = *(*int32)(unsafe.Add(a, uint32(ad+af<<2)))
	if ag == ac {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = af
	ah = ag
	ai = ac
r:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r+aY))))
	if a0 == ab {
		u = ah
		goto f
	}
	s = 0
	t = (r + 1) & ae
	aj = *(*int32)(unsafe.Add(a, uint32(ad+t<<2)))
	if aj == s {
		u = s
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+aZ))))
	ak = ai + 1
	if uint32(ak&255) <= uint32(a1) {
		r = t
		ah = aj
		ai = ak
		goto r
	}
	u = s
f:
	al = u
s:
	if al == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[94]))
	am = 35
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[93]))))
	aq = ap & am
	ar = *(*int32)(unsafe.Add(a, uint32(ao+aq<<2)))
	if ar == an {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aq
	as = ar
	at = an
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+a4))))
	if a6 == am {
		y = as
		goto h
	}
	w = 0
	x = (v + 1) & ap
	au = *(*int32)(unsafe.Add(a, uint32(ao+x<<2)))
	if au == w {
		y = w
		goto h
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+a5))))
	av = at + 1
	if uint32(av&255) <= uint32(a7) {
		v = x
		as = au
		at = av
		goto u
	}
	y = w
h:
	aw = y
v:
	ax = m.T0[a2].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ax
	if ax != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ba = *(*int32)(unsafe.Add(a, _consts[95]))
	m.T0[ba].(func(*base.Module, int32))(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	Fn21940(m, l1, 8673079)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = f
	goto b
k:
	O = 0
	goto m
n:
	Z = 0
	goto p
g:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	z = bd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	ay = Fn27955(m, z)
	a = m.M
	if uint32(ay) < 7 {
		goto i
	}
	az = ay + z
	A = az - 7
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	if be^1887007803|(bf^15717) != 0 {
		goto i
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bg)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[96]))))
	switch bi - 65 {
	case 0:
		goto w
	default:
	case 3:
		goto x
	}
	C = B & -8193
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = C
i:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = -1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1022)))
	*(*uint8)(unsafe.Add(a, uint32(d)+153)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	*(*uint8)(unsafe.Add(a, uint32(d)+154)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bl&8 == e {
		c = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aA != 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, _consts[97]))
	if bo <= 0 {
		c = e
		goto b
	}
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	Fn21459(m, l0, 8959153, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = e
	goto b
q:
	al = 0
	goto s
t:
	aw = 0
	goto v
x:
	C = B | 16384
	goto j
w:
	C = B | 8192
	goto j
y:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bm <= 0 {
		c = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[97]))
	if 0 < bn {
		goto z
	}
	c = e
	goto b
}
func Fn21811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, L, c, d, N, O, y, P, Q, z, j, R, r, f, s, A int32
	var B, e, C, S, T, D, U, k, t, V, W, l, n, h, o, u int32
	var p, E, v, X, Y, i, Z, b, F, aa, G, w, ab, ac, H, ad int32
	var ae, af, ag, ah, ai, x, aj, I, g int32
	var J, K int64
	q = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N == q {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if O&1 == 0 {
		goto g
	}
h:
	l = l3
	n = l4
	h = l2 & 1
	o = q
d:
	u = l
	p = n
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v == E {
		goto e
	}
	if h == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if X != l2 {
		goto e
	}
	G = v + 4
j:
	w = Fn21277(m, G, u, p, c+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ac&8 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if H != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	if af <= 0 {
		goto b
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag + o
	Fn21457(m, l0, 8958879, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	if w != 0 {
		g = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x + aj
	I = p - x
	if I != 0 {
		u = u + x
		p = I
		goto i
	}
m:
	g = 0
c:
	m.G0 = c + 32
	return g
f:
	z = 1
	j = l2 & z
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if R&z != 0 {
		l = l3
		n = l4
		h = j
		o = q
		goto d
	}
	r = l3
	f = l4
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto o
	}
	A = 4096
	if uint32(A) <= uint32(f) {
		goto p
	}
	B = f
q:
	if j != 0 {
		goto r
	}
	e = f
s:
	if uint32(e) < uint32(f) {
		goto t
	}
	C = l2
u:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	D = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, C, r, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto c
	}
	k = f - e
	if k == 0 {
		goto m
	}
	t = r + e
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != 0 {
		l = t
		n = k
		h = j
		o = e
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if W&1 == 0 {
		r = t
		f = k
		goto n
	}
	l = t
	n = k
	h = j
	o = e
	goto d
g:
	y = Fn21812(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Q == 0 {
		goto f
	}
	goto h
a:
	return 0
o:
	g = 23
	goto c
p:
	B = A
	goto q
r:
	e = B
	goto s
t:
	C = l2 & -129
	goto u
e:
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	i = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 1, 40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l2
	b = i + 4
	if h != 0 {
		goto w
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
x:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	G = b
	goto j
v:
	g = 27
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto x
k:
	ad = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ad <= 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < ae {
		goto l
	}
	goto b
	goto b
}
func Fn22247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, W, w, x, o, p, q, r, X, y, z, A, s, t, i int32
	var j, Y, B, Z, C, D, e, aa, ab, ac, ad, E, F, G, u, f int32
	var g, ae, H, af, I, ag, J, K, L, N, O, v, b, c, ah, P int32
	var ai, Q, aj, R, ak, S, al, T, am, U, V, h, k, an, ao, ap int32
	var l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l1 + n
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	switch W - 2 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
d:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l - l1
	goto d
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch ad - 8 {
	case 0:
		goto g
	default:
		goto d
	case 8:
		goto h
	}
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch w - 8 {
	case 0:
		goto i
	default:
		goto d
	case 8:
		goto j
	}
b:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(w)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab != 4 {
		l = e
		goto a
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	l = e
	goto a
j:
	A = l1 + 2
	if l2 != 0 {
		goto k
	}
	s = A
l:
	if l2 != 0 {
		goto m
	}
	t = l1 + 4
n:
	if uint32(d) <= uint32(t) {
		e = s
		goto b
	}
	i = t
	j = s
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	B = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(Z)
	C = j + 2
	D = i + 4
	if uint32(D) < uint32(d) {
		i = D
		j = C
		goto o
	}
	e = C
	goto b
i:
	x = l1 + 1
	if l2 != 0 {
		goto p
	}
	o = x
q:
	if l2 != 0 {
		goto r
	}
	p = l1 + 2
s:
	if uint32(d) <= uint32(p) {
		e = o
		goto b
	}
	q = p
	r = o
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(X)
	y = r + 1
	z = q + 2
	if uint32(z) < uint32(d) {
		q = z
		r = y
		goto t
	}
	e = y
	goto b
p:
	o = l1
	goto q
r:
	p = x
	goto s
k:
	s = l1
	goto l
m:
	t = A
	goto n
c:
	an = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(k)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao != 6 {
		l = h
		goto a
	}
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ap)
	l = h
	goto a
h:
	if l2 != 0 {
		goto u
	}
	L = 6
v:
	N = l1 + L
	O = 48
	if l2 != 0 {
		goto w
	}
	v = 8
x:
	if uint32(n) <= uint32(v) {
		h = N
		k = O
		goto c
	}
	b = l1 + v
	c = N
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	P = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	*(*uint8)(unsafe.Add(a, uint32(c+P))) = uint8(ai)
	Q = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(aj)
	R = 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(ak)
	S = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(al)
	T = 5
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(am)
	U = c + 6
	V = b + 8
	if uint32(V) < uint32(d) {
		b = V
		c = U
		goto y
	}
	h = U
	k = O
	goto c
g:
	if l2 != 0 {
		goto z
	}
	E = 3
A:
	F = l1 + E
	G = 24
	if l2 != 0 {
		goto B
	}
	u = 4
C:
	if uint32(n) <= uint32(u) {
		h = F
		k = G
		goto c
	}
	f = l1 + u
	g = F
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ae)
	H = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	*(*uint8)(unsafe.Add(a, uint32(g+H))) = uint8(af)
	I = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	*(*uint8)(unsafe.Add(a, uint32(g+I))) = uint8(ag)
	J = g + 3
	K = f + 4
	if uint32(K) < uint32(d) {
		f = K
		g = J
		goto D
	}
	h = J
	k = G
	goto c
z:
	E = 0
	goto A
B:
	u = 1
	goto C
u:
	L = 0
	goto v
w:
	v = 2
	goto x
}
func Fn22479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, af, ag, ah, ai, aj, ak, n, o, p, e, q, r, s, t, u int32
	var f, al, E, d, am, F, G, an, ao, ap, aq, ar, v, w, x, y int32
	var g, H, h, i, j, I, z, k, as, J, K, c, at, l, L, N int32
	var au, av, A, O, aw, ax, P, Q, ay, az, aA, aB, aC, aD, R, B int32
	var S, T, U, V, W, X, Y, Z, aa, ab, C, aE, ac, aF, ad, ae int32
	var aG, aH, aI, aJ, aK, D int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		af = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		ag = *(*int32)(unsafe.Add(a, uint32(af&3<<2)+uint32(_consts[100])))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(l1)))
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		n = l2
		o = l3
		p = l4
		e = ag
		q = ak
		for {
			r = n << 2
			s = *(*int32)(unsafe.Add(a, uint32(ah+r)))
			t = *(*int32)(unsafe.Add(a, uint32(r+ai)))
			u = *(*int32)(unsafe.Add(a, uint32(r+aj)))
			f = *(*int32)(unsafe.Add(a, uint32(o)))
			if f&3 != 0 {
				al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
				E = e & 255
				d = 1
				am = int32(*(*uint8)(unsafe.Add(a, uint32(al+(b+int32(uint32(E)>>(uint(d)%32)))))))
				F = 3
				G = b + E
				an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
				ao = int32(*(*uint8)(unsafe.Add(a, uint32(G+an))))
				ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aq = int32(*(*uint8)(unsafe.Add(a, uint32(G+ap))))
				ar = am<<(uint(F)%32)&2016 | ao<<8&63488 | int32(uint32(aq)>>(uint(F)%32))
				*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ar)
				v = s + d
				w = t + d
				x = u + d
				y = f + 2
				g = q - d
			} else {
				v = s
				w = t
				x = u
				y = f
				g = q
			}
			H = int32(uint32(g) >> 1)
			if H != 0 {
				h = v
				i = w
				j = x
				I = H
				z = y
				k = e
				for {
					as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
					J = 255
					K = k & J
					c = 1
					at = int32(*(*uint8)(unsafe.Add(a, uint32(as+(b+int32(uint32(K)>>(uint(c)%32)))))))
					l = 3
					L = 2016
					N = b + K
					au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					av = int32(*(*uint8)(unsafe.Add(a, uint32(N+au))))
					A = 8
					O = 63488
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(N+aw))))
					P = int32(uint32(k)>>(uint(A)%32)) & J
					Q = b + P
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
					az = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ay))))
					aA = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
					aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+(b+int32(uint32(P)>>(uint(c)%32)))))))
					aC = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
					aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aC))))
					R = 16
					*(*int32)(unsafe.Add(a, uint32(z))) = at<<(uint(l)%32)&L | av<<(uint(A)%32)&O | int32(uint32(ax)>>(uint(l)%32)) | (az<<(uint(A)%32)&O|aB<<(uint(l)%32)&L|int32(uint32(aD)>>(uint(l)%32)))<<(uint(R)%32)
					B = 2
					S = h + B
					T = i + B
					U = j + B
					V = z + 4
					W = base.I32_rotl(k, R)
					X = I - c
					if X != 0 {
						h = S
						i = T
						j = U
						I = X
						z = V
						k = W
						continue
					}
					break
					break
				}
				Y = S
				Z = T
				aa = U
				ab = V
				C = W
			} else {
				Y = v
				Z = w
				aa = x
				ab = y
				C = e
			}
			if g&1 != 0 {
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
				ac = C & 255
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+(b+int32(uint32(ac)>>1))))))
				ad = 3
				ae = b + ac
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aG))))
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aI))))
				aK = aF<<(uint(ad)%32)&2016 | aH<<8&63488 | int32(uint32(aJ)>>(uint(ad)%32))
				*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aK)
			} else {
			}
			D = 1
			if uint32(D) < uint32(p) {
				n = n + D
				o = o + 4
				p = p - D
				e = C
				q = g
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22727(m *base.Module, l0 int32) {
	a := m.M
	var z, c, A, j, B, C, ah, ai, aj, ak, al, am, D, E, F, k int32
	var G, H, f, I, an, J, ao, ap, K, g, d, l, n, L, N, O int32
	var o, P, aq, Q, R, ar, S, p, T, U, as, V, b, W, h, X int32
	var at, Y, Z, i, e, q, r, aa, ab, ac, s, ad, au, ae, t, u int32
	var v, w, x, av, aw, y, ax, af, ag, ay int32
	z = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = 1
	B = base.B2i32(A == j)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if A == j {
		C = 766
	} else {
		C = 256
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, C, ah)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if am <= 0 {
	} else {
		D = c + 36
		E = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if B == 0 {
			F = E
			k = z
			for {
				G = 2
				H = k << (uint(G) % 32)
				f = *(*int32)(unsafe.Add(a, uint32(D+H)))
				I = f<<1 - G
				an = base.I32_div_s(f+254, I)
				J = base.I32_div_s(F, f)
				ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
				ap = *(*int32)(unsafe.Add(a, uint32(ao+H)))
				K = 0
				g = K
				d = K
				l = an
				for {
					if l < d {
						n = f + 764 + g*510
						L = g
						for {
							N = L + 1
							O = base.I32_div_s(n, I)
							if O < d {
								n = n + 510
								L = N
								continue
							}
							break
							break
						}
						o = N
						P = O
					} else {
						o = g
						P = l
					}
					aq = o * J
					*(*uint8)(unsafe.Add(a, uint32(d+ap))) = uint8(aq)
					Q = d + 1
					if Q != 256 {
						g = o
						d = Q
						l = P
						continue
					}
					break
					break
				}
				R = k + 1
				ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
				if R < ar {
					F = J
					k = R
					continue
				}
				break
				break
			}
		} else {
			S = E
			p = z
			for {
				T = 2
				U = p << (uint(T) % 32)
				as = *(*int32)(unsafe.Add(a, uint32(c)+28))
				V = U + as
				b = *(*int32)(unsafe.Add(a, uint32(V)))
				W = b + 255
				*(*int32)(unsafe.Add(a, uint32(V))) = W
				h = *(*int32)(unsafe.Add(a, uint32(U+D)))
				X = h<<1 - T
				at = base.I32_div_s(h+254, X)
				Y = base.I32_div_s(S, h)
				Z = 0
				i = Z
				e = Z
				q = at
				for {
					if q < e {
						r = h + 764 + i*510
						aa = i
						for {
							ab = aa + 1
							ac = base.I32_div_s(r, X)
							if ac < e {
								r = r + 510
								aa = ab
								continue
							}
							break
							break
						}
						s = ab
						ad = ac
					} else {
						s = i
						ad = q
					}
					au = s * Y
					*(*uint8)(unsafe.Add(a, uint32(e+W))) = uint8(au)
					ae = e + 1
					if ae != 256 {
						i = s
						e = ae
						q = ad
						continue
					}
					break
					break
				}
				t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+255)))
				u = 0
				v = 255
				for {
					w = v + b
					*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(t)
					x = u + b
					av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+510)))
					*(*uint8)(unsafe.Add(a, uint32(x+511))) = uint8(av)
					*(*uint8)(unsafe.Add(a, uint32(w-2))) = uint8(t)
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+510)))
					*(*uint8)(unsafe.Add(a, uint32(x+512))) = uint8(aw)
					y = 3
					*(*uint8)(unsafe.Add(a, uint32(w-y))) = uint8(t)
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+510)))
					*(*uint8)(unsafe.Add(a, uint32(x+513))) = uint8(ax)
					af = v - y
					if af != 0 {
						u = u + y
						v = af
						continue
					}
					break
					break
				}
				ag = p + 1
				ay = *(*int32)(unsafe.Add(a, uint32(l0)+120))
				if ag < ay {
					S = Y
					p = ag
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22734(m *base.Module, l0 int32) {
	a := m.M
	var B, e, C, j, D, E, al, am, an, k, ao, l, F, G, H, n int32
	var I, J, f, K, ap, L, aq, N, g, o, c, p, O, P, Q, q int32
	var R, S, ar, T, U, V, r, W, X, Y, b, Z, h, aa, as, ab int32
	var ac, i, s, d, t, ad, ae, af, u, ag, ah, at, ai, v, w, x int32
	var y, z, au, av, A, aw, aj, ak int32
	B = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = 1
	D = base.B2i32(C == j)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	if C == j {
		E = 12286
	} else {
		E = 4096
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	k = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, E, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if l <= 0 {
	} else {
		F = e + 36
		G = *(*int32)(unsafe.Add(a, uint32(e)+24))
		if D == 0 {
			H = G
			n = B
			for {
				I = 2
				J = n << (uint(I) % 32)
				f = *(*int32)(unsafe.Add(a, uint32(F+J)))
				K = f<<1 - I
				ap = base.I32_div_s(f+4094, K)
				L = base.I32_div_s(H, f)
				aq = *(*int32)(unsafe.Add(a, uint32(J+k)))
				N = 0
				g = N
				o = ap
				c = N
				for {
					if o < c {
						p = f + 12284 + g*8190
						O = g
						for {
							P = O + 1
							Q = base.I32_div_s(p, K)
							if Q < c {
								p = p + 8190
								O = P
								continue
							}
							break
							break
						}
						q = P
						R = Q
					} else {
						q = g
						R = o
					}
					S = 1
					ar = q * L
					*(*uint16)(unsafe.Add(a, uint32(aq+c<<(uint(S)%32)))) = uint16(ar)
					T = c + S
					if T != 4096 {
						g = q
						o = R
						c = T
						continue
					}
					break
					break
				}
				U = n + 1
				if U != l {
					H = L
					n = U
					continue
				}
				break
				break
			}
		} else {
			V = G
			r = B
			for {
				W = 2
				X = r << (uint(W) % 32)
				Y = k + X
				b = *(*int32)(unsafe.Add(a, uint32(Y)))
				Z = b + 8190
				*(*int32)(unsafe.Add(a, uint32(Y))) = Z
				h = *(*int32)(unsafe.Add(a, uint32(X+F)))
				aa = h<<1 - W
				as = base.I32_div_s(h+4094, aa)
				ab = base.I32_div_s(V, h)
				ac = 0
				i = ac
				s = as
				d = ac
				for {
					if s < d {
						t = h + 12284 + i*8190
						ad = i
						for {
							ae = ad + 1
							af = base.I32_div_s(t, aa)
							if af < d {
								t = t + 8190
								ad = ae
								continue
							}
							break
							break
						}
						u = ae
						ag = af
					} else {
						u = i
						ag = s
					}
					ah = 1
					at = u * ab
					*(*uint16)(unsafe.Add(a, uint32(Z+d<<(uint(ah)%32)))) = uint16(at)
					ai = d + ah
					if ai != 4096 {
						i = u
						s = ag
						d = ai
						continue
					}
					break
					break
				}
				v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))))
				w = 0
				x = 8190
				for {
					y = x + b
					*(*uint16)(unsafe.Add(a, uint32(y-2))) = uint16(v)
					z = w + b
					au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[103]))) = uint16(au)
					*(*uint16)(unsafe.Add(a, uint32(y-4))) = uint16(v)
					av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[104]))) = uint16(av)
					A = 6
					*(*uint16)(unsafe.Add(a, uint32(y-A))) = uint16(v)
					aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = uint16(aw)
					aj = x - A
					if aj != 0 {
						w = w + A
						x = aj
						continue
					}
					break
					break
				}
				ak = r + 1
				if ak != l {
					V = ab
					r = ak
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn23407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, as, e, at, au, av, aw, ax, ay, az, aA, b, h, aB, t, aC int32
	var aD, aE, aF, aG, k, u, Q, aH, R, aI, S, v, T, U, w, aJ int32
	var V, x, H, W, aK, X, Y, Z, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var g, o, I, aT, aa, p, ab, J, aU, aV, y, aW, K, aX, aY, q int32
	var z, ac, L, ad, aZ, ae, a0, a1, af, N, r, a2, a3, a4, a5, a6 int32
	var s, a7, d, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, c, i, bi int32
	var A, bj, bk, bl, bm, bn, l, B, ag, bo, ah, bp, ai, C, aj, ak int32
	var D, bq, al, E, O, am, br, an, ao, ap, bs, bt, bu, bv, bw, bx int32
	var by, bz, aq, f, j, F, bA, bB, bC, bD, bE, n, G, ar, bF, bG int32
	var bH, bI, bJ, bK int32
	_, _, _, _, _, _ = aL, aN, bs, bu, bG, bI
	P = 0
	as = m.G0
	e = as - 112
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 3 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, e+16, l2, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aS {
		goto b
	}
	g = P
q:
	o = e + 16
	I = 0
	if g < I {
		N = I
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT <= g {
		N = I
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa != 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aW+g<<2)))
	if 0 <= K {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = y
	z = aY + K&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(e+104))) = z
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ac != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+g<<2)))
	af = a1
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = af
	N = 1
i:
	if N == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+104))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 == 50 {
		goto v
	}
w:
	a4 = Fn27948(m, r, 8884055)
	a = m.M
	if a4 == 0 {
		s = l0 + 196
		goto d
	}
	a5 = Fn27948(m, r, 8834947)
	a = m.M
	if a5 == 0 {
		s = l0 + 132
		goto d
	}
	a6 = Fn27948(m, r, 8450371)
	a = m.M
	if a6 != 0 {
		goto x
	}
	s = l0 + 68
d:
	a7 = m.G0
	d = a7 - 144
	m.G0 = d
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if 31 < uint32(a8) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+140, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = by
	aq = 8
	f = d + aq
	j = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	F = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if F == 0 {
		goto z
	}
	if j < -1 {
		goto f
	}
	if 0&base.B2i32(j == -1) != 0 {
		goto f
	}
	if j == -1 {
		goto A
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(F+j<<1))))
	if bB != 0 {
		goto f
	}
	n = j
	G = 8
j:
	if n <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	ar = G | -32
C:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n + 1
k:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bF
	bG = Fn26655(m, s, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn26647(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	m.G0 = d + 144
x:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bK <= 0 {
		g = g + 1
		goto q
	}
b:
	m.G0 = e + 112
	return
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+16, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = az
	b = e + 40
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(e+108)))
	if t == 0 {
		goto D
	}
	if h < -1 {
		goto g
	}
	if 0&base.B2i32(h == -1) != 0 {
		goto g
	}
	if h == -1 {
		goto E
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t+h<<1))))
	if aD != 0 {
		goto g
	}
	k = h
	u = 8
l:
	if k <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	Q = u | -32
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
m:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	R = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if S < R {
		goto H
	}
	v = S >> 5
I:
	T = v & (v >> 31)
	U = Fn26675(m, b, 23903056, R, 12, T, v-T)
	a = m.M
	if 0 <= U {
		goto J
	}
K:
	aN = Fn26647(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aC)
	goto m
E:
	if h != -1 {
		k = h
		u = 8
		goto l
	}
	aF = Fn26892(m, t)
	a = m.M
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	k = aF
	u = aG
	goto l
g:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto m
F:
	Q = u&31 | k<<5
	goto G
H:
	v = aI
	goto I
J:
	w = U + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if V < 0 {
		goto L
	}
	x = V >> 5
M:
	if w < x {
		goto N
	}
	H = x
O:
	W = Fn26676(m, b, 47, H, x-H)
	a = m.M
	if W < 0 {
		goto P
	}
	Z = W
Q:
	aL = Fn26670(m, b, w, Z-w, l0+260, 25)
	a = m.M
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(aM)
	goto K
L:
	x = aJ
	goto M
N:
	H = w
	goto O
P:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X < 0 {
		goto R
	}
	Y = X >> 5
S:
	Z = Y
	goto Q
R:
	Y = aK
	goto S
r:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aa+g<<1))))
	if !(J < ab) {
		aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
		q = p
		z = aV + J - ab
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	z = aU + J
	goto c
s:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = y
	z = aX + K
	goto c
t:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ac+g<<1))))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ad <= L {
		goto T
	}
	ae = L
U:
	af = ae | 1610612736
	goto u
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ae = aZ + (L - ad)
	goto U
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if a3 == 0 {
		s = l0 + 4
		goto d
	}
	goto w
y:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if bd != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+8, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bg
	c = d + 72
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if A == 0 {
		goto V
	}
	if i < -1 {
		goto h
	}
	if 0&base.B2i32(i == -1) != 0 {
		goto h
	}
	if i == -1 {
		goto W
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+i<<1))))
	if bk != 0 {
		goto h
	}
	l = i
	B = 8
n:
	if l <= 1023 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ag = B | -32
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
o:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	ah = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ai < ah {
		goto Z
	}
	C = ai >> 5
aa:
	aj = C & (C >> 31)
	ak = Fn26675(m, c, 23903056, ah, 12, aj, C-aj)
	a = m.M
	if 0 <= ak {
		goto ab
	}
ac:
	bu = Fn26647(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
V:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bj)
	goto o
W:
	if i != -1 {
		l = i
		B = 8
		goto n
	}
	bm = Fn26892(m, A)
	a = m.M
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = bm
	B = bn
	goto n
h:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
X:
	ag = B&31 | l<<5
	goto Y
Z:
	C = bp
	goto aa
ab:
	D = ak + 12
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if al < 0 {
		goto ad
	}
	E = al >> 5
ae:
	if D < E {
		goto af
	}
	O = E
ag:
	am = Fn26676(m, c, 47, O, E-O)
	a = m.M
	if am < 0 {
		goto ah
	}
	ap = am
ai:
	bs = Fn26670(m, c, D, ap-D, l0+260, 25)
	a = m.M
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(bt)
	goto ac
ad:
	E = bq
	goto ae
af:
	O = D
	goto ag
ah:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if an < 0 {
		goto aj
	}
	ao = an >> 5
ak:
	ap = ao
	goto ai
aj:
	ao = br
	goto ak
z:
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bA)
	goto k
A:
	if j != -1 {
		n = j
		G = 8
		goto j
	}
	bD = Fn26892(m, F)
	a = m.M
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	n = bD
	G = bE
	goto j
f:
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto k
B:
	ar = G&31 | n<<5
	goto C
}
func Fn24044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, aD, b, x, aE, e, aF, l, aG, aH, V, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, W, aQ, X, Y, y, n, aR, aS, Z, aT, aa, ab, z int32
	var q, ac, A, ad, ae, aU, af, ag, aV, ah, r, B, ai, aj, aW, c int32
	var aX, C, aY, aZ, a0, a1, a2, a3, D, a4, a5, a6, ak, a7, k, a8 int32
	var E, al, F, am, G, an, H, ao, I, ap, aq, J, ar, K, as, at int32
	var f, g, i, o, a9, L, s, t, N, au, O, av, aw, P, u, v int32
	var Q, ax, ay, az, R, w, S, aA, T, aB, aC, U, h, j, ba, bb int32
	var bc, bd, d, be, bf, bg, bh, bi int32
	_, _, _, _ = aO, aR, a5, be
	p = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	x = Fn26805(m, p, 23919536, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = Fn26792(m, x, 23919536, 0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = Fn26792(m, e, l0, 0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	V = Fn26794(m, l, 23919508, b+76, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ <= 0 {
		goto n
	}
	Fn26629(m, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
o:
	aO = Fn26792(m, l, 23919513, e, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = -1
	if l1 == 0 {
		y = W
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aQ {
		y = W
		goto e
	}
	if e == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if X&-268435456 != 1879048192 {
		goto q
	}
	Y = 4
	y = X << (uint(Y) % 32) >> (uint(Y) % 32)
e:
	n = y
f:
	aR = Fn26792(m, l, 23919519, e, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = -1
	if l1 == 0 {
		z = Z
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aT {
		z = Z
		goto g
	}
	if e == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if aa&-268435456 != 1879048192 {
		goto s
	}
	ab = 4
	z = aa << (uint(ab) % 32) >> (uint(ab) % 32)
g:
	q = z
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto t
	}
	if n <= 1 {
		goto u
	}
	if q == 1 {
		goto i
	}
	A = b + 8
	ad = 0
	ae = 2147483647
	aU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if af&2 != 0 {
		goto v
	}
	ag = aU
w:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ah = base.I32_extend16_s(af)
	if ah < 0 {
		goto x
	}
	r = ah >> 5
y:
	if ad < r {
		goto z
	}
	B = r
A:
	ai = r - B
	if ae < ai {
		goto B
	}
	aj = ai
C:
	aW = Fn26901(m, ag+B<<1, aj)
	a = m.M
	if aW == n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = p
b:
	be = Fn26647(m, b+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l != 0 {
		goto D
	}
E:
	if e != 0 {
		goto F
	}
G:
	if x != 0 {
		goto H
	}
j:
	m.G0 = b + 80
	return d
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn26639(m, b+8, 1, b+72, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	n = -1
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	n = -1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	q = -1
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	q = -1
	goto h
t:
	if ac == 7 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	d = p
	goto b
k:
	d = 0
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto k
i:
	c = Fn25405(m, 84)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	Fn24041(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	a5 = Fn26641(m, c+4, b+8, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(q == 1))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 <= ak {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[bc].(func(*base.Module, int32))(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto k
v:
	ag = b + 14
	goto w
x:
	r = aV
	goto y
z:
	B = ad
	goto A
B:
	aj = ae
	goto C
I:
	C = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < aY {
		d = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	d = C
	goto b
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	D = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < a4 {
		d = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	d = D
	goto b
K:
	k = c + 73
	if l0 == 0 {
		goto L
	}
	E = 8
	if (k^l0)&3 != 0 {
		goto M
	}
	if l0&3 == 0 {
		goto N
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	if al == 0 {
		goto O
	}
	F = c + 74
	am = 7
	G = l0 + 1
	if G&3 == 0 {
		goto P
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(an)
	if an == 0 {
		h = am
		j = F
		goto c
	}
	H = c + 75
	ao = 6
	I = l0 + 2
	if I&3 == 0 {
		goto Q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ap)
	if ap == 0 {
		h = ao
		j = H
		goto c
	}
	aq = 3
	J = c + 76
	ar = 5
	K = l0 + aq
	if K&aq == 0 {
		goto R
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(as)
	if as == 0 {
		h = ar
		j = J
		goto c
	}
	at = 4
	f = at
	g = c + 77
	i = l0 + at
	o = 1
d:
	if o == 0 {
		U = g
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a9 == 0 {
		goto S
	}
	if uint32(f) < 4 {
		u = f
		v = g
		Q = i
		goto m
	}
	L = f
	s = g
	t = i
T:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	au = -2139062144
	if (16843008-N|N)&au != au {
		ax = L
		ay = s
		az = t
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	O = 4
	av = s + O
	aw = t + O
	P = L - O
	if 3 < uint32(P) {
		L = P
		s = av
		t = aw
		goto T
	}
	u = P
	v = av
	Q = aw
m:
	if u == 0 {
		U = v
		goto l
	}
	ax = u
	ay = v
	az = Q
U:
	R = ax
	w = ay
	S = az
V:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aA)
	if aA == 0 {
		goto W
	}
	T = 1
	aB = w + T
	aC = R - T
	if aC != 0 {
		R = aC
		w = aB
		S = S + T
		goto V
	}
	U = aB
l:
	h = 0
	j = U
c:
	if h != 0 {
		goto X
	}
Y:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(ba)
	d = c
	goto b
L:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a8)
	d = c
	goto b
M:
	u = E
	v = k
	Q = l0
	goto m
N:
	f = E
	g = k
	i = l0
	o = 1
	goto d
O:
	h = E
	j = k
	goto c
P:
	f = am
	g = F
	i = G
	o = 1
	goto d
Q:
	f = ao
	g = H
	i = I
	o = 1
	goto d
R:
	f = ar
	g = J
	i = K
	o = 1
	goto d
S:
	h = f
	j = g
	goto c
W:
	h = R
	j = w
	goto c
X:
	base.MemoryFill(m, j, int32(0), h)
	goto Y
D:
	Fn26767(m, l)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
F:
	Fn26767(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
H:
	Fn26767(m, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn26142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, c, e, d, x, y, z, A, h, B, C, D, E, l, F int32
	var G, H, I, n, J, p, K, q, L, o, N, O, j, P, Q, i int32
	var r, R, S, T, f, U, V, W, X, g, Y, Z, k, s, t, aa int32
	var u, v, ab int32
	w = m.G0
	b = w - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+99)))
	switch x - 99 {
	case 0:
		goto c
	default:
		i = b + 8
	case 7:
		goto d
	case 8:
		goto e
	}
a:
	r = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R <= 0 {
		goto f
	}
b:
	m.G0 = b + 16
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	*(*uint8)(unsafe.Add(a, uint32(f)+61)) = uint8(p)
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	Fn26165(m, l0, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*uint8)(unsafe.Add(a, uint32(g)+61)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z != 15 {
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(g)+63)))
	if 0 < k {
		goto i
	}
	u = g
	v = k
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(v)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+63)) = uint8(ab)
	goto b
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if K != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if p&255 == 1 {
		goto k
	}
	if q == 0 {
		goto l
	}
	j = b + 8
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Q)
	i = j + 2
	goto a
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	if G != 0 {
		goto n
	}
	n = b + 8
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
	i = n + 1
	goto a
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	if y == 1 {
		goto p
	}
	h = b + 8
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	switch B {
	case 0, 3:
		l = h
		goto r
	default:
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(C)
	D = 27
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	E = 16936
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(E)
	l = h + 3
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	i = l + 1
	goto a
p:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(z)
	A = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(A)
	h = b + 9
	goto q
n:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(H)
	I = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(I)
	n = b + 9
	goto o
k:
	if q != 0 {
		goto s
	}
	o = b + 8
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(N)
	i = o + 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	L = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	o = b + 9
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	O = 14
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	j = b + 9
	goto m
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn26168(m, S, r, i-r, l0+16, T, l0+24, l1, l2)
	a = m.M
	goto b
h:
	return
i:
	if k != 0 {
		goto u
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+63)))
	u = t
	v = aa
	goto j
u:
	s = 76
	base.MemoryCopy(m, c+s, g+s, k)
	goto v
}
func Fn26894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, l, t, E, e, u, n, v, b, o, g, w, x, p, h, F int32
	var y, q, z, G, i, A, B, c, j, H, k, C, I, r, D, d int32
	var J, K, f int32
	s = 0
	if l2 == s {
		goto e
	}
	if l3 < -1 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	if l1 < -1 {
		goto h
	}
	if l3 < 0 {
		goto i
	}
	e = l3
j:
	if e == 0 {
		goto k
	}
	u = 1
	n = e << (uint(u) % 32)
	v = n - 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l2+v))))
	o = e - u
	if o != 0 {
		goto c
	}
	if b&-2048 == 55296 {
		goto c
	}
	if l1 < 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	h = l1 << 1
n:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0-2+h))))
	if F == b {
		goto o
	}
	y = h - 2
	if y != 0 {
		h = y
		goto n
	}
	return 0
e:
	return l0
f:
	return l0
g:
	return 0
h:
	return 0
i:
	l = s
p:
	t = l + 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2+l))))
	if E != 0 {
		l = t
		goto p
	}
	e = (t - 2) >> 1
	goto j
k:
	return l0
a:
	return f
o:
	f = l0 + h - 2
	goto a
c:
	if l1 < 0 {
		goto q
	}
	i = l1
r:
	if i < e {
		goto s
	}
	if i == o {
		goto t
	}
	A = 1
	B = l0 + i<<(uint(A)%32)
	c = B
u:
	j = c - 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if H != b {
		goto b
	}
	if v != 0 {
		goto v
	}
	D = b
	d = j
w:
	if l0 == d {
		goto d
	}
	if D&64512 != 56320 {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d-2))))
	if J&64512 == 55296 {
		goto b
	}
d:
	if c == B {
		f = d
		goto a
	}
	if b&64512 != 55296 {
		f = d
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if K&64512 != 56320 {
		f = d
		goto a
	}
b:
	if j != l0+o<<(uint(A)%32) {
		c = j
		goto u
	}
	return 0
l:
	g = l0
	w = 0
x:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if x == b {
		goto y
	}
	p = w
z:
	if x != 0 {
		g = g + 2
		w = p
		goto x
	}
	f = p
	goto a
y:
	p = g
	goto z
m:
	return 0
q:
	q = 0
A:
	z = q + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if G != 0 {
		q = z
		goto A
	}
	i = (z - 2) >> 1
	goto r
s:
	return 0
t:
	return 0
v:
	k = 0
B:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+k-4))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(k+(l2+n-4)))))
	if C != I {
		goto b
	}
	r = k - 2
	if 2-n != r {
		k = r
		goto B
	}
	D = C
	d = c + r - 2
	goto w
}
func Fn26914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, I, J, K, L, N, O, b, o, p, P, Q, R, S, T int32
	var q, r, U, s, t, u, e, V, W, X, Y, Z, aa, ab, f, v int32
	var ac, w, g, x, y, z, A, ad, ae, af, ag, ah, c, B, ai, C int32
	var aj, ak, al, am, an, ao, h, i, D, j, ap, aq, ar, as, at, au int32
	var av, k, E, aw, F, G, H, d int32
	var ax, ay, az, aA, aB, aC int64
	if 0 < l1 {
		goto e
	}
	if 0 <= l1 {
		d = 1
		goto b
	}
	y = l1
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z <= 0 {
		goto g
	}
	c = z
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B+c<<1-2))))
	if ai&63488 != 55296 {
		goto i
	}
	if c <= 0 {
		goto j
	}
	h = c
	i = B
k:
	D = 1
	j = h - D
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<(uint(D)%32)))))
	if ap&64512 != 56320 {
		goto c
	}
	if h <= 1 {
		goto l
	}
	k = j
	E = i
m:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(E+k<<1-2))))
	if aw&64512 != 55296 {
		goto c
	}
	F = k
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F - 1
c:
	G = 1
	H = y + G
	if H != 0 {
		y = H
		goto f
	}
	d = G
b:
	return d
e:
	l = l1 + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I <= n {
		goto p
	}
	b = n
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o+b<<1))))
	if p&63488 == 55296 {
		goto r
	}
	w = b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w + 1
d:
	g = 1
	x = l - g
	if g < x {
		l = x
		goto o
	}
	d = g
	goto b
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	L = m.T0[K].(func(*base.Module, int32, int64, int32) int32)(m, l0, ax, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = O
	goto q
a:
	return 0
t:
	return 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P <= b {
		goto u
	}
	s = b
	t = p
	u = o
v:
	e = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	if t&64512 != 55296 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if V <= e {
		goto w
	}
	f = e
	v = u
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v+f<<1))))
	if ac&64512 != 56320 {
		goto d
	}
	w = f
	goto s
u:
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.T0[R].(func(*base.Module, int32, int64, int32) int32)(m, l0, ay, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		U = int32(*(*uint16)(unsafe.Add(a, uint32(q+r<<1))))
		s = r
		t = U
		u = q
		goto v
	}
	return 0
w:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	Y = m.T0[X].(func(*base.Module, int32, int64, int32) int32)(m, l0, az, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = ab
	v = aa
	goto x
g:
	A = 0
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	af = m.T0[ae].(func(*base.Module, int32, int64, int32) int32)(m, l0, aA, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		d = A
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = ah
	goto h
i:
	F = c
	goto n
j:
	C = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	al = m.T0[ak].(func(*base.Module, int32, int64, int32) int32)(m, l0, aB, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		d = C
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = ao
	i = an
	goto k
l:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	as = m.T0[ar].(func(*base.Module, int32, int64, int32) int32)(m, l0, aC, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = av
	E = au
	goto m
}
func Fn27378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, b, g, h, N, aQ, z, A, O, aR, P, k, aS, B, l, Q int32
	var C, R, S, n, aT, T, U, c, V, aU, o, aV, W, X, aW, Y int32
	var Z, aa, ab, p, aX, D, q, ac, E, ad, ae, r, aY, af, ag, F int32
	var ah, G, s, H, aZ, a0, ai, aj, ak, d, al, am, an, i, ao, ap int32
	var t, e, aq, a1, u, a2, ar, as, a3, at, au, av, aw, v, a4, I int32
	var w, ax, J, ay, az, x, a5, aA, aB, aC, aD, aE, y, K, L, a6 int32
	var a7, aF, aG, aH, f, aI, aJ, aK, j, aL, aM, aN, aO int32
	var a8, a9, ba, bb int64
	aP = m.G0
	b = aP - 816
	m.G0 = b
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	g = 0
d:
	h = 0
e:
	if l2 != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(h)
	N = g
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(N)
	Fn2143(m, b+560)
	a = m.M
	aQ = 7936
	*(*uint16)(unsafe.Add(a, uint32(b+788))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(b+784))) = 0
	z = b + 560
	A = base.I32_wrap_i64(int64(34))
	O = b + 788
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aR != 0 {
		goto h
	}
i:
	if A != 0 {
		goto j
	}
k:
	c = b + 560
	V = 504
	aU = m.G0
	o = aU - 16
	m.G0 = o
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+788))))
	if aV == 0 {
		goto l
	}
m:
	p = b + 784
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	D = aX
	q = 0
n:
	if D == 168 {
		goto o
	}
	E = D
p:
	ad = 168 - E
	ae = V - q
	if uint32(ad) < uint32(ae) {
		goto q
	}
	r = ae
r:
	Fn27370(m, c, b+48+q, E, r)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	af = aY + r
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	ag = q + r
	if uint32(ag) < uint32(V) {
		D = af
		q = ag
		goto n
	}
	m.G0 = o + 16
	F = l0 + g*1536 + h<<9
	ah = 0
	G = ah
	s = ah
s:
	H = b + 48 + G
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	aj = a0 | ai<<8&3840
	if uint32(aj) <= 3328 {
		goto t
	}
	d = s
u:
	if 255 < uint32(d) {
		i = d
		goto a
	}
	al = 4
	am = aZ<<(uint(al)%32) | int32(uint32(ai)>>(uint(al)%32))
	if 3328 < uint32(am) {
		i = d
		goto a
	}
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(F+d<<(uint(an)%32)))) = uint16(am)
	i = d + an
a:
	ao = base.B2i32(255 < uint32(i))
	if ao == 0 {
		goto v
	}
w:
	if ao == 0 {
		goto x
	}
y:
	aN = h + 1
	if aN != 3 {
		h = aN
		goto e
	}
	aO = g + 1
	if aO != 3 {
		g = aO
		goto d
	}
	m.G0 = b + 816
	return
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(g)
	N = h
	goto g
h:
	Fn27368(m, z)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b+784))) = P
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	goto i
j:
	k = b + 784
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aS
	l = 0
z:
	if B == 168 {
		goto A
	}
	C = B
B:
	R = 168 - C
	S = A - l
	if uint32(R) < uint32(S) {
		goto C
	}
	n = S
D:
	Fn27369(m, z, b+l, C, n)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aT + n
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = n + l
	if uint32(U) < uint32(A) {
		B = T
		l = U
		goto z
	}
	goto k
A:
	Fn27368(m, z)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	C = Q
	goto B
C:
	n = R
	goto D
l:
	W = b + 784
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	switch X - 167 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		Z = X
	}
G:
	Fn27369(m, c, b+789, Z, 1)
	a = m.M
	aa = 128
H:
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aa)
	ab = 1
	Fn27369(m, c, o+15, 167, ab)
	a = m.M
	Fn27368(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+788))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b+784))) = 0
	goto m
F:
	Fn27368(m, c)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	Z = Y
	goto G
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+789))))
	aa = aW ^ -128
	goto H
o:
	Fn27368(m, c)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	E = ac
	goto p
q:
	r = ad
	goto r
t:
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(F+s<<(uint(ak)%32)))) = uint16(aj)
	d = s + ak
	goto u
v:
	ap = G + 3
	if uint32(ap) < 502 {
		G = ap
		s = i
		goto s
	}
	goto w
x:
	t = i
I:
	e = b + 560
	aq = 168
	a1 = m.G0
	u = a1 - 16
	m.G0 = u
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+788))))
	if a2 == 0 {
		goto J
	}
K:
	v = b + 784
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	I = a4
	w = 0
L:
	if I == 168 {
		goto M
	}
	J = I
N:
	ay = 168 - J
	az = aq - w
	if uint32(ay) < uint32(az) {
		goto O
	}
	x = az
P:
	Fn27370(m, e, b+48+w, J, x)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = a5 + x
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	aB = w + x
	if uint32(aB) < uint32(aq) {
		I = aA
		w = aB
		goto L
	}
	m.G0 = u + 16
	aC = 256 - t
	aD = F + t<<1
	aE = 0
	y = aE
	K = aE
Q:
	L = b + 48 + K
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	aG = a7 | aF<<8&3840
	if uint32(aG) <= 3328 {
		goto R
	}
	f = y
S:
	if uint32(aC) <= uint32(f) {
		j = f
		goto b
	}
	aI = 4
	aJ = a6<<(uint(aI)%32) | int32(uint32(aF)>>(uint(aI)%32))
	if 3328 < uint32(aJ) {
		j = f
		goto b
	}
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(aD+f<<(uint(aK)%32)))) = uint16(aJ)
	j = f + aK
b:
	if uint32(j) < uint32(aC) {
		goto T
	}
c:
	aM = j + t
	if uint32(aM) < 256 {
		t = aM
		goto I
	}
	goto y
J:
	ar = b + 784
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch as - 167 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		au = as
	}
W:
	Fn27369(m, e, b+789, au, 1)
	a = m.M
	av = 128
X:
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(av)
	aw = 1
	Fn27369(m, e, u+15, 167, aw)
	a = m.M
	Fn27368(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+788))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b+784))) = 0
	goto K
V:
	Fn27368(m, e)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	au = at
	goto W
U:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+789))))
	av = a3 ^ -128
	goto X
M:
	Fn27368(m, e)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	J = ax
	goto N
O:
	x = ay
	goto P
R:
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(aD+y<<(uint(aH)%32)))) = uint16(aG)
	f = y + aH
	goto S
T:
	aL = K + 3
	if uint32(aL) < 166 {
		y = j
		K = aL
		goto Q
	}
	goto c
	goto c
}
