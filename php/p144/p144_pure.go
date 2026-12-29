//go:build !arm64 && !amd64

package p144

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p143"
	"math"
	"unsafe"
)

func Fn142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, c, t, u, v, S, e, w, x, T, U, y, z, f, V, W int32
	var d, X, Y, Z, A, B, aa, b, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, C, g, an, ao, ap, aq, ar, as, D, h, at, E int32
	var i, au, av, F, aw, ax, ay, az, aA, aB, aC int32
	var G, H, I, aD, aE, j, aF, aG, k, l, aH, n, J, K, L, o int64
	var aI, aJ, aK, aL, aM, p, aN, aO, q, r, aP, s, N, O, P, Q int64
	_ = X
	R = m.G0
	c = R - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto b
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto j
	}
	x = 1
	if w == x {
		goto b
	}
	T = Fn9553(m, e, c, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	y = 9
	z = e
	f = x
k:
	Fn9530(m, y, f, 0, f, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
c:
	B = Fn122(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	b = Fn324(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aE = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	Fn347(m, b, aE)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn11264(m, 11)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9577(m, l1, 8553963, 7, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8542218, 7, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8514557, 5, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8415231, 4, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = base.I64_rem_s(j, int64(100))
	l = base.I64_rem_s(j, int64(400))
	if j&3 == 0 {
		goto l
	}
m:
	g = 9367408
e:
	aH = int64(*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(aF)<<2))))
	n = 63
	J = k>>(uint(n)%64)&100 + k
	an = base.I32_div_u_s(base.I32_wrap_i64(l>>(uint(n)%64)&400+l)&65535, int32(100))
	K = 7
	L = base.I64_rem_s(aH+(aG+J+int64(uint64(J)>>2)-base.I64_extend_i32_u(an<<1))+6, K)
	Fn9577(m, l1, 8415113, 4, base.I32_wrap_i64(L>>(uint(n)%64)&K+L))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8644960, 3, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8621845, 4, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if o&3 == 0 {
		goto n
	}
o:
	h = 9367152
f:
	aM = int64(*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(aI)<<2))))
	Fn9577(m, l1, 8415105, 4, base.I32_wrap_i64(aJ+aM-1))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = base.I64_rem_s(p, int64(100))
	r = base.I64_rem_s(p, int64(400))
	if p&3 == 0 {
		goto p
	}
q:
	i = 9367408
g:
	aP = int64(*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(aN)<<2))))
	s = 63
	N = q>>(uint(s)%64)&100 + q
	au = base.I32_div_u_s(base.I32_wrap_i64(r>>(uint(s)%64)&400+r)&65535, int32(100))
	O = 7
	P = base.I64_rem_s(aP+(aO+N+int64(uint64(N)>>2)-base.I64_extend_i32_u(au<<1))+6, O)
	Q = P>>(uint(s)%64)&O + P
	if Q < 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)<<2)+uint32(_consts[0])))
	F = av
s:
	Fn9582(m, l1, 8415236, 7, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[1])))
	Fn9582(m, l1, 8735310, 5, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9585(m, l1, 0, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn325(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto c
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = Z
	goto h
b:
	W = m.G0
	d = W - 16
	m.G0 = d
	if c != 0 {
		goto t
	}
u:
	m.G0 = d + 16
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	A = base.I32_wrap_i64(aD)
	goto h
i:
	u = 1
	v = 0
	Fn9529(m, v, u)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		y = u
		z = v
		f = 0
		goto k
	}
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	X = Fn27780(m, 0, 1000, d+8)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	Y = base.I32_div_u_s(base.I32_wrap_i64(G-I*H), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(Y)
	goto u
l:
	C = 9367344
	if k != 0 {
		g = C
		goto e
	}
	if l == 0 {
		g = C
		goto e
	}
	goto m
n:
	D = 9367088
	aK = base.I64_rem_s(o, int64(100))
	if aK != 0 {
		h = D
		goto f
	}
	aL = base.I64_rem_s(o, int64(400))
	if aL == 0 {
		h = D
		goto f
	}
	goto o
p:
	E = 9367344
	if q != 0 {
		i = E
		goto g
	}
	if r == 0 {
		i = E
		goto g
	}
	goto q
r:
	F = 8641338
	goto s
}
func Fn219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, d, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, e, Q, R, S, f, g, T, U int32
	var V, W, X, Y, Z, aa, ab, h int64
	_, _, _, _, _, _, _, _, _, _, _ = k, q, t, w, z, C, F, I, N, Q, T
	i = m.G0
	b = i - 16
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if j == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(V)
	q = Fn11300(m, l1, 8415655, 1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(W)
	t = Fn11300(m, l1, 8702489, 1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(X)
	w = Fn11300(m, l1, 8963286, 1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Y)
	z = Fn11300(m, l1, 8745616, 1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Z)
	C = Fn11300(m, l1, 8734329, 1, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aa)
	F = Fn11300(m, l1, 8580701, 1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(ab), float64(1e+06))
	I = Fn11300(m, l1, 8773055, 1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = Fn11300(m, l1, 8449024, 6, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int64)(unsafe.Add(a, uint32(P)+72))
	if h != -9999999 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Q = Fn11300(m, l1, 8497361, 4, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if S != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = 8755376
g:
	T = Fn11300(m, l1, g, 11, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = Fn11300(m, l1, 8755376, 11, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	d = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = 8755464
	goto g
a:
	return
h:
	d = 6
	goto i
c:
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(h)
	e = 4
	goto d
e:
	f = 3
	goto f
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, T, U, e, u, v, w, c, f, g, h, i, V, j, k, x int32
	var y, z, l, W, A, B, n, C, o, D, b, d, E, X, Y, Z int32
	var F, G, aa, ab, ac, H, p, I, J, K, ad, ae, af, L, N, ag int32
	var q, r, O, P, Q, s, ah, R, S int32
	t = 0
	if l1 != 1 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = T * U
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	if l5 == 2 {
		u = 10000
		v = base.I32_div_u_s(e, u)
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = v
		*(*int32)(unsafe.Add(a, uint32(l4))) = e - v*u
		return
	}
b:
	return
a:
	if l5 == 0 {
		goto c
	}
	w = l5 << 2
	if w == 0 {
		goto c
	}
	base.MemoryFill(m, l4, int32(0), w)
c:
	c = l5 - 1
	if l1 != 0 {
		goto f
	}
g:
	if c == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = l4
	r = ag
	O = c
h:
	P = 10000
	Q = base.I32_div_u_s(r, P)
	*(*int32)(unsafe.Add(a, uint32(q))) = r - Q*P
	s = q + 4
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ah + Q
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	S = O - 1
	if S != 0 {
		q = s
		r = R
		O = S
		goto h
	}
	goto b
f:
	f = t
	g = t
	h = l4
i:
	if uint32(f) < 42 {
		n = f
		goto d
	}
	i = 0
	if c == i {
		n = i
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = l4
	k = V
	x = c
j:
	y = 10000
	z = base.I32_div_u_s(k, y)
	*(*int32)(unsafe.Add(a, uint32(j))) = k - z*y
	l = j + 4
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	A = W + z
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	B = x - 1
	if B != 0 {
		j = l
		k = A
		x = B
		goto j
	}
	n = i
d:
	if l3 == 0 {
		goto e
	}
	C = g << 2
	o = l0 + C
	D = 0
	if l3 != 1 {
		goto k
	}
	I = D
l:
	J = I << 2
	K = J + (l4 + C)
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + ae*af
e:
	L = 1
	N = g + L
	if N != l1 {
		f = n + L
		g = N
		h = h + 4
		goto i
	}
	goto g
k:
	b = h
	d = l2
	E = D
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + Y*Z
	F = 4
	G = b + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+F)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + ab*ac
	H = 8
	p = E + 2
	if l3&-2 != p {
		b = b + H
		d = d + H
		E = p
		goto m
	}
	if l3&1 == 0 {
		goto e
	}
	I = p
	goto l
}
func Fn1048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, t, F, f, G, g, b, H, I, h, J, u, K, l, n int32
	var v, w, x, i, y, j, z, L, o, N, O, P, p, Q, R, S int32
	var T, A, q, U, d, V, W, X, Y, B, r, k, Z, aa, ab, C int32
	var D, ac int32
	var ad, s, e float64
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto i
	}
	o = b
j:
	if o == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, O+16, 0, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 1, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
d:
	if t == 1 {
		goto l
	}
	p = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 5 {
		goto m
	}
	s = Fn9556(m, p, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.F64_eq(s, s) != 0 {
		e = s
		goto e
	}
	Fn9530(m, 9, 2, 0, 20, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if h == b {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto n
	}
	x = h
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(i == b)
	if i == b {
		j = y
		goto f
	}
	if i != 0 {
		x = i
		goto o
	}
	j = y
f:
	z = j
p:
	if z != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	o = L
	goto j
n:
	u = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if u == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = K
	n = u - 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == b)
	if v == b {
		j = w
		goto f
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	j = w
	goto f
q:
	z = 0
	goto p
k:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	if base.F64_le(e, float64(2.147483647e+06))&base.F64_ge(e, float64(0)) == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(A-56)))
	U = m.G0
	d = U - 16
	m.G0 = d
	V = Fn21401(m, d+8, q, 17, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	if V == 0 {
		goto g
	}
	X = Fn21714(m, q, base.I32_trunc_sat_f64_s(base.F64_mul(e, float64(1000))), c+12, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
g:
	B = d + 8
	r = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if r == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 764702 {
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(aa) < uint32(r) {
		goto c
	}
	ab = r - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(ab)
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.G0 = d + 16
	if C != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto b
l:
	e = float64(1)
	goto e
m:
	ad = *(*float64)(unsafe.Add(a, uint32(p)))
	e = ad
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4701866097363707232
	Fn9538(m, 2, 8773032, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(A-D))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, l, I, Y, n, Z, aa, ab, ac, o, ad, p, f, ae, af, ag int32
	var q, ah, r, J, g, s, c, t, h, ai, aj, ak, al, am, an, u int32
	var v, w, x, K, i, j, ao, ap, aq, ar, as, at, y, z, L, au int32
	var N, O, P, b, k, d, e, av, Q, aw, ax, R, A, S, B, C int32
	var D, T, U, E, F, V, ay, az, G, aA, W, H int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch X - 3 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14:
		goto f
	case 13:
		H = 0
		goto c
	case 15:
		goto g
	default:
	}
	l = 0
	if l1 == l {
		n = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		n = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = Y
d:
	if n != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1543(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn12516(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn12481(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	if l2 == 0 {
		goto i
	}
	G = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = aA + G
	if W == 0 {
		H = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W
	H = G
c:
	return H
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn12516(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == o {
		goto j
	}
	if o == 0 {
		goto b
	}
	p = o
k:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto e
	}
	if l1 != f {
		p = f
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn370(m, af, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = Fn9480(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	r = 128
	J = 1
	g = q
l:
	s = J - 1
	c = g + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if l1 == ai {
		goto m
	}
	w = t
	x = h
n:
	K = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if K != 0 {
		goto o
	}
	N = w
	O = x
p:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P != 0 {
		goto q
	}
	U = r
	E = s
	F = g
r:
	if E != 0 {
		r = U
		J = E
		g = F
		goto l
	}
	V = F
s:
	Fn9443(m, V)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return 0
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	goto e
m:
	if t == 0 {
		goto t
	}
	u = t
	v = h
u:
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = u
	w = u
	x = v
	goto n
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = Fn12471(m, h, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	u = al
	v = an
	goto u
o:
	i = K
	j = w
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if l1 == ao {
		goto w
	}
	z = j
x:
	L = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if L != 0 {
		i = L
		j = z
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	N = z
	O = au
	goto p
w:
	if j == 0 {
		goto y
	}
	y = j
z:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	z = y
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = Fn12471(m, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = as
	goto z
q:
	b = r
	k = P
	d = s
	e = g
A:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av == 1 {
		goto B
	}
	B = b
	C = d
	D = e
C:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		b = B
		k = T
		d = C
		e = D
		goto A
	}
	U = B
	E = C
	F = D
	goto r
B:
	if b == d {
		goto D
	}
	R = b
	A = e
E:
	S = A + d<<3
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	B = R
	C = d + 1
	D = A
	goto C
D:
	if 357913940 < uint32(b) {
		V = e
		goto s
	}
	Q = int32(uint32(b)>>1) + b
	aw = Fn9491(m, e, Q<<3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = Q
	A = aw
	goto E
i:
	return 1
}
func Fn1329(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, d, k, H, al, am, I, an, e, J, b, f, i, K, ao int32
	var ap, aq, ar, L, as, at, au, av, N, O, aw, ax, ay, az, l, aA int32
	var aB, aC, g, aD, P, aE, aF, aG, Q, n, o, p, R, S, T, q int32
	var U, r, V, s, t, u, W, X, Y, v, Z, w, aa, x, y, z int32
	var ab, ac, ad, A, ae, B, af, aH, aI, ag, C, D, E, ah, ai, aj int32
	var F, ak, G, c int32
	var aJ, aK, aL int64
	h = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == h {
		e = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == k {
		goto i
	}
	if k&1 != 0 {
		goto j
	}
	H = k
k:
	if H != 0 {
		e = h
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = Fn12692(m, al, j)
	a = m.M
	if am == 0 {
		e = h
		goto c
	}
	I = 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if an != 0 {
		e = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	e = I
c:
	J = e
l:
	if J == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = Fn28022(m, b)
	a = m.M
	switch f - 2 {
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
	default:
	}
b:
	return 0
i:
	J = 1
	goto l
j:
	H = 0
	goto k
a:
	return c
d:
	c = 1
	goto a
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)))
	if aL != 28268948331128674 {
		goto b
	}
	goto d
s:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	if aJ|(aK^8389765641417220450) != 0 {
		goto b
	}
	goto d
q:
	af = 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if aH^1920298867|(aI^6644594) == 0 {
		c = af
		goto a
	}
	ag = f + 1
	C = 0
	if ag == C {
		G = C
		goto e
	}
	D = b
	E = 8688116
	ah = ag
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ai == aj {
		goto u
	}
	G = ai - aj
e:
	if G == 0 {
		c = af
		goto a
	}
	goto b
p:
	g = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	P = b + 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aD^1700949349|(aE^100) == 0 {
		c = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aF^1970302569|(aG^116) == 0 {
		c = g
		goto a
	}
	Q = f + 1
	n = 0
	if Q == n {
		r = n
		goto f
	}
	o = b
	p = 8724938
	R = Q
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S == T {
		goto w
	}
	r = S - T
f:
	if r == 0 {
		c = g
		goto a
	}
	V = f + 1
	s = 0
	if V == s {
		w = s
		goto g
	}
	t = b
	u = 8823176
	W = V
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X == Y {
		goto y
	}
	w = X - Y
g:
	if w == 0 {
		c = g
		goto a
	}
	aa = f + 1
	x = 0
	if aa == x {
		B = x
		goto h
	}
	y = b
	z = 8700619
	ab = aa
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ac == ad {
		goto A
	}
	B = ac - ad
h:
	if B != 0 {
		goto b
	}
	c = g
	goto a
n:
	l = 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA == 7106403 {
		c = l
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB == 6778217 {
		c = l
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 7496311 {
		goto b
	}
	c = l
	goto a
m:
	N = 1
	O = b + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aw|(ax^29282) == 0 {
		c = N
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ay|(az^29288) != 0 {
		goto b
	}
	c = N
	goto a
o:
	i = 1
	K = b + 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao|(ap^1634038369) == 0 {
		c = i
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq|(ar^1702060386) == 0 {
		c = i
		goto a
	}
	L = b + 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if as|(at^1802398060) == 0 {
		c = i
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au|(av^1635018093) != 0 {
		goto b
	}
	c = i
	goto a
w:
	q = 1
	U = R - q
	if U != 0 {
		o = o + q
		p = p + q
		R = U
		goto v
	}
	r = n
	goto f
y:
	v = 1
	Z = W - v
	if Z != 0 {
		t = t + v
		u = u + v
		W = Z
		goto x
	}
	w = s
	goto g
A:
	A = 1
	ae = ab - A
	if ae != 0 {
		y = y + A
		z = z + A
		ab = ae
		goto z
	}
	B = x
	goto h
u:
	F = 1
	ak = ah - F
	if ak != 0 {
		D = D + F
		E = E + F
		ah = ak
		goto t
	}
	G = C
	goto e
}
func Fn1422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ah, o, z, ai, A, aj, r, B, C, D, ak, E, F, G, H int32
	var al, am, c, s, I, an, ao, ap, h, J, aq, ar, K, b, p, g int32
	var as, L, N, at, au, O, P, av, Q, R, i, S, aw, ax, ay, az int32
	var T, d, U, aA, aB, aC, V, aD, aE, aF, aG, aH, W, X, aI, Y int32
	var t, u, aJ, v, aK, Z, e, f, j, k, aL, aa, aM, aN, ab, q int32
	var aO, ac, w, ad, ae, af, aP, x, l, n, aQ, ag, aR int32
	y = 0
	ah = m.G0
	o = ah - 16
	m.G0 = o
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != z {
		goto l
	}
	r = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto m
	}
	C = 1
	if B == C {
		c = 0
		goto f
	}
	D = Fn9547(m, r, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto f
	}
	E = 9
	F = r
	G = C
	H = 5
n:
	Fn9530(m, E, G, 0, H, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	m.G0 = o + 16
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if I == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if J == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if aq != 2 {
		goto g
	}
	if c != 0 {
		goto p
	}
	b = 0
q:
	p = 0
	g = h
h:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch as - 1 {
	case 0:
		goto r
	default:
	case 8, 12:
		goto s
	case 10, 13:
		e = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v == 0 {
		e = p
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aK == 1 {
		g = v
		goto h
	}
	e = p
c:
	f = e
e:
	if f == 0 {
		goto a
	}
	j = Fn28022(m, f)
	a = m.M
	k = Fn9490(m, j&-8+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aa = k + 16
	if j != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aa))) = uint8(aM)
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	c = am
	goto f
l:
	A = 1
	Fn9529(m, A, A)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		E = z
		F = y
		G = y
		H = 0
		goto n
	}
b:
	return
o:
	an = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	Fn11878(m, 0, 9036108, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
g:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch aN - 9 {
	case 0, 4:
		goto v
	default:
		ad = h
	}
w:
	if c != 0 {
		goto x
	}
	ae = 0
y:
	af = Fn12546(m, ad, ae)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if af == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if x == 0 {
		goto a
	}
	l = Fn28022(m, x)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ag = n + 16
	if l != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ag))) = uint8(aR)
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 0 {
		goto B
	}
	K = 0
C:
	b = K
	goto q
B:
	K = c
	goto C
s:
	Z = Fn12533(m, g)
	a = m.M
	if Z != 0 {
		g = Z
		goto h
	}
	e = p
	goto c
r:
	if b == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 3 {
		goto D
	}
	O = L
E:
	if O != 5 {
		goto i
	}
	P = 5
	av = Fn11678(m, b+16, P, 8527647, P)
	a = m.M
	if av == 0 {
		f = 9213899
		goto e
	}
i:
	Q = b + 16
	if b != 0 {
		goto F
	}
	R = 0
G:
	i = g
H:
	S = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if S == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ax = Fn12692(m, aw, R)
	a = m.M
	if ax == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+36))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	f = az
	goto e
D:
	N = 3
	at = Fn11678(m, b+16, N, 8709409, N)
	a = m.M
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+12))
		O = au
		goto E
	}
	f = 8874834
	goto e
F:
	R = Q
	goto G
I:
	e = t
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if T != 0 {
		goto J
	}
K:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == t {
		e = t
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aJ == 1 {
		i = u
		goto H
	}
	goto I
J:
	d = T
L:
	U = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if U == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = Fn1356(m, U, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	V = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if b != 0 {
		goto M
	}
	if V != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = Fn12692(m, aG, 8527647)
	a = m.M
	if aH == 0 {
		goto d
	}
N:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto O
	}
P:
	f = 0
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Y != 0 {
		d = Y
		goto L
	}
	goto K
M:
	aD = Fn12692(m, V, 8527647)
	a = m.M
	if aD == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = Fn12692(m, aE, Q)
	a = m.M
	if aF != 0 {
		goto N
	}
	goto d
O:
	X = *(*int32)(unsafe.Add(a, uint32(W)+40))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aI != 0 {
		e = X
		goto c
	}
	goto P
t:
	base.MemoryCopy(m, aa, f, j)
	goto u
v:
	if h == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 0 {
		goto k
	}
	q = ab
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aO == 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ac != 0 {
		q = ac
		goto Q
	}
k:
	w = 0
S:
	if w == 0 {
		goto a
	}
	ad = w
	goto w
R:
	w = q
	goto S
x:
	ae = c + 16
	goto y
z:
	base.MemoryCopy(m, ag, x, l)
	goto A
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, d, p, j, g, q, k, r, e, l, s, t, u, h, v int32
	var w, x, y, z, c, A, B, n, i, C, f, D, E, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 11 {
		goto h
	}
	if l1 == l3 {
		goto i
	}
	c = l3
j:
	Fn12516(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if C != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if f == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 14 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l1
	return
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if q != l3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = k
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	if e == r {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		e = l
		goto q
	}
f:
	if l0 != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	Fn1552(m, t, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 14 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	return
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = d
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = d
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	goto p
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 2 {
		goto t
	}
	goto s
a:
	return
u:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = z
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l1
	goto m
e:
	if l0 != 0 {
		goto v
	}
g:
	Fn1551(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
w:
	return
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 2 {
		goto w
	}
	goto g
	goto g
}
func Fn1541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, D, E, F, b, G, H, o, f, I, J, K, L, p, g int32
	var q, c, i, d, N, O, P, Q, R, e, S, r, T, s, t, u int32
	var v, j, w, x, U, V, y, z, k, W, A, X, B, C, Y, Z int32
	var h int32
	_, _ = E, K
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 14 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	if l == 1 {
		goto j
	}
	B = l3
k:
	if l3 != 0 {
		goto l
	}
	C = B
m:
	Y = Fn12530(m, l1, l2, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Y
b:
	return h
h:
	n = Fn12525(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12505(m, n, l2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return n
	}
a:
	return 0
i:
	b = Fn1563(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch H - 1 {
	case 0, 10:
		g = l2
		goto d
	default:
	case 8, 12:
		goto n
	}
c:
	if b == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if U == V {
		h = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 13 < uint32(y) {
		goto e
	}
	if int32(1)<<(uint(y)%32)&10752 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		h = b
		goto b
	}
	k = z
p:
	Fn1360(m, l0, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if A != 0 {
		k = A
		goto p
	}
	h = b
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto c
	}
	c = b
	i = q
f:
	d = i
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch N - 1 {
	case 0:
		goto r
	default:
	case 13:
		goto g
	}
	Q = Fn12530(m, d, g, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
s:
	if e != 0 {
		goto t
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		c = e
		i = s
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		d = t
		goto q
	}
	u = d
	v = c
v:
	j = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if j == l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if x == 0 {
		u = j
		v = w
		goto v
	}
	c = w
	i = x
	goto f
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if o == 0 {
		g = b
		goto d
	}
	f = Fn12525(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	K = Fn12505(m, f, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = b
	goto d
w:
	Fn12477(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
r:
	O = Fn1563(m, l0, d, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto y
o:
	return 0
e:
	Fn1360(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return b
j:
	B = 2
	goto k
l:
	C = l3
	goto m
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, h, l, i, t, c, d, u, o, v, w, x, n, e, f, y int32
	var p, z, j, A, b, g, B, q, C, D, E, F, k, G, r, H int32
	var I, J, K int32
	s = m.G0
	h = s - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= 8 {
		goto e
	}
f:
	i = Fn12523(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	c = Fn28022(m, i)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[w].(func(*base.Module, int32))(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
c:
	if l2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
j:
	j = Fn403(m, l0, h+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = Fn28022(m, j)
	a = m.M
	if 2 <= uint32(b) {
		goto k
	}
	if b == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[7])))
	k = F
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G&64 != 0 {
		goto m
	}
	r = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if H != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[I].(func(*base.Module, int32))(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto c
	}
	e = Fn28022(m, n)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+e))) = uint8(z)
	goto b
e:
	if int32(1)<<(uint(l)%32)&408 != 0 {
		goto o
	}
	if l == 2 {
		goto j
	}
	goto f
a:
	return
g:
	base.MemoryCopy(m, o, i, c)
	goto h
p:
	base.MemoryCopy(m, p, n, e)
	goto q
k:
	g = Fn9493(m, b, 1, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if b != 0 {
		goto r
	}
s:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(C)
	k = g
	goto d
r:
	base.MemoryCopy(m, q, j, b)
	goto s
l:
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	k = D
	goto d
m:
	r = 6
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, p, B, C, f, q, D, r, E, F, g, s, t, h int32
	var u, G, i, v, w, d, j, H, I, e, k, J, x, K, L, l int32
	var y, N, b int32
	var n float32
	var o float64
	c = 0
	switch l1 - 1 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	}
a:
	return b
l:
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(o, float64(0)) == 0 {
		b = c
		goto a
	}
	if base.F64_gt(o, float64(4.294967295e+09)) != 0 {
		goto m
	}
	b = base.I32_trunc_sat_f64_u(o)
	goto a
k:
	n = *(*float32)(unsafe.Add(a, uint32(l0)))
	if base.F32_ge(n, float32(0)) == 0 {
		b = c
		goto a
	}
	if base.F32_gt(n, float32(4.2949673e+09)) != 0 {
		goto n
	}
	return base.I32_trunc_sat_f32_u(n)
i:
	if l2 != 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
h:
	x = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != x)))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == x)))))
	return K | L<<8
j:
	if l2 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = H
	k = I
q:
	if e == 0 {
		b = c
		goto a
	}
	if k != -2147483648 {
		goto b
	}
	if e != -1 {
		goto b
	}
	return 2147483647
f:
	if l2 == 0 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 8
	t = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(g, s)
	if t == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8
	G = base.I32_div_u_s(int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(h, u), t)
	return G
e:
	if l2 != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	return D
d:
	p = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != p)))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == p)))))
	return B | C<<8
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return A
g:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	return z
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 8
	return int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(f, q)
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = base.I32_div_u_s(E, r)
	return F
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 16
	w = -16711936
	d = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(uint32((i^base.I32_rotr(i, v))&w)>>(uint(d)%32)) ^ base.I32_rotr(i, d)
	k = int32(uint32((j^base.I32_rotr(j, v))&w)>>(uint(d)%32)) ^ base.I32_rotr(j, d)
	goto q
b:
	J = base.I32_div_s(k, e)
	return J
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 8
	return int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(y)%32)) ^ base.I32_rotr(l, y)
n:
	return -1
m:
	return -1
}
func Fn1718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, v, w, x, l, y, z, n, A, o, B, C, D, E int32
	var b, p, F, G, q, r, s, H, i, I, J, t, K, L, N, O int32
	var e, P, Q, R, j, S, T, k, U, f, g, V, u, W int32
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if w == 8 {
		goto g
	}
	l = h
h:
	y = Fn9566(m, v, l, 9289014, d+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 4 {
		goto i
	}
j:
	o = 0
	Fn8929(m, o, 8192, 9255367, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if C != 0 {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	b = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if b == 0 {
		goto k
	}
	if b == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = G
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = 0
	if b == i {
		e = i
		goto c
	}
	I = Fn1755(m, b, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		e = i
		goto c
	}
	t = 0
	K = Fn1754(m, b, t, t, s+16, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		e = i
		goto c
	}
	N = Fn1756(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P != 0 {
		goto p
	}
q:
	if e == 0 {
		goto r
	}
	f = Fn28022(m, e)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	u = g + 16
	if f != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(W)
b:
	m.G0 = c - -64
	return
g:
	l = l0 + 16
	goto h
a:
	return
i:
	if n != 3 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A != 8 {
		goto d
	}
	goto j
k:
	p = 0
	Fn11878(m, p, 8491083, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	q = -1
	goto m
n:
	if b == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
u:
	goto o
p:
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
v:
	goto q
r:
	if b == 0 {
		goto w
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if Q&1 == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = R
e:
	if b == 0 {
		goto y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S&1 == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn8929(m, 0, 2, 8561913, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	j = 28
	goto e
x:
	j = 0
	goto e
y:
	k = 8685773
	goto f
z:
	k = 0
	goto f
s:
	base.MemoryCopy(m, u, e, f)
	goto t
}
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, C, e, f, n, o, D, h, p, E, F, q, G, r, s int32
	var H, t, i, I, J, K, L, d, g, u, v, N, j, w, O, P int32
	var x, Q, y, z, k, R, A, S, T, U, l, V, W, c int32
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 128
	g = L
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if g != 0 {
		goto f
	}
	j = d
g:
	w = 8
	O = Fn11745(m, l0, j, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if j == -1 {
		c = w
		goto a
	}
	if O == 0 {
		c = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = Q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + z + 16
	k = 0
	R = Fn27878(m, l3, k, k, b+4, b)
	a = m.M
	if R == k {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	if U != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V + (d - W)
	d = d << 1
	g = l
	goto e
a:
	m.G0 = b + 16
	return c
k:
	c = 4
	goto a
l:
	c = 5
	goto a
d:
	if l2 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 128
	f = C
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if f != 0 {
		goto o
	}
	h = e
p:
	p = 8
	E = Fn11745(m, l0, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if h == -1 {
		c = p
		goto a
	}
	if E == 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = G
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + s + 16
	H = Fn27878(m, l3, b+12, b+8, b+4, b)
	a = m.M
	if H != -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	if t == 1 {
		goto c
	}
	switch t - 25 {
	case 0:
		goto k
	default:
		c = 6
		goto a
	case 3:
		goto l
	}
m:
	c = 0
	goto a
r:
	c = 0
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = n + e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(D) {
		r = f
		s = n
		goto q
	}
	h = o
	goto p
b:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I + (e - J)
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		e = e << 1
		f = i
		goto n
	}
	goto r
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = u + d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(N) {
		y = g
		z = u
		goto h
	}
	j = v
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S + (d - T)
	c = 0
	goto a
j:
	c = 6
	goto a
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, g, f, u, C, v, D, E, b, F, G, H, I, J, K, L int32
	var N, w, h, O, x, y, i, P, q, Q, d, R, S, T, U, V int32
	var W, X, Y, z, j, Z, aa, r, s, ab, c, ac, ad, ae, af, ag int32
	var ah, ai, aj, A, k, ak, l, al, am, t, an, ao, ap, e, aq, ar int32
	var as, at, au, av, aw, ax, B, n, ay, az, o int32
	p = 0
	g = m.G0
	f = g + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = p
	if l1 != 0 {
		goto i
	}
	u = p
j:
	if u == 0 {
		goto k
	}
	v = 0
	D = Fn26203(m, l1, v, v, l2, l3, g+-4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if b <= 0 {
		goto g
	}
	if b == 15 {
		goto g
	}
	if uint32(b) <= 31 {
		goto l
	}
	if uint32(b+128) <= 8 {
		goto m
	}
	if uint32(b-65536) <= 34 {
		goto n
	}
	if uint32(b-65792) <= 32 {
		goto o
	}
	if uint32(b-66048) <= 13 {
		goto p
	}
	if uint32(b-66304) <= 21 {
		goto q
	}
	if uint32(b-66560) <= 8 {
		goto r
	}
	if b&-2 == 66816 {
		goto s
	}
	w = 9007263
t:
	h = w
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	Fn2456(m, l4, b, 8577432, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = p
f:
	m.G0 = f - -64
	return o
i:
	u = l0
	goto j
k:
	Fn2456(m, l4, 27, 8895363, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = p
		goto f
	}
a:
	return 0
g:
	x = 2
	y = D + 1
	i = Fn9504(m, x, y, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		o = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 0
	q = Fn26203(m, l1, i, y, l2, l3, g+-4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if 0 < d {
		goto u
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(i+q<<1))) = uint16(r)
	s = Fn26198(m, l0, r, r, i, q, g+-4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if c <= 0 {
		goto h
	}
	if c == 15 {
		goto h
	}
	if uint32(c) <= 31 {
		goto v
	}
	if uint32(c+128) <= 8 {
		goto w
	}
	if uint32(c-65536) <= 34 {
		goto x
	}
	if uint32(c-65792) <= 32 {
		goto y
	}
	if uint32(c-66048) <= 13 {
		goto z
	}
	if uint32(c-66304) <= 21 {
		goto A
	}
	if uint32(c-66560) <= 8 {
		goto B
	}
	if c&-2 == 66816 {
		goto C
	}
	A = 9007263
D:
	k = A
c:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	Fn2456(m, l4, c, 8577432, g+-48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
E:
	Fn9443(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[11])))
	h = F
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	h = G
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	h = H
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	h = I
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
	h = J
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[16])))
	h = K
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[17])))
	h = L
	goto b
s:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
	w = N
	goto t
u:
	if uint32(d) <= 31 {
		goto F
	}
	if uint32(d+128) <= 8 {
		goto G
	}
	if uint32(d-65536) <= 34 {
		goto H
	}
	if uint32(d-65792) <= 32 {
		goto I
	}
	if uint32(d-66048) <= 13 {
		goto J
	}
	if uint32(d-66304) <= 21 {
		goto K
	}
	if uint32(d-66560) <= 8 {
		goto L
	}
	if d&-2 == 66816 {
		goto M
	}
	z = 9007263
N:
	j = z
d:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = d
	Fn2456(m, l4, d, 8577432, g+-16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = p
	goto f
F:
	R = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[11])))
	j = R
	goto d
G:
	S = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[12])))
	j = S
	goto d
H:
	T = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[13])))
	j = T
	goto d
I:
	U = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[14])))
	j = U
	goto d
J:
	V = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[15])))
	j = V
	goto d
K:
	W = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[16])))
	j = W
	goto d
L:
	X = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[17])))
	j = X
	goto d
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[18])))
	z = Y
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = t
	an = Fn26198(m, l0, l+16, s+1, i, q, g+-4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	Fn9443(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if e <= 0 {
		goto P
	}
	if uint32(e) <= 31 {
		goto Q
	}
	if uint32(e+128) <= 8 {
		goto R
	}
	if uint32(e-65536) <= 34 {
		goto S
	}
	if uint32(e-65792) <= 32 {
		goto T
	}
	if uint32(e-66048) <= 13 {
		goto U
	}
	if uint32(e-66304) <= 21 {
		goto V
	}
	if uint32(e-66560) <= 8 {
		goto W
	}
	if e&-2 == 66816 {
		goto X
	}
	B = 9007263
Y:
	n = B
e:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	Fn2456(m, l4, e, 8577432, g+-32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9443(m, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = t
	goto f
h:
	l = Fn9502(m, s&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l != 0 {
		goto O
	}
	goto E
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	k = ac
	goto c
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	k = ad
	goto c
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	k = ae
	goto c
y:
	af = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	k = af
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	k = ag
	goto c
A:
	ah = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	k = ah
	goto c
B:
	ai = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[17])))
	k = ai
	goto c
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[18])))
	A = aj
	goto D
P:
	o = l
	goto f
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[11])))
	n = aq
	goto e
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[12])))
	n = ar
	goto e
S:
	as = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[13])))
	n = as
	goto e
T:
	at = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[14])))
	n = at
	goto e
U:
	au = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[15])))
	n = au
	goto e
V:
	av = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[16])))
	n = av
	goto e
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[17])))
	n = aw
	goto e
X:
	ax = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[18])))
	B = ax
	goto Y
}
func Fn2580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, i, j, x, e, y, z, k, l, A, n, o, p int32
	var q, B, f, C, D, r, E, F, G, H, I, J, K, L, N, O int32
	var s, g, P, h, Q, t, R, S, T, U, V, d, W, X, Y, Z int32
	var u, aa, ab, ac, ad int32
	_, _, _ = J, aa, ac
	c = 0
	v = m.G0
	b = v - 144
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	n = 9
	o = 4
	p = e
	q = k
g:
	Fn9530(m, n, q, 0, o, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = b + 144
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(D)
	r = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	E = Fn2395(m, b+76, f+16, C, b+140)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto i
	}
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	J = Fn24786(m, b+76, b+12, b+11, b+140)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, _consts[19])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < N {
		goto j
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = base.I32_extend16_s(s)
	if s&17 != 0 {
		h = 0
		goto d
	}
	if g&2 != 0 {
		h = b + 18
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = P
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g < 0 {
		goto k
	}
	t = g >> 5
l:
	R = Fn2370(m, h, t, b+140)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, _consts[19])) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if i == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != 0 {
		goto n
	}
	Fn11806(m, d+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Z != 0 {
		goto o
	}
	u = 2
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
b:
	aa = Fn26714(m, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	ac = Fn26714(m, b+76)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = j
	o = c
	p = c
	q = c
	goto g
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = z
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn2381(m, G, 9174817)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
j:
	Fn2377(m, 0, 9122735)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	t = Q
	goto l
m:
	Fn2377(m, 0, 9174817)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9639(m, d, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	u = 3
	goto p
}
func Fn2643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, w, x, y, j, k, z, A, B, g, l, C, d, n int32
	var D, E, F, e, G, o, H, c, I, J, K, L, N, O, p, q int32
	var P, Q, R, S, T, U, V, r, s, W, X, f, Y, Z, aa, t int32
	var u, ab, ac, h float64
	i = 0
	u = float64(0)
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if y == 8 {
		goto f
	}
	k = 0
g:
	z = Fn9566(m, x, k, 9067960, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	l = g - 16
	Fn2376(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if e == 0 {
		goto i
	}
	c = g - 12
	if d == e {
		f = 1
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < I {
		f = 1
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if J&1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+124))
	m.T0[L].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		f = 1
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if p&20 == 4 {
		goto j
	}
	q = -12
k:
	P = q&p | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 0 {
		goto d
	}
	f = 1
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Z {
		goto l
	}
	if f != 0 {
		goto m
	}
	t = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = b + 32
	return
a:
	return
f:
	k = l0 + 16
	goto g
h:
	n = 0
	Fn11878(m, n, 8622578, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto o
	}
	o = 2
p:
	Fn9541(m, 0, o, 8895051, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
o:
	o = 1
	goto p
d:
	ab = *(*float64)(unsafe.Add(a, uint32(d)+128))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if R&1 == 0 {
		goto q
	}
r:
	ac = *(*float64)(unsafe.Add(a, uint32(e)+128))
	h = ac
e:
	f = base.F64_eq(h, ab)
	goto c
j:
	q = -10
	goto k
q:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	m.T0[T].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < V {
		h = u
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if r&20 == 4 {
		goto s
	}
	s = -12
t:
	W = s&r | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < X {
		h = u
		goto e
	}
	goto r
s:
	s = -10
	goto t
l:
	Fn2384(m, l, 8532909)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	t = 3
	goto n
}
func Fn2785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, z, o, A, f, B, p, q, C, D, g, r, s, E, h int32
	var i, j, k, F, t, G, e, d, H, u, I, b, J, K, L, N int32
	var O, P, Q, v, R, S, T, w, c, U, V, W, X, Y, Z, aa int32
	var x, y, ab int32
	var ac, ad, ae, af int64
	_, _ = N, X
	l = 0
	n = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != n {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = D
g:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = Fn28022(m, g+r)
	a = m.M
	if s == E {
		goto h
	}
	h = 1
	i = 9
	j = f
	k = r
c:
	Fn9530(m, i, h, 0, k, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
h:
	if s == 0 {
		goto i
	}
	c = Fn9466(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(V)
	ae = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+31)) = W
	X = Fn11415(m, c, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	y = c
j:
	Fn9443(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = n
		j = l
		k = l
		goto c
	}
a:
	return
f:
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto g
	}
	h = p
	i = 9
	j = f
	k = 16
	goto c
i:
	t = Fn25585(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn28022(m, t)
	a = m.M
	d = Fn9490(m, e&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if e != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(I)
	b = Fn9466(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(K)
	ac = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+31)) = L
	N = Fn11415(m, b, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		y = d
		goto j
	}
	goto b
k:
	base.MemoryCopy(m, u, t, e)
	goto l
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, g, T, U, V, v, h, W, w, X, x, y, Y, z, i int32
	var Z, A, aa, B, C, ab, l, D, d, E, j, ac, c, ad, e, ae int32
	var af, ag, ah, F, ai, aj, G, H, n, I, J, ak, al, K, L, q int32
	var am, an, o, ao, p, r, N, O, f, P, k, ap, Q, aq, R, S int32
	var ar, s, t int32
	var as int64
	u = 0
	as = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = as
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == T {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	if uint32(b) < 198 {
		l = b
		goto a
	}
	if b != 198 {
		goto j
	}
	z = 0
k:
	if 197 < uint32(b) {
		goto l
	}
	i = b*40 + 21190304
m:
	if i == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+92))
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 17 <= uint32(A) {
		goto o
	}
	B = i
p:
	C = Fn3539(m, Z, 0, B, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if C != 0 {
		l = C
		goto a
	}
	return 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = V
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	D = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(D) {
		N = d
		goto f
	}
	if d != 8 {
		goto q
	}
	E = 0
r:
	if 7 < uint32(d) {
		goto s
	}
	j = d*40 + 21185456
t:
	if j == 0 {
		s = D
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+104))
	c = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if 17 <= uint32(c) {
		goto u
	}
	e = j
v:
	if e == 0 {
		p = u
		goto e
	}
	if c == 0 {
		p = u
		goto e
	}
	ae = 21184624
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+c-1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[24]))))
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = base.I32_rem_u_s(ag*(F*F)+c, ai)
	G = aj << 4
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	if H == 0 {
		goto g
	}
	n = G + 21184640
	I = H
w:
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c == J {
		goto x
	}
	if uint32(c) < uint32(J) {
		goto g
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = al << 4
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	if L != 0 {
		n = ae + K
		I = L
		goto w
	}
g:
	q = 0
z:
	if q != 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, _consts[28]))
	o = Fn2978(m, ac, an, e, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if uint32(o) < 9 {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = o
	p = o
e:
	r = p
B:
	if r != 0 {
		N = r
		goto f
	}
	return 2
i:
	if uint32(b) < 37 {
		l = b
		goto a
	}
	if b != 37 {
		goto C
	}
	v = 0
D:
	if 36 < uint32(b) {
		goto E
	}
	h = b*40 + 20862240
F:
	if h == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+96))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 17 <= uint32(w) {
		goto H
	}
	x = h
I:
	y = Fn3128(m, W, x, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if y != 0 {
		l = y
		goto a
	}
	return 2
C:
	v = b
	goto D
E:
	h = v
	goto F
G:
	return 8
H:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	x = X
	goto I
b:
	return 0
j:
	z = b
	goto k
l:
	i = z
	goto m
n:
	return 8
o:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	B = aa
	goto p
d:
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(O) {
		t = f
		goto c
	}
	if f != 8 {
		goto J
	}
	P = 0
K:
	if 7 < uint32(f) {
		goto L
	}
	k = f*40 + 21185776
M:
	if k == 0 {
		s = O
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 17 <= uint32(Q) {
		goto N
	}
	R = k
O:
	S = Fn3533(m, ap, R, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if S != 0 {
		t = S
		goto c
	}
	s = 1
	goto d
q:
	E = d
	goto r
s:
	j = E
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	e = ad
	goto v
x:
	ak = Fn3006(m, I, e, c)
	a = m.M
	if ak == 0 {
		goto y
	}
	q = n
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = am
	goto B
J:
	P = f
	goto K
L:
	k = P
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aq
	goto O
}
func Fn3589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, e, h, i, z, j, A, B, k, C, D, E, F, c int32
	var f, l, n, G, o, H, I, p, J, K, L, N, d, g, q, r int32
	var O, s, P, Q, t, R, S, T, U, u, V, W, X, Y, Z, aa int32
	var v, ab, ac, w, ad, ae, af, ag, ah, ai int32
	var aj, ak, al int64
	_, _, _, _ = D, K, S, ah
	b = Fn2987(m, l0, 88)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	return 0
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto i
	}
	k = e
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = Fn2996(m, b, l0, k, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto b
	}
c:
	c = b + 32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto l
	}
	p = f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = Fn2996(m, c, l0, p, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto b
	}
d:
	d = b + 40
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto o
	}
	t = g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = Fn2996(m, d, l0, t, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U == 0 {
		goto b
	}
e:
	u = 12
	V = Fn3570(m, l1+u, b+u, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(Y)
	Z = Fn3572(m, l1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	v = 68
	ab = Fn3573(m, l1+v, b+v, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	w = 76
	ad = Fn3573(m, l1+w, b+w, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		return b
	}
b:
	Fn3563(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = Fn2989(m, ag, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
h:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(z) {
		goto q
	}
	Fn2997(m, b, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = B
	goto j
q:
	j = i + 1
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, h, e, j)
	goto c
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	goto d
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(n) <= uint32(G) {
		goto r
	}
	Fn2997(m, c, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = I
	goto m
r:
	o = n + 1
	if o == 0 {
		goto d
	}
	base.MemoryCopy(m, l, f, o)
	goto d
n:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(r) <= uint32(O) {
		goto s
	}
	Fn2997(m, d, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	t = Q
	goto p
s:
	s = r + 1
	if s == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, s)
	goto e
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, c, s, t, u, v, w, k, x, y, z, A, B, C int32
	var D, E, F, f, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, l, n, g, U, V, h, o, W, X, Y, Z, i, p, aa, ab int32
	var ac, ad, ae, af, ag, ah, d, b, j, ai int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e&255 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	switch c {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	if l0 == 10 {
		goto d
	}
	if c != 13 {
		goto d
	}
i:
	k = -1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 13, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 10, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = k
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = F & -65281
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
j:
	b = 0
b:
	j = b
e:
	ai = m.G0
	m.G0 = ai + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = e | 1
	goto c
d:
	if c == 13 {
		goto j
	}
	if 18177 <= uint32(e&63488) {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(c != 61)&base.B2i32(4294967168 < uint32(c-128)) == 0 {
		goto m
	}
	af = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = ah + 256
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 0, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = w & -65281
	goto c
a:
	return 0
o:
	j = -1
	goto e
k:
	f = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 61, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		b = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 13, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		b = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 10, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		b = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = T & -65281
	goto l
m:
	g = -1
	U = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 61, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = g
		goto b
	}
	h = int32(uint32(c)>>4) & 15
	if uint32(h) < 10 {
		goto p
	}
	o = h + 55
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, o, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = g
		goto b
	}
	i = c & 15
	if uint32(i) < 10 {
		goto r
	}
	p = i + 55
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		b = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = ae + 768
	goto c
p:
	o = h | 48
	goto q
r:
	p = i | 48
	goto s
n:
	j = -1
	goto e
}
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, j, h, f, g, k, d, r, e, s, t, u, v, w, x, y int32
	var z, A, B, C, D, l, E, n, i, b, c, F, o, p, G, H int32
	var I, J, K, L int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch q - 2 {
	case 0, 3:
		f = 22738148
		g = l1
		goto g
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 5 < uint32(j) {
		h = l1
		goto c
	}
	if int32(1)<<(uint(j)%32)&44 == 0 {
		h = l1
		goto c
	}
	h = 22738148
c:
	f = l0
	g = h
g:
	if f == g {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 1 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b = u
a:
	if b == 0 {
		goto l
	}
	c = Fn9469(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 270582939649
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	if l2 != 0 {
		goto m
	}
	p = 2950
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	return c
b:
	b = i
	goto a
h:
	k = 22738244
	if f == 22738272 {
		i = k
		goto b
	}
	if f == 22738148 {
		i = k
		goto b
	}
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = r
	goto a
e:
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	if v != e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	if w != d {
		goto f
	}
	b = 22056652
	goto a
k:
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	if s != e {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != d {
		goto e
	}
	b = 22056624
	goto a
f:
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	if x != e {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	if y == d {
		b = 22738064
		goto a
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	if z != e {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	if A == d {
		b = 22724224
		goto a
	}
p:
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	if B != e {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	if C == d {
		b = 22724252
		goto a
	}
q:
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	if D == d {
		goto r
	}
	l = 0
s:
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	if E == e {
		goto t
	}
	n = 0
u:
	i = n
	goto b
r:
	l = 22738244
	goto s
t:
	n = l
	goto u
l:
	return 0
d:
	return 0
m:
	p = l2
	goto n
}
func Fn4135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, d, f, w, x, y, z, A, B, C int32
	var g, D, E, F, G, c, H, I, h, J, K, i, L, N, e, O int32
	var P, j, k, Q, R, S, T, U, V, l, W, X, Y, Z, n, aa int32
	var ab, ac, ad, o, ae, af, ag, ah, p, ai, aj, ak, al, am, an int32
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	t = Fn9565(m, r, 9288478, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(z) <= 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto f
	}
	c = Fn9498(m, 1, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	i = m.T0[K].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto g
	}
	e = Fn9498(m, 1, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(P-8))) = e
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j != 0 {
		goto h
	}
	Fn11872(m, 8192, 8911515, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11878(m, 0, 8916315, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, k, j, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if V&1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+108))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn4099(m, ac, ag, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, d, e, x, y, z, A, B, C, D int32
	var c, g, E, F, G, H, I, h, i, J, K, j, L, k, N, l int32
	var O, P, Q, R, S, n, T, U, V, W, X, o, Y, Z, aa, ab int32
	var ac, p, ad, ae, af, ag, ah, ai, q, aj, ak, al, am, an, f, ao int32
	var ap int32
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	u = Fn9565(m, s, 8702598, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(A) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch H {
	case 0:
		h = 28
		goto c
	case 1:
		goto i
	default:
	}
	Fn9538(m, 2, 9026719, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn11878(m, 0, 8916315, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J+h)))
	j = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	if j == 0 {
		goto j
	}
	if k&4 != 0 {
		goto k
	}
d:
	f = Fn9498(m, 1, 12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ap-8))) = f
	goto b
i:
	h = 24
	goto c
j:
	if k&1 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4099(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+136))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4100(m, 8399347, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4268(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, O, P, k, p, Q, q, R, S, T, b, U, V, r, s int32
	var W, t, X, Y, u, Z, aa, v, d, ab, l, w, ac, ad, ae, af int32
	var x, i, n, ag, y, ah, z, f, ai, aj, ak, al, am, j, an, c int32
	var ao, ap, A, B, aq, C, ar, as, D, at, au, E, e, av, o, F int32
	var aw, ax, ay, az, G, g, H, aA, aB, aC, aD, aE, I, aF, J, aG int32
	var aH, aI, K, h, aJ int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if P&1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if R != 73 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	switch S - 4 {
	case 0, 12:
		goto h
	default:
	}
b:
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = aH
l:
	h = K
c:
	aJ = m.G0
	m.G0 = aJ + 32
	return h
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if T != 0 {
		j = 0
		goto d
	}
	b = Fn4248(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[47]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, _consts[47]))
	c = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	A = ap + 24
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto n
	}
	C = B
o:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	D = as ^ C
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	au = base.I32_rem_u_s(D, at)
	E = *(*int32)(unsafe.Add(a, uint32(ar+au<<2)))
	if E != 0 {
		goto p
	}
q:
	g = 0
i:
	if g == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+264)))
	if aA != 0 {
		goto e
	}
	if j != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 0
s:
	I = *(*int32)(unsafe.Add(a, _consts[45]))
	if I != 0 {
		goto t
	}
	J = 0
u:
	*(*int32)(unsafe.Add(a, _consts[52])) = H
	*(*int32)(unsafe.Add(a, _consts[46])) = J
	h = c
	goto c
a:
	return 0
m:
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	r = V + 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto v
	}
	t = s
w:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, _consts[50]))
	u = Y ^ t
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aa = base.I32_rem_u_s(u, Z)
	v = *(*int32)(unsafe.Add(a, uint32(X+aa<<2)))
	if v != 0 {
		goto x
	}
y:
	i = 0
j:
	if i == 0 {
		j = b
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+264)))
	if ag != 0 {
		j = b
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	if y != 0 {
		goto z
	}
	z = 0
A:
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		K = f
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
	h = f
	goto c
v:
	W = Fn11774(m, b)
	a = m.M
	t = W
	goto w
x:
	d = v
B:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != u {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b != l {
		goto C
	}
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae != 1 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = af
	goto j
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		d = x
		goto B
	}
	goto y
C:
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != ac {
		goto f
	}
	ad = Fn28009(m, l+16, b+16, w)
	a = m.M
	if ad != 0 {
		goto f
	}
	goto D
E:
	i = d
	goto j
z:
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah
	goto A
e:
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	h = c
	goto c
n:
	aq = Fn11774(m, c)
	a = m.M
	C = aq
	goto o
p:
	e = E
F:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != D {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != o {
		goto G
	}
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ay != 1 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = az
	goto i
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		e = G
		goto F
	}
	goto q
G:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != aw {
		goto g
	}
	ax = Fn28009(m, o+16, c+16, F)
	a = m.M
	if ax != 0 {
		goto g
	}
	goto H
I:
	g = e
	goto i
r:
	Fn4234(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn4253(m, j, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn4233(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto s
t:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF
	goto u
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, k, y, l, z, f, A, B, n, C, D, o, p, q int32
	var r, E, c, g, s, F, G, H, t, I, d, u, J, K, h, L int32
	var N, O, P, Q, R, S, T, v, w, U, V, W, X, i, e, Y int32
	var Z, aa, ab, ac, ad, ae int32
	j = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != k {
		goto d
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto e
	}
	n = 1
	C = Fn9553(m, f, b+12, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	o = f
	p = 9
	q = n
f:
	r = 0
	Fn9530(m, p, q, r, r, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = c - 24
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t < 0 {
		goto h
	}
	d = c - 88
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if J == 0 {
		goto i
	}
	h = c - 80
	L = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	O = *(*int32)(unsafe.Add(a, uint32(u)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, t, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c-60)))
	if v != 0 {
		goto k
	}
l:
	Fn11805(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4331(m, W, d, 9160821, 8418587)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		o = j
		p = k
		q = j
		goto f
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto c
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn4331(m, s, d, 9205610, 8999565)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	R = Fn28015(m, h, 9211274)
	a = m.M
	if R != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4332(m, S, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	i = v + w*12
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 == 0 {
		goto p
	}
q:
	Fn9581(m, l1, 8827883, 4, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn9577(m, l1, 8687011, 3, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9577(m, l1, 8673309, 9, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c-56)))
	if w < U {
		goto o
	}
	goto l
p:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	goto q
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, H, d, g, I, J, i, K, v, L, j, h, k, l, N, n int32
	var o, p, w, x, y, q, z, r, A, s, O, c, B, P, Q, C int32
	var D, t, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, b, ad int32
	var E, ae, F, af, ag, e int32
	var u, ah, G float64
	f = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	I = Fn11703(m, l1, d+28, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == 4 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v <= 0 {
		e = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = L
	h = f
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == l1 {
		s = h
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == N {
		goto i
	}
j:
	A = h + 1
	if v != A {
		j = j + 12
		h = A
		goto h
	}
	e = 0
b:
	m.G0 = d + 32
	return e
e:
	Fn4373(m, g, d+8, s, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b = base.B2i32(ac != 1)
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ad == 0 {
		e = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		e = b
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		e = b
		goto b
	}
c:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i < 0 {
		e = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if K <= i {
		e = f
		goto b
	}
	s = i
	goto e
i:
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = k + 16
	p = l1 + 16
	w = l
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == y {
		goto m
	}
	r = x - y
f:
	if r == 0 {
		s = h
		goto e
	}
	goto j
m:
	q = 1
	z = w - q
	if z != 0 {
		o = o + q
		p = p + q
		w = z
		goto l
	}
	r = n
	goto f
k:
	c = d + 8
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 10 {
		ab = *(*int32)(unsafe.Add(a, uint32(c)))
		c = ab + 8
		goto n
	}
	switch B - 3 {
	case 0:
		goto d
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
u:
	b = 0
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b = base.B2i32(aa != 0)
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if W == 3283 {
		goto v
	}
	X = Fn11669(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	b = X
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	b = base.B2i32(T != 0)
	goto a
d:
	b = 1
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 1 < uint32(D) {
		goto d
	}
	t = 0
	if D == t {
		b = t
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if R == 48 {
		b = t
		goto a
	}
	goto d
p:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(u, u) != 0 {
		goto w
	}
	G = u
x:
	if base.F64_ne(G, float64(0)) != 0 {
		goto d
	}
	goto u
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	b = base.B2i32(P != 0)
	goto a
w:
	Fn11645(m, 18)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	G = ah
	goto x
v:
	b = 1
	goto a
}
func Fn4731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, j, C, D, h, k, E, F, G, e int32
	var l, i, n, o, H, p, q, f, c, I, r, g, s, t, u, d int32
	var J, v, K, L int32
	var N, O, P, Q, R, S, T int64
	_ = K
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	y = Fn9565(m, x, 9005980, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == -1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if j == 0 {
		goto f
	}
	if 4 < uint32(j) {
		goto g
	}
	Fn4834(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	e = F
	l = k
	i = G
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	switch n {
	case 0:
		t = i
		goto e
	default:
		p = e
		q = n
	case 10:
		goto i
	}
j:
	if q&255 != 6 {
		goto k
	}
	f = 9111852
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch I - 8 {
	case 0:
		goto l
	default:
		d = f
	case 3:
		goto m
	case 7:
		goto n
	}
a:
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	v = 0
	K = Fn10008(m, J, v, d, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	return
f:
	d = 9111573
	goto a
g:
	d = 9111431
	goto a
e:
	u = l - 1
	if u != 0 {
		e = e + (E<<1&8 ^ 24)
		l = u
		i = t
		goto h
	}
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = H
	goto j
k:
	d = 9111709
	goto a
b:
	s = g | i
	*(*int32)(unsafe.Add(a, _consts[55])) = s
	t = s
	goto e
n:
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	T = *(*int64)(unsafe.Add(a, uint32(c+23)))
	if S^5070864409246712659|(T^4993719366249630022) != 0 {
		d = f
		goto a
	}
	g = 8
	goto b
m:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	r = c + 19
	P = *(*int64)(unsafe.Add(a, uint32(r)))
	if O^6869206888896087378|(P^5283379180784010581) == 0 {
		g = 2
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	R = *(*int64)(unsafe.Add(a, uint32(r)))
	if Q^5647325161550136147|(R^4993719366686363721) != 0 {
		d = f
		goto a
	}
	g = 4
	goto b
l:
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if N != 5065499905268664400 {
		d = f
		goto a
	}
	g = 1
	goto b
}
func Fn4998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, r, H, f, I, l, g, s, n, c, h, J, t, K, o int32
	var p, u, v, w, i, x, j, y, L, d, z, N, O, P, A, B int32
	var Q, R, S, T, U, V, W, X, Y, e, Z, C, aa, ab, ac, ad int32
	var D, k, ae, af, q, ag, ah, E, ai, F, aj int32
	var ak int64
	_ = U
	G = m.G0
	b = G - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(r) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto i
	}
	A = s
j:
	if A&255 == 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn9530(m, 4, 1, R+16, 0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	Fn9529(m, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, _consts[58]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9651(m, W, X, 8819408, 6, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&-1008 != 0 {
		goto f
	}
	Fn11215(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	if ad != 0 {
		goto b
	}
	D = l - 16
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 1 {
		goto m
	}
	q = Fn4973(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-12))) = q
	*(*int32)(unsafe.Add(a, uint32(D))) = 22790060
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = Fn11258(m, ah+44, 8790326, 8)
	a = m.M
	if E != 0 {
		goto n
	}
	F = 0
o:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l-8))) = uint8(aj)
	goto b
e:
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	U = Fn9574(m, b, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	if c == 0 {
		d = n
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if h == c {
		d = n
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto p
	}
	w = h
q:
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(i == c)
	if i == c {
		j = x
		goto d
	}
	if i != 0 {
		w = i
		goto q
	}
	j = x
d:
	y = j
r:
	if y == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	d = L
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if z&65280 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	goto c
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = P
	goto j
p:
	t = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if t == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = K
	p = t - 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = base.B2i32(u == c)
	if u == c {
		j = v
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	j = v
	goto d
t:
	y = 0
	goto r
k:
	Fn9530(m, 9, 1, 0, 19, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	Fn11600(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
m:
	ak = *(*int64)(unsafe.Add(a, uint32(k-8)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ak
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ai
	goto o
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, b, s, t, u, v, w, d, x, j, y, z, A, B, C int32
	var D, h, k, E, l, F, G, H, I, n, J, K, L, f, N, O int32
	var P, o, Q, R, S, i, T, p, U, V, W, g, X, Y, Z, q int32
	var aa, c int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9357320
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch s - 1 {
	case 0:
		goto d
	case 1, 2:
		c = e
		goto a
	case 3:
		goto e
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch t - 6 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	d = Fn11655(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	j = d + 16
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn9500(m, j, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	h = 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	if k&128 != 0 {
		goto j
	}
	Fn9443(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
e:
	i = 1
	Fn2934(m, b, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	V = Fn9500(m, p+16, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 != 0 {
		c = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	q = Z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		c = i
		goto a
	}
	Fn9443(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = i
	goto a
d:
	G = Fn8040(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	Fn8035(m, b, l1, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = Fn9500(m, n+16, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8042(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8414900
	c = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8492657
	c = e
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u + 16
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	c = e
	goto a
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	c = e
	goto a
j:
	Fn28045(m, d)
	a = m.M
	c = h
	goto a
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, w, j, b, o, x, y, p, z, A, B, q, C, D int32
	var E, f, g, F, k, G, h, H, I, l, J, K, L, N, O, d int32
	var e, P, Q, n, R, r, i, S, T, s, U, V, W, t int32
	_, _ = N, V
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = A + int32(uint32(B)>>14)&1
	if q == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	f = C
	g = 0
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F&4 != 0 {
		goto g
	}
	l = b
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	N = Fn9574(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Fn9463(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(base.B2i32(uint32(g) < uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(d-16))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = Q
	if J != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = s
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = Fn11309(m, U, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = g + 1
	if q != t {
		f = f + 20
		g = t
		goto f
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	Fn11878(m, p, 8491231, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	if x == y {
		goto b
	}
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
g:
	k = Fn9474(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.MemoryCopy(m, k, b, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if H&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	l = k
	goto h
o:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto p
i:
	n = *(*int32)(unsafe.Add(a, uint32(j-32)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(d-32))) = n
	goto j
k:
	s = 6
	goto l
}
func Fn6218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, R, S, n, o, T, p, q, r, s, t, u, v, U, c, j int32
	var b, w, V, W, x, X, g, Y, Z, aa, y, ab, ac, z, ad, A int32
	var e, B, C, d, ae, D, af, k, l, E, F, G, h, H, i, I int32
	var J, ag, K, L, ah, N, ai, O, aj, ak, al, P, am, an, ao, ap int32
	var aq, Q, ar, as, at, au int32
	_, _ = aj, as
	f = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < f {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto i
	}
	if n == 0 {
		c = f
		goto c
	}
	q = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto j
	}
	if r == 1 {
		c = f
		goto c
	}
	s = 9
	t = q
	u = 19
	v = 1
k:
	Fn9530(m, s, v, 0, u, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	au = m.G0
	m.G0 = au + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&16 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn9661(m, Z, aa, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	o = 1
	Fn9529(m, 0, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		s = o
		t = p
		u = f
		v = p
		goto k
	}
b:
	return
j:
	c = q
	goto c
n:
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
	as = Fn9987(m, ar, 8676830, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
f:
	goto a
l:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if w != 0 {
		goto o
	}
p:
	x = 0
	Fn11878(m, x, 8491231, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = *(*int32)(unsafe.Add(a, _consts[61]))
	if V == W {
		goto f
	}
	goto p
e:
	if c == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = j - 12
	if g != 0 {
		goto r
	}
	C = B
s:
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if e != d {
		goto t
	}
	K = A
	L = e
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != ah {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N < 16 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N+K)+8)))
	if ai != 0 {
		goto v
	}
	O = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto a
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ac != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
x:
	z = 3
	goto y
q:
	Fn9537(m, 1, 8549339, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
g:
	aj = 25638380
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, _consts[62])) = al
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+40))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, am, 2, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ak
	if ap != 0 {
		goto z
	}
	Q = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto f
r:
	C = g + 20
	goto s
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto B
	}
	G = e
C:
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(h == d)
	if h == d {
		i = H
		goto d
	}
	if h != 0 {
		G = h
		goto C
	}
	i = H
d:
	I = i
D:
	if I == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = J
	L = ag
	goto u
B:
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = af
	l = D - 1
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = base.B2i32(E == d)
	if E == d {
		i = F
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto F
	}
	i = F
	goto d
E:
	I = 0
	goto D
v:
	O = 3
	goto w
z:
	Q = 3
	goto A
}
func Fn6309(m *base.Module) {
	a := m.M
	var k, z, b, l, f, n, A, B, C, D, E, F, o, p, g, q int32
	var G, H, I, J, h, d, K, L, r, N, e, O, P, s, Q, c int32
	var t, R, u, S, T, v, w, i, x, y, U, j, V, W int32
	var X int64
	_, _ = E, I
	k = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	l = -1
	f = k
	n = k
f:
	if l != 1 {
		goto g
	}
	g = f
	q = n
h:
	if q == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[63])) = g
	h = g
k:
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	if d != 0 {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	if e != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	if c == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
p:
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	m.G0 = b + 192
	return
a:
	T = int32(m.ExcTag)
	X = int64(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if A != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	if C == 0 {
		goto v
	}
w:
	E = 25638312
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = b + 16
	o = b + 16
	p = b + 12
	if p == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	g = F
	q = 0
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	Fn11805(m, 25551872)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto u
v:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if D&1 == 0 {
		h = f
		goto k
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	G = *(*int32)(unsafe.Add(a, _consts[71]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9443(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	goto m
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9443(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	goto o
q:
	Fn28045(m, c)
	a = m.M
	goto b
r:
	v = int32(X)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if y == 0 {
		goto e
	}
	if x == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == x {
		goto y
	}
	j = 0
z:
	if j != 0 {
		goto A
	}
	Fn12165(m, i, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j = y
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+188))
	l = j
	f = V
	n = w
	goto f
}
func Fn6436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, g, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, h, G, H, I, J, K, L, N, j, k, l, O, P, Q int32
	var R, S, T, U, V, c, W, X, Y, i, Z, d, aa, ab, ac, n int32
	var ad, ae, o, e, af, p, q, ag int32
	_, _, _, _, _, _ = E, G, I, K, N, X
	f = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(f)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 34
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	u = Fn9565(m, t, 8994821, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B < 0 {
		goto e
	}
	E = 25697564
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	h = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = h
	G = 25697552
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = h
	I = 25697568
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = h
	K = 25697572
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	N = 25697560
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = k + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if O == 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = Fn12385(m, l, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
g:
	*(*int32)(unsafe.Add(a, _consts[72])) = F
	*(*int32)(unsafe.Add(a, _consts[73])) = H
	*(*int32)(unsafe.Add(a, _consts[74])) = J
	*(*int32)(unsafe.Add(a, _consts[75])) = L
	*(*int32)(unsafe.Add(a, _consts[76])) = j
	if j == 0 {
		goto h
	}
i:
	if c == 0 {
		goto j
	}
	i = g - 72
	Fn6437(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(g-52))) = n
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*int32)(unsafe.Add(a, uint32(g-48))) = ad
	Fn399(m, i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto c
	}
	e = o
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af == 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		e = p
		goto m
	}
c:
	q = 0
o:
	Fn397(m, i, q, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9541(m, y, 1, 8751287, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9541(m, C, 4, 8751287, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = Fn12384(m, l, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Q
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto i
j:
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	X = Fn9987(m, W, 9081772, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 == 0 {
		goto p
	}
q:
	n = d
	goto l
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	goto q
n:
	q = e
	goto o
}
func Fn6510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, i, B, C, D, c, E int32
	var d, f, k, F, l, G, n, g, o, h, p, H, I, J, K, L int32
	var q, N int32
	var r, e, j, O int64
	_, _ = C, K
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	u = Fn9565(m, t, 8514543, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 32 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 4294967271 <= uint32(i) {
		goto h
	}
	c = Fn9490(m, i&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	f = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if uint64(r) < 64 {
		goto c
	}
	e = r + -64
	if 4294967231 < uint64(e) {
		goto c
	}
	l = k - -64
	G = Fn27513(m, k, l, e, F)
	a = m.M
	if G == 0 {
		goto i
	}
	if d == 0 {
		goto c
	}
	n = base.I32_wrap_i64(e)
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), n)
c:
	if f == 0 {
		h = -1
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	p = -1
j:
	if p != 0 {
		goto k
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(j) <= 4294967270 {
		goto l
	}
e:
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	K = Fn9987(m, J, 8424513, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn6481(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, z, 2, 8748634, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	C = Fn9987(m, B, 8424513, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	p = h
	goto j
i:
	if f != 0 {
		goto m
	}
n:
	g = 0
	if d == g {
		h = g
		goto d
	}
	o = base.I32_wrap_i64(e)
	if o == 0 {
		h = g
		goto d
	}
	base.MemoryCopy(m, d, l, o)
	h = g
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(f))) = e
	goto n
k:
	Fn9443(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(N)
	goto b
l:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if uint64(j) <= uint64(O) {
		goto o
	}
	goto e
	goto e
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, r, s, e, f, t, j, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, g, K, L, N, O, h, P, i int32
	var k, Q, R, c, S, T, U, V, l, W, n, X, Y, o, Z, aa int32
	var ab, ac, ad, ae, p, af, q, ag, ah, ai, aj int32
	_, _, _, _, _, _ = v, y, H, aa, ac, ai
	d = m.G0
	b = d + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if j&1 != 0 {
		goto e
	}
	if j&2 != 0 {
		goto f
	}
	A = Fn11261(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = Fn11544(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11286(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11308(m, G, d+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	N = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn9577(m, b, 8537559, 5, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = Fn11264(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if 0 < g {
		goto g
	}
h:
	Fn9584(m, b, 8504820, 13, d+-16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = Fn11308(m, ah, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
d:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	v = Fn9987(m, u, 9224305, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	y = Fn9987(m, x, 9224943, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	i = 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c = Q + R*i
	if l2 != 0 {
		goto j
	}
	ac = Fn11308(m, h, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
c:
	q = i + 1
	if g != q {
		i = q
		goto i
	}
	goto h
j:
	S = Fn11261(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9584(m, d+-32, 8999763, 4, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V != 0 {
		goto k
	}
l:
	n = c + 16
	Fn9584(m, d+-32, 8393060, 8, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Y != 0 {
		goto m
	}
n:
	aa = Fn11308(m, h, d+-32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	goto n
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, e, i, A, o, p, q, j, B, k, r, C, D, d, s int32
	var t, f, u, E, g, F, h, l, G, v, H, n, I, w, J, K int32
	var L, N, O, x, P, Q, R, S, y, b int32
	z = m.G0
	c = z - 32
	m.G0 = c
	e = -1
	i = Fn11258(m, l0, 8537559, 5)
	a = m.M
	if i == 0 {
		b = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 4 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if l3 != 0 {
		goto d
	}
	if o != 0 {
		b = e
		goto a
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	j = Fn11258(m, l0, 8504820, 13)
	a = m.M
	if j == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if B != 7 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r != 0 {
		goto f
	}
g:
	b = 0
a:
	m.G0 = c + 32
	return b
d:
	p = o & 3
	if p != 0 {
		q = p
		goto e
	}
	b = e
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = D
	s = r
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if t == 0 {
		goto b
	}
	if l3 != 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if O != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn6895(m, Q, d, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if S != 0 {
		b = -1
		goto a
	}
b:
	y = s - 1
	if y != 0 {
		d = d + (C<<1&8 ^ 24)
		s = y
		goto h
	}
	goto g
i:
	f = -1
	if t != 7 {
		b = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if E != 2 {
		b = f
		goto a
	}
	g = Fn11258(m, u, 8999763, 4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn11258(m, F, 8393060, 8)
	a = m.M
	if g == 0 {
		b = f
		goto a
	}
	if h == 0 {
		b = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if v&65280 != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if w&65280 != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn6895(m, K, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if N != 0 {
		b = f
		goto a
	}
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	goto o
c:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	goto k
}
func Fn7192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, g, W, w, X, Y, Z, aa, ab, ac, h, n, x, ad, ae int32
	var f, y, z, A, af, i, B, ag, ah, ai, aj, ak, C, al, c, d int32
	var D, o, j, am, p, q, e, E, r, F, s, G, t, H, I, J int32
	var u, an, K, v, L, N, k, ao, b, ap, aq, ar, as, at, au, av int32
	var O, aw, P, ax, Q, ay, az, aA, R, S, T, U, aB int32
	_, _, _ = ai, aq, as
	l = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 2 {
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ab = Fn11264(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	h = l0 - -64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != 0 {
		goto i
	}
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ax == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + aA
e:
	m.G0 = g + 16
	return
f:
	Fn9530(m, S, T, 0, U, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
g:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		R = l
		S = 1
		T = l
		U = l
		goto f
	}
a:
	return
h:
	R = l0 + 48
	S = 9
	T = 1
	U = 6
	goto f
i:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = ae
	y = x
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch z {
	case 0:
		goto c
	default:
		i = f
		B = z
	case 10:
		goto l
	}
m:
	switch B&255 - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	C = Fn11655(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = C
	d = C
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto q
	}
r:
	p = d + 16
	q = g + 12
	e = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(E == 45)
	F = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		b = e
		goto b
	}
	G = j - r
	if 10 < G {
		b = e
		goto b
	}
	if base.B2i32(G == 10)&base.B2i32(51 <= s) != 0 {
		b = e
		goto b
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if E == 45 {
		goto s
	}
	H = 1
t:
	if j != H {
		goto u
	}
	k = t
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 45 {
		goto w
	}
	if k < 0 {
		b = e
		goto b
	}
x:
	b = 1
b:
	if b == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = Fn11304(m, D, ap, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	if c == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	O = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	P = y - 1
	if P != 0 {
		f = f + (ad<<1&8 ^ 24)
		y = P
		goto k
	}
	goto j
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	i = A + 8
	B = af
	goto m
o:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	d = ak
	goto p
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = Fn11304(m, ag, ah, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
d:
	as = Fn11291(m, D, d, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
q:
	if o != 45 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((am-58)&255) < 246 {
		goto d
	}
	goto r
s:
	H = 2
	goto t
u:
	I = r ^ -1 + j
	J = t
	u = F + 1
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = (an - 48) & 255
	if 9 < uint32(K) {
		b = e
		goto b
	}
	v = J*10 + K
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	L = 1
	N = I - L
	if N != 0 {
		I = N
		J = v
		u = u + L
		goto z
	}
	k = v
	goto v
w:
	if k-1 < 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - k
	goto x
}
func Fn7729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bl, bS, b, bm, bn, bT, a9, bU, bV, bo, bp, bW, ba, bq, br, bs int32
	var bt, bu, bX, bb, bc, bd, be, bY, bf, h, bv, d, bZ, b0, b1, b2 int32
	var e, bw, g, i, O, bg, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aR, j, k, aS, l, aT int32
	var n, o, p, q, r, s, t, u, v, w, aj, x, y, aU, z, aV int32
	var A, aW, B, C, D, E, F, G, H, I, J, K, L, ak, aX, bx int32
	var al, am, aY, an, ao, aZ, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, f, a0, aC, a1, aD, a2, aE, a3, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, a4, bh, by, bz, bA, bB, bC, bD, bE, bi, bF int32
	var c, aP, bG, bH, bj, b3, bI, a5, bJ, b4, b5, bK, bL, bM, bN, bO int32
	var b6, b7, b8, b9, a6, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, N, cs, ct, aQ, cu, bP, a7, a8, bQ int32
	var cv, cw, bk, cx, cy, bR, cz int32
	var cA, cB int64
	_, _ = b4, b7
	bl = 0
	bS = m.G0
	b = bS - 176
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bm-3) <= 4294967293 {
		goto g
	}
	a9 = l0 + 48
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bU == 6 {
		goto h
	}
	bo = 1
	bp = Fn9547(m, a9, bo)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bp != 0 {
		ba = bp
		goto c
	}
	bb = 9
	bc = a9
	bd = bo
	be = 4
d:
	Fn9530(m, bb, bd, 0, be, bc)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
e:
	m.G0 = b + 176
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -1167088121787636991
	h = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = int32(uint32(h) >> 29)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h & 536870911
	bv = ba + 16
	if uint32(h) < 64 {
		goto i
	}
	d = b + 24
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = bv
	bw = h & -64
	g = b1
	i = b0
	O = bZ
	bg = b2
j:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = P
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = S
	T = 12
	U = *(*int32)(unsafe.Add(a, uint32(e+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = U
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(e+V)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = W
	X = 20
	Y = *(*int32)(unsafe.Add(a, uint32(e+X)))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e+52)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e+56)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ai
	aR = 7
	j = base.I32_rotl(P+(bg+(g&(i^O)^O))-680876936, aR) + g
	k = base.I32_rotl(O+R+(j&(g^i)^i)-389564586, T) + j
	aS = 17
	l = base.I32_rotl(i+S+(k&(j^g)^g)+606105819, aS) + k
	aT = 22
	n = base.I32_rotl(g+U+(l&(j^k)^j)-1044525330, aT) + l
	o = base.I32_rotl(j+W+(n&(k^l)^k)-176418897, aR) + n
	p = base.I32_rotl(k+Y+(o&(n^l)^l)+1200080426, T) + o
	q = base.I32_rotl(Z+l+(p&(n^o)^n)-1473231341, aS) + p
	r = base.I32_rotl(n+aa+(q&(o^p)^o)-45705983, aT) + q
	s = base.I32_rotl(o+ab+(r&(p^q)^p)+1770035416, aR) + r
	t = base.I32_rotl(p+ac+(s&(r^q)^q)-1958414417, T) + s
	u = base.I32_rotl(ad+q+(t&(r^s)^r)-42063, aS) + t
	v = base.I32_rotl(r+ae+(u&(s^t)^s)-1990404162, aT) + u
	w = base.I32_rotl(s+af+(v&(t^u)^t)+1804603682, aR) + v
	aj = base.I32_rotl(t+ag+(w&(v^u)^u)-40341101, T) + w
	x = base.I32_rotl(ah+u+(aj&(v^w)^v)-1502002290, aS) + aj
	y = base.I32_rotl(v+ai+(x&(w^aj)^w)+1236535329, aT) + x
	aU = 5
	z = base.I32_rotl(w+R+((y^x)&aj^x)-165796510, aU) + y
	aV = 9
	A = base.I32_rotl(aj+Z+((z^y)&x^y)-1069501632, aV) + z
	aW = 14
	B = base.I32_rotl(ae+x+((A^z)&y^z)+643717713, aW) + A
	C = base.I32_rotl(y+P+((A^B)&z^A)-373897302, X) + B
	D = base.I32_rotl(z+Y+((C^B)&A^B)-701558691, aU) + C
	E = base.I32_rotl(A+ad+((D^C)&B^C)+38016083, aV) + D
	F = base.I32_rotl(ai+B+((E^D)&C^D)-660478335, aW) + E
	G = base.I32_rotl(C+W+((E^F)&D^E)-405537848, X) + F
	H = base.I32_rotl(D+ac+((G^F)&E^F)+568446438, aU) + G
	I = base.I32_rotl(E+ah+((H^G)&F^G)-1019803690, aV) + H
	J = base.I32_rotl(U+F+((I^H)&G^H)-187363961, aW) + I
	K = base.I32_rotl(G+ab+((I^J)&H^I)+1163531501, X) + J
	L = base.I32_rotl(H+ag+((K^J)&I^J)-1444681467, aU) + K
	ak = base.I32_rotl(I+S+((L^K)&J^K)-51403784, aV) + L
	aX = base.I32_rotl(aa+J+((ak^L)&K^L)+1735328473, aW) + ak
	bx = ak ^ aX
	al = base.I32_rotl(K+af+(L&bx^ak)-1926607734, X) + aX
	am = base.I32_rotl(L+Y+(bx^al)-378558, Q) + al
	aY = 11
	an = base.I32_rotl(ak+ab+(al^aX^am)-2022574463, aY) + am
	ao = base.I32_rotl(ae+aX+(am^al^an)+1839030562, V) + an
	aZ = 23
	ap = base.I32_rotl(al+ah+(am^an^ao)-35309556, aZ) + ao
	aq = base.I32_rotl(am+R+(ap^(an^ao))-1530992060, Q) + ap
	ar = base.I32_rotl(an+W+(ap^ao^aq)+1272893353, aY) + aq
	as = base.I32_rotl(aa+ao+(aq^ap^ar)-155497632, V) + ar
	at = base.I32_rotl(ap+ad+(aq^ar^as)-1094730640, aZ) + as
	au = base.I32_rotl(aq+ag+(at^(ar^as))+681279174, Q) + at
	av = base.I32_rotl(ar+P+(at^as^au)-358537222, aY) + au
	aw = base.I32_rotl(U+as+(au^at^av)-722521979, V) + av
	ax = base.I32_rotl(at+Z+(au^av^aw)+76029189, aZ) + aw
	ay = base.I32_rotl(au+ac+(ax^(av^aw))-640364487, Q) + ax
	az = base.I32_rotl(av+af+(ax^aw^ay)-421815835, aY) + ay
	aA = base.I32_rotl(ai+aw+(ay^ax^az)+530742520, V) + az
	aB = base.I32_rotl(ax+S+(ay^az^aA)-995338651, aZ) + aA
	f = -1
	a0 = 6
	aC = base.I32_rotl(ay+P+(aB|(az^f)^aA)-198630844, a0) + aB
	a1 = 10
	aD = base.I32_rotl(az+aa+(aC|(aA^f)^aB)+1126891415, a1) + aC
	a2 = 15
	aE = base.I32_rotl(ah+aA+(aD|(aB^f)^aC)-1416354905, a2) + aD
	a3 = 21
	aF = base.I32_rotl(aB+Y+(aE|(aC^f)^aD)-57434055, a3) + aE
	aG = base.I32_rotl(aC+af+(aF|(aD^f)^aE)+1700485571, a0) + aF
	aH = base.I32_rotl(aD+U+(aG|(aE^f)^aF)-1894986606, a1) + aG
	aI = base.I32_rotl(ad+aE+(aH|(aF^f)^aG)-1051523, a2) + aH
	aJ = base.I32_rotl(aF+R+(aI|(aG^f)^aH)-2054922799, a3) + aI
	aK = base.I32_rotl(aG+ab+(aJ|(aH^f)^aI)+1873313359, a0) + aJ
	aL = base.I32_rotl(aH+ai+(aK|(aI^f)^aJ)-30611744, a1) + aK
	aM = base.I32_rotl(Z+aI+(aL|(aJ^f)^aK)-1560198380, a2) + aL
	aN = base.I32_rotl(aJ+ag+(aM|(aK^f)^aL)+1309151649, a3) + aM
	aO = base.I32_rotl(aK+W+(aN|(aL^f)^aM)-145523070, a0) + aN
	a4 = base.I32_rotl(aL+ae+(aO|(aM^f)^aN)-1120210379, a1) + aO
	bh = base.I32_rotl(S+aM+(a4|(aN^f)^aO)+718787259, a2) + a4
	by = g + bh + base.I32_rotl(aN+ac+(bh|(aO^f)^a4)-343485551, a3)
	bz = bh + i
	bA = a4 + O
	bB = aO + bg
	bC = -64
	bD = e - bC
	bE = bw + bC
	if bE != 0 {
		e = bD
		bw = bE
		g = by
		i = bz
		O = bA
		bg = bB
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	bi = h & 63
	bF = bD
k:
	if bi != 0 {
		goto l
	}
m:
	c = b + 24
	aP = b + 48
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 63
	bj = bG & bH
	b3 = 128
	*(*uint8)(unsafe.Add(a, uint32(aP+bj))) = uint8(b3)
	bI = bj + 1
	a5 = bj ^ bH
	if 7 < uint32(a5) {
		goto n
	}
	if a5 != 0 {
		goto o
	}
p:
	bJ = 64
	b4 = Fn7730(m, c, aP, bJ)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = bJ
	bL = b5
	bM = 0
q:
	bN = bK - 8
	if bN != 0 {
		goto r
	}
s:
	bO = bL << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bO
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b6
	b7 = Fn7730(m, c, aP, 64)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = 8
	ca = int32(uint32(b9) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = int32(uint32(ce) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = int32(uint32(cj) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cp = int32(uint32(co) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cr)
	Fn22827(m, c, 152)
	a = m.M
	if bf != 0 {
		goto t
	}
	aQ = Fn9468(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	bP = 16
	a7 = aQ + bP
	a8 = b
	bQ = bP
u:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cv)>>4))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cw)
	bk = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+bk))) = uint8(cy)
	bR = bQ - bk
	if bR != 0 {
		a7 = a7 + 2
		a8 = a8 + bk
		bQ = bR
		goto u
	}
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+48)) = uint8(cz)
	goto e
v:
	bf = base.B2i32(bu != 0)
	goto b
f:
	bf = 0
	goto b
g:
	bn = 1
	Fn9529(m, bn, 2)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		bb = bn
		bc = bl
		bd = bl
		be = 0
		goto d
	}
a:
	return
c:
	bq = 1
	if bm == bq {
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 3 {
		bf = bq
		goto b
	}
	bs = 2
	if br == bs {
		goto f
	}
	bt = l0 - -64
	bu = Fn9550(m, bt, 2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bu != 2 {
		goto v
	}
	bb = 9
	bc = bt
	bd = 2
	be = bs
	goto d
h:
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = bV
	goto c
i:
	bi = h
	bF = bv
	goto k
l:
	base.MemoryCopy(m, b+48, bF, bi)
	goto m
n:
	bK = a5
	bL = bG
	bM = bI
	goto q
o:
	base.MemoryFill(m, aP+bI, int32(0), a5)
	goto p
r:
	base.MemoryFill(m, aP+bM, int32(0), bN)
	goto s
t:
	N = Fn9466(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(N))) = 94489280513
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+32)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	cA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cB
	goto e
}
func Fn7971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, J, i, K, L, u, v, N, w, e, x, y, z int32
	var A, O, j, k, l, n, P, o, f, p, q, Q, d, R, S, B int32
	var C, T, U, V, W, D, E, X, Y, Z, aa, r, ab, F int32
	var G, H, I, s, t, ac, ad, ae, af int64
	_ = R
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto h
	}
	u = 1
	v = Fn9547(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto d
	}
	j = i
	k = u
	l = 4
	n = 9
e:
	Fn9530(m, n, k, 0, l, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = b - -64
	return
b:
	q = c + -16
	Q = m.G0
	d = Q - 16
	m.G0 = d
	if q != 0 {
		goto j
	}
k:
	m.G0 = d + 16
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ac = *(*int64)(unsafe.Add(a, _consts[82]))
	if t != ac {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, _consts[83]))
	if s == ad {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, _consts[83])) = s
	*(*int64)(unsafe.Add(a, _consts[82])) = t
	ae = base.I64_rem_s(s, int64(1048576))
	B = base.I32_wrap_i64(ae)
	C = base.I32_wrap_i64(t)
	if p != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Z = Fn11854(m, 0, 8421561, c+-32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ab&64 != 0 {
		goto o
	}
	F = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto i
c:
	f = o
	p = 0
	goto b
q:
	f = e
	p = base.B2i32(A != 0)
	goto b
f:
	Fn9529(m, 0, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		j = g
		k = g
		l = g
		n = 1
		goto e
	}
a:
	return
g:
	o = 9357320
	goto c
d:
	e = w + 16
	if h != 2 {
		o = e
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 3 {
		f = e
		p = 1
		goto b
	}
	y = 2
	if x == y {
		o = e
		goto c
	}
	z = l0 - -64
	A = Fn9550(m, z, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if A != 2 {
		goto q
	}
	j = z
	k = 2
	l = y
	n = 9
	goto e
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	w = L
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	R = Fn27780(m, 0, 1000, d+8)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(q))) = I
	S = base.I32_div_u_s(base.I32_wrap_i64(G-I*H), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(S)
	goto k
m:
	T = Fn4941(m, c+-20, 4, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto r
	}
	af = Fn4980(m, 25547750)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = base.I32_wrap_i64(af)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = D
s:
	*(*float64)(unsafe.Add(a, uint32(c+-48))) = base.F64_mul(base.F64_div(base.F64_convert_i32_u(E), float64(4.294967295e+09)), float64(10))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	X = Fn11854(m, 0, 9101965, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = X
	goto n
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = V
	goto s
o:
	F = 6
	goto p
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, i, e, j, c, k, d, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, g int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, f, f, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		g = f
		goto c
	}
	c = Fn9462(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	d = Fn9498(m, 1, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 6 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 6 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 6 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 0, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J == 6 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+52))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 4 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+60))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y == 6 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 0, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af == 6 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 0, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am == 6 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.T0[aq].(func(*base.Module, int32))(m, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9443(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.T0[av].(func(*base.Module, int32))(m, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9443(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn8081(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = 0
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	goto s
}
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, g, A, s, B, C, j, D, E, F, G, H, I, J, K int32
	var t, p, u, L, k, b, N, q, h, O, v, r, l, P, w, n int32
	var e, Q, R, i, S, T, f, U, x, V, W, o, X, y, Y, c int32
	d = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if 2 <= uint32(l1) {
		goto g
	}
	p = l0
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	L = Fn8282(m, u, p, 2147483647, g+12)
	a = m.M
	if L != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 2147483647 {
		c = d
		goto a
	}
	b = Fn9490(m, k&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	O = Fn8282(m, h, p, k+1, q)
	a = m.M
	if O == q {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&64 != 0 {
		c = d
		goto a
	}
	if y&128 != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = d
a:
	m.G0 = g + 16
	return c
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if A == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if K != 0 {
		goto m
	}
	t = 0
n:
	p = l0 + t
	goto h
k:
	s = l0 + 168
	Fn8258(m, l0, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if C == 0 {
		goto c
	}
	j = l0 + 84
	D = Fn8244(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = Fn8262(m, j, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto c
	}
	Fn8272(m, j, 23096680)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		base.MemoryFill(m, j, int32(0), int32(84))
		c = d
		goto a
	}
b:
	return 0
c:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(J)
	goto l
m:
	t = 84
	goto n
i:
	if l2 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = 0
	if v == r {
		n = r
		goto d
	}
	l = v
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l+(h-1)))))
	if 35 != P {
		goto q
	}
	n = h + l - 1
d:
	if n == 0 {
		goto r
	}
	e = n - h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 1 {
		goto e
	}
	i = Fn9495(m, b, 1, e, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T & -513
	o = i
f:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o)+16)) = uint8(X)
	c = o
	goto a
o:
	c = b
	goto a
q:
	w = l - 1
	if w != 0 {
		l = w
		goto p
	}
	n = r
	goto d
r:
	c = b
	goto a
e:
	f = Fn9490(m, e&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = e + 1
	if x != 0 {
		goto s
	}
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		o = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W - 1
	o = f
	goto f
s:
	base.MemoryCopy(m, f+16, h, x)
	goto t
j:
	Fn28045(m, b)
	a = m.M
	c = d
	goto a
}
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, C, l, D, E, c, F, G, n, H, o, i, I, p, q int32
	var r, s, t, J, j, d, u, f, g, K, L, v, N, O, P, Q int32
	var R, w, h, S, k, T, e, x, y, z, U, A, V, W, X, Y int32
	var Z, aa, ab, ac int32
	var ad int64
	B = m.G0
	b = B - 48
	m.G0 = b
	Fn3559(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	D = Fn3562(m, 25634244, l, l2, l0, l1, l, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	if D == 0 {
		i = c
		goto d
	}
	if c != 0 {
		goto e
	}
	o = 0
f:
	i = o
d:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	if I == 0 {
		goto g
	}
h:
	Fn9518(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return i
a:
	return 0
e:
	Fn3563(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n = Fn2989(m, G, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = n
	o = n
	goto f
g:
	p = l4 | base.B2i32(i != 0)
	if p != 0 {
		goto i
	}
	q = 1
j:
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	if r != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23161624
	e = 0
m:
	if p == 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
	Fn11805(m, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	q = l3
	goto j
q:
	Fn11805(m, b+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
r:
	t = Fn11264(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == j {
		k = j
		goto c
	}
	f = 0
	g = j
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = K + L*f
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = Fn8193(m, t, N, O, b+44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto t
	}
	w = R
u:
	if P != 0 {
		goto v
	}
	h = g
w:
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	if S != 0 {
		k = h
		goto c
	}
	if f != u-1 {
		f = f + 1
		g = h
		goto s
	}
	k = h
c:
	if d != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	if T != 0 {
		goto q
	}
	e = k
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s != 0 {
		goto r
	}
	goto l
t:
	w = g
	goto u
v:
	h = w
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto y
n:
	if e != 0 {
		goto z
	}
	x = 9357320
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if e != 0 {
		goto B
	}
	y = 9357320
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if e != 0 {
		goto D
	}
	z = 9357320
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	A = Fn10008(m, U, 0, 8558762, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Fn9651(m, W, A, 8515749, 6, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
z:
	x = 9260379
	goto A
B:
	y = e
	goto C
D:
	z = 9260179
	goto E
p:
	Fn11805(m, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	goto b
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, c, F, G, w, g, h, x, ag, ah, H, I, J, q, r int32
	var ai, aj, ak, K, y, L, z, i, j, A, al, am, N, O, P, s int32
	var t, an, ao, ap, Q, B, R, C, k, l, D, aq, ar, S, T, U int32
	var u, v, as, at, au, E, V, n, av, W, aw, b, ax, X, Y, Z int32
	var ay, aa, az, aA, ab, ac, aB, d, ad, aC, aD, aE, o, aF, aG, e int32
	var aH, ae, aI, aJ, p int32
	f = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	F = 9206933
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G == f {
		q = F
		r = f
		goto c
	}
	w = l2 + 1
	g = F
	h = G
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto m
	}
	if h == x {
		goto f
	}
	ag = Fn27873(m, h)
	a = m.M
	ah = Fn27873(m, x)
	a = m.M
	if ag == ah {
		goto f
	}
	q = g
	r = h
c:
	ai = Fn27873(m, r)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ak = Fn27873(m, aj)
	a = m.M
	if ai-ak == 0 {
		E = 23098464
		goto g
	}
	K = 9090209
	y = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if L == y {
		s = K
		t = y
		goto d
	}
	z = l2 + 1
	i = K
	j = L
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		goto o
	}
	if j == A {
		goto h
	}
	al = Fn27873(m, j)
	a = m.M
	am = Fn27873(m, A)
	a = m.M
	if al == am {
		goto h
	}
	s = i
	t = j
d:
	an = Fn27873(m, t)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = Fn27873(m, ao)
	a = m.M
	if an-ap == 0 {
		E = 23098476
		goto g
	}
	Q = 9165880
	B = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if R == B {
		u = Q
		v = B
		goto e
	}
	C = l2 + 1
	k = Q
	l = R
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D == 0 {
		goto q
	}
	if l == D {
		goto i
	}
	aq = Fn27873(m, l)
	a = m.M
	ar = Fn27873(m, D)
	a = m.M
	if aq == ar {
		goto i
	}
	u = k
	v = l
e:
	as = Fn27873(m, v)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	au = Fn27873(m, at)
	a = m.M
	if as-au != 0 {
		goto r
	}
	E = 23098488
g:
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if V != 0 {
		goto s
	}
r:
	n = Fn9490(m, l1&-8+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if l1 != 0 {
		goto t
	}
u:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+W))) = uint8(aw)
	p = n
b:
	m.G0 = c + 16
	return p
s:
	b = Fn9490(m, l1&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if l1 != 0 {
		goto j
	}
	d = f
v:
	ad = b + 16
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+d))) = uint8(aC)
	if uint32(l1) <= uint32(d) {
		goto w
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != 1 {
		goto k
	}
	o = Fn9495(m, b, 1, d, 24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aG & -513
	p = o
	goto b
x:
	q = I
	r = f
	goto c
m:
	q = g
	r = h
	goto c
f:
	H = 1
	I = g + H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if J != 0 {
		w = w + H
		g = I
		h = J
		goto l
	}
	goto x
y:
	s = O
	t = y
	goto d
o:
	s = i
	t = j
	goto d
h:
	N = 1
	O = i + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P != 0 {
		z = z + N
		i = O
		j = P
		goto n
	}
	goto y
z:
	u = T
	v = B
	goto e
q:
	u = k
	v = l
	goto e
i:
	S = 1
	T = k + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U != 0 {
		C = C + S
		k = T
		l = U
		goto p
	}
	goto z
a:
	return 0
t:
	base.MemoryCopy(m, W, l0, l1)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	X = 63
	Y = Fn7548(m, 0, l0, l1, c+12, c+8)
	a = m.M
	if 255 < uint32(Y) {
		goto A
	}
	Z = Y
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == -1 {
		goto C
	}
	aa = Z
D:
	az = m.T0[V].(func(*base.Module, int32) int32)(m, aa&65535)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(b+16+ab))) = uint8(az)
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aB) < uint32(l1) {
		goto j
	}
	d = ac
	goto v
A:
	Z = X
	goto B
C:
	aa = X
	goto D
w:
	p = b
	goto b
k:
	e = Fn9490(m, d&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ae = d + 1
	if ae != 0 {
		goto E
	}
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		p = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ - 1
	p = e
	goto b
E:
	base.MemoryCopy(m, e+16, ad, ae)
	goto F
}
func Fn8762(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, i, b, p, q, H, I, J, r, K, L, N, O, d, j int32
	var e, s, c, t, u, v, w, k, x, y, z, P, Q, R, S, T int32
	var U, V, W, A, X, Y, Z, B, aa, l, C, n, D, ab, ac, ad int32
	var ae, o, f, g, h, E, af int32
	var ag, ah, ai, aj int64
	_ = R
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto f
	}
	i = 1
	if l0 == 0 {
		h = i
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		h = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		h = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(q)+556))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[I].(func(*base.Module, int32))(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+128))
	K = *(*int32)(unsafe.Add(a, uint32(r)+556))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto b
	}
	s = 0
	if e != 1 {
		goto h
	}
	x = s
i:
	y = j + x*24
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = z & -2
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+160))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+696))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d+692)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		o = 0
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+852))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B != 1 {
		o = B
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(l)+556))
	n = *(*int32)(unsafe.Add(a, uint32(d)+128))
	D = *(*int32)(unsafe.Add(a, uint32(n)+520))
	if D != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[ad].(func(*base.Module, int32))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	o = 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ag = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	h = o
c:
	E = h
k:
	af = m.G0
	m.G0 = af + 32
	return E
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	E = 0
	goto k
h:
	c = j + 44
	t = s
l:
	u = c - 24
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&1 != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&1 != 0 {
		goto o
	}
p:
	k = t + 2
	if e&-2 != k {
		c = c + 48
		t = k
		goto l
	}
	if e&1 == 0 {
		goto b
	}
	x = k
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(u))) = v & -2
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = w & -2
	goto p
j:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, l, D, n+513, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9087(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, p, I, J, q, r, K, k, L, s, l, g, h, N int32
	var e, O, t, u, P, v, w, n, x, Q, R, i, S, T, y, U int32
	var z, V, c, A, f, B, W, X, Y, C, Z, D, E, F, G, H int32
	var o int32
	var aa, ab int64
	_ = U
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn28008(m, b, 10, j)
	a = m.M
	if d != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < q {
		goto i
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(r)
	G = b
	H = r
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	o = G
a:
	return o
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		e = h
		goto c
	}
	if l == h {
		e = h
		goto c
	}
	if g != 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = N
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	O = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if O&1 != 0 {
		goto m
	}
	t = 300
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	if 0 < u {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = P - v
	if w <= 0 {
		c = e
		goto d
	}
	n = w
	x = v
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	i = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q+x, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto r
	}
	if 0 < i {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = V
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn28008(m, c, 10, A)
	a = m.M
	if f != 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A < D {
		o = 0
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+c))) = uint8(E)
	F = E
v:
	G = c
	H = F
	goto j
e:
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = L + (b - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	if b != 0 {
		o = b
		goto a
	}
	l = k
	g = s
	goto b
f:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	goto e
h:
	if d-b <= 0 {
		goto f
	}
	p = d - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 13 {
		goto f
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(J)
	goto e
i:
	l = b
	g = j
	goto b
k:
	base.MemoryCopy(m, h, l, g)
	goto l
m:
	t = 408
	goto n
o:
	aa = *(*int64)(unsafe.Add(a, _consts[91]))
	if base.I64_extend_i32_u(u) < aa {
		c = e
		goto d
	}
	goto p
r:
	return 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = T + i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	U = 25636464
	ab = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[91])) = ab + base.I64_extend_i32_u(i)
	z = n - i
	if 0 < z {
		n = z
		x = y
		goto q
	}
	goto t
u:
	if f-c <= 0 {
		goto g
	}
	B = f - 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if W != 13 {
		goto g
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(X)
w:
	C = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = Z + (c - C)
	goto v
g:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	goto w
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, y, b, z, p, c, o, A, h, B, C, e, D, q, r int32
	var E, F, k, G, H, i, I, J, f, K, s, t, u, v, L, N int32
	var l, w, O, n, P, x, g int32
	if l1 != 10 {
		goto h
	}
	switch l2 {
	case 0:
		g = l2
		goto a
	case 1:
		goto i
	default:
	}
h:
	g = -2
a:
	return g
i:
	j = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y&1 != 0 {
		g = j
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = z & 64
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) <= uint32(o) {
		goto j
	}
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		goto c
	}
	i = Fn9507(m, b, 1, c, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J & -513
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	w = c - o
	if w != 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
e:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(n+P)+16)) = uint8(x)
	return x
j:
	if p != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 1 {
		goto f
	}
	h = Fn9507(m, b, 1, c, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if h == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C & -513
	k = h
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(G) <= uint32(c) {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	n = k
	goto e
f:
	e = Fn9502(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = c + 1
	if q != 0 {
		goto m
	}
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		k = e
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F - 1
	k = e
	goto g
b:
	return 0
m:
	r = 16
	base.MemoryCopy(m, e+r, b+r, q)
	goto n
c:
	f = Fn9502(m, c&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if f == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(s) {
		goto o
	}
	t = s
p:
	u = t + 1
	if u != 0 {
		goto q
	}
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		l = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N - 1
	l = f
	goto d
o:
	t = c
	goto p
q:
	v = 16
	base.MemoryCopy(m, f+v, b+v, u)
	goto r
k:
	base.MemoryFill(m, l+o+16, int32(0), w)
	goto l
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, h, j, k, c, o, p, q, r, s, t, u, v, l, w int32
	var g, x, y, z, A, B, d, C, i, D, E, F, G, H, I, n int32
	var J, K, L, N, O, P, Q, e, R, S int32
	var T, U int64
	f = m.G0
	b = f + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = Fn9465(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	T = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = q
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = Fn10041(m, r, c, f+-16, 2, f+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	g = -1
	switch s + 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = g
	}
b:
	Fn11805(m, f+-16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S&-129 | j&128
		m.G0 = b - -64
		return e
	}
a:
	return 0
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if y == 0 {
		e = g
		goto b
	}
	z = Fn11668(m, f+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = g
		goto b
	}
	Fn11805(m, f+-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = Fn9465(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(i)
	U = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = Fn10041(m, E, d, f+-16, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	switch F + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = g
		goto b
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x | 1
	e = g
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290657, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = g
	goto b
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if K != 4 {
		e = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	e = 0
	goto b
}
func Fn9517(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, u, c, e, v, w, j, x, f, y, g, z, A, B int32
	var i, C, k, h, D, l, n, o, d, p, E, q, F, r, G, H int32
	var I, J, K, L, N, O int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[96]))
	if l0 == b {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	c = l0 - u
	e = c & 2097151
	if e == 0 {
		goto f
	}
	j = c & -2097152
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x != b {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(j|int32(uint32(e)>>10)&2044)+432))
	if f < 0 {
		goto h
	}
	if uint32(f) <= 1073741823 {
		goto i
	}
	g = f << 12 & 4190208
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+230)))
	if z != 1 {
		goto d
	}
	if g == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+231)))
	base.MemoryFill(m, c, A, g)
d:
	if e == 0 {
		goto j
	}
	i = c & -2097152
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != b {
		goto k
	}
	k = int32(uint32(e) >> 12)
	h = *(*int32)(unsafe.Add(a, uint32(i|k<<2)+432))
	if h < 0 {
		goto l
	}
	if uint32(h) <= 1073741823 {
		goto m
	}
	if c&4095 != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = h & 1023
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F - r<<12
	Fn9456(m, b, i, k, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	O = m.G0
	m.G0 = O + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9440(m, 8904480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9440(m, 8904480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9440(m, 9239617)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9440(m, 8904480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9440(m, 8904480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9440(m, 8904480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = Fn9460(m, b, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = v
		goto c
	}
a:
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(f&31<<2)+uint32(_consts[97])))
	g = y
	goto c
j:
	Fn9455(m, b, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = h << 2 & 124
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D - n
	o = b + l
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c == d {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = c + n - 4
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 8
	*(*int32)(unsafe.Add(a, uint32(p))) = E ^ (p ^ (int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(d, q)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = c
	goto b
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, n, o, A, B, p, C, l, D, q, E, F, G, H, f int32
	var g, h, r, I, J, K, L, N, O, i, P, Q, R, S, d, e int32
	var T, s, t, U, u, v, V, W, X, w, c, Y, Z, aa, x, ab int32
	var y, ac, j, ad, ae, af, k int32
	var ag, ah, ai int64
	z = m.G0
	b = z - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n&262143 != 1022 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if p&65280 != 0 {
		goto k
	}
l:
	q = -1
	E = Fn10035(m, b, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto m
	}
	H = m.G0
	f = H - 16
	m.G0 = f
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(h)>>(uint(r)%32))&g != 0 {
		j = g
		goto c
	}
	if h&29392896 == 0 {
		i = h
		goto f
	}
	if r != 8 {
		i = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+28)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	L = Fn10073(m, I, f+8, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		j = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = O
f:
	if i&32 == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 4 {
		goto g
	}
	Q = Fn10065(m, i, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		j = g
		goto c
	}
g:
	S = m.G0
	d = S - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	e = Fn9856(m, d+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 10 {
		goto n
	}
	u = b
	v = s
o:
	switch v&255 - 2 {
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
		w = 8710982
	}
C:
	c = w
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn11880(m, 9037025, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto D
	}
	Fn9443(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
d:
	m.G0 = d + 32
	j = 0
c:
	m.G0 = f + 16
	if j == 0 {
		goto E
	}
	Fn11805(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	k = 0
e:
	m.G0 = b + 16
	return k
h:
	o = n & 33554431
	goto i
j:
	A = Fn10035(m, l0, l2)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		k = A
		goto e
	}
b:
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	goto l
m:
	Fn11805(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = q
	goto e
p:
	w = 8705109
	goto C
w:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493992
	goto a
A:
	c = 8896023
	goto a
z:
	c = 8891287
	goto a
t:
	c = 8414685
	goto a
y:
	c = 8839066
	goto a
x:
	c = 8839331
	goto a
v:
	c = 8869551
	goto a
s:
	c = 8758555
	goto a
r:
	c = 8494133
	goto a
q:
	c = 8459864
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X + 16
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = U
	goto o
D:
	Fn28045(m, e)
	a = m.M
	goto d
E:
	Fn11805(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = q
	goto e
}
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, i, g, K, h, n, j, L, o, p, f, x, q, y, r, z int32
	var s, A, B, C, t, N, D, u, E, F, k, O, d, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, l int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, c, v int32
	var av, G, aw, e int32
	var b, H, w, I float64
	J = m.G0
	i = J - 16
	m.G0 = i
	g = -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch K - 1 {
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
	default:
	case 8:
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[98]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+184))
	Fn11879(m, ar, l1, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = g
c:
	m.G0 = i + 16
	return e
b:
	if c == 0 {
		e = g
		goto c
	}
	v = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == v {
		e = v
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
	e = v
	goto c
e:
	at = Fn11293(m, l0, h, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	goto b
h:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if am != 0 {
		e = g
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn11293(m, l0, an, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = ao
	goto b
l:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto o
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto p
	}
	l = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(l)) != 0 {
		goto f
	}
	Fn11652(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	if ai != 0 {
		e = g
		goto c
	}
	aj = Fn11310(m, l0, l, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = aj
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = Fn11310(m, l0, ac, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
j:
	aa = Fn11310(m, l0, 1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto b
i:
	Y = Fn11310(m, l0, 0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
n:
	Fn10095(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	if T != 0 {
		e = g
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = Fn11310(m, l0, V, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < n {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n <= 47 {
		goto q
	}
r:
	o = h + 16
	p = i + 12
	f = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = base.B2i32(x == 45)
	y = o + q
	r = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		d = f
		goto d
	}
	z = j - q
	if 10 < z {
		d = f
		goto d
	}
	if base.B2i32(z == 10)&base.B2i32(51 <= r) != 0 {
		d = f
		goto d
	}
	s = r - 48
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	if x == 45 {
		goto s
	}
	A = 1
t:
	if j != A {
		goto u
	}
	k = s
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O == 45 {
		goto w
	}
	if k < 0 {
		d = f
		goto d
	}
x:
	d = 1
d:
	if d == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn11310(m, l0, P, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Q
	goto b
q:
	if n != 45 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((L-58)&255) < 246 {
		goto e
	}
	goto r
s:
	A = 2
	goto t
u:
	B = q ^ -1 + j
	C = s
	t = y + 1
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	D = (N - 48) & 255
	if 9 < uint32(D) {
		d = f
		goto d
	}
	u = C*10 + D
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	E = 1
	F = B - E
	if F != 0 {
		B = F
		C = u
		t = t + E
		goto y
	}
	k = u
	goto v
w:
	if k-1 < 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - k
	goto x
a:
	return 0
o:
	Fn11653(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	goto g
p:
	Fn11653(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto z
	}
	I = w
A:
	l = base.I32_trunc_sat_f64_u(I)
	goto g
z:
	I = base.F64_add(base.F64_ceil(w), H)
	goto A
}
func Fn9747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, o, p, q, g, c, d, r, s, t, u, e, v, h, i int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S int32
	var T, U, j, k, l, n, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af int64
	f = m.G0
	b = f + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	d = f + -56
	r = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	s = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(s)
	T = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = T
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	U = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	u = m.G0
	e = u - g
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	h = Fn27780(m, v, 1, e+8)
	a = m.M
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = 1000000000
	n = base.I64_div_u_s(k, l)
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	V = k - n*l
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(V)
d:
	m.G0 = e + 16
	W = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W + X*1000000000 - ab
	i = 16
	m.G0 = c + i
	w = Fn11264(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	Fn9579(m, l1, 8760129, 7, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	Fn9579(m, l1, 8907126, 9, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	Fn9579(m, l1, 8711094, 4, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9577(m, l1, 8523731, 4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8908691, 9, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9577(m, l1, 8886508, 9, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8773538, 11, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9577(m, l1, 8502080, 5, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn9580(m, l1, 8820764, 16, base.F64_div(base.F64_convert_i64_u(ac), float64(1e+09)))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn9580(m, l1, 8820678, 14, base.F64_div(base.F64_convert_i64_u(ad), float64(1e+09)))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Fn9580(m, l1, 8820662, 15, base.F64_div(base.F64_convert_i64_u(ae), float64(1e+09)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Fn9580(m, l1, 8820885, 9, base.F64_div(base.F64_convert_i64_u(af), float64(1e+09)))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
b:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = h
	goto d
}
func Fn9772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, W, d, X, u, Y, h, Z, aa, v, w, ab, x, y, z, A int32
	var ac, b, ad, ae, B, af, ag, ah, ai, e, i, aj, C, D, ak, al int32
	var E, j, F, am, an, c, ao, ap, G, aq, ar, as, H, I, k, l int32
	var J, at, K, au, L, n, N, o, O, p, f, av, aw, P, ax, ay int32
	var az, aA, Q, R, q, r, S, aB, T, aC, U, s, V, t int32
	g = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto l
	}
	h = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 6 {
		goto m
	}
	v = 2
	w = Fn9547(m, h, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		b = w
		goto d
	}
	x = h
	y = 4
	z = v
	A = 9
n:
	Fn9530(m, A, z, 0, y, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ad - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	Fn9535(m, 1, 34, l0+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	u = 2
	Fn9529(m, u, u)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		x = g
		y = g
		z = g
		A = 1
		goto n
	}
a:
	return
m:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	b = aa
	goto d
e:
	i = Fn11259(m, e+44, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 0 {
		goto q
	}
	if C == 8 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, _consts[109]))
	if e != az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != 8 {
		goto c
	}
	Q = b + 16
	R = 8842614
	if Q == R {
		goto s
	}
	q = Q
	r = R
	S = 8
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[110]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[110]))))
	if T == U {
		goto u
	}
	t = T - U
f:
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = ai
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = Fn10044(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	D = 3
	if C == 8 {
		j = D
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&4 == 0 {
		j = D
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if al == e {
		goto v
	}
	E = 2
w:
	j = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
v:
	E = 3
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	am = *(*int32)(unsafe.Add(a, uint32(F)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+60))
	c = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d+12, b, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ap&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	G = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[109]))
	if aq != ar {
		p = G
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as != 8 {
		p = G
		goto h
	}
	H = b + 16
	I = 8842614
	if H == I {
		goto x
	}
	k = H
	l = I
	J = 8
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[110]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[110]))))
	if K == L {
		goto z
	}
	o = K - L
i:
	if o != 0 {
		goto A
	}
	O = 3
B:
	p = O
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto j
	}
	Fn9443(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	Fn11577(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	o = 0
	goto i
C:
	o = 0
	goto i
z:
	n = 1
	N = J - n
	if N != 0 {
		k = k + n
		l = l + n
		J = N
		goto y
	}
	goto C
A:
	O = 2
	goto B
s:
	t = 0
	goto f
k:
	t = 0
	goto f
u:
	s = 1
	V = S - s
	if V != 0 {
		q = q + s
		r = r + s
		S = V
		goto t
	}
	goto k
	goto k
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, G, s, H, d, e, I, t, J, b, K, L, N, O, i, P int32
	var Q, R, S, T, U, u, V, W, j, k, X, v, l, w, f, g int32
	var Y, x, Z, aa, y, n, z, o, h, ab, A, ac, c, ad, ae, af int32
	var ag, B, ah, C, p, q, ai, aj, D, ak, al, am, r, an, ao, ap int32
	var aq, ar, as, E int32
	_ = V
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if G == 92 {
		goto i
	}
	b = l0 + 16
	switch l1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l4 == 0 {
		goto c
	}
	if l3 != 0 {
		goto l
	}
	A = Fn11259(m, l4, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	c = A
m:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		E = c
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	return c
i:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = H - s
	e = Fn9490(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto n
	}
o:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(J)
	return e
a:
	return 0
n:
	base.MemoryCopy(m, t, l0+17, d)
	goto o
f:
	return E
b:
	E = l0
	goto f
k:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	if i != 0 {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	goto b
j:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Fn11788(m, i+16, P, 9007777, 1, b, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn28008(m, b, 92, ag)
	a = m.M
	if B == 0 {
		goto d
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	C = *(*int32)(unsafe.Add(a, _consts[112]))
	if C == 0 {
		goto d
	}
	p = B - b
	q = Fn11257(m, C, b, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = Fn11788(m, q+16, aj, 9007777, D, p+b+D, ak+(p^-1))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto q
	}
	j = u
r:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k+(X|j)<<2)))
	if v == -1 {
		goto s
	}
	l = v + k
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == l0 {
		o = l
		goto g
	}
	f = l
	g = w
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y != j {
		goto e
	}
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != Z {
		goto e
	}
	aa = Fn28009(m, g+16, l0+16, x)
	a = m.M
	if aa == 0 {
		o = f
		goto g
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto u
	}
	n = y + k
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z != l0 {
		f = n
		g = z
		goto t
	}
	o = n
g:
	h = o
h:
	if h == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	c = ab
	goto m
q:
	V = Fn11774(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = W
	goto r
s:
	h = 0
	goto h
u:
	h = 0
	goto h
d:
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	if r != 0 {
		goto v
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
	goto b
v:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = Fn11788(m, r+16, an, 9007777, 1, b, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return ap
}
func Fn10000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, f, p, L, b, g, q, r, N, O, c, s, P, h, t int32
	var i, Q, j, R, S, u, T, v, w, x, U, V, d, k, y, l int32
	var W, n, X, Y, z, Z, e, A, B, C, D, o, aa, ab, ac, E int32
	var ad, F, G, ae, af, ag, H, I int32
	_, _, _ = R, X, ab
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if J != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p != 0 {
		goto c
	}
d:
	return
b:
	Fn11872(m, 2, 8413948, 0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = L
	g = 1
	q = 0
	r = p
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N&4 != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = O
	s = b + 24
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 0 {
		goto h
	}
	H = g
i:
	I = r - 1
	if I != 0 {
		b = s
		g = H
		q = c
		r = I
		goto e
	}
	goto d
f:
	c = q
	s = b + 16
	goto g
h:
	if g&1 == 0 {
		goto j
	}
k:
	if c != 0 {
		goto l
	}
m:
	Fn10001(m, b, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = t + 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(Q) {
		v = h
		w = i
		x = t
		goto o
	}
	j = i
p:
	R = Fn11745(m, l1, j, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = u
	w = j
	x = T
o:
	U = 8236
	*(*uint16)(unsafe.Add(a, uint32(v+x)+16)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = w
	goto k
n:
	j = 2
	goto p
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto q
	}
	n = d
r:
	X = Fn11745(m, l1, n, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = n
	A = z
	B = Z
s:
	if d != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	o = e + 2
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) <= uint32(o) {
		goto v
	}
	F = D
	G = e
w:
	ae = 8250
	*(*uint16)(unsafe.Add(a, uint32(G+F)+16)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = o
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + d
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < uint32(W) {
		e = l
		A = k
		B = y
		goto s
	}
	n = l
	goto r
t:
	C = 16
	base.MemoryCopy(m, A+B+C, c+C, d)
	goto u
v:
	ab = Fn11745(m, l1, o, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = E
	G = ad
	goto w
}
func Fn10377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, x, e, y, p, q, z, A, b, g, r, B, C, h, D int32
	var E, f, F, G, H, I, i, s, J, K, c, j, L, N, O, P int32
	var Q, R, d, S, k, T, U, l, t, V, W, X, Y, n, Z, u int32
	var aa, v, ab, ac, ad, ae int32
	_ = Q
	o = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto h
	}
	switch p - 1 {
	case 0:
		goto i
	default:
		b = o
	case 7:
		goto j
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	h = B + C
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, 2, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn10374(m, g, r, h, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if X&6 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Z == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	m.G0 = ae + 32
	return ad + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l0 + e
	goto c
j:
	q = l0 + e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if z != 0 {
		b = q
		goto c
	}
	Fn10105(m, e, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 25638056
	goto c
i:
	b = e
	goto c
a:
	return 0
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch G - 10 {
	case 0:
		goto l
	default:
		c = f
	case 5:
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L&33554431 == 0 {
		goto e
	}
	Fn10373(m, j, c, b, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = c
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + U
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if t&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto b
l:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	s = i + 8
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J == 0 {
		c = s
		goto n
	}
	Fn10354(m, i, b, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = s
	goto f
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[113])))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, c, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = c
	goto f
}
func Fn10449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, t, h, i, u, v, w, x, y, b, j, z int32
	var k, l, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, d, Q, R, S, T, n, U, o, V, W, e int32
	var f, X, p float64
	_, _ = s, S
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	b = I + 8
	goto i
c:
	return e
e:
	V = Fn10127(m, l0, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	e = V
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 3
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[114]))
	h = t - 1
	*(*int32)(unsafe.Add(a, _consts[114])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u == 1 {
		o = i
		goto e
	}
	e = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[114])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 2
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		return y + 28
	}
d:
	return 0
f:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q != 0 {
		goto m
	}
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	n = T - 1
	*(*int32)(unsafe.Add(a, _consts[114])) = n
	if n == 0 {
		goto n
	}
o:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if U != 1 {
		e = d
		goto c
	}
	o = d
	goto e
a:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 3
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = P
	goto f
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 2
	d = l1 + 28
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 0 {
		goto a
	}
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H != 0 {
		goto a
	}
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if D == 3283 {
		goto a
	}
	E = Fn11669(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if A != 48 {
		goto a
	}
	goto b
r:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto v
	}
	p = f
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11645(m, 18)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	p = X
	goto w
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
n:
	*(*int32)(unsafe.Add(a, _consts[114])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, g, c, v, i, w, e, j, x, y, z, A, k, B, l, C int32
	var D, E, F, G, f, H, I, n, J, K, L, N, O, o, P, p int32
	var Q, R, q, S, T, U, V, W, d, X, Y, Z, aa, ab, r int32
	var b, s, h, t float64
	_, _ = V, Z
	u = m.G0
	g = u - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 6 {
		q = e
		goto d
	}
	switch j - 1 {
	case 0:
		goto i
	case 1:
		d = 0
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	case 8:
		goto m
	}
	Fn10548(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ab + 28
n:
	m.G0 = g + 16
	return r
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	goto h
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Z = Fn11310(m, Y, d, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = Fn11293(m, T, U, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
m:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	Fn11872(m, 2, 9243495, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = L
	goto b
l:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto o
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		d = f
		goto b
	}
	Fn11652(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = f
	goto b
i:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z == 0 {
		q = 25643204
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = E
	goto n
j:
	d = 1
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = x
	goto b
a:
	return 0
o:
	Fn11653(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	goto e
p:
	Fn11653(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), s)), b)
	if base.F64_lt(h, float64(0)) != 0 {
		goto q
	}
	t = h
r:
	f = base.I32_trunc_sat_f64_u(t)
	goto e
q:
	t = base.F64_add(base.F64_ceil(h), s)
	goto r
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, l, B, f, C, D, g, E, F, c, n, o, G, H, I int32
	var b, J, K, L, p, N, O, q, r, s, P, h, t, Q, e, R int32
	var u, S, T, d, v, U, V, i, j, W, w, X, Y, k, Z, x int32
	var aa, y, ab, ac, ad, ae int32
	var af, ag int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C == 6 {
		goto h
	}
	g = Fn11650(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if g != 0 {
		c = g
		n = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	m.G0 = ae + 32
	return ad + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, n, o, o, l0+G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+O != b {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if w&65280 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	n = D
	goto d
b:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q&65280 == 0 {
		e = b
		goto f
	}
	if q&255 == 10 {
		goto k
	}
	h = b
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
	e = h
f:
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(u))) = af
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = r + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if P == 0 {
		e = s
		goto f
	}
	h = s
	goto l
j:
	ag = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9486(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, l, A, f, B, C, g, D, E, c, n, F, G, H, b int32
	var I, J, K, o, L, N, p, q, r, O, h, s, P, e, Q, t int32
	var R, S, d, u, T, U, i, j, V, v, W, X, k, Y, w, Z int32
	var x, aa, ab, ac, ad int32
	var ae, af int64
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 6 {
		goto h
	}
	g = Fn11650(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if g != 0 {
		c = g
		n = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = m.G0
	m.G0 = ad + 32
	return ac + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	b = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, n, 3, 0, l0+F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+N != b {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if v&65280 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	n = C
	goto d
b:
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p&65280 == 0 {
		e = b
		goto f
	}
	if p&255 == 10 {
		goto k
	}
	h = b
l:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	e = h
f:
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(t))) = ae
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = q + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if O == 0 {
		e = r
		goto f
	}
	h = r
	goto l
j:
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9486(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, A, h, o, p, B, i, e, q, C, D, E, b, F, G int32
	var H, I, J, K, L, N, O, r, P, Q, R, j, S, T, s, U int32
	var V, W, t, k, f, X, u, Y, Z, v, w, x, l, aa, n, ab int32
	var ac, c, y, ad, g int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o != 6 {
		goto e
	}
	i = h
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	b = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, d+12, C, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if G == 0 {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = K
b:
	m.G0 = d + 16
	return g
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&1 != 0 {
		goto j
	}
	s = j
k:
	if s != 0 {
		goto d
	}
	Fn10117(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	t = q
	k = 0
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = f + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 1 {
		goto n
	}
	x = u
o:
	l = x << 4
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(aa-n) < uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = n + l
	c = n
	y = k
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	g = l1 + 28
	goto b
c:
	r = 0
	Fn11878(m, r, 8758102, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Q
	goto b
r:
	Fn10101(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
e:
	switch o {
	case 0:
		goto r
	default:
		goto c
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 6 {
		goto c
	}
	i = p + 8
	goto f
a:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn10091(m, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	s = T
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = W
	k = 776
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(f) {
		goto s
	}
	w = f
t:
	x = Z + u - w
	goto o
s:
	w = v
	goto t
p:
	ab = Fn10060(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	y = k | 262144
	goto q
}
func Fn10861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, d, C, g, o, p, D, e, q, r, s, E, t, h int32
	var F, G, i, H, I, J, K, c, j, L, N, f, O, P, Q, R int32
	var k, S, T, u, U, V, W, X, v, Y, Z, l, aa, w, ab, x int32
	var ac, ad, ae, n, af, y, ag, z, ah, ai, aj int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto h
	}
	e = g
	q = o
i:
	r = q & 255
	if r != 8 {
		goto j
	}
	t = e
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F == 6 {
		goto l
	}
	i = Fn11650(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		c = i
		j = i
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aa == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if af == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return aj + 28
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	f = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn10860(m, h, j, b, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	Fn10322(m, e, d, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = D
	goto i
j:
	if r != 10 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if E != 8 {
		goto g
	}
	t = s + 8
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = G
	goto d
a:
	return 0
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 15 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if T&33554431 != 0 {
		goto p
	}
	u = 0
q:
	Fn10434(m, f, u, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto c
o:
	Fn10434(m, f, 0, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
p:
	u = k
	goto q
}
func Fn10917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, w, x, n, e, y, d, b, o, z, p, q, f, A int32
	var B, C, D, E, F, G, H, I, J, K, L, c, N, O, P, g int32
	var Q, R, h, r, S, T, U, s, t, V, W, X, u int32
	var i, Y, v float64
	_ = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l == 0 {
		goto d
	}
	n = l
	e = k
e:
	if n&255 == 10 {
		goto f
	}
	d = e
g:
	b = d
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 10 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	b = K + 8
	goto h
d:
	Fn10105(m, j, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
		n = x
		e = 25638056
		goto e
	}
c:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = y + 8
	goto g
a:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if N != 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	u = l1 + 28
l:
	return u
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(L != 0)
	goto a
i:
	switch o - 3 {
	case 0:
		goto b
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
		goto r
	default:
	}
s:
	c = 0
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = base.B2i32(J != 0)
	goto a
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if F == 3283 {
		goto t
	}
	G = Fn11669(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	c = G
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	c = base.B2i32(C != 0)
	goto a
b:
	c = 1
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto b
	}
	f = 0
	if q == f {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A == 48 {
		c = f
		goto a
	}
	goto b
n:
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, i) != 0 {
		goto u
	}
	v = i
v:
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	goto s
u:
	Fn11645(m, 18)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	v = Y
	goto v
t:
	c = 1
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P
k:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + R
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if r&65280 != 0 {
		goto w
	}
x:
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[114]))
	s = U - 1
	*(*int32)(unsafe.Add(a, _consts[114])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto y
	}
z:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if V != 1 {
		u = t
		goto l
	}
	W = Fn10127(m, l0, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	return W
w:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[114])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn10998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, x, y, z, A, b, B, C, h, D, l, E, n, F, G int32
	var H, I, f, i, J, K, o, L, c, p, q, N, O, d, P, Q int32
	var r, R, j, S, s, T, t, U, V, e, W, X, u, Y, Z, v int32
	var aa, k int32
	var ab, ac, ad int64
	w = m.G0
	g = w - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, l0+4, y, g+12, z+A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + I
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K < 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if i&255 == 10 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = e
b:
	k = l1 + 28
c:
	m.G0 = g + 16
	return k
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = H
	goto c
g:
	if i&255 == 12 {
		goto i
	}
	c = f
	p = i
j:
	if p&255 == 10 {
		goto k
	}
	d = Fn9465(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if S == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	k = l1 + 28
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	c = o
	p = L
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O
	goto l
h:
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Z == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa + 1
	goto b
m:
	Fn9486(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, g, h, b, H, I, n, ah, J, ai, K, aj, ak, al, L, N int32
	var O, d, o, P, Q, am, p, q, R, an, ao, ap, r, aq, s, t int32
	var ar, S, u, as, at, T, au, av, U, V, W, e, v, X, Y, aw int32
	var w, x, Z, ax, ay, az, y, aA, z, A, aB, aa, B, aC, aD, k int32
	var aE, aF, aG, aH, ab, aI, aJ, aK, aL, ac, aM, c, l, ad, aN, i int32
	var f, aO, aP, C, D, aQ, ae, aR, E, F, aS, af, j, ag, aT int32
	var aU int64
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	g = G + l0*12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != b {
		goto i
	}
	ag = g
j:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	return aT
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l0 != H {
		goto k
	}
	k = h
l:
	if 4294967293 < uint32(k-1) {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aE == 255 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	aG = aF - 1
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(aG)
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aH) < 2 {
		goto m
	}
	ab = Fn11286(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 == 0 {
		goto o
	}
	ac = ab
p:
	aM = *(*int32)(unsafe.Add(a, _consts[120]))
	c = ac
	l = aM + l0*12
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ad != 255 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aO&4 != 0 {
		goto t
	}
	if uint32(i) <= uint32(f) {
		j = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = f
	F = aR + f*24 + 8
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aS != 0 {
		j = E
		goto a
	}
	af = E + 1
	if i != af {
		E = af
		F = F + 24
		goto u
	}
c:
	j = i
a:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	ag = l
	goto j
k:
	I = H
v:
	n = G + I*12
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == ah {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if T != l0 {
		I = T
		goto v
	}
	au = m.G0
	m.G0 = au - 32
	av = m.G0
	if av < 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, _consts[120]))
	V = U + l0*12
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if l0 != W {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l0
	aC = m.G0
	m.G0 = aC + 32
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aD
	goto l
w:
	if 4294967293 < uint32(h-1) {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if J == 255 {
		goto d
	}
	ai = J - 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(ai)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if K != 255 {
		goto A
	}
B:
	aU = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aU
	ak = m.G0
	m.G0 = ak - 32
	al = m.G0
	if al < 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, _consts[120]))
	N = L + l0*12
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if l0 != O {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l0
	as = m.G0
	m.G0 = as + 32
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	return at
A:
	aj = K + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aj)
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = O
F:
	o = d * 12
	P = L + o
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d
	am = *(*int32)(unsafe.Add(a, _consts[120]))
	p = am + o
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4294967293 < uint32(q-1) {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if R == 255 {
		goto e
	}
	an = R - 1
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(an)
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d != ao {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, _consts[121]))
	if ap-1 == d {
		goto I
	}
J:
	if Q != l0 {
		d = Q
		goto F
	}
	goto E
G:
	Fn11284(m, d)
	a = m.M
	goto H
I:
	r = 0
	if d == r {
		u = r
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[120]))
	s = d
	t = aq + o - 12
K:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar != 0 {
		goto L
	}
	S = s - 1
	if S != 0 {
		s = S
		t = t - 12
		goto K
	}
	u = r
f:
	*(*int32)(unsafe.Add(a, _consts[121])) = u
	goto J
L:
	u = s
	goto f
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e = W
M:
	v = e * 12
	X = U + v
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[120]))
	w = aw + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4294967293 < uint32(x-1) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if Z == 255 {
		goto g
	}
	ax = Z - 1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(ax)
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if e != ay {
		goto N
	}
O:
	az = *(*int32)(unsafe.Add(a, _consts[121]))
	if az-1 == e {
		goto P
	}
Q:
	if Y != l0 {
		e = Y
		goto M
	}
	goto z
N:
	Fn11284(m, e)
	a = m.M
	goto O
P:
	y = 0
	if e == y {
		B = y
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[120]))
	z = e
	A = aA + v - 12
R:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB != 0 {
		goto S
	}
	aa = z - 1
	if aa != 0 {
		z = aa
		A = A - 12
		goto R
	}
	B = y
h:
	*(*int32)(unsafe.Add(a, _consts[121])) = B
	goto Q
S:
	B = z
	goto h
m:
	c = b
	l = g
	goto q
n:
	return 0
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = aL
	goto p
r:
	aN = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aN)
	goto s
t:
	if uint32(i) <= uint32(f) {
		j = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = f
	D = aP + f<<4 + 8
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ != 0 {
		j = C
		goto a
	}
	ae = C + 1
	if i != ae {
		C = ae
		D = D + 16
		goto T
	}
	goto c
	goto c
}
func Fn11301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, B, af, ag, ah, ai, aj, ak, al, am, e, C, D int32
	var E, k, c, F, d, an, l, G, ao, n, H, ap, o, I, aq, p int32
	var J, ar, q, K, as, L, N, at, O, i, P, au, Q, av, R, S int32
	var g, aw, r, ax, s, t, u, T, U, V, v, W, w, X, ay, az int32
	var j, Y, aA, aB, aC, aD, aE, aF, aG, aH, x, Z, aI, aa, ab, aJ int32
	var aK, ac, aL, aM, aN, aO, f, h, ad, aP, aQ, aR, aS, ae, aT, aU int32
	var aV int32
	var aW, aX int64
	_, _ = aC, aG
	y = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	F = l2
	d = y
m:
	switch F - 1 {
	case 0:
		L = c
		N = d
		goto c
	case 1:
		q = c
		K = d
		goto d
	case 2:
		p = c
		J = d
		goto e
	case 3:
		o = c
		I = d
		goto f
	case 4:
		n = c
		H = d
		goto g
	case 5:
		l = c
		G = d
		goto h
	case 6:
		goto n
	default:
		O = d
	}
o:
	i = O | -2147483648
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P&12 != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+(av|i)<<2)))
	if R == -1 {
		goto i
	}
	S = R
q:
	g = S + Q
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aw != i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ax != l2 {
		goto b
	}
	s = 0
	if l2 == s {
		w = s
		goto j
	}
	t = r + 16
	u = l1
	T = l2
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U == V {
		goto s
	}
	w = U - V
j:
	if w == 0 {
		goto t
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if X != -1 {
		S = X
		goto q
	}
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aE) < uint32(aF) {
		goto k
	}
	aG = Fn11295(m, l0, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + Z
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI + Z
	aa = 24
	ab = l2&-8 + aa
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aK & 128
	if ac != 0 {
		goto u
	}
	aN = Fn9490(m, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = aN
v:
	h = x*aa + aJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac | 22
	ad = f + 16
	if l2 != 0 {
		goto w
	}
x:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ad))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(h))) = aX
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = (aS | i) << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ae+aT)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aV+ae))) = x * 24
	return h
l:
	b = l1
	z = l2
	A = y
y:
	B = 7
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+B))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	C = af + (ag+(ah+(ai+(aj+(ak+(al+(am+A*e)*e)*e)*e)*e)*e)*e)*e
	D = 8
	E = b + D
	k = z - D
	if uint32(B) < uint32(k) {
		b = E
		z = k
		A = C
		goto y
	}
	c = E
	F = k
	d = C
	goto m
c:
	at = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	O = at + N*33
	goto o
d:
	as = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	L = q + 1
	N = as + K*33
	goto c
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	K = ar + J*33
	goto d
f:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	J = aq + I*33
	goto e
g:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = ap + H*33
	goto f
h:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = ao + G*33
	goto g
n:
	an = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	G = an + d*33
	goto h
z:
	aC = Fn11274(m, l0, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
p:
	if P&8 == 0 {
		goto z
	}
	Fn11272(m, l0)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto k
	}
a:
	return 0
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ay == 12 {
		goto A
	}
	j = g
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y != 0 {
		goto C
	}
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(j))) = aW
	return j
s:
	v = 1
	W = T - v
	if W != 0 {
		t = t + v
		u = u + v
		T = W
		goto r
	}
	w = s
	goto j
A:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	j = az
	goto B
C:
	m.T0[Y].(func(*base.Module, int32))(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
u:
	aL = Fn9441(m, ab)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = aL
	goto v
w:
	base.MemoryCopy(m, ad, l1, l2)
	goto x
}
func Fn11399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, f, ag, ah, k, l, g, r, x, y, z, ai, A, B, C, D int32
	var E, s, F, G, H, I, aj, J, t, n, K, ak, b, h, al, am int32
	var o, p, i, u, L, N, O, an, P, Q, R, S, T, v, U, V int32
	var W, X, ao, Y, w, q, Z, ap, d, c, aq, j, ar, aa, as, at int32
	var au, av, aw, ab, e, ac, ax, ad, ae int32
	var ay, az float64
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ag - 5 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = ah
d:
	h = 0
	if l3 == h {
		d = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch al - 5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = am
b:
	switch l0 - 33 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		c = h
		goto a
	case 5:
		goto n
	default:
	}
	switch l0 - 124 {
	case 0:
		goto o
	case 1:
		c = h
		goto a
	case 2:
		goto p
	default:
	}
	if l0 != 94 {
		c = h
		goto a
	}
	c = d ^ b
a:
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	if aq != 2 {
		goto q
	}
	ad = c
	ae = 4
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	m.G0 = f + 16
	return
j:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = k + 16
e:
	g = l + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	x = r & 255
	if x == 32 {
		l = g
		goto e
	}
	if 4294967290 < uint32(r-14) {
		l = g
		goto e
	}
	y = 1
	switch x - 43 {
	case 0:
		z = y
		goto f
	default:
	case 2:
		goto s
	}
	A = g - 1
	B = r
	C = y
t:
	D = 0
	E = B - 48
	if uint32(E) <= 9 {
		goto u
	}
	t = D
v:
	if C != 0 {
		goto w
	}
	n = t
x:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K&64 != 0 {
		b = n
		goto d
	}
	if K&128 != 0 {
		goto y
	}
	Fn9443(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	b = n
	goto d
i:
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	b = base.I32_trunc_sat_f64_s(ay)
	goto d
f:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	A = g
	B = ai
	C = z
	goto t
s:
	z = 0
	goto f
u:
	s = A + 1
	F = E
	G = D
z:
	H = 10
	I = G*H - F
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	J = aj - 48
	if uint32(J) < uint32(H) {
		s = s + 1
		F = J
		G = I
		goto z
	}
	t = I
	goto v
w:
	n = 0 - t
	goto x
y:
	Fn28045(m, k)
	a = m.M
	b = n
	goto d
c:
	return
l:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = o + 16
g:
	i = p + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	L = u & 255
	if L == 32 {
		p = i
		goto g
	}
	if 4294967290 < uint32(u-14) {
		p = i
		goto g
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto h
	default:
	case 2:
		goto A
	}
	P = i - 1
	Q = u
	R = N
B:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto C
	}
	w = S
D:
	if R != 0 {
		goto E
	}
	q = w
F:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&64 != 0 {
		d = q
		goto b
	}
	if Z&128 != 0 {
		goto G
	}
	Fn9443(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	d = q
	goto b
k:
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = base.I32_trunc_sat_f64_s(az)
	goto b
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	P = i
	Q = an
	R = O
	goto B
A:
	O = 0
	goto h
C:
	v = P + 1
	U = T
	V = S
H:
	W = 10
	X = V*W - U
	ao = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	Y = ao - 48
	if uint32(Y) < uint32(W) {
		v = v + 1
		U = Y
		V = X
		goto H
	}
	w = X
	goto D
E:
	q = 0 - w
	goto F
G:
	Fn28045(m, o)
	a = m.M
	d = q
	goto b
m:
	c = base.B2i32(b == 0)
	goto a
p:
	c = b ^ -1
	goto a
n:
	c = d & b
	goto a
o:
	c = d | b
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	j = Fn27985(m, f+4, 8963206, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	aa = j&-8 + 24
	as = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if as == 1 {
		goto I
	}
	av = Fn9490(m, aa)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ab = 22
	e = av
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	ac = e + 16
	if j != 0 {
		goto K
	}
L:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+j))) = uint8(ax)
	ad = e
	ae = 262
	goto r
I:
	at = Fn9441(m, aa)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	ab = 150
	e = at
	goto J
K:
	base.MemoryCopy(m, ac, f+4, j)
	goto L
}
func Fn11790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, c, k, r, s, b, t, u, v, w, x, y, z, g, A int32
	var B, T, C, h, D, l, U, i, d, V, E, F, G, H, W, e int32
	var X int32
	var f, I, J, Y, K, Z, j, L, aa, N, ab, O, n, P, Q, ac int64
	var R, S, o int64
	p = l0 + 20
	q = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c <= q {
		goto c
	}
	k = c
d:
	r = k & 3
	f = base.I64_extend_i32_s(l1)
	I = base.I64_extend_i32_s(l2)
	if 4 <= c {
		goto e
	}
	z = p
	P = I
f:
	g = z
	Q = P
	A = r
g:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	R = ac*f + Q
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(R)
	S = int64(uint64(R) >> 32)
	B = A - 1
	if B != 0 {
		g = g + 4
		Q = S
		A = B
		goto g
	}
	o = S
h:
	if o == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < T {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = C + 1
	if 6 < C {
		goto a
	}
	D = h << 2
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124]))) = U
	d = l
k:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = V<<2 + 8
	if E != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 <= G {
		goto n
	}
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124]))) = l0
	e = d
b:
	*(*uint32)(unsafe.Add(a, uint32(e+c<<2+20))) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 1
	return e
c:
	k = q
	goto d
e:
	s = k & 2147483644
	b = p
	J = I
o:
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	K = Y*f + J
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(K)
	t = 4
	u = b + t
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	j = 32
	L = Z*f + int64(uint64(K)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(L)
	v = b + 8
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	N = aa*f + int64(uint64(L)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(N)
	w = b + 12
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	O = ab*f + int64(uint64(N)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(O)
	n = int64(uint64(O) >> (uint(j) % 64))
	x = b + 16
	y = s - t
	if y != 0 {
		s = y
		b = x
		J = n
		goto o
	}
	if r == 0 {
		o = n
		goto h
	}
	z = x
	P = n
	goto f
i:
	return l0
p:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = l0
	goto b
a:
	i = Fn28044(m, int32(int64(int32(4)<<(uint(h)%32))+int64(int32(20))))
	a = m.M
	if i == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(1) << (uint(h) % 32)
	d = i
	goto k
l:
	F = 12
	base.MemoryCopy(m, d+F, l0+F, E)
	goto m
n:
	Fn28045(m, l0)
	a = m.M
	e = d
	goto b
q:
	return 0
}
func Fn12081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, y, z, d, f, g, A, j, B, ad, C, D, ae, af, h int32
	var o, E, i, k, F, p, q, r, G, ag, s, H, I, J, t, u int32
	var K, b, c, L, ah, N, ai, O, aj, P, ak, Q, al, R, am, S int32
	var an, T, ao, v, U, V, W, w, x, X, Y, Z, aa, e, ab, ac int32
	l = -1
	if l1 == l2 {
		e = l
		goto a
	}
	if l4 <= 0 {
		e = l
		goto a
	}
	n = l1 - l0
	if n <= 0 {
		e = l
		goto a
	}
	y = 254
	if y <= l4 {
		goto c
	}
	z = l4
d:
	d = l2
	f = l3
	g = -1
	A = 0
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 64 <= uint32(j) {
		goto f
	}
	if j == 0 {
		goto g
	}
	if f != l3 {
		goto h
	}
	h = l3
	o = j
i:
	E = -1
	i = o & 255
	k = d + 1
	if l1-k <= i {
		e = E
		goto a
	}
	if l3+z-h <= i {
		e = E
		goto a
	}
	F = o & 255
	if F == 0 {
		w = k
		x = h
		goto b
	}
	p = i & 7
	if p != 0 {
		goto j
	}
	t = k
	u = h
	K = i
k:
	if uint32(F) < 8 {
		w = t
		x = u
		goto b
	}
	b = t
	c = u
	L = K
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	N = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(ai)
	O = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(aj)
	P = 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	*(*uint8)(unsafe.Add(a, uint32(c+P))) = uint8(ak)
	Q = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(al)
	R = 5
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(am)
	S = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(an)
	T = 7
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(ao)
	v = 8
	U = c + v
	V = b + v
	W = L - v
	if W != 0 {
		b = V
		c = U
		L = W
		goto l
	}
	w = V
	x = U
b:
	X = w
	Y = x
	Z = g
m:
	aa = A + 2
	if aa < n {
		d = X
		f = Y
		g = Z
		A = aa
		goto e
	}
	e = -1
a:
	return e
g:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ab)
	if g < ab {
		goto n
	}
	ac = g
o:
	return ac
c:
	z = y
	goto d
f:
	B = -1
	if d+1 == l1 {
		e = B
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = ad | j&63<<8
	if n <= C {
		e = B
		goto a
	}
	if g < 0 {
		goto p
	}
	D = g
q:
	X = l0 + C
	Y = f
	Z = D
	goto m
p:
	D = d - l2 + 2
	goto q
h:
	ae = 46
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = f + 1
	o = af
	goto i
j:
	q = k
	r = h
	G = p
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	s = 1
	H = r + s
	I = q + s
	J = G - s
	if J != 0 {
		q = I
		r = H
		G = J
		goto r
	}
	t = I
	u = H
	K = i - p
	goto k
n:
	ac = d - l2 + 1
	goto o
}
func Fn12173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, K, L, l, i, n, c int32
	var o, p, N, q, O, P, Q, R, d, e, r, s, t, S, T, U int32
	var b, f, u, v, V, w, W, X, Y, Z, x, g, h, y, z, A int32
	var aa, ab, ac, ad, B, ae int32
	j = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < j {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if E == G {
		goto g
	}
	i = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	p = c & o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if N == o {
		goto h
	}
	if p == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = R
	d = j
	e = 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = 2
	if c&s != 0 {
		goto j
	}
	t = s
k:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, r, l1, d+e, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if uint32(n) < 2 {
		goto a
	}
	b = l0 + 24
l:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = 1
	v = f & u
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if V == u {
		goto m
	}
	if v == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Z
	x = 0
	g = x
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 2
	if f&z != 0 {
		goto o
	}
	A = z
p:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, y, l1, g+h, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if ad != 0 {
		goto a
	}
	B = b + 8
	if uint32(B) < uint32(i+n<<3) {
		b = B
		goto l
	}
a:
	ae = m.G0
	m.G0 = ae + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if I != J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != l2 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if L != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	goto a
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k + l
	goto a
h:
	q = c >> 8
	if p == 0 {
		d = q
		e = l2
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(O+q)))
	d = P
	e = l2
	goto b
i:
	d = c >> 8
	e = l2
	goto b
j:
	t = l3
	goto k
d:
	return
m:
	w = f >> 8
	if v == 0 {
		g = w
		h = l2
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W+w)))
	g = X
	h = l2
	goto c
n:
	g = f >> 8
	h = l2
	goto c
o:
	A = l3
	goto p
}
func Fn12479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, j, e, v, k, l, n, w, b, x, o, y, p, z, q int32
	var A, f, B, d, C, r, s, i, D, g, E, F, G, H, h, I int32
	var c int64
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	if l0 != 0 {
		goto g
	}
h:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	b = m.T0[w].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		g = n
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
n:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 13 {
		goto p
	}
	d = f
q:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		d = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
c:
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	if E == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if F == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = b
d:
	I = m.G0
	m.G0 = I + 32
	return h
f:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
b:
	h = g
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		g = l
		goto b
	}
	goto h
u:
	e = j
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 14 {
		g = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k != 0 {
		e = k
		goto w
	}
	goto v
a:
	return 0
e:
	Fn12476(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = n
	goto b
i:
	o = Fn12689(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o == 0 {
		goto e
	}
	goto j
k:
	p = Fn12689(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto e
	}
	goto l
m:
	q = Fn12689(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		goto e
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto y
s:
	h = b
	goto d
t:
	h = b
	goto d
}
func Fn12971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, w, x, y, c, z, l, A, n, B, C, D, b, o int32
	var E, p, f, q, F, g, G, r, H, s, I, J, K, L, N, h int32
	var O, t, P, u, Q, R, S, T, i, U, v, V int32
	var e, W, X, Y int64
	if l1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j <= 0 {
		goto b
	}
	k = j - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w+k<<2)))
	b = x
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto g
	}
	if p <= o {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	h = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	i = h
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = U << 2
	if v == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, i, V, v)
c:
	return b
e:
	return 0
b:
	y = *(*int32)(unsafe.Add(a, _consts[125]))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	b = c
	goto f
a:
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto j
	}
	n = 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, l, n, C, 19, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = A
	goto k
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	g = m.T0[F].(func(*base.Module, int32) int32)(m, q<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto l
	}
	s = 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, r, s, J, 19, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = H
	goto m
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto n
	}
	u = 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, t, u, R, 19, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = P
	goto o
}
func Fn13164(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, c, p, q, r, b, j, s, E, t, u, v, w, k, x int32
	var f, F, y, l, n, G, z, g, e, A, B, h, H, C, D, I int32
	var i, J, K int32
	o = 0
	if l0 == o {
		goto i
	}
	d = o
j:
	c = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = p - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto k
	}
	r = 0
l:
	if r != 0 {
		goto m
	}
	b = 0
	j = p
b:
	switch j & 255 {
	case 0:
		goto c
	default:
	case 9, 10, 13:
		goto d
	case 32:
		goto n
	}
	s = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+s))))
	b = b + s
	j = E
	goto b
i:
	return 0
a:
	if d != 0 {
		goto e
	}
	if i != k {
		goto e
	}
	return 0
o:
	i = f + 1
	goto a
k:
	r = base.B2i32(uint32(q) <= 23)
	goto l
m:
	d = d + 1
	goto j
f:
	goto o
p:
	n = Fn12689(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	if n == 0 {
		goto q
	}
	z = b + n
	g = z
	e = z
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch A {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		goto s
	}
	C = A
	D = e + 1
t:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	g = g + 1
	e = D
	goto h
c:
	k = b + c
	x = k - 1
	if uint32(x) <= uint32(c) {
		i = k
		goto a
	}
	f = x
u:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = F - 9
	if 23 < uint32(y) {
		goto f
	}
	if int32(1)<<(uint(y)%32)&8388627 == 0 {
		goto f
	}
	l = f - 1
	if uint32(c) < uint32(l) {
		f = l
		goto u
	}
	i = l + 1
	goto a
v:
	if b != 0 {
		goto p
	}
	goto c
d:
	goto v
n:
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+t))))
	v = u - 9
	if t<<(uint(v)%32)&8388627 != 0 {
		goto w
	}
	w = 0
x:
	if w != 0 {
		goto d
	}
	b = b + 1
	j = u
	goto b
w:
	w = base.B2i32(uint32(v) <= 23)
	goto x
g:
	return 0
q:
	return 0
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(I)
	return n
y:
	C = 32
	D = h
	goto t
s:
	B = e
z:
	h = B + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch H {
	case 0:
		e = h
		goto h
	default:
		goto y
	case 9, 10, 13, 32:
		B = h
		goto z
	}
e:
	J = Fn12688(m, c, i-l0-d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	return J
}
func Fn13319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, x, y, z, A, B, C, c, D, j, E, F, k, l int32
	var n, G, o, p, e, f, H, I, J, K, L, d, N, q, g, O int32
	var P, Q, R, r, s, S, T, U, t, u, V, W, X, Y, v, Z int32
	var aa, h, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	i = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 == i {
		goto f
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c <= 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	switch E - 1 {
	case 0, 8:
		goto i
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = Fn13281(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn13234(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto d
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	k = 1
	l = c - k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != k {
		goto j
	}
	o = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = n + l<<2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		goto l
	}
m:
	I = Fn13261(m, l0, 9357320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13234(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aj, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(n+c<<2-8)))
	o = G
	goto k
n:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 1
	if uint32(N-q) <= uint32(q) {
		goto o
	}
	af = Fn13281(m, l0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn13234(m, l0, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn13287(m, l0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto n
	}
	goto m
o:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O == 32 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != 0 {
		goto q
	}
r:
	S = Fn13261(m, l0, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn13234(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
p:
	P = Fn13261(m, l0, 9357320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn13234(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
s:
	t = 0
	u = Fn12464(m, g, s, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if u == v {
		goto t
	}
	h = u
u:
	if h == 0 {
		goto v
	}
e:
	ac = Fn13290(m, l0, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn13234(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
q:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto s
	}
	goto r
t:
	Z = Fn12689(m, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto u
v:
	Fn13228(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13380(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, r, e, g, h, s, i, j, t, W, k, u, v, w, x int32
	var y, z, b, c, A, X, B, Y, C, Z, D, aa, E, ab, F, ac int32
	var G, ad, H, ae, l, I, af, f, J, ag, K, ah, d, ai, L, N int32
	var O, n, o, p, P, Q, R, S, aj, ak, al, am, q, an, ao, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch U + 5 {
	case 0, 5:
		goto c
	default:
		T = -1
	}
d:
	return T
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if V == 0 {
		goto e
	}
f:
	T = 0
	goto d
e:
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e == r {
		f = r
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == h {
		f = e
		goto a
	}
	s = e & 7
	if s == 0 {
		goto g
	}
	i = g
	j = h
	t = s
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(W)
	k = 1
	u = j + k
	v = i + k
	w = t - k
	if w != 0 {
		i = v
		j = u
		t = w
		goto h
	}
	x = v
	y = u
	z = e & -8
i:
	if 8 <= uint32(e) {
		goto j
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = af
a:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = J
	*(*int32)(unsafe.Add(a, _consts[10])) = J
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = ag - f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = 1073741824
	N = K - d
	if uint32(L) <= uint32(N) {
		goto m
	}
	O = N
n:
	n = Fn12026(m, ai, d+(ah+f), O)
	a = m.M
	if 0 < n {
		goto o
	}
	if n < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	q = d
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ao + q
	goto f
g:
	x = g
	y = h
	z = e
	goto i
j:
	b = x
	c = y
	A = z
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	B = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(Y)
	C = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(Z)
	D = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(aa)
	E = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(ab)
	F = 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+F))))
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(ac)
	G = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+G))) = uint8(ad)
	H = 7
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+H))))
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(ae)
	l = 8
	I = A - l
	if I != 0 {
		b = b + l
		c = c + l
		A = I
		goto q
	}
	goto k
m:
	O = L
	goto n
o:
	o = n + d
	if uint32(o) < uint32(K) {
		d = o
		goto l
	}
	q = o
	goto b
p:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 6 {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, _consts[129]))
	if P == 0 {
		goto t
	}
	R = P
u:
	if uint32(p) <= 76 {
		goto v
	}
	S = 0
w:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[130]))))
	ak = *(*int32)(unsafe.Add(a, uint32(R)+20))
	al = Fn27883(m, aj+24459168, ak)
	a = m.M
	Fn13375(m, l0, -1, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	if d != 0 {
		q = d
		goto b
	}
	goto s
t:
	Q = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = Q
	R = Q
	goto u
v:
	S = p
	goto w
x:
	return 0
}
func Fn13458(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, k, l, e, A, B, f, C, g, D, E, h int32
	var i, F, G, j, H, n, I, J, o, K, L, N, O, P, Q, R int32
	var p, q, S, T, U, V, W, d, X, Y, Z, aa, ab, r, ac, ad int32
	var s, ae, af, ag, t, ah, u, v, ai, aj, ak, c int32
	_ = ac
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 != 0 {
		goto g
	}
h:
	c = -1
a:
	m.G0 = b + 16
	return c
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	if y == 0 {
		goto j
	}
	z = 21
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 772 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = 0
	if l0 == e {
		f = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		f = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = B
d:
	if f != 13 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if C != 0 {
		goto c
	}
	g = 0
	if l0 == g {
		h = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		h = g
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = E
e:
	if h&-256 != 768 {
		goto c
	}
	i = 0
	if l0 == i {
		j = i
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		j = i
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = G
f:
	if j < 770 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 769
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	n = l0 + 316
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	I = *(*int32)(unsafe.Add(a, uint32(l0+2708)+52))
	if I != 0 {
		goto m
	}
	q = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, b, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = Fn13765(m, l0, q, V, 8984646, 127)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d <= 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = 0
	ac = Fn14304(m, ab, 11, r, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if s != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if t == 0 {
		goto q
	}
	v = t
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+317)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, 16392, ai|aj<<8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = d
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	c = 1
	goto a
k:
	l = 771
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if J != 2 {
		goto s
	}
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn13765(m, l0, o, O, 8984646, 116)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q <= 0 {
		goto t
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = p
	c = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	c = -1
	goto a
b:
	return 0
t:
	c = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2764)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+2768)) = aa
	c = d
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 1, ae, 21, n, 2, l0, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ah)+176))
	if u == 0 {
		c = d
		goto a
	}
	v = u
	goto r
}
func Fn13563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, g, s, h, t, i, u, d, v, w, x, e, j, y, z int32
	var A, B, k, C, D, E, l, F, G, H, I, J, K, L, n, N int32
	var O, P, Q, R, f, S, T, U, o, V, W, p, X, Y, q, Z int32
	var b int32
	_, _, _ = I, T, V
	c = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	if l0 == c {
		b = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = base.B2i32(h == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = t
	if h == 1 {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch i {
	case 0:
		goto h
	case 1:
		goto c
	default:
	case 3:
		goto e
	case 5:
		goto f
	case 10, 12:
		goto i
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2931, 8996740)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 20, 786689, q, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = c
b:
	m.G0 = g + 16
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 6
	f = Fn13561(m, l0, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = base.B2i32(0 < f)
	if 0 < f {
		goto j
	}
k:
	if 0 < f {
		goto l
	}
	p = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = i
	b = p
	goto b
f:
	Q = Fn14006(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	b = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = n & -2
	N = Fn13561(m, l0, l1, l2, g+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = P | n&1
	if N <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 5
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 1
	b = c
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u != 0 {
		goto g
	}
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		e = d
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if w != 0 {
		e = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e = base.B2i32(x == 0)
d:
	if e == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if j != 0 {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1984))
	if z != 0 {
		goto c
	}
g:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2876, 8996740)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 20, 786689, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = c
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(j)+756))
	if y != 0 {
		goto c
	}
	goto r
a:
	return 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E == 0 {
		goto s
	}
t:
	K = Fn13550(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 < K {
		goto e
	}
	goto p
s:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	Fn13994(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H
	I = Fn13766(m, l0+2708)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 3
	b = c
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 0
	V = Fn14304(m, U, 11, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
l:
	p = f
	goto m
}
func Fn13844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, bt, bu, b, ar, as, P, c, Q, l, at, R, au, av, w, x int32
	var aw, ax, bv, ay, az, S, d, T, n, aA, U, aB, aC, y, z, aD int32
	var aE, bw, aF, aG, V, e, W, o, aH, X, aI, aJ, A, B, aK, aL int32
	var bx, aM, aN, Y, f, Z, p, aO, aa, aP, aQ, C, D, aR, aS, by int32
	var aT, aU, ab, g, ac, q, aV, ad, aW, aX, E, F, aY, aZ, bz, a0 int32
	var a1, ae, h, af, r, a2, ag, a3, a4, G, H, a5, a6, bA, a7, a8 int32
	var ah, i, ai, s, a9, aj, ba, bb, I, J, bc, bd, bB, be, bf, ak int32
	var j, al, t, bg, am, bh, bi, K, L, bj, bk, bC, bD, bE, bF, bl int32
	var bm, an, k, ao, u, bn, ap, bo, bp, N, O, bq, br, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aq, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, bs int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 772 {
		goto c
	}
	if v == 65536 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == v {
		goto c
	}
	if (v^aq)&65280 == 0 {
		goto n
	}
o:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8983795, 100, 8616565)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn13798(m, l0, 70, 267)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	return 0
c:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 16385 <= uint32(bW) {
		goto p
	}
	bs = 1
q:
	return bs
m:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt&-256 == 768 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if bu != 0 {
		goto r
	}
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8983795, 71, 8616565)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn13798(m, l0, 70, 267)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	return 0
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	ar = 9295376
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 0 {
		goto s
	}
	P = b + 1
	c = ar
	Q = 3
	l = as
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != at {
		w = c
		x = l
		goto d
	}
	if at == 0 {
		w = c
		x = l
		goto d
	}
	if Q == 0 {
		w = c
		x = l
		goto d
	}
	R = 1
	au = c + R
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if av != 0 {
		P = P + R
		c = au
		Q = Q - R
		l = av
		goto t
	}
	w = au
	x = 0
d:
	aw = w
	ax = x
u:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax-bv == 0 {
		goto b
	}
	ay = 9295301
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az == 0 {
		goto v
	}
	S = b + 1
	d = ay
	T = 4
	n = az
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != aA {
		y = d
		z = n
		goto e
	}
	if aA == 0 {
		y = d
		z = n
		goto e
	}
	if T == 0 {
		y = d
		z = n
		goto e
	}
	U = 1
	aB = d + U
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aC != 0 {
		S = S + U
		d = aB
		T = T - U
		n = aC
		goto w
	}
	y = aB
	z = 0
e:
	aD = y
	aE = z
x:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE-bw == 0 {
		goto b
	}
	aF = 9296571
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG == 0 {
		goto y
	}
	V = b + 1
	e = aF
	W = 4
	o = aG
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != aH {
		A = e
		B = o
		goto f
	}
	if aH == 0 {
		A = e
		B = o
		goto f
	}
	if W == 0 {
		A = e
		B = o
		goto f
	}
	X = 1
	aI = e + X
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ != 0 {
		V = V + X
		e = aI
		W = W - X
		o = aJ
		goto z
	}
	A = aI
	B = 0
f:
	aK = A
	aL = B
A:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL-bx == 0 {
		goto b
	}
	aM = 9094006
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN == 0 {
		goto B
	}
	Y = b + 1
	f = aM
	Z = 4
	p = aN
C:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != aO {
		C = f
		D = p
		goto g
	}
	if aO == 0 {
		C = f
		D = p
		goto g
	}
	if Z == 0 {
		C = f
		D = p
		goto g
	}
	aa = 1
	aP = f + aa
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aQ != 0 {
		Y = Y + aa
		f = aP
		Z = Z - aa
		p = aQ
		goto C
	}
	C = aP
	D = 0
g:
	aR = C
	aS = D
D:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS-by == 0 {
		goto b
	}
	aT = 9068235
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aU == 0 {
		goto E
	}
	ab = b + 1
	g = aT
	ac = 4
	q = aU
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != aV {
		E = g
		F = q
		goto h
	}
	if aV == 0 {
		E = g
		F = q
		goto h
	}
	if ac == 0 {
		E = g
		F = q
		goto h
	}
	ad = 1
	aW = g + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX != 0 {
		ab = ab + ad
		g = aW
		ac = ac - ad
		q = aX
		goto F
	}
	E = aW
	F = 0
h:
	aY = E
	aZ = F
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if aZ-bz == 0 {
		goto b
	}
	a0 = 9029541
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a1 == 0 {
		goto H
	}
	ae = b + 1
	h = a0
	af = 4
	r = a1
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != a2 {
		G = h
		H = r
		goto i
	}
	if a2 == 0 {
		G = h
		H = r
		goto i
	}
	if af == 0 {
		G = h
		H = r
		goto i
	}
	ag = 1
	a3 = h + ag
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a4 != 0 {
		ae = ae + ag
		h = a3
		af = af - ag
		r = a4
		goto I
	}
	G = a3
	H = 0
i:
	a5 = G
	a6 = H
J:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-bA == 0 {
		goto b
	}
	a7 = 9118121
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a8 == 0 {
		goto K
	}
	ah = b + 1
	i = a7
	ai = 4
	s = a8
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != a9 {
		I = i
		J = s
		goto j
	}
	if a9 == 0 {
		I = i
		J = s
		goto j
	}
	if ai == 0 {
		I = i
		J = s
		goto j
	}
	aj = 1
	ba = i + aj
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bb != 0 {
		ah = ah + aj
		i = ba
		ai = ai - aj
		s = bb
		goto L
	}
	I = ba
	J = 0
j:
	bc = I
	bd = J
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd-bB == 0 {
		goto b
	}
	be = 9295289
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf == 0 {
		goto N
	}
	ak = b + 1
	j = be
	al = 3
	t = bf
O:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != bg {
		K = j
		L = t
		goto k
	}
	if bg == 0 {
		K = j
		L = t
		goto k
	}
	if al == 0 {
		K = j
		L = t
		goto k
	}
	am = 1
	bh = j + am
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bi != 0 {
		ak = ak + am
		j = bh
		al = al - am
		t = bi
		goto O
	}
	K = bh
	L = 0
k:
	bj = K
	bk = L
P:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk-bC != 0 {
		goto Q
	}
b:
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15027(m, 8983795, 57, 8616565)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	return 0
Q:
	bl = 9110405
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bm == 0 {
		goto R
	}
	an = b + 1
	k = bl
	ao = 4
	u = bm
S:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != bn {
		N = k
		O = u
		goto l
	}
	if bn == 0 {
		N = k
		O = u
		goto l
	}
	if ao == 0 {
		N = k
		O = u
		goto l
	}
	ap = 1
	bo = k + ap
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bp != 0 {
		an = an + ap
		k = bo
		ao = ao - ap
		u = bp
		goto S
	}
	N = bo
	O = 0
l:
	bq = N
	br = O
T:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if br-bG == 0 {
		goto U
	}
	Fn15027(m, 8983795, 67, 8616565)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 267)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return 0
s:
	aw = ar
	ax = 0
	goto u
v:
	aD = ay
	aE = 0
	goto x
y:
	aK = aF
	aL = 0
	goto A
B:
	aR = aM
	aS = 0
	goto D
E:
	aY = aT
	aZ = 0
	goto G
H:
	a5 = a0
	a6 = 0
	goto J
K:
	bc = a7
	bd = 0
	goto M
N:
	bj = be
	bk = 0
	goto P
a:
	return 0
R:
	bq = bl
	br = 0
	goto T
U:
	Fn15027(m, 8983795, 61, 8616565)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 155)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	return 0
n:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP != 21 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq & 65535
		goto o
	}
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8983795, 93, 8616565)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 267)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	return 0
p:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8983795, 110, 8616565)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 146)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bs = 0
	goto q
}
func Fn14073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ac, b, D, ad, ae, j, af, E, ag, ah, k, s, t, l, ai int32
	var aj, ak, n, h, al, am, u, o, an, ao, ap, d, aq, ar, as, at int32
	var c, au, F, av, aw, v, G, H, I, p, ax, J, ay, az, K, aA int32
	var aB, q, aC, aD, aE, aF, L, aG, f, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, w, aS, aT, i, r, N, O, aU, aV, P, x, Q int32
	var aW, R, y, aX, S, T, U, V, z, A, aY, W, aZ, a0, X, a1 int32
	var a2, B, Y, C, a3, a4, a5, Z, a6, aa, a7, a8, ab, g int32
	_, _, _, _, _, _ = ad, as, ay, aE, aQ, a7
	e = 0
	ac = m.G0
	b = ac - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = Fn13537(m, l0, 115, e, b+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	t = l1 - 1
	l = 0
	if s == l {
		n = l
		goto c
	}
	if t < 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= t {
		n = l
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+t<<2)))
	n = ak
c:
	h = n
m:
	if h == 0 {
		g = e
		goto b
	}
	al = Fn16972(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	o = 0
	if u == o {
		d = o
		goto d
	}
	if l1 < 0 {
		d = o
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an <= l1 {
		d = o
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+l1<<2)))
	d = ap
d:
	if d == 0 {
		g = e
		goto b
	}
	aq = Fn16178(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto n
	}
	ab = d
o:
	g = ab
b:
	m.G0 = b + 144
	return g
a:
	return 0
l:
	j = 0
	if l0 == j {
		k = j
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		k = j
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if E == 0 {
		k = j
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
e:
	h = k
	goto m
n:
	as = Fn15030(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = Fn16179(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	F = 0
	if c == F {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = Fn16529(m, av, F)
	a = m.M
	v = aw
q:
	if v == 0 {
		goto f
	}
	G = b + 72
	H = b + 132
	I = b + 76
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if p == 0 {
		goto g
	}
	if H != 0 {
		goto r
	}
s:
	if G != 0 {
		goto t
	}
u:
	if I != 0 {
		goto v
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		goto w
	}
	K = 9203405
x:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+672))
	q = Fn15101(m, aA, K, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	L = h + 4
	aG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	f = Fn14153(m, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn17029(m, aG, q, b, b+140)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto z
	}
A:
	Fn14151(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn16175(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15079(m, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn15033(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = 0
	goto b
h:
	a7 = Fn15031(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ab = aa
	goto o
f:
	Fn16175(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = d
	goto h
p:
	v = 0
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ax
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 8
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(I))) = p + 40
	goto g
w:
	ay = Fn16143(m, b+80, 50, J, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = b + 80
	goto x
y:
	Fn16175(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn15033(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 0
	goto b
B:
	w = 0
	if c == w {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = Fn16528(m, aS)
	a = m.M
	i = aT
D:
	if i <= 0 {
		C = w
		goto i
	}
	r = w
E:
	N = b + 72
	O = b + 76
	if c == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = Fn16529(m, aU, r)
	a = m.M
	P = aV
G:
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	if x == 0 {
		goto j
	}
	if N != 0 {
		goto H
	}
I:
	if O != 0 {
		goto J
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	R = 256
	y = aW & R
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if y != aX&R {
		goto K
	}
	T = Fn14155(m, L, Q)
	a = m.M
	if y != 0 {
		goto L
	}
	U = T
M:
	V = U
N:
	if V == 0 {
		goto O
	}
P:
	Y = r + 1
	if i != Y {
		r = Y
		goto E
	}
	C = i
i:
	Fn14151(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn16175(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15079(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if C != i {
		goto Q
	}
	Z = 0
R:
	aa = Z
	goto h
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aL = Fn14148(m, f, b, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto B
	}
	goto A
C:
	i = -1
	goto D
F:
	P = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(N))) = x + 8
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(O))) = x + 40
	goto j
K:
	if y != 0 {
		goto S
	}
	S = 1
T:
	V = S
	goto N
S:
	S = -1
	goto T
L:
	U = 0 - T
	goto M
O:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	W = A - aY
	if W != 0 {
		B = W
		goto k
	}
	if A != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = a1 - a2
k:
	if B == 0 {
		C = r
		goto i
	}
	goto P
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	X = Fn28009(m, aZ, a0, A)
	a = m.M
	if X != 0 {
		B = X
		goto k
	}
	goto V
Q:
	Z = d
	goto R
}
func Fn14097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, E, i, j, F, k, l, G, n, o, H, p, q, I int64
	var r, s, J, t, u, K, c, b, v, w int64
	var L, N, x, O, y, P, Q, z, R, d, S, T, A, U, e, B int32
	var V, W, C, X, Y, Z, D, aa int32
	f = 0
	if l1 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != y&-257 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 9 <= uint32(d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	B = y & 256
	if d != 0 {
		goto h
	}
	if B != 0 {
		w = f
		goto c
	}
	v = f
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return 1
d:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8977032, 344, 9182097)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 13, 786690, x, x)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8977032, 348, 9182097)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 13, 225, z, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8977032, 228, 9182060)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 13, 223, A, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
g:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0 - w
	return 1
h:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d == 1 {
		c = f
		b = g
		goto b
	}
	h = g << 8
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	i = h | E
	if d == 2 {
		c = h
		b = i
		goto b
	}
	j = i << 8
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	k = j | F
	if d == 3 {
		c = j
		b = k
		goto b
	}
	l = k << 8
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	n = l | G
	if d == 4 {
		c = l
		b = n
		goto b
	}
	o = n << 8
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = o | H
	if d == 5 {
		c = o
		b = p
		goto b
	}
	q = p << 8
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	r = q | I
	if d == 6 {
		c = q
		b = r
		goto b
	}
	s = r << 8
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	t = s | J
	if d == 7 {
		c = s
		b = t
		goto b
	}
	u = t << 8
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	c = u
	b = u | K
b:
	if B != 0 {
		goto j
	}
	if 0 <= c {
		v = b
		goto i
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8977032, 291, 9182140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 13, 223, D, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
j:
	if 0 <= c {
		w = b
		goto c
	}
	if b == int64(-9223372036854775807-1) {
		goto k
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8977032, 284, 9182140)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 13, 224, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	return 1
}
func Fn14372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, k, l, g, n, o, h, p, e, q, r, i, s, t, j int32
	var u, f, c int32
	var v, w, x, y, z, A int64
	_ = n
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 91 {
	case 0, 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto c
	case 9:
		goto e
	case 13:
		goto f
	case 14:
		goto g
	case 32:
		goto h
	case 69:
		goto i
	default:
	}
	switch l1 - 2 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	case 7:
		goto l
	case 9, 10:
		c = 1
		goto a
	}
c:
	c = 0
a:
	return c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	return 1
e:
	if l2 != 2 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	j = 0
	base.MemoryFill(m, b, j, int32(112))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	switch u - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = j
	}
p:
	if f == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	return f
h:
	if l2 != 2 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 1
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	return int32(uint32(t)>>11) & 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
		goto c
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = s
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	return 1
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	base.MemoryFill(m, b, int32(0), int32(116))
	return h
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 <= g {
		goto v
	}
w:
	goto u
v:
	n = Fn12030(m, g)
	a = m.M
	goto w
q:
	return -1
b:
	f = 1
	goto p
o:
	base.MemoryCopy(m, b, l3, int32(112))
	goto b
n:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	goto b
m:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	goto b
}
func Fn14555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, q, b, r, d, s, t, u, v, g, w, x, y, h, i int32
	var z, A, B, C, j, k, D, l, E, n, F, G, H, I, J, o int32
	var K, L, N, O, P, Q, R, e, c, S int32
	var T, U, V, W int64
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		e = f
		goto b
	}
	if l0 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = r
g:
	switch l1 - 101 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto i
	case 48:
		goto j
	case 49:
		goto k
	case 50:
		goto l
	case 51:
		goto m
	case 52:
		goto n
	case 53:
		goto o
	default:
	}
	switch l1 - 2 {
	case 0:
		goto p
	default:
	case 9:
		goto q
	}
i:
	if d == 0 {
		e = f
		goto b
	}
	Q = Fn14304(m, d, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	e = Q
b:
	c = e
a:
	S = m.G0
	m.G0 = S + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 0
	goto g
p:
	if d == 0 {
		goto r
	}
	O = Fn14304(m, d, 2, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	c = O
	goto a
q:
	if d == 0 {
		e = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 2 {
		goto s
	}
	l = h
t:
	if l == 5 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G & -16
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 6 {
		e = 0
		goto b
	}
	I = Fn14304(m, d, 11, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L | N&15
	c = I
	goto a
h:
	if d == 0 {
		e = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	u = Fn14304(m, d, 101, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x | y&15
	c = u
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	c = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	c = 1
	goto a
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
	c = 1
	goto a
l:
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	c = 1
	goto a
k:
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	c = 1
	goto a
j:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	c = 1
	goto a
c:
	return 0
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto d
	}
	z = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B & -16
	k = 0
w:
	if k == 0 {
		e = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = D
	goto t
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < C {
		goto x
	}
	j = 6
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = 1
	goto w
x:
	j = 5
	goto y
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = Fn14551(m, l0, b, E, 6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if n <= 0 {
		e = n
		goto b
	}
	goto v
r:
	c = 1
	goto a
}
func Fn14754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, T, g, U, V, W, X, i, Y, Z, k, l, D, e, b, f int32
	var d, h, r, n, c, E, F, G, aa, H, j, ab, o, s, ac, I int32
	var t, J, ad, ae, u, K, af, L, v, ag, p, N, q, w, x, O int32
	var P, ah, ai, y, z, A, Q, aj, ak, B, al, am, R, S int32
	C = 0
	Fn14384(m, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = Fn14386(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if g == 0 {
		u = C
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = Fn14412(m, g, V<<1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		u = C
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < i {
		goto f
	}
	H = i
g:
	j = H << 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if 0 < j {
		goto h
	}
	J = j
i:
	if J == 0 {
		goto j
	}
k:
	ad = Fn14752(m, l0, g, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = ad
b:
	if l3 != 0 {
		goto l
	}
c:
	return u
a:
	return 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	k = Y + i<<2 - 4
	l = Z + i<<3 - 8
	D = i + 1
m:
	e = 4
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	f = 16
	d = 1
	h = 64
	r = 24
	n = 8
	*(*int32)(unsafe.Add(a, uint32(l+e))) = int32(uint32(b)>>14)&f | int32(uint32(b)>>(uint(f)%32))&d | int32(uint32(b)>>13)&h | int32(uint32(b)>>15)&e | (int32(uint32(b)>>23)&e|(int32(uint32(b)>>21)&h|(int32(uint32(b)>>22)&f|int32(uint32(b)>>(uint(r)%32))&d)))<<(uint(f)%32) | (int32(uint32(b)>>27)&e|(int32(uint32(b)>>25)&h|(int32(uint32(b)>>26)&f|int32(uint32(b)>>28)&d)))<<(uint(r)%32) | (int32(uint32(b)>>19)&e|(int32(uint32(b)>>17)&h|(int32(uint32(b)>>18)&f|int32(uint32(b)>>20)&d)))<<(uint(n)%32)
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	E = 2
	F = 3
	*(*int32)(unsafe.Add(a, uint32(l))) = c<<(uint(E)%32)&f | c&d | c<<(uint(F)%32)&h | c<<(uint(d)%32)&e | (int32(uint32(c)>>7)&e|(int32(uint32(c)>>5)&h|(int32(uint32(c)>>6)&f|int32(uint32(c)>>(uint(n)%32))&d)))<<(uint(f)%32) | (int32(uint32(c)>>11)&e|(int32(uint32(c)>>9)&h|(int32(uint32(c)>>10)&f|int32(uint32(c)>>12)&d)))<<(uint(r)%32) | (int32(uint32(c)>>(uint(F)%32))&e|(int32(uint32(c)>>(uint(d)%32))&h|(int32(uint32(c)>>(uint(E)%32))&f|int32(uint32(c)>>(uint(e)%32))&d)))<<(uint(n)%32)
	G = D - d
	if uint32(d) < uint32(G) {
		k = k - e
		l = l - n
		D = G
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = aa
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	o = j
	s = ab + j<<2 - 4
n:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != 0 {
		t = o
		goto o
	}
	I = 1
	if I < o {
		o = o - I
		s = s - 4
		goto n
	}
	t = 0
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	J = t
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if K != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	L = af - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	p = *(*int32)(unsafe.Add(a, uint32(ag+L<<2)))
	if uint32(v) <= uint32(p) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = v - p
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = N - q
	w = 1
	x = (N - w) & 15
	if q&w == 0 {
		y = q
		z = x
		goto e
	}
	O = 1
	P = q - O
	if x != 0 {
		y = P
		z = x - O
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ai
	y = P
	z = 15
e:
	if v == p+w {
		goto d
	}
	A = z
	Q = y
q:
	if A == 0 {
		goto r
	}
	B = A - 1
s:
	if B != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = am
	R = 15
u:
	S = Q - 2
	if S != 0 {
		A = R
		Q = S
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = p
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = K - 1
	goto c
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak
	B = 15
	goto s
t:
	R = B - 1
	goto u
}
func Fn14786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var be, bf, bg, bh, d, i, j, k, bi, ac, bj, l, g, ad, ae, af int32
	var n, ag, ah, o, p, ai, aj, q, r, ak, s, t, al, u, v, am int32
	var an, ao, ap, aq, ar, as, at, bk, w, au, av, x, aw, y, z, ax int32
	var A, B, ay, C, D, az, aA, E, bl, bm, bn, bo, aB, bp, bq, br int32
	var aC, aD, aE, bs, bt, bu, aF, bv, bw, bx, by, bz, bA, bB, e, F int32
	var G, H, bC, aG, bD, I, h, aH, aI, aJ, J, aK, aL, K, L, aM int32
	var aN, N, O, aO, P, Q, aP, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, bE, T, aY, aZ, U, a0, V, W, a1, X, Y, a2, Z, aa, a3 int32
	var a4, ab, bF, bG, bH, bI, a5, bJ, bK, bL, a6, a7, a8, bM, bN, bO int32
	var a9, f, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ba, b0, b1 int32
	var b2, bb, b3, b4, b5, b6, b7, bc, b8, b9, ca, cb, cc, bd, c, b int32
	var cd int32
	be = m.G0
	m.G0 = be - 32
	bf = m.G0
	if bf < 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bg == 0 {
		goto g
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = j - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bi&4 != 0 {
		goto i
	}
	if j == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(bk+k<<2)))
	au = 0
	av = 16
	x = int32(uint32(w) >> (uint(av) % 32))
	if x != 0 {
		goto k
	}
	aw = au
l:
	if x != 0 {
		goto m
	}
	y = w
n:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto o
	}
	ax = 0
p:
	if z != 0 {
		goto q
	}
	A = y
r:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto s
	}
	ay = 0
t:
	if B != 0 {
		goto u
	}
	C = A
v:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto w
	}
	az = 0
x:
	if D != 0 {
		goto y
	}
	aA = C
z:
	E = k<<5 | base.B2i32(w != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
d:
	bl = Fn14747(m, bh, E-1, -1, 0, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+144))
	if aD != 0 {
		goto B
	}
	aF = aC
C:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	by = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bv, bw, bx, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto D
	}
E:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = G - 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bC&4 != 0 {
		goto F
	}
	if G == 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(bE+H<<2)))
	aY = 0
	aZ = 16
	U = int32(uint32(T) >> (uint(aZ) % 32))
	if U != 0 {
		goto H
	}
	a0 = aY
I:
	if U != 0 {
		goto J
	}
	V = T
K:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto L
	}
	a1 = 0
M:
	if W != 0 {
		goto N
	}
	X = V
O:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto P
	}
	a2 = 0
Q:
	if Y != 0 {
		goto R
	}
	Z = X
S:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto T
	}
	a3 = 0
U:
	if aa != 0 {
		goto V
	}
	a4 = Z
W:
	ab = H<<5 | base.B2i32(T != aY) | a0 | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
e:
	bF = Fn14747(m, bB, ab-1, -1, 0, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	if a7 != 0 {
		goto Y
	}
	a9 = a6
Z:
	f = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a9)+132))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bP, bQ, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		c = f
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+132))
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bU, bV, l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		c = f
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b1 = Fn14751(m, ba, ba, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		c = f
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bb, bb, b3, l4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		c = f
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bc, bc, b8, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		c = f
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	c = 1
c:
	b = c
b:
	cd = m.G0
	m.G0 = cd + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = 0
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ac {
		goto aa
	}
	as = i
ab:
	if j != 0 {
		goto ac
	}
	at = 0
ad:
	E = at
	goto d
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bj
	g = k
	ad = i
	ae = ac
	af = i
ae:
	if g != 0 {
		goto af
	}
	n = -1
ag:
	ag = 0
	ah = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(ah) % 32))
	if p != 0 {
		goto ah
	}
	ai = ag
ai:
	aj = 0
	if p != 0 {
		goto aj
	}
	q = o
ak:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto al
	}
	ak = aj
am:
	if r != 0 {
		goto an
	}
	s = q
ao:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto ap
	}
	al = 0
aq:
	if t != 0 {
		goto ar
	}
	u = s
as:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto at
	}
	am = 0
au:
	if v != 0 {
		goto av
	}
	an = u
aw:
	if g != 0 {
		goto ax
	}
	ao = ai | base.B2i32(o != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ay:
	ap = (n^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		l = l + 4
		g = g - aq
		ad = ap
		ae = ar
		af = n
		goto ae
	}
	as = ap
	goto ab
af:
	n = af
	goto ag
ah:
	ai = ah
	goto ai
aj:
	q = p
	goto ak
al:
	ak = 8
	goto am
an:
	s = r
	goto ao
ap:
	al = 4
	goto aq
ar:
	u = t
	goto as
at:
	am = 2
	goto au
av:
	an = v
	goto aw
ax:
	ao = ag
	goto ay
ac:
	at = as
	goto ad
j:
	E = 0
	goto d
k:
	aw = av
	goto l
m:
	y = x
	goto n
o:
	ax = 8
	goto p
q:
	A = z
	goto r
s:
	ay = 4
	goto t
u:
	C = B
	goto v
w:
	az = 2
	goto x
y:
	aA = D
	goto z
a:
	return 0
A:
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8982648, 731, 8806199)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 16, 524291, aB, aB)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b = 0
	goto b
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bs = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aE, aE, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l0)))
		aF = bu
		goto C
	}
	b = 0
	goto b
D:
	b = 0
	goto b
F:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aG {
		goto az
	}
	aW = F
aA:
	if G != 0 {
		goto aB
	}
	aX = 0
aC:
	ab = aX
	goto e
az:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	I = bD
	h = H
	aH = F
	aI = aG
	aJ = F
aD:
	if h != 0 {
		goto aE
	}
	J = -1
aF:
	aK = 0
	aL = 16
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = int32(uint32(K) >> (uint(aL) % 32))
	if L != 0 {
		goto aG
	}
	aM = aK
aH:
	aN = 0
	if L != 0 {
		goto aI
	}
	N = K
aJ:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto aK
	}
	aO = aN
aL:
	if O != 0 {
		goto aM
	}
	P = N
aN:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto aO
	}
	aP = 0
aP:
	if Q != 0 {
		goto aQ
	}
	R = P
aR:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto aS
	}
	aQ = 0
aT:
	if S != 0 {
		goto aU
	}
	aR = R
aV:
	if h != 0 {
		goto aW
	}
	aS = aM | base.B2i32(K != aN) | aO | aP | aQ + base.B2i32(1 < uint32(aR))
aX:
	aT = (J^-1)&32 + aH + aS
	aU = 1
	aV = aI - aU
	if aV != 0 {
		I = I + 4
		h = h - aU
		aH = aT
		aI = aV
		aJ = J
		goto aD
	}
	aW = aT
	goto aA
aE:
	J = aJ
	goto aF
aG:
	aM = aL
	goto aH
aI:
	N = L
	goto aJ
aK:
	aO = 8
	goto aL
aM:
	P = O
	goto aN
aO:
	aP = 4
	goto aP
aQ:
	R = Q
	goto aR
aS:
	aQ = 2
	goto aT
aU:
	aR = S
	goto aV
aW:
	aS = aK
	goto aX
aB:
	aX = aW
	goto aC
G:
	ab = 0
	goto e
H:
	a0 = aZ
	goto I
J:
	V = U
	goto K
L:
	a1 = 8
	goto M
N:
	X = W
	goto O
P:
	a2 = 4
	goto Q
R:
	Z = Y
	goto S
T:
	a3 = 2
	goto U
V:
	a4 = aa
	goto W
X:
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8982648, 746, 8806199)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a5 = 0
	Fn15028(m, 16, 524291, a5, a5)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b = 0
	goto b
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a8, a8, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(l0)))
		a9 = bO
		goto Z
	}
	b = 0
	goto b
}
func Fn14936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a4, a5, a6, a7, i, ae, s, k, a8, H, a9, b, af, ba, e, c int32
	var bb, f, bc, o, bd, I, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, J, bZ, g, ag, ah, t, u, b0, b1, l, n int32
	var h, K, ai, L, aj, p, q, ak, al, N, am, an, O, ao, ap, aq int32
	var ar, as, v, b2, at, P, au, Q, av, R, aw, ax, ay, az, aA, w int32
	var aB, b3, x, aC, aD, S, T, y, aE, aF, b4, z, aG, aH, b5, A int32
	var aI, aJ, aK, aL, r, aM, b6, B, aN, U, V, C, aO, aP, b7, D int32
	var aQ, aR, b8, E, aS, aT, aU, j, aV, d, aW, b9, aX, W, ca, F int32
	var aY, G, X, Y, aZ, a0, cb, cc, Z, aa, ab, a1, cd, ce, ac, cf int32
	var cg, a2, a3, ch, ad, ci int32
	a4 = m.G0
	m.G0 = a4 - 32
	a5 = m.G0
	if a5 < 0 {
		goto j
	}
	a6 = Fn14875(m, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if l2 != 0 {
		b = l2
		af = 0
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	H = Fn14379(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if H != 0 {
		b = H
		af = H
		goto d
	}
	ad = -1
e:
	ci = m.G0
	m.G0 = ci + 32
	return ad
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	ad = 1
	goto e
d:
	Fn14384(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = -1
	c = Fn14386(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = Fn14386(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	I = Fn14386(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if I == 0 {
		d = e
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, bf, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = e
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bi == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bO = Fn14454(m, c, c, bN, i)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		d = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bQ, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		d = e
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bU = Fn14454(m, c, c, bT, i)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		d = e
		goto b
	}
m:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, bW, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		d = e
		goto b
	}
	J = 0
	bZ = m.G0
	g = bZ - 16
	if c != 0 {
		goto n
	}
	ag = J
o:
	if ag == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if b0&4 == 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < n {
		goto s
	}
	h = n
t:
	if h <= 0 {
		w = J
		goto u
	}
	K = u
	ai = J
	L = t
	aj = h
v:
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = p ^ q
	al = 31
	N = (p - q ^ q | ak ^ p) >> (uint(al) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	am = -1
	an = N ^ am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	O = (q ^ (p ^ (q - p) | ak)) >> (uint(al) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	ao = O ^ am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	ap = 1
	aq = ao&(N|ai&an) | O&ap
	ar = 4
	as = aj - ap
	if as != 0 {
		K = K + ar
		ai = aq
		L = L + ar
		aj = as
		goto v
	}
	w = aq
u:
	if l <= n {
		r = w
		goto f
	}
	aB = l - h
	if aB&1 != 0 {
		goto w
	}
	S = w
	T = h
x:
	if aB == 1 {
		r = S
		goto f
	}
	y = u + T<<2
	aE = l - T
	aF = S
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b4 != 0 {
		goto z
	}
	z = -1
A:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	aG = -1
	aH = z ^ aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	b5 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if b5 != 0 {
		goto B
	}
	A = aG
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	aI = A ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	aJ = 1
	aK = aI&aJ | A&(aH&aJ|aF&z)
	aL = aE - 2
	if aL != 0 {
		y = y + 8
		aE = aL
		aF = aK
		goto y
	}
	r = aK
f:
	if n <= l {
		j = r
		goto c
	}
	aM = n - h
	if aM&1 != 0 {
		goto D
	}
	U = r
	V = h
E:
	if aM == 1 {
		j = U
		goto c
	}
	C = t + V<<2
	aO = n - V
	aP = U
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b7 != 0 {
		goto G
	}
	D = -1
H:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	aQ = -1
	aR = D ^ aQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	b8 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if b8 != 0 {
		goto I
	}
	E = aQ
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	aS = E ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	aT = aS | E&(aR|aP&D)
	aU = aO - 2
	if aU != 0 {
		C = C + 8
		aO = aU
		aP = aT
		goto F
	}
	j = aT
c:
	aV = j
K:
	d = base.B2i32(aV == 0)
b:
	if b != 0 {
		goto L
	}
g:
	Fn14383(m, af)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ad = d
	goto e
l:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, bj, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = e
		goto b
	}
	bm = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, o, f, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		d = e
		goto b
	}
	bo = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, I, o, f, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		d = e
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bq != 0 {
		goto M
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bB = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, o, bA, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		d = e
		goto b
	}
	bD = Fn14454(m, c, c, f, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		d = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bF, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		d = e
		goto b
	}
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bJ = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, bI, I, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		d = e
		goto b
	}
	bL = Fn14454(m, c, c, f, i)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto m
	}
	d = e
	goto b
M:
	br = Fn14460(m, f, o, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		d = e
		goto b
	}
	bt = Fn14454(m, f, f, o, i)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		d = e
		goto b
	}
	bv = Fn14457(m, c, c, f, i)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		d = e
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bx, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto N
	}
	d = e
	goto b
n:
	ag = f
	goto o
p:
	ah = 0
	aV = base.B2i32(c == ah) - base.B2i32(f == ah)
	goto K
O:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = v - b2
	if at != 0 {
		j = at
		goto c
	}
	P = 0
	if v <= P {
		j = P
		goto c
	}
	au = v<<2 - 4
	Q = au + t
	av = v + 1
	R = u + au
P:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aw == ax {
		goto Q
	}
	if uint32(ax) < uint32(aw) {
		goto R
	}
	aA = -1
S:
	j = aA
	goto c
q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b1&4 == 0 {
		goto O
	}
	goto r
s:
	h = l
	goto t
Q:
	ay = 4
	az = av - 1
	if 2 <= az {
		Q = Q - ay
		av = az
		R = R - ay
		goto P
	}
	j = P
	goto c
R:
	aA = 1
	goto S
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(u+h<<2)))
	if b3 != 0 {
		goto T
	}
	x = -1
U:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	aC = x ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aD = 1
	S = aC&aD | x&w
	T = h + aD
	goto x
T:
	x = 0
	goto U
z:
	z = 0
	goto A
B:
	A = 0
	goto C
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	if b6 != 0 {
		goto V
	}
	B = -1
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	aN = B ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aN
	U = aN | B&r
	V = h + 1
	goto E
V:
	B = 0
	goto W
G:
	D = 0
	goto H
I:
	E = 0
	goto J
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aW != 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(ca+aX<<2)))
	if uint32(W) <= uint32(F) {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = W - F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY - G
	X = 1
	Y = (aY - X) & 15
	if G&X == 0 {
		Z = G
		aa = Y
		goto i
	}
	aZ = 1
	a0 = G - aZ
	if Y != 0 {
		Z = a0
		aa = Y - aZ
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	Z = a0
	aa = 15
i:
	if W == F+X {
		goto h
	}
	ab = aa
	a1 = Z
Y:
	if ab == 0 {
		goto Z
	}
	ac = ab - 1
aa:
	if ac != 0 {
		goto ab
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	a2 = 15
ac:
	a3 = a1 - 2
	if a3 != 0 {
		ab = a2
		a1 = a3
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW - 1
	goto g
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	ac = 15
	goto aa
ab:
	a2 = ac - 1
	goto ac
}
func Fn15043(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, t, e, b, u, v, w, j, x, y, z, A, B, k, C, D int32
	var E, F, G, H, l, I, J, n, K, L, N, g, O, d, P, Q int32
	var R, h, S, T, o, U, V, W, p, X, Y, Z, aa, ab, ac, ad int32
	var q, ae, af, ag, ah, r, ai, aj, ak, al, i, am, c, an, ao, s int32
	f = 0
	t = m.G0
	e = t - 32
	m.G0 = e
	b = Fn14198(m, 23373720)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	y = Fn17028(m, l0, 23440220, e, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn14148(m, D, e, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J != 0 {
		goto c
	}
	n = Fn14198(m, 23373640)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8988309, 93, 8473953)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 54, 524342, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = g
b:
	Fn16622(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15036(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = 0
g:
	m.G0 = e + 32
	return s
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988309, 75, 8473953)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 54, 524342, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988309, 79, 8473953)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 54, 524299, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
f:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8988309, 83, 8473953)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 54, 524301, l, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
	goto b
c:
	d = Fn14198(m, 23553016)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn17055(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn16524(m, Z, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn14151(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = Fn14149(m, l0+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = r
	if r != 0 {
		s = b
		goto g
	}
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8988309, 114, 8473953)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 54, 524301, i, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = i
	goto b
h:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8988309, 97, 8473953)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 54, 524301, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
i:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8988309, 102, 8473953)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 54, 524299, p, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = d
	goto b
j:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8988309, 106, 8473953)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 54, 524303, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn15189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var H, b, s, I, t, J, K, n, L, o, h, N, O, P, e, u int32
	var Q, v, c, w, x, p, y, z, R, S, T, U, V, W, X, f int32
	var A, Y, B, q, C, Z, i, aa, ab, D, ac, ad, ae, af, ag, ah int32
	var d, ai, aj, E, ak, al, am, r, an, g, ao, ap, aq, ar, F, G int32
	var j, k, l, as, at int32
	_, _ = S, T
	H = m.G0
	b = H - 96
	m.G0 = b
	s = Fn16144(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto j
	}
	T = Fn14109(m, b+16, 80, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8986999, 114, 8419504)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	Fn15028(m, 6, 121, 8560572, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = 0
l:
	G = 0
	j = F
	k = G
	l = G
b:
	Fn15124(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15079(m, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = b + 96
	return l
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = 0
	if l1 == C {
		i = 0
		goto e
	}
	if l2 != -1 {
		i = l2
		goto e
	}
	Z = Fn28022(m, l1)
	a = m.M
	i = Z
e:
	if q == -1 {
		d = C
		goto f
	}
	aa = Fn16136(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = Fn15145(m, l6, aa, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		d = D
		goto f
	}
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8986999, 127, 8419504)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn16136(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15028(m, 6, 160, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		F = 0
		goto l
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	if t != 0 {
		goto m
	}
n:
	u = Fn16146(m, b+16, 23377968, 34, 24, 9827)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto d
	}
	goto i
m:
	Fn16531(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[131]))
	n = Fn16522(m, K, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[131]))
	h = 0
	if o == h {
		e = h
		goto c
	}
	if n < 0 {
		e = h
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N <= n {
		e = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+n<<2)))
	e = P
c:
	if e != 0 {
		f = e
		goto d
	}
	goto n
j:
	v = b + 16
	c = 0
o:
	w = v + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	if x == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	p = c + 1
	if 79 != p {
		c = p
		goto o
	}
	y = v + p
	z = c + 9082592
q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	S = Fn28022(m, z)
	a = m.M
	goto k
p:
	y = w
	z = 9082591 + c
	goto q
f:
	if B == -1 {
		goto r
	}
	ai = Fn16136(m, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = Fn15101(m, l6, ai, l7)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto g
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8986999, 137, 8419504)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 161, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = d
	k = r
	l = 0
	goto b
g:
	if A != 0 {
		goto s
	}
	aq = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, i, l3, d, g, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = d
	k = g
	l = aq
	goto b
r:
	g = 0
	goto g
s:
	ao = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, i, l3, d, g, l5, l6, l7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = d
	k = g
	l = ao
	goto b
}
func Fn15696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var l, u, b, v, w, n, x, o, y, i, z, A, c, p, q, d int32
	var r, s, B, e, C, f, D, g, E, h, F, j, G, H, I, J int32
	var k int32
	var K, L, N, O, P, Q, R, S, T, U, t, V, W int64
	l = 0
	u = m.G0
	b = u - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l5
	if 4294967296 <= uint64(l5|l6) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 33554432
	o = Fn15501(m, l9, 9023370, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = Fn15497(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15503(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		k = l
		goto b
	}
	c = b + 32
	if l0 != 0 {
		goto d
	}
	p = 9357320
e:
	if l0 != 0 {
		goto f
	}
	q = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512598
	d = b + 12
	if l2 != 0 {
		goto h
	}
	r = 9357320
i:
	if l2 != 0 {
		goto j
	}
	s = 0
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473252
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = L
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8690963
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	f = b + 12
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8623239
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	g = b + 12
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = 8632053
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	h = b + 12
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8539754
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = U
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(j))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	H = Fn15499(m, i, l7, l8, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15498(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = base.B2i32(H == 1)
b:
	m.G0 = b + 208
	return k
c:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8976715, 50, 8419316)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 187, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = l
		goto b
	}
a:
	return 0
d:
	p = l0
	goto e
f:
	q = l1
	goto g
h:
	r = l2
	goto i
j:
	s = l3
	goto k
}
func Fn15975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, x, h, y, z, c, A, e, i, j, f, k, B, l, n int32
	var C, D, E, o, F, d, p, q, g, r, G, s, t, H, I, J int32
	var u, K, L, N, v, O int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch z - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8978721, 209, 8458952)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 15, 124, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 202, 8458952)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 786690, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(l2) {
		goto e
	}
	q = l2 + b
	if d != l2 {
		goto f
	}
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(q-1))))
	if 0 <= H {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 15, 126, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*int8)(unsafe.Add(a, uint32(b+c-1))))
	e = A >> 7
	if uint32(c) < uint32(l2) {
		goto j
	}
	j = l2 + b
	if c != l2 {
		goto k
	}
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if 0 <= base.I32_extend8_s(C^e) {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 15, 126, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
j:
	i = l2 - c
	if i != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	return 1
o:
	base.MemoryFill(m, c+l1, e, i)
	goto p
q:
	base.MemoryCopy(m, l1, b, c)
	goto r
m:
	if l2 != 0 {
		goto s
	}
t:
	return 1
k:
	f = j
	k = c - l2
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != e&255 {
		goto n
	}
	l = 1
	n = k - l
	if n != 0 {
		f = f + l
		k = n
		goto u
	}
	goto l
s:
	base.MemoryCopy(m, l1, b, l2)
	goto t
e:
	p = l2 - d
	if p != 0 {
		goto v
	}
w:
	if d != 0 {
		goto x
	}
y:
	return 1
v:
	base.MemoryFill(m, d+l1, int32(0), p)
	goto w
x:
	base.MemoryCopy(m, l1, b, d)
	goto y
h:
	if l2 != 0 {
		goto z
	}
A:
	return 1
f:
	g = q
	r = d - l2
B:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G != 0 {
		goto i
	}
	s = 1
	t = r - s
	if t != 0 {
		g = g + s
		r = t
		goto B
	}
	goto g
z:
	base.MemoryCopy(m, l1, b, l2)
	goto A
}
func Fn16192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, N, b, s, O, t, c, P, u, i, j, k, v, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, C, ab, e, l, w, n, ac, ad int32
	var D, x, E, F, y, o, p, G, f, q, z, A, H, ae, af, I int32
	var B, J, K, g, r, ag, d, ah, ai, L, aj, ak int32
	h = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 == h {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = O
g:
	if s < 65 {
		goto h
	}
	Fn15864(m, 9091427, 8974385, 92)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	goto g
h:
	if uint32(t) < 17 {
		goto i
	}
	Fn15864(m, 9091536, 8974385, 93)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l3 != 0 {
		goto j
	}
	L = s
k:
	m.G0 = b + 80
	return L
j:
	c = Fn15082(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	u = l5
	i = s
	j = t
	k = h
	v = h
l:
	Q = Fn15089(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = 0
		goto b
	}
	if v == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn15090(m, c, b+16, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	d = 0
b:
	Fn15083(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15911(m, b+16, 64)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		L = d
		goto k
	}
a:
	return 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = ag
	goto b
d:
	V = Fn15090(m, c, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = 0
		goto b
	}
	if l2 == 0 {
		goto n
	}
	X = Fn15090(m, c, l2, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = 0
		goto b
	}
n:
	Z = Fn15092(m, c, b+16, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = 0
		goto b
	}
	if i == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = u
	l = 0
	w = i
	n = ab
p:
	if l == n {
		y = e
		o = w
		p = n
		goto e
	}
	if e != 0 {
		goto q
	}
	D = n
	x = 0
r:
	E = 1
	F = w - E
	if F != 0 {
		e = x
		l = l + E
		w = F
		n = D
		goto p
	}
	y = x
	o = 0
	p = i
e:
	if j == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == G {
		g = j
		r = k
		goto c
	}
	f = k
	q = p
	z = j
	A = G
t:
	if q == A {
		goto u
	}
	H = 0
	if f != 0 {
		goto v
	}
	I = A
	B = H
w:
	J = 1
	K = z - J
	if K != 0 {
		f = B
		q = q + J
		z = K
		A = I
		goto t
	}
	g = H
	r = B
c:
	if o|g != 0 {
		u = y
		i = o
		j = g
		k = r
		v = v + 1
		goto l
	}
	goto m
o:
	C = 0
	y = u
	o = C
	p = C
	goto e
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+l))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = ad
	x = e + 1
	goto r
s:
	g = 0
	r = k
	goto c
u:
	g = z
	r = f
	goto c
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+q))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = af
	B = f + 1
	goto w
}
func Fn16695(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, ax, I, ay, J, l, d, c, K, az, L, o, s, aA, aB int32
	var aC, i, b, w, t, aD, aE, aF, j, aG, N, O, aH, aI, p, u int32
	var aJ, P, Q, aK, aL, k, x, aM, R, y, aN, S, T, U, V, aO int32
	var W, z, aP, X, Y, Z, aa, aQ, ab, A, aR, ac, ad, ae, af, ag int32
	var aS, h, aT, aU, aV, aW, B, aX, aY, ah, aZ, q, a0, a1, a2, ai int32
	var a3, a4, aj, C, a5, ak, al, am, an, a6, ao, D, E, v, a7, a8 int32
	var a9, n, ba, ap, aq, ar, bb, as, F, bc, at, au, av, aw, e, f int32
	var g, bd, be, G int32
	r = 0
	H = 1
	if l0 == r {
		G = H
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ax {
	case 0:
		G = H
		goto c
	case 1:
		goto l
	default:
	}
m:
	return 0
c:
	return G
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay
o:
	if J == 0 {
		goto m
	}
	l = r
	d = r
	c = r
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L-1 <= l {
		goto s
	}
	s = 0
	if o == s {
		i = s
		goto d
	}
	if l < 0 {
		i = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA <= l {
		i = s
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+l<<2)))
	i = aC
d:
	b = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = l + 1
	if w == b {
		j = b
		goto e
	}
	if t < 0 {
		j = b
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if aD <= t {
		j = b
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t<<2)))
	j = aF
e:
	if i == 0 {
		e = b
		f = d
		g = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	switch aG {
	case 0:
		goto t
	case 1:
		goto u
	default:
		e = b
		f = d
		g = c
	}
b:
	Fn14151(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14406(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = e
	goto c
n:
	J = -1
	goto o
s:
	if o == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = a6
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = ao - 1
	v = 0
	if D == v {
		n = v
		goto f
	}
	if E < 0 {
		n = v
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 <= E {
		n = v
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+E<<2)))
	n = a9
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba != 1 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	as = 256
	F = bb & as
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if F != bc&as {
		goto x
	}
	au = Fn14155(m, aq, ar)
	a = m.M
	if F != 0 {
		goto y
	}
	av = au
z:
	aw = av
A:
	if 0 < aw {
		e = 0
		f = d
		g = c
		goto b
	}
g:
	e = 1
	f = d
	g = c
	goto b
q:
	L = -1
	goto r
h:
	if j == 0 {
		e = b
		f = d
		g = c
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	switch aJ {
	case 0:
		goto B
	case 1:
		goto C
	default:
		e = b
		f = d
		g = c
		goto b
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	p = aI
	u = aH
	goto h
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = N
	u = N
	goto h
i:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = 256
	y = aM & R
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != aN&R {
		goto D
	}
	T = Fn14155(m, p, k)
	a = m.M
	if y != 0 {
		goto E
	}
	U = T
F:
	V = U
G:
	if 0 <= V {
		e = b
		f = d
		g = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = 256
	z = aO & W
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if z != aP&W {
		goto H
	}
	Y = Fn14155(m, p, u)
	a = m.M
	if z != 0 {
		goto I
	}
	Z = Y
J:
	aa = Z
K:
	if 0 < aa {
		e = b
		f = d
		g = c
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = 256
	A = aQ & ab
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != aR&ab {
		goto L
	}
	ad = Fn14155(m, k, x)
	a = m.M
	if A != 0 {
		goto M
	}
	ae = ad
N:
	af = ae
O:
	if 0 < af {
		e = b
		f = d
		g = c
		goto b
	}
	if d != 0 {
		h = d
		goto j
	}
	ag = Fn14407(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ag != 0 {
		h = ag
		goto j
	}
	B = 0
k:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8987377, 301, 8719757)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 34, 524291, ah, ah)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = b
	f = B
	g = c
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = aL
	x = aK
	goto i
B:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = P
	x = P
	goto i
D:
	if y != 0 {
		goto P
	}
	S = 1
Q:
	V = S
	goto G
P:
	S = -1
	goto Q
E:
	U = 0 - T
	goto F
H:
	if z != 0 {
		goto R
	}
	X = 1
S:
	aa = X
	goto K
R:
	X = -1
	goto S
I:
	Z = 0 - Y
	goto J
L:
	if A != 0 {
		goto T
	}
	ac = 1
U:
	af = ac
	goto O
T:
	ac = -1
	goto U
M:
	ae = 0 - ad
	goto N
V:
	q = Fn14101(m, h, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if q == 0 {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = 256
	C = a4 & aj
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C != a5&aj {
		goto X
	}
	al = Fn14155(m, q, k)
	a = m.M
	if C != 0 {
		goto Y
	}
	am = al
Z:
	an = am
aa:
	if an < 0 {
		l = t
		d = h
		c = q
		goto p
	}
	e = b
	f = h
	g = q
	goto b
j:
	aT = Fn14102(m, u, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		B = h
		goto k
	}
	aV = Fn14496(m, h, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto V
	}
	B = h
	goto k
a:
	return 0
W:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8987377, 307, 8719757)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 34, 524301, ai, ai)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
X:
	if C != 0 {
		goto ab
	}
	ak = 1
ac:
	an = ak
	goto aa
ab:
	ak = -1
	goto ac
Y:
	am = 0 - al
	goto Z
v:
	ao = -1
	goto w
x:
	if F != 0 {
		goto ad
	}
	at = 1
ae:
	aw = at
	goto A
ad:
	at = -1
	goto ae
y:
	av = 0 - au
	goto z
}
func Fn17463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, e, x, y, c, i, j, k, l, n, o, p, E, F, G int32
	var H, t, I, J, K, q, r, s, f, g, h, z, A, L, N, O int32
	var P, u, Q, R, S, T, U, v, V, B, C, W, X, Y, Z, w int32
	var aa, b int32
	var ab, ac int64
	d = 0
	D = m.G0
	e = D - 32
	m.G0 = e
	if l0 == d {
		b = d
		goto b
	}
	x = 1
	if l1 == 0 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		b = x
		goto b
	}
	c = l1
	i = 0
	j = y
	k = d
	l = d
	n = d
	o = d
	p = d
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch E - 105 {
	case 0:
		goto i
	default:
		q = i
		r = k
		s = l
		f = n
		g = o
		h = p
	case 2:
		goto j
	case 12:
		goto k
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		i = q
		j = A
		k = r
		l = s
		n = f
		o = g
		p = h
		goto h
	}
	if f == 0 {
		goto f
	}
	L = Fn15981(m, f, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8990433, 114, 8530770)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 104, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = u
b:
	m.G0 = e + 32
	return b
d:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8969007, t, 8614657)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	Fn15028(m, 57, 252, 8909657, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if k == 0 {
		q = i
		r = c
		s = l
		f = n
		g = o
		h = c
		goto c
	}
	t = 68
	goto d
e:
	q = i
	r = k
	s = l
	f = n
	g = o
	h = p
	goto c
k:
	H = Fn28015(m, 8426937, j+1)
	a = m.M
	if H == 0 {
		goto l
	}
	goto e
j:
	G = Fn28015(m, 8686215, j+1)
	a = m.M
	if G != 0 {
		goto e
	}
	if l == 0 {
		q = i
		r = k
		s = c
		f = n
		g = c
		h = p
		goto c
	}
	t = 57
	goto d
i:
	F = Fn28015(m, 8686229, j+1)
	a = m.M
	if F != 0 {
		goto e
	}
	if i == 0 {
		q = c
		r = k
		s = l
		f = c
		g = o
		h = p
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if g == 0 {
		goto g
	}
	R = Fn15981(m, g, 32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8990433, 119, 8530770)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 104, v, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = v
	goto b
g:
	B = 1
	if h == 0 {
		b = B
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac
	C = 16
	W = Fn15996(m, h, e+C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		b = B
		goto b
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8990433, 129, 8530770)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 104, w, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = w
	goto b
}
func Fn18481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, e, av, aw, i, ax, c, ay, az, aA, j, aB, k, R, aC, aD int32
	var l, aE, f, n, S, T, aF, aG, o, aH, p, U, aI, aJ, q, aK int32
	var r, d, aL, aM, s, aN, t, u, v, aO, V, aP, w, g, W, X int32
	var Y, x, Z, aa, y, z, ab, ac, A, B, ad, C, D, ae, E, F int32
	var af, ag, ah, ai, aj, ak, al, am, aQ, G, an, ao, H, ap, I, J int32
	var aq, K, L, ar, N, O, as, at, P, h, aR, aS, aT, aU, aV, aW int32
	var aX, aY, b, aZ, a0, Q int32
	_ = aZ
	au = m.G0
	e = au - 16
	m.G0 = e
	if l3 != 0 {
		goto i
	}
	c = Fn17133(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if l4&1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if R != 0 {
		f = R
		n = 8411311
		goto c
	}
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8976417, 140, 8435709)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 221, l, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = l
b:
	aZ = Fn14297(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = b
d:
	m.G0 = e + 16
	return Q
i:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8976417, 713, 8856211)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		Q = i
		goto d
	}
a:
	return 0
j:
	Q = 0
	goto d
k:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8976417, 126, 8435709)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 786690, j, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = j
	goto b
c:
	S = 0
	if l4&3 == S {
		p = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if T != 0 {
		p = T
		goto e
	}
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8976417, 147, 8435709)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 220, o, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = o
	goto b
m:
	f = k
	n = l4 << 29 >> 31 & 8517651
	goto c
l:
	k = 0
	if l4&2 == k {
		goto m
	}
	f = k
	n = 8411326
	goto c
e:
	if l4&4 == 0 {
		r = 0
		goto f
	}
	U = l2 + 8
	if U != 0 {
		r = U
		goto f
	}
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8976417, 154, 8435709)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 226, q, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = q
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto n
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = u - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO&4 != 0 {
		goto o
	}
	if u == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(aQ+v<<2)))
	an = 0
	ao = 16
	H = int32(uint32(G) >> (uint(ao) % 32))
	if H != 0 {
		goto q
	}
	ap = an
r:
	if H != 0 {
		goto s
	}
	I = G
t:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto u
	}
	aq = 0
v:
	if J != 0 {
		goto w
	}
	K = I
x:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto y
	}
	ar = 0
z:
	if L != 0 {
		goto A
	}
	N = K
B:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto C
	}
	as = 0
D:
	if O != 0 {
		goto E
	}
	at = N
F:
	P = v<<5 | base.B2i32(G != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	h = 0
	aR = Fn14335(m, c, 9345199, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		b = h
		goto b
	}
	if f != 0 {
		goto G
	}
H:
	if p != 0 {
		goto I
	}
J:
	if r != 0 {
		goto K
	}
h:
	b = 1
	goto b
n:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8976417, 161, 8435709)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 57, 158, s, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = s
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < V {
		goto L
	}
	al = t
M:
	if u != 0 {
		goto N
	}
	am = 0
O:
	P = am
	goto g
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	g = v
	W = t
	X = V
	Y = t
P:
	if g != 0 {
		goto Q
	}
	x = -1
R:
	Z = 0
	aa = 16
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	z = int32(uint32(y) >> (uint(aa) % 32))
	if z != 0 {
		goto S
	}
	ab = Z
T:
	ac = 0
	if z != 0 {
		goto U
	}
	A = y
V:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto W
	}
	ad = ac
X:
	if B != 0 {
		goto Y
	}
	C = A
Z:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto aa
	}
	ae = 0
ab:
	if D != 0 {
		goto ac
	}
	E = C
ad:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto ae
	}
	af = 0
af:
	if F != 0 {
		goto ag
	}
	ag = E
ah:
	if g != 0 {
		goto ai
	}
	ah = ab | base.B2i32(y != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
aj:
	ai = (x^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		w = w + 4
		g = g - aj
		W = ai
		X = ak
		Y = x
		goto P
	}
	al = ai
	goto M
Q:
	x = Y
	goto R
S:
	ab = aa
	goto T
U:
	A = z
	goto V
W:
	ad = 8
	goto X
Y:
	C = B
	goto Z
aa:
	ae = 4
	goto ab
ac:
	E = D
	goto ad
ae:
	af = 2
	goto af
ag:
	ag = F
	goto ah
ai:
	ah = Z
	goto aj
N:
	am = al
	goto O
p:
	P = 0
	goto g
q:
	ap = ao
	goto r
s:
	I = H
	goto t
u:
	aq = 8
	goto v
w:
	K = J
	goto x
y:
	ar = 4
	goto z
A:
	N = L
	goto B
C:
	as = 2
	goto D
E:
	at = O
	goto F
G:
	aT = Fn15199(m, c, 9158318, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = h
		goto b
	}
	goto H
I:
	aV = Fn15199(m, c, 9298952, p)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		b = h
		goto b
	}
	goto J
K:
	aX = Fn15201(m, c, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = h
		goto b
	}
	goto h
	goto h
}
func Fn19004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, z, A, b, B, q, g, C, r, s, D, E, h, F, t int32
	var G, H, e, I, J, K, c, L, N, O, u, v, P, w, Q, R int32
	var S, T, i, U, V, j, W, X, k, Y, Z, l, aa, ab, f, n int32
	var o, ac, ad, ae, x int32
	var p int64
	d = 0
	if l0 == d {
		f = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		f = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z == 0 {
		goto f
	}
g:
	b = Fn15922(m, l0, 128, 8981648, 1720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		f = d
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == q {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto h
	}
	s = l1 & -2
i:
	switch s&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto e
	default:
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if U == 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W == 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Y == 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aa == 0 {
		goto r
	}
s:
	f = b
b:
	x = f
t:
	return x
e:
	Fn15908(m, b, 8981648, 1756)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	goto t
d:
	Fn15908(m, o, 8981648, 1587)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15908(m, n, 8981648, 1588)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		f = d
		goto b
	}
	goto g
a:
	return 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + T<<9
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = Fn15922(m, g, H, 8981648, 1743)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = Fn15905(m, K, 8981648, 1744)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		n = c
		o = e
		goto d
	}
	if c == 0 {
		n = c
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	u = O << 9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + u
	v = c + u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if w != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 32
	goto c
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	h = Fn15922(m, g, E, 8981648, 1739)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto u
	}
	t = 0
	n = t
	o = t
	goto d
h:
	if l1&1 != 0 {
		goto x
	}
	r = l1
y:
	s = r
	goto i
x:
	r = l1 & -3
	goto y
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryCopy(m, c, Q, w)
	goto w
l:
	V = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = V + 1
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = X + 1
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = Z + 1
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ab + 1
	goto s
}
func Fn19528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, E, l, k, F, G, b, H, I, J, K, e, L, N, O int32
	var P, Q, n, o, R, S, p, T, U, V, W, X, Y, q, Z, r int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, s, f, t, u, v, g int32
	var w, x, ak, al, am, an, ao, ap, y, h, z, A, B, i, C, D int32
	var aq, ar, as, j int32
	_, _ = al, ar
	d = m.G0
	c = d + -64
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	l = l2
f:
	k = 1
	if l1 == 0 {
		j = k
		goto c
	}
	F = Fn28022(m, l1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15101(m, G, l1, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	e = Fn19502(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if b == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = 1
	o = int32(uint32(Q)>>(uint(n)%32)) & n
j:
	if o != 0 {
		goto k
	}
	U = Fn19529(m, l0, l1, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	if 50 <= uint32(F) {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if q&2 == 0 {
		goto m
	}
	if q&4 == 0 {
		goto n
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15083(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = l0 + 32
	h = 0
p:
	z = y + h
	A = l1 + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	i = h + 1
	if 49 != i {
		h = i
		goto p
	}
	C = y + i
	D = l1 + i
r:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	ar = Fn28022(m, D)
	a = m.M
	j = k
c:
	m.G0 = c - -64
	return j
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = E
	goto f
b:
	Fn15079(m, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		j = 0
		goto c
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8984821, 396, 8886232)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn15028(m, 57, 122, 8933269, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8984821, 402, 8886232)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn15028(m, 57, 174, 8560051, d+-48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	o = 0
	goto j
k:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8984821, 413, 8886232)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 183, p, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8984821, 435, 8886232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	Fn15028(m, 57, 122, 8736913, d+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if Z == 0 {
		goto d
	}
	r = l0 + 32
	aa = Fn15168(m, b, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8984821, 442, 8886232)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	Fn15028(m, 57, 174, 8569731, d+-16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	Fn15079(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = k
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag == 0 {
		goto s
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15079(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	s = l0 + 96
	f = 0
u:
	t = s + f
	u = l1 + f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(v)
	g = f + 1
	if 49 != g {
		f = g
		goto u
	}
	w = s + g
	x = l1 + g
w:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ak)
	al = Fn28022(m, x)
	a = m.M
	goto o
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah + 1
	goto t
v:
	w = t
	x = u
	goto w
q:
	C = z
	D = A
	goto r
}
func Fn20028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, l, I, n, o, J, K, p, L, q, h, N, O, r, s int32
	var P, Q, R, S, t, u, b, v, c, T, U, w, x, V, W, i int32
	var y, z, f, j, A, X, Y, B, k, Z, aa, C, ab, ac, ad, D int32
	var ae, af, d, E, g int32
	var ag, F, ah, G, ai, aj int64
	_ = Q
	H = m.G0
	e = H - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= uint32(q) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N == 0 {
		goto g
	}
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag * base.I64_extend_i32_u(h)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto i
	}
	t = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
d:
	if l1 == 0 {
		goto k
	}
	u = l0 + 112
	b = l1
l:
	v = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(c) {
		d = v
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if U&16 != 0 {
		d = v
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	w = 1
	x = base.B2i32(c != w)
	if x == 0 {
		goto m
	}
	G = F
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, k, base.I32_wrap_i64(G), F*base.I64_extend_i32_u(c-w))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ac) < uint32(c) {
		goto q
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ad + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if D == 0 {
		d = C
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn20246(m, D, c, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = C
b:
	if d != 0 {
		g = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		b = E
		goto l
	}
	g = d
c:
	m.G0 = e + 16
	return g
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, l, J&17334113|30, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto c
	}
	goto f
a:
	return 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(O) <= uint32(q) {
		goto d
	}
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(s)+40))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, 5, e+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = S
	goto j
k:
	g = 0
	goto c
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(W)+112))
	y = 16
	z = -16711936
	f = 8
	j = int32(uint32((i^base.I32_rotr(i, y))&z)>>(uint(f)%32)) ^ base.I32_rotr(i, f) + 1
	A = int32(uint32((j^base.I32_rotr(j, y))&z)>>(uint(f)%32)) ^ base.I32_rotr(j, f)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = A
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+96)) = -862638592
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	G = ah
	goto n
o:
	ai = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(u))) = aj
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	goto r
}
func Fn20234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, F, c, a, G, H, I, J, K, L, N, O, x, d, y, z int32
	var A, B, e, P, Q, R, C, D, E int32
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	g = f & 255
	if 0 <= f {
		c = g
		a = l1
	} else {
		h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
		i = g<<7&16256 | h&127
		if 0 <= h {
			c = i
			a = l1 + 1
		} else {
			j = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
			k = j&127 | i<<7
			if 0 <= j {
				c = k
				a = l1 + 2
			} else {
				l = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
				n = l&127 | k<<7
				if 0 <= l {
					c = n
					a = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+4)))
					p = o&127 | n<<7
					if 0 <= o {
						c = p
						a = l1 + 4
					} else {
						q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+5)))
						r = q&127 | p<<7
						if 0 <= q {
							c = r
							a = l1 + 5
						} else {
							s = int32(*(*int8)(unsafe.Add(b, uint32(l1)+6)))
							t = s&127 | r<<7
							if 0 <= s {
								c = t
								a = l1 + 6
							} else {
								u = int32(*(*int8)(unsafe.Add(b, uint32(l1)+7)))
								v = 7
								w = u&127 | t<<(uint(v)%32)
								if 0 <= u {
									c = w
									a = l1 + v
								} else {
									F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
									c = F&127 | w<<7
									a = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if 0 <= G {
		d = a + 2
	} else {
		H = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
		if 0 <= H {
			d = a + 3
		} else {
			I = int32(*(*int8)(unsafe.Add(b, uint32(a)+3)))
			if 0 <= I {
				d = a + 4
			} else {
				J = int32(*(*int8)(unsafe.Add(b, uint32(a)+4)))
				if 0 <= J {
					d = a + 5
				} else {
					K = int32(*(*int8)(unsafe.Add(b, uint32(a)+5)))
					if 0 <= K {
						d = a + 6
					} else {
						L = int32(*(*int8)(unsafe.Add(b, uint32(a)+6)))
						if 0 <= L {
							d = a + 7
						} else {
							N = int32(*(*int8)(unsafe.Add(b, uint32(a)+7)))
							if 0 <= N {
								d = a + 8
							} else {
								O = int32(*(*int8)(unsafe.Add(b, uint32(a)+8)))
								if O < 0 {
									x = 10
								} else {
									x = 9
								}
								d = a + x
							}
						}
					}
				}
			}
		}
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if uint32(c) <= uint32(y) {
		z = 4
		A = c - l1 + d
		if uint32(A) <= uint32(z) {
			B = z
		} else {
			B = A
		}
		E = B
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		P = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(b, uint32(P)+40))
		R = base.I32_rem_u_s(c-e, Q-4)
		C = e + R
		if uint32(y) < uint32(C) {
			D = e
		} else {
			D = C
		}
		E = d - l1 + D + 4
	}
	return E & 65535
}
func Fn20281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, G, q, d, h, k, r, H, I, J, s, K, L, t, u int32
	var N, O, l, P, n, Q, R, S, v, w, x, y, T, z, U, o int32
	var c, V, W, A, B, C, p, D, f, e, i, g, X, j, Y, Z int32
	var aa, E int32
	F = m.G0
	b = F - 16
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if G == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	d = l1
e:
	h = d + 1
	if 2 <= uint32(h) {
		goto h
	}
	u = 0
i:
	if h == u {
		d = h
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = base.I32_div_u_s(q, N)
	if d == O {
		d = h
		goto e
	}
	l = d + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(P) < uint32(l) {
		goto a
	}
	n = Fn20275(m, l0, l, b+7, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if n != 0 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if R != 4 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != l1 {
		goto a
	}
	f = 101
	e = 0
	i = l
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	if l2 != 0 {
		goto j
	}
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if X&32 != 0 {
		goto k
	}
	Fn19977(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	m.G0 = b + 16
	if f != 101 {
		goto l
	}
	E = 0
m:
	return E
a:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto n
	}
	y = 2
o:
	T = *(*int32)(unsafe.Add(a, uint32(x)+220))
	z = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, l1, b+12, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if z == 0 {
		goto p
	}
	f = z
	e = 0
	i = w
	goto c
h:
	k = 1
	r = d - k
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = base.I32_div_u_s(H, int32(5))
	J = base.I32_rem_u_s(r, I+k)
	s = r - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = base.I32_div_u_s(q, K)
	if s+k == L {
		goto q
	}
	t = 2
r:
	u = t + s
	goto i
q:
	t = 3
	goto r
f:
	v = 0
	if n != 0 {
		f = n
		e = v
		i = v
		goto c
	}
	goto a
b:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 8
	f = 0
	e = c
	i = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(D)%32)) ^ base.I32_rotr(p, D)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	if l1 == 1 {
		goto t
	}
	B = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(B)
	C = A
	goto g
n:
	y = w
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 != V {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = W
	goto g
t:
	B = 100
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto d
k:
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = Z - 1
	goto d
l:
	E = f
	goto m
}
func Fn20589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, D, j, E, t, F, b, k, i, u, v, w, x, d, G, H int32
	var I, J, l, e, y, K, L, z, A, B, f, c, N, O, P, Q int32
	var g, R, S, T, n, U, V, W, X, o, p, q, Y, r, C, Z int32
	var h int32
	s = 0
	D = m.G0
	j = D - 16
	m.G0 = j
	if l2 == s {
		h = l1
		goto a
	}
	if l1 != 0 {
		goto f
	}
	t = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		h = l1
		goto a
	}
	b = l1
	k = s
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = k << 4
	v = l2 + 8 + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if J != 0 {
		h = b
		goto a
	}
	if l3 != 0 {
		goto j
	}
	g = 0
d:
	if b == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < U {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = Fn20575(m, V, b, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	o = W
m:
	if o != 0 {
		q = o
		goto e
	}
	r = 0
n:
	C = k + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < Z {
		b = r
		k = C
		goto h
	}
	h = r
a:
	m.G0 = j + 16
	return h
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = E
	goto g
b:
	N = Fn20636(m, c, j+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		g = f
		goto d
	}
	P = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q & -805308417
	g = f
	goto d
j:
	B = 0
	f = B
	c = B
	goto b
o:
	if l3 == 0 {
		g = d
		goto d
	}
	l = 0
	if d == l {
		goto p
	}
	e = d
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&532480 == 0 {
		goto r
	}
	if y&524288 != 0 {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if L != 114 {
		goto t
	}
	z = e + 12
u:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		e = A
		goto q
	}
	f = d
	c = l
	goto b
i:
	x = 0
	d = Fn20565(m, i, w, x, x)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if H == 0 {
		goto o
	}
	if d == 0 {
		h = b
		goto a
	}
	Fn19924(m, i, d)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		h = b
		goto a
	}
c:
	return 0
p:
	f = 0
	c = l
	goto b
r:
	f = d
	c = e
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = K + 8
	goto u
t:
	f = d
	c = e
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	*(*uint8)(unsafe.Add(a, uint32(q+t<<4+u+16))) = uint8(Y)
	r = q
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	p = b + n<<4
	*(*int32)(unsafe.Add(a, uint32(p+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = g
	q = b
	goto e
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = Fn20509(m, R, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	o = S
	goto m
}
func Fn20699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, c, n, f, F, o, p, g, q, r, G, s, t, u, H, I int32
	var b, J, v, w, h, x, y, K, i, L, e, z, A, j, N, O int32
	var P, Q, k, B, R, S, T, U, V, W, l, X, C, D, Y, d int32
	var Z int32
	E = m.G0
	c = E - 16
	m.G0 = c
	n = l1 + 52
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if F&1 != 0 {
		goto d
	}
	t = n
e:
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn20112(m, l0, u, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		d = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto f
	}
	h = v + 12
	x = -1
g:
	y = x + 1
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != K {
		h = h + 16
		x = y
		goto g
	}
	i = y
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	L = *(*int32)(unsafe.Add(a, uint32(v+i<<4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	e = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if z == 2 {
		goto i
	}
	A = e
j:
	if z == 1 {
		goto k
	}
	j = A
l:
	if j != 0 {
		goto m
	}
	P = Fn20695(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = e
		goto b
	}
	if l4 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+364))
	if B == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+181)))
	if R != 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+368))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	l = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, T, 26, U, V, 0, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 1 {
		goto n
	}
	if l&-3 == 0 {
		goto o
	}
	C = 1
	D = 8652067
p:
	Fn19984(m, l0, D, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	d = e
b:
	Fn20386(m, f, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = c + 16
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto q
	}
	g = o + 12
	q = -1
r:
	r = q + 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != G {
		g = g + 16
		q = r
		goto r
	}
	s = r
s:
	t = o + s<<4
	goto e
q:
	s = -32768
	goto s
a:
	return 0
f:
	i = -32768
	goto h
i:
	A = 8425553
	goto j
k:
	j = 8838095
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8769741
	Fn19984(m, l0, 9275860, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
c:
	d = b
	goto b
o:
	if l != 0 {
		d = e
		goto b
	}
	goto c
n:
	C = 23
	D = 8894810
	goto p
}
func Fn20855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, G, H, c, s, I, J, h, K, L, N, O, l, t, P, u int64
	var Q, b, R, d, n, S, T, v, g, U, V, W, X, i, f, w int32
	var o, j, x, y, p, e, z, A, B, C, D, E, F, Y, Z, k int32
	var aa, ab, ac int32
	var q float64
	_ = X
	r = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = Fn20050(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if n&36 != 0 {
		goto e
	}
	if n&8 != 0 {
		goto f
	}
	if n&18 == 0 {
		c = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		c = r
		goto a
	}
	T = m.G0
	v = 16
	g = T - v
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	X = Fn20109(m, U, g+8, V, W)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + v
	c = H
a:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = base.I32_wrap_i64(c)
	if i <= f {
		l = s
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = (i - f) & 3
	if o != 0 {
		goto h
	}
	p = f
i:
	if uint32(f-i) <= 4294967292 {
		goto j
	}
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = O
c:
	t = l + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if uint64(t) <= uint64(base.I64_extend_i32_s(E)*(base.I64_extend_i32_u(F)&255+1)) {
		goto d
	}
	Y = F + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int64)(unsafe.Add(a, uint32(Z)))
	u = base.I64_extend_i32_u(base.B2i32(P != 0))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if aa&144 != 0 {
		goto l
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(k))) = u
d:
	return
b:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	c = G
	goto a
f:
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(q, float64(-9.223372036854775e+18)) != 0 {
		goto m
	}
	if base.F64_gt(q, float64(9.223372036854775e+18)) != 0 {
		goto n
	}
	c = base.I64_trunc_sat_f64_s(q)
	goto a
m:
	c = int64(-9223372036854775807 - 1)
	goto a
n:
	c = 9223372036854775807
	goto a
g:
	l = 0
	goto c
h:
	j = w + f<<3
	x = o
o:
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = I + 1
	y = x - 1
	if y != 0 {
		j = j + 8
		x = y
		goto o
	}
	p = f + o
	goto i
j:
	e = w + p<<3
	z = i - p
p:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	h = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = J + h
	A = e + 8
	K = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = K + h
	B = e + 16
	L = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = L + h
	C = e + 24
	N = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = N + h
	D = z - 4
	if D != 0 {
		e = e + 32
		z = D
		goto p
	}
	goto k
l:
	Fn19987(m, k, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return
}
func Fn20924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, G, H, r, b, I, J, K, s, L, N, i, t, d, j, u int32
	var O, P, c, k, v, e, l, w, Q, R, n, x, f, o, y, S int32
	var T, z, U, V, A, W, X, g, B, h, C, D, Y, Z, aa, ab int32
	var ac, ad, p, E, F int32
	_, _, _, _, _, _ = G, J, L, U, W, ab
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if r != 0 {
		goto i
	}
j:
	return
g:
	G = Fn20528(m, l0, q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto h
	}
a:
	return
i:
	b = r
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn20571(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t <= 0 {
		goto b
	}
	d = t
	j = i + 8
n:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		goto o
	}
	if d < 2 {
		goto b
	}
p:
	d = d - 1
	j = j + 16
	goto n
l:
	L = Fn20528(m, l0, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v <= 0 {
		goto c
	}
	e = v
	l = k + 8
q:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w != 0 {
		goto r
	}
	if e < 2 {
		goto c
	}
s:
	e = e - 1
	l = l + 16
	goto q
o:
	O = Fn20528(m, l0, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	if 1 < d {
		goto p
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B <= 0 {
		goto f
	}
	h = g + 52
	C = 0
	D = B
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h-31))))
	if Y&4 != 0 {
		goto u
	}
	p = D
v:
	E = C + 1
	if E < p {
		h = h + 48
		C = E
		D = p
		goto t
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != 0 {
		b = F
		goto k
	}
	goto j
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= 0 {
		goto d
	}
	f = x
	o = n + 8
w:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != 0 {
		goto x
	}
	if f < 2 {
		goto d
	}
y:
	f = f - 1
	o = o + 16
	goto w
r:
	Q = Fn20528(m, l0, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	if 1 < e {
		goto s
	}
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto z
	}
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		goto e
	}
	W = Fn20528(m, l0, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
x:
	S = Fn20528(m, l0, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	if 1 < f {
		goto y
	}
	goto d
z:
	U = Fn20528(m, l0, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto A
u:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = Fn20571(m, l0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ad
	goto v
}
func Fn20998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, n, v, w, p, g, x, y, z, A, q, B, C, D int32
	var r, E, F, G, h, s, H, I, J, K, t, L, N, O, f, P int32
	var Q, R, S, T, U, V, W, j, X, Y, Z int32
	var aa, ab, k, e, i, o, c int64
	var u float64
	_, _, _ = A, C, F
	l = m.G0
	b = l + -64
	m.G0 = b
	if l1 == 2 {
		goto g
	}
	h = 1
h:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H&63)+uint32(_consts[134]))))
	switch I - 4 {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
j:
	i = 0
	if h&3 == 0 {
		c = i
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn20981(m, l0, O, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn20064(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if X&144 != 0 {
		goto l
	}
	Z = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(j))) = c
c:
	m.G0 = b - -64
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if n&36 != 0 {
		goto m
	}
	if n&8 != 0 {
		goto n
	}
	if n&18 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto d
	}
	w = m.G0
	p = 16
	g = w - p
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	A = Fn20109(m, x, g+8, y, z)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	k = ab
e:
	if uint64(k-1) < 15 {
		goto o
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19988(m, B, 9177844, -1, q, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
o:
	h = base.I32_wrap_i64(k)
	goto h
d:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19988(m, E, 9177844, -1, r, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
m:
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	k = aa
	goto e
n:
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(base.F64_abs(u), float64(9.223372036854775e+18)) != 0 {
		goto d
	}
	k = base.I64_trunc_sat_f64_s(u)
	goto e
a:
	return
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	J = Fn20439(m, s, l+-56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto j
	}
	if h&4 != 0 {
		goto p
	}
	if h&8 == 0 {
		goto q
	}
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn20452(m, l+-56, t, L, 1)
	a = m.M
	c = base.I64_extend_i32_u(base.B2i32(N == t))
	goto b
p:
	c = 1
	goto b
q:
	c = 0
	goto b
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if Q != 0 {
		goto r
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if T != 0 {
		o = i
		goto f
	}
	if h&2 == 0 {
		goto s
	}
t:
	o = 1
f:
	Fn20477(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = o
	goto b
r:
	Fn20064(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn20477(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = i
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	if U != 0 {
		o = i
		goto f
	}
	goto t
l:
	Fn19987(m, j, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, k, l, f, A, n, B, C, o, D, p, E, q, r, F int32
	var g, G, s, H, I, c, J, K, L, N, d, O, P, t, Q, R int32
	var S, T, U, V, u, W, X, Y, Z, aa, v, ab, ac, ad, ae, af int32
	var ag, w, ah, b int32
	var ai, h, aj, i, x, y, j int64
	z = m.G0
	e = z - 16
	m.G0 = e
	if 1 < uint32(l1) {
		b = 43
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<2)+192))
	if l != 0 {
		goto g
	}
h:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(B)
i:
	b = 0
a:
	m.G0 = e + 16
	return b
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	o = k + l1<<4 + 224
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	if ai <= 0 {
		goto k
	}
	p = 1
l:
	if p == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	r = q + l1<<4 + 224
	aj = *(*int64)(unsafe.Add(a, uint32(r)))
	if aj == h {
		j = h
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(q)+256))
	if i <= 0 {
		j = h
		goto d
	}
	F = Fn21760(m, l0)
	a = m.M
	x = Fn22201(m, F, r)
	a = m.M
	if x == i {
		goto n
	}
	y = i - x
o:
	j = y
d:
	if 0 <= j {
		goto e
	}
	g = 28
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if G&8 == 0 {
		b = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if s != 0 {
		goto p
	}
q:
	Fn21517(m, l0, 8437604, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = g
	goto a
g:
	f = l
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if A&3 == 1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n != 0 {
		f = n
		goto r
	}
	goto h
e:
	c = f
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		c = w
		goto s
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	goto i
k:
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < D)
	goto l
m:
	Fn21449(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto e
	}
b:
	return 0
n:
	y = -1
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if H <= 0 {
		b = g
		goto a
	}
	goto q
t:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	d = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, e+15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if d != 0 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if U == 0 {
		goto w
	}
	if l0 == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aa&8 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto x
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad <= 0 {
		goto c
	}
	Fn21519(m, l0, c, 8402966, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ag = af | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ag)
	goto u
v:
	if l0 == 0 {
		b = d
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto y
	}
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S <= 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn21519(m, l0, c, 8958089, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = d
	goto a
y:
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q <= 0 {
		b = d
		goto a
	}
	goto z
w:
	if l0 == 0 {
		b = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if V&8 == 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y <= 0 {
		b = d
		goto a
	}
	Fn21519(m, l0, c, 8479436, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = d
	goto a
A:
	W = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if W <= 0 {
		b = d
		goto a
	}
	goto B
x:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, O, b, P, w, Q, R, S, T, x, U, V, y, W, X, Y int32
	var Z, z, aa, ab, g, ac, ad, ae, af, A, B, C, e, ag, ah, d int32
	var ai, aj, ak, D, al, am, an, ao, ap, aq, h, E, F, i, ar, j int32
	var as, at, au, av, aw, ax, k, l, G, H, ay, az, p, I, q, aA int32
	var J, K, r, c int32
	var aB, aC, aD, s, n, L, aE, aF, aG, t, o, N, aH, aI, u, v int64
	var aJ, aK, aL, aM, aN, aO, aP int64
	f = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if P != 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	if aB == 0 {
		goto h
	}
	w = l0 + 120
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(w)))
	s = aC - aD
	if 9223372036854774 < s {
		goto q
	}
	if s < -9223372036854774 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = base.I32_div_s(Q-R, int32(1000))
	n = base.I64_extend_i32_s(S) + s*1000
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	if n <= L {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if T&8 == 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if x != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn21517(m, l1, 8478121, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 48
	return c
c:
	g = l0 + 136
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(g)))
	u = aH - aI
	if 9223372036854774 < u {
		goto u
	}
	if u < -9223372036854774 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = base.I32_div_s(ac-ad, int32(1000))
	v = base.I64_extend_i32_s(ae) + u*1000
j:
	if v < 1000 {
		c = 1
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A != 0 {
		C = A
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B != 0 {
		C = B
		goto k
	}
	d = l1
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if ak != 0 {
		goto x
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(i)
	Fn21711(m, d, l0, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if j == 0 {
		k = f
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+440)))
	if at&4 != 0 {
		k = f
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, j, d, b+47)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	k = aw
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if G == 0 {
		goto d
	}
	H = G - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = H
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if k == 0 {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if ay&1 == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if az != 0 {
		goto e
	}
	p = 0
	if l0 == p {
		r = p
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if I == 0 {
		r = p
		goto n
	}
	q = I
y:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if J&7 == 0 {
		goto z
	}
o:
	r = int32(uint32(J&4) >> 2)
n:
	if r != 0 {
		goto f
	}
	c = i
	goto a
h:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	if aE == 0 {
		goto c
	}
	y = l0 + 104
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(y)))
	t = aF - aG
	if 9223372036854774 < t {
		goto A
	}
	if t < -9223372036854774 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Y = base.I32_div_s(W-X, int32(1000))
	o = base.I64_extend_i32_s(Y) + t*1000
p:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	if o <= N {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Z&8 == 0 {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if z != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn21517(m, l1, 8478040, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = f
	goto a
q:
	n = 9223372036854775807
	goto i
r:
	n = int64(-9223372036854775807 - 1)
	goto i
s:
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U <= 0 {
		c = f
		goto a
	}
	goto t
b:
	return 0
A:
	o = 9223372036854775807
	goto p
B:
	o = int64(-9223372036854775807 - 1)
	goto p
C:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aa <= 0 {
		c = f
		goto a
	}
	goto D
u:
	v = 9223372036854775807
	goto j
v:
	v = int64(-9223372036854775807 - 1)
	goto j
w:
	d = l1
	goto l
k:
	e = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if l1 != e {
		goto E
	}
F:
	d = e
	goto l
E:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(e)+968)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(e)+920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(e)+944)) = aN
	ag = *(*int32)(unsafe.Add(a, uint32(e)+1029))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(e)+1029)) = ag&-1073741825 | ah&1073741824
	goto F
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aP
	c = 1
	goto a
x:
	D = 0
	Fn21711(m, d, l0, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+444))
	if E == 0 {
		goto g
	}
	F = E - 1
	*(*int32)(unsafe.Add(a, uint32(h)+444)) = F
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if ap == 0 {
		goto f
	}
	c = D
	goto a
e:
	if k == 0 {
		c = i
		goto a
	}
	goto f
z:
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K != 0 {
		q = K
		goto y
	}
	goto o
	goto o
}
func Fn22222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, t, aE, c, e, Y, H, I, Z, u, aa, v, aF, d, ab, ac int32
	var ad, J, K, ae, w, af, k, aG, f, ag, ah, L, N, ai, x, aj int32
	var o, aH, b, ak, O, p, al, y, am, z, A, an, h, aI, aJ, ao int32
	var B, P, C, Q, ap, aq, D, aK, q, l, ar, as, at, R, S, au int32
	var E, av, n, aL, g, aw, ax, T, U, ay, F, az, r, aM, V, i int32
	var aA, aB, W, X, aC, G, aD, s, aN, aO int32
	j = l2
	t = 0
	aE = m.G0
	c = aE - 240
	m.G0 = c
	e = c + 32
	if e == t {
		d = t
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if Y == 0 {
		v = t
		goto k
	}
	H = 9272961
	I = t
	Z = Y
s:
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(Z)
	u = I + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa == 0 {
		v = u
		goto k
	}
	if uint32(u) < 195 {
		H = H + 1
		I = u
		Z = aa
		goto s
	}
	v = u
k:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(aF)
	d = v
r:
	ab = d + 79
	if e == 0 {
		f = d
		goto l
	}
	if uint32(ab) <= uint32(d) {
		f = d
		goto l
	}
	if l1 == 0 {
		k = d
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac == 0 {
		k = d
		goto a
	}
	ad = ab - 1
	if uint32(ad) <= uint32(d) {
		k = d
		goto a
	}
	J = l1 + 1
	K = d
	ae = ac
t:
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ae)
	w = K + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == 0 {
		k = w
		goto a
	}
	if uint32(w) < uint32(ad) {
		J = J + 1
		K = w
		ae = af
		goto t
	}
	k = w
a:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(aG)
	f = k
l:
	if e == 0 {
		b = f
		goto m
	}
	if 196 <= uint32(f) {
		b = f
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if ag == 0 {
		o = f
		goto e
	}
	ah = 195
	if uint32(ah) <= uint32(f) {
		o = f
		goto e
	}
	L = 9299120
	N = f
	ai = ag
u:
	*(*uint8)(unsafe.Add(a, uint32(e+N))) = uint8(ai)
	x = N + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aj == 0 {
		o = x
		goto e
	}
	if uint32(x) < uint32(ah) {
		L = L + 1
		N = x
		ai = aj
		goto u
	}
	o = x
e:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(aH)
	b = o
m:
	ak = 32
	O = c + ak
	p = int32(uint32(j) >> 24)
	if p == ak {
		goto f
	}
	if 4294967285 < uint32(p-58) {
		goto f
	}
	if 4294967269 < uint32(p-91) {
		goto f
	}
	if uint32(p-123) < 4294967270 {
		goto b
	}
f:
	al = int32(uint32(j) >> 16)
	y = al & 255
	if y == 32 {
		goto g
	}
	if 4294967285 < uint32(y-58) {
		goto g
	}
	if 4294967269 < uint32(y-91) {
		goto g
	}
	if uint32(y-123) < 4294967270 {
		goto b
	}
g:
	am = int32(uint32(j) >> 8)
	z = am & 255
	if z == 32 {
		goto h
	}
	if 4294967285 < uint32(z-58) {
		goto h
	}
	if 4294967269 < uint32(z-91) {
		goto h
	}
	if uint32(z-123) < 4294967270 {
		goto b
	}
h:
	A = j & 255
	if A == 32 {
		goto i
	}
	if 4294967285 < uint32(A-58) {
		goto i
	}
	if 4294967269 < uint32(A-91) {
		goto i
	}
	if uint32(A-123) < 4294967270 {
		goto b
	}
i:
	an = 32
	h = c + an + b
	aI = 14887
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(aI)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(p)
	aJ = 39
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(an)
	i = b + 8
v:
	if O == 0 {
		goto n
	}
	if 196 <= uint32(i) {
		goto n
	}
	if l3 == 0 {
		s = i
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aA == 0 {
		s = i
		goto c
	}
	aB = 195
	if uint32(aB) <= uint32(i) {
		s = i
		goto c
	}
	W = l3 + 1
	X = i
	aC = aA
w:
	*(*uint8)(unsafe.Add(a, uint32(O+X))) = uint8(aC)
	G = X + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aD == 0 {
		s = G
		goto c
	}
	if uint32(G) < uint32(aB) {
		W = W + 1
		X = G
		aC = aD
		goto w
	}
	s = G
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(O+s))) = uint8(aN)
n:
	Fn22242(m, l0, c+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto x
	}
	m.G0 = c + 240
	return
b:
	ao = 0
	B = c + 23
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ao)
	if uint32(B) <= uint32(c) {
		q = B
		goto o
	}
	P = B
	C = j
	Q = ao
y:
	ap = 0
	if base.B2i32(C == ap)&base.B2i32(ap < Q) != 0 {
		q = P
		goto o
	}
	aq = 1
	D = P - aq
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aK)
	if uint32(c) < uint32(D) {
		P = D
		C = int32(uint32(C) >> 4)
		Q = Q + aq
		goto y
	}
	q = D
o:
	l = c + 32
	ar = 196
	if l == 0 {
		g = b
		goto p
	}
	if uint32(ar) <= uint32(b) {
		g = b
		goto p
	}
	if q == 0 {
		n = b
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 0 {
		n = b
		goto d
	}
	at = 195
	if uint32(at) <= uint32(b) {
		n = b
		goto d
	}
	R = q + 1
	S = b
	au = as
z:
	*(*uint8)(unsafe.Add(a, uint32(l+S))) = uint8(au)
	E = S + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if av == 0 {
		n = E
		goto d
	}
	if uint32(E) < uint32(at) {
		R = R + 1
		S = E
		au = av
		goto z
	}
	n = E
d:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l+n))) = uint8(aL)
	g = n
p:
	if l == 0 {
		V = g
		goto q
	}
	if uint32(ar) <= uint32(g) {
		V = g
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aw == 0 {
		r = g
		goto j
	}
	ax = 195
	if uint32(ax) <= uint32(g) {
		r = g
		goto j
	}
	T = 9298156
	U = g
	ay = aw
A:
	*(*uint8)(unsafe.Add(a, uint32(l+U))) = uint8(ay)
	F = U + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if az == 0 {
		r = F
		goto j
	}
	if uint32(F) < uint32(ax) {
		T = T + 1
		U = F
		ay = az
		goto A
	}
	r = F
j:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l+r))) = uint8(aM)
	V = r
q:
	i = V
	goto v
x:
	return
}
func Fn22629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, E, F, G, H, i, j, I, J, K, L, N, O, P, Q, b int32
	var e, k, R, l, S, T, U, n, V, W, X, Y, o, p, q, c int32
	var f, r, d, s, t, u, Z, v, aa, ab, w, ac, ad, ae, g, x int32
	var y, z, af, ag, ah, A, ai, aj, B, ak, C, D, al int32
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
	al = m.G0
	m.G0 = al + 32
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
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	B = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(B) < uint32(ak) {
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto a
	}
	z = x << 2
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+af)))
	ah = *(*int32)(unsafe.Add(a, uint32(z+n)))
	base.MemoryCopy(m, ag, ah, y)
a:
	A = e + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A < ai {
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z+d-v)))
	ab = *(*int32)(unsafe.Add(a, uint32(t-v)))
	base.MemoryCopy(m, aa, ab, u)
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+d)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, ad, ae, w)
	goto x
k:
	C = 3
	goto l
}
func Fn22782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, g, z, b, A, B, C, h, D, E, i, F, G, j int32
	var H, I, J, K, L, N, k, l, n, o, O, d, p, P, Q, R int32
	var S, q, T, U, r, V, c, e, W, s, t, f, u, X, Y, v int32
	var Z, aa, ab int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto i
	}
	g = 56
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	b = l2 + l3
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(A) < uint32(b) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B) < uint32(l3) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 0 {
		goto k
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 22
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(i) <= uint32(l2) {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if G == 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if J != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(l2) <= uint32(L) {
		goto r
	}
	o = l2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	Fn22790(m, l0, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(b) <= uint32(d) {
		goto b
	}
	if uint32(d) < uint32(l2) {
		goto u
	}
	if l4 != 0 {
		r = d
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R != 0 {
		c = d
		goto c
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 22
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = m.G0
	m.G0 = ab + 32
	return Z + (l2-aa)<<2
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = 212
	goto j
a:
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) <= uint32(F+i) {
		goto t
	}
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 69
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto o
p:
	Fn22790(m, l0, l1, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = b - N
	l = 0
	if l < k {
		goto w
	}
	n = l
x:
	o = n
	goto s
w:
	n = k
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	goto f
b:
	if l4 == 0 {
		goto f
	}
	goto g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(b-e) <= uint32(c-e) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = W << (uint(base.B2i32(8 < z)) % 32)
	t = 2
	f = c<<(uint(t)%32) - e<<(uint(t)%32)
	u = b - c
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+f)))
	if s != 0 {
		goto z
	}
A:
	v = u - 1
	if v != 0 {
		f = f + 4
		u = v
		goto y
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if V == 0 {
		goto g
	}
	c = r
	goto c
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S != 0 {
		c = l2
		goto c
	}
	goto v
u:
	if l4 == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 22
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = l2
	goto e
z:
	base.MemoryFill(m, Y, int32(0), s)
	goto A
}
func Fn22836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, y, d, z, e, k, l, A, B, n, C, D, E, o, F int32
	var G, f, p, q, H, I, r, J, K, L, s, N, O, P, h, g int32
	var t, u, Q, R, S, T, b, i, U, V, W, X, v, w, Y, Z int32
	var c int64
	j = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < j {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	Fn22829(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k + l
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = B - l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 24
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p + q
	H = l1 - 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = I - q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	if r != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 24
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < P {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = -4294967285
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 281474976710656
	Z = m.G0
	m.G0 = Z + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	h = l0 + 248
	g = d + 44
	t = j
i:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if Q != 0 {
		goto j
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b = *(*int32)(unsafe.Add(a, uint32(d+84+T<<2)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if U == i {
		goto k
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if V == 0 {
		goto l
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(u)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d+148+W<<2)))
	base.MemoryFill(m, X, int32(0), int32(256))
l:
	v = 4
	w = t + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if w < Y {
		h = h + v
		g = g + v
		t = w
		goto i
	}
	goto h
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if S != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn22980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, G, d, H, e, I, s, J, K, t, L, N, k, O, u, P int32
	var Q, R, v, l, n, S, b, T, U, V, W, X, Y, w, Z, h int32
	var aa, x, ab, f, ac, ad, ae, af, ag, ah, ai, o, aj, ak, y, al int32
	var z, am, A, c int32
	var p, B, C, D, an, E int64
	var q, F, i, r, g float64
	j = 0
	G = m.G0
	d = G - 80
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < H {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn22960(m, I, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		c = j
		goto a
	}
	if s != 0 {
		c = s
		goto a
	}
	p = base.I64_extend_i32_s(l1) - 1
	B = p * 365
	if 0 < l1 {
		goto e
	}
	k = 0 - l1
	O = base.I32_div_u_s(k, int32(400))
	u = -1
	P = base.I32_div_u_s(k, int32(100))
	C = base.I64_extend_i32_s(1721422-int32(uint32(k)>>2)) + base.I64_extend_i32_s(O^u) + B
	D = base.I64_extend_i32_s(P ^ u)
f:
	if l1&3 != 0 {
		l = 0
		goto d
	}
	Q = base.I32_rem_s(l1, int32(100))
	if Q != 0 {
		l = 12
		goto d
	}
	R = base.I32_rem_s(l1, int32(400))
	if R != 0 {
		goto g
	}
	v = 12
h:
	l = v
d:
	an = int64(*(*int16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[139]))))
	n = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < S {
		c = n
		goto a
	}
	q = base.F64_mul(base.F64_convert_i64_s(an+(base.I64_extend_i32_s(int32(1))+C-D)-2440586), float64(8.64e+07))
	b = d + 8
	if e != 0 {
		goto i
	}
	F = base.F64_add(q, float64(-2.88e+07))
j:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*float64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(w)
	i = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = i
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23888976
	r = Fn22957(m, b, h+12, float64(4.71238898038469), float64(365.242191), 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	x = 16
	m.G0 = h + x
	ab = m.G0
	f = ab - x
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		g = float64(0)
		goto c
	}
	if e != 0 {
		goto k
	}
	g = base.F64_floor(base.F64_div(base.F64_add(r, float64(2.88e+07)), float64(8.64e+07)))
c:
	m.G0 = f + 16
	o = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < aj {
		c = o
		goto a
	}
	if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = base.I32_trunc_sat_f64_s(g)
	Fn22961(m, ak, l1, y, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	z = 0
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am <= z {
		goto m
	}
	A = z
n:
	c = A
a:
	m.G0 = d + 80
	return c
b:
	return 0
e:
	t = base.I32_wrap_i64(p)
	L = base.I32_div_u_s(t, int32(400))
	N = base.I32_div_u_s(t, int32(100))
	C = base.I64_extend_i32_u(L) + (B + int64(uint64(p)>>2)&1073741823) + 1721423
	D = base.I64_extend_i32_u(N)
	goto f
g:
	v = 0
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.T0[U].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, q, 0, d+8, d+76, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		c = n
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = base.F64_sub(q, base.F64_convert_i32_s(X+Y))
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.T0[ae].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, r, 0, f+12, f+8, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		g = float64(0)
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.F64_floor(base.F64_div(base.F64_add(r, base.F64_convert_i32_s(ah+ai)), float64(8.64e+07)))
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = o
	goto a
m:
	A = y
	goto n
}
func Fn23202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, l, c, d, e, v, O, P, f, Q, g, w, R, x, S int32
	var T, y, z, U, V, W, A, n, X, B, h, Y, C, o, Z, D int32
	var i, p, E, aa, q, F, G, H, r, I, j, ab, J, K, k, s int32
	var t, ac, ad, u, ae, af, L int32
	_, _, _, _ = S, U, ac, ae
	N = m.G0
	b = N - 3488
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 23896072
	l = -3200
d:
	c = b + 276 + l
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c+3464))) = uint16(d)
	e = 24309316
	*(*int32)(unsafe.Add(a, uint32(c+3460))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3400))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3396))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3336))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3332))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3272))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3268))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3208))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3204))) = e
	v = l + 320
	if v != 0 {
		l = v
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23896092
	base.MemoryFill(m, b+68, int32(0), int32(65))
	Fn23200(m, b+136, l1, b+276, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	g = 0
e:
	w = int32(*(*int8)(unsafe.Add(a, uint32(g+(b+84)))))
	if 0 < w {
		goto f
	}
g:
	z = g + 1
	if z != 16 {
		g = z
		goto e
	}
	U = Fn26720(m, l0, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if W == 0 {
		goto b
	}
	A = 97
	n = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < n {
		goto h
	}
	h = B >> 5
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if C&2 != 0 {
		goto j
	}
	o = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = base.I32_extend16_s(C)
	if D < 0 {
		goto l
	}
	i = D >> 5
m:
	if n < i {
		goto n
	}
	p = i
o:
	E = 0
	aa = m.G0
	q = aa - 16
	m.G0 = q
	*(*uint16)(unsafe.Add(a, uint32(q)+14)) = uint16(A)
	F = i - p
	if h < F {
		goto p
	}
	G = F
q:
	H = 0
	if H <= h {
		goto r
	}
	r = H
s:
	if r <= 0 {
		k = E
		goto c
	}
	I = r << 1
	j = o + p<<1
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if A == ab {
		goto u
	}
	J = 2
	K = I - J
	if K != 0 {
		I = K
		j = j + J
		goto t
	}
	k = E
c:
	m.G0 = q + 16
	if k != 0 {
		goto v
	}
	s = -1
w:
	if s < 0 {
		goto b
	}
	t = 0
	ac = Fn26711(m, l0, s, 1, t, t, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 23896072
	u = 3140
x:
	ae = Fn26714(m, b+276+u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = u + -64
	if L != -60 {
		u = L
		goto x
	}
	m.G0 = b + 3488
	return
a:
	return
f:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+(b+68)))))
	x = w
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(R)
	S = Fn26695(m, l0, f+14, 0, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = x - 1
	if y != 0 {
		x = y
		goto y
	}
	goto g
h:
	h = X
	goto i
j:
	o = l0 + 6
	goto k
l:
	i = Z
	goto m
n:
	p = n
	goto o
p:
	G = h
	goto q
r:
	r = G
	goto s
u:
	k = j
	goto c
v:
	s = (k - o) >> 1
	goto w
}
func Fn23247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, J, K, r, s, L, d, e, t, N, u, v, O, w, l, P int32
	var n, x, Q, y, R, S, z, T, A, U, i, B, V, W, o, X int32
	var C, Y, f, D, g, E, Z, F, aa, ab, ac, ad, ae, G, af, ag int32
	var j, k, ah, p, H, ai, aj, ak, al, h, I, b, c, am int32
	var an, ao, ap, aq float64
	var ar, as int64
	q = 0
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < q {
		goto e
	}
	r = 1
	if l0 == l1 {
		b = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s != L {
		goto f
	}
	switch s {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 5:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 6:
		goto l
	default:
		b = r
	}
a:
	c = b & 1
b:
	am = m.G0
	m.G0 = am + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	goto b
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto m
	}
	D = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == D {
		b = D
		goto a
	}
	E = 0
	if f == g {
		I = 1
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z-F)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac-F)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ab != ae {
		h = E
		goto c
	}
	G = 8
	af = Fn23247(m, f+G, g+G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af == 0 {
		h = E
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+104))
	k = 0
	ah = base.B2i32(j == k)
	p = *(*int32)(unsafe.Add(a, uint32(g)+104))
	H = base.B2i32(ah^base.B2i32(p == k) == k)
	if j == k {
		h = H
		goto c
	}
	if p == 0 {
		h = H
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	h = ak
c:
	I = h
n:
	b = I
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != U {
		b = 0
		goto a
	}
	if A <= 0 {
		b = 1
		goto a
	}
	i = 0
	B = q
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn23247(m, V+i, W+i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if o == 0 {
		b = o
		goto a
	}
	C = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C < Y {
		i = i + 96
		B = C
		goto o
	}
	b = o
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if t&1 != 0 {
		goto p
	}
	u = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v&1 != 0 {
		b = u
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = base.I32_extend16_s(t)
	if w < 0 {
		goto q
	}
	l = w >> 5
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = base.I32_extend16_s(v)
	if n < 0 {
		goto s
	}
	x = n >> 5
t:
	if l != x {
		b = u
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto u
	}
	y = Q
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if S&2 != 0 {
		goto w
	}
	z = R
x:
	T = Fn28009(m, z, y, l<<1)
	a = m.M
	c = base.B2i32(base.B2i32(T == 0) != 0)
	goto b
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.B2i32(ar == as)
	goto b
h:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = base.F64_eq(ap, aq)
	goto b
g:
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = base.F64_eq(an, ao)
	goto b
p:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	c = N & 1
	goto b
q:
	l = O
	goto r
s:
	x = P
	goto t
u:
	y = d + 6
	goto v
w:
	z = e + 6
	goto x
d:
	return 0
m:
	c = 0
	goto b
}
func Fn23401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, E, F, c, n, o, i, G, H, p, I, j int32
	var J, K, d, L, N, O, e, q, k, g, P, Q, R, S, T, U int32
	var V, W, f, r int32
	var s, X, h, Y, Z, t, u, aa, l, v float64
	var w, ab, x, y, ac, z int64
	A = m.G0
	b = A + -64
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, _consts[140]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+236))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = l1 - E
	n = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(c), s)))
	X = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*float64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn22958(m, b)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+16))
	t = base.F64_sub(Y, Z)
	u = float64(180)
	aa = *(*float64)(unsafe.Add(a, _consts[141]))
	l = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(t, float64(6.283185307179586))), float64(-6.283185307179586)), t), u), aa)
	if base.F64_gt(l, u) != 0 {
		goto c
	}
	v = l
d:
	i = base.B2i32(24 < c-base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(s, base.F64_convert_i32_s(n)))))&base.F64_gt(v, float64(0)) + n
	G = Fn23394(m, i, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c < G {
		goto e
	}
	d = i
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	if 0 <= d {
		goto g
	}
	O = base.I32_div_u_s(d^-1, int32(12))
	e = 0 - O
h:
	q = 12
	k = base.I32_rem_s(d, q)
	if k < 0 {
		goto i
	}
	g = k
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+232))
	ab = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto a
	}
	x = base.I64_extend_i32_s(c)
	y = x - ab
	if uint64(y-2147483647) <= 18446744069414584319 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+232))
	ac = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, 0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		goto a
	}
	z = x - ac
	if uint64(z-2147483647) <= 18446744069414584319 {
		goto l
	}
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	r = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_wrap_i64(y) + f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(z) + f
a:
	m.G0 = b - -64
	return
b:
	return
c:
	v = base.F64_add(l, float64(-360))
	goto d
e:
	p = i
m:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	j = p - 1
	J = Fn23394(m, j, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c < J {
		p = j
		goto m
	}
	d = j
	goto f
g:
	N = base.I32_div_u_s(d, int32(12))
	e = N + 1
	goto h
i:
	g = k + q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn23685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, j, c, J, K, L, N, d, k, O, P, Q, R, l int32
	var S, T, n, o, p, e, q, U, V, W, X, r, Y, Z, s, t int32
	var f, u, v, aa, w, ab, ac, g, x, ad, ae, af, ag, ah, y, z int32
	var h, A, B, ai, C, aj, ak, i, D, al, am, an int32
	var E, F, G int64
	_ = Q
	H = m.G0
	b = H - 128
	m.G0 = b
	Fn23678(m, b - -64, l1, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	c = Fn23668(m, l2, b, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 2 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < N {
		goto f
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(c)+56))
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto c
	}
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	T = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(T)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < s {
		goto h
	}
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad != 0 {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn24939(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < y {
		goto l
	}
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if al != 0 {
		goto n
	}
e:
	m.G0 = b + 128
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	X = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(X)
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
	goto d
f:
	d = 0
	k = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	Q = Fn23667(m, b - -64, P, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = k + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < S {
		d = d + 4
		k = l
		goto o
	}
	goto g
c:
	o = base.I32_wrap_i64(G)
	p = base.I32_wrap_i64(F)
	if p < o {
		goto p
	}
	e = p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_s(e)
	q = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if base.B2i32(e == q)&base.B2i32(U <= 1) == q {
		goto r
	}
s:
	Fn23662(m, b - -64, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn23498(m, l0, b - -64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
p:
	e = o
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto s
h:
	t = 0
	f = t
	u = t
	v = s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aa+f)))
	if w != 0 {
		goto u
	}
	g = v
v:
	x = u + 1
	if x < g {
		f = f + 4
		u = x
		v = g
		goto t
	}
	goto i
u:
	Fn24939(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = ac
	goto v
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto k
l:
	z = 0
	h = z
	A = z
	B = y
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(ai+h)))
	if C != 0 {
		goto x
	}
	i = B
y:
	D = A + 1
	if D < i {
		h = h + 4
		A = D
		B = i
		goto w
	}
	goto m
x:
	Fn24939(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = ak
	goto y
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25474(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, y, z, A, B, l, g, e, n, o, p, b, i, c, C int32
	var D, E, F, q, G, H, I, r, J, K, f, h, s, L, N, O int32
	var P, t, d, u, v, Q, R, S, T, w, U, x int32
	_ = R
	if l3 != 192 {
		goto g
	}
	x = 1
h:
	return x
g:
	j = 192
	if l3&j == j {
		goto i
	}
	e = l3
j:
	n = e & 15
	if l1 < l2 {
		goto k
	}
	o = l1
l:
	p = 192
	b = l1
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b) <= 55295 {
		goto n
	}
	if uint32(b) <= 65535 {
		goto o
	}
	if 1114111 < uint32(b) {
		f = 128
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H <= b {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r+int32(uint32(b)>>10)&4194302)+uint32(_consts[142]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r+int32(uint32(b)>>4)&126+J<<1))))
	f = b&31 + K<<2
a:
	h = *(*int32)(unsafe.Add(a, uint32(C+f<<2)))
	s = 192
	if h&s != s {
		goto q
	}
	switch h&15 - 10 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		t = -1
		goto t
	}
q:
	t = h
t:
	d = t
c:
	if base.B2i32(e&p != p) == 0 {
		goto u
	}
v:
	u = 192
	if d&u == u {
		goto w
	}
x:
	if d == e {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn26600(m, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
d:
	w = b + 1
	if o+1 != w {
		b = w
		goto m
	}
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = base.B2i32(U <= 0)
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l3&15 - 10 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 3:
		l = -1
		goto B
	}
	l = l3
B:
	g = l
f:
	if g == 192 {
		goto y
	}
	e = g
	goto j
A:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto f
z:
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+int32(uint32(l3)>>11)&2097148)))
	g = z
	goto f
k:
	o = l2
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+int32(uint32(b)>>4)&268435454))))
	f = b&31 + E<<2
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) < 56320 {
		goto C
	}
	q = 0
D:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+q+int32(uint32(b)>>4)&268435454))))
	f = b&31 + G<<2
	goto a
C:
	q = 640
	goto D
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = I
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+int32(uint32(h)>>11)&2097148)))
	d = N
	goto c
b:
	Fn24254(m, l0, b, e, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	goto d
u:
	if 4 < uint32(n) {
		goto b
	}
	if int32(1)<<(uint(n)%32)&22 == 0 {
		goto b
	}
	goto v
w:
	v = d & 15
	if 4 < uint32(v) {
		goto b
	}
	if int32(1)<<(uint(v)%32)&22 == 0 {
		goto b
	}
	goto x
e:
	return 0
}
func Fn24320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, d, au, av, aw, ax, ay, az, aA, aB, i, aC, s, L, b, aD int32
	var e, aE, aF, aG, aH, N, aI, aJ, O, t, P, Q, R, S, u, j int32
	var T, U, V, v, k, W, X, w, Y, Z, l, x, y, aK, n, z int32
	var aL, aM, aa, ab, A, aN, o, ac, ad, ae, aO, B, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	var c, p, af, ag, g, q, ah float64
	var h, C, f, ai, aj, ak, al, D, am, an, ao, E, F, G, ap, aq int64
	var H, I, r, J, ar, K, as int64
	_ = aU
	at = m.G0
	d = at - 16
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto d
	}
	i = l1
o:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+72))
	s = aC
p:
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L == 0 {
		goto f
	}
	b = L
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch aD {
	case 0:
		o = 1
		goto g
	default:
	case 21:
		e = 0
		goto a
	case 22:
		goto r
	case 23:
		goto s
	case 24:
		goto t
	case 25:
		goto u
	case 26, 27:
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 16
	return
f:
	aU = Fn26707(m, l0, i+4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23929682
	aO = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if B == 0 {
		goto w
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(B+10))))
	if aQ != 0 {
		goto x
	}
	aS = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
i:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	goto h
b:
	return
y:
	if o != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ae != 0 {
		i = ae
		goto o
	}
	goto d
z:
	if o == 0 {
		goto A
	}
B:
	goto y
g:
	if o != 0 {
		goto C
	}
D:
	goto z
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	c = m.T0[aF].(func(*base.Module, int32, int32) float64)(m, l2, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if base.F64_ne(c, base.F64_floor(c)) != 0 {
		goto E
	}
	N = 0
F:
	if N != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aI == 1 {
		goto G
	}
	q = c
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y <= 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	n = aK
	z = 0
J:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(q, base.F64_convert_i32_s(aL)) == 0 {
		goto j
	}
	if z+1 < y {
		goto K
	}
	ah = float64(0)
L:
	if base.F64_ge(ah, q) == 0 {
		goto j
	}
	A = 1
k:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	o = A ^ base.B2i32(aN != 0)
	goto g
r:
	e = 1
	goto a
v:
	e = 6
	goto a
u:
	e = 3
	goto a
t:
	e = 4
	goto a
s:
	e = 2
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = base.B2i32(ab == -1) | base.F64_eq(q, base.F64_convert_i32_s(ab))
	goto k
e:
	A = 0
	goto k
E:
	N = aH
	goto F
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.F64_convert_i32_s(aJ)
	h = base.I64_reinterpret_f64(p)
	C = h << 1
	if C == 0 {
		goto l
	}
	if base.F64_ne(p, p) != 0 {
		goto l
	}
	f = base.I64_reinterpret_f64(c)
	O = 2047
	t = base.I32_wrap_i64(int64(uint64(f)>>52)) & O
	if t != O {
		goto M
	}
l:
	af = base.F64_mul(c, p)
	g = base.F64_div(af, af)
c:
	q = g
	goto H
M:
	ai = f << 1
	if uint64(ai) <= uint64(C) {
		goto N
	}
	P = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if t == 0 {
		goto O
	}
	j = t
	D = f&4503599627370495 | 4503599627370496
P:
	if P == 0 {
		goto Q
	}
	k = P
	E = h&4503599627370495 | 4503599627370496
R:
	if k < j {
		goto S
	}
	H = D
	w = j
T:
	I = H - E
	if I < 0 {
		r = H
		goto m
	}
	if I != 0 {
		r = I
		goto m
	}
	g = base.F64_mul(c, float64(0))
	goto c
N:
	if C == ai {
		goto U
	}
	ag = c
V:
	g = ag
	goto c
U:
	ag = base.F64_mul(c, float64(0))
	goto V
O:
	Q = 0
	aj = f << 12
	if 0 <= aj {
		goto W
	}
	u = Q
X:
	j = u
	D = f << (uint(base.I64_extend_i32_u(1-u)) % 64)
	goto P
W:
	ak = aj
	R = Q
Y:
	S = R - 1
	al = ak << 1
	if 0 <= al {
		ak = al
		R = S
		goto Y
	}
	u = S
	goto X
Q:
	T = 0
	am = h << 12
	if 0 <= am {
		goto Z
	}
	v = T
aa:
	k = v
	E = h << (uint(base.I64_extend_i32_u(1-v)) % 64)
	goto R
Z:
	an = am
	U = T
ab:
	V = U - 1
	ao = an << 1
	if 0 <= ao {
		an = ao
		U = V
		goto ab
	}
	v = V
	goto aa
S:
	F = D
	W = j
ac:
	G = F - E
	if G < 0 {
		ap = F
		goto n
	}
	if G != 0 {
		ap = G
		goto n
	}
	g = base.F64_mul(c, float64(0))
	goto c
ad:
	H = aq
	w = k
	goto T
n:
	aq = ap << 1
	X = W - 1
	if k < X {
		F = aq
		W = X
		goto ac
	}
	goto ad
m:
	if uint64(r) <= 4503599627370495 {
		goto ae
	}
	K = r
	l = w
af:
	if 0 < l {
		goto ag
	}
	as = int64(uint64(K) >> (uint(base.I64_extend_i32_u(1-l)) % 64))
ah:
	g = base.F64_reinterpret_i64(as | f&int64(-9223372036854775807-1))
	goto c
ae:
	J = r
	Y = w
ai:
	Z = Y - 1
	ar = J << 1
	if uint64(J) < 2251799813685248 {
		J = ar
		Y = Z
		goto ai
	}
	K = ar
	l = Z
	goto af
ag:
	as = K - 4503599627370496 | base.I64_extend_i32_u(l)<<52
	goto ah
j:
	aa = z + 2
	if aa < y {
		n = n + 8
		z = aa
		goto J
	}
	goto e
K:
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ah = base.F64_convert_i32_s(aM)
	goto L
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac != 0 {
		b = ac
		goto q
	}
	goto D
A:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ad != 0 {
		s = ad
		goto p
	}
	goto B
w:
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aP)
	goto i
x:
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aR)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn24468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, e, ad, b, ae, af, F, ag, r, G, ah, ai, aj, H, ak, al int32
	var I, am, an, ao, J, n, ap, K, aq, L, s, ar, as, at, au, t int32
	var u, av, aw, ax, ay, v, N, O, c, d, az, i, aA, P, aB, aC int32
	var aD, aE, aF, aG, j, aH, Q, aI, aJ, aK, R, aL, aM, aN, S, aO int32
	var aP, k, aQ, aR, g, aS, aT, aU, aV, aW, aX, T, w, aY, aZ, f int32
	var x, h, a0, a1, a2, a3, U, a4, a5, a6, V, a7, a8, l, o, W int32
	var a9, ba, bb, bc, X, p, bd, be, bf, bg, y, z, bh, bi, bj, A int32
	var bk, bl, bm, bn, q, bo, Y, bp, Z, B, bq, br, bs, bt, C, D int32
	var bu, bv, bw, bx, E, aa, by, bz, bA, bB int32
	var ab int64
	_ = bz
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ac {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af != 1 {
		r = 0
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if F == 0 {
		r = 1
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = base.B2i32(ag == 0)
i:
	if r != 0 {
		goto h
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if l1 == G {
		goto p
	}
	ah = Fn26614(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = Fn26594(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak < H {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	am = Fn26616(m, al, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = Fn26615(m, an, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
j:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n <= ap {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K < aq {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av <= u {
		N = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	ay = Fn27076(m, ax, u)
	a = m.M
	v = ay
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	N = 1
s:
	if N == 0 {
		goto l
	}
	O = e + 60
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az != 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto v
	}
	if 1114112 <= uint32(c) {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	if aS <= c {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	if c&2096128 == 55296 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>9)&8388604)))
	T = aX + int32(uint32(c)>>5)&63
z:
	w = 2
	aY = *(*int32)(unsafe.Add(a, uint32(g+T<<(uint(w)%32)+2176)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW+aY<<(uint(w)%32)+c&31<<(uint(w)%32))))
	f = aZ
b:
	if f == 192 {
		goto A
	}
	if f&207 != 199 {
		goto f
	}
	y = int32(uint32(f) >> 13)
	z = 0
	if y < z {
		A = z
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bh <= y {
		A = z
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+y<<2)))
	A = bj
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+68))
	Fn27044(m, bk, c, bl, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26640(m, e+84, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q <= bo {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Y < bp {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bu <= D {
		aa = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+44))
	bx = Fn27076(m, bw, D)
	a = m.M
	E = bx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	aa = 1
D:
	if aa != 0 {
		goto t
	}
l:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+608)) = uint8(by)
	bz = Fn26917(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8927623
g:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ab = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ab
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 1
	v = 0
	goto k
r:
	L = 1
	s = K + L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = Fn26616(m, ar, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = Fn26615(m, at, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + L
	v = 0
	goto k
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 55295 {
		goto E
	}
	if uint32(c) <= 65535 {
		goto F
	}
	if 1114112 <= uint32(c) {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aD <= c {
		goto H
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>10)&4194302)+uint32(_consts[142]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>4)&126+aF<<1))))
	j = c&31 + aG<<2
c:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	f = aH
	goto b
E:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aA<<2
	goto c
F:
	if uint32(c) < 56320 {
		goto I
	}
	P = 0
J:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i+P+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aB<<2
	goto c
I:
	P = 640
	goto J
G:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = aC + 128
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = aE
	goto c
v:
	if uint32(c) <= 55295 {
		goto K
	}
	if uint32(c) <= 65535 {
		goto L
	}
	if 1114111 < uint32(c) {
		k = 128
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aM <= c {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(c)>>10)&4194302)+uint32(_consts[142]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)&126+aO<<1))))
	k = c&31 + aP<<2
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+k<<2)))
	f = aQ
	goto b
K:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>4)&268435454))))
	k = c&31 + aJ<<2
	goto d
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) < 56320 {
		goto N
	}
	R = 0
O:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK+R+int32(uint32(c)>>4)&268435454))))
	k = c&31 + aL<<2
	goto d
N:
	R = 640
	goto O
M:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	k = aN
	goto d
w:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = aR
	goto b
x:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2-16)))
	f = aV
	goto b
y:
	T = int32(uint32(c)>>5) + 320
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(c) <= 55295 {
		goto P
	}
	if uint32(c) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(c) {
		l = 128
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if a5 <= c {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(V+int32(uint32(c)>>10)&4194302)+uint32(_consts[142]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(V+int32(uint32(c)>>4)&126+a7<<1))))
	l = c&31 + a8<<2
e:
	o = *(*int32)(unsafe.Add(a, uint32(a0+l<<2)))
	W = 192
	if o&W != W {
		goto S
	}
	switch o&15 - 10 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	case 3:
		X = -1
		goto V
	}
S:
	X = o
V:
	p = X
o:
	if p&206 != 200 {
		goto f
	}
	bd = Fn24436(m, e, c, p, 0, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn27044(m, bf, c, bd, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+int32(uint32(c)>>4)&268435454))))
	l = c&31 + a2<<2
	goto e
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(c) < 56320 {
		goto W
	}
	U = 0
X:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+U+int32(uint32(c)>>4)&268435454))))
	l = c&31 + a4<<2
	goto e
W:
	U = 640
	goto X
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	l = a6
	goto e
U:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = bc
	goto o
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+int32(uint32(o)>>11)&2097148)))
	p = ba
	goto o
a:
	return
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 1
	E = 0
	goto n
C:
	Z = 1
	B = Y + Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = Fn26616(m, bq, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = Fn26615(m, bs, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + Z
	E = 0
	goto n
}
func Fn24928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, T, d, U, y, V, z, A, B, f, e, i, p, W, q, X int32
	var Y, Z, r, b, aa, ab, ac, ad, C, D, E, s, F, ae, t, af int32
	var G, u, ag, H, v, ah, I, ai, aj, w, J, K, ak, L, g, k int32
	var N, l, n, al, am, O, P, x, Q, j, an, R, o, ao, ap, S int32
	var aq, ar, as, at, au, av, c int32
	_ = as
	h = 0
	T = m.G0
	d = T + -64
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < U {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if V != 0 {
		goto j
	}
	A = 1
k:
	B = l0 + 16
	f = h
	e = h
	i = h
l:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if W != 0 {
		goto m
	}
	b = p
n:
	if b == 0 {
		g = f
		k = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa&ab == 0 {
		g = f
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		goto o
	}
	if e != 0 {
		goto p
	}
	D = b
q:
	if e != 0 {
		goto r
	}
	E = b
s:
	g = D
	k = E
c:
	N = i + 1
	if N != A {
		f = g
		e = k
		i = N
		goto l
	}
	if g != 0 {
		l = g
		goto d
	}
	c = 1
a:
	m.G0 = d - -64
	return c
i:
	c = 1
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z <= 0 {
		c = 1
		goto a
	}
	A = z
	goto k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al == 0 {
		x = n
		goto e
	}
	switch n - 16 {
	case 0, 16:
		goto t
	default:
		x = n
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == 0 {
		goto u
	}
	R = Q
v:
	o = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		c = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	S = Fn26701(m, d, ap, -1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn24875(m, R, x, l1, S, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn26714(m, S)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		c = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= av {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	c = o
	goto a
m:
	q = 0
	if i < q {
		r = q
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X <= i {
		r = q
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	r = Z
f:
	b = r
	goto n
g:
	if f != 0 {
		goto w
	}
	L = b
x:
	g = L
	k = e
	goto c
y:
	s = C
	F = C
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ae+s)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto A
	}
	af = Fn28022(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
B:
	G = 0
	u = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != ag {
		w = G
		goto h
	}
	if u == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	v = u - 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H+v))))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I+v))))
	if ah != ai {
		w = G
		goto h
	}
	aj = Fn28009(m, H, I, v)
	a = m.M
	w = base.B2i32(aj == 0)
h:
	J = w
D:
	if J == 0 {
		goto E
	}
	l = b
	goto d
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad <= 0 {
		goto g
	}
	C = 0
	goto y
p:
	D = f
	goto q
r:
	E = e
	goto s
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto B
C:
	J = 1
	goto D
E:
	K = F + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K < ak {
		s = s + 4
		F = K
		goto z
	}
	goto g
w:
	L = f
	goto x
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = 48
	if am&O == O {
		goto F
	}
	P = n
G:
	x = P
	goto e
F:
	P = 8
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = 1
	goto a
u:
	j = Fn25472(m, 8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if j == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23941792
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	R = j
	goto v
b:
	return 0
}
func Fn24960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, ap, aq, c, h, ar, as, at, B, au, av, i, aw, C, ax, ay int32
	var az, D, j, k, aA, E, F, G, aB, aC, l, aD, H, aE, aF, aG int32
	var I, n, aH, aI, J, aJ, aK, K, o, aL, L, aM, aN, p, aO, N int32
	var aP, aQ, aR, O, q, P, aS, d, aT, aU, Q, b, R, aV, aW, r int32
	var aX, S, aY, aZ, a0, T, s, e, a1, a2, t, U, a3, a4, V, W int32
	var X, u, Y, v, Z, aa, a5, a6, a7, a8, ab, a9, ba, f int32
	var w, ac, ad, ae, bb, x, af, ag, ah, bc, y, ai, aj, ak, bd, z int64
	var al, am, an, be int64
	var g, ao, bf, bg float64
	A = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 < ap {
		f = A
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aq < l1 {
		f = A
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if h != 3 {
		b = d
		goto a
	}
	if P != 1 {
		b = d
		goto a
	}
	if d != 29 {
		b = d
		goto a
	}
	if l1&3 != 0 {
		goto k
	}
	aT = base.I32_rem_s(l1, int32(100))
	if aT != 0 {
		goto l
	}
	aU = base.I32_rem_s(l1, int32(400))
	if aU != 0 {
		goto m
	}
	Q = 29
n:
	b = Q
a:
	z = base.I64_extend_i32_s(l1) - 1
	al = z * 365
	if 0 < l1 {
		goto o
	}
	r = 0 - l1
	aX = base.I32_div_u_s(r, int32(400))
	S = -1
	aY = base.I32_div_u_s(r, int32(100))
	am = base.I64_extend_i32_s(1721422-int32(uint32(r)>>2)) + base.I64_extend_i32_s(aX^S) + al
	an = base.I64_extend_i32_s(aY ^ S)
p:
	if l1&3 != 0 {
		s = 0
		goto c
	}
	aZ = base.I32_rem_s(l1, int32(100))
	if aZ != 0 {
		s = 12
		goto c
	}
	a0 = base.I32_rem_s(l1, int32(400))
	if a0 != 0 {
		goto q
	}
	T = 12
r:
	s = T
c:
	be = int64(*(*int16)(unsafe.Add(a, uint32(P<<1+s<<1)+uint32(_consts[146]))))
	e = base.B2i32(h == 3)
	g = base.F64_convert_i64_s(be + (base.I64_extend_i32_s(b) + am - an) - 2440586)
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	t = base.I32_trunc_sat_f64_s(g)
	U = t + 5
	if -5 <= t {
		goto s
	}
	a4 = base.I32_div_u_s(-6-t, int32(7))
	V = a4 ^ -1
t:
	W = U + V*-7
	if W != 0 {
		goto u
	}
	X = 7
v:
	u = a2 - X
	if e != 0 {
		goto w
	}
	Y = 7
x:
	v = 0
	if e != 0 {
		goto y
	}
	Z = base.B2i32(u < v)
z:
	if Z != 0 {
		goto A
	}
	aa = v
B:
	ao = base.F64_add(g, base.F64_convert_i32_s(u+aa))
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(base.F64_mul(ao, float64(8.64e+07)), base.F64_convert_i32_s(a6))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	if a8 != 2 {
		goto D
	}
E:
	ab = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if ba != 0 {
		f = ab
		goto b
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_sub(bg, base.F64_convert_i32_s(l3))
	f = ab
b:
	return f
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if 0 < k {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	J = 7
	if l1&3 != 0 {
		o = 0
		goto e
	}
	aJ = base.I32_rem_s(l1, int32(100))
	if aJ != 0 {
		o = 12
		goto e
	}
	aK = base.I32_rem_s(l1, int32(400))
	if aK != 0 {
		goto G
	}
	K = 12
H:
	o = K
e:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(o+(aI+23898864)))))
	y = base.I64_extend_i32_s(l1) - 1
	ai = y * 365
	if 0 < l1 {
		goto I
	}
	p = 0 - l1
	aO = base.I32_div_u_s(p, int32(400))
	N = -1
	aP = base.I32_div_u_s(p, int32(100))
	aj = base.I64_extend_i32_s(1721422-int32(uint32(p)>>2)) + base.I64_extend_i32_s(aO^N) + ai
	ak = base.I64_extend_i32_s(aP ^ N)
J:
	if l1&3 != 0 {
		q = 0
		goto f
	}
	aQ = base.I32_rem_s(l1, int32(100))
	if aQ != 0 {
		q = 12
		goto f
	}
	aR = base.I32_rem_s(l1, int32(400))
	if aR != 0 {
		goto K
	}
	O = 12
L:
	q = O
f:
	bd = int64(*(*int16)(unsafe.Add(a, uint32(E<<1+q<<1)+uint32(_consts[146]))))
	e = 1
	g = base.F64_add(base.F64_convert_i32_s(k*J+J), base.F64_convert_i64_s(bd+(base.I64_extend_i32_s(aL)+aj-ak)-2440586))
	goto d
i:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	w = base.I64_extend_i32_s(l1) - 1
	ac = w * 365
	if 0 < l1 {
		goto M
	}
	i = 0 - l1
	aw = base.I32_div_u_s(i, int32(400))
	C = -1
	ax = base.I32_div_u_s(i, int32(100))
	ad = base.I64_extend_i32_s(1721422-int32(uint32(i)>>2)) + base.I64_extend_i32_s(aw^C) + ac
	ae = base.I64_extend_i32_s(ax ^ C)
N:
	if l1&3 != 0 {
		j = 0
		goto g
	}
	ay = base.I32_rem_s(l1, int32(100))
	if ay != 0 {
		j = 12
		goto g
	}
	az = base.I32_rem_s(l1, int32(400))
	if az != 0 {
		goto O
	}
	D = 12
P:
	j = D
g:
	bb = int64(*(*int16)(unsafe.Add(a, uint32(ar<<1+j<<1)+uint32(_consts[146]))))
	ao = base.F64_convert_i64_s(bb + (base.I64_extend_i32_s(at) + ad - ae) - 2440586)
	goto C
M:
	B = base.I32_wrap_i64(w)
	au = base.I32_div_u_s(B, int32(400))
	av = base.I32_div_u_s(B, int32(100))
	ad = base.I64_extend_i32_u(au) + (ac + int64(uint64(w)>>2)&1073741823) + 1721423
	ae = base.I64_extend_i32_u(av)
	goto N
O:
	D = 0
	goto P
F:
	F = 7
	x = base.I64_extend_i32_s(l1) - 1
	af = x * 365
	if 0 < l1 {
		goto Q
	}
	l = 0 - l1
	aD = base.I32_div_u_s(l, int32(400))
	H = -1
	aE = base.I32_div_u_s(l, int32(100))
	ag = base.I64_extend_i32_s(1721422-int32(uint32(l)>>2)) + base.I64_extend_i32_s(aD^H) + af
	ah = base.I64_extend_i32_s(aE ^ H)
R:
	if l1&3 != 0 {
		n = 0
		goto h
	}
	aF = base.I32_rem_s(l1, int32(100))
	if aF != 0 {
		n = 12
		goto h
	}
	aG = base.I32_rem_s(l1, int32(400))
	if aG != 0 {
		goto S
	}
	I = 12
T:
	n = I
h:
	bc = int64(*(*int16)(unsafe.Add(a, uint32(E<<1+n<<1)+uint32(_consts[146]))))
	e = 0
	g = base.F64_add(base.F64_convert_i32_u(k*F-F), base.F64_convert_i64_s(bc+(base.I64_extend_i32_s(int32(1))+ag-ah)-2440586))
	goto d
Q:
	G = base.I32_wrap_i64(x)
	aB = base.I32_div_u_s(G, int32(400))
	aC = base.I32_div_u_s(G, int32(100))
	ag = base.I64_extend_i32_u(aB) + (af + int64(uint64(x)>>2)&1073741823) + 1721423
	ah = base.I64_extend_i32_u(aC)
	goto R
S:
	I = 0
	goto T
G:
	K = 0
	goto H
I:
	L = base.I32_wrap_i64(y)
	aM = base.I32_div_u_s(L, int32(400))
	aN = base.I32_div_u_s(L, int32(100))
	aj = base.I64_extend_i32_u(aM) + (ai + int64(uint64(y)>>2)&1073741823) + 1721423
	ak = base.I64_extend_i32_u(aN)
	goto J
K:
	O = 0
	goto L
k:
	b = 28
	goto a
l:
	b = 29
	goto a
m:
	Q = 28
	goto n
o:
	R = base.I32_wrap_i64(z)
	aV = base.I32_div_u_s(R, int32(400))
	aW = base.I32_div_u_s(R, int32(100))
	am = base.I64_extend_i32_u(aV) + (al + int64(uint64(z)>>2)&1073741823) + 1721423
	an = base.I64_extend_i32_u(aW)
	goto p
q:
	T = 0
	goto r
s:
	a3 = base.I32_div_u_s(U, int32(7))
	V = a3
	goto t
u:
	X = W
	goto v
w:
	Y = -7
	goto x
y:
	Z = base.B2i32(v < u)
	goto z
A:
	aa = Y
	goto B
D:
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_sub(bf, base.F64_convert_i32_s(l2))
	goto E
}
func Fn26130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, A, h, bG, S, T, aD, U, b, aE, bH, B, bI, bJ, bK, V int32
	var W, X, aF, k, u, aG, aH, aI, c, bL, aJ, C, aK, bM, bN, bO int32
	var Y, Z, aL, aM, aN, aO, bP, aP, l, aQ, bQ, aR, aS, aT, D, E int32
	var n, bR, aa, ab, aU, ac, d, aV, bS, F, bT, bU, bV, ad, ae, af int32
	var aW, o, v, aX, aY, aZ, e, bW, a0, G, a1, bX, bY, bZ, ag, ah int32
	var a2, a3, a4, a5, b0, a6, p, a7, b1, a8, a9, ba, H, I, ai, bb int32
	var j, aj, J, K, ak, al, b2, am, an, bc, ao, f, bd, b3, L, b4 int32
	var b5, b6, ap, aq, ar, be, q, w, bf, bg, bh, g, b7, bi, N, bj int32
	var b8, b9, ca, as, at, bk, bl, bm, bn, cb, bo, r, bp, cc, bq, br int32
	var bs, O, au, av, cd, bt, bu, bv, bw, P, x, y, i, aw, ax, bx int32
	var ce, ay, Q, cf, az, aA, cg, by, bz, bA, bB, z, s, aB, aC, ch int32
	var bC, bD, bE, R, bF int32
	if l1 <= 65535 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = I + 2
	bb = int32(uint32(l1)>>10) + 55232
	j = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(j) < 48 {
		goto C
	}
	if uint32(j) < 64 {
		goto D
	}
	if base.I32_extend16_s(j) < 0 {
		goto c
	}
	aj = j & 63
	if uint32(j) < 16448 {
		J = ai
		goto l
	}
	if 32704 <= uint32(j) {
		goto E
	}
	J = I + 4
l:
	if 47 < uint32(aj) {
		au = J
		av = aj
		goto m
	}
	K = J
	ak = aj
F:
	al = bb & 65535
	if ak != 0 {
		goto G
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	am = b2
	an = K + 2
H:
	bc = am + 1
	if 5 <= am {
		goto I
	}
	bf = bc
	bg = an
J:
	bh = bf + 1
	g = bg
K:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b7 == al {
		goto L
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	bo = cb & 32767
	if uint32(bo) < 16384 {
		r = g + 4
		goto n
	}
	if bo != 32767 {
		r = g + 6
		goto n
	}
	r = g + 8
n:
	bp = bh - 1
	if 2 < bp {
		bh = bp
		g = r
		goto K
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if cc == al {
		goto M
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = br
N:
	O = bs
d:
	bv = O
O:
	bw = 0
	if bv&1 == bw {
		R = bw
		goto e
	}
o:
	P = l1&1023 | 56320
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto P
	}
	y = x + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aw {
		goto Q
	}
	if uint32(i) < 48 {
		goto R
	}
	if uint32(i) < 64 {
		goto S
	}
	if base.I32_extend16_s(i) < 0 {
		goto f
	}
	ay = i & 63
	if uint32(i) < 16448 {
		Q = y
		goto p
	}
	if 32704 <= uint32(i) {
		goto T
	}
	Q = x + 4
p:
	if 47 < uint32(ay) {
		az = Q
		aA = ay
		goto q
	}
	cf = Fn26131(m, l0, Q, ay, P)
	a = m.M
	s = cf
a:
	R = s
e:
	return R
c:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	return bF
r:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if l1 != ch {
		goto c
	}
	bC = aB + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC - 49
	bD = 1
	if aC != 48 {
		R = bD
		goto e
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if uint32(bE) < 64 {
		R = bD
		goto e
	}
	return int32(uint32(bE)>>15) ^ 3
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = t + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(h) < 48 {
		goto U
	}
	if uint32(h) < 64 {
		goto V
	}
	if base.I32_extend16_s(h) < 0 {
		goto c
	}
	E = h & 63
	if uint32(h) < 16448 {
		n = A
		goto s
	}
	if 32704 <= uint32(h) {
		goto W
	}
	n = t + 4
s:
	if 47 < uint32(E) {
		aB = n
		aC = E
		goto r
	}
	if E != 0 {
		goto X
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aa = bR
	ab = n + 2
Y:
	aU = aa + 1
	if 5 <= aa {
		goto Z
	}
	aX = aU
	aY = ab
aa:
	aZ = aX + 1
	e = aY
ab:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bW == l1 {
		goto ac
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	a6 = b0 & 32767
	if uint32(a6) < 16384 {
		p = e + 4
		goto t
	}
	if a6 != 32767 {
		p = e + 6
		goto t
	}
	p = e + 8
t:
	a7 = aZ - 1
	if 2 < a7 {
		aZ = a7
		e = p
		goto ab
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if b1 == l1 {
		goto ad
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = a9
ae:
	H = ba
g:
	return H
U:
	if h != 0 {
		goto af
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	S = bG
	T = t + 4
ag:
	aD = S + 1
	if 5 <= S {
		goto ah
	}
	aG = aD
	aH = T
ai:
	aI = aG + 1
	c = aH
aj:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bL == l1 {
		goto ak
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	aP = bP & 32767
	if uint32(aP) < 16384 {
		l = c + 4
		goto u
	}
	if aP != 32767 {
		l = c + 6
		goto u
	}
	l = c + 8
u:
	aQ = aI - 1
	if 2 < aQ {
		aI = aQ
		c = l
		goto aj
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bQ == l1 {
		goto al
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = aS
am:
	D = aT
h:
	return D
af:
	S = h
	T = A
	goto ag
ah:
	U = aD
	b = T
an:
	aE = int32(uint32(U) >> 1)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l1 < bH {
		goto ao
	}
	X = U - aE
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(aF) < 64512 {
		goto ap
	}
	if aF == 65535 {
		goto aq
	}
	k = X
	u = b + 6
i:
	if 5 < k {
		U = k
		b = u
		goto an
	}
	aG = k
	aH = u
	goto ai
ao:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(B) < 64512 {
		V = B
		W = b + 4
		goto v
	}
	if B == 65535 {
		goto ar
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	V = bK | B<<16 + 67108864
	W = b + 6
v:
	k = aE
	u = W + V<<1
	goto i
ar:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	V = bI | bJ<<16
	W = b + 8
	goto v
ap:
	k = X
	u = b + 4
	goto i
aq:
	k = X
	u = b + 8
	goto i
ak:
	aJ = c + 2
	C = int32(*(*int16)(unsafe.Add(a, uint32(aJ))))
	if C < 0 {
		goto as
	}
	aK = C & 65535
	if uint32(C) < 16384 {
		Y = aK
		Z = c + 4
		goto w
	}
	if C != 32767 {
		goto at
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bN | bO<<16
	Z = c + 8
w:
	aL = 1
	aM = Z + Y<<(uint(aL)%32)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if 64 <= uint32(aN) {
		goto au
	}
	aO = aL
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	D = aO
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	D = 2
	goto h
at:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bM | aK<<16 - 1073741824
	Z = c + 6
	goto w
au:
	aO = int32(uint32(aN)>>15) ^ 3
	goto av
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if uint32(aR) < 64 {
		aT = 1
		goto am
	}
	D = int32(uint32(aR)>>15) ^ 3
	goto h
V:
	aB = A
	aC = h
	goto r
W:
	n = t + 6
	goto s
X:
	aa = E
	ab = n
	goto Y
Z:
	ac = aU
	d = ab
aw:
	aV = int32(uint32(ac) >> 1)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l1 < bS {
		goto ax
	}
	af = ac - aV
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(aW) < 64512 {
		goto ay
	}
	if aW == 65535 {
		goto az
	}
	o = af
	v = d + 6
j:
	if 5 < o {
		ac = o
		d = v
		goto aw
	}
	aX = o
	aY = v
	goto aa
ax:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(F) < 64512 {
		ad = F
		ae = d + 4
		goto x
	}
	if F == 65535 {
		goto aA
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = bV | F<<16 + 67108864
	ae = d + 6
x:
	o = aV
	v = ae + ad<<1
	goto j
aA:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = bT | bU<<16
	ae = d + 8
	goto x
ay:
	o = af
	v = d + 4
	goto j
az:
	o = af
	v = d + 8
	goto j
ac:
	a0 = e + 2
	G = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if G < 0 {
		goto aB
	}
	a1 = G & 65535
	if uint32(G) < 16384 {
		ag = a1
		ah = e + 4
		goto y
	}
	if G != 32767 {
		goto aC
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bY | bZ<<16
	ah = e + 8
y:
	a2 = 1
	a3 = ah + ag<<(uint(a2)%32)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if 64 <= uint32(a4) {
		goto aD
	}
	a5 = a2
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	H = a5
	goto g
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	H = 2
	goto g
aC:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bX | a1<<16 - 1073741824
	ah = e + 6
	goto y
aD:
	a5 = int32(uint32(a4)>>15) ^ 3
	goto aE
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if uint32(a8) < 64 {
		ba = 1
		goto ae
	}
	H = int32(uint32(a8)>>15) ^ 3
	goto g
m:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cd != bb&65535 {
		goto c
	}
	bt = au + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av - 49
	if av != 48 {
		goto o
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if uint32(bu) < 64 {
		goto o
	}
	bv = int32(uint32(bu)>>15) ^ 3
	goto O
C:
	K = ai
	ak = j
	goto F
D:
	au = ai
	av = j
	goto m
E:
	J = I + 6
	goto l
G:
	am = ak
	an = K
	goto H
I:
	ao = bc
	f = an
aF:
	bd = int32(uint32(ao) >> 1)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if al < b3 {
		goto aG
	}
	ar = ao - bd
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(be) < 64512 {
		goto aH
	}
	if be == 65535 {
		goto aI
	}
	q = ar
	w = f + 6
k:
	if 5 < q {
		ao = q
		f = w
		goto aF
	}
	bf = q
	bg = w
	goto J
aG:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(L) < 64512 {
		ap = L
		aq = f + 4
		goto z
	}
	if L == 65535 {
		goto aJ
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ap = b6 | L<<16 + 67108864
	aq = f + 6
z:
	q = bd
	w = aq + ap<<1
	goto k
aJ:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ap = b4 | b5<<16
	aq = f + 8
	goto z
aH:
	q = ar
	w = f + 4
	goto k
aI:
	q = ar
	w = f + 8
	goto k
L:
	bi = g + 2
	N = int32(*(*int16)(unsafe.Add(a, uint32(bi))))
	if N < 0 {
		goto aK
	}
	bj = N & 65535
	if uint32(N) < 16384 {
		as = bj
		at = g + 4
		goto A
	}
	if N != 32767 {
		goto aL
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	as = b9 | ca<<16
	at = g + 8
A:
	bk = 1
	bl = at + as<<(uint(bk)%32)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if 64 <= uint32(bm) {
		goto aM
	}
	bn = bk
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	O = bn
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	O = 2
	goto d
aL:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	as = b8 | bj<<16 - 1073741824
	at = g + 6
	goto A
aM:
	bn = int32(uint32(bm)>>15) ^ 3
	goto aN
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + 2
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if uint32(bq) < 64 {
		bs = 1
		goto N
	}
	O = int32(uint32(bq)>>15) ^ 3
	goto d
P:
	s = 0
	goto a
b:
	s = z
	goto a
f:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	z = bB
	goto b
Q:
	if P != i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw - ax
	if aw != 0 {
		z = ax
		goto b
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(bx) < 64 {
		z = ax
		goto b
	}
	s = int32(uint32(bx)>>15) ^ 3
	goto a
R:
	ce = Fn26131(m, l0, y, i, P)
	a = m.M
	s = ce
	goto a
q:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if P != cg {
		goto f
	}
	by = az + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA - 49
	bz = 1
	if aA != 48 {
		z = bz
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if uint32(bA) < 64 {
		z = bz
		goto b
	}
	s = int32(uint32(bA)>>15) ^ 3
	goto a
S:
	az = y
	aA = i
	goto q
T:
	Q = x + 6
	goto p
}
func Fn26235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, h, q, r, s, aa, t, u, i, v, w, x, y, z, ab, A int32
	var B, C, j, D, k, l, n, o, f, g, b, H, I, E, J, F int32
	var ac, G, K, L, N, O, P, Q, c, R, d, ad, S, ae, T, af int32
	var U, ag, V, ah, W, ai, X, aj, Y, ak, p, Z int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l5 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	if uint32(e) < uint32(l4) {
		goto f
	}
	k = l1
	l = e
	n = l2
	o = h
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	f = k
	g = l
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if 0 < b {
		goto g
	}
h:
	return
f:
	w = l1
	x = l2
	y = e
	z = h
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(z))) = l6
	A = 1
	B = x - A
	C = z + 4
	j = y + A
	D = w + A
	if uint32(x) < 2 {
		k = D
		l = j
		n = B
		o = C
		goto b
	}
	if uint32(j) < uint32(l4) {
		w = D
		x = B
		y = j
		z = C
		goto i
	}
	k = D
	l = j
	n = B
	o = C
	goto b
c:
	if l2 <= 0 {
		goto j
	}
	if uint32(l4) <= uint32(e) {
		goto k
	}
	q = l1
	r = l2
	s = e
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aa)
	t = 1
	u = r - t
	i = s + t
	v = q + t
	if uint32(r) < 2 {
		f = v
		g = i
		b = u
		goto a
	}
	if uint32(i) < uint32(l4) {
		q = v
		r = u
		s = i
		goto l
	}
	f = v
	g = i
	b = u
	goto a
e:
	k = l1
	l = e
	n = l2
	o = h
	goto b
j:
	f = l1
	g = e
	b = l2
	goto a
k:
	f = l1
	g = e
	b = l2
	goto a
g:
	if l0 == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(b)
	H = l0 + 76
	I = b & 7
	if I == 0 {
		goto m
	}
	E = f
	J = I
	F = H
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ac)
	G = 1
	K = F + G
	L = E + G
	N = J - G
	if N != 0 {
		E = L
		J = N
		F = K
		goto n
	}
	O = L
	P = K
	Q = b & -8
o:
	if uint32(b) < 8 {
		goto d
	}
	c = O
	R = Q + 8
	d = P
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	S = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ae)
	T = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+T))))
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(af)
	U = 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+U))))
	*(*uint8)(unsafe.Add(a, uint32(d+U))) = uint8(ag)
	V = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	*(*uint8)(unsafe.Add(a, uint32(d+V))) = uint8(ah)
	W = 5
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+W))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(ai)
	X = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+X))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aj)
	Y = 7
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(ak)
	p = 8
	Z = R - p
	if p < Z {
		c = c + p
		R = Z
		d = d + p
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 15
	goto h
m:
	O = f
	P = H
	Q = b
	goto o
}
func Fn26236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, h, q, r, s, aa, t, u, i, v, w, x, y, z, ab, A int32
	var B, C, j, D, k, l, n, o, f, g, b, G, H, E, I, F int32
	var ac, J, K, L, N, O, P, Q, c, R, d, ad, S, ae, T, af int32
	var U, ag, p, ah, V, ai, W, aj, X, ak, Y, Z int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l5 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	if uint32(e) < uint32(l4) {
		goto f
	}
	k = l1
	l = e
	n = l2
	o = h
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	f = k
	g = l
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if 0 < b {
		goto g
	}
h:
	return
f:
	w = l1
	x = l2
	y = e
	z = h
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = l6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ab)
	A = x - 1
	B = z + 4
	C = 2
	j = y + C
	D = w + C
	if uint32(x) < uint32(C) {
		k = D
		l = j
		n = A
		o = B
		goto b
	}
	if uint32(j) < uint32(l4) {
		w = D
		x = A
		y = j
		z = B
		goto i
	}
	k = D
	l = j
	n = A
	o = B
	goto b
c:
	if l2 <= 0 {
		goto j
	}
	if uint32(l4) <= uint32(e) {
		goto k
	}
	q = l1
	r = l2
	s = e
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aa)
	t = r - 1
	u = 2
	i = s + u
	v = q + u
	if uint32(r) < uint32(u) {
		f = v
		g = i
		b = t
		goto a
	}
	if uint32(i) < uint32(l4) {
		q = v
		r = t
		s = i
		goto l
	}
	f = v
	g = i
	b = t
	goto a
e:
	k = l1
	l = e
	n = l2
	o = h
	goto b
j:
	f = l1
	g = e
	b = l2
	goto a
k:
	f = l1
	g = e
	b = l2
	goto a
g:
	if l0 == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(b)
	G = l0 + 116
	H = b & 7
	if H == 0 {
		goto m
	}
	E = f
	I = H
	F = G
n:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ac)
	J = 2
	K = F + J
	L = E + J
	N = I - 1
	if N != 0 {
		E = L
		I = N
		F = K
		goto n
	}
	O = L
	P = K
	Q = b & -8
o:
	if uint32(b) < 8 {
		goto d
	}
	c = O
	R = Q + 8
	d = P
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	S = 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+S))))
	*(*uint16)(unsafe.Add(a, uint32(d+S))) = uint16(ae)
	T = 4
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+T))))
	*(*uint16)(unsafe.Add(a, uint32(d+T))) = uint16(af)
	U = 6
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+U))))
	*(*uint16)(unsafe.Add(a, uint32(d+U))) = uint16(ag)
	p = 8
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+p))))
	*(*uint16)(unsafe.Add(a, uint32(d+p))) = uint16(ah)
	V = 10
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+V))))
	*(*uint16)(unsafe.Add(a, uint32(d+V))) = uint16(ai)
	W = 12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+W))))
	*(*uint16)(unsafe.Add(a, uint32(d+W))) = uint16(aj)
	X = 14
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+X))))
	*(*uint16)(unsafe.Add(a, uint32(d+X))) = uint16(ak)
	Y = 16
	Z = R - p
	if p < Z {
		c = c + Y
		R = Z
		d = d + Y
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 15
	goto h
m:
	O = f
	P = G
	Q = b
	goto o
}
func Fn26346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, d, i, j, e, b, O, t, y, P, z, u, c, k, f, A int32
	var Q, B, v, l, n, C, D, p, E, F, o, G, H, I, g, q int32
	var R, S, h, w, J, x, K, L, r, s int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = N - d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if O <= 0 {
		c = e
		k = i
		f = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		c = e
		k = i
		f = d
		goto a
	}
	if uint32(j) <= uint32(e) {
		c = e
		k = i
		f = d
		goto a
	}
	if i == 0 {
		goto g
	}
	if t&-2 != 194 {
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < y {
		goto c
	}
	P = y | t<<6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	u = 1
	c = e + u
	k = i - u
	f = d + u
a:
	if uint32(c) < uint32(j) {
		goto h
	}
	v = j
i:
	if uint32(c) < uint32(v) {
		goto j
	}
	g = c
	q = f
k:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		r = g
		s = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(S) <= uint32(g) {
		r = g
		s = q
		goto b
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h & 255
	if 0 <= h {
		x = w
		goto d
	}
	if 50 < uint32((h+62)&255) {
		x = 0
		goto d
	}
	if 4294967279 < uint32(h) {
		goto l
	}
	J = 2
m:
	x = base.B2i32(4294967263 < uint32(h)) + J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	r = g + w
	s = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return
h:
	A = j - 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((Q+62)&255) < 51 {
		goto n
	}
	B = j
o:
	v = B
	goto i
n:
	B = A
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	r = K
	s = L
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
j:
	if k <= 0 {
		K = c
		L = f
		goto e
	}
	l = c
	n = f
	C = k + 1
p:
	D = l + 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= p {
		goto q
	}
	if p&-2 != -62 {
		goto f
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -65 < E {
		goto f
	}
	F = E | p<<6
	o = l + 2
r:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	if uint32(o) < uint32(v) {
		goto s
	}
	g = o
	q = n + 1
	goto k
q:
	F = p
	o = D
	goto r
s:
	G = 1
	H = n + G
	I = C - G
	if I < 2 {
		K = o
		L = H
		goto e
	}
	l = o
	n = H
	C = I
	goto p
l:
	J = 3
	goto m
}
func Fn26360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, aW, b, aX, f, j, D, k, ak, aY, aZ, a0, c, a1, g, l int32
	var E, al, am, a2, a3, a4, a5, n, an, ao, F, o, G, ap, aq, a6 int32
	var a7, H, I, a8, ar, p, a9, as, J, K, at, L, ba, bb, bc, bd int32
	var be, au, bf, bg, bh, bi, q, av, aw, N, r, O, s, ax, bj, bk int32
	var bl, d, bm, h, t, P, ay, az, bn, bo, bp, bq, u, aA, aB, Q int32
	var v, R, aC, aD, br, bs, S, T, bt, aE, w, bu, aF, U, V, aG int32
	var W, bv, bw, bx, by, bz, aH, bA, bB, X, Y, bC, aI, x, bD, aJ int32
	var Z, aa, y, ab, bE, bF, bG, e, bH, i, z, ac, aK, aL, bI, bJ int32
	var bK, bL, A, aM, aN, ad, B, ae, aO, aP, bM, bN, af, ag, bO, aQ int32
	var C, bP, aR, ah, ai, aS, aj, bQ, bR, bS, bT, bU, aT, bV, bW, bX int32
	var bY, bZ, aU, b0 int32
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < 0 {
		goto q
	}
	b = l1 + l2
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	f = -1
	j = l0 + l2<<10
r:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = int32(uint32(D)>>24) & 127
	ak = l1 + k
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aY == 255 {
		goto s
	}
t:
	if 0 <= D {
		goto u
	}
	if uint32(D&14680064) < 6291456 {
		goto a
	}
v:
	if f == 254 {
		goto w
	}
	f = f + 1
	j = j + 4
	goto r
q:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G0
	m.G0 = b0 + 32
	return
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = f + 1
	av = bi | int32(uint32(q)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	aw = 255
	if uint32(q) <= 254 {
		goto y
	}
	aI = av
	x = aw
z:
	bD = aI | int32(uint32(x)>>5)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	if q <= x {
		goto A
	}
B:
	goto b
s:
	aZ = m.G0
	m.G0 = aZ - 32
	a0 = m.G0
	if a0 < 0 {
		goto C
	}
	c = l1 + k
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a1)
	g = -1
	l = l0 + k<<10
D:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(uint32(E)>>24) & 127
	am = l1 + al
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a2 == 255 {
		goto E
	}
F:
	if 0 <= E {
		goto G
	}
	if uint32(E&14680064) < 6291456 {
		goto c
	}
H:
	if g == 254 {
		goto I
	}
	g = g + 1
	l = l + 4
	goto D
C:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G0
	m.G0 = bf + 32
	goto t
J:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = g + 1
	an = a5 | int32(uint32(n)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	ao = 255
	if uint32(n) <= 254 {
		goto K
	}
	ar = an
	p = ao
L:
	a9 = ar | int32(uint32(p)>>5)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a9)
	if n <= p {
		goto M
	}
N:
	goto d
E:
	Fn26360(m, l0, l1, al)
	a = m.M
	goto F
c:
	goto J
G:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if a3 < 0 {
		goto H
	}
	goto c
I:
	a4 = 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a4)
	goto d
K:
	F = k<<10 + l0 + 1020
	o = ao
O:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = int32(uint32(G)>>24) & 127
	aq = l1 + ap
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a6 == 255 {
		goto P
	}
Q:
	if 0 <= G {
		goto R
	}
	if uint32(G&14680064) < 6291456 {
		I = o
		goto e
	}
S:
	H = o - 1
	if uint32(n) < uint32(H) {
		F = F - 4
		o = H
		goto O
	}
	I = H
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = a8
	p = I
	goto L
P:
	Fn26360(m, l0, l1, ap)
	a = m.M
	goto Q
R:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if a7 < 0 {
		goto S
	}
	I = o
	goto e
M:
	as = p - g
	J = l
T:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	at = int32(uint32(K)>>24) & 127
	L = l1 + at
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ba == 255 {
		goto U
	}
V:
	if 0 <= K {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bc = bb | 64
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bc)
	if K&12582912 != 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = bd | 64
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
f:
	au = as - 1
	if au != 0 {
		as = au
		J = J + 4
		goto T
	}
	goto N
U:
	Fn26360(m, l0, l1, at)
	a = m.M
	goto V
a:
	goto x
u:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bg < 0 {
		goto v
	}
	goto a
w:
	bh = 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bh)
	goto b
y:
	N = l2<<10 + l0 + 1020
	r = aw
W:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = int32(uint32(O)>>24) & 127
	ax = l1 + s
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bj == 255 {
		goto X
	}
Y:
	if 0 <= O {
		goto Z
	}
	if uint32(O&14680064) < 6291456 {
		Y = r
		goto g
	}
aa:
	X = r - 1
	if uint32(q) < uint32(X) {
		N = N - 4
		r = X
		goto W
	}
	Y = X
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aI = bC
	x = Y
	goto z
X:
	bk = m.G0
	m.G0 = bk - 32
	bl = m.G0
	if bl < 0 {
		goto ab
	}
	d = l1 + s
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	h = -1
	t = l0 + s<<10
ac:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = int32(uint32(P)>>24) & 127
	az = l1 + ay
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bn == 255 {
		goto ad
	}
ae:
	if 0 <= P {
		goto af
	}
	if uint32(P&14680064) < 6291456 {
		goto h
	}
ag:
	if h == 254 {
		goto ah
	}
	h = h + 1
	t = t + 4
	goto ac
ab:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G0
	m.G0 = bA + 32
	goto Y
ai:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	u = h + 1
	aA = bq | int32(uint32(u)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	aB = 255
	if uint32(u) <= 254 {
		goto aj
	}
	aE = aA
	w = aB
ak:
	bu = aE | int32(uint32(w)>>5)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	if u <= w {
		goto al
	}
am:
	goto i
ad:
	Fn26360(m, l0, l1, ay)
	a = m.M
	goto ae
h:
	goto ai
af:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if bo < 0 {
		goto ag
	}
	goto h
ah:
	bp = 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bp)
	goto i
aj:
	Q = s<<10 + l0 + 1020
	v = aB
an:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = int32(uint32(R)>>24) & 127
	aD = l1 + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if br == 255 {
		goto ao
	}
ap:
	if 0 <= R {
		goto aq
	}
	if uint32(R&14680064) < 6291456 {
		T = v
		goto j
	}
ar:
	S = v - 1
	if uint32(u) < uint32(S) {
		Q = Q - 4
		v = S
		goto an
	}
	T = S
j:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aE = bt
	w = T
	goto ak
ao:
	Fn26360(m, l0, l1, aC)
	a = m.M
	goto ap
aq:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if bs < 0 {
		goto ar
	}
	T = v
	goto j
al:
	aF = w - h
	U = t
as:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	aG = int32(uint32(V)>>24) & 127
	W = l1 + aG
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bv == 255 {
		goto at
	}
au:
	if 0 <= V {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bx = bw | 64
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bx)
	if V&12582912 != 0 {
		goto k
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bz = by | 64
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
k:
	aH = aF - 1
	if aH != 0 {
		aF = aH
		U = U + 4
		goto as
	}
	goto am
at:
	Fn26360(m, l0, l1, aG)
	a = m.M
	goto au
Z:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if bB < 0 {
		goto aa
	}
	Y = r
	goto g
A:
	aJ = x - f
	Z = j
av:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = int32(uint32(aa)>>24) & 127
	ab = l1 + y
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bE == 255 {
		goto aw
	}
ax:
	if 0 <= aa {
		goto l
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bX = bW | 64
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bX)
	if aa&12582912 != 0 {
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bZ = bY | 64
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bZ)
l:
	aU = aJ - 1
	if aU != 0 {
		aJ = aU
		Z = Z + 4
		goto av
	}
	goto B
aw:
	bF = m.G0
	m.G0 = bF - 32
	bG = m.G0
	if bG < 0 {
		goto ay
	}
	e = l1 + y
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	i = -1
	z = l0 + y<<10
az:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = int32(uint32(ac)>>24) & 127
	aL = l1 + aK
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bI == 255 {
		goto aA
	}
aB:
	if 0 <= ac {
		goto aC
	}
	if uint32(ac&14680064) < 6291456 {
		goto m
	}
aD:
	if i == 254 {
		goto aE
	}
	i = i + 1
	z = z + 4
	goto az
ay:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = m.G0
	m.G0 = bV + 32
	goto ax
aF:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = i + 1
	aM = bL | int32(uint32(A)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aM)
	aN = 255
	if uint32(A) <= 254 {
		goto aG
	}
	aQ = aM
	C = aN
aH:
	bP = aQ | int32(uint32(C)>>5)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bP)
	if A <= C {
		goto aI
	}
aJ:
	goto n
aA:
	Fn26360(m, l0, l1, aK)
	a = m.M
	goto aB
m:
	goto aF
aC:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if bJ < 0 {
		goto aD
	}
	goto m
aE:
	bK = 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bK)
	goto n
aG:
	ad = y<<10 + l0 + 1020
	B = aN
aK:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = int32(uint32(ae)>>24) & 127
	aP = l1 + aO
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bM == 255 {
		goto aL
	}
aM:
	if 0 <= ae {
		goto aN
	}
	if uint32(ae&14680064) < 6291456 {
		ag = B
		goto o
	}
aO:
	af = B - 1
	if uint32(A) < uint32(af) {
		ad = ad - 4
		B = af
		goto aK
	}
	ag = af
o:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aQ = bO
	C = ag
	goto aH
aL:
	Fn26360(m, l0, l1, aO)
	a = m.M
	goto aM
aN:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if bN < 0 {
		goto aO
	}
	ag = B
	goto o
aI:
	aR = C - i
	ah = z
aP:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aS = int32(uint32(ai)>>24) & 127
	aj = l1 + aS
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bQ == 255 {
		goto aQ
	}
aR:
	if 0 <= ai {
		goto p
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bS = bR | 64
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bS)
	if ai&12582912 != 0 {
		goto p
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bU = bT | 64
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bU)
p:
	aT = aR - 1
	if aT != 0 {
		aR = aT
		ah = ah + 4
		goto aP
	}
	goto aJ
aQ:
	Fn26360(m, l0, l1, aS)
	a = m.M
	goto aR
}
func Fn26583(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, b, x, e, f, y, d, z, g, A int32
	var h, B, C, i, D, E, F, G, j, k, H, l, I, n, J, o int32
	var c, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	if r == 2 {
		goto c
	}
	s = Fn26563(m, 25710104)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	Fn26192(m, 26, 18069)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, _consts[150])) = c
	*(*int64)(unsafe.Add(a, _consts[151])) = c
	v = 25710112
	*(*int64)(unsafe.Add(a, _consts[152])) = c
	*(*int32)(unsafe.Add(a, _consts[153])) = v
	w = 25710136
	*(*int64)(unsafe.Add(a, _consts[154])) = c
	*(*int64)(unsafe.Add(a, _consts[155])) = c
	*(*int64)(unsafe.Add(a, _consts[156])) = c
	*(*int64)(unsafe.Add(a, _consts[157])) = c
	*(*int64)(unsafe.Add(a, _consts[158])) = c
	*(*int64)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, _consts[160])) = w
	b = Fn25472(m, 48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 429496730600
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 24308748
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < y {
		goto d
	}
	d = Fn25472(m, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 24043904
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	h = Fn26433(m, 18070, 18071, g, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < C) {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 18072
	}
d:
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 0 {
		k = i
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = G
h:
	*(*int32)(unsafe.Add(a, _consts[147])) = 0
	k = j
g:
	*(*int32)(unsafe.Add(a, _consts[149])) = k
	Fn26564(m, 25710104)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	n = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= n {
		goto i
	}
	o = n
j:
	return o
c:
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	if l <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto b
a:
	return 0
e:
	e = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = e
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
i:
	o = I
	goto j
}
func Fn26612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, h, u, v, w, i, j, x, y, k, z, l, A int32
	var d, B, C, D, E, F, G, H, I, J, K, L, n, N, o, O int32
	var P, p, e, q, Q, f, R, r, S, T, U int32
	var g int64
	b = Fn25472(m, 152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	return b
a:
	return 0
g:
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = Fn26598(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = i << 2
	if j != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = Fn25472(m, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	d = Fn27064(m, l, 15819, 15836, 1, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < C {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn27069(m, d, G, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I <= 0 {
		goto c
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J|K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto e
	}
	Fn27068(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(P)
b:
	m.G0 = c + 16
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, x, y, j)
	goto j
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto o
	}
p:
	f = Fn25472(m, e<<1+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e <= 0 {
		goto f
	}
	r = e << 1
	if r == 0 {
		goto f
	}
	base.MemoryCopy(m, f, p, r)
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(S+T<<1))) = uint16(U)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto d
m:
	Fn25474(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	goto n
o:
	Fn25474(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	goto p
}
func Fn26658(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, o, b, D, e, E, F, f, g, G, c, h, H int32
	var I, J, K, p, i, q, j, r, k, s, l, t, n, u, L, v int32
	var N, O, P, Q, R, S, T, U, w, V, x, W, y int32
	var d int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 0 {
		goto g
	}
	y = 0
h:
	return y
g:
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	if A == 2 {
		goto c
	}
	B = Fn26563(m, 25710192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 0 {
		goto i
	}
	w = o
j:
	*(*int32)(unsafe.Add(a, _consts[162])) = w
	Fn26564(m, 25710192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, _consts[163]))
	y = W
	goto h
c:
	x = *(*int32)(unsafe.Add(a, _consts[162]))
	if x <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto d
a:
	return 0
i:
	b = Fn25472(m, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = Fn26417(m, 0, 8429957, 8730187, 18099, b, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F {
		goto b
	}
	f = 0
	if e == f {
		c = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		c = f
		goto e
	}
	G = Fn26403(m, g)
	a = m.M
	c = G + g
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 39 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = Fn26382(m, 0, 2, c+h, H-h, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < K {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p < i {
		goto m
	}
	q = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i < j {
		goto o
	}
	r = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j < k {
		goto q
	}
	s = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k < l {
		goto s
	}
	t = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l < n {
		goto u
	}
	u = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n < L {
		goto w
	}
	v = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
b:
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N <= 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn26423(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
f:
	Fn26192(m, 20, 18098)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = U
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
m:
	q = c + p
	goto n
o:
	r = c + i
	goto p
q:
	s = c + j
	goto r
s:
	t = c + k
	goto t
u:
	u = c + l
	goto v
w:
	v = c + n
	goto x
}
func Fn27017(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, aE, J, n, U, aF, aG, K, w, o, L, x, aH, V, aI, aJ int32
	var aK, W, y, X, aL, aM, Y, aN, aO, N, Z, h, i, aa, p, aP int32
	var q, z, O, aQ, A, aR, ab, ac, c, d, P, ad, aS, ae, af, ag int32
	var e, j, r, ah, aT, aU, Q, B, s, R, C, aV, ai, aW, aX, aY int32
	var aj, D, ak, aZ, a0, al, a1, a2, S, am, an, ao, ap, aq int32
	var ar, as, at, k, E, t, F, au, f, a3, av, aw, ax, ay, T, az int64
	var G, b, a4, aA, aB, aC, l, H, u, I, aD, g, a5 int64
	_ = aP
	v = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aE <= v {
		goto l
	}
	aq = v
m:
	return aq
l:
	if l4 < 0 {
		goto g
	}
	if l2 < l1 {
		goto g
	}
	J = 0
	if base.B2i32(l3 == J)&base.B2i32(l4 != J) == J {
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
n:
	ar = 0
	if l1 < ar {
		f = ar
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	as = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < as {
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= at {
		f = at
		goto a
	}
	K = base.I32_wrap_i64(l1)
	if 2147483615 < uint64(l1) {
		goto p
	}
	w = K + 32
q:
	o = base.I32_wrap_i64(as)
	if o < w {
		goto r
	}
	y = o
s:
	if l1 == 0 {
		t = l1
		goto h
	}
	X = n + K<<1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if aL&-1024 != 56320 {
		t = l1
		goto h
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(X-2))))
	t = l1 - base.I64_extend_i32_u(base.B2i32(aM&64512 == 55296))
h:
	if y == 2147483647 {
		goto t
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(n+y<<1-2))))
	N = y - base.B2i32(aO&64512 == 55296)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(N)
	f = t
a:
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(f)
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if !(f < a3) {
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	i = base.I32_wrap_i64(av)
	if 0 <= i {
		goto u
	}
	ay = 0
	if ay < l2 {
		goto v
	}
	T = ay
w:
	if 2147483647 <= T {
		goto x
	}
	az = T
y:
	p = base.I32_wrap_i64(az)
z:
	if p <= h {
		goto A
	}
	aP = base.B2i32(0 <= i)
	G = base.I64_extend_i32_s(h)
	q = v
	z = Z + h<<1
	O = l3
B:
	if 0 <= i {
		goto i
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aQ != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	A = q + h
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	c = q
	d = A
	P = A
j:
	if d <= 0 {
		e = c
		j = d
		goto c
	}
	if uint32(P) <= uint32(d) {
		e = c
		j = d
		goto c
	}
	ad = Z + d<<1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ad-2))))
	if aS&-1024 != 55296 {
		e = c
		j = d
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ae&64512 != 56320 {
		e = c
		j = d
		goto c
	}
	if c < l4 {
		goto C
	}
	ag = c
D:
	e = ag
	j = d + 1
c:
	b = base.I64_extend_i32_s(j)
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if b <= a4 {
		goto E
	}
	aA = 0
	if b < aA {
		g = aA
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if b < aB {
		goto F
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= aC {
		g = aC
		goto b
	}
	Q = base.I32_wrap_i64(b)
	if 2147483615 < uint64(b) {
		goto G
	}
	B = Q + 32
H:
	s = base.I32_wrap_i64(aB)
	if s < B {
		goto I
	}
	D = s
J:
	if b == 0 {
		u = b
		goto k
	}
	ak = r + Q<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if aZ&-1024 != 56320 {
		u = b
		goto k
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ak-2))))
	u = b - base.I64_extend_i32_u(base.B2i32(a0&64512 == 55296))
k:
	if D == 2147483647 {
		goto K
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(r+D<<1-2))))
	S = D - base.B2i32(a2&64512 == 55296)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(S)
	g = u
b:
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(g)
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if !(g < a5) {
	}
L:
	if l5 == 0 {
		goto d
	}
	if e < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < am {
		goto d
	}
	if e < l4 {
		goto M
	}
	if l4 == e {
		goto N
	}
	ao = 15
O:
	ap = ao
P:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap
d:
	aq = e
	goto m
o:
	if l1 == 0 {
		goto Q
	}
	U = n + base.I32_wrap_i64(l1)<<1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if aF&-1024 != 56320 {
		goto R
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(U-2))))
	f = l1 - base.I64_extend_i32_u(base.B2i32(aG&64512 == 55296))
	goto a
Q:
	f = l1
	goto a
R:
	f = l1
	goto a
p:
	w = 2147483647
	goto q
r:
	L = n + o<<1
	x = o
	k = base.I64_extend_i32_s(o)
S:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aH == 0 {
		goto T
	}
	W = x + 1
	if w != W {
		L = L + 2
		x = W
		k = k + 1
		goto S
	}
	y = w
	goto s
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if k <= l1 {
		E = k
		goto e
	}
	if l1 == 0 {
		E = l1
		goto e
	}
	V = n + K<<1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if aI&-1024 != 56320 {
		E = l1
		goto e
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	E = l1 - base.I64_extend_i32_u(base.B2i32(aJ&64512 == 55296))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK & -3
	f = E
	goto a
t:
	Y = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	F = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN & -3
	if F <= t {
		goto U
	}
	au = t
V:
	f = au
	goto a
U:
	au = F
	goto V
u:
	aw = av & 2147483647
	if uint64(l2) < uint64(aw) {
		goto W
	}
	ax = aw
X:
	if 0 <= l2 {
		goto Y
	}
	aa = 0
Z:
	p = aa
	goto z
W:
	ax = l2
	goto X
Y:
	aa = base.I32_wrap_i64(ax)
	goto Z
v:
	T = l2
	goto w
x:
	az = 2147483647
	goto y
A:
	c = v
	d = h
	P = i
	goto j
aa:
	c = p - h
	d = p
	P = i
	goto j
i:
	if q < l4 {
		goto ab
	}
	if 0 <= i {
		goto ac
	}
ad:
	ab = 2
	ac = q + 1
	if h-p+ac != 0 {
		G = G + 1
		q = ac
		z = z + ab
		O = O + ab
		goto B
	}
ac:
	goto aa
ab:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aR)
	goto ad
C:
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(l3+c<<(uint(af)%32)))) = uint16(ae)
	ag = c + af
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	goto L
F:
	if b == 0 {
		goto ae
	}
	ah = r + base.I32_wrap_i64(b)<<1
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if aT&-1024 != 56320 {
		goto af
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	g = b - base.I64_extend_i32_u(base.B2i32(aU&64512 == 55296))
	goto b
ae:
	g = b
	goto b
af:
	g = b
	goto b
G:
	B = 2147483647
	goto H
I:
	R = r + s<<1
	C = s
	l = base.I64_extend_i32_s(s)
ag:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aV == 0 {
		goto ah
	}
	aj = C + 1
	if B != aj {
		R = R + 2
		C = aj
		l = l + 1
		goto ag
	}
	D = B
	goto J
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	if l <= b {
		H = l
		goto f
	}
	if b == 0 {
		H = b
		goto f
	}
	ai = r + Q<<1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aW&-1024 != 56320 {
		H = b
		goto f
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ai-2))))
	H = b - base.I64_extend_i32_u(base.B2i32(aX&64512 == 55296))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY & -3
	g = H
	goto b
K:
	al = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = al
	I = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1 & -3
	if I <= u {
		goto ai
	}
	aD = u
aj:
	g = aD
	goto b
ai:
	aD = I
	goto aj
M:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))) = uint16(an)
	if am == -124 {
		ap = an
		goto P
	}
	goto d
N:
	ao = -124
	goto O
}
func Fn27145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, c, aL, aM, aN, V, b, e, D, f, W, X, Y, aO, Z, aa int32
	var aP, ab, n, aQ, ac, E, aR, ad, u, aS, aT, r, d, aU, v, o int32
	var aV, ae, af, F, ag, ah, G, ai, aj, H, ak, g, p, w, al, am int32
	var an, I, ao, ap, J, x, aq, K, y, z, L, ar, as, at, au, aW int32
	var N, O, av, aw, ax, aX, ay, az, aY, A, aZ, a0, P, h, a1, a2 int32
	var a3, a4, Q, R, aA, aB, aC, a5, aD, aE, a6, B, a7, a8, S, i int32
	var a9, ba, bb, bc, T, j, s, aF, aG, bd, aH, q, be, aI, U, bf int32
	var aJ, C, bg, bh, t, k, bi, bj, bk, bl, bm, bn int32
	var l, bo, bp int64
	_, _ = aM, bi
	aK = m.G0
	c = aK - 1040
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	aM = Fn27375(m, c+16, 1024, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1039)) = uint8(V)
	b = Fn28044(m, 160)
	a = m.M
	if b == V {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = l
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 687194767360
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bp
	D = Fn28022(m, c+16)
	a = m.M
	f = D + 6
	if b == e {
		r = e
		goto c
	}
	if f == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = base.I32_rem_s(W, int32(8))
	if X == 0 {
		goto n
	}
	Y = 8 - X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y + W
	aO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO - Y
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(f) <= uint32(Z) {
		goto o
	}
	if 1024 <= uint32(f) {
		goto p
	}
	u = Fn28044(m, 2048)
	a = m.M
	if u == 0 {
		r = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2040 - f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D + 14
	r = 8 + u
c:
	d = r
d:
	if d != 0 {
		goto q
	}
r:
	N = 12
	O = 0
	if b == O {
		P = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aw = base.I32_rem_s(av, int32(8))
	if aw == 0 {
		goto s
	}
	ax = 8 - aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax + av
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX - ax
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(N) <= uint32(ay) {
		goto t
	}
	A = Fn28044(m, 2048)
	a = m.M
	if A == 0 {
		P = O
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0 + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2028
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 20
	P = 8 + A
i:
	h = P
u:
	if h != 0 {
		goto v
	}
w:
	Q = 12
	R = 0
	if b == R {
		S = R
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aB = base.I32_rem_s(aA, int32(8))
	if aB == 0 {
		goto x
	}
	aC = 8 - aB
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC + aA
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5 - aC
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(Q) <= uint32(aD) {
		goto y
	}
	B = Fn28044(m, 2048)
	a = m.M
	if B == 0 {
		S = R
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2028
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 20
	S = 8 + B
j:
	i = S
z:
	if i != 0 {
		goto A
	}
B:
	T = Fn28022(m, c+16)
	a = m.M
	j = T + 2
	s = 0
	if b == s {
		t = s
		goto e
	}
	if j == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(j) <= uint32(aF) {
		goto D
	}
	if 1024 <= uint32(j) {
		goto E
	}
	C = Fn28044(m, 2048)
	a = m.M
	if C == 0 {
		t = s
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2044 - j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T + 6
	t = 4 + C
e:
	k = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	if k != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 9303208
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.T0[bl].(func(*base.Module, int32, int32))(m, bk, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	Fn27143(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
h:
	m.G0 = c + 1040
	return
b:
	return
m:
	d = b + 140
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z - f
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa + f
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d = aa + aP
	goto d
p:
	if 4294967287 < uint32(f) {
		r = e
		goto c
	}
	ab = D + 14
	n = Fn28044(m, ab)
	a = m.M
	if n == 0 {
		r = e
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ + ab
	ac = n + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
		*(*int32)(unsafe.Add(a, uint32(n))) = ad
		d = ac
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	d = ac
	goto d
q:
	aU = 77
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aU)
	v = d + 5
	o = c + 16
	if (o^v)&3 != 0 {
		goto G
	}
	if o&3 == 0 {
		g = o
		p = v
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ae)
	if ae == 0 {
		goto a
	}
	af = d + 6
	F = c + 17
	if F&3 == 0 {
		goto H
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if ag == 0 {
		goto a
	}
	ah = d + 7
	G = c + 18
	if G&3 == 0 {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto a
	}
	aj = d + 8
	H = c + 19
	if H&3 == 0 {
		goto J
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	g = c + 20
	p = d + 9
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	al = -2139062144
	if (16843008-w|w)&al != al {
		K = g
		y = w
		z = p
		goto l
	}
	am = g
	an = w
	I = p
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	ao = 4
	ap = I + ao
	J = am + ao
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = -2139062144
	if (16843008-x|x)&aq == aq {
		am = J
		an = x
		I = ap
		goto K
	}
	K = J
	y = x
	z = ap
l:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(y)
	if y&255 == 0 {
		goto a
	}
	L = K + 1
	ar = z
L:
	as = 1
	at = ar + as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(au)
	if au != 0 {
		L = L + as
		ar = at
		goto L
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	goto r
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = o
	y = aV
	z = v
	goto l
H:
	g = F
	p = af
	goto g
I:
	g = G
	p = ah
	goto g
J:
	g = H
	p = aj
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay - N
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az + N
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = az + aY
	goto u
v:
	a1 = 83
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(h)+5)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD - Q
	aE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE + Q
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = aE + a6
	goto z
A:
	a9 = 86
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(i)+5)) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	goto B
C:
	k = b + 140
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF - j
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG + j
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k = aG + bd
	goto f
E:
	if 4294967287 < uint32(j) {
		t = s
		goto e
	}
	aH = T + 10
	q = Fn28044(m, aH)
	a = m.M
	if q == 0 {
		t = s
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be + aH
	aI = q + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if U == 0 {
		aJ = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
		*(*int32)(unsafe.Add(a, uint32(q))) = aJ
		k = aI
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	k = aI
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	bi = Fn27382(m, k, 9315432, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto k
	goto k
}
func Fn27424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eo, b, bD, ep, bE, cP, cQ, F, bF, cR, a1, a2, a3, a4, a5, a6 int32
	var a7, e, c, cS, cT, cU, cV, cW, cX, cY, cZ, c0, cv, cw, cx, cy int32
	var cz, cA, cB, c1, c2, c3, c4, c5, c6, c7, c8, G, bG, c9, a8, a9 int32
	var ba, bb, bc, bd, be, f, d, da, db, dc, dd, de, df, dg, dh, di int32
	var cC, cD, cE, cF, cG, cH, cI, dj, dk, dl, dm, dn, do, dp, bH, dq int32
	var eq, bf, aX, er, bI, es, et, eu, dr, ev, bg, aY, ew, bJ, ex, ey int32
	var ez, ds int32
	var aI, dt, du, dv, dw, dx, dy, dz, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, aJ, g, h, i, bK, cJ, dA, eL, ag, ah, j, k, l int64
	var cK, bh, H, eM, eN, dB, ai, I, eO, eP, dC, aj, J, eQ, eR, dD int64
	var ak, K, eS, eT, dE, L, al, eU, eV, dF, N, am, eW, eX, dG, O int64
	var an, eY, eZ, dH, P, ao, e0, e1, dI, Q, ap, e2, e3, dJ, R, aq int64
	var e4, e5, dK, S, ar, e6, e7, dL, T, as, e8, e9, dM, at, aK, fa int64
	var fb, dN, aT, aZ, fc, fd, dO, bi, bj, fe, ff, dP, dQ, fg, dR, bL int64
	var n, o, p, bM, q, r, s, aL, bN, aU, bO, bk, bP, bQ, bl, bR int64
	var bS, bm, bT, bU, bn, bV, bW, bo, bX, bY, bp, bq, bZ, cL, br, fh int64
	var b0, fi, b1, fj, b2, fk, b3, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, aM, b4, b5, b6, b7, b8, b9, ca, aN int64
	var aO, dS, dT, dU, dV, dW, dX, dY, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, aP, t, u, v, cb, cM, dZ, fM, au, av, w, x, y int64
	var cN, bs, U, fN, fO, d0, aw, V, fP, fQ, d1, ax, W, fR, fS, d2 int64
	var ay, X, fT, fU, d3, Y, az, fV, fW, d4, Z, aA, fX, fY, d5, aa int64
	var aB, fZ, f0, d6, ab, aC, f1, f2, d7, ac, aD, f3, f4, d8, ad, aE int64
	var f5, f6, d9, ae, aF, f7, f8, ea, af, aG, f9, ga, eb, aH, aQ, gb int64
	var gc, ec, aV, a0, gd, ge, ed, bt, bu, gf, gg, ee, ef, gh, eg, cc int64
	var z, A, B, cd, C, D, E, aR, ce, aW, cf, bv, cg, ch, bw, ci int64
	var cj, bx, ck, cl, by, cm, cn, bz, co, cp, bA, bB, cq, cO, bC, gi int64
	var cr, gj, cs, gk, ct, gl, cu, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, aS, eh, ei, ej, ek, el, em, en int64
	eo = m.G0
	b = eo - 704
	m.G0 = b
	bD = l0 + 80
	ep = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bE = int32(uint32(ep)>>3) & 127
	cP = bD + bE
	if 112 <= uint32(bE) {
		cQ = 128 - bE
		if cQ != 0 {
			base.MemoryCopy(m, cP, int32(24424480), cQ)
		} else {
		}
		F = b + 640
		bF = 0
		for {
			aI = *(*int64)(unsafe.Add(a, uint32(bD+bF)))
			dt = 56
			du = 65280
			dv = 40
			dw = 16711680
			dx = 24
			dy = 4278190080
			dz = 8
			*(*int64)(unsafe.Add(a, uint32(b+bF))) = aI<<(uint(dt)%64) | aI&du<<(uint(dv)%64) | (aI&dw<<(uint(dx)%64) | aI&dy<<(uint(dz)%64)) | (int64(uint64(aI)>>(uint(dz)%64))&dy | int64(uint64(aI)>>(uint(dx)%64))&dw | (int64(uint64(aI)>>(uint(dv)%64))&du | int64(uint64(aI)>>(uint(dt)%64))))
			cR = bF + 8
			if cR != 128 {
				bF = cR
				continue
			}
			break
			break
		}
		eA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		*(*int64)(unsafe.Add(a, uint32(F)+56)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(F)+48)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = eF
		eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = eG
		eH = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(F))) = eH
		a1 = b + 680
		a2 = b + 688
		a3 = b + 672
		a4 = b + 696
		a5 = b + 664
		a6 = b + 648
		a7 = b + 656
		e = -512
		for {
			eI = *(*int64)(unsafe.Add(a, uint32(a4)))
			eJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
			c = b + e
			cS = c + 512
			eK = *(*int64)(unsafe.Add(a, uint32(cS)))
			aJ = *(*int64)(unsafe.Add(a, uint32(a3)))
			g = 50
			h = 46
			i = 23
			bK = *(*int64)(unsafe.Add(a, uint32(a1)))
			cJ = *(*int64)(unsafe.Add(a, uint32(a2)))
			dA = eI + (eJ + (eK + (base.I64_rotl(aJ, g) ^ base.I64_rotl(aJ, h) ^ base.I64_rotl(aJ, i))) + (aJ&(bK^cJ) ^ cJ))
			eL = *(*int64)(unsafe.Add(a, uint32(a5)))
			ag = dA + eL
			*(*int64)(unsafe.Add(a, uint32(a5))) = ag
			ah = *(*int64)(unsafe.Add(a, uint32(F)))
			j = 36
			k = 30
			l = 25
			cK = *(*int64)(unsafe.Add(a, uint32(a7)))
			bh = *(*int64)(unsafe.Add(a, uint32(a6)))
			H = base.I64_rotl(ah, j) ^ base.I64_rotl(ah, k) ^ base.I64_rotl(ah, l) + dA + ((cK|bh)&ah | cK&bh)
			*(*int64)(unsafe.Add(a, uint32(a4))) = H
			eM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
			cT = c + 520
			eN = *(*int64)(unsafe.Add(a, uint32(cT)))
			dB = eM + (eN + (cJ + (bK ^ ag&(bK^aJ)) + (base.I64_rotl(ag, g) ^ base.I64_rotl(ag, h) ^ base.I64_rotl(ag, i))))
			ai = cK + dB
			*(*int64)(unsafe.Add(a, uint32(a7))) = ai
			I = H&(ah|bh) | ah&bh + dB + (base.I64_rotl(H, j) ^ base.I64_rotl(H, k) ^ base.I64_rotl(H, l))
			*(*int64)(unsafe.Add(a, uint32(a2))) = I
			eO = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
			cU = c + 528
			eP = *(*int64)(unsafe.Add(a, uint32(cU)))
			dC = eO + (bK + eP) + (aJ ^ ai&(ag^aJ)) + (base.I64_rotl(ai, g) ^ base.I64_rotl(ai, h) ^ base.I64_rotl(ai, i))
			aj = bh + dC
			*(*int64)(unsafe.Add(a, uint32(a6))) = aj
			J = I&(ah|H) | ah&H + (base.I64_rotl(I, j) ^ base.I64_rotl(I, k) ^ base.I64_rotl(I, l)) + dC
			*(*int64)(unsafe.Add(a, uint32(a1))) = J
			eQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
			cV = c + 536
			eR = *(*int64)(unsafe.Add(a, uint32(cV)))
			dD = eQ + (aJ + eR) + (aj&(ag^ai) ^ ag) + (base.I64_rotl(aj, g) ^ base.I64_rotl(aj, h) ^ base.I64_rotl(aj, i))
			ak = ah + dD
			*(*int64)(unsafe.Add(a, uint32(F))) = ak
			K = J&(H|I) | H&I + (base.I64_rotl(J, j) ^ base.I64_rotl(J, k) ^ base.I64_rotl(J, l)) + dD
			*(*int64)(unsafe.Add(a, uint32(a3))) = K
			eS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
			cW = c + 544
			eT = *(*int64)(unsafe.Add(a, uint32(cW)))
			dE = eS + (eT + ag) + (ak&(ai^aj) ^ ai) + (base.I64_rotl(ak, g) ^ base.I64_rotl(ak, h) ^ base.I64_rotl(ak, i))
			L = dE + (K&(J|I) | J&I + (base.I64_rotl(K, j) ^ base.I64_rotl(K, k) ^ base.I64_rotl(K, l)))
			*(*int64)(unsafe.Add(a, uint32(a5))) = L
			al = H + dE
			*(*int64)(unsafe.Add(a, uint32(a4))) = al
			eU = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
			cX = c + 552
			eV = *(*int64)(unsafe.Add(a, uint32(cX)))
			dF = eU + (eV + ai) + (al&(aj^ak) ^ aj) + (base.I64_rotl(al, g) ^ base.I64_rotl(al, h) ^ base.I64_rotl(al, i))
			N = dF + (L&(K|J) | K&J + (base.I64_rotl(L, j) ^ base.I64_rotl(L, k) ^ base.I64_rotl(L, l)))
			*(*int64)(unsafe.Add(a, uint32(a7))) = N
			am = dF + I
			*(*int64)(unsafe.Add(a, uint32(a2))) = am
			eW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
			cY = c + 560
			eX = *(*int64)(unsafe.Add(a, uint32(cY)))
			dG = eW + (eX + aj) + (am&(ak^al) ^ ak) + (base.I64_rotl(am, g) ^ base.I64_rotl(am, h) ^ base.I64_rotl(am, i))
			O = dG + (N&(K|L) | K&L + (base.I64_rotl(N, j) ^ base.I64_rotl(N, k) ^ base.I64_rotl(N, l)))
			*(*int64)(unsafe.Add(a, uint32(a6))) = O
			an = J + dG
			*(*int64)(unsafe.Add(a, uint32(a1))) = an
			eY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
			cZ = c + 568
			eZ = *(*int64)(unsafe.Add(a, uint32(cZ)))
			dH = eY + (eZ + ak) + (an&(am^al) ^ al) + (base.I64_rotl(an, g) ^ base.I64_rotl(an, h) ^ base.I64_rotl(an, i))
			P = dH + (O&(N|L) | N&L + (base.I64_rotl(O, j) ^ base.I64_rotl(O, k) ^ base.I64_rotl(O, l)))
			*(*int64)(unsafe.Add(a, uint32(F))) = P
			ao = K + dH
			*(*int64)(unsafe.Add(a, uint32(a3))) = ao
			e0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
			c0 = c + 576
			e1 = *(*int64)(unsafe.Add(a, uint32(c0)))
			dI = e0 + (e1 + al) + (ao&(am^an) ^ am) + (base.I64_rotl(ao, g) ^ base.I64_rotl(ao, h) ^ base.I64_rotl(ao, i))
			Q = dI + (P&(N|O) | N&O + (base.I64_rotl(P, j) ^ base.I64_rotl(P, k) ^ base.I64_rotl(P, l)))
			*(*int64)(unsafe.Add(a, uint32(a4))) = Q
			ap = L + dI
			*(*int64)(unsafe.Add(a, uint32(a5))) = ap
			e2 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
			cv = c + 584
			e3 = *(*int64)(unsafe.Add(a, uint32(cv)))
			dJ = e2 + (e3 + am) + (ap&(an^ao) ^ an) + (base.I64_rotl(ap, g) ^ base.I64_rotl(ap, h) ^ base.I64_rotl(ap, i))
			R = dJ + (Q&(P|O) | P&O + (base.I64_rotl(Q, j) ^ base.I64_rotl(Q, k) ^ base.I64_rotl(Q, l)))
			*(*int64)(unsafe.Add(a, uint32(a2))) = R
			aq = N + dJ
			*(*int64)(unsafe.Add(a, uint32(a7))) = aq
			e4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
			cw = c + 592
			e5 = *(*int64)(unsafe.Add(a, uint32(cw)))
			dK = e4 + (an + e5) + (aq&(ao^ap) ^ ao) + (base.I64_rotl(aq, g) ^ base.I64_rotl(aq, h) ^ base.I64_rotl(aq, i))
			S = dK + (R&(Q|P) | Q&P + (base.I64_rotl(R, j) ^ base.I64_rotl(R, k) ^ base.I64_rotl(R, l)))
			*(*int64)(unsafe.Add(a, uint32(a1))) = S
			ar = dK + O
			*(*int64)(unsafe.Add(a, uint32(a6))) = ar
			e6 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
			cx = c + 600
			e7 = *(*int64)(unsafe.Add(a, uint32(cx)))
			dL = e6 + e7 + ao + (ar&(aq^ap) ^ ap) + (base.I64_rotl(ar, g) ^ base.I64_rotl(ar, h) ^ base.I64_rotl(ar, i))
			T = dL + (S&(Q|R) | Q&R + (base.I64_rotl(S, j) ^ base.I64_rotl(S, k) ^ base.I64_rotl(S, l)))
			*(*int64)(unsafe.Add(a, uint32(a3))) = T
			as = P + dL
			*(*int64)(unsafe.Add(a, uint32(F))) = as
			e8 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
			cy = c + 608
			e9 = *(*int64)(unsafe.Add(a, uint32(cy)))
			dM = e8 + e9 + ap + (as&(aq^ar) ^ aq) + (base.I64_rotl(as, g) ^ base.I64_rotl(as, h) ^ base.I64_rotl(as, i))
			at = dM + (T&(S|R) | S&R + (base.I64_rotl(T, j) ^ base.I64_rotl(T, k) ^ base.I64_rotl(T, l)))
			*(*int64)(unsafe.Add(a, uint32(a5))) = at
			aK = Q + dM
			*(*int64)(unsafe.Add(a, uint32(a4))) = aK
			fa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
			cz = c + 616
			fb = *(*int64)(unsafe.Add(a, uint32(cz)))
			dN = fa + fb + aq + (aK&(as^ar) ^ ar) + (base.I64_rotl(aK, g) ^ base.I64_rotl(aK, h) ^ base.I64_rotl(aK, i))
			aT = dN + (at&(S|T) | S&T + (base.I64_rotl(at, j) ^ base.I64_rotl(at, k) ^ base.I64_rotl(at, l)))
			*(*int64)(unsafe.Add(a, uint32(a7))) = aT
			aZ = R + dN
			*(*int64)(unsafe.Add(a, uint32(a2))) = aZ
			fc = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
			cA = c + 624
			fd = *(*int64)(unsafe.Add(a, uint32(cA)))
			dO = fc + fd + ar + (aZ&(aK^as) ^ as) + (base.I64_rotl(aZ, g) ^ base.I64_rotl(aZ, h) ^ base.I64_rotl(aZ, i))
			bi = dO + (aT&(T|at) | T&at + (base.I64_rotl(aT, j) ^ base.I64_rotl(aT, k) ^ base.I64_rotl(aT, l)))
			*(*int64)(unsafe.Add(a, uint32(a6))) = bi
			bj = S + dO
			*(*int64)(unsafe.Add(a, uint32(a1))) = bj
			fe = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
			cB = c + 632
			ff = *(*int64)(unsafe.Add(a, uint32(cB)))
			dP = fe + ff + as + (bj&(aK^aZ) ^ aK) + (base.I64_rotl(bj, g) ^ base.I64_rotl(bj, h) ^ base.I64_rotl(bj, i))
			dQ = dP + (bi&(aT|at) | aT&at + (base.I64_rotl(bi, j) ^ base.I64_rotl(bi, k) ^ base.I64_rotl(bi, l)))
			*(*int64)(unsafe.Add(a, uint32(F))) = dQ
			*(*int64)(unsafe.Add(a, uint32(a3))) = dP + T
			if e != 0 {
				fg = *(*int64)(unsafe.Add(a, uint32(cS)))
				dR = *(*int64)(unsafe.Add(a, uint32(cv)))
				bL = *(*int64)(unsafe.Add(a, uint32(cA)))
				n = 45
				o = 3
				p = 6
				bM = *(*int64)(unsafe.Add(a, uint32(cT)))
				q = 63
				r = 56
				s = 7
				aL = fg + (dR + (base.I64_rotl(bL, n) ^ base.I64_rotl(bL, o) ^ int64(uint64(bL)>>(uint(p)%64)))) + (base.I64_rotl(bM, q) ^ base.I64_rotl(bM, r) ^ int64(uint64(bM)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+640))) = aL
				bN = *(*int64)(unsafe.Add(a, uint32(cw)))
				aU = *(*int64)(unsafe.Add(a, uint32(cB)))
				bO = *(*int64)(unsafe.Add(a, uint32(cU)))
				bk = bM + bN + (base.I64_rotl(aU, n) ^ base.I64_rotl(aU, o) ^ int64(uint64(aU)>>(uint(p)%64))) + (base.I64_rotl(bO, q) ^ base.I64_rotl(bO, r) ^ int64(uint64(bO)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+648))) = bk
				bP = *(*int64)(unsafe.Add(a, uint32(cx)))
				bQ = *(*int64)(unsafe.Add(a, uint32(cV)))
				bl = bO + (bP + (base.I64_rotl(aL, n) ^ base.I64_rotl(aL, o) ^ int64(uint64(aL)>>(uint(p)%64)))) + (base.I64_rotl(bQ, q) ^ base.I64_rotl(bQ, r) ^ int64(uint64(bQ)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+656))) = bl
				bR = *(*int64)(unsafe.Add(a, uint32(cy)))
				bS = *(*int64)(unsafe.Add(a, uint32(cW)))
				bm = bQ + (bR + (base.I64_rotl(bk, n) ^ base.I64_rotl(bk, o) ^ int64(uint64(bk)>>(uint(p)%64)))) + (base.I64_rotl(bS, q) ^ base.I64_rotl(bS, r) ^ int64(uint64(bS)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+664))) = bm
				bT = *(*int64)(unsafe.Add(a, uint32(cz)))
				bU = *(*int64)(unsafe.Add(a, uint32(cX)))
				bn = bS + (bT + (base.I64_rotl(bl, n) ^ base.I64_rotl(bl, o) ^ int64(uint64(bl)>>(uint(p)%64)))) + (base.I64_rotl(bU, q) ^ base.I64_rotl(bU, r) ^ int64(uint64(bU)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+672))) = bn
				bV = *(*int64)(unsafe.Add(a, uint32(cA)))
				bW = *(*int64)(unsafe.Add(a, uint32(cY)))
				bo = bU + (bV + (base.I64_rotl(bm, n) ^ base.I64_rotl(bm, o) ^ int64(uint64(bm)>>(uint(p)%64)))) + (base.I64_rotl(bW, q) ^ base.I64_rotl(bW, r) ^ int64(uint64(bW)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+680))) = bo
				bX = *(*int64)(unsafe.Add(a, uint32(cZ)))
				bY = *(*int64)(unsafe.Add(a, uint32(c0)))
				bp = bX + aL + (base.I64_rotl(bo, n) ^ base.I64_rotl(bo, o) ^ int64(uint64(bo)>>(uint(p)%64))) + (base.I64_rotl(bY, q) ^ base.I64_rotl(bY, r) ^ int64(uint64(bY)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+696))) = bp
				bq = bW + (aU + (base.I64_rotl(bn, n) ^ base.I64_rotl(bn, o) ^ int64(uint64(bn)>>(uint(p)%64)))) + (base.I64_rotl(bX, q) ^ base.I64_rotl(bX, r) ^ int64(uint64(bX)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+688))) = bq
				bZ = dR + (base.I64_rotl(bN, q) ^ base.I64_rotl(bN, r) ^ int64(uint64(bN)>>(uint(s)%64))) + bl + (base.I64_rotl(bp, n) ^ base.I64_rotl(bp, o) ^ int64(uint64(bp)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+712))) = bZ
				cL = *(*int64)(unsafe.Add(a, uint32(cv)))
				br = bk + bY + (base.I64_rotl(bq, n) ^ base.I64_rotl(bq, o) ^ int64(uint64(bq)>>(uint(p)%64))) + (base.I64_rotl(cL, q) ^ base.I64_rotl(cL, r) ^ int64(uint64(cL)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+704))) = br
				fh = *(*int64)(unsafe.Add(a, uint32(cx)))
				b0 = fh + (bn + (base.I64_rotl(bR, q) ^ base.I64_rotl(bR, r) ^ int64(uint64(bR)>>(uint(s)%64)))) + (base.I64_rotl(bZ, n) ^ base.I64_rotl(bZ, o) ^ int64(uint64(bZ)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+728))) = b0
				fi = *(*int64)(unsafe.Add(a, uint32(cw)))
				b1 = fi + (bm + (base.I64_rotl(bP, q) ^ base.I64_rotl(bP, r) ^ int64(uint64(bP)>>(uint(s)%64)))) + (base.I64_rotl(br, n) ^ base.I64_rotl(br, o) ^ int64(uint64(br)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+720))) = b1
				fj = *(*int64)(unsafe.Add(a, uint32(cy)))
				b2 = fj + (bo + (base.I64_rotl(bT, q) ^ base.I64_rotl(bT, r) ^ int64(uint64(bT)>>(uint(s)%64)))) + (base.I64_rotl(b1, n) ^ base.I64_rotl(b1, o) ^ int64(uint64(b1)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+736))) = b2
				fk = *(*int64)(unsafe.Add(a, uint32(cz)))
				b3 = fk + (bq + (base.I64_rotl(bV, q) ^ base.I64_rotl(bV, r) ^ int64(uint64(bV)>>(uint(s)%64)))) + (base.I64_rotl(b0, n) ^ base.I64_rotl(b0, o) ^ int64(uint64(b0)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+744))) = b3
				*(*int64)(unsafe.Add(a, uint32(c+752))) = bL + (base.I64_rotl(aU, q) ^ base.I64_rotl(aU, r) ^ int64(uint64(aU)>>(uint(s)%64))) + bp + (base.I64_rotl(b2, n) ^ base.I64_rotl(b2, o) ^ int64(uint64(b2)>>(uint(p)%64)))
				fl = *(*int64)(unsafe.Add(a, uint32(cB)))
				*(*int64)(unsafe.Add(a, uint32(c+760))) = fl + (br + (base.I64_rotl(aL, q) ^ base.I64_rotl(aL, r) ^ int64(uint64(aL)>>(uint(s)%64)))) + (base.I64_rotl(b3, n) ^ base.I64_rotl(b3, o) ^ int64(uint64(b3)>>(uint(p)%64)))
				e = e + 128
				continue
			}
			break
			break
		}
		fm = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = fm + dQ
		c1 = l0 + 8
		fn = *(*int64)(unsafe.Add(a, uint32(c1)))
		fo = *(*int64)(unsafe.Add(a, uint32(b+648)))
		*(*int64)(unsafe.Add(a, uint32(c1))) = fn + fo
		c2 = l0 + 16
		fp = *(*int64)(unsafe.Add(a, uint32(c2)))
		fq = *(*int64)(unsafe.Add(a, uint32(b+656)))
		*(*int64)(unsafe.Add(a, uint32(c2))) = fp + fq
		c3 = l0 + 24
		fr = *(*int64)(unsafe.Add(a, uint32(c3)))
		fs = *(*int64)(unsafe.Add(a, uint32(b+664)))
		*(*int64)(unsafe.Add(a, uint32(c3))) = fr + fs
		c4 = l0 + 32
		ft = *(*int64)(unsafe.Add(a, uint32(c4)))
		fu = *(*int64)(unsafe.Add(a, uint32(b+672)))
		*(*int64)(unsafe.Add(a, uint32(c4))) = ft + fu
		c5 = l0 + 40
		fv = *(*int64)(unsafe.Add(a, uint32(c5)))
		fw = *(*int64)(unsafe.Add(a, uint32(b+680)))
		*(*int64)(unsafe.Add(a, uint32(c5))) = fv + fw
		c6 = l0 + 48
		fx = *(*int64)(unsafe.Add(a, uint32(c6)))
		fy = *(*int64)(unsafe.Add(a, uint32(b+688)))
		*(*int64)(unsafe.Add(a, uint32(c6))) = fx + fy
		c7 = l0 + 56
		fz = *(*int64)(unsafe.Add(a, uint32(c7)))
		fA = *(*int64)(unsafe.Add(a, uint32(b+696)))
		*(*int64)(unsafe.Add(a, uint32(c7))) = fz + fA
		base.MemoryFill(m, bD, int32(0), int32(112))
	} else {
		c8 = 112 - bE
		if c8 == 0 {
		} else {
			base.MemoryCopy(m, cP, int32(24424480), c8)
		}
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
	b4 = 56
	b5 = 65280
	b6 = 40
	b7 = 16711680
	b8 = 24
	b9 = 4278190080
	ca = 8
	*(*int64)(unsafe.Add(a, uint32(l0+192))) = aM<<(uint(b4)%64) | aM&b5<<(uint(b6)%64) | (aM&b7<<(uint(b8)%64) | aM&b9<<(uint(ca)%64)) | (int64(uint64(aM)>>(uint(ca)%64))&b9 | int64(uint64(aM)>>(uint(b8)%64))&b7 | (int64(uint64(aM)>>(uint(b6)%64))&b5 | int64(uint64(aM)>>(uint(b4)%64))))
	aN = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	*(*int64)(unsafe.Add(a, uint32(l0+200))) = aN<<(uint(b4)%64) | aN&b5<<(uint(b6)%64) | (aN&b7<<(uint(b8)%64) | aN&b9<<(uint(ca)%64)) | (int64(uint64(aN)>>(uint(ca)%64))&b9 | int64(uint64(aN)>>(uint(b8)%64))&b7 | (int64(uint64(aN)>>(uint(b6)%64))&b5 | int64(uint64(aN)>>(uint(b4)%64))))
	G = b + 640
	bG = 0
	for {
		aO = *(*int64)(unsafe.Add(a, uint32(bD+bG)))
		dS = 56
		dT = 65280
		dU = 40
		dV = 16711680
		dW = 24
		dX = 4278190080
		dY = 8
		*(*int64)(unsafe.Add(a, uint32(b+bG))) = aO<<(uint(dS)%64) | aO&dT<<(uint(dU)%64) | (aO&dV<<(uint(dW)%64) | aO&dX<<(uint(dY)%64)) | (int64(uint64(aO)>>(uint(dY)%64))&dX | int64(uint64(aO)>>(uint(dW)%64))&dV | (int64(uint64(aO)>>(uint(dU)%64))&dT | int64(uint64(aO)>>(uint(dS)%64))))
		c9 = bG + 8
		if c9 != 128 {
			bG = c9
			continue
		}
		break
		break
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(G))) = fI
	a8 = b + 680
	a9 = b + 688
	ba = b + 672
	bb = b + 696
	bc = b + 664
	bd = b + 648
	be = b + 656
	f = -512
	for {
		fJ = *(*int64)(unsafe.Add(a, uint32(bb)))
		fK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
		d = b + f
		da = d + 512
		fL = *(*int64)(unsafe.Add(a, uint32(da)))
		aP = *(*int64)(unsafe.Add(a, uint32(ba)))
		t = 50
		u = 46
		v = 23
		cb = *(*int64)(unsafe.Add(a, uint32(a8)))
		cM = *(*int64)(unsafe.Add(a, uint32(a9)))
		dZ = fJ + (fK + (fL + (base.I64_rotl(aP, t) ^ base.I64_rotl(aP, u) ^ base.I64_rotl(aP, v))) + (aP&(cb^cM) ^ cM))
		fM = *(*int64)(unsafe.Add(a, uint32(bc)))
		au = dZ + fM
		*(*int64)(unsafe.Add(a, uint32(bc))) = au
		av = *(*int64)(unsafe.Add(a, uint32(G)))
		w = 36
		x = 30
		y = 25
		cN = *(*int64)(unsafe.Add(a, uint32(be)))
		bs = *(*int64)(unsafe.Add(a, uint32(bd)))
		U = base.I64_rotl(av, w) ^ base.I64_rotl(av, x) ^ base.I64_rotl(av, y) + dZ + ((cN|bs)&av | cN&bs)
		*(*int64)(unsafe.Add(a, uint32(bb))) = U
		fN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
		db = d + 520
		fO = *(*int64)(unsafe.Add(a, uint32(db)))
		d0 = fN + (fO + (cM + (cb ^ au&(cb^aP)) + (base.I64_rotl(au, t) ^ base.I64_rotl(au, u) ^ base.I64_rotl(au, v))))
		aw = cN + d0
		*(*int64)(unsafe.Add(a, uint32(be))) = aw
		V = U&(av|bs) | av&bs + d0 + (base.I64_rotl(U, w) ^ base.I64_rotl(U, x) ^ base.I64_rotl(U, y))
		*(*int64)(unsafe.Add(a, uint32(a9))) = V
		fP = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
		dc = d + 528
		fQ = *(*int64)(unsafe.Add(a, uint32(dc)))
		d1 = fP + (cb + fQ) + (aP ^ aw&(au^aP)) + (base.I64_rotl(aw, t) ^ base.I64_rotl(aw, u) ^ base.I64_rotl(aw, v))
		ax = bs + d1
		*(*int64)(unsafe.Add(a, uint32(bd))) = ax
		W = V&(av|U) | av&U + (base.I64_rotl(V, w) ^ base.I64_rotl(V, x) ^ base.I64_rotl(V, y)) + d1
		*(*int64)(unsafe.Add(a, uint32(a8))) = W
		fR = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
		dd = d + 536
		fS = *(*int64)(unsafe.Add(a, uint32(dd)))
		d2 = fR + (aP + fS) + (ax&(au^aw) ^ au) + (base.I64_rotl(ax, t) ^ base.I64_rotl(ax, u) ^ base.I64_rotl(ax, v))
		ay = av + d2
		*(*int64)(unsafe.Add(a, uint32(G))) = ay
		X = W&(U|V) | U&V + (base.I64_rotl(W, w) ^ base.I64_rotl(W, x) ^ base.I64_rotl(W, y)) + d2
		*(*int64)(unsafe.Add(a, uint32(ba))) = X
		fT = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
		de = d + 544
		fU = *(*int64)(unsafe.Add(a, uint32(de)))
		d3 = fT + (fU + au) + (ay&(aw^ax) ^ aw) + (base.I64_rotl(ay, t) ^ base.I64_rotl(ay, u) ^ base.I64_rotl(ay, v))
		Y = d3 + (X&(W|V) | W&V + (base.I64_rotl(X, w) ^ base.I64_rotl(X, x) ^ base.I64_rotl(X, y)))
		*(*int64)(unsafe.Add(a, uint32(bc))) = Y
		az = U + d3
		*(*int64)(unsafe.Add(a, uint32(bb))) = az
		fV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
		df = d + 552
		fW = *(*int64)(unsafe.Add(a, uint32(df)))
		d4 = fV + (fW + aw) + (az&(ax^ay) ^ ax) + (base.I64_rotl(az, t) ^ base.I64_rotl(az, u) ^ base.I64_rotl(az, v))
		Z = d4 + (Y&(X|W) | X&W + (base.I64_rotl(Y, w) ^ base.I64_rotl(Y, x) ^ base.I64_rotl(Y, y)))
		*(*int64)(unsafe.Add(a, uint32(be))) = Z
		aA = d4 + V
		*(*int64)(unsafe.Add(a, uint32(a9))) = aA
		fX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
		dg = d + 560
		fY = *(*int64)(unsafe.Add(a, uint32(dg)))
		d5 = fX + (fY + ax) + (aA&(ay^az) ^ ay) + (base.I64_rotl(aA, t) ^ base.I64_rotl(aA, u) ^ base.I64_rotl(aA, v))
		aa = d5 + (Z&(X|Y) | X&Y + (base.I64_rotl(Z, w) ^ base.I64_rotl(Z, x) ^ base.I64_rotl(Z, y)))
		*(*int64)(unsafe.Add(a, uint32(bd))) = aa
		aB = W + d5
		*(*int64)(unsafe.Add(a, uint32(a8))) = aB
		fZ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
		dh = d + 568
		f0 = *(*int64)(unsafe.Add(a, uint32(dh)))
		d6 = fZ + (f0 + ay) + (aB&(aA^az) ^ az) + (base.I64_rotl(aB, t) ^ base.I64_rotl(aB, u) ^ base.I64_rotl(aB, v))
		ab = d6 + (aa&(Z|Y) | Z&Y + (base.I64_rotl(aa, w) ^ base.I64_rotl(aa, x) ^ base.I64_rotl(aa, y)))
		*(*int64)(unsafe.Add(a, uint32(G))) = ab
		aC = X + d6
		*(*int64)(unsafe.Add(a, uint32(ba))) = aC
		f1 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
		di = d + 576
		f2 = *(*int64)(unsafe.Add(a, uint32(di)))
		d7 = f1 + (f2 + az) + (aC&(aA^aB) ^ aA) + (base.I64_rotl(aC, t) ^ base.I64_rotl(aC, u) ^ base.I64_rotl(aC, v))
		ac = d7 + (ab&(Z|aa) | Z&aa + (base.I64_rotl(ab, w) ^ base.I64_rotl(ab, x) ^ base.I64_rotl(ab, y)))
		*(*int64)(unsafe.Add(a, uint32(bb))) = ac
		aD = Y + d7
		*(*int64)(unsafe.Add(a, uint32(bc))) = aD
		f3 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
		cC = d + 584
		f4 = *(*int64)(unsafe.Add(a, uint32(cC)))
		d8 = f3 + (f4 + aA) + (aD&(aB^aC) ^ aB) + (base.I64_rotl(aD, t) ^ base.I64_rotl(aD, u) ^ base.I64_rotl(aD, v))
		ad = d8 + (ac&(ab|aa) | ab&aa + (base.I64_rotl(ac, w) ^ base.I64_rotl(ac, x) ^ base.I64_rotl(ac, y)))
		*(*int64)(unsafe.Add(a, uint32(a9))) = ad
		aE = Z + d8
		*(*int64)(unsafe.Add(a, uint32(be))) = aE
		f5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
		cD = d + 592
		f6 = *(*int64)(unsafe.Add(a, uint32(cD)))
		d9 = f5 + (aB + f6) + (aE&(aC^aD) ^ aC) + (base.I64_rotl(aE, t) ^ base.I64_rotl(aE, u) ^ base.I64_rotl(aE, v))
		ae = d9 + (ad&(ac|ab) | ac&ab + (base.I64_rotl(ad, w) ^ base.I64_rotl(ad, x) ^ base.I64_rotl(ad, y)))
		*(*int64)(unsafe.Add(a, uint32(a8))) = ae
		aF = d9 + aa
		*(*int64)(unsafe.Add(a, uint32(bd))) = aF
		f7 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
		cE = d + 600
		f8 = *(*int64)(unsafe.Add(a, uint32(cE)))
		ea = f7 + f8 + aC + (aF&(aE^aD) ^ aD) + (base.I64_rotl(aF, t) ^ base.I64_rotl(aF, u) ^ base.I64_rotl(aF, v))
		af = ea + (ae&(ac|ad) | ac&ad + (base.I64_rotl(ae, w) ^ base.I64_rotl(ae, x) ^ base.I64_rotl(ae, y)))
		*(*int64)(unsafe.Add(a, uint32(ba))) = af
		aG = ab + ea
		*(*int64)(unsafe.Add(a, uint32(G))) = aG
		f9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
		cF = d + 608
		ga = *(*int64)(unsafe.Add(a, uint32(cF)))
		eb = f9 + ga + aD + (aG&(aE^aF) ^ aE) + (base.I64_rotl(aG, t) ^ base.I64_rotl(aG, u) ^ base.I64_rotl(aG, v))
		aH = eb + (af&(ae|ad) | ae&ad + (base.I64_rotl(af, w) ^ base.I64_rotl(af, x) ^ base.I64_rotl(af, y)))
		*(*int64)(unsafe.Add(a, uint32(bc))) = aH
		aQ = ac + eb
		*(*int64)(unsafe.Add(a, uint32(bb))) = aQ
		gb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
		cG = d + 616
		gc = *(*int64)(unsafe.Add(a, uint32(cG)))
		ec = gb + gc + aE + (aQ&(aG^aF) ^ aF) + (base.I64_rotl(aQ, t) ^ base.I64_rotl(aQ, u) ^ base.I64_rotl(aQ, v))
		aV = ec + (aH&(ae|af) | ae&af + (base.I64_rotl(aH, w) ^ base.I64_rotl(aH, x) ^ base.I64_rotl(aH, y)))
		*(*int64)(unsafe.Add(a, uint32(be))) = aV
		a0 = ad + ec
		*(*int64)(unsafe.Add(a, uint32(a9))) = a0
		gd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
		cH = d + 624
		ge = *(*int64)(unsafe.Add(a, uint32(cH)))
		ed = gd + ge + aF + (a0&(aQ^aG) ^ aG) + (base.I64_rotl(a0, t) ^ base.I64_rotl(a0, u) ^ base.I64_rotl(a0, v))
		bt = ed + (aV&(af|aH) | af&aH + (base.I64_rotl(aV, w) ^ base.I64_rotl(aV, x) ^ base.I64_rotl(aV, y)))
		*(*int64)(unsafe.Add(a, uint32(bd))) = bt
		bu = ae + ed
		*(*int64)(unsafe.Add(a, uint32(a8))) = bu
		gf = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
		cI = d + 632
		gg = *(*int64)(unsafe.Add(a, uint32(cI)))
		ee = gf + gg + aG + (bu&(aQ^a0) ^ aQ) + (base.I64_rotl(bu, t) ^ base.I64_rotl(bu, u) ^ base.I64_rotl(bu, v))
		ef = ee + (bt&(aV|aH) | aV&aH + (base.I64_rotl(bt, w) ^ base.I64_rotl(bt, x) ^ base.I64_rotl(bt, y)))
		*(*int64)(unsafe.Add(a, uint32(G))) = ef
		*(*int64)(unsafe.Add(a, uint32(ba))) = ee + af
		if f != 0 {
			gh = *(*int64)(unsafe.Add(a, uint32(da)))
			eg = *(*int64)(unsafe.Add(a, uint32(cC)))
			cc = *(*int64)(unsafe.Add(a, uint32(cH)))
			z = 45
			A = 3
			B = 6
			cd = *(*int64)(unsafe.Add(a, uint32(db)))
			C = 63
			D = 56
			E = 7
			aR = gh + (eg + (base.I64_rotl(cc, z) ^ base.I64_rotl(cc, A) ^ int64(uint64(cc)>>(uint(B)%64)))) + (base.I64_rotl(cd, C) ^ base.I64_rotl(cd, D) ^ int64(uint64(cd)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+640))) = aR
			ce = *(*int64)(unsafe.Add(a, uint32(cD)))
			aW = *(*int64)(unsafe.Add(a, uint32(cI)))
			cf = *(*int64)(unsafe.Add(a, uint32(dc)))
			bv = cd + ce + (base.I64_rotl(aW, z) ^ base.I64_rotl(aW, A) ^ int64(uint64(aW)>>(uint(B)%64))) + (base.I64_rotl(cf, C) ^ base.I64_rotl(cf, D) ^ int64(uint64(cf)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+648))) = bv
			cg = *(*int64)(unsafe.Add(a, uint32(cE)))
			ch = *(*int64)(unsafe.Add(a, uint32(dd)))
			bw = cf + (cg + (base.I64_rotl(aR, z) ^ base.I64_rotl(aR, A) ^ int64(uint64(aR)>>(uint(B)%64)))) + (base.I64_rotl(ch, C) ^ base.I64_rotl(ch, D) ^ int64(uint64(ch)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+656))) = bw
			ci = *(*int64)(unsafe.Add(a, uint32(cF)))
			cj = *(*int64)(unsafe.Add(a, uint32(de)))
			bx = ch + (ci + (base.I64_rotl(bv, z) ^ base.I64_rotl(bv, A) ^ int64(uint64(bv)>>(uint(B)%64)))) + (base.I64_rotl(cj, C) ^ base.I64_rotl(cj, D) ^ int64(uint64(cj)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+664))) = bx
			ck = *(*int64)(unsafe.Add(a, uint32(cG)))
			cl = *(*int64)(unsafe.Add(a, uint32(df)))
			by = cj + (ck + (base.I64_rotl(bw, z) ^ base.I64_rotl(bw, A) ^ int64(uint64(bw)>>(uint(B)%64)))) + (base.I64_rotl(cl, C) ^ base.I64_rotl(cl, D) ^ int64(uint64(cl)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+672))) = by
			cm = *(*int64)(unsafe.Add(a, uint32(cH)))
			cn = *(*int64)(unsafe.Add(a, uint32(dg)))
			bz = cl + (cm + (base.I64_rotl(bx, z) ^ base.I64_rotl(bx, A) ^ int64(uint64(bx)>>(uint(B)%64)))) + (base.I64_rotl(cn, C) ^ base.I64_rotl(cn, D) ^ int64(uint64(cn)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+680))) = bz
			co = *(*int64)(unsafe.Add(a, uint32(dh)))
			cp = *(*int64)(unsafe.Add(a, uint32(di)))
			bA = co + aR + (base.I64_rotl(bz, z) ^ base.I64_rotl(bz, A) ^ int64(uint64(bz)>>(uint(B)%64))) + (base.I64_rotl(cp, C) ^ base.I64_rotl(cp, D) ^ int64(uint64(cp)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+696))) = bA
			bB = cn + (aW + (base.I64_rotl(by, z) ^ base.I64_rotl(by, A) ^ int64(uint64(by)>>(uint(B)%64)))) + (base.I64_rotl(co, C) ^ base.I64_rotl(co, D) ^ int64(uint64(co)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+688))) = bB
			cq = eg + (base.I64_rotl(ce, C) ^ base.I64_rotl(ce, D) ^ int64(uint64(ce)>>(uint(E)%64))) + bw + (base.I64_rotl(bA, z) ^ base.I64_rotl(bA, A) ^ int64(uint64(bA)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+712))) = cq
			cO = *(*int64)(unsafe.Add(a, uint32(cC)))
			bC = bv + cp + (base.I64_rotl(bB, z) ^ base.I64_rotl(bB, A) ^ int64(uint64(bB)>>(uint(B)%64))) + (base.I64_rotl(cO, C) ^ base.I64_rotl(cO, D) ^ int64(uint64(cO)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+704))) = bC
			gi = *(*int64)(unsafe.Add(a, uint32(cE)))
			cr = gi + (by + (base.I64_rotl(ci, C) ^ base.I64_rotl(ci, D) ^ int64(uint64(ci)>>(uint(E)%64)))) + (base.I64_rotl(cq, z) ^ base.I64_rotl(cq, A) ^ int64(uint64(cq)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+728))) = cr
			gj = *(*int64)(unsafe.Add(a, uint32(cD)))
			cs = gj + (bx + (base.I64_rotl(cg, C) ^ base.I64_rotl(cg, D) ^ int64(uint64(cg)>>(uint(E)%64)))) + (base.I64_rotl(bC, z) ^ base.I64_rotl(bC, A) ^ int64(uint64(bC)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+720))) = cs
			gk = *(*int64)(unsafe.Add(a, uint32(cF)))
			ct = gk + (bz + (base.I64_rotl(ck, C) ^ base.I64_rotl(ck, D) ^ int64(uint64(ck)>>(uint(E)%64)))) + (base.I64_rotl(cs, z) ^ base.I64_rotl(cs, A) ^ int64(uint64(cs)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+736))) = ct
			gl = *(*int64)(unsafe.Add(a, uint32(cG)))
			cu = gl + (bB + (base.I64_rotl(cm, C) ^ base.I64_rotl(cm, D) ^ int64(uint64(cm)>>(uint(E)%64)))) + (base.I64_rotl(cr, z) ^ base.I64_rotl(cr, A) ^ int64(uint64(cr)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+744))) = cu
			*(*int64)(unsafe.Add(a, uint32(d+752))) = cc + (base.I64_rotl(aW, C) ^ base.I64_rotl(aW, D) ^ int64(uint64(aW)>>(uint(E)%64))) + bA + (base.I64_rotl(ct, z) ^ base.I64_rotl(ct, A) ^ int64(uint64(ct)>>(uint(B)%64)))
			gm = *(*int64)(unsafe.Add(a, uint32(cI)))
			*(*int64)(unsafe.Add(a, uint32(d+760))) = gm + (bC + (base.I64_rotl(aR, C) ^ base.I64_rotl(aR, D) ^ int64(uint64(aR)>>(uint(E)%64)))) + (base.I64_rotl(cu, z) ^ base.I64_rotl(cu, A) ^ int64(uint64(cu)>>(uint(B)%64)))
			f = f + 128
			continue
		}
		break
		break
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gn + ef
	dj = l0 + 8
	gp = *(*int64)(unsafe.Add(a, uint32(dj)))
	gq = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = gp + gq
	dk = l0 + 16
	gr = *(*int64)(unsafe.Add(a, uint32(dk)))
	gs = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = gr + gs
	dl = l0 + 24
	gt = *(*int64)(unsafe.Add(a, uint32(dl)))
	gu = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = gt + gu
	dm = l0 + 32
	gv = *(*int64)(unsafe.Add(a, uint32(dm)))
	gw = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = gv + gw
	dn = l0 + 40
	gx = *(*int64)(unsafe.Add(a, uint32(dn)))
	gy = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = gx + gy
	do = l0 + 48
	gz = *(*int64)(unsafe.Add(a, uint32(do)))
	gA = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(do))) = gz + gA
	dp = l0 + 56
	gB = *(*int64)(unsafe.Add(a, uint32(dp)))
	gC = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = gB + gC
	bH = 0
	for {
		aS = *(*int64)(unsafe.Add(a, uint32(l0+bH)))
		eh = 56
		ei = 65280
		ej = 40
		ek = 16711680
		el = 24
		em = 4278190080
		en = 8
		*(*int64)(unsafe.Add(a, uint32(l1+bH))) = aS<<(uint(eh)%64) | aS&ei<<(uint(ej)%64) | (aS&ek<<(uint(el)%64) | aS&em<<(uint(en)%64)) | (int64(uint64(aS)>>(uint(en)%64))&em | int64(uint64(aS)>>(uint(el)%64))&ek | (int64(uint64(aS)>>(uint(ej)%64))&ei | int64(uint64(aS)>>(uint(eh)%64))))
		dq = bH + 8
		if dq != 64 {
			bH = dq
			continue
		}
		break
		break
	}
	eq = m.G0
	bf = eq - 16
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = b
	aX = 0
	for {
		er = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		bI = 0
		*(*uint8)(unsafe.Add(a, uint32(er+aX))) = uint8(bI)
		es = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(es+aX+1))) = uint8(bI)
		et = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(et+aX+2))) = uint8(bI)
		eu = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(eu+aX+3))) = uint8(bI)
		dr = aX + 4
		if 704 != dr {
			aX = dr
			continue
		}
		break
		break
	}
	ev = m.G0
	bg = ev - 16
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = l0
	aY = 0
	for {
		ew = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		bJ = 0
		*(*uint8)(unsafe.Add(a, uint32(ew+aY))) = uint8(bJ)
		ex = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ex+aY+1))) = uint8(bJ)
		ey = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ey+aY+2))) = uint8(bJ)
		ez = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ez+aY+3))) = uint8(bJ)
		ds = aY + 4
		if 208 != ds {
			aY = ds
			continue
		}
		break
		break
	}
	m.G0 = b + 704
	return
}
func Fn27654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, g, s, t, u, h, L, N, O, v, w, b, i, j int32
	var k, P, Q, R, x, l, c, n, y, z, A, B, e, d, S, C int32
	var o, D, f, E, T, U, F, V, G, H, I int32
	var W, X, Y, J, K, Z int64
	if l1 != 0 {
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if W == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 0 {
		goto k
	}
	r = q
	g = l1 + 1
	s = 5381
l:
	t = s*33 + r&255
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		r = u
		g = g + 1
		s = t
		goto l
	}
	h = t
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = base.I32_rem_u_s(h, N)
	v = L + O<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto a
	}
	i = w
	k = 0
	b = i
	j = k
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != h {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = Fn28015(m, l1, Q)
	a = m.M
	if R != 0 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if X == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -1
b:
	return 1
h:
	p = l0
	goto i
j:
	if l2 != 0 {
		goto p
	}
q:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto q
e:
	return 0
a:
	if l2 != 0 {
		goto r
	}
s:
	goto e
k:
	h = 5381
	goto m
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		i = I
		k = b
		b = i
		j = k
		goto n
	}
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x
u:
	Fn28045(m, b)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	J = Y - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) < 257 {
		goto b
	}
	if base.F64_ge(base.F64_convert_i64_u(J), base.F64_mul(base.F64_convert_i32_u(l), float64(0.01))) != 0 {
		goto b
	}
	c = int32(uint32(l) >> 1)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != n {
		goto v
	}
w:
	H = 1
x:
	if H != 0 {
		goto b
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	goto u
v:
	y = 4
	z = 0
	if c == z {
		e = z
		goto f
	}
	K = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(y)
	A = base.I32_wrap_i64(K)
	if uint32(c|y) < 65536 {
		e = A
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(K)>>32)) != 0 {
		goto y
	}
	B = A
z:
	e = B
f:
	d = Fn28044(m, e)
	a = m.M
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if S&3 == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), e)
c:
	if d == 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto g
	}
	if n == 0 {
		goto g
	}
	o = 0
B:
	D = *(*int32)(unsafe.Add(a, uint32(C+o<<2)))
	if D != 0 {
		goto C
	}
D:
	G = o + 1
	if G != n {
		o = G
		goto B
	}
g:
	Fn28045(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	goto w
y:
	B = -1
	goto z
A:
	if l2 != 0 {
		goto E
	}
F:
	H = 0
	goto x
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto F
C:
	f = D
G:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	U = base.I32_rem_u_s(T, c)
	F = d + U<<2
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	if E != 0 {
		f = E
		goto G
	}
	goto D
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto s
}
func Fn27907(m *base.Module, l0 float64, l1 float64) float64 {
	var b, g, a, u, v, w, x, h, y, z, A, i, j, k, B, C int64
	var l, n, c, o, D, p, E int64
	var F, q, G, H, I, J, r, d, K, L, M, s, e, N, O, t int32
	var P, Q, f int32
	var R, S float64
	b = base.I64_reinterpret_f64(l1)
	g = b << 1
	if g == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	F = 2047
	q = base.I32_wrap_i64(int64(uint64(a)>>52)) & F
	if q != F {
		goto d
	}
a:
	R = base.F64_mul(l0, l1)
	return base.F64_div(R, R)
d:
	u = a << 1
	if uint64(u) <= uint64(g) {
		goto e
	}
	G = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if q == 0 {
		goto f
	}
	d = q
	h = a&4503599627370495 | 4503599627370496
g:
	if G == 0 {
		goto h
	}
	e = G
	i = b&4503599627370495 | 4503599627370496
i:
	if e < d {
		goto j
	}
	l = h
	t = d
k:
	n = l - i
	if n < 0 {
		c = l
		goto b
	}
	if n != 0 {
		c = n
		goto b
	}
	return base.F64_mul(l0, float64(0))
e:
	if g == u {
		goto l
	}
	S = l0
m:
	return S
l:
	S = base.F64_mul(l0, float64(0))
	goto m
f:
	H = 0
	v = a << 12
	if 0 <= v {
		goto n
	}
	r = H
o:
	d = r
	h = a << (uint(base.I64_extend_i32_u(1-r)) % 64)
	goto g
n:
	w = v
	I = H
p:
	J = I - 1
	x = w << 1
	if 0 <= x {
		w = x
		I = J
		goto p
	}
	r = J
	goto o
h:
	K = 0
	y = b << 12
	if 0 <= y {
		goto q
	}
	s = K
r:
	e = s
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	goto i
q:
	z = y
	L = K
s:
	M = L - 1
	A = z << 1
	if 0 <= A {
		z = A
		L = M
		goto s
	}
	s = M
	goto r
j:
	j = h
	N = d
t:
	k = j - i
	if k < 0 {
		B = j
		goto c
	}
	if k != 0 {
		B = k
		goto c
	}
	return base.F64_mul(l0, float64(0))
u:
	l = C
	t = e
	goto k
c:
	C = B << 1
	O = N - 1
	if e < O {
		j = C
		N = O
		goto t
	}
	goto u
b:
	if uint64(c) <= 4503599627370495 {
		goto v
	}
	p = c
	f = t
w:
	if 0 < f {
		goto x
	}
	E = int64(uint64(p) >> (uint(base.I64_extend_i32_u(1-f)) % 64))
y:
	return base.F64_reinterpret_i64(E | a&int64(-9223372036854775807-1))
v:
	o = c
	P = t
z:
	Q = P - 1
	D = o << 1
	if uint64(o) < 2251799813685248 {
		o = D
		P = Q
		goto z
	}
	p = D
	f = Q
	goto w
x:
	E = p - 4503599627370496 | base.I64_extend_i32_u(f)<<52
	goto y
}
