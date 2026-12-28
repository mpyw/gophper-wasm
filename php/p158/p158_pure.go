//go:build !arm64 && !amd64

package p158

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p157"
	"math"
	"unsafe"
)

func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, af, c, r, s, ag, g, ah, ai, t, u, aj, h, i, v, w int32
	var x, ak, al, am, y, z, A, B, C, D, E, an, F, j, ao, d int32
	var ap, aq, ar, k, G, as, b, at, au, av, aw, l, H, I, ax, ay int32
	var az, J, aA, aB, aC, K int32
	var L, N, O, aD, f, n, P, Q, R, S, T, o, U, V, W, e int64
	var aE, aF, X, aG, p, aH, aI, Y, Z, aa, ab, ac, ad, ae, aJ int64
	_ = ap
	q = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto f
	}
	g = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 6 {
		goto g
	}
	t = 1
	u = Fn9542(m, g, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if u != 0 {
		h = u
		goto b
	}
	y = g
	z = 4
	A = t
h:
	B = 9
	C = y
	D = z
	E = A
i:
	Fn9525(m, B, E, 0, D, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	return
c:
	f = base.I64_extend_i32_s(G)
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = Fn319(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = 86400
	P = base.I64_div_s(f, n)
	Q = f - P*n
	R = Q >> 63
	S = R&n + Q
	H = base.I32_wrap_i64(S)
	I = 60
	ax = base.I32_rem_u_s(H, I)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ax)
	ay = base.I32_div_u_s(H, int32(3600))
	T = base.I64_extend_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	az = base.I32_div_s(base.I32_wrap_i64(T*4294963696+S), I)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(az)
	o = P + R
	U = o + 719468
	if o < -719468 {
		goto l
	}
	V = U
m:
	W = base.I64_div_s(V, int64(146097))
	e = W*-146097 + U
	aE = base.I64_div_u_s(e, int64(36524))
	aF = base.I64_div_u_s(e, int64(146096))
	X = 1460
	aG = base.I64_div_u_s(e, X)
	p = e + aE - (aF + aG)
	aH = base.I64_div_u_s(p, X)
	aI = base.I64_div_u_s(p, int64(36500))
	Y = base.I64_div_u_s(p, int64(365))
	Z = e - aH + aI + Y*-365
	aa = Z*5 + 2
	if uint64(aa) < 1530 {
		goto n
	}
	ab = -9
o:
	ac = 153
	ad = base.I64_div_u_s(aa, ac)
	ae = ab + ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	aJ = base.I64_div_u_s(ad*ac+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z - aJ + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(ae < 3)) + (Y + W*400)
p:
	J = Fn120(m, h+16, as, b, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn320(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	aC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aC&64 != 0 {
		goto q
	}
	K = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	G = k
	goto c
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	k = ar
	goto d
e:
	F = 16
	j = c + F
	ao = m.G0
	d = ao - F
	m.G0 = d
	if j != 0 {
		goto t
	}
u:
	m.G0 = d + 16
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = base.I32_wrap_i64(aD)
	goto d
f:
	s = 1
	Fn9524(m, s, 2)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		B = s
		C = q
		D = 0
		E = q
		goto i
	}
a:
	return
b:
	if r == 1 {
		goto e
	}
	i = l0 - -64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == 4 {
		goto s
	}
	w = 1
	if v == w {
		goto e
	}
	x = 2
	ak = Fn9548(m, i, c+12, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		y = i
		z = w
		A = x
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = am
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ap = Fn27713(m, 0, 1000, d+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	aq = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aq)
	goto u
k:
	au = Fn117(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	Fn342(m, b, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
l:
	V = o + 573372
	goto m
n:
	ab = 3
	goto o
q:
	K = 6
	goto r
}
func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, e, f, y, i, z, g, A, B, l, n, C, o, D, d int32
	var E, F, G, j, h, H, p, I, q, J, K, r, s, t, L, N int32
	var O, P, k, Q, u, R, v, S, w, T, U, V, b int32
	_ = O
	c = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	f = Fn11250(m, l1, 8793099, 4)
	a = m.M
	if f == c {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 6 {
		b = c
		goto a
	}
	i = Fn11250(m, l1, 8808426, 13)
	a = m.M
	if i == 0 {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 4 {
		b = c
		goto a
	}
	g = Fn11250(m, l1, 8816709, 8)
	a = m.M
	if g == 0 {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	switch B - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		b = c
	}
a:
	m.G0 = e + 16
	return b
d:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto e
	}
	s = 9748244
f:
	t = Fn118(m, K+16, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if t == 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn9569(m, e, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(k-24))) = uint8(Q)
	u = 16
	*(*int32)(unsafe.Add(a, uint32(k-u))) = t
	*(*int32)(unsafe.Add(a, uint32(k-20))) = 3
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = 0
	T = Fn138(m, R, v+u, S, w, e, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn11796(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = T
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 16
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = Fn11779(m, l+n, C, 9298503, 1, o+n, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = 0
	h = Fn138(m, F, d+16, G, j, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		b = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		b = h
		goto a
	}
	if p&128 != 0 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = h
		goto a
	}
b:
	return 0
g:
	Fn27978(m, d)
	a = m.M
	b = h
	goto a
e:
	s = r
	goto f
}
func Fn465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, q, H, e, I, c, r, l, b, f, J, s, K, n, o, t int32
	var u, v, g, w, h, x, L, N, y, O, z, P, A, Q, R, S int32
	var B, i, d, C, D, E, F, T, G, U, j, p, V, W, X, Y int32
	var Z, aa int32
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto h
	}
	y = r
i:
	if y&255 == 6 {
		goto j
	}
	z = Fn9542(m, c, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z != 0 {
		B = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if A == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 5, 1, R+16, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return
	}
a:
	return
b:
	C = 1
	if q == C {
		j = C
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 3 {
		j = 1
		goto c
	}
	if D != 2 {
		goto l
	}
	j = 0
c:
	p = Fn525(m, i, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Fn509(m, l1, 0, W, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
f:
	return
e:
	i = 0
	d = B
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == 0 {
		i = l
		d = k
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == b {
		i = l
		d = k
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto d
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
d:
	x = h
q:
	if x != 0 {
		goto r
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = N
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = K
	o = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto t
	}
	h = u
	goto d
s:
	x = 0
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L
	d = k
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	B = O
	goto e
k:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
l:
	E = l0 - -64
	F = Fn9545(m, E, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if F != 2 {
		j = base.B2i32(F != 0)
		goto c
	}
	G = 2
	Fn9525(m, 9, G, 0, G, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	Fn17021(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, C, b, i, f, D, e, E, F, g, d, j, k, G, H int32
	var l, n, o, p, I, J, q, K, L, N, h, O, r, P, Q, R int32
	var S, T, s, U, V, W, X, Y, t, Z int32
	var u, v, w int64
	var x, aa, y, z, A float32
	_ = E
	B = m.G0
	c = B - 48
	m.G0 = c
	if l1&16 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	b = Fn15808(m, l0+24, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = c + 32
	D = m.G0
	e = D - 16
	m.G0 = e
	if f != 0 {
		goto d
	}
e:
	m.G0 = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = *(*int32)(unsafe.Add(a, uint32(i)+76))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	x = float32(0)
	aa = *(*float32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = base.I32_div_s(k, G)
	y = base.F32_sub(aa, base.F32_convert_i32_s((g-j)*H))
	if base.F32_lt(y, x) != 0 {
		goto g
	}
	z = y
h:
	A = base.F32_add(z, float32(1))
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = A
	if base.F32_gt(A, base.F32_convert_i32_s(k)) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n == 0 {
		goto c
	}
	o = 8702339
	p = 8724207
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	J = Fn27955(m, o)
	a = m.M
	q = Fn11250(m, I, o, J)
	a = m.M
	if q == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = Fn27955(m, p)
	a = m.M
	N = Fn11250(m, K, p, L)
	a = m.M
	h = N
j:
	if h == 0 {
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	r = 16
	P = O | r
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q | 128
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = Fn10029(m, 0, h, c, 1, c+r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == -1 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V ^ 128
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 3 {
		goto m
	}
n:
	Fn11796(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	return
d:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	E = Fn27713(m, 0, 1000, e+8)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	F = base.I32_div_u_s(base.I32_wrap_i64(u-w*v), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(F)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto a
g:
	z = x
	goto h
c:
	t = 0
	Fn9216(m, b, t, 2, 1, 60, 8609788, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
i:
	h = 0
	goto j
b:
	return
k:
	s = 0
	Fn9216(m, b, s, 2, 1, 78, 8724695, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)+76))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	goto n
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, v, h, i, w, x, c, y, n, o, e, p, z, f, A int32
	var B, j, C, D, k, d, E, F, G, H, I, J, K, L, q, N int32
	var r, l, O, P, Q, R, g, S, s, t int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = Fn15808(m, l0+24, v)
	a = m.M
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 265
	x = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	c = Fn9485(m, l2&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if l2 != 0 {
		goto e
	}
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+n))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	e = *(*int32)(unsafe.Add(a, uint32(i)+96))
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if z&4 == o {
		k = p
		goto d
	}
	f = Fn9469(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryCopy(m, f, B, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if C&64 != 0 {
		k = f
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	k = f
d:
	d = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)+36))
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Fn10032(m, k, E, F, b, 2, b+16, d, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I == 8 {
		goto g
	}
	q = 0
h:
	if q != 0 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q == 1 {
		g = d
		goto c
	}
	Fn11871(m, 8667639, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = d
c:
	Fn11796(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	t = g
j:
	m.G0 = b + 48
	return t
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = s
	goto j
a:
	return 0
e:
	base.MemoryCopy(m, n, l1, l2)
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.B2i32(K == L)
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	r = N - 8
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if l == 0 {
		g = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+800))
	*(*int32)(unsafe.Add(a, uint32(l)+800)) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	g = P
	goto c
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, c, u, i, v, j, k, l, w, d, x, y, g, z int32
	var A, h, B, C, n, D, E, o, p, F, G, H, I, q, J, r int32
	var K, L, e, f int32
	var N int64
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 265
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if l2 != 0 {
		goto d
	}
	j = 1
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if w&4 == k {
		h = l
		goto c
	}
	d = Fn9469(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, d, y, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if z&64 != 0 {
		h = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	h = d
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	Fn10032(m, h, B, C, b, j, b+16, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	o = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch p {
	case 0:
		e = p
		f = o
		goto b
	case 1:
		goto h
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F == 8 {
		goto i
	}
	q = 0
j:
	if q == 0 {
		goto k
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = N
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = L
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	m.G0 = b + 48
	return f
d:
	c = Fn9485(m, l3&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l3 != 0 {
		goto l
	}
m:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+i))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	j = 2
	goto e
a:
	return 0
l:
	base.MemoryCopy(m, i, l2, l3)
	goto m
f:
	Fn11796(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	e = 1
	f = 0
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.B2i32(H == I)
	goto j
k:
	Fn11796(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn11871(m, 8709796, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = r
	f = o
	goto b
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, u, v, e, f, w, W, x, X, y, g, z, h, Y, A, B int32
	var C, i, j, D, Z, E, aa, F, k, G, l, ab, ac, ad, b, ae int32
	var H, af, I, ag, J, n, ah, ai, aj, ak, al, K, am, L, an, c int32
	var ao, ap, o, aq, N, p, ar, O, as, q, r, P, Q, R, s, S int32
	var T, U, V, at, d int32
	if l1 == 0 {
		d = -1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t == 3 {
		goto j
	}
	A = t
k:
	if A != 2 {
		goto e
	}
	B = l1 + 16
	C = 8673057
	if B == C {
		goto l
	}
	i = B
	j = C
	D = 2
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[6]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[6]))))
	if E == F {
		goto n
	}
	l = E - F
f:
	if l != 0 {
		goto e
	}
	b = 1
g:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	H = Fn11250(m, ae, 8603668, 14)
	a = m.M
	if H == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(af+20)))
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if I != 0 {
		goto p
	}
	J = ag
q:
	n = J
r:
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	Fn8924(m, 8703817, 16, 9289974, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	return -1
a:
	return d
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = Fn11419(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = ac
	goto g
j:
	u = l1 + 16
	v = 8770542
	if u == v {
		goto s
	}
	e = u
	f = v
	w = 3
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[6]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))))
	if x == y {
		goto u
	}
	h = x - y
h:
	if h == 0 {
		b = 0
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = Y
	goto k
s:
	h = 0
	goto h
v:
	h = 0
	goto h
u:
	g = 1
	z = w - g
	if z != 0 {
		e = e + g
		f = f + g
		w = z
		goto t
	}
	goto v
l:
	l = 0
	goto f
w:
	l = 0
	goto f
n:
	k = 1
	G = D - k
	if G != 0 {
		i = i + k
		j = j + k
		D = G
		goto m
	}
	goto w
b:
	return 0
d:
	if l5 != 16 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	if al != 0 {
		goto y
	}
	K = 0
z:
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	if am != 0 {
		goto A
	}
	L = 0
B:
	if (ak|K|L)&8 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = b
	c = 0
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[13])) = ao
	if b == c {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	if ap == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	if o == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	if o <= 0 {
		goto c
	}
	N = o
	p = aq
D:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if as != 23 {
		goto i
	}
	q = O + 16
	r = 8666868
	P = 23
E:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == R {
		goto F
	}
	T = Q - R
G:
	if T != 0 {
		goto i
	}
	V = 1
H:
	if V != 0 {
		d = c
		goto a
	}
	Fn797(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	d = c
	goto a
o:
	n = 0
	goto r
p:
	J = I
	goto q
x:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = b
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aj
	return 0
y:
	K = 16
	goto z
A:
	L = 32
	goto B
C:
	Fn8924(m, 8703817, 2, 8461434, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	return -1
c:
	V = 0
	goto H
i:
	U = N - 1
	if U != 0 {
		N = U
		p = p + 4
		goto D
	}
	goto c
F:
	s = 1
	S = P - s
	if S != 0 {
		q = q + s
		r = r + s
		P = S
		goto E
	}
	T = 0
	goto G
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, c, t, j, u, v, w, x, d, y, k, z, A, B int32
	var l, C, e, f, D, E, F, n, G, H, I, J, o, K, p, h int32
	var L, i, N, g int32
	var q int64
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto e
	}
f:
	l = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == l {
		g = l
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn9626(m, l1, e, e, e, l0, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 25637016 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		g = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	g = f
b:
	m.G0 = b + 16
	return g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn9622(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto f
l:
	Fn11591(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return 0
m:
	Fn11591(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
g:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	if E == 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if l2 != 0 {
		goto p
	}
	n = 3
q:
	Fn9532(m, n, 8578927, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto o
p:
	n = 2
	goto q
h:
	o = Fn9469(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto k
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, l, n, d, e, o, i, p, f, g, q, j, r, s, t int32
	var u, v, w, x, y, z, h, A, B, C, k int32
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	d = Fn27955(m, l1)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = Fn27955(m, l2)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	j = g + 16
	if f != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(j+f))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn1036(m, l0, l0+100, b, 3, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 0 {
		goto h
	}
	Fn981(m, l0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 4 {
		goto i
	}
	x = Fn11633(m, b, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = x
b:
	Fn11796(m, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11796(m, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11796(m, c+-16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = h
j:
	m.G0 = b - -64
	return k
c:
	k = 2
	goto j
a:
	return 0
d:
	base.MemoryCopy(m, i, l1, d)
	goto e
f:
	base.MemoryCopy(m, j, l2, f)
	goto g
h:
	h = 2
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w
	goto b
}
func Fn1019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, H, q, I, d, J, e, b, K, L, f, N, r, O, j, k int32
	var s, t, u, g, v, h, w, P, l, Q, R, S, x, T, U, n int32
	var y, V, W, c, z, i, A, X, Y, Z, B, C, o, D, E, aa int32
	var ab, F, ac, ad, G int32
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto f
	}
	l = b
g:
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, R+16, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	q = 2
	Fn9524(m, q, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
b:
	x = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 7 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	if b == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if f == b {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if N&1 != 0 {
		goto l
	}
	u = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto m
	}
	h = v
c:
	w = h
n:
	if w != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	l = P
	goto g
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = O
	k = r - 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto p
	}
	h = t
	goto c
o:
	w = 0
	goto n
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
i:
	Fn9525(m, 9, 2, 0, 6, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c = W
	z = y
	i = p
	A = p
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if X&4 != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = Z
	C = i
	o = Y
	D = c + 24
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 0 {
		goto d
	}
	if o != 0 {
		goto t
	}
	if E == 10 {
		goto u
	}
	F = c
v:
	ac = Fn1009(m, V-504, B, F, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
r:
	B = i
	C = i + 1
	o = A
	D = c + 16
	goto s
d:
	G = z - 1
	if G != 0 {
		c = D
		z = G
		i = C
		A = o
		goto q
	}
	goto k
t:
	Fn9533(m, 2, 8646111, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ab + 8
	goto v
}
func Fn1067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, o, H, f, I, p, q, J, r, g, s, K, L, t, i int32
	var u, v, w, N, O, b, x, j, y, z, A, P, B, C, k, l int32
	var n, D, E, F, G, Q, R, c, d, S, T, U, V, W, X, Y int32
	var Z, aa int32
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		g = r
		goto c
	}
	t = 0
i:
	if h == 1 {
		c = 0
		d = e
		goto b
	}
	i = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u != 6 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	b = O
d:
	x = 0
	if h != 3 {
		c = x
		d = b
		goto b
	}
	j = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 6 {
		goto k
	}
	if y == 1 {
		c = x
		d = b
		goto b
	}
	z = 3
	A = Fn9542(m, j, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if A != 0 {
		c = A
		d = b
		goto b
	}
	B = j
	C = z
l:
	k = 5
	l = B
	n = C
e:
	D = 9
	E = k
	F = l
	G = n
m:
	Fn9525(m, D, G, 0, E, F)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9650(m, S, T, 8826753, 4, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	if c != 0 {
		goto p
	}
f:
	return
k:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	c = R
	d = b
	goto b
g:
	o = 1
	Fn9524(m, o, 3)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		D = o
		E = e
		F = e
		G = e
		goto m
	}
a:
	return
c:
	s = 16
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = Fn27955(m, g+s)
	a = m.M
	if K == L {
		t = g
		goto i
	}
	k = s
	l = f
	n = 1
	goto e
h:
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto c
	}
	k = 16
	l = f
	n = p
	goto e
j:
	if u == 1 {
		b = e
		goto d
	}
	v = 2
	w = Fn9542(m, i, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w != 0 {
		b = w
		goto d
	}
	B = i
	C = v
	goto l
n:
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9650(m, V, W, 8820839, 4, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9650(m, Y, Z, 8822391, 8, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, v, c, g, w, h, x, e, y, z, i, j, A, k, l, n int32
	var o, B, p, q, r, s, C, D, E, t, F, b, d, G, H, I int32
	var J, K, L, N, O, P, Q, R, u, S, T, U int32
	f = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != g {
		goto e
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	i = 1
	j = Fn9542(m, e, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto b
	}
	k = e
	l = i
	n = 9
	o = 4
g:
	Fn9525(m, n, l, 0, o, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	F = m.G0
	b = F - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	d = Fn1479(m, b+40, b+16, p, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	Fn3033(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn1656(m, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn3009(m, b+40)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.G0 = b + 208
	goto c
e:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = f
		l = f
		n = g
		o = 0
		goto g
	}
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	p = z
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	Fn11869(m, 0, 9034556, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	H = Fn1658(m, b+16, t, d, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	switch H {
	case 0, 19:
		goto j
	default:
	}
	Fn9533(m, 1, 8584397, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3033(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn1656(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn3009(m, b+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
j:
	Fn3033(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn1656(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn3009(m, b+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if R != 0 {
		goto k
	}
	u = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto d
k:
	u = 3
	goto l
}
func Fn1271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, e, k, z, l, A, g, B, C, n, o, D, p, q, r int32
	var s, E, t, u, h, v, F, G, H, w, f, I, b, i, J, d int32
	var K, L, N, O, x, c, P, Q, R, S int32
	j = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	k = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != k {
		goto f
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, g, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		t = o
		goto c
	}
	p = g
	q = 9
	r = n
	s = 4
h:
	Fn9525(m, q, r, 0, s, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = u - 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = 0
	I = m.G0
	b = I - 208
	m.G0 = b
	i = Fn1479(m, b+40, b+16, t, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w == 0 {
		c = f
		goto b
	}
	if i == 0 {
		c = f
		goto b
	}
	d = w
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	K = Fn1658(m, b+16, d, i, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K {
	case 0, 19:
		goto k
	default:
	}
	Fn9533(m, 1, 8584397, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = f
b:
	Fn3033(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn1656(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3009(m, b+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
e:
	m.G0 = b + 208
	goto d
f:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		p = j
		q = k
		r = j
		s = 0
		goto h
	}
a:
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	t = C
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	Fn11869(m, 0, 9034556, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
m:
	c = f
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if O == 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		d = x
		goto j
	}
	goto m
n:
	c = d
	goto b
l:
	Fn1506(m, c, l1, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, j, l, u, b, v, w, h, x, d, e, y, n, z, A int32
	var B, o, k, f, g, C, p, q, c, D, r, E, i, F int32
	var G int64
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto e
	}
	j = 0
	if l0 == j {
		b = j
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		b = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	b = u
c:
	if b == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = Fn12472(m, w, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if k == 0 {
		goto d
	}
	f = Fn27955(m, k)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(q)
	i = q
b:
	F = m.G0
	m.G0 = F + 32
	return i
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1201(m, 11, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		i = -1
		goto b
	}
a:
	return 0
g:
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[A].(func(*base.Module, int32))(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	goto b
j:
	base.MemoryCopy(m, n, h, d)
	goto k
d:
	c = Fn9460(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = E
	i = r
	goto b
h:
	base.MemoryCopy(m, p, k, f)
	goto i
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, f, o, p, q, g, r, s, t, d, e, u, v, h, c int32
	var i, w, j, x, y, z, A, B, k, C int32
	var l, D float64
	_ = z
	n = m.G0
	b = n - 16
	m.G0 = b
	if uint32(l2) <= 1 {
		goto d
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if p != 18761 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	if uint32(l2) < 8 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = u
	c = v
f:
	if base.B2i32(h == 42)&base.B2i32(7 < uint32(c)) == 0 {
		goto g
	}
	if uint32(l2) < uint32(c) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = y | 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + l2
	z = Fn1701(m, l0, l1+c, b+4, l3, 3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*float32)(unsafe.Add(a, uint32(l0)+64)) = base.F32_demote_f64(base.F64_div(base.F64_mul(D, base.F64_convert_i32_u(B)), l))
a:
	m.G0 = b + 16
	return
d:
	f = 0
	Fn1686(m, f, l0, 2, 8604452, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
c:
	k = 0
	Fn1686(m, k, l0, 2, 9248193, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
e:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if q != 19789 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	if uint32(l2) <= 7 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	d = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = s | t<<(uint(d)%32)
	c = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(e, d)
	goto f
i:
	g = 0
	Fn1686(m, g, l0, 2, 8604482, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	i = 0
	Fn1686(m, i, l0, 2, 9248193, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	j = 0
	Fn1686(m, j, l0, 2, 8450328, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, g, h, e, c, i, j, f, k int64
	var l, n, o, p, q int32
	a = *(*int64)(unsafe.Add(b, uint32(l1)+24))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if l&8 != 0 {
		goto f
	}
	if a != 0 {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if q&64 == 0 {
		goto c
	}
i:
	k = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = k ^ -1
c:
	return 0
f:
	if a != 0 {
		goto j
	}
k:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if o&64 != 0 {
		goto i
	}
	goto c
j:
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	switch n&7 - 1 {
	case 0:
		goto l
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
	e = a & d
a:
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	goto k
r:
	h = base.I64_rem_u_s(d, a)
	e = h
	goto a
q:
	g = base.I64_div_u_s(d, a)
	e = g
	goto a
p:
	e = a * d
	goto a
o:
	e = d - a
	goto a
n:
	e = a + d
	goto a
m:
	e = a ^ d
	goto a
l:
	e = a | d
	goto a
g:
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	switch p&7 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	default:
	}
	f = a & c
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	goto h
y:
	if a != -1 {
		goto d
	}
	if c != int64(-9223372036854775807-1) {
		goto d
	}
	return -1
x:
	if a != -1 {
		goto e
	}
	if c != int64(-9223372036854775807-1) {
		goto e
	}
	return -1
w:
	f = a * c
	goto b
v:
	f = c - a
	goto b
u:
	f = a + c
	goto b
t:
	f = a ^ c
	goto b
s:
	f = a | c
	goto b
e:
	i = base.I64_div_s(c, a)
	f = i
	goto b
d:
	j = base.I64_rem_s(c, a)
	f = j
	goto b
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, A, s, b, f, B, n, t, C, u, o, D, c, E, d, F int32
	var g, p, h, q, v, w, G, i, x, H, j, r, k, y, z, I int32
	var e, J, K int32
	l = 0
	A = m.G0
	s = 1024
	b = A - s
	m.G0 = b
	base.MemoryFill(m, b, l, s)
	f = -94
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	n = 2
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b+B<<(uint(n)%32)))) = t
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(n)%32)))) = t
	u = f + n
	if u != 0 {
		f = u
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = Fn9485(m, D&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if g == d {
		e = d
		goto a
	}
	p = c + 16
	if g != 1 {
		goto d
	}
	k = d
	y = l
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+16+y))))
	I = *(*int32)(unsafe.Add(a, uint32(b+z<<2)))
	if I == 0 {
		e = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(z)
	e = k + 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c)+16)) = uint8(J)
	Fn11796(m, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.G0 = b + 1024
		return 0
	}
c:
	return 0
d:
	h = d
	q = l
f:
	v = q + o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	G = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if G != 0 {
		goto g
	}
	i = h
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v+17))))
	H = *(*int32)(unsafe.Add(a, uint32(b+x<<2)))
	if H != 0 {
		goto i
	}
	j = i
j:
	r = q + 2
	if g&-2 != r {
		h = j
		q = r
		goto f
	}
	if g&1 == 0 {
		e = j
		goto a
	}
	k = j
	y = r
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(w)
	i = h + 1
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(i+p))) = uint8(x)
	j = i + 1
	goto j
}
func Fn2094(m *base.Module, l0 int32) {
	a := m.M
	var o, d, G, H, p, g, h, e, i, q, I, J, r, b, s, t int32
	var K, L, N, O, u, v, P, j, w, x, Q, R, y, k, f, z int32
	var c, A, l, S, B, T, U, V, W, X, Y, Z, C, D, aa, n int32
	var E, F, ab int32
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if G != 0 {
		if d < 2 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
			g = d
			h = H
			e = o
			for {
				if 0 < h {
					i = 2
					q = p + (e^-1)<<(uint(i)%32)
					I = *(*int32)(unsafe.Add(a, uint32(q+g<<(uint(i)%32))))
					J = *(*int32)(unsafe.Add(a, uint32(p+e<<(uint(i)%32))))
					r = 0
					b = r
					s = r
					for {
						t = b + J
						K = *(*int32)(unsafe.Add(a, uint32(t)))
						L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						N = *(*int32)(unsafe.Add(a, uint32(q+L<<2)))
						O = *(*int32)(unsafe.Add(a, uint32(N+b)))
						*(*int32)(unsafe.Add(a, uint32(t))) = O
						*(*int32)(unsafe.Add(a, uint32(b+I))) = K
						u = s + 1
						v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if u < v {
							b = b + 4
							s = u
							continue
						}
						break
						break
					}
					P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					j = P
					w = v
				} else {
					j = g
					w = h
				}
				x = e + 1
				Q = base.I32_div_s(j, int32(2))
				if x < Q {
					g = j
					h = w
					e = x
					continue
				}
				break
				break
			}
		}
	} else {
		if d < 2 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			y = d
			k = R
			f = o
			for {
				if 0 < k {
					z = (f ^ -1) << 2
					c = 0
					for {
						A = *(*int32)(unsafe.Add(a, uint32(l0)))
						l = 2
						S = *(*int32)(unsafe.Add(a, uint32(A+f<<(uint(l)%32))))
						B = S + c
						T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
						U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						V = *(*int32)(unsafe.Add(a, uint32(A+U<<(uint(l)%32)+z)))
						W = int32(*(*uint8)(unsafe.Add(a, uint32(V+c))))
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(W)
						X = *(*int32)(unsafe.Add(a, uint32(l0)))
						Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<(uint(l)%32)+z)))
						*(*uint8)(unsafe.Add(a, uint32(Z+c))) = uint8(T)
						C = c + 1
						D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if C < D {
							c = C
							continue
						}
						break
						break
					}
					aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					n = aa
					E = D
				} else {
					n = y
					E = k
				}
				F = f + 1
				ab = base.I32_div_s(n, int32(2))
				if F < ab {
					y = n
					k = E
					f = F
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn2107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, u, v, w, x, y, b, z, i, A, B, j, d, f, k int32
	var C, l, n, g, D, E, F, o, p, G, q, H, I, r, h, e int32
	var s int64
	c = 0
	t = Fn2084(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = c
		goto b
	}
	v = Fn2084(m, 4, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		e = c
		goto b
	}
	x = Fn2084(m, 4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = c
		goto b
	}
	b = Fn9497(m, 7300)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	base.MemoryFill(m, b, int32(0), int32(7300))
	i = Fn9497(m, l1<<2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	if i == 0 {
		goto c
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = s
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = s
	if j < l1 {
		goto d
	}
e:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 412316860512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l1 - h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = l0 - h
	e = b
b:
	return e
a:
	return 0
c:
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
d:
	d = 0
	f = c
f:
	k = Fn9498(m, l0, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l+d))) = k
	if k == 0 {
		goto g
	}
	r = f + 1
	if l1 != r {
		d = d + 4
		f = r
		goto f
	}
	goto e
g:
	if d != 0 {
		goto h
	}
	q = l
i:
	Fn9438(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
h:
	n = f + 1
	g = d - 4
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 1
	p = n - o
	if o < p {
		n = p
		g = g - 4
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	q = G
	goto i
}
func Fn2493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, F, G, H, I, q, J, c, K, d, b, L, N, e, O, r int32
	var P, l, n, s, t, u, f, v, g, w, Q, o, R, S, T, h int32
	var p, x, U, y, V, W, X, i, j, z, A, Y, B, Z, C, aa int32
	var D, ab, E, ac, ad, ae, af int32
	k = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < k {
		goto f
	}
	Fn2371(m, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto g
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[38]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto h
	}
	o = b
i:
	if o == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	af = m.G0
	m.G0 = af + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	q = 2
	Fn9524(m, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
c:
	h = l0 - -64
	p = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 8 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = X
	j = k
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z - 32
	Fn2371(m, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = z - 24
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z == 0 {
		goto l
	}
	D = Fn2559(m, i, j, A, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	m.T0[ad].(func(*base.Module, int32, int32))(m, E, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto n
	}
	u = e
o:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == b)
	if f == b {
		g = v
		goto e
	}
	if f != 0 {
		u = f
		goto o
	}
	g = v
e:
	w = g
p:
	if w != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	o = Q
	goto i
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = P
	n = r - 1
r:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(s == b)
	if s == b {
		g = t
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	g = t
	goto e
q:
	w = 0
	goto p
j:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	switch x - 1 {
	case 0:
		i = p
		j = k
		goto d
	default:
	case 5:
		goto s
	}
	y = Fn9542(m, h, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		i = p
		j = y
		goto d
	}
	Fn9525(m, 9, 2, 0, 35, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
	j = U
	goto d
l:
	C = 0
	Fn11869(m, C, 8597651, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, B, c, C, k, l, D, h, E, F, n, o, G, p, q, r int32
	var s, H, d, t, i, I, J, u, K, L, N, e, j, O, P, v int32
	var w, Q, x, y, R, S, T, z, b, U, A, V, f, W, X, Y int32
	var Z, aa int32
	g = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	Fn2371(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if o != 0 {
		d = o
		goto d
	}
	p = 9
	q = h
	r = 4
	s = n
h:
	Fn9525(m, p, s, 0, r, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = t - 32
	Fn2371(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t-24)))
	if J == 0 {
		goto i
	}
	if k == 1 {
		goto j
	}
	e = l0 - -64
	j = Fn11630(m, e, c+11)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if P == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == -1 {
		goto e
	}
	if uint32(j) <= uint32(A) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	l = 1
	Fn9524(m, l, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = l
	q = g
	r = g
	s = g
	goto h
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F
	goto d
i:
	u = 0
	Fn11869(m, u, 8597651, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2507(m, i, d+16, L, 0, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 10 {
		goto l
	}
	x = e
	y = v
m:
	switch y&255 - 2 {
	case 0:
		goto n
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
	case 7:
		goto u
	case 8, 9, 13, 15:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 14:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	default:
		z = 8710061
	}
C:
	b = z
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9532(m, 2, 8678729, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
A:
	z = 8704188
	goto C
o:
	b = 8779819
	goto a
n:
	b = 8799752
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b = 8493834
	goto a
z:
	b = 8894789
	goto a
y:
	b = 8890053
	goto a
s:
	b = 8414624
	goto a
x:
	b = 8837936
	goto a
w:
	b = 8838188
	goto a
u:
	b = 8868385
	goto a
r:
	b = 8757634
	goto a
q:
	b = 8493975
	goto a
p:
	b = 8459706
	goto a
t:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	y = Q
	goto m
e:
	Fn2507(m, i, d+16, A, c+12, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if W != 0 {
		goto D
	}
	Fn11797(m, f+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	goto c
D:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9634(m, f, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, b, s, t, g, u, h, v, d, w, x, i, j, y, k int32
	var l, n, o, z, e, A, B, C, D, E, F, G, H, I, J, p int32
	var K, L, N, O, P, q, f, Q, R, S, T int32
	_, _, _ = B, Q, S
	c = 0
	r = m.G0
	b = r - 144
	m.G0 = b
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	Fn2371(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto f
	}
	i = 1
	j = Fn9542(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = d
	l = i
	n = 9
	o = 4
g:
	Fn9525(m, n, l, 0, o, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	S = Fn26647(m, b+80)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = Fn2390(m, b+80, e+16, A, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[39])) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < E {
		goto h
	}
	Fn23135(m, b+12, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[39])) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < I {
		goto i
	}
	p = Fn2391(m, b+12, b+76)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[39])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < N {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if P&64 != 0 {
		goto k
	}
	q = 262
l:
	f = q
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	Q = Fn26647(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
e:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = c
	l = c
	n = g
	o = 0
	goto g
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	goto b
h:
	Fn2372(m, 0, 8757315)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	Fn2372(m, 0, 8642773)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 2
	goto d
j:
	Fn2372(m, 0, 9163862)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 2
	goto d
k:
	q = 6
	goto l
}
func Fn2576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, u, j, v, k, w, f, x, y, l, n, z, o, p int32
	var q, r, A, g, B, h, C, D, E, F, c, G, H, I, J, d int32
	var K, s, L, i, N, O int32
	_ = N
	e = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	Fn2371(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != j {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	l = 1
	n = Fn9542(m, f, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto b
	}
	o = f
	p = l
	q = 9
	r = 4
f:
	Fn9525(m, q, p, 0, r, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = b + 80
	return
a:
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	C = Fn2390(m, b+8, g+16, B, b+72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto h
	}
	c = Fn24709(m, b+8, b+77, 3, b+72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, _consts[39])) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < I {
		goto i
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(L)
	i = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	N = Fn26647(m, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = e
	p = e
	q = j
	r = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2376(m, E, 9173265)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = h
	goto c
i:
	Fn2372(m, 0, 8672745)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = h
	goto c
j:
	base.MemoryCopy(m, s, b+77, c)
	goto k
}
func Fn2729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, b, D, j, E, k, F, f, G, l, n, H, I, o, p int32
	var q, r, J, K, s, L, g, t, N, u, v, O, P, h, Q, R int32
	var S, T, w, U, V, x, y, z, i, c, d, W, A, X, B, Y int32
	var Z int32
	_ = Y
	e = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	Fn2371(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != j {
		goto g
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 4 {
		goto h
	}
	n = 1
	H = Fn9548(m, f, b+44, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	o = f
	p = n
	q = 9
j:
	r = 0
	Fn9525(m, q, p, r, r, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	if 2 <= uint32(s) {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = g - 40
	Fn2371(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g-32)))
	if u == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = g - 36
	Fn25343(m, b+8, u, P, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[39])) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < S {
		goto m
	}
	w = b + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch U {
	case 0:
		z = 9355702
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = K
	goto c
g:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = e
	p = e
	q = j
	goto j
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	s = l
	goto c
k:
	Fn9533(m, 1, 9113280, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	v = 0
	Fn11869(m, v, 8586021, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	Y = Fn25523(m, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	Fn2379(m, t, 8923226)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = 2
	goto e
f:
	c = Fn27955(m, i)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+A))) = uint8(X)
	B = 262
	goto e
d:
	i = z
	goto f
n:
	z = b + 27
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(w)+28))
	x = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if x != 0 {
		goto r
	}
	y = 9355702
s:
	i = y
	goto f
r:
	y = x
	goto s
p:
	base.MemoryCopy(m, A, i, c)
	goto q
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, h, n, o, f, p, i, q, r, e, s, g, t, u, v int32
	var w, j, k, l, a int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if uint32(b) <= 223 {
		goto d
	}
	if uint32(b) <= 239 {
		goto e
	}
	e = 2097151
	if 244 < uint32(b) {
		a = e
		goto a
	}
	s = d + 3
	if uint32(l1) <= uint32(s) {
		a = e
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(c, uint32(d)+1)))
	switch b - 240 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
	if -65 < g {
		a = e
		goto a
	}
b:
	t = int32(*(*int8)(unsafe.Add(c, uint32(d)+2)))
	if -65 < t {
		a = e
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(c, uint32(s))))
	if -65 < u {
		a = e
		goto a
	}
	v = 6
	w = 63
	j = u
	k = 4
	l = (b<<(uint(v)%32)&448|g&w)<<12 | t&w<<(uint(v)%32)
c:
	*(*int32)(unsafe.Add(c, uint32(l0))) = k + d
	a = l | j&63
a:
	return a
d:
	h = 2097151
	if uint32(b) < 194 {
		a = h
		goto a
	}
	n = d + 1
	if uint32(l1) <= uint32(n) {
		a = h
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(c, uint32(n))))
	if -65 < o {
		a = h
		goto a
	}
	j = o
	k = 2
	l = b << 6 & 1984
	goto c
e:
	f = 2097151
	p = d + 2
	if uint32(l1) <= uint32(p) {
		a = f
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(c, uint32(d)+1)))
	if b == 224 {
		goto h
	}
	if -65 < i {
		a = f
		goto a
	}
i:
	q = int32(*(*int8)(unsafe.Add(c, uint32(p))))
	if -65 < q {
		a = f
		goto a
	}
	r = 6
	j = q
	k = 3
	l = (b<<(uint(r)%32)&960 | i&63) << (uint(r) % 32)
	goto c
h:
	if 224 <= uint32((i - -64)&255) {
		goto i
	}
	a = f
	goto a
g:
	if g <= -113 {
		goto b
	}
	a = e
	goto a
f:
	if 208 <= uint32((g - -64)&255) {
		goto b
	}
	a = e
	goto a
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, x, j, y, e, z, c, A, B, k, C, D, f, l, n, g int32
	var T, U, E, F, G, V, d, W, X, H, I, o, p, b, q, Y int32
	var r, J, Z, K, L, aa, s, t, ab, N, u, O, ac, P, ad, h int32
	var Q, R, ae, v, af, S, ag, i int32
	w = 0
	if l3 != 0 {
		i = l3
		goto b
	}
	x = l0 + l1<<2
	if l1 != 0 {
		goto g
	}
	k = w
h:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[40])))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	if uint32(C) < uint32(D+k+2) {
		goto i
	}
	I = D
j:
	if l1 != 0 {
		goto k
	}
	v = I
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = v + 1
	af = 46
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	S = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(S)
	i = S
b:
	return i
g:
	j = l0
	y = w
m:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(e) < 128 {
		c = 1
		goto c
	}
	if uint32(e) < 2048 {
		c = 2
		goto c
	}
	if uint32(e) < 65536 {
		c = 3
		goto c
	}
	if uint32(e) < 1114112 {
		goto n
	}
	z = 0
o:
	c = z
c:
	if c == 0 {
		goto p
	}
	A = c + y
	B = j + 4
	if uint32(B) < uint32(x) {
		j = B
		y = A
		goto m
	}
	k = A
	goto h
n:
	z = 4
	goto o
p:
	return 12
i:
	f = 2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42])))
	n = k + (C-l)<<(uint(f)%32) + f
	if l2 == l {
		goto q
	}
	G = Fn3530(m, l, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if G == 0 {
		i = f
		goto b
	}
	d = G
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[40]))) = d + n
	W = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42]))) = d
	X = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	H = d + (X - W)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = H
	I = H
	goto j
q:
	g = Fn3529(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if g == 0 {
		i = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42])))
	F = U - E
	if F == 0 {
		d = g
		goto f
	}
	base.MemoryCopy(m, g, E, F)
	d = g
	goto f
e:
	return 0
k:
	o = l0
r:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[40])))
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) <= 127 {
		goto s
	}
	if uint32(b) <= 2047 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114111 < uint32(b) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	if uint32(p) < uint32(s+4) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = s + t
	ab = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ab)
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = N + t
	u = 63
	O = 128
	ac = int32(uint32(b)>>12)&u | O
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ac)
	P = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = P + t
	ad = int32(uint32(b)>>6)&u | O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ad)
	h = b&u | -128
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = Q + 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(h)
a:
	R = o + 4
	if uint32(R) < uint32(x) {
		o = R
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	v = ae
	goto l
s:
	h = b
	goto d
t:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	if uint32(p) < uint32(q+2) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = q + 1
	Y = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Y)
	h = b&63 | -128
	goto d
u:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	if uint32(p) < uint32(r+3) {
		goto a
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = r + J
	Z = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41]))) = K + J
	L = 63
	aa = int32(uint32(b)>>6)&L | 128
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aa)
	h = b&L | -128
	goto d
	goto a
}
func Fn3560(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 0
	if uint32(l0-160) <= 2096991 {
		goto c
	}
	c = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&c)+uint32(_consts[43]))))
	a = base.B2i32(d != c)
a:
	return a
c:
	if 1114111 < uint32(l0) {
		a = b
		goto a
	}
	if l0&2095104 == 55296 {
		a = b
		goto a
	}
	if uint32(l0-64976) < 32 {
		a = b
		goto a
	}
	if l0 <= 589821 {
		goto d
	}
	if l0 <= 851965 {
		goto e
	}
	if l0 <= 983037 {
		goto f
	}
	if uint32(l0-983038) < 2 {
		a = b
		goto a
	}
	if uint32(l0-1048574) < 2 {
		a = b
		goto a
	}
	if uint32(l0-1114110) < 2 {
		a = b
		goto a
	}
b:
	return 1
d:
	if l0 <= 327677 {
		goto g
	}
	if l0 <= 458749 {
		goto h
	}
	if uint32(l0-458750) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-524286) {
		goto b
	}
	a = b
	goto a
g:
	if l0 <= 196605 {
		goto i
	}
	if uint32(l0-196606) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-262142) {
		goto b
	}
	a = b
	goto a
i:
	if uint32(l0-65534) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-131070) {
		goto b
	}
	a = b
	goto a
h:
	if uint32(l0-327678) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-393214) {
		goto b
	}
	a = b
	goto a
e:
	if l0 <= 720893 {
		goto j
	}
	if uint32(l0-720894) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-786430) {
		goto b
	}
	a = b
	goto a
j:
	if uint32(l0-589822) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-655358) {
		goto b
	}
	a = b
	goto a
f:
	if uint32(l0-851966) < 2 {
		a = b
		goto a
	}
	if 2 <= uint32(l0-917502) {
		goto b
	}
	a = b
	goto a
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, b, q, f, r, g, h, i, s, t, u, v, w, x, y int32
	var z, A, j, B, C, c, D, k, E, F, G, H, I, l, J, n int32
	var K, L, d int32
	var N, o, O, P, Q, R, S int64
	_, _ = t, x
	e = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(e)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if q != 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
	f = 0
e:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	if l1 != 0 {
		goto f
	}
	h = b + 3
g:
	i = Fn3557(m, 25632212, l0, g, h, f, 12, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 25632208 {
		goto c
	}
	t = 25632220
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	v = Fn2986(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = v
	x = 25632224
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	z = Fn3539(m, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = z
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	if j == 0 {
		goto c
	}
	B = Fn3532(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = B
c:
	c = l0 + 12
	if i != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto i
	}
	l = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 1
	if uint32(n) < uint32(J-n) {
		d = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, b+24|4, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 48
	return d
d:
	f = l2
	goto e
f:
	h = l1
	goto g
a:
	return 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 1
	if uint32(D-k) <= uint32(k) {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	d = i
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+16, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	d = 0
	goto b
}
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, n, o, j, f, u, g, e, d, v, h, w, p, k, x int32
	var y, z, l, q, A, r, B, C, c, i, s, D, E int32
	var F int64
	t = m.G0
	b = t - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	F = *(*int64)(unsafe.Add(a, _consts[47]))
	n = l1 - l2
	if uint32(l3) < uint32(n) {
		goto d
	}
	o = n
e:
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	j = 0
g:
	f = Fn9485(m, j+17)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(F, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = f + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + j
	if l1 == 0 {
		c = f
		i = g
		goto b
	}
	if l3 == 0 {
		c = f
		i = g
		goto b
	}
	e = l2
	d = l3
h:
	v = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	h = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+556, b+552, b+32, 128, b+28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if uint32(h) <= uint32(e) {
		goto i
	}
	p = h - e
	if uint32(p) < uint32(d) {
		goto j
	}
	k = d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+552))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, b+32+e<<2, k, b, base.B2i32(x == 0)|base.B2i32(uint32(d) <= uint32(h)))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = d - k
	q = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if l != 0 {
		goto m
	}
	r = 0
n:
	if r != 0 {
		e = q
		d = l
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B
	i = C
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - c - 16
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(s)
	if l4 != 22730240 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E | 512
c:
	m.G0 = b + 560
	return c
d:
	o = l3
	goto e
f:
	j = o
	goto g
a:
	return 0
i:
	l = d
	q = e - h
	goto l
j:
	k = p
	goto k
m:
	r = A
	goto n
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, O, b, y, h, i, j, z, P, k, Q, e, l, n, o, A int32
	var c, R, S, T, U, B, V, W, X, C, Y, D, Z, E, F, f int32
	var aa, ab, G, p, q, H, I, r, s, t, J, K, u, v, L, ac int32
	var w, g, N, ad, ae, af, ag, x int32
	d = 0
	O = m.G0
	b = O - 544
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if y != 0 {
		goto h
	}
	w = d
	g = d
	N = d
i:
	if w|g == 0 {
		goto j
	}
	af = Fn3632(m, l0, g, N-(w+g), l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	x = af
e:
	m.G0 = b + 544
	return x
h:
	h = l4
	i = d
	j = d
	z = d
k:
	P = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	k = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+540, b+12, b+16, 128, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if k != 0 {
		goto l
	}
	K = h
	u = i
	v = j
m:
	L = z + k
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		h = K
		i = u
		j = v
		z = L
		goto k
	}
	w = u
	g = v
	N = L
	goto i
d:
	return 0
l:
	e = h
	l = i
	n = j
	o = b + 16
	A = k
n:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto o
	}
	B = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V&4 != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D+(Z|c)<<2)))
	if E == -1 {
		p = B
		goto c
	}
	F = E
q:
	f = F + D
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aa != c {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ab != 0 {
		goto f
	}
	q = f
g:
	if q == 0 {
		goto a
	}
b:
	H = 1
	r = e
	s = l + int32(uint32(e)>>(uint(H)%32))
	t = n + e&H
r:
	J = A - 1
	if J != 0 {
		e = r
		l = s
		n = t
		o = o + 4
		A = J
		goto n
	}
	K = r
	u = s
	v = t
	goto m
a:
	if e&2 != 0 {
		goto s
	}
	I = l
t:
	r = e & -2
	s = I
	t = n
	goto r
o:
	if l3 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == R {
		goto b
	}
	if l3 == 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == S {
		goto b
	}
	if l3 == 2 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c == T {
		goto b
	}
	if l3 == 3 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == U {
		goto b
	}
	goto a
c:
	q = p
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c) < uint32(W) {
		goto u
	}
v:
	q = 0
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = X + c<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if Y != 0 {
		p = C
		goto c
	}
	goto v
w:
	p = B
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != -1 {
		F = G
		goto q
	}
	goto w
s:
	I = 0
	goto t
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ad&64 != 0 {
		x = l0
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae + 1
	x = l0
	goto e
}
func Fn3704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, g, h, i, n, o, p, q, b, r, s, t, e, u int32
	var f, v, w, x, y, z, A, B, C, D, E, F, G, c, j, H int32
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto e
	}
	g = l0 - 9
	if int32(1)<<(uint(g)%32)&8388627 != 0 {
		goto f
	}
	h = 0
g:
	if h != 0 {
		c = d
		goto a
	}
	if l0 == 61 {
		c = d
		goto a
	}
	i = l0 - 65
	if uint32(i) < 26 {
		b = i
		goto b
	}
	if uint32(l0-97) <= 25 {
		goto h
	}
	if uint32(l0-48) <= 9 {
		goto i
	}
	switch l0 - 43 {
	case 0:
		b = 62
		goto b
	default:
	case 4:
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, -1, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	j = p >> 31
k:
	H = m.G0
	m.G0 = H + 32
	return j
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = c
	goto k
f:
	h = base.B2i32(uint32(g) <= 23)
	goto g
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch r {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	e = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = u | b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>16)&255, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x < 0 {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>8)&255, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f&255, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F < 0 {
		c = e
		goto a
	}
d:
	c = 0
	goto a
h:
	b = l0 - 71
	goto b
i:
	b = l0 + 4
	goto b
j:
	b = 63
	goto b
c:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t | b<<6
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s | b<<12
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b << 18
	goto d
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[50]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[51]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn3931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, r, b, e, k, l, n, f, d, g, s, h, o, t, u, v int32
	var w, x, y, z, A, B, C, c, i, p, q, D, E int32
	j = 0
	r = m.G0
	b = r - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l3 == 22054912 {
		goto e
	}
	if l3 == 22722512 {
		goto f
	}
	e = 22736484
	if l2 == 22722512 {
		goto g
	}
	k = l3
h:
	if l2 == 22054912 {
		goto i
	}
	l = k
j:
	if l2 == 22736352 {
		goto k
	}
	n = l
l:
	f = l2
	d = n
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = Fn9485(m, l1+17)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = g + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + h
	if l1 != 0 {
		goto c
	}
	c = g
	i = h
	p = j
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - c - 16
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	if d != 22730240 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 4 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E | 512
d:
	m.G0 = b + 560
	return c
e:
	f = 22736484
	d = l3
	goto b
f:
	f = 22736484
	d = l3
	goto b
g:
	k = e
	goto h
i:
	l = e
	goto j
k:
	n = e
	goto l
a:
	return 0
c:
	o = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(f)+32))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+556, b+552, o, 128, b+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, o, u, b, base.B2i32(w == 0))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = C
	i = A
	p = B
	goto m
}
func Fn3988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, p, q, r, g, s, t, u, e, f, v, w, x, y, z int32
	var A, B, d, h, C, D, E, i, F, G, H, I, J, K, j, L int32
	var N, O, P, Q, k, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, o int32
	c = m.G0
	b = c + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if q == 8 {
		goto d
	}
	g = 0
e:
	s = Fn9561(m, p, g, 9067766, c+-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if J&1 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+76))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn4094(m, T, Y, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if H != 0 {
		goto i
	}
	o = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 8914978, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	o = 2
	goto j
}
func Fn4015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, g, q, r, s, e, f, t, u, v, w, x int32
	var y, z, d, h, A, B, C, D, E, F, G, i, H, I, J, K int32
	var j, L, N, O, P, k, Q, R, S, T, l, U, V, W, X, Y int32
	var Z, aa, ab int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -12
	if o == 8 {
		goto d
	}
	g = 0
e:
	q = Fn9561(m, n, g, 8556645, c+-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, h, A, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if G&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4094(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, p, d, q, r, g, s, h, e, t, u, v, i, w int32
	var j, f, b, k, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	var l, U, V int64
	_, _, _, _, _, _, _, _, _, _, _ = q, x, z, B, D, F, H, J, L, O, Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	if o < l0 {
		goto c
	}
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 1000000000
	q = Fn27713(m, 0, l, d+8)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = base.I64_div_u_s(U, l)
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	r = Fn27786(m, c+8, 25709692)
	a = m.M
	g = Fn27780(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(h)
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	if e == h {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		goto d
	}
	u = Fn27948(m, e, 8581761)
	a = m.M
	if u != 0 {
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	b = v
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = Fn27900(m, b, 9297475, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch l0 {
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
	default:
	}
b:
	J = Fn27967(m, b, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn27903(m, 10, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn27888(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Q = Fn27885(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	switch l0 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	m.G0 = c + 16
	return
a:
	return
e:
	i = Fn27895(m, e, 9004428)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	if i != 0 {
		goto n
	}
	f = j
o:
	b = f
	k = base.B2i32(f == j)
	goto f
n:
	f = i
	goto o
k:
	H = Fn27911(m, 9292235, 6, 1, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	F = Fn27911(m, 9292966, 8, 1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = Fn27911(m, 9292372, 8, 1, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	B = Fn27911(m, 9291265, 6, 1, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	z = Fn27911(m, 9291259, 12, 1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn27763(m, -2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11853(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, u, k, l, v, w, n, x, y, o, b, z, c, d, A, e int32
	var f, g, p, q, r, h, s, i, B, C, t int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	l = j
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	n = w ^ l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = base.I32_rem_u_s(n, x)
	o = *(*int32)(unsafe.Add(a, uint32(v+y<<2)))
	if o != 0 {
		goto e
	}
f:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = Fn11766(m, l1+16, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = k
	goto d
e:
	b = o
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != c {
		goto h
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B != 1 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	return C
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		b = t
		goto g
	}
	goto f
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != A {
		goto a
	}
	e = 0
	if d == e {
		i = e
		goto b
	}
	f = c + 16
	g = l1 + 16
	p = d
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == r {
		goto l
	}
	i = q - r
b:
	if i != 0 {
		goto a
	}
	goto i
l:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto k
	}
	i = e
	goto b
j:
	return b
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, D, E, i, j, F, G, d, k, H, g, I, J, l, n int32
	var K, o, p, L, N, O, q, b, P, r, s, Q, t, u, v, R int32
	var S, w, x, h, y, z, A, B, T, U, V, W, C, e int32
	f = m.G0
	c = f + -64
	m.G0 = c
	if l3 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D != 0 {
		goto d
	}
	Fn9538(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = c - -64
	return e
d:
	i = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = i
	base.MemoryFill(m, l1, i, int32(128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		e = 1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = G
	k = j
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if H == 0 {
		goto e
	}
	g = Fn11630(m, d, f+-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	if J == 1 {
		goto g
	}
	r = 0
	s = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	if base.B2i32(r < g)&base.B2i32(g < s) == r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	if uint32(g-1025) <= 4294966271 {
		goto i
	}
	t = 1
	u = g - t
	v = l1 + int32(uint32(u)>>3)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(int64(R) | int64(t<<(uint(u&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(S)
	w = 0
j:
	if w == 0 {
		goto e
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[61])) = h
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	if y == x {
		goto k
	}
	A = y
l:
	if uint32(h) <= 76 {
		goto m
	}
	B = 0
n:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[63]))))
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	V = Fn27816(m, T+24457136, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8924(m, 0, 2, 8580213, f+-48)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		e = x
		goto b
	}
c:
	return 0
o:
	e = 1
	goto b
e:
	C = k - 1
	if C != 0 {
		d = d + (F<<1&8 ^ 24)
		k = C
		goto f
	}
	goto o
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto p
	}
	o = d
	p = l
q:
	switch p&255 - 2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8, 9, 13, 15:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 14:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	default:
		q = 8710061
	}
G:
	b = q
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9532(m, l2, 8678175, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	e = 0
	goto b
E:
	q = 8704188
	goto G
s:
	b = 8779819
	goto a
r:
	b = 8799752
	goto a
z:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b = 8493834
	goto a
D:
	b = 8894789
	goto a
C:
	b = 8890053
	goto a
w:
	b = 8414624
	goto a
B:
	b = 8837936
	goto a
A:
	b = 8838188
	goto a
y:
	b = 8868385
	goto a
v:
	b = 8757634
	goto a
u:
	b = 8493975
	goto a
t:
	b = 8459706
	goto a
x:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = O + 16
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = K
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s - 1
	Fn9533(m, l2, 8957771, f+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	e = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[59])) = 28
	w = -1
	goto j
k:
	z = 25709480
	*(*int32)(unsafe.Add(a, _consts[62])) = z
	A = z
	goto l
m:
	B = h
	goto n
}
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, d, f, g, w, x, y, z, A, B, C, h, D, E, F int32
	var G, H, I, J, K, L, N, O, l, e, n, i, j, P, o, Q int32
	var p, R, S, T, k, U, q, r, s, V, t, u, W, c int32
	var X int64
	v = m.G0
	b = v - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if g != 0 {
		goto e
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)+36))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+8, h, b+15)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 1 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if I != 1 {
		c = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if J == 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O == 0 {
		goto i
	}
	l = 0
	e = l
	n = l
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	j = i + e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if P == 0 {
		k = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		k = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+40))
	k = T
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = U + e
	X = *(*int64)(unsafe.Add(a, uint32(q)))
	r = k + e
	s = 8
	V = *(*int32)(unsafe.Add(a, uint32(q+s)))
	*(*int32)(unsafe.Add(a, uint32(r+s))) = V
	*(*int64)(unsafe.Add(a, uint32(r))) = X
	t = 1
	u = n + t
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(u) < uint32(W) {
		e = e + 16
		n = u
		goto j
	}
	c = t
a:
	m.G0 = b + 16
	return c
d:
	c = 0
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, g, b+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 1 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, B, l0, 8975526, 562)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = 0
		goto a
	}
b:
	return 0
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if A&1 != 0 {
		c = 1
		goto a
	}
	goto l
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, G, l0, 8975526, 571)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = h
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = Fn9493(m, K, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	goto h
i:
	c = 1
	goto a
}
func Fn4584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, A, o, B, C, d, b, p, q, r, D, s, g, e int32
	var E, F, t, G, h, u, i, v, f, H, w, I, x, J, j, y int32
	var z, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	c = Fn9488(m, 4, n, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		k = c
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = C
	b = l
	p = o
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch q {
	case 0:
		y = b
		goto e
	default:
		s = q
		g = d
	case 10:
		goto g
	}
h:
	switch s&255 - 1 {
	case 0:
		j = 0
		goto c
	default:
	case 5:
		goto i
	}
	t = Fn11641(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
l:
	Fn9438(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
d:
	return k
a:
	return 0
m:
	k = c
	goto d
e:
	z = p - 1
	if z != 0 {
		d = d + (B<<1&8 ^ 24)
		b = y
		p = z
		goto f
	}
	goto m
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = D
	g = r + 8
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(c+b<<2))) = j
	y = b + 1
	goto e
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 == 0 {
		goto n
	}
o:
	j = e + 16
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto o
j:
	j = t + 16
	goto c
k:
	h = c
	u = b
p:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if v&64 != 0 {
		goto b
	}
	f = i - 16
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	w = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto b
	}
	if v&128 != 0 {
		goto q
	}
	Fn9438(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	x = u - 1
	if x != 0 {
		h = h + 4
		u = x
		goto p
	}
	goto l
q:
	Fn27978(m, f)
	a = m.M
	goto b
}
func Fn4684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, p, J, c, K, d, b, L, N, e, O, q, P, h, i, r int32
	var s, t, f, u, g, v, Q, j, R, S, T, k, U, w, x, V int32
	var W, l, y, z, A, X, B, C, D, Y, Z, aa, E, F, G, ab int32
	var n, ac, ad, H, ae, af, ag, o, ah int32
	_ = af
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto e
	}
	j = b
f:
	if j == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9525(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
d:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
b:
	k = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 6 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = W
i:
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = l + y
	X = Fn27955(m, A)
	a = m.M
	if z == X {
		goto j
	}
	B = 2
	C = y
	D = 9
k:
	Fn9525(m, D, B, 0, C, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
e:
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto l
	}
	t = e
m:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto m
	}
	g = u
c:
	v = g
n:
	if v != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	j = Q
	goto f
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = P
	i = q - 1
p:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto c
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto p
	}
	g = s
	goto c
o:
	v = 0
	goto n
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
j:
	if z == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aa - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto r
	}
	n = Fn27104(m, F, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+28))
	H = ad
t:
	if H != 1 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	af = Fn9569(m, l1, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(o-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(o-12))) = n
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(o-16))) = ah
	return
h:
	w = 2
	x = Fn9542(m, k, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto i
	}
	B = w
	C = 16
	D = 9
	goto k
q:
	Fn9538(m, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
r:
	G = 0
	Fn11869(m, G, 8915501, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
s:
	H = 7
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn4761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, d, l, n, c, e, o, f, p, q, r, s, t int32
	var g, u, v, w, x, h, y, z, A, B, C, D, E, F, G, H int32
	_ = p
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = d - n
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	f = 0
	p = Fn10001(m, o, f, 8490495, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+196))
	v = *(*int32)(unsafe.Add(a, uint32(g)+192))
	Fn9578(m, l1, 8740220, 4, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(x)+188))
	switch h - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	F = Fn11845(m, 0, 9228822, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9576(m, l1, 8808295, 9, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	Fn9577(m, l1, 8808295, 9, 9192869)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9577(m, l1, 8808295, 9, 9168691)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
j:
	Fn9577(m, l1, 8808295, 9, 9078291)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	Fn9577(m, l1, 8808295, 9, 9193224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	Fn9577(m, l1, 8808295, 9, 9171529)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	Fn9577(m, l1, 8808295, 9, 9205303)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	Fn9577(m, l1, 8808295, 9, 9175069)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4975(m *base.Module, l0 int32) int64 {
	a := m.M
	var b6, b, B, b7, ag, b8, o, b9, ca, d, ah, C, aL, ai, aM, cb int32
	var D, p, aN, E, aO, aP, aQ, aj, aR, e, ak, F, aS, al, aT, cc int32
	var G, q, aU, H, aV, aW, aX, am, aY, f, an, I, aZ, ao, a0, cd int32
	var J, r, a1, K, a2, a3, a4, ap, a5, g, aq, L, a6, ar, a7, ce int32
	var N, s, a8, O, a9, ba, bb, as, bc, c, at, P, bd, au, be, cf int32
	var Q, t, bf, R, bg, bh, bi, av, bj, aw, cg, u, ch, ci, h, ax int32
	var S, bk, ay, bl, cj, T, v, bm, U, bn, bo, bp, az, bq, br, ck int32
	var i, n, aA, bs, bt, cl, V, w, bu, W, bv, bw, bx, aB, by, cm int32
	var cn, j, X, bz, aC, bA, co, Y, x, bB, Z, bC, bD, bE, aD, bF int32
	var aE, cp, y, cq, cr, k, aF, aa, bG, aG, bH, cs, ab, z, bI, ac int32
	var bJ, bK, bL, aH, bM, ct, l, aI, ad, bN, aJ, bO, cu, ae, A, bP int32
	var af, bQ, bR, bS, aK, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, cv int64
	_, _, _ = b9, ch, cq
	b6 = m.G0
	b = b6 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	B = b + 96
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(B))) = -1167088121787636991
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = b + 80
	b8 = m.G0
	o = b8 - 16
	m.G0 = o
	if ag != 0 {
		goto a
	}
b:
	m.G0 = o + 16
	d = b + 96
	ah = b + 80
	C = 16
	aL = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = ai + 128
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb + base.B2i32(uint32(aM) < uint32(ai)) + aL
	D = int32(uint32(ai)>>3) & 63
	p = 64 - D
	if uint32(p) <= uint32(C) {
		goto c
	}
	aQ = D
	aj = aL
d:
	aR = C - aj
	if aR != 0 {
		goto e
	}
f:
	if b7 == 0 {
		goto g
	}
	l = b + 96
	aI = l0 + 1
	ad = 20
	bN = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = aJ + 160
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bO
	cu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cu + base.B2i32(uint32(bO) < uint32(aJ)) + bN
	ae = int32(uint32(aJ)>>3) & 63
	A = 64 - ae
	if uint32(A) <= uint32(ad) {
		goto h
	}
	bS = ae
	aK = bN
i:
	bT = ad - aK
	if bT != 0 {
		goto j
	}
k:
	bU = l0
l:
	bV = 1
	Fn7772(m, bU+bV, b+96)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bV)
	cv = *(*int64)(unsafe.Add(a, uint32(bW)+1))
	m.G0 = b + 192
	return cv
a:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	b9 = Fn27713(m, 0, 1000, o+8)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bY = 1000000000
	bZ = base.I64_div_u_s(bX, bY)
	*(*int64)(unsafe.Add(a, uint32(ag))) = bZ
	ca = base.I32_div_u_s(base.I32_wrap_i64(bX-bZ*bY), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(ca)
	goto b
c:
	aN = b + 124
	if p != 0 {
		goto m
	}
n:
	Fn7771(m, d, aN)
	a = m.M
	if uint32(D^127) < uint32(C) {
		goto o
	}
	aP = p
p:
	aQ = 0
	aj = aP
	goto d
m:
	base.MemoryCopy(m, aN+D, ah, p)
	goto n
o:
	E = p
q:
	Fn7771(m, d, ah+E)
	a = m.M
	aO = E - -64
	if uint32(E+127) < uint32(C) {
		E = aO
		goto q
	}
	aP = aO
	goto p
e:
	base.MemoryCopy(m, d+aQ+28, ah+aj, aR)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 42
	e = b + 96
	ak = b + 72
	F = 4
	aS = 0
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = al + 32
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aT
	cc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc + base.B2i32(uint32(aT) < uint32(al)) + aS
	G = int32(uint32(al)>>3) & 63
	q = 64 - G
	if uint32(q) <= uint32(F) {
		goto r
	}
	aX = G
	am = aS
s:
	aY = F - am
	if aY != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	f = b + 96
	an = b + 72
	I = 4
	aZ = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = ao + 32
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0
	cd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cd + base.B2i32(uint32(a0) < uint32(ao)) + aZ
	J = int32(uint32(ao)>>3) & 63
	r = 64 - J
	if uint32(r) <= uint32(I) {
		goto v
	}
	a4 = J
	ap = aZ
w:
	a5 = I - ap
	if a5 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 188
	g = b + 96
	aq = b + 76
	L = 4
	a6 = 0
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a7 = ar + 32
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a7
	ce = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ce + base.B2i32(uint32(a7) < uint32(ar)) + a6
	N = int32(uint32(ar)>>3) & 63
	s = 64 - N
	if uint32(s) <= uint32(L) {
		goto z
	}
	bb = N
	as = a6
A:
	bc = L - as
	if bc != 0 {
		goto B
	}
C:
	c = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	at = b + 76
	P = 4
	bd = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = au + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cf + base.B2i32(uint32(be) < uint32(au)) + bd
	Q = int32(uint32(au)>>3) & 63
	t = 64 - Q
	if uint32(t) <= uint32(P) {
		goto D
	}
	bi = Q
	av = bd
E:
	bj = P - av
	if bj != 0 {
		goto F
	}
G:
	aw = b + 80
	cg = m.G0
	u = cg - 16
	m.G0 = u
	if aw != 0 {
		goto H
	}
I:
	m.G0 = u + 16
	h = b + 96
	ax = b + 80
	S = 16
	bk = 0
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = ay + 128
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bl
	cj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cj + base.B2i32(uint32(bl) < uint32(ay)) + bk
	T = int32(uint32(ay)>>3) & 63
	v = 64 - T
	if uint32(v) <= uint32(S) {
		goto J
	}
	bp = T
	az = bk
K:
	bq = S - az
	if bq != 0 {
		goto L
	}
M:
	br = 0
	base.MemoryFill(m, b, br, int32(65))
	ck = Fn12061(m, b, 64)
	a = m.M
	if ck == br {
		goto N
	}
O:
	cm = Fn4936(m, b, 16, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto P
	}
	if cm == 0 {
		goto Q
	}
R:
	aE = b + 80
	cp = m.G0
	y = cp - 16
	m.G0 = y
	if aE != 0 {
		goto S
	}
T:
	m.G0 = y + 16
	k = b + 96
	aF = b + 80
	aa = 16
	bG = 0
	aG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bH = aG + 128
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bH
	cs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cs + base.B2i32(uint32(bH) < uint32(aG)) + bG
	ab = int32(uint32(aG)>>3) & 63
	z = 64 - ab
	if uint32(z) <= uint32(aa) {
		goto U
	}
	bL = ab
	aH = bG
V:
	bM = aa - aH
	if bM != 0 {
		goto W
	}
X:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bU = ct
	goto l
r:
	aU = b + 124
	if q != 0 {
		goto Y
	}
Z:
	Fn7771(m, e, aU)
	a = m.M
	if uint32(G^127) < uint32(F) {
		goto aa
	}
	aW = q
ab:
	aX = 0
	am = aW
	goto s
Y:
	base.MemoryCopy(m, aU+G, ak, q)
	goto Z
aa:
	H = q
ac:
	Fn7771(m, e, ak+H)
	a = m.M
	aV = H - -64
	if uint32(H+127) < uint32(F) {
		H = aV
		goto ac
	}
	aW = aV
	goto ab
t:
	base.MemoryCopy(m, e+aX+28, ak+am, aY)
	goto u
v:
	a1 = b + 124
	if r != 0 {
		goto ad
	}
ae:
	Fn7771(m, f, a1)
	a = m.M
	if uint32(J^127) < uint32(I) {
		goto af
	}
	a3 = r
ag:
	a4 = 0
	ap = a3
	goto w
ad:
	base.MemoryCopy(m, a1+J, an, r)
	goto ae
af:
	K = r
ah:
	Fn7771(m, f, an+K)
	a = m.M
	a2 = K - -64
	if uint32(K+127) < uint32(I) {
		K = a2
		goto ah
	}
	a3 = a2
	goto ag
x:
	base.MemoryCopy(m, f+a4+28, an+ap, a5)
	goto y
z:
	a8 = b + 124
	if s != 0 {
		goto ai
	}
aj:
	Fn7771(m, g, a8)
	a = m.M
	if uint32(N^127) < uint32(L) {
		goto ak
	}
	ba = s
al:
	bb = 0
	as = ba
	goto A
ai:
	base.MemoryCopy(m, a8+N, aq, s)
	goto aj
ak:
	O = s
am:
	Fn7771(m, g, aq+O)
	a = m.M
	a9 = O - -64
	if uint32(O+127) < uint32(L) {
		O = a9
		goto am
	}
	ba = a9
	goto al
B:
	base.MemoryCopy(m, g+bb+28, aq+as, bc)
	goto C
D:
	bf = b + 124
	if t != 0 {
		goto an
	}
ao:
	Fn7771(m, c, bf)
	a = m.M
	if uint32(Q^127) < uint32(P) {
		goto ap
	}
	bh = t
aq:
	bi = 0
	av = bh
	goto E
an:
	base.MemoryCopy(m, bf+Q, at, t)
	goto ao
ap:
	R = t
ar:
	Fn7771(m, c, at+R)
	a = m.M
	bg = R - -64
	if uint32(R+127) < uint32(P) {
		R = bg
		goto ar
	}
	bh = bg
	goto aq
F:
	base.MemoryCopy(m, c+bi+28, at+av, bj)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	ch = Fn27713(m, 0, 1000, u+8)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b1 = 1000000000
	b2 = base.I64_div_u_s(b0, b1)
	*(*int64)(unsafe.Add(a, uint32(aw))) = b2
	ci = base.I32_div_u_s(base.I32_wrap_i64(b0-b2*b1), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(ci)
	goto I
J:
	bm = b + 124
	if v != 0 {
		goto as
	}
at:
	Fn7771(m, h, bm)
	a = m.M
	if uint32(T^127) < uint32(S) {
		goto au
	}
	bo = v
av:
	bp = 0
	az = bo
	goto K
as:
	base.MemoryCopy(m, bm+T, ax, v)
	goto at
au:
	U = v
aw:
	Fn7771(m, h, ax+U)
	a = m.M
	bn = U - -64
	if uint32(U+127) < uint32(S) {
		U = bn
		goto aw
	}
	bo = bn
	goto av
L:
	base.MemoryCopy(m, h+bp+28, ax+az, bq)
	goto M
N:
	i = b + 96
	n = Fn27955(m, b)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bs = 3
	bt = aA + n<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bt
	cl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cl + base.B2i32(uint32(bt) < uint32(aA)) + int32(uint32(n)>>29)
	V = int32(uint32(aA)>>(uint(bs)%32)) & 63
	w = 64 - V
	if uint32(w) <= uint32(n) {
		goto ax
	}
	bx = V
	aB = 0
ay:
	by = n - aB
	if by != 0 {
		goto az
	}
aA:
	goto O
ax:
	bu = b + 124
	if w != 0 {
		goto aB
	}
aC:
	Fn7771(m, i, bu)
	a = m.M
	if uint32(V^127) < uint32(n) {
		goto aD
	}
	bw = w
aE:
	bx = 0
	aB = bw
	goto ay
aB:
	base.MemoryCopy(m, bu+V, b, w)
	goto aC
aD:
	W = w
aF:
	Fn7771(m, i, b+W)
	a = m.M
	bv = W - -64
	if uint32(W+127) < uint32(n) {
		W = bv
		goto aF
	}
	bw = bv
	goto aE
az:
	base.MemoryCopy(m, i+bx+28, b+aB, by)
	goto aA
P:
	return 0
Q:
	j = b + 96
	X = 16
	bz = 0
	aC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bA = aC + 128
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bA
	co = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = co + base.B2i32(uint32(bA) < uint32(aC)) + bz
	Y = int32(uint32(aC)>>3) & 63
	x = 64 - Y
	if uint32(x) <= uint32(X) {
		goto aG
	}
	bE = Y
	aD = bz
aH:
	bF = X - aD
	if bF != 0 {
		goto aI
	}
aJ:
	goto R
aG:
	bB = b + 124
	if x != 0 {
		goto aK
	}
aL:
	Fn7771(m, j, bB)
	a = m.M
	if uint32(Y^127) < uint32(X) {
		goto aM
	}
	bD = x
aN:
	bE = 0
	aD = bD
	goto aH
aK:
	base.MemoryCopy(m, bB+Y, b, x)
	goto aL
aM:
	Z = x
aO:
	Fn7771(m, j, b+Z)
	a = m.M
	bC = Z - -64
	if uint32(Z+127) < uint32(X) {
		Z = bC
		goto aO
	}
	bD = bC
	goto aN
aI:
	base.MemoryCopy(m, j+bE+28, b+aD, bF)
	goto aJ
S:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	cq = Fn27713(m, 0, 1000, y+8)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b4 = 1000000000
	b5 = base.I64_div_u_s(b3, b4)
	*(*int64)(unsafe.Add(a, uint32(aE))) = b5
	cr = base.I32_div_u_s(base.I32_wrap_i64(b3-b5*b4), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(cr)
	goto T
U:
	bI = b + 124
	if z != 0 {
		goto aP
	}
aQ:
	Fn7771(m, k, bI)
	a = m.M
	if uint32(ab^127) < uint32(aa) {
		goto aR
	}
	bK = z
aS:
	bL = 0
	aH = bK
	goto V
aP:
	base.MemoryCopy(m, bI+ab, aF, z)
	goto aQ
aR:
	ac = z
aT:
	Fn7771(m, k, aF+ac)
	a = m.M
	bJ = ac - -64
	if uint32(ac+127) < uint32(aa) {
		ac = bJ
		goto aT
	}
	bK = bJ
	goto aS
W:
	base.MemoryCopy(m, k+bL+28, aF+aH, bM)
	goto X
h:
	bP = b + 124
	if A != 0 {
		goto aU
	}
aV:
	Fn7771(m, l, bP)
	a = m.M
	if uint32(ae^127) < uint32(ad) {
		goto aW
	}
	bR = A
aX:
	bS = 0
	aK = bR
	goto i
aU:
	base.MemoryCopy(m, bP+ae, aI, A)
	goto aV
aW:
	af = A
aY:
	Fn7771(m, l, aI+af)
	a = m.M
	bQ = af - -64
	if uint32(af+127) < uint32(ad) {
		af = bQ
		goto aY
	}
	bR = bQ
	goto aX
j:
	base.MemoryCopy(m, l+bS+28, aI+aK, bT)
	goto k
}
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, W, X, f, w, Y, l, x, Z, aa, ab, ac, ad, ae, af int32
	var ag, n, g, ah, ai, h, aj, y, z, o, c, p, d, A, q, B int32
	var C, i, j, D, E, ak, al, am, an, ao, ap, aq, ar, as, k, e int32
	var r, F, G, H, at, I, J, K, L, N, s, O, P, Q, R, au int32
	var S, t, u, av, aw, v, T, ax, U int32
	_, _ = ab, ar
	V = m.G0
	b = V - 288
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if W != 0 {
		goto g
	}
h:
	U = 0
i:
	m.G0 = b + 288
	return U
b:
	U = -1
	goto i
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+172)))
	f = 0
j:
	w = f * 12
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	l = w + Y
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 0 {
		goto k
	}
	ad = Fn5444(m, l2, b+16, 254, b+284)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if af^20267|(ag^75) != 0 {
		goto b
	}
	n = w + 12
	g = f + 1
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	if ai != 0 {
		goto m
	}
	am = Fn5444(m, l2, b+16, 254, b+284)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		goto b
	}
	ao = Fn11253(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = Fn11300(m, aq, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = b + 16 | 1
d:
	e = k + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	F = r & 255
	if F == 32 {
		k = e
		goto d
	}
	if 4294967290 < uint32(r-14) {
		k = e
		goto d
	}
	G = 1
	switch F - 43 {
	case 0:
		H = G
		goto e
	default:
	case 2:
		goto n
	}
	I = e - 1
	J = r
	K = G
o:
	L = 0
	N = J - 48
	if uint32(N) <= 9 {
		goto p
	}
	t = L
q:
	if K != 0 {
		goto r
	}
	u = t
s:
	if u <= 0 {
		v = g
		goto f
	}
	av = Fn5509(m, l2, base.I64_extend_i32_u(u), 0, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	v = g
f:
	T = v + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if uint32(T) < uint32(ax) {
		f = T
		goto j
	}
	goto h
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+172)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, aa)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		*(*uint8)(unsafe.Add(a, uint32(l2)+172)) = uint8(X)
		v = f
		goto f
	}
a:
	return 0
m:
	h = Fn5458(m, l2, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	y = 9121617
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 0 {
		goto t
	}
	o = h + 1
	c = y
	p = 6
	d = z
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != A {
		i = c
		j = d
		goto c
	}
	if A == 0 {
		i = c
		j = d
		goto c
	}
	if p == 0 {
		i = c
		j = d
		goto c
	}
	q = 1
	B = c + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		o = o + q
		c = B
		p = p - q
		d = C
		goto u
	}
	i = B
	j = 0
c:
	D = i
	E = j
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Fn9438(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E-ak == 0 {
		n = n + 12
		g = g + 1
		goto l
	}
	goto b
t:
	D = y
	E = 0
	goto v
e:
	at = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	I = e
	J = at
	K = H
	goto o
n:
	H = 0
	goto e
p:
	s = I + 1
	O = N
	P = L
w:
	Q = 10
	R = P*Q - O
	au = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	S = au - 48
	if uint32(S) < uint32(Q) {
		s = s + 1
		O = S
		P = R
		goto w
	}
	t = R
	goto q
r:
	u = 0 - t
	goto s
}
func Fn5356(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, b, v, w, x, j, y, z, f, k, l, n, A, c, o int32
	var h, p, B, g, C, D, E, q, i, F, G, H, I, J, e, K int32
	var L, N, O, P, r, Q, s, R, S, T, t int32
	_, _ = I, L
	u = m.G0
	d = u - 16
	m.G0 = d
	b = Fn9462(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11252(m, b, w, 1104, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto e
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		goto g
	}
	t = b
h:
	m.G0 = d + 16
	return t
a:
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = z
	k = j
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch l {
	case 0:
		goto b
	default:
		c = f
		o = l
	case 10:
		goto j
	}
k:
	switch o&255 - 4 {
	case 0:
		i = c
		goto c
	default:
	case 2:
		goto l
	}
b:
	s = k - 1
	if s != 0 {
		f = f + (y<<1&8 ^ 24)
		k = s
		goto i
	}
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	c = n + 8
	o = A
	goto k
m:
	e = Fn11646(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11297(m, b, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	r = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Fn11297(m, b, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11295(m, b, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p == 0 {
		goto b
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 58 <= B {
		goto d
	}
	g = 0
	C = Fn11629(m, h+16, p, d+12, g, g, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 4 {
		goto n
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 6 {
		goto d
	}
	if q != 4 {
		goto m
	}
	i = c
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	i = d + 8
	goto c
g:
	Fn11312(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9482(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	goto h
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, aa, b, ab, w, ac, f, ad, ae, x, y, af, c, g, ag, ah int32
	var z, A, ai, B, C, D, E, F, G, aj, H, ak, I, d, J, h int32
	var i, K, al, L, am, N, j, O, k, an, P, l, n, Q, ao, R int32
	var ap, S, o, T, p, aq, U, q, r, V, ar, W, as, X, s, Y int32
	var t, Z, at, u, au, av, aw, ax, ay, v int32
	e = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 2 {
		goto j
	}
	f = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto k
	}
	x = 1
	y = Fn9542(m, f, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y == 0 {
		B = f
		C = x
		goto l
	}
	c = y
m:
	g = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 6 {
		goto n
	}
	z = 2
	A = Fn9542(m, g, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		H = A
		goto d
	}
	B = g
	C = z
l:
	D = B
	E = 4
	F = C
	G = 9
o:
	Fn9525(m, G, F, 0, E, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = -1
e:
	m.G0 = b + 16
	return v
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak != 8 {
		goto b
	}
	I = -559038242
	d = c + 16
	J = 9022564
	if d == J {
		goto p
	}
	h = d
	i = J
	K = 8
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[6]))))
	if L == N {
		goto r
	}
	k = L - N
f:
	if k == 0 {
		u = I
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != 8 {
		goto b
	}
	P = 9109511
	if d == P {
		goto s
	}
	l = d
	n = P
	Q = 8
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[6]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[6]))))
	if R == S {
		goto u
	}
	p = R - S
g:
	if p == 0 {
		u = I
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != 8 {
		goto b
	}
	U = 9097120
	if d == U {
		goto v
	}
	q = d
	r = U
	V = 8
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[6]))))
	if W == X {
		goto x
	}
	t = W - X
h:
	if t == 0 {
		u = -559038241
		goto c
	}
b:
	Z = 0
	Fn8924(m, Z, 2, 9029130, Z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = -1
	goto e
j:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		D = e
		E = e
		F = e
		G = 1
		goto o
	}
a:
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ae
	goto m
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ah
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = u
	Fn5440(m, b, 2, 9029169, 6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn5479(m, b, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn5481(m, b, H, l1, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	v = 0
	goto e
p:
	k = 0
	goto f
y:
	k = 0
	goto f
r:
	j = 1
	O = K - j
	if O != 0 {
		h = h + j
		i = i + j
		K = O
		goto q
	}
	goto y
s:
	p = 0
	goto g
z:
	p = 0
	goto g
u:
	o = 1
	T = Q - o
	if T != 0 {
		l = l + o
		n = n + o
		Q = T
		goto t
	}
	goto z
v:
	t = 0
	goto h
i:
	t = 0
	goto h
x:
	s = 1
	Y = V - s
	if Y != 0 {
		q = q + s
		r = r + s
		V = Y
		goto w
	}
	goto i
	goto i
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, e, k, l, n, d, o, i, p, f, q, r, s, t, g int32
	var u, v, w, x, y, z, A, B, C, D, E, h, F, G, H, I int32
	var J, K, L, N, O, c int32
	var P, Q, R int64
	_, _, _, _ = x, F, H, N
	j = m.G0
	b = j - 32
	m.G0 = b
	if l4 != -559038242 {
		goto c
	}
	f = Fn5458(m, l2, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, f, r, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn11301(m, w, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 32
	return c
g:
	z = Fn5456(m, l2, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto h
	}
	D = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	h = 0
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	F = Fn5509(m, l2, Q, h, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn5516(m, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if J == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = Fn11301(m, L, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = h
	goto b
c:
	if l4 != 0 {
		goto g
	}
	e = Fn5458(m, l2, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	d = 0
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if o == 0 {
		goto l
	}
	Fn9588(m, l3, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
m:
	c = d - 1
	goto b
a:
	return 0
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Fn9438(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = base.B2i32(l == 43)
	goto k
l:
	if d != 0 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto m
n:
	i = 3
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = -1
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = P
	c = g
	goto b
h:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if B == 0 {
		goto p
	}
	Fn9588(m, l3, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = -1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	c = h
	goto b
}
func Fn5984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, g, D, E, e, F, k, h, l, n, o, c, G, H int32
	var I, J, p, K, q, r, i, f, L, N, O, s, P, t, u, v int32
	var w, d, Q, R, S, T, x, U, j, y, z, A, V, W int32
	var X, Y int64
	_, _, _, _ = D, H, N, R
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11744(m, l0, l1, 4, 4531, 4532)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 15
	D = Fn11736(m, b+8, g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 15
	k = e + F
	X = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(k)+23)) = Y
	if l1 != 0 {
		goto b
	}
	z = g
	A = e
c:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(z+A)+16)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return W
a:
	return 0
b:
	h = l0
	l = l1
	n = g
	o = e
d:
	c = n + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) <= uint32(c) {
		goto e
	}
	p = o
f:
	K = 91
	*(*uint8)(unsafe.Add(a, uint32(c+p+15))) = uint8(K)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = i + c
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(L) <= uint32(f) {
		goto g
	}
	t = c
	u = q
h:
	if i != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	d = f + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(Q) <= uint32(d) {
		goto k
	}
	x = w
l:
	U = 93
	*(*uint8)(unsafe.Add(a, uint32(d+x+15))) = uint8(U)
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	y = l - 1
	if y != 0 {
		h = h + 4
		l = y
		n = d
		o = j
		goto d
	}
	z = d
	A = j
	goto c
e:
	H = Fn11736(m, b+8, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = J
	goto f
g:
	N = Fn11736(m, b+8, f, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = P
	u = s
	goto h
i:
	v = 16
	base.MemoryCopy(m, t+u+v, r+v, i)
	goto j
k:
	R = Fn11736(m, b+8, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = T
	goto l
}
func Fn6164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, p, c, g, q, r, h, s, t, u, v, i, w, j int32
	var x, y, z, A, k, B, C, e, D, E, F, G, H, I, J, l int32
	var K, d, L, N, O, n, P, Q, R, S, T int32
	_, _, _ = z, H, S
	f = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == f {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	u = Fn9560(m, t, 8733410, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		goto d
	}
	j = 1
e:
	x = Fn9569(m, l1, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = 25636348
	A = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+64))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = A
	if e != 0 {
		goto f
	}
	if j != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	S = Fn10001(m, R, 0, 8503445, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if q == r {
		goto b
	}
	goto h
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = base.B2i32(w == 0)
	goto e
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&1 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10032(m, e, l, K, d, d, d, L, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	if O == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P | 256
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	H = Fn10001(m, G, 0, 9033158, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn6221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, h, i, v, w, j, x, b, y, k, l, z, A, f int32
	var n, B, C, D, c, E, g, o, F, G, d, e, H, p, q, r int32
	var I, J, K, L, N, O int32
	_ = N
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if h == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l&16 != 0 {
		goto h
	}
	if l&512 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C + (D-32)&-16
i:
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = c
	o = E
j:
	switch o & 255 {
	case 0:
		goto b
	default:
		d = g
	case 10:
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if p&65280 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&15 != 8 {
		goto m
	}
	r = 0
n:
	if r == 0 {
		goto o
	}
	Fn11800(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K != 11 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = Fn10028(m, l1, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if i != 0 {
		goto p
	}
q:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
p:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	if v == w {
		goto d
	}
	goto q
g:
	Fn11863(m, 8192, 8500830, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
k:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	d = G + 8
	goto l
b:
	Fn11863(m, 8192, 8500830, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)+36))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	f = z + A<<4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n != 12 {
		g = f
		o = n
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = B
	goto i
m:
	r = q & 128
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	goto c
}
func Fn6483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, d, e, c int32
	var v, f, w, x, y, z, g, A, B, C int32
	var h int64
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	k = Fn9560(m, j, 8509548, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 24 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 32 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d) <= 15 {
		goto f
	}
	e = d - 16
	c = Fn9485(m, e&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if 16 <= uint64(h) {
		goto g
	}
	g = -1
h:
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(C)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn6476(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, q, 2, 8748870, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, t, 3, 8746487, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	y = Fn27445(m, c+16, f+16, f, h-16, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto h
i:
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, d, u, v int32
	var w, e, f, c, x, g, y, z, A, B, C, D, E, F, G, H int32
	var I int64
	_, _ = v, E
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	j = Fn9560(m, i, 8509548, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 24 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r != 64 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d+41) <= 16 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = d + 16
	c = Fn9485(m, f&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = Fn27336(m, g, y, I, z, e+32, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g+G+16))) = uint8(H)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn6476(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, p, 2, 8748822, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, s, 3, 8748165, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	v = Fn9980(m, u, 8424405, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9438(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	E = Fn9980(m, D, 8590594, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, h, e, i, w, x, j, y, f, k, z, g, A int32
	var B, l, C, D, E, c, F, G, n, o, p, q, r, H, I, J int32
	var K, L, N, d, O, s, P int32
	_ = K
	t = m.G0
	b = t - 8208
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = h - 4152
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		f = i
		goto c
	}
	w = Fn6721(m, h-4168)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		f = j
		goto c
	}
	Fn11873(m, 8391854, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 8208
	return
d:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
c:
	k = f + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if z != 47 {
		goto e
	}
	E = Fn27741(m, k, b+4112, 4095)
	a = m.M
	c = E
f:
	if c == -1 {
		goto g
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b+4112+c))) = uint8(N)
	d = Fn9485(m, c&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(P)
	goto b
e:
	g = 0
	A = Fn8903(m, k, b+16, g, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		D = Fn27741(m, b+16, b+4112, 4095)
		a = m.M
		c = D
		goto f
	}
	l = 0
	Fn8924(m, l, 2, 8395825, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	if o == 0 {
		goto j
	}
	q = o
k:
	if uint32(n) <= 76 {
		goto l
	}
	r = 0
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[63]))))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = Fn27816(m, H+24457136, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	K = Fn10001(m, F, 0, 8571561, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	p = 25709480
	*(*int32)(unsafe.Add(a, _consts[62])) = p
	q = p
	goto k
l:
	r = n
	goto m
h:
	base.MemoryCopy(m, s, b+4112, c)
	goto i
}
func Fn7160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, c, s, g, t, u, v, d, w, x, y int32
	var z, A, B, C, D, E, e, h, i, j, F, G, H, I, f, k int32
	var l int32
	var J, K, L, N int64
	_, _ = q, y
	n = m.G0
	b = n - 48
	m.G0 = b
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[73])) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	q = Fn10030(m, 25552224, 25552272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c&254 != 2 {
		j = c
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if s == 0 {
		goto c
	}
	d = c
d:
	if d&255 != 2 {
		j = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	y = Fn10030(m, 25552224, 25552272)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A == 4 {
		goto e
	}
	C = Fn11633(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = C
f:
	if 0 <= e {
		goto g
	}
	h = 1
h:
	if e != 0 {
		goto i
	}
	i = 0
j:
	l = i
k:
	m.G0 = b + 48
	return l
a:
	return 0
b:
	if j&255 == 4 {
		goto l
	}
	G = Fn11633(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = G
m:
	k = 0
	l = base.B2i32(k < f) - base.B2i32(f < k)
	goto k
c:
	g = 0
	Fn8924(m, g, 8192, 8632865, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	d = v
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	e = B
	goto f
g:
	h = -1
	goto h
i:
	i = h
	goto j
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	f = F
	goto m
}
func Fn7385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, n, B, o, C, d, D, p, q, E, r, F, e, s int32
	var t, G, g, h, i, j, H, u, v, I, w, k, J, K, L, N int32
	var x, l, y, O, z, P, Q, R, S, A int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != n {
		goto f
	}
	d = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		e = r
		goto d
	}
	F = *(*int32)(unsafe.Add(a, 12))
	u = 0
	v = F
h:
	if 256 <= uint32(v) {
		goto i
	}
	w = u + 16
	k = Fn12030(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = *(*int32)(unsafe.Add(a, uint32(N)))
	if x == 0 {
		goto b
	}
	l = 4
	y = x
k:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	z = Fn27766(m, 1, c+-4, c+-32, 16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	Fn9592(m, l1, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = *(*int32)(unsafe.Add(a, uint32(S+l)))
	if A != 0 {
		l = l + 4
		y = A
		goto k
	}
b:
	m.G0 = b - -64
	return
c:
	Fn9525(m, h, j, 0, i, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		g = f
		h = n
		i = f
		j = f
		goto c
	}
a:
	return
d:
	s = 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = Fn27955(m, e+s)
	a = m.M
	if t == G {
		u = e
		v = t
		goto h
	}
	g = d
	h = 9
	i = s
	j = 1
	goto c
g:
	p = 1
	q = Fn9542(m, d, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto d
	}
	g = d
	h = 9
	i = 16
	j = p
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn8924(m, 0, 2, 8518059, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn8924(m, 0, 2, 8568553, c+-48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, c, q, r, s, t, u, v int32
	var w, x, d, y, z, A, B, C, D, E, F, e, G, H, I, J int32
	var K, L, N, O, f, P, Q, R, S, T, U, V, W, g, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _ = t, B, J, S, aa
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = Fn9125(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	v = Fn9125(m, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	D = Fn9125(m, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
j:
	L = Fn9125(m, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
b:
	U = Fn9125(m, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	g = Fn9970(m, W, 8710471)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11300(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[77]))
	c = Fn9970(m, p, 8710474)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn11300(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	d = Fn9970(m, x, 8710361)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn11300(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	e = Fn9970(m, F, 8784300)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11300(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	f = Fn9970(m, O, 8501382)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = Fn11300(m, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7659(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, w, b, i, x, o, y, j, e, k, c, l, z, A, B, p int32
	var f, q, r, C, D, n, s, E, F, G, t, d, u, v, g int32
	h = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6276
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn7660(m, h, b, -1, b+24, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	if uint32(i) < 3 {
		g = 1
		goto c
	}
	d = i
b:
	u = 3
	if d == u {
		goto h
	}
	v = u
i:
	g = v
c:
	m.G0 = b + 48
	return g
a:
	return 0
g:
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y != 1887007846 {
		d = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(j) < 8 {
		d = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = h
j:
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if c == 4 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 1718187617 {
		goto k
	}
l:
	p = j - 4
	if p == c {
		goto d
	}
	f = p - c
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto m
	}
	if 65 <= uint32(f) {
		goto n
	}
	s = f
o:
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
e:
	g = 1
	goto c
p:
	d = t
	goto b
f:
	t = 4
	if uint32(c+8) <= uint32(j) {
		c = c + t
		goto j
	}
	goto p
d:
	g = 0
	goto c
m:
	m.T0[q].(func(*base.Module, int32, int32))(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
q:
	if uint32(c) <= 128 {
		goto f
	}
	d = 3
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != 1936291425 {
		goto q
	}
	goto l
n:
	r = f
r:
	C = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	n = r + -64
	if 64 < uint32(n) {
		r = n
		goto r
	}
	s = n
	goto o
h:
	v = 2
	goto i
}
func Fn7792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, F, e, G, H, i, I, j, s, t, J, b, f, u, v, K int32
	var L, N, w, x, g, y, z, O, h, P, Q, A, R, S, T, k int32
	var B, l, U, C, V, W, X, Y, c, Z, d, n, aa, o, ab, D int32
	var ac, p, q, E, ad int32
	r = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	i = Fn11256(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s != 0 {
		goto d
	}
e:
	Fn11796(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = e + 16
		return
	}
b:
	return
d:
	t = l1 + 4
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = J
	f = r
	u = s
	v = r
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K&4 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = N
	x = f
	g = L
	y = b + 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 0 {
		goto a
	}
	if z == 10 {
		goto i
	}
	h = b
j:
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	A = Fn11504(m, h, 8701267, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	S = Fn9138(m, A, 536870915, e+12, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == -1 {
		goto a
	}
	if 1023 < k {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto a
	}
	l = t
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if k != U {
		goto l
	}
	if g == 0 {
		goto m
	}
	X = Fn11285(m, i, g, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = X
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if Z == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa != 10 {
		goto o
	}
	if n != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if D&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ac
	q = o
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
a:
	E = u - 1
	if E != 0 {
		b = y
		f = x
		u = E
		v = g
		goto f
	}
	goto e
g:
	w = f
	x = f + 1
	g = v
	y = b + 16
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	h = O + 8
	goto j
l:
	C = l + 4
	if uint32(C) < uint32(t+B<<2) {
		l = C
		goto k
	}
	goto a
m:
	V = Fn11302(m, i, w, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = V
	goto n
o:
	p = n
	q = d
	goto c
p:
	p = n
	q = d
	goto c
}
func Fn7986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, F, r, G, s, i, H, I, t, u, J, v, w, x, y, K int32
	var e, z, c, L, j, A, k, b, d, l, n, N, f, g, B, C int32
	var O, h, o, D, E, p, P int32
	q = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != q {
		goto e
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto f
	}
	t = 1
	u = Fn9542(m, i, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u != 0 {
		e = u
		goto c
	}
	v = t
	w = 9
	x = i
	y = 4
g:
	Fn9525(m, w, v, 0, y, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn9485(m, z&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	j = c + 16
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != 0 {
		goto h
	}
	p = j
i:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p - j
	return
e:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = 0
		v = s
		w = q
		x = 0
		y = s
		goto g
	}
b:
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	e = I
	goto c
h:
	k = A
	b = e + 16
	d = j
j:
	l = k - 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n == 43 {
		goto k
	}
	if uint32(l) < 2 {
		goto a
	}
	if n != 37 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 6) == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto a
	}
	B = 6
	C = 9
	O = int32(uint32(g)>>(uint(B)%32))*C + (g&15 | (int32(uint32(f)>>(uint(B)%32))*C+f)<<4)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(O)
	h = k - 3
	o = b + 2
d:
	D = 1
	E = d + D
	if h != 0 {
		k = h
		b = o + D
		d = E
		goto j
	}
	p = E
	goto i
k:
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(N)
	h = l
	o = b
	goto d
a:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	h = l
	o = b
	goto d
}
func Fn8413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, y, z, A, l, B, C, D, E, e, n, F, i, o, p int32
	var j, G, k, q, r, H, I, f, s, J, t, K, u, L, N, g int32
	var O, h, P, v, Q, w, R, d, x int32
	c = m.G0
	b = c + -64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if z == 8 {
		goto e
	}
	l = 0
f:
	B = Fn9561(m, y, l, 8514384, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if e == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto h
	}
	o = 1
	p = 0
	j = Fn12257(m, i, -1, p)
	a = m.M
	if j == p {
		k = o
		goto d
	}
	if i == j {
		k = o
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(G&255 != 0)
d:
	q = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = -1
	s = Fn13134(m, e, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if s < 0 {
		d = f
		goto a
	}
	t = Fn13135(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		d = f
		goto a
	}
	if t < 0 {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
l:
	if g == 0 {
		d = f
		goto a
	}
	if g == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = O
n:
	if h == 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P != 2 {
		d = f
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Fn12586(m, Q, v, e+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w < 0 {
		d = f
		goto a
	}
	d = t + s + w
a:
	if d == -1 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
c:
	m.G0 = b - -64
	return
e:
	l = l0 + 16
	goto f
b:
	return
g:
	n = 0
	Fn11869(m, n, 8490453, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826257
	Fn9533(m, 2, 8683396, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
k:
	g = 0
	goto l
m:
	h = 0
	goto n
o:
	x = 2
	goto p
}
func Fn8650(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, c, o, p, q, r, e, s, t, f, u, v, b, g int32
	var h, i, w, x, y, z, A, B, C, D, E, F, G, j, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, k, U int32
	var V, W, X int64
	d = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < d {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = l0 + 692
	s = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	f = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	g = 0
	h = v & base.B2i32(b != g)
	if h == g {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 55 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if x != 1 {
		goto c
	}
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W - 1
c:
	switch f - 1 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto d
	default:
	}
j:
	k = d
k:
	U = m.G0
	m.G0 = U + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, c, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32))(m, e, 6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V - 1
	if i == 56 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if w&1 != 0 {
		goto g
	}
	goto c
i:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 60 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X + 1
	goto b
h:
	if q == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, c, C, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = A
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, e, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = j
	goto k
l:
	j = d
	goto m
}
func Fn8762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, v, w, d, b, j, x, k, y, z, A, f, l, B, C, D int32
	var E, F, n, G, H, I, o, p, J, g, K, q, L, r, N, e int32
	var O, s, t, P, u, Q, R, S, c, h, T int32
	var U int64
	i = l3
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = *(*int32)(unsafe.Add(a, uint32(f)+556))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(B) <= uint32(l1) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+128))
	G = *(*int32)(unsafe.Add(a, uint32(n)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.T0[H].(func(*base.Module, int32))(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto g
	}
h:
	c = 0
b:
	h = c
c:
	T = m.G0
	m.G0 = T + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(k)+556))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, k, 2030, 9209277, 8918484)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 1
		goto c
	}
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, f, 2034, 9209277, 8617342)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 1
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto i
	}
	q = p
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if L != 0 {
		goto k
	}
l:
	e = l1 * 24
	Fn11796(m, q+e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i == 251 {
		goto m
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	u = s + e
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(u))) = U
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(S+e)+16)) = uint8(i)
	goto h
i:
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	g = m.T0[J].(func(*base.Module, int32, int32) int32)(m, o, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		c = d
		goto b
	}
	q = g
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	goto l
m:
	t = s + e
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = P & -2
	goto n
}
func Fn8805(m *base.Module, l0 int32) {
	a := m.M
	var t, b, i, u, v, c, j, k, e, w, l, f, x, n, o, y int32
	var z, A, B, C, d, p, g, D, q, h, E, r, s, F, G, H int32
	var I int32
	var J, K, L, N int64
	t = m.G0
	b = t - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 1 {
		goto g
	}
	c = 31
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if k != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == w {
		goto b
	}
	l = e + c<<3
	J = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = J + 1
b:
	if k == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+780))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == x {
		goto c
	}
	n = f + c<<3
	K = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K + 1
c:
	o = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, o, o, b+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if B&1 == 0 {
		goto a
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 1 {
		goto j
	}
	d = 46
k:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if p != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if g == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == D {
		goto d
	}
	q = g + d<<3
	L = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = L + 1
d:
	if p == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+780))
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == E {
		goto e
	}
	r = h + d<<3
	N = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = N + 1
e:
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, s, s, b+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	if G != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if I&1 != 0 {
		goto i
	}
a:
	m.G0 = b + 16
	return
g:
	c = 30
	goto h
f:
	return
j:
	d = 45
	goto k
}
func Fn8912(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, d, h, e, i, j, b, s, L, N, t, f, g, k int32
	var u, l, v, w, x, y, z, A, B, C, D, E, n, F, o, G int32
	var H, I, J, O, K, c int32
	p = 0
	if l0 == p {
		goto c
	}
	q = -4
	r = q - l0
	d = p
	h = l0 + 3
	e = l0 + 4
	i = q
	j = r
d:
	b = l0 + d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 58 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if L != 47 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if N != 47 {
		goto a
	}
	t = b + 3
	f = h
	g = 0
f:
	k = b + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if u == 0 {
		goto b
	}
	if u == 64 {
		goto g
	}
	K = 1
	f = f + K
	g = g + K
	goto f
c:
	return 9355702
a:
	c = 1
	d = d + c
	h = h + c
	e = e + c
	i = i - c
	j = j - c
	goto d
b:
	return l0
e:
	if s == 0 {
		goto b
	}
	goto a
g:
	if 4 <= uint32(g+3) {
		goto h
	}
	D = 64
	E = t
i:
	n = k + 4
	F = D
	o = E
j:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(F)
	G = 1
	H = o + G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		n = n + G
		F = I
		o = H
		goto j
	}
	J = H
k:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(O)
	goto b
h:
	if uint32(f) < uint32(e) {
		goto l
	}
	l = f
m:
	v = l + r - d
	if 2 <= uint32(v) {
		goto n
	}
	w = v
o:
	x = w + 1
	if x != 0 {
		goto p
	}
q:
	y = 2
	z = l + j
	if uint32(y) <= uint32(z) {
		goto r
	}
	A = z
s:
	B = l0 + A - i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if C == 0 {
		J = B
		goto k
	}
	D = C
	E = B
	goto i
l:
	l = e
	goto m
n:
	w = 2
	goto o
p:
	base.MemoryFill(m, t, int32(46), x)
	goto q
r:
	A = y
	goto s
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, f, s, g, A, t, c, b, d, n, B, C, D, E, o int32
	var F, G, p, h, i, j, H, u, I, k, J, K, L, N, O, v int32
	var q, r, w, P, Q, x, y, R, e int32
	_, _, _ = D, J, L
	l = 0
	z = m.G0
	f = z - 4112
	m.G0 = f
	s = -1
	if l1 == l {
		e = s
		goto b
	}
	g = Fn9262(m, l0, 8, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		e = s
		goto b
	}
	t = 0
	c = t
	b = t
	d = l
	n = l
d:
	B = Fn9235(m, g, f+15, 4097)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 4097 {
		goto e
	}
	if c == b {
		goto f
	}
	p = c
	h = d
g:
	i = Fn27955(m, f+15)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	u = j + 16
	if i != 0 {
		goto h
	}
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(i+u))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h+n))) = j
	k = b + 1
	if 10 <= uint32(p) {
		goto j
	}
c:
	J = Fn9230(m, g, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 1 {
		y = h
		goto k
	}
	v = k - 1
	q = h
l:
	r = q
	w = v
m:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = w - 1
	if x != 0 {
		r = r + 4
		w = x
		goto m
	}
	y = q
k:
	Fn9438(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = f + 4112
	return e
a:
	return 0
e:
	L = Fn9230(m, g, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if l3 == 0 {
		e = b
		goto b
	}
	if b == 0 {
		e = b
		goto b
	}
	Fn27931(m, d, b, 4, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = b
	goto b
f:
	if c != 0 {
		goto n
	}
	o = 10
o:
	F = Fn9490(m, d, o, 4, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
	h = F
	goto g
n:
	if !(c < 0) {
		o = c << 1
		goto o
	}
	D = Fn9230(m, g, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = c
	q = d
	goto l
h:
	base.MemoryCopy(m, u, f+15, i)
	goto i
j:
	if k != 0 {
		c = p
		b = k
		d = h
		n = n + 4
		goto d
	}
	goto c
	goto c
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, g, f, n, i, o, p, q, h, r, s, t, u, j, v int32
	var w, k, b int32
	var d, c float64
	e = 0
	l = m.G0
	g = l - 16
	m.G0 = g
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f != 5 {
		goto d
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c) != 0 {
		b = e
		goto a
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		b = e
		goto a
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		b = e
		goto a
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	b = 1
a:
	m.G0 = g + 16
	return b
g:
	if uint32(f) <= 2 {
		goto h
	}
	if f != 3 {
		b = e
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	b = k
	goto a
b:
	b = 0
	goto a
d:
	if f != 6 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn11694(m, n, l1, g+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if i != 4 {
		goto i
	}
j:
	b = 1
	goto a
c:
	return 0
i:
	if i == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(d, d) != 0 {
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto j
k:
	if l2 != -1 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s != 0 {
		goto b
	}
	goto l
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = m.G0
	h = q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	Fn11863(m, 8192, 8672471, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.G0 = h + 16
	goto n
e:
	if l2 != -1 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u != 0 {
		b = e
		goto a
	}
	goto f
o:
	Fn11643(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto p
h:
	j = 1
	if f != j {
		goto q
	}
	v = Fn9544(m, 8459706, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		b = 0
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = j
	goto a
}
func Fn9699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, b, L, N, d, O, e, P, Q, R, p, f, S, q, g int32
	var T, h, U, V, r, W, s, t, u, v, X, w, x, y, Y, z int32
	var A, i, c, j, k, B, l, Z, C, n, D, aa, ab, E, ac, o int32
	var F, G, H, I, ad, ae int32
	var af int64
	_, _, _ = P, U, aa
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if J != 64 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K != 6 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch L {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = z + 16
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if b == 0 {
		C = i
		n = i
		D = A
		goto f
	}
	c = i
	j = b
	k = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = B + c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(Z) {
		o = c
		F = j
		G = l
		H = B
		I = k
		goto h
	}
	C = c
	n = l
	D = k
f:
	aa = Fn11736(m, l0, n, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = C
	F = E
	G = n
	H = ac
	I = D
h:
	if o != 0 {
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = G
	return
b:
	Fn9688(m, l0, l1, 0, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = Y
	j = x
	k = y + 16
	goto g
e:
	if b == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = q + 10
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(T) {
		s = b
		t = g
		u = q
		goto l
	}
	h = g
m:
	U = Fn11736(m, l0, h, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = r
	t = h
	u = W
l:
	v = s + u
	X = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(X)
	af = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = af
	w = t
	goto c
d:
	if b == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(O) {
		p = b
		f = d
		goto o
	}
	e = d
p:
	P = Fn11736(m, l0, e, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = R
	f = e
o:
	S = 92
	*(*uint8)(unsafe.Add(a, uint32(p+f+15))) = uint8(S)
	w = f
	goto c
n:
	e = 1
	goto p
a:
	return
k:
	h = 10
	goto m
i:
	base.MemoryCopy(m, F+H+16, I, o)
	goto j
}
func Fn9723(m *base.Module, l0 int32) {
	a := m.M
	var b, v, f, i, w, j, x, g, k, y, l, z, c, n, A, o int32
	var B, p, C, d, q, e, r, D, s, E, F, h, G, t, H, u int32
	var I, J int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto d
	}
	if i&128 != 0 {
		goto g
	}
	Fn9438(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&64 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto e
	}
	if k&128 != 0 {
		goto h
	}
	Fn9438(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	p = v & 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		goto j
	}
k:
	if p != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
g:
	Fn27978(m, f)
	a = m.M
	goto d
a:
	return
h:
	Fn27978(m, g)
	a = m.M
	goto e
i:
	Fn27978(m, c)
	a = m.M
	goto b
j:
	d = b + 40
	q = 0
m:
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	s = D - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	if r&128 != 0 {
		goto n
	}
	Fn9438(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if p != 0 {
		goto o
	}
	Fn11796(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
p:
	u = q + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(u) < uint32(I) {
		d = d + 24
		q = u
		goto m
	}
	goto k
n:
	Fn27978(m, e)
	a = m.M
	goto c
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if F == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto f
	}
	Fn27978(m, h)
	a = m.M
f:
	goto p
l:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn9791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, f, B, g, h int32
	var C, d, i, D, c, E, F, G, j, H, k, I, l, J, e, K int32
	var n, o, L, p, N, O, P, Q, R, S int32
	_ = R
	q = m.G0
	b = q - 48
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	t = Fn9560(m, s, 8989366, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 1 {
		goto g
	}
h:
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	f = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto i
	}
	p = f
j:
	Fn11291(m, p, 8716829, 8, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+140))
	R = Fn11284(m, O, Q, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	Fn11863(m, 8192, 9210201, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = C
	i = h * 24
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if D == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch G - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	n = 24
	o = i - n
	if o != 0 {
		d = d + n
		i = o
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = L
	goto j
c:
	Fn9591(m, e, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	e = l
	goto c
m:
	k = b + 16
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		e = k
		goto c
	}
	l = k
	goto d
l:
	j = b + 32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 == 0 {
		l = j
		goto d
	}
	e = j
	goto c
}
func Fn9811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, c, z, A, g, h, B, p, i, j, k, q, r, s, l int32
	var t, n, C, u, D, E, d, F, G, H, v, I, J, K, L, N int32
	var o, O, P, w, e, Q, R, S, f, T, U, x, V, W, X int32
	y = m.G0
	b = y - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		d = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	g = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if g != l4 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = C
c:
	F = Fn9807(m, c, l2, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
	v = d
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9808(m, l0, c+48, d, v, l2, int32(uint32(I&8388608)>>23), J&805306368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if L&16 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(N)+120))
	if o&1 != 0 {
		goto k
	}
	w = o
l:
	e = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn9811(m, b+16, e, l2, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W&-1008 != 0 {
		goto b
	}
	Fn11207(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	d = z
	goto c
d:
	u = Fn10037(m, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u != 0 {
		d = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn11863(m, 2, 8880636, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != B {
		goto d
	}
	p = 16
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = l4 + p
	k = g + p
	q = h
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == s {
		goto o
	}
	n = r - s
e:
	if n != 0 {
		goto d
	}
	goto h
o:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto n
	}
	n = i
	goto e
a:
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = H
	goto j
k:
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	P = *(*int32)(unsafe.Add(a, uint32(O+o)))
	w = P
	goto l
m:
	Fn11591(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9917(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, c, f, n, o, p, g, C, q, D, E, r, F, h, G int32
	var H, i, s, t, I, J, d, e, j, u, v, w, k, K, x, L int32
	var N, y, O, z, P, Q, l, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, _consts[89]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(f) <= uint32(c) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = E
c:
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	h = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = r + c<<4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if (H|B)&64 != 0 {
		goto d
	}
	s = 262
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	t = Fn11703(m, h, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(j) <= uint32(e) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+124))
	y = N
g:
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	z = m.T0[O].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = y + e<<4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if (Q|J)&64 != 0 {
		goto h
	}
	A = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	return c
b:
	n = f
	o = f << 4
j:
	p = o + 256
	g = n + 16
	if uint32(g) <= uint32(c) {
		n = g
		o = p
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = g
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = Fn9486(m, C, p)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
		r = q
		goto c
	}
a:
	return 0
d:
	s = 6
	goto e
f:
	u = j
	v = j << 4
k:
	w = v + 256
	k = u + 16
	if uint32(k) <= uint32(e) {
		u = k
		v = w
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = k
	K = *(*int32)(unsafe.Add(a, uint32(d)+124))
	x = Fn9486(m, K, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = x
	y = x
	goto g
h:
	A = 6
	goto i
}
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, p, q, A, B, C, r, D, E, d, e, F, G, g int32
	var H, s, h, i, j, t, u, v, k, w, l, I, J, f, K, x int32
	var L, y, N, O, P, Q, R, S int32
	var T, U, V, W, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != C {
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 3
	return l1 + 28
a:
	Q = Fn10216(m, l0, l1, b, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	return Q
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 2
	return l1 + 28
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != H {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
h:
	if f != 0 {
		goto f
	}
	goto b
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(A)
	o = T
	goto e
q:
	if r != 4 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(D)
	goto e
r:
	I = Fn11707(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	f = I
	goto d
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, p, q, B, C, D, r, E, F, d, e, G, H int32
	var g, I, s, h, i, j, t, u, v, k, w, l, J, K, f, L int32
	var x, N, y, O, P, Q, R, S, T int32
	var U, V, W, X, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != D {
		goto b
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	return l1 + 28
a:
	R = Fn10216(m, l0, l1, c, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	return R
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 2
	return l1 + 28
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != I {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if L == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	y = N - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	if f != 0 {
		goto f
	}
	goto b
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	n = W
	o = X
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(B)
	o = U
	goto e
q:
	if r != 4 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	n = V
	o = base.F64_convert_i32_s(E)
	goto e
r:
	J = Fn11707(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
	goto d
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, p, q, A, B, C, r, D, E, d, e, F, G, g int32
	var H, s, h, i, j, t, u, v, k, w, l, I, J, f, K, x int32
	var L, y, N, O, P, Q, R, S int32
	var T, U, V, W, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == C {
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 3
	return l1 + 28
a:
	Q = Fn10233(m, l0, l1, b, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	return Q
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 2
	return l1 + 28
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != H {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
h:
	if f == 0 {
		goto f
	}
	goto b
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(A)
	o = T
	goto e
q:
	if r != 4 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(D)
	goto e
r:
	I = Fn11707(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	f = I
	goto d
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, p, q, B, C, D, r, E, F, d, e, G, H int32
	var g, I, s, h, i, j, t, u, v, k, w, l, J, K, f, L int32
	var x, N, y, O, P, Q, R, S, T int32
	var U, V, W, X, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == D {
		goto b
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	return l1 + 28
a:
	R = Fn10233(m, l0, l1, c, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	return R
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 2
	return l1 + 28
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != I {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if L == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	y = N - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	if f == 0 {
		goto f
	}
	goto b
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	n = W
	o = X
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(B)
	o = U
	goto e
q:
	if r != 4 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	n = V
	o = base.F64_convert_i32_s(E)
	goto e
r:
	J = Fn11707(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
	goto d
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, i, x, y, e, z, A, f, B, C, D, b, j, E, F int32
	var c, G, H, I, k, J, K, l, n, o, L, g, p, N, d, O int32
	var q, r, s, P, h, Q, t, R, u, S, T, U, V int32
	var W int64
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto h
	}
	f = Fn11641(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f != 0 {
		b = f
		j = f
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	s = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = r
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = m.G0
	m.G0 = V + 32
	return U + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, j, x, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	k = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&65280 == 0 {
		d = c
		goto f
	}
	if l&255 == 10 {
		goto j
	}
	g = c
k:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
	d = g
f:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+q))) = W
	r = O
	s = q
	goto i
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	j = A
	goto d
a:
	return 0
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if L == 0 {
		d = o
		goto f
	}
	g = o
	goto k
}
func Fn10639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, l, n, o, u, v, h, p, w, f, x, q, y, c int32
	var i, d, z, A, j, B, C, D, e, E, F, g, G, H, I, J int32
	var K, r, L, N, s, O, P int32
	var Q int64
	k = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == k {
		goto e
	}
	h = n
	p = o
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	q = Fn11646(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = q
	i = q
h:
	d = l0 + w
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	j = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 2, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K != 15 {
		r = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
a:
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return P + 28
e:
	Fn10097(m, l, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
		h = 25636024
		p = v
		goto f
	}
b:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	c = k
	i = x
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 2, b, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if d == e {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	if J == 0 {
		r = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 1 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	Fn9481(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, af, h, v, e, ag, j, k, g, ah, ai, w, aj, ak, x int32
	var o, y, al, z, A, B, C, f, D, E, l, F, G, H, I, p int32
	var J, K, L, N, q, O, P, Q, i, R, S, T, am, an, n, U int32
	var V, r, s, W, X, Y, Z, aa, c, ab, d, ac, ad, t, ao, ap int32
	var ae, aq int32
	var ar, as, at int64
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ag) < uint32(e) {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if an&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v + e*28
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(n) <= uint32(e) {
		goto b
	}
	U = b + e<<4 + 48
	V = n - e
	r = V & 7
	if r != 0 {
		goto e
	}
	Z = U
	aa = V
f:
	if 4294967288 < uint32(e-n) {
		goto b
	}
	c = Z
	ab = aa
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = d
	ad = ab - ac
	if ad != 0 {
		c = c + 128
		ab = ad
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t&1 != 0 {
		goto h
	}
	ae = t
i:
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	return aq | 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if ah&1 == 0 {
		goto j
	}
k:
	w = j << 4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+60))
	x = aj + ak
	if g == x {
		goto l
	}
	A = b + w
	B = (x - g) << 4
	if g+1 == j {
		goto m
	}
	C = j - g
	f = A
	D = 0
	E = C & -2
n:
	l = f + B
	F = 40
	G = f + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l+F))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	p = 32
	ar = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int64)(unsafe.Add(a, uint32(l+p))) = ar
	J = 24
	K = f + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l+J))) = L
	N = 16
	as = *(*int64)(unsafe.Add(a, uint32(f+N)))
	*(*int64)(unsafe.Add(a, uint32(l+N))) = as
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	q = L | (D | H)
	O = f - p
	P = E - 2
	if P != 0 {
		f = O
		D = q
		E = P
		goto n
	}
	if C&1 == 0 {
		T = q
		goto o
	}
	Q = q
	i = O + 32
p:
	R = B + i
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	at = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(R))) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	T = Q | S
o:
	if T&65280 == 0 {
		goto c
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am | 524288
c:
	goto a
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + g*28
	goto k
l:
	o = b + w + 41
	y = g - j
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		goto q
	}
	z = y + 1
	if z != 0 {
		o = o - 16
		y = z
		goto r
	}
	goto c
m:
	Q = 0
	i = A + 32
	goto p
e:
	s = U
	W = r
s:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	X = s + 16
	Y = W - 1
	if Y != 0 {
		s = X
		W = Y
		goto s
	}
	Z = X
	aa = n - e - r
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, _consts[88]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+t)))
	ae = ap
	goto i
}
func Fn10875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, E, F, b, G, e, H, p, I, i, j, q, r, s int32
	var f, t, g, u, J, c, h, k, K, v, L, w, N, O, P, Q int32
	var x, R, y, S, T, z, A, U, V, W, B, C, X, D, Y, Z int32
	var l int32
	_, _ = S, V
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E != 8 {
		c = n
		h = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if b == 0 {
		c = n
		h = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b == e {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto h
	}
	s = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto i
	}
	g = t
b:
	u = g
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = u
	h = J
a:
	k = l0 + h
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
c:
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	if P != 0 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	z = T - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto n
	}
o:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if U == 1 {
		D = A
		goto e
	}
	l = A
f:
	return l
g:
	c = 1
	h = d
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = I
	j = p - 1
q:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	g = r
	goto b
p:
	u = 0
	goto j
d:
	return 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
e:
	Y = Fn10119(m, l0, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	l = Y
	goto f
r:
	if c == 0 {
		goto s
	}
	V = 25491588
	W = *(*int32)(unsafe.Add(a, _consts[94]))
	B = W - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto t
	}
u:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if X != 1 {
		l = C
		goto f
	}
	D = C
	goto e
l:
	if x == 34 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto v
	}
	y = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = y
	return l1 + 28
v:
	y = 3
	goto w
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
s:
	return l1 + 56
t:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
}
func Fn10879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, A, b, B, C, e, D, k, E, h, i, l, n, o int32
	var f, p, g, q, F, G, H, I, c, J, K, r, L, s, N, O int32
	var t, u, P, Q, R, v, w, S, x, T, U, j int32
	_, _ = N, Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z {
	case 0:
		goto g
	default:
	case 8:
		goto h
	case 10:
		goto i
	}
j:
	c = 0
c:
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	if J != 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	t = O - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto n
	}
o:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if P == 1 {
		x = u
		goto d
	}
	j = u
e:
	return j
g:
	Fn10091(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	d = H + 8
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn10044(m, 0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G
a:
	return 0
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b == e {
		c = 1
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto q
	}
	o = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(f == b)
	if f == b {
		g = p
		goto b
	}
	if f != 0 {
		o = f
		goto r
	}
	g = p
b:
	q = g
s:
	c = q
	goto c
q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if k == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = E
	i = k - 1
u:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		g = n
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto u
	}
	g = n
	goto b
t:
	q = 0
	goto s
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return K
d:
	T = Fn10119(m, l0, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
	goto e
v:
	if c == 0 {
		goto w
	}
	Q = 25491588
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	v = R - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto x
	}
y:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if S != 1 {
		j = w
		goto e
	}
	x = w
	goto d
l:
	if r == 34 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto z
	}
	s = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = s
	return l1 + 28
z:
	s = 3
	goto A
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
w:
	return l1 + 56
x:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, t, u, v, w, x, c, i, y, j, d, k, z int32
	var l, e, A, f, g, B, h, C, D, n, o, E, F, G, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if q&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if w&16 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if l&65280 == 0 {
		goto b
	}
	e = k
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if h&65280 != 0 {
		goto g
	}
	n = h
h:
	if n&255 != 4 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o <= E {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	r = Fn10924(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
e:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 != 0 {
		e = i
		goto f
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	n = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	goto j
}
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, b, t, f, g, u, j, v, c, k, l, w, x, d, y int32
	var z, n, A, h, B, o, C, p, D, E, e, F, G, q, H, I int32
	var r, J int32
	var K, L, N int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = i + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if u < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&255 == 10 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = e
a:
	return l1 + 28
c:
	if g&255 == 12 {
		goto e
	}
	c = f
	k = g
f:
	if k&255 == 10 {
		goto g
	}
	d = Fn9460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	c = j
	k = v
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	n = x
	goto h
b:
	return 0
d:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if I == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	goto a
i:
	Fn9481(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, f, h, o, c, p, d, q, r, i, s, t, u, v, j int32
	var w, x, b, y, z, k, A, B, C, l, D, E, F, n, G, H int32
	var I, J int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 != 0 {
		goto h
	}
	if b == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto e
	}
	Fn11314(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H | -2147483648
	return
f:
	if 0 < g {
		goto i
	}
j:
	Fn9438(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
i:
	f = 0
	h = 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)+184))
	c = *(*int32)(unsafe.Add(a, uint32(o+f)))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l0 + 32 + (p-32)&-16
	Fn11594(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = l1 + (r-32)&-16
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t&33554431 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10103(m, u+24, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = h + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j < w {
		f = f + 4
		h = j
		goto k
	}
	goto j
a:
	return
h:
	if l2 != b {
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l != 0 {
		goto b
	}
	Fn11314(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	if b == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto d
	}
	Fn11314(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto b
}
func Fn11787(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, h, v, i, j, a, C, k, c, D, l, d, E, n, e, F int32
	var o, p, w, b, x, G, y, z, H, g, q, r, A, I, B, s int32
	var t int32
	_, _, _, _ = C, D, E, F
	u = 0
	h = l0 + 20
	v = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	i = h + v<<2
	j = i - 4
	a = *(*int32)(unsafe.Add(f, uint32(j)))
	C = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = 16
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	D = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	E = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	F = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if uint32(b) <= 10 {
		x = 11 - b
		if uint32(h) < uint32(j) {
			G = *(*int32)(unsafe.Add(f, uint32(i-8)))
			y = G
		} else {
			y = 0
		}
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(y)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if 2 <= v {
			z = i - 8
			H = *(*int32)(unsafe.Add(f, uint32(z)))
			g = H
			q = z
		} else {
			g = u
			q = j
		}
		r = b - 11
		if r == 0 {
			s = g
			t = a
		} else {
			A = 43 - b
			if uint32(h) < uint32(q) {
				I = *(*int32)(unsafe.Add(f, uint32(q-4)))
				B = I
			} else {
				B = 0
			}
			s = int32(int64(g<<(uint(r)%32)) | int64(int32(uint32(B)>>(uint(A)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(g)>>(uint(A)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn11868(m *base.Module) {
	a := m.M
	var h, q, g, i, r, b, d, j, s, k, t, e, l, u, n, v int32
	var c, w, x, y, z, A, f, B, o, C, D, p, E, F, G int32
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	if q != 0 {
		goto e
	}
f:
	return
e:
	g = h
	i = h
g:
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	b = *(*int32)(unsafe.Add(a, uint32(r+g)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto h
	}
	Fn9438(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	n = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto i
	}
	Fn9438(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[98]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b&-2097152)))
	if c == z {
		goto k
	}
	Fn9435(m, 8903246)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	goto f
h:
	Fn27978(m, d)
	a = m.M
	goto b
a:
	return
i:
	Fn27978(m, e)
	a = m.M
	goto c
d:
	p = i + 1
	E = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(p) < uint32(E) {
		g = g + 4
		i = p
		goto g
	}
	goto l
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
m:
	Fn9435(m, 9238065)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A - 16
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B ^ (b + 12 ^ (int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(f, o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	goto d
}
func Fn11879(m *base.Module, l0 int32) {
	a := m.M
	var s, W, t, u, v, c, w, x, y, e, f, z, X, A, Y, B int32
	var g, C, h, Z, aa, b, D, E, ab, F, G, H, i, j, I, ac int32
	var J, ad, K, k, L, l, ae, af, ag, d, n, o, N, O, p, ah int32
	var P, ai, aj, q, Q, r, R, S, T, U, ak, V, al int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s&96 != 64 {
		goto a
	}
	if s&256 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+260))
	c = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if t == c {
		goto h
	}
	b = t
	D = u
i:
	E = *(*int32)(unsafe.Add(a, uint32(D)+264))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ab == b {
		goto j
	}
k:
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	d = ag
	n = ae
	o = af
l:
	N = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(o) <= uint32(d) {
		goto m
	}
	q = d
	Q = N
	r = n
	R = o
n:
	S = 2
	T = Q + r<<(uint(S)%32) + q<<(uint(S)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = q + 1
	*(*int32)(unsafe.Add(a, _consts[101])) = U
	ak = *(*int32)(unsafe.Add(a, _consts[88]))
	V = T - ak
	if uint32(V) < 3 {
		d = U
		n = r
		o = R
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al | 32
a:
	return
f:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if W&1 != 0 {
		goto a
	}
	goto g
h:
	w = 16
	x = l0 + w
	y = v + w
	if x == y {
		goto o
	}
	if c == 0 {
		goto b
	}
	e = x
	f = y
	z = c
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	if A == B {
		goto q
	}
	h = A - B
c:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = aa
	D = Z
	goto i
o:
	h = 0
	goto c
b:
	h = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
q:
	g = 1
	C = z - g
	if C != 0 {
		e = e + g
		f = f + g
		z = C
		goto p
	}
	goto b
j:
	F = 16
	G = l0 + F
	H = E + F
	if G == H {
		goto r
	}
	if b == 0 {
		goto d
	}
	i = G
	j = H
	I = b
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[6]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[6]))))
	if J == K {
		goto t
	}
	l = J - K
e:
	if l == 0 {
		goto a
	}
	goto k
r:
	l = 0
	goto e
d:
	l = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto e
t:
	k = 1
	L = I - k
	if L != 0 {
		i = i + k
		j = j + k
		I = L
		goto s
	}
	goto d
m:
	O = d&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[100])) = O
	p = Fn9492(m, N, (O+n)<<2)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = p
		P = *(*int32)(unsafe.Add(a, _consts[99]))
		*(*int32)(unsafe.Add(a, _consts[88])) = p + P<<2 - 1
		ai = *(*int32)(unsafe.Add(a, _consts[100]))
		aj = *(*int32)(unsafe.Add(a, _consts[101]))
		q = aj
		Q = p
		r = P
		R = ai
		goto n
	}
	return
}
func Fn12108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, b, c, k, l, n, d, o, p, q, r, e, s, t, u int32
	var v, w, x, f, y, z, A, B, C, D, g, E, F, G, h, H int32
	var I, J, K int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto i
	}
	if l0 == b {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = Fn27948(m, d, o)
	a = m.M
	if p != 0 {
		goto j
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != q {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if r == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
b:
	K = m.G0
	m.G0 = K + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32))(m, h, l1, l2, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	goto b
a:
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u != l2 {
		goto k
	}
l:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = Fn27948(m, d, s)
	a = m.M
	if t != 0 {
		goto e
	}
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c == n {
		goto c
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if w == 4 {
		goto g
	}
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(x)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, f, l1, l2, l2, 1, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if B == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = D + g
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if E != g {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F != 2 {
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(G)
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != v {
		goto m
	}
	goto l
f:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if C == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn12301(m *base.Module, l0 int32) {
	a := m.M
	var s, h, b, n, d, e, i, f, o, t, u, v, w, x, y, c int32
	var z, A, B, C, D, E, j, g, F, p, G, H, I, J, K, L int32
	var q, k, r, l, N, O, P int32
	_, _, _ = w, C, O
	s = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < s {
		goto a
	}
	h = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = n
	e = h
	i = n
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == 32 {
		goto c
	}
	if 2 <= uint32((f-9)&255) {
		goto h
	}
	if f != 10 {
		goto c
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + o
i:
	q = e + 1
	if q < e {
		goto j
	}
	k = q
k:
	r = 1
	l = d + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N != 0 {
		d = l
		e = k
		i = i + r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	O = Fn12331(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = k
	goto e
a:
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if e < 5 {
		c = b
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if u&64 != 0 {
		c = b
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < v-i {
		c = b
		goto d
	}
	w = Fn12331(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = y
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if z&64 != 0 {
		j = c
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 249 < A-B {
		j = c
		goto f
	}
	C = Fn12331(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = E
f:
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F != 60 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if p != 33 {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if H != 45 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if I != 45 {
		goto a
	}
	Fn12273(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if K < 2 {
		h = 0
		goto e
	}
	goto a
h:
	if f != 13 {
		goto l
	}
	goto c
b:
	return
m:
	if p != 63 {
		goto a
	}
	Fn12274(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto n
j:
	k = 2147483647
	goto k
}
func Fn12446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, H, I, e, i, p, J, K, L, q, j, r, N, b, O, P int32
	var Q, R, s, t, u, S, v, T, c, w, x, y, f, z, g, U int32
	var A, B, k, C, V, l, W, X, D, n, E, Y, h, F, d, G int32
	o = 0
	if l0 == o {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 18 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I == 18 {
		goto a
	}
	e = l1
	i = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if p != J {
		goto k
	}
	j = i
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 0 {
		e = r
		i = j
		goto j
	}
	if j != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O != 3 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P != 3 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != R {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if t == s {
		n = s
		goto e
	}
	u = -1
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = Fn12635(m, S, t, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if v == 0 {
		n = u
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	if c == b+44 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		l = c
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if x == 0 {
		l = c
		goto f
	}
	y = -1
	if c == 0 {
		k = y
		goto g
	}
	f = x
n:
	if f == 0 {
		k = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if z != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if B != 0 {
		f = B
		goto n
	}
	k = 0
g:
	C = k
q:
	if C != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = V
f:
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[W].(func(*base.Module, int32))(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	n = D
e:
	if n < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn12410(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if E != 0 {
		h = E
		goto h
	}
a:
	return
i:
	d = F
r:
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	return
h:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = h
	goto i
c:
	h = l1
	goto h
k:
	K = Fn12438(m, e, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K < 0 {
		goto t
	}
	q = i
u:
	j = q
	goto l
b:
	return
t:
	q = 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	F = l1
	goto i
o:
	g = z
v:
	if uint32(c) < uint32(g+20) {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(uint32(U) < uint32(c)) {
		C = 1
		goto q
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		g = A
		goto v
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	d = G
	goto r
}
func Fn12475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, y, z, b, A, n, B, o, C, D, E, F, G, H int32
	var I, p, J, c, q, r, s, g, t, h, K, u, v, i, w, L int32
	var j, N, O, x, d, P int32
	var e int64
	f = 0
	if l0 == f {
		goto i
	}
	if l1 == 0 {
		d = f
		goto b
	}
	if l2 <= 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(k) {
		d = f
		goto b
	}
	l = int32(1) << (uint(k) % 32)
	if l&408 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = Fn12635(m, I, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto c
	}
	if c == l0+44 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q == 0 {
		j = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if r == 0 {
		j = c
		goto d
	}
	s = -1
	if c == 0 {
		i = s
		goto e
	}
	g = r
l:
	if g == 0 {
		i = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if t != 0 {
		goto m
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v != 0 {
		g = v
		goto l
	}
	i = 0
e:
	w = i
n:
	if w != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = L
d:
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[N].(func(*base.Module, int32))(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	d = x
b:
	return d
i:
	return 1
g:
	Fn12410(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return -1
j:
	if l&2054 == 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	b = m.T0[z].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		d = -1
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	n = Fn12621(m, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto g
	}
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	if C == o {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	G = Fn12447(m, l0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	d = o
	goto b
a:
	return 0
k:
	return -1
m:
	h = t
o:
	if uint32(c) < uint32(h+20) {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(K) < uint32(c)) {
		w = 1
		goto n
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		h = u
		goto o
	}
	goto f
	goto f
}
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, U, b, B, j, V, C, c, k, f, W, X, D, l, q, r int32
	var E, Y, F, g, G, H, Z, e, aa, ab, ac, s, t, u, I, ad int32
	var J, h, ae, af, ag, K, ah, v, L, w, x, N, ai, O, n, y int32
	var P, z, A, Q, aj, R, o, S, ak, T, p, al, am, d int32
	_, _ = W, al
	i = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	if l1 == i {
		d = i
		goto a
	}
	if l1 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 0 {
		goto g
	}
	j = B
j:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V == 1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C != 0 {
		j = C
		goto j
	}
g:
	c = 0
l:
	if c != 0 {
		goto m
	}
n:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	W = Fn12533(m, l0, f, 525, 2, f, f, f, f, 9304088, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = i
a:
	m.G0 = b + 96
	return d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if D == 0 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if l == 0 {
		goto q
	}
	if l == k {
		goto r
	}
	if l == 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	q = l
	r = k
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E != Y {
		goto v
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto u
	}
	g = 1
c:
	if g != 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = Fn12397(m, Z, H, b+32, 50)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if e == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if s == e {
		goto y
	}
	if s == 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	t = s
	u = e
B:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I != ad {
		goto C
	}
	J = 1
	if I != 0 {
		t = t + J
		u = u + J
		goto B
	}
	h = 1
d:
	if e == b+32 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == ae {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[af].(func(*base.Module, int32))(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
i:
	K = 1
	if h == K {
		d = K
		goto a
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	L = 9080330
	if v == L {
		goto D
	}
	if v == 0 {
		goto E
	}
	w = v
	x = L
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != ai {
		goto G
	}
	O = 1
	if N != 0 {
		w = w + O
		x = x + O
		goto F
	}
	n = 1
e:
	if n != 0 {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	al = Fn12533(m, l0, c, 531, 2, S, T, p, p, 9345546, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = p
	goto a
k:
	c = j
	goto l
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto o
	}
	goto n
b:
	return 0
p:
	d = 1
	goto a
q:
	d = 1
	goto a
r:
	g = 1
	goto c
s:
	g = 0
	goto c
t:
	g = 0
	goto c
v:
	g = 0
	goto c
w:
	d = 1
	goto a
x:
	Fn12530(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = i
	goto a
y:
	h = 1
	goto d
z:
	h = 0
	goto d
A:
	h = 0
	goto d
C:
	h = 0
	goto d
D:
	n = 1
	goto e
E:
	n = 0
	goto e
G:
	n = 0
	goto e
H:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 8708661
	if y == P {
		goto J
	}
	if y == 0 {
		goto K
	}
	z = y
	A = P
L:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q != aj {
		goto M
	}
	R = 1
	if Q != 0 {
		z = z + R
		A = A + R
		goto L
	}
	o = 1
f:
	if o != 0 {
		d = 1
		goto a
	}
	goto I
J:
	o = 1
	goto f
K:
	o = 0
	goto f
M:
	o = 0
	goto f
}
func Fn12850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, q, f, r, g, s, h, t, u, v, w, x, i, y, j int32
	var k, z, l, A, B, C, D, b, E, n, F, o, G, H, I, J int32
	var p, K int32
	var c int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == d {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w < e {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Fn12620(m, x, 4, l0+80, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
b:
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	b = m.T0[D].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	J = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(K+p<<2))) = b
	return b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 68719476736
	q = *(*int32)(unsafe.Add(a, _consts[104]))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto f
	}
	h = d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, g, h, u, 18, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = s
	goto g
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto h
	}
	l = j
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, k, l, B, 18, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = z
	goto i
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto j
	}
	o = d
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, n, o, H, 18, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = F
	goto k
}
func Fn13494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, b, n, g, o, d, p, q, r, h, s, t, u, v, i int32
	var w, j, x, y, f, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, k, P, c int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	if l0 == e {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o = base.B2i32(g == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = o
	d = -1
	if g == 1 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t&1 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if 10 < uint32(j) {
		goto c
	}
	if int32(1)<<(uint(j)%32)&1282 == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2705, 8716657)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, 786689, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = f
b:
	m.G0 = b + 32
	return c
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2684, 8716657)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 20, 276, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = d
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2691, 8716657)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 207, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = d
	goto b
c:
	A = Fn13935(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if C&1 == 0 {
		goto d
	}
	D = Fn14208(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = Fn13485(m, l0, b+12, 9063)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	k = H
g:
	Fn13490(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = k
	goto b
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto g
}
func Fn13685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, b, q, r, k, s, f, c, t, u, v, l, w, x, y int32
	var z, A, n, h, B, C, i, D, E, F, d, G, H, I, J, K int32
	var o, L, N, g, O, P, Q, j int32
	e = 0
	p = m.G0
	b = p - 176
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn13382(m, l0)
	a = m.M
	k = r & 255
	if uint32(k) <= 14 {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	c = Fn15111(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c <= 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A == l1 {
		goto g
	}
	n = 1528
h:
	h = l0 + n
	B = Fn13684(m, l0, f, x, y, z, h, 0, 23324240, 11, b+48, b+112, b+44, b+12, b+40, b+36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		g = e
		goto b
	}
	if c != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = Fn13700(m, l0, D, base.B2i32(l1 != 0), 3, h, c, b+112, E, i, F, d, d, G, H, d, d, d, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		g = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if K == l1 {
		goto k
	}
	o = 9067804
l:
	L = Fn13537(m, l0, o, b+48, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = base.B2i32(L != 0)
b:
	Fn15844(m, b+112, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15844(m, b+48, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == b+16 {
		j = g
		goto c
	}
	Fn15841(m, i, 8986401, 852)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = g
c:
	m.G0 = b + 176
	return j
d:
	s = *(*int32)(unsafe.Add(a, uint32(q+k<<2)+840))
	f = s
	goto e
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986401, 808, 8407420)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 786691, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = e
	goto c
g:
	n = 1592
	goto h
i:
	base.MemoryCopy(m, h, b+48, c)
	goto j
k:
	o = 9067828
	goto l
}
func Fn13823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, o, d, p, e, q, r, s, t, u, v, f, w, x int32
	var y, z, A, g, B, C, D, E, F, G, h, H, I, J, K, i int32
	var L, N, O, P, Q, j, R, S, T, U, V, W, X, c, Y, b int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if k == 0 {
		goto i
	}
	if l2 != 128 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if K != 0 {
		goto c
	}
	i = Fn13781(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch i {
	case 0:
		b = i
		goto b
	case 1:
		goto g
	default:
	}
c:
	N = Fn15882(m, l1, 65281, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	P = Fn15871(m, l1, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	j = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	S = Fn15885(m, l1, l0+764, R, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto e
	}
	U = Fn15872(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		b = j
		goto b
	}
e:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8975409, 75, 8790871)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = c
b:
	return b
g:
	return 1
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+116))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if o&8 != 0 {
		goto h
	}
	d = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if 771 < p {
		b = d
		goto b
	}
	e = 0
	q = Fn13422(m, l0, 9, e, 769, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if s < 770 {
		b = d
		goto b
	}
h:
	if l2 != 128 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if v != 0 {
		goto d
	}
	f = Fn13781(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch f {
	case 0:
		b = f
		goto b
	case 1:
		goto g
	default:
	}
d:
	x = Fn15882(m, l1, 65281, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	z = Fn15871(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	g = 1
	B = Fn15882(m, l1, 0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = Fn15872(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		b = g
		goto b
	}
f:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975409, 58, 8790871)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 786691, h, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return 0
	}
a:
	return 0
}
func Fn13842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, s, b, t, u, j, v, w, k, x, l, y, c, n, z int32
	var o, p, A, B, C, D, E, q, r, F, G, g, h, H, I, i int32
	var J, K, L, N, O, e int32
	d = l2
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if uint32(l3) < uint32(t) {
		goto e
	}
	l = Fn13386(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		e = f
		goto b
	}
	c = l
f:
	n = Fn15619(m, c, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	o = 786691
	p = 826
	A = Fn15882(m, l1, base.I64_extend_i32_u(d), 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		g = p
		h = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn15885(m, l1, C, n, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = p
		h = o
		goto c
	}
	if l3 == 0 {
		goto h
	}
i:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+l3<<(uint(q)%32))+632)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0+l3<<2)+616)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if uint32(r) <= uint32(l3) {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, F, 8975409, 841)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = q
b:
	m.G0 = b + 16
	return e
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if u == 1 {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8975409, 800, 8807037)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0+l3<<2)+616))
	if j != 0 {
		c = j
		goto f
	}
	goto m
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8975409, g, 8807037)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, h, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+l3<<2)+616))
	if K != c {
		goto n
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, N, 8975409, 846)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = i
	goto b
g:
	g = 819
	h = 524304
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = r + 1
	goto k
n:
	Fn15598(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, e, t, f, u, v, g, w, x, y, h, z, b, A, B int32
	var i, C, c int32
	var j, D, k, E, l, F, n, G, o, H, p, I, q, J, d int64
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&-257 != 2 {
		goto d
	}
	if 256 <= uint32(f) {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 9 <= uint32(b) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto g
	}
	if b == 0 {
		d = 0
		goto b
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 1 {
		d = j
		goto b
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k = D | j<<8
	if b == 2 {
		d = k
		goto b
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	l = E | k<<8
	if b == 3 {
		d = l
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = F | l<<8
	if b == 4 {
		d = n
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = G | n<<8
	if b == 5 {
		d = o
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	p = H | o<<8
	if b == 6 {
		d = p
		goto b
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	q = I | p<<8
	if b == 7 {
		d = q
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	d = J | q<<8
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return 1
c:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8975506, 381, 9180463)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 13, 786690, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8975506, 385, 9180463)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 225, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975506, 389, 9180463)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 13, 226, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975506, 228, 9180508)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 223, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	return 0
}
func Fn14062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, t, a, u, v, f, w, x, g, y, z, h, A, B, i, C int32
	var e, D, j, E, F, k, G, H, I, J, l, K, L, n, N, O int32
	var o, p, P, Q, q, r, R, S, s, d int32
	_, _, _ = u, y, K
	c = l0
	t = m.G0
	a = t - 48
	m.G0 = a
	if 65536 <= uint32(c) {
		goto d
	}
	if 256 <= uint32(c) {
		goto e
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+47)) = uint8(c)
	if 128 <= uint32(c) {
		goto f
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[107]))))
	e = C & l1
g:
	if e&97 != 0 {
		goto h
	}
	if e&1030 != 0 {
		goto i
	}
	if c != 92 {
		goto c
	}
	if l1&1039 == 0 {
		goto c
	}
	p = 2
	P = Fn14058(m, l3, 9006181, p)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto j
	}
	q = -1
k:
	d = q
b:
	m.G0 = a + 48
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	u = Fn14270(m, a+36, 11, 9012384, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 10
	w = Fn14058(m, l3, a+36, f)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto l
	}
	g = -1
m:
	d = g
	goto b
a:
	return 0
l:
	g = f
	goto m
e:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	y = Fn14270(m, a+36, 11, 9012392, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 6
	A = Fn14058(m, l3, a+36, h)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto n
	}
	i = -1
o:
	d = i
	goto b
n:
	i = h
	goto o
f:
	e = l1 & 4
	goto g
h:
	if e&8 != 0 {
		goto p
	}
	G = Fn14058(m, l3, 9006225, 1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = -1
		goto b
	}
	I = Fn14058(m, l3, a+47, 1)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	l = -1
r:
	d = l
	goto b
p:
	if l2 != 0 {
		goto s
	}
t:
	j = 1
	E = Fn14058(m, l3, a+47, j)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto u
	}
	k = -1
v:
	d = k
	goto b
s:
	D = 1
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(D)
	goto t
u:
	k = j
	goto v
q:
	l = 2
	goto r
i:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	K = Fn14270(m, a+36, 11, 9014750, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 3
	N = Fn14058(m, l3, a+36, n)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto w
	}
	o = -1
x:
	d = o
	goto b
w:
	o = n
	goto x
c:
	r = 1
	R = Fn14058(m, l3, a+47, r)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto y
	}
	s = -1
z:
	d = s
	goto b
j:
	q = p
	goto k
y:
	s = r
	goto z
}
func Fn14311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, u, k, l, c, n, O, v, o, g, w, P, x, b, y int32
	var Q, R, S, z, p, T, A, B, q, C, D, E, U, F, G, V int32
	var W, H, X, Y, I, J, r, K, h, Z, i, s, aa, L, t, N int32
	var ab, d, ac, ad, e int32
	f = 0
	if l1 == f {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 0 {
		e = j
		goto c
	}
	if j == 45 {
		goto f
	}
	k = l1
	l = f
g:
	c = f
	n = 28
h:
	O = int32(*(*int8)(unsafe.Add(a, uint32(k+c))))
	if uint32(O-48) < 10 {
		goto i
	}
	if c == 0 {
		goto d
	}
	o = c + l
	if l0 == 0 {
		e = o
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	b = g
k:
	if 536870904 < uint32(c) {
		d = b
		goto a
	}
	y = int32(uint32(n) >> 5)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q < y {
		goto l
	}
m:
	z = 0
	p = 9
	T = base.I32_div_u_s(c, p)
	A = T * p
	if c != A {
		goto n
	}
	B = z
o:
	q = k
	C = B
	D = z
	E = c + 1
p:
	U = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = U + D*10 - 48
	G = C + 1
	if G != 9 {
		goto q
	}
	V = Fn14431(m, b, 1000000000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		d = b
		goto a
	}
	H = 0
	X = Fn14429(m, b, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		d = b
		goto a
	}
	I = H
	J = H
r:
	r = 1
	K = E - r
	if uint32(r) < uint32(K) {
		q = q + r
		C = I
		D = J
		E = K
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < h {
		goto s
	}
	N = h
t:
	if N == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab == 0 {
		e = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = o
c:
	return e
e:
	return 0
f:
	u = 1
	k = l1 + u
	l = u
	goto g
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		e = 0
		goto c
	}
	Fn14339(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return 0
d:
	d = f
	goto a
i:
	v = c + 1
	if v != 536870912 {
		c = v
		n = n + 4
		goto h
	}
	goto d
j:
	w = Fn14340(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if w != 0 {
		b = w
		goto k
	}
	return 0
b:
	return 0
l:
	R = Fn14342(m, b, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		d = b
		goto a
	}
	goto m
n:
	B = A - c + p
	goto o
q:
	I = G
	J = F
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h
	s = Z + h<<2 - 4
w:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa != 0 {
		t = i
		goto x
	}
	L = 1
	if L < i {
		i = i - L
		s = s - 4
		goto w
	}
	t = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	N = t
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto v
}
func Fn14316(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, e, P, Q, c, R int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, f, 8973349, 262)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	Fn15841(m, l0, 8973349, 182)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return
e:
	b = d
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u != 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w != 0 {
		goto v
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if y != 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C != 0 {
		goto B
	}
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if E != 0 {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if G != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if I != 0 {
		goto H
	}
I:
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if K != 0 {
		goto J
	}
K:
	N = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if N != 0 {
		goto L
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	Fn15841(m, e, 8973349, 310)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		b = c
		goto g
	}
	goto f
h:
	Fn14337(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto i
j:
	Fn14337(m, b+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto k
l:
	Fn14337(m, b+40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto m
n:
	Fn14337(m, b+60)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto o
p:
	Fn14337(m, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
r:
	Fn14337(m, b+100)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto s
t:
	Fn14337(m, b+120)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto u
v:
	Fn14337(m, b+140)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto w
x:
	Fn14337(m, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto y
z:
	Fn14337(m, b+180)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto A
B:
	Fn14337(m, b+200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto C
D:
	Fn14337(m, b+220)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto E
F:
	Fn14337(m, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto G
H:
	Fn14337(m, b+260)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto I
J:
	Fn14337(m, b+280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto K
L:
	Fn14337(m, b+300)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, g, t, X, Y, u, Z, aa, h, v, ab, ac, w, ad, ae, x int64
	var n, o, p, af, ag, y, q, z, ah, ai, A, aj, B, ak, C, D int64
	var r int64
	var b, c, E, i, F, G, H, I, J, K, L, N, j, d, k, e int32
	var O, P, Q, R, f, l, S, T, U, V, W int32
	s = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	d = l0
	k = l1
	e = l2
	o = s
d:
	p = base.I64_extend_i32_u(l3)
	if e&1 != 0 {
		goto e
	}
	P = d
	Q = k
	q = o
	R = e
f:
	if e == 1 {
		r = q
		goto a
	}
	f = P
	l = Q
	z = q
	S = R
g:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	A = z + ah + ai*p
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(A)
	T = 4
	U = f + T
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	B = 32
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l+T))))
	C = aj + int64(uint64(A)>>(uint(B)%64)) + ak*p
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(C)
	D = int64(uint64(C) >> (uint(B) % 64))
	V = 8
	W = S - 2
	if W != 0 {
		f = f + V
		l = l + V
		z = D
		S = W
		goto g
	}
	r = D
a:
	return base.I32_wrap_i64(r)
b:
	return 0
c:
	g = base.I64_extend_i32_u(l3)
	b = l0
	c = l1
	E = l2
	t = s
h:
	X = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	u = t + X + Y*g
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(u)
	i = 4
	F = b + i
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(c+i))))
	h = 32
	v = Z + aa*g + int64(uint64(u)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(v)
	G = 8
	H = b + G
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(c+G))))
	w = ab + ac*g + int64(uint64(v)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(w)
	I = 12
	J = b + I
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(c+I))))
	x = ad + ae*g + int64(uint64(w)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(x)
	n = int64(uint64(x) >> (uint(h) % 64))
	K = 16
	L = b + K
	N = c + K
	j = E - i
	if uint32(i) <= uint32(j) {
		b = L
		c = N
		E = j
		t = n
		goto h
	}
	if j == 0 {
		r = n
		goto a
	}
	d = L
	k = N
	e = j
	o = n
	goto d
e:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	y = o + af + ag*p
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(y)
	O = 4
	P = d + O
	Q = k + O
	q = int64(uint64(y) >> 32)
	R = e - 1
	goto f
}
func Fn14382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, a1, z, b, A, h, a2, a3, B, ac, C, D, ad, ae, c int32
	var d, e, af, i, E, F, G, ag, ah, ai, l, H, I, J, K, j int32
	var aj, n, L, ak, al, k, o, p, q, r, N, O, am, s, t, an int32
	var ao, P, Q, R, ap, aq, a4, ar, as, at, au, av, aw, ax, ay, az int32
	var S, T, aA, f, g, U, aB, a5, aC, aD, aE, aF, a6, aG, V, a7 int32
	var aH, W, a8, aI, X, aJ, aK, aL, Y, u, a9 int32
	var aM, aN, ba, bb, aO, bc, bd, v, aP, be, bf, aQ, bg, bh, aR, Z int64
	var aS, aT, bi, bj, aU, aa, aV, bk, bl, aW, bm, bn, w, aX, bo, bp int64
	var aY, bq, br, aZ, a0, ab int64
	_ = a1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = base.B2i32(x < y)
	if x < y {
		goto c
	}
	z = l2
d:
	b = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if x < y {
		goto e
	}
	A = l1
f:
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a2 = Fn14345(m, l0, h+1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto g
	}
	if a2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return 1
c:
	z = l1
	goto d
e:
	A = l2
	goto f
g:
	return 0
h:
	return 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = b << 2
	C = B + ac
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = 0
	ae = 0
	if b <= ae {
		goto k
	}
	if 4 <= uint32(b) {
		goto l
	}
	H = B
	I = D
	J = ad
	K = b
	aS = aM
m:
	aT = aS
	j = ae
	aj = K
n:
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(J+j))))
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(I+j))))
	aU = bi + (aT + bj)
	*(*uint32)(unsafe.Add(a, uint32(H+j))) = uint32(aU)
	aa = int64(uint64(aU) >> 32)
	n = j + 4
	L = aj - 1
	if L != 0 {
		aT = aa
		j = n
		aj = L
		goto n
	}
	if uint32(K) < 4 {
		ab = aa
		goto a
	}
	ak = 0
	al = ak
	aV = aa
	k = ak
o:
	o = k + (H + n)
	p = k + (J + n)
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	q = k + (I + n)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	aW = bk + (aV + bl)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(aW)
	r = 4
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(p+r))))
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(q+r))))
	w = 32
	aX = bm + (bn + int64(uint64(aW)>>(uint(w)%64)))
	*(*uint32)(unsafe.Add(a, uint32(o+r))) = uint32(aX)
	N = 8
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(p+N))))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(q+N))))
	aY = bo + (bp + int64(uint64(aX)>>(uint(w)%64)))
	*(*uint32)(unsafe.Add(a, uint32(o+N))) = uint32(aY)
	O = 12
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(p+O))))
	br = int64(*(*uint32)(unsafe.Add(a, uint32(q+O))))
	aZ = bq + (br + int64(uint64(aY)>>(uint(w)%64)))
	*(*uint32)(unsafe.Add(a, uint32(o+O))) = uint32(aZ)
	a0 = int64(uint64(aZ) >> (uint(w) % 64))
	am = al + r
	if L != am {
		al = am
		aV = a0
		k = k + 16
		goto o
	}
	ab = a0
a:
	s = base.I32_wrap_i64(ab)
p:
	t = h - b
	if t == 0 {
		Y = C
		u = s
		goto b
	}
	an = D + ac
	ao = t & 3
	if ao != 0 {
		goto q
	}
	az = an
	S = C
	T = s
	aA = t
r:
	if 4294967292 < uint32(b-h) {
		Y = S
		u = T
		goto b
	}
	f = az
	g = S
	U = T
	aB = aA
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = a5 + U
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = 4
	aE = 0
	aF = base.B2i32(aC == aE) & U
	a6 = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	aG = aF + a6
	*(*int32)(unsafe.Add(a, uint32(g+aD))) = aG
	if aG != 0 {
		goto t
	}
	V = aF
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aH = V + a7
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aH
	if aH != 0 {
		goto v
	}
	W = V
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = W + a8
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aI
	if aI != 0 {
		goto x
	}
	X = W
y:
	aJ = 16
	aK = g + aJ
	aL = aB - 4
	if aL != 0 {
		f = f + aJ
		g = aK
		U = X
		aB = aL
		goto s
	}
	Y = aK
	u = X
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 + u
	goto j
k:
	s = 0
	goto p
l:
	c = B
	d = D
	e = ad
	af = b
	aN = aM
z:
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aO = ba + (aN + bb)
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(aO)
	i = 4
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(e+i))))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(d+i))))
	v = 32
	aP = bc + bd + int64(uint64(aO)>>(uint(v)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+i))) = uint32(aP)
	E = 8
	be = int64(*(*uint32)(unsafe.Add(a, uint32(e+E))))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(d+E))))
	aQ = be + bf + int64(uint64(aP)>>(uint(v)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+E))) = uint32(aQ)
	F = 12
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e+F))))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(d+F))))
	aR = bg + bh + int64(uint64(aQ)>>(uint(v)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+F))) = uint32(aR)
	Z = int64(uint64(aR) >> (uint(v) % 64))
	G = 16
	ag = c + G
	ah = e + G
	ai = d + G
	l = af - i
	if uint32(i) <= uint32(l) {
		c = ag
		d = ai
		e = ah
		af = l
		aN = Z
		goto z
	}
	if l == 0 {
		ab = Z
		goto a
	}
	H = ag
	I = ai
	J = ah
	K = l
	aS = Z
	goto m
q:
	P = an
	Q = C
	R = s
	ap = ao
	aq = t
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	ar = a4 + R
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	as = 4
	at = Q + as
	au = P + as
	av = 1
	aw = aq - av
	ax = base.B2i32(ar == 0) & R
	ay = ap - av
	if ay != 0 {
		P = au
		Q = at
		R = ax
		ap = ay
		aq = aw
		goto A
	}
	az = au
	S = at
	T = ax
	aA = aw
	goto r
t:
	V = aE
	goto u
v:
	W = 0
	goto w
x:
	X = 0
	goto y
}
func Fn15065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, s, d, t, u, h, v, i, w, x, y, j, z, e, A, B int32
	var k, C, D, l, f, E, F, n, G, H, o, p, I, q, J, K int32
	var g, L, N, O, r, P, b int32
	c = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	if l4 < c {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8986275, 665, 8792419)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 786690, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = c
b:
	m.G0 = d + 16
	return b
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8986275, 658, 8792419)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 221, h, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = c
		goto b
	}
a:
	return 0
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == i {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if D == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if l != 0 {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8986275, 686, 8792419)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 189, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = c
	goto b
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8986275, 671, 8792419)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 148, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = c
	goto b
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986275, 676, 8792419)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 131, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = c
	goto b
g:
	b = c
	goto b
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 1 {
		goto k
	}
	o = 0
l:
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, d+12, o+l4, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p == 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	b = p
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < f {
		goto j
	}
	goto i
k:
	o = f
	goto l
m:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986275, 696, 8792419)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 189, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn15068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, d, k, w, x, y, l, z, n, A, B, e, C, D, E int32
	var F, f, G, g, o, H, c, I, p, J, K, h, L, q, N, r int32
	var s, O, t, P, Q, i, R, S, T, u, U, b int32
	j = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8986275, 721, 8420046)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 786690, u, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == k {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if D == 0 {
		goto g
	}
	g = 0
	if l0 == g {
		c = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		c = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = H
c:
	if 0 < c {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986275, 743, 8420046)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 188, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = h
	goto b
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8986275, 727, 8420046)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 148, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = j
		goto b
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986275, 732, 8420046)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 131, e, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = e
	goto b
g:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8986275, 736, 8420046)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 131, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = f
	goto b
j:
	q = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c != 1 {
		goto k
	}
	r = q
l:
	s = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, l1, d+12, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		b = q
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = s
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if p != 0 {
		goto j
	}
	goto i
k:
	r = c
	goto l
m:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8986275, 752, 8420046)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 188, i, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = i
	goto b
}
func Fn15069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, d, v, w, x, k, y, l, z, A, e, B, C, D, E int32
	var f, F, g, n, G, c, H, o, I, J, h, K, p, L, q, r int32
	var N, s, O, P, i, Q, R, S, t, T, b int32
	j = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8986275, 832, 8420066)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 6, 786690, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if C == 0 {
		goto g
	}
	g = 0
	if l0 == g {
		c = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		c = g
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = G
c:
	if 0 < c {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8986275, 855, 8420066)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 188, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = h
	goto b
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8986275, 838, 8420066)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 148, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = j
		goto b
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8986275, 843, 8420066)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 131, e, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = e
	goto b
g:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986275, 848, 8420066)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 131, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = f
	goto b
j:
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c != 1 {
		goto k
	}
	q = p
l:
	r = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, l1, d+12, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r == 0 {
		b = p
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	b = r
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if o != 0 {
		goto j
	}
	goto i
k:
	q = c
	goto l
m:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8986275, 864, 8420066)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 188, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = i
	goto b
}
func Fn15276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, i, r, s, t, j, u, b, v, w, x, e, y, z int32
	var k, A, B, C, l, D, E, F, f, G, H, I, n, J, g, K int32
	var L, N, O, o, P, Q, R, S, T, U, V, W, d, X, p int32
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8982220, 170, 8854582)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 10, 101, j, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
b:
	Fn14084(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = 0
e:
	m.G0 = c + 16
	return p
f:
	b = Fn14083(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = Fn15264(m, z, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	f = Fn14034(m, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	g = Fn14143(m, f, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14087(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g <= 0 {
		goto j
	}
	Q = Fn16067(m, 116)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = Fn14104(m, l0, Q, 16, b, S, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		p = 1
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15843(m, V, g, 8982220, 207)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = b
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if r != 0 {
		goto f
	}
	goto d
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8982220, 177, 8854582)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 10, 524301, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = e
	goto b
h:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8982220, 183, 8854582)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 10, 524301, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = b
	goto b
i:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8982220, 192, 8854582)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 10, 109, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = b
	goto b
j:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8982220, 201, 8854582)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 10, 109, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn15522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, g, b, h, i, Q, s, t, R, S, T, u, v, U, w int32
	var V, x, d, j, W, k, X, y, z, Y, A, Z, B, aa, e, l int32
	var ab, n, ac, C, D, ad, E, ae, F, G, H, I, af, J, K, f int32
	var o, ag, p, ah, L, N, ai, O, P, q int32
	r = 0
	c = r
	g = r
f:
	b = l1 + c
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = -1
	Q = base.B2i32(h == i)
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Q == base.B2i32(s != i) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if t != -1 {
		goto g
	}
h:
	if h == i {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == h {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != s {
		goto a
	}
c:
	u = l1 + g*40
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto l
	}
d:
	J = l1 + c
	K = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if K == 0 {
		goto m
	}
	f = H
	o = K
n:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15801(m, ag)
	a = m.M
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	L = Fn15801(m, ah)
	a = m.M
	if p != L {
		O = L
		goto o
	}
	N = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai != 0 {
		f = f + N
		o = o + N
		goto n
	}
	O = p
o:
	if p-O == 0 {
		q = u
		goto b
	}
a:
	P = c + 40
	if l2*40 != P {
		c = P
		g = g + 1
		goto f
	}
	return 0
b:
	return q
m:
	q = J
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R&t == 0 {
		goto a
	}
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if v != U {
		goto a
	}
	q = u
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	switch V {
	case 0, 2:
	default:
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if x == 0 {
		goto e
	}
	d = w
	j = x
p:
	W = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = Fn15801(m, W)
	a = m.M
	X = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = Fn15801(m, X)
	a = m.M
	if k != y {
		A = y
		goto q
	}
	z = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 0 {
		d = d + z
		j = j + z
		goto p
	}
	A = k
q:
	if k-A != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 0
	G = Z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	return b
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+c+24)))
	if B == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = aa
	l = B
s:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15801(m, ab)
	a = m.M
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	C = Fn15801(m, ac)
	a = m.M
	if n != C {
		E = C
		goto t
	}
	D = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		e = e + D
		l = l + D
		goto s
	}
	E = n
t:
	if n-E != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = ae
	G = 0
	goto r
k:
	return 0
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != I {
		goto a
	}
	goto d
	goto d
}
func Fn15546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, k, b, d, e, l, n, o, p, q, r, s, t, u, v, w int32
	var j, x, y, f, z, A, g, B, C, D, E, F, G, H, I, J int32
	var h, K, L, N, O, P, Q, R, S, T, U, c int32
	i = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = Fn15609(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e <= 407 {
		goto e
	}
	if e == 408 {
		goto f
	}
	if e != 920 {
		goto d
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	switch q - 2 {
	case 0:
		goto h
	default:
		c = 0
	case 3:
		goto i
	}
b:
	m.G0 = b + 16
	return c
c:
	R = Fn15523(m, l0, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, T, 8984482, 1654)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = R
	goto b
i:
	L = Fn15607(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15170(m, L, b+12, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	goto c
d:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1649, 8407615)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 224, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = h
	goto b
f:
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 5 {
		c = j
		goto b
	}
	f = Fn15521(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+44))
	g = Fn14312(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		c = j
		goto b
	}
	E = Fn14826(m, C, D, 2, b+12, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = G
	Fn14316(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	u = Fn15605(m, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(u)+64))
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
		goto c
	}
a:
	return 0
e:
	if e == 28 {
		goto g
	}
	if e != 116 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 2 {
		goto j
	}
	c = 0
	goto b
h:
	r = Fn15607(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	goto c
}
func Fn15672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, r, g, s, h, t, u, i, v, j, w, x, k, y int32
	var d, l, e, n, z, A, B, C, D, o, f, E, F, G, H, I int32
	var c int32
	p = m.G0
	b = p - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 16 {
		goto c
	}
	if h == 16384 {
		goto c
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8984631, 983, 8676604)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 151, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8984631, 977, 8676604)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 786690, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = -1
		goto b
	}
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto f
	}
	e = 9355702
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	o = 0
j:
	f = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, o, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < f {
		c = f
		goto b
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1003, 8676604)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	Fn14961(m, 6, 234, 8561208, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8984631, 988, 8676604)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 150, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -2
	goto b
f:
	e = l
	goto g
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8984631, 995, 8676604)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn14961(m, 6, 237, 8561208, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = -2
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = D
	goto j
}
func Fn15783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, q, r, H, I, J, K, L, e, f, g, N, s, O, P int32
	var Q, b, t, R, u, S, v, w, h, T, i, j, k, x, y, z int32
	var l, A, n, o, c int32
	var B, U, C, p, V, W, D, E, X, F int64
	G = m.G0
	d = G - 16
	m.G0 = d
	q = l0 + 36
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = m.T0[H].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	e = L
f:
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = B & U
	p = C
g:
	f = base.I32_wrap_i64(p) << 6
	g = 3
h:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	s = N + f + 8
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	b = Q
j:
	if b == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	u = R + f
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == 0 {
		goto l
	}
	D = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	E = D
m:
	if E == B {
		goto n
	}
o:
	if g != 0 {
		goto b
	}
	o = 0
	if r == o {
		c = o
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = X & (p + 1)
	if F != C {
		p = F
		goto g
	}
	c = o
a:
	m.G0 = d + 16
	return c
d:
	return 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	e = K
	goto f
b:
	f = f + 16
	g = g - 1
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	b = P
	goto j
k:
	t = 0
	if r != 0 {
		c = t
		goto a
	}
	if g == 0 {
		c = t
		goto a
	}
	goto b
l:
	V = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	E = W
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != T {
		c = b
		goto a
	}
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = v
	k = w
	x = h
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y == z {
		goto q
	}
	n = y - z
c:
	if n == 0 {
		c = b
		goto a
	}
	goto o
q:
	l = 1
	A = x - l
	if A != 0 {
		j = j + l
		k = k + l
		x = A
		goto p
	}
	n = i
	goto c
}
func Fn15806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, u, v, w, j, x, k, y, l, c, z, d, A, B, C int32
	var D, n, E, F, G, o, H, p, b, I, i, J, K, L, N, O int32
	var q, P, Q, r, R, s, S, t, T, U, e, f int32
	_ = T
	g = -1
	h = Fn15763(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		f = g
		goto b
	}
	if 18 <= uint32(l0) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		f = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(y == 1) == 0 {
		f = g
		goto b
	}
	l = h + l0<<2
	c = l + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z != 0 {
		goto d
	}
	d = Fn16444(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto h
	}
	n = 0
i:
	Fn16448(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8987578, 175, 8419038)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 15, 524303, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = -1
c:
	f = e
b:
	return f
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987578, 37, 8722876)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 524550, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return -1
d:
	p = -1
	b = Fn15838(m, 24, 8987578, 180)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = Fn16457(m, J, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s - 1
	T = Fn16463(m, S, t, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = t
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10085
	goto g
h:
	B = Fn16457(m, d, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	goto i
j:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987578, 191, 8419038)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 15, 524303, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8987578, 192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = p
	goto c
k:
	s = -1
	goto l
}
func Fn16214(m *base.Module, l0 int32) {
	a := m.M
	var e, E, r, s, F, G, H, I, J, K, t, L, N, O, j, P int32
	var Q, R, S, T, U, V, W, X, q, Y, Z, aa, ab, ac, ad, ae int32
	var af, b, c, d, ag, u, f, k, ah, ai, aj, l, ak, al, v, am int32
	var w, an, x, g, n, ao, ap, aq, o, ar, as, at, y, au, z, av int32
	var A, B, h, p, aw, ax, ay, i, C, az, D int32
	_, _ = ak, as
	e = 0
	if l0 == e {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = Fn16077(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 24 {
		goto g
	}
	t = 24
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L+t)))
	j = N
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = Fn16077(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 22 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	q = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Fn16077(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 22 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b = j
	c = af
	d = q
c:
	if c == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ag
p:
	if 0 < u {
		goto q
	}
r:
	if b == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	x = an
t:
	if 0 < x {
		goto u
	}
v:
	if d == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	A = av
x:
	if A <= 0 {
		goto b
	}
	if l0 != 0 {
		goto y
	}
	B = 0
z:
	h = 0
A:
	p = 0
	if d == p {
		i = p
		goto d
	}
	if h < 0 {
		i = p
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= h {
		i = p
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+h<<2)))
	i = ay
d:
	if i != 0 {
		goto B
	}
C:
	C = h + 1
	if d == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	D = az
E:
	if C < D {
		h = C
		goto A
	}
b:
	return
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		b = e
		c = e
		d = e
		goto c
	}
	j = e
	goto i
a:
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = Fn16077(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 23 {
		goto F
	}
	t = 4
	goto h
G:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X != 0 {
		q = e
		goto l
	}
	b = j
	c = e
	d = e
	goto c
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = Fn16077(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 24 {
		goto G
	}
	goto k
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Fn16077(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 24 {
		b = j
		c = e
		d = q
		goto c
	}
	goto n
o:
	u = -1
	goto p
q:
	f = 0
H:
	k = 0
	if c == k {
		l = k
		goto e
	}
	if f < 0 {
		l = k
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= f {
		l = k
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+f<<2)))
	l = aj
e:
	ak = Fn17030(m, l, s, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = f + 1
	if c == 0 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	w = am
J:
	if v < w {
		f = v
		goto H
	}
	goto r
I:
	w = -1
	goto J
s:
	x = -1
	goto t
u:
	g = 0
K:
	n = 0
	if b == n {
		o = n
		goto f
	}
	if g < 0 {
		o = n
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao <= g {
		o = n
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+g<<2)))
	o = aq
f:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+16))
	as = Fn17030(m, ar, s, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = g + 1
	if b == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	z = au
M:
	if y < z {
		g = y
		goto K
	}
	goto v
L:
	z = -1
	goto M
w:
	A = -1
	goto x
y:
	B = l0 + 24
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = B
	goto C
D:
	D = -1
	goto E
}
func Fn16251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, h, x, c, o, b, y, z, A, p, i, B, C, D, e, E int32
	var q, r, F, f, k, g, s, l, j, G, H, I, d, J, t, u int32
	var K, L, N, O, P, Q, v, n int32
	var R, S, T, U, V, W int64
	w = m.G0
	h = w - 16
	m.G0 = h
	if l1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x
g:
	if c <= 1 {
		goto h
	}
	o = c
i:
	b = Fn15838(m, o*24+8, 8984578, 321)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	Fn16464(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	p = A & -2
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	if c <= 0 {
		goto c
	}
	i = 0
	if l1 == i {
		e = i
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= i {
		e = i
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+0)))
	e = D
d:
	R = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	q = 1
	r = E&q | p
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(r)
	if c == q {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = b + 44
	k = F
	g = 1
	s = r
k:
	l = f - 12
	j = 0
	if l1 == j {
		d = j
		goto b
	}
	if g < 0 {
		d = j
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= g {
		d = j
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	d = I
b:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = W
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = J&1 | s
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if k == u {
		goto l
	}
	v = g + 1
	if c != v {
		f = f + 24
		k = u
		g = v
		s = t
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = b
e:
	m.G0 = h + 16
	return n
f:
	c = -1
	goto g
h:
	o = 1
	goto i
a:
	return 0
j:
	n = 0
	goto e
l:
	Fn15841(m, b, 8984578, 332)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8984578, 333, 8441352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn16266(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	Fn14961(m, 55, 108, 9260172, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	goto e
}
func Fn16792(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, f, u, j, v, w, x, g, y, k, c, z, A int32
	var l, B, C, D, E, n, h, F, G, H, I, J, i, K, L, N int32
	var o, p, O, e, P, Q, R, S, T, q, U, V, d int32
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	j = Fn14340(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = l0 + base.B2i32(k == 45)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z != 48 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if A|32 != 120 {
		goto c
	}
	l = c + 2
	B = Fn14310(m, b+12, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = l
	h = B
f:
	if h != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14339(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8980752, 233, 9059843)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 34, 100, i, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = i
b:
	m.G0 = b + 16
	return d
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8980752, 204, 9059843)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 34, 109, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = f
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8980752, 209, 9059843)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 34, 524291, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = g
	goto b
i:
	if k == 45 {
		goto j
	}
	o = 1
k:
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn14034(m, O, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14339(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
n:
	d = e
	goto b
c:
	D = Fn14311(m, b+12, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = c
	h = D
	goto f
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n+h))))
	if F == 0 {
		goto i
	}
	goto h
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = base.B2i32(base.B2i32(N == 0) != 0)
	goto k
l:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8980752, 243, 9059843)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 101, q, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = p
	goto b
m:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V | 256
	goto n
}
func Fn16853(m *base.Module) int32 {
	a := m.M
	var o, c, b, p, q, k, r, f, g, s, h, t, l, u, v, w int32
	var n, x, d, e, y, z, i, A, B, C, D, E, F, G, H, I int32
	var J, K, L, j int32
	var N, O, P int64
	o = m.G0
	c = o - 32
	m.G0 = c
	b = Fn15839(m, 84, 8974803, 202)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	N = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	if b == 0 {
		j = 0
		goto c
	}
	k = Fn15775(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = 524303
	if k == 0 {
		d = f
		e = 213
		goto b
	}
	g = Fn16447(m, 10681)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		d = f
		e = 217
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = Fn16444(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		d = f
		e = 222
		goto b
	}
	l = Fn16940(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto h
	}
	v = Fn15809(m, 4, b, b+68)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		d = f
		e = 231
		goto b
	}
	n = Fn16041(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if n != 0 {
		goto i
	}
	d = f
	e = 237
b:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8974803, e, 8425299)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 11, d, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16941(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16448(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16448(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15778(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16043(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15841(m, b, 8974803, 251)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = i
c:
	m.G0 = c + 32
	return j
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	j = b
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 10682
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10683
	goto g
h:
	d = 524299
	e = 227
	goto b
}
func Fn17083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, r, d, s, t, h, u, v, w, i, x, j, k, y, z int32
	var e, b, A, l, B, f, C, D, E, F, n, G, o, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, c, g int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = Fn14336(m, q)
	a = m.M
	d = base.I32_div_s(r+7, int32(8))
	if d == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l3) < uint32(d) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 4 {
		goto g
	}
	T = Fn16371(m, l5, l4, l1, j, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
h:
	if c < 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
i:
	g = 1
b:
	return g
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8986340, 183, 8451664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 158, h, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto i
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8986340, 193, 8451664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 106, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = Fn14336(m, y)
	a = m.M
	e = base.I32_div_s(z+7, int32(8))
	b = Fn15838(m, e, 8986340, 201)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		g = 0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		o = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn15034(m, B, 9205303, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f != 0 {
		o = f
		goto c
	}
	Fn15841(m, b, 8986340, 206)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8986340, 207, 8451664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 786691, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = Fn16405(m, H, b, e, l4, l5, I, J, o, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn16371(m, e, b, l1, P, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15841(m, b, 8986340, 224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = Q
	goto h
j:
	Fn15841(m, b, 8986340, 219)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
}
func Fn17617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, k, r, l, h, d, e, w, x, y, s, z, A, B, f int32
	var g, t, u, i, j, n, C, D, E, F, G, o, H, I, J, K int32
	var p, L, N, O, P, Q, q, R, c int32
	b = 0
	v = m.G0
	k = v - 16
	m.G0 = k
	if l0 == b {
		goto g
	}
	if l1 == 0 {
		i = b
		j = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		i = b
		j = b
		goto d
	}
	l = l1
	h = r
	d = b
	e = b
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 115 {
	case 0:
		goto i
	default:
		f = d
		g = e
	case 5:
		goto j
	}
c:
	t = l + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = t
		h = u
		d = f
		e = g
		goto h
	}
	i = f
	j = g
d:
	n = 1
	if i|j == 0 {
		c = n
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = Fn15113(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
l:
	if i == 0 {
		goto e
	}
	H = Fn15914(m, i, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8973925, 465, 8530402)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 103, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = p
b:
	m.G0 = k + 16
	return c
g:
	c = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8963670, s, 8613480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	Fn14961(m, 57, 252, 8908320, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	goto b
j:
	y = Fn27948(m, 8685916, h+1)
	a = m.M
	if y != 0 {
		f = d
		g = e
		goto c
	}
	if e == 0 {
		f = d
		g = l
		goto c
	}
	s = 159
	goto f
i:
	x = Fn27948(m, 8774342, h+1)
	a = m.M
	if x != 0 {
		f = d
		g = e
		goto c
	}
	if d == 0 {
		f = l
		g = e
		goto c
	}
	s = 148
	goto f
a:
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	o = D
	goto l
e:
	if j == 0 {
		c = n
		goto b
	}
	N = Fn15914(m, j, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = n
		goto b
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8973925, 469, 8530402)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 103, q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn18101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1504, 8855384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1504, 8855384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1729, 8859574)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1729, 8859574)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1753, 8859658)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1753, 8859658)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, h, l, n, f, o, c, i, j, k, p, q, r, s, t int32
	var u, v, w, x, g, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, d int32
	e = m.G0
	b = e + -64
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	h = 0
g:
	if h == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if k == 0 {
		goto i
	}
	if l2&1 != 0 {
		goto j
	}
	if l2&2 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = Fn14268(m, l0, 9336486, e+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto c
	}
d:
	d = 0
b:
	m.G0 = b - -64
	return d
f:
	h = l0
	goto g
h:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8977638, 419, 8435506)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = f
		goto b
	}
a:
	return 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = Fn15133(m, l0, 9157923, k, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = base.B2i32(J != 0)
	goto b
i:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977638, 429, 8435506)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn14961(m, 57, 128, 8838898, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
j:
	if i == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	g = 0
	y = Fn14268(m, l0, 9336466, e+-16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		d = g
		goto b
	}
	if j != 0 {
		goto l
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = Fn15133(m, l0, 9156766, i, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = g
		goto b
	}
	goto c
k:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977638, 436, 8435506)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	Fn14961(m, 57, 128, 8838898, e+-32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
l:
	A = Fn15133(m, l0, 9157837, j, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = g
		goto b
	}
	goto e
	goto e
}
func Fn18482(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, u, c, v, h, j, w, d, i, k, x, l, e, y, z int32
	var A, n, o, p, q, B, r, s, C, t, f, D, E, F, G, H int32
	var I, J, K, L, N int32
	var O, P, Q, R int64
	g = 0
	b = Fn15839(m, 40, 8982879, 306)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	t = g
f:
	return t
b:
	Fn15841(m, 0, 8982879, 289)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15176(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15176(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15012(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15843(m, J, K, 8982879, 293)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15841(m, b, 8982879, 295)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return 0
	}
a:
	return 0
e:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto g
	}
	d = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	q = Fn15855(m, o, p, 8982879, 335)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		f = d
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		goto m
	}
d:
	t = b
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = j + 1
	if base.B2i32(0 < j) == 0 {
		f = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = w
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = k + 1
	if base.B2i32(0 < k) == 0 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = x
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z + 1
	goto o
m:
	s = Fn15852(m, r, 8982879, 341)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		f = d
		goto b
	}
	goto d
	goto d
}
func Fn18541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, e, i, o, g, p, q, d, r, s, j, t, f, u, v int32
	var k, w, x, y, l, z, A, B, C, D, E, F, h, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, b int32
	c = 0
	n = m.G0
	e = n + -64
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = o
d:
	p = Fn18542(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		b = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch A - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn15111(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h <= 0 {
		b = c
		goto b
	}
	H = Fn18543(m, g, d, F, E, f, D, e, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		b = c
		goto b
	}
	J = Fn18544(m, d, e, h, C, B, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15844(m, e, 64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = J
b:
	m.G0 = e - -64
	return b
c:
	g = 0
	goto d
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8984167, 243, 8777910)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 129, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = c
	goto b
f:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8984167, 247, 8777910)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 128, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = c
	goto b
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8984167, 251, 8777910)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 105, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = c
	goto b
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	V = Fn18544(m, d, f, S, T, U, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = V
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = Fn18543(m, g, d, N, O, f, P, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = Q
	goto b
}
func Fn18544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, t, b, d, u, o, h, c, v, w, x, y, z, A, B, C int32
	var D, E, i, p, j, l, F, n, G, H, I, J, K, L, N, O int32
	var P, Q, q, k, r, s, f, R, S, g int32
	e = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	d = Fn15111(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d <= 0 {
		goto e
	}
	o = base.I32_div_u_s(l6, d)
	if l5 == 0 {
		g = e
		goto c
	}
	h = o + base.B2i32(l6 != o*d)
	if 255 < uint32(h) {
		g = e
		goto c
	}
	c = Fn15715(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	w = Fn15711(m, c, l1, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = e
		goto d
	}
	if h == 0 {
		goto f
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	z = Fn15712(m, c, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = Fn15712(m, c, b+15, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = Fn15713(m, c, b+16, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	if uint32(d) < uint32(l6) {
		goto g
	}
	i = l6
h:
	if i != 0 {
		goto i
	}
j:
	p = 1
	if h == p {
		f = p
		goto d
	}
	j = i
	l = 1
k:
	F = l + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(F)
	n = 0
	G = Fn15711(m, c, n, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	I = Fn15712(m, c, b+16, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = Fn15712(m, c, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = Fn15712(m, c, b+15, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = Fn15713(m, c, b+16, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	q = l6 - j
	if uint32(d) < uint32(q) {
		goto l
	}
	k = q
m:
	if k != 0 {
		goto n
	}
o:
	r = 1
	s = l + r
	if uint32(s) < uint32(h) {
		j = j + k
		l = s
		goto k
	}
	f = r
d:
	Fn15844(m, b+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15716(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = f
c:
	m.G0 = b + 80
	return g
a:
	return 0
e:
	g = e
	goto c
f:
	f = 1
	goto d
b:
	f = 0
	goto d
g:
	i = d
	goto h
i:
	base.MemoryCopy(m, l5, b+16, i)
	goto j
l:
	k = d
	goto m
n:
	base.MemoryCopy(m, j+l5, b+16, k)
	goto o
}
func Fn18663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, v, c, w, x, j, y, i, z, A, B, C, D, q, k, h int32
	var E, b, F, G, H, I, r, J, s, d, K, L, N, O, n, P int32
	var Q, R, S, T, o, t, p, u, e, f, g, U, V, W int32
	l = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	w = Fn15490(m, l0, l1, l2, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		p = l
		goto c
	}
	j = Fn15489(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	i = Fn15488(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	if l3 != 0 {
		goto g
	}
h:
	C = Fn15492(m, i, c+16, c+12, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		o = i
		goto d
	}
	q = i
	k = l5
	h = l6
i:
	Fn15487(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = Fn15488(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = Fn15491(m, b, c+16, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		p = b
		goto c
	}
	if uint32(h) <= uint32(j) {
		d = 0
		goto f
	}
	r = Fn15488(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 0
	e = s
	f = s
	g = b
b:
	Fn15487(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15487(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15844(m, c+16, 64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = c + 80
	return e
c:
	u = 0
	e = u
	f = u
	g = p
	goto b
a:
	return 0
e:
	p = l
	goto c
d:
	t = 0
	e = t
	f = o
	g = t
	goto b
g:
	A = Fn15491(m, i, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		o = i
		goto d
	}
	goto h
k:
	e = n
	f = d
	g = 0
	goto b
j:
	o = 0
	goto d
f:
	if l3 == 0 {
		goto l
	}
	K = Fn15491(m, b, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = 0
		f = d
		g = b
		goto b
	}
l:
	if uint32(h) <= uint32(j) {
		goto m
	}
	n = 0
	P = Fn15492(m, b, k, n, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = n
		f = d
		g = b
		goto b
	}
	Fn15487(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn15492(m, d, c+16, c+12, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		q = d
		k = k + j
		h = h - j
		goto i
	}
	goto k
m:
	N = Fn15492(m, b, c+16, c+12, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	if h != 0 {
		goto o
	}
p:
	e = 1
	f = d
	g = b
	goto b
n:
	e = 0
	f = d
	g = b
	goto b
o:
	base.MemoryCopy(m, k, c+16, h)
	goto p
}
func Fn18731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, Y, Z, aa, c, ab, ac, z, ad, A, ae, af, ag, B, ah, C int32
	var ai, b, aj, ak, j, al, e, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, D, E, ax, F, k, ay, f, G, g, l, n, H, I, az int32
	var aA, o, p, q, J, aB, aC, r, aD, aE, K, L, aF, aG, N, aH int32
	var O, aI, P, aJ, Q, s, aK, h, R, i, t, u, S, T, aL, aM int32
	var v, w, x, U, aN, aO, y, aP, aQ, V, W, aR, d int32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		d = -2
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = Fn14336(m, Z)
	a = m.M
	c = base.I32_div_s(aa+7, int32(8))
	if l1 == 0 {
		goto k
	}
	if l2 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(ae) {
		goto d
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8980184, 317, 8789362)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 217, B, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
b:
	return d
k:
	if c == 0 {
		goto l
	}
	A = 0
	if l2|l4 == A {
		d = A
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	if l4 == 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	return 1
l:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8980184, 299, 8789362)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 158, z, z)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return 0
	}
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto n
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = Fn14314(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	d = 0
	goto b
o:
	Fn14317(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = Fn14319(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ao = Fn14344(m, j, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
	aq = Fn14430(m, j, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	as = Fn14681(m, e, j, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	au = Fn14429(m, e, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	if c < 0 {
		goto q
	}
	aw = Fn14352(m, e, l3, c, 0, 1)
	a = m.M
	D = aw
r:
	if b != 0 {
		goto s
	}
e:
	Fn14316(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if c != D {
		d = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn16371(m, c, l3, l1, aG, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = 0
	if base.B2i32(O < N)&base.B2i32(c == N) == O {
		goto t
	}
	if l2 != 0 {
		goto u
	}
v:
	if l4 == 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	return 1
c:
	if b != 0 {
		goto w
	}
f:
	Fn14316(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
q:
	D = -1
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E != 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = ax - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(ay+F<<2)))
	if uint32(k) <= uint32(f) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G - g
	l = 1
	n = (G - l) & 15
	if g&l == 0 {
		o = g
		p = n
		goto h
	}
	H = 1
	I = g - H
	if n != 0 {
		o = I
		p = n - H
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	o = I
	p = 15
h:
	if k == f+l {
		goto g
	}
	q = p
	J = o
y:
	if q == 0 {
		goto z
	}
	r = q - 1
A:
	if r != 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	K = 15
C:
	L = J - 2
	if L != 0 {
		q = K
		J = L
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E - 1
	goto e
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	r = 15
	goto A
B:
	K = r - 1
	goto C
t:
	Fn15844(m, l3, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(aK+Q<<2)))
	if uint32(s) <= uint32(h) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = s - h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R - i
	t = 1
	u = (R - t) & 15
	if i&t == 0 {
		v = i
		w = u
		goto j
	}
	S = 1
	T = i - S
	if u != 0 {
		v = T
		w = u - S
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	v = T
	w = 15
j:
	if s == h+t {
		goto i
	}
	x = w
	U = v
E:
	if x == 0 {
		goto F
	}
	y = x - 1
G:
	if y != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	V = 15
I:
	W = U - 2
	if W != 0 {
		x = V
		U = W
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P - 1
	goto f
F:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	y = 15
	goto G
H:
	V = y - 1
	goto I
}
func Fn18906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, q, g, N, O, h, r, P, d, Q, R, S, c, f, T, p int32
	var U, s, V, W, X, t, i, Y, u, j, v, w, Z, x, aa, y int32
	var ab, ac, z, A, B, ad, ae, C, k, af, D, l, E, F, ag, G int32
	var ah, H, ai, aj, I, J, K, L, e, ak, al, n, o int32
	b = 0
	if l0 == b {
		o = b
		goto c
	}
	q = l1 & 3
	if q == 0 {
		goto f
	}
	g = 0
	if l1&3 == g {
		h = g
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if N == 0 {
		h = g
		goto d
	}
	if l1&1 != 0 {
		goto g
	}
h:
	h = 1
d:
	if h == 0 {
		o = b
		goto c
	}
	if q != 3 {
		o = 1
		goto c
	}
	r = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if Q == r {
		n = b
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if R == 0 {
		n = b
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(S)+24))
	f = Fn15743(m, c<<1, 1024, 8972953, 402)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if f == 0 {
		n = b
		goto e
	}
	p = Fn15015(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if p == 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	s = f + c<<10
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	V = Fn17677(m, l0, p, d+8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		e = b
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c != X {
		e = b
		goto a
	}
	if c != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = base.B2i32(ae == 0)
a:
	Fn15016(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	Fn15843(m, f, c<<11, 8972953, 417)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	n = e
e:
	m.G0 = d + 16
	o = n
c:
	return o
f:
	return 1
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if O == 0 {
		h = g
		goto d
	}
	goto h
b:
	return 0
j:
	C = c
	k = 0
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = 0
	l = D
	E = D
l:
	F = k + s + l
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = af + k + l
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F+H))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	I = E | (ag ^ ah) | (ai ^ aj)
	J = l + 2
	if 1024 != J {
		l = J
		E = I
		goto l
	}
	if I == 0 {
		goto m
	}
	e = 0
	goto a
i:
	t = c
	i = r
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	u = 0
	j = u
	v = u
o:
	w = i + f + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = Y + i + j
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	z = v | (Z ^ aa) | (ab ^ ac)
	A = j + 2
	if 1024 != A {
		j = A
		v = z
		goto o
	}
	if z != 0 {
		e = b
		goto a
	}
	B = t - 1
	if B != 0 {
		t = B
		i = i + 1024
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c != ad {
		e = b
		goto a
	}
	goto j
m:
	K = 1
	L = C - K
	if L != 0 {
		C = L
		k = k + 1024
		goto k
	}
	e = K
	goto a
}
func Fn18973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, e, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, g, h, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, c int32
	i = m.G0
	b = i - 48
	m.G0 = b
	j = Fn18962(m, l0, b+40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = Fn15926(m, f, b+32, n, b+36)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if q != r {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y + 1
d:
	d = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = Fn15926(m, h, b+32, A, b+36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if D == E {
		goto f
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975754, 205, 8993106)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	Fn14961(m, 57, 786691, 8428377, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
b:
	m.G0 = b + 48
	return c
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L + 1
	c = d
	goto b
e:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975754, 191, 8993106)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	Fn14961(m, 57, 786691, 8429368, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, r, b, e, d, s, f, t, k, u, v, w, l, x, y, z int32
	var i, g, h, A, B, C, D, E, F, G, H, I, n, J, K, L int32
	var N, o, O, P, p, q, Q, R, S, T, U, c int32
	j = l2
	r = m.G0
	b = r - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(s)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	t = f << 3
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(t)
	k = 5
	u = int32(uint32(f) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(u)
	v = int32(uint32(f) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	w = int32(uint32(f) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(w)
	if j != 255 {
		goto d
	}
	l = k
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Fn15022(m, d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	i = e + 238
	g = f
	h = l1
g:
	A = Fn15023(m, d, b+10, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	C = Fn15023(m, d, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	if l5 == 0 {
		goto c
	}
	E = Fn15023(m, d, l5, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	l = 6
	goto e
a:
	return 0
f:
	c = 0
	goto b
j:
	c = 0
	goto b
h:
	c = 0
	goto b
i:
	c = 0
	goto b
c:
	if l7 == 0 {
		goto k
	}
	G = Fn15023(m, d, l7, l8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = 0
		goto b
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(g) < uint32(I) {
		goto l
	}
	o = 0
	O = Fn15024(m, d, h, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = g - p
	if q == 0 {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	R = Q + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = Fn15022(m, d, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		g = q
		h = h + p
		goto g
	}
	goto j
l:
	n = 0
	J = Fn15024(m, d, i, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = n
		goto b
	}
	if g != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15844(m, i, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 1
	goto b
n:
	base.MemoryCopy(m, h, i, g)
	goto o
m:
	c = 1
	goto b
}
func Fn19581(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, e, i, s, j, k, l, t, n, d, u, v, w, o, x int32
	var c, y, z, A, B, p, C, D, f, E, g, F, h, G, H, I int32
	var J, K, L, N, O, P, Q int32
	var q int64
	b = Fn15839(m, 344, 8983556, 358)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	return 0
a:
	return 0
e:
	base.MemoryCopy(m, b, l0, int32(344))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto g
	}
	j = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto i
	}
j:
	n = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if d != 0 {
		goto k
	}
	o = n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if x != 0 {
		goto m
	}
	p = n
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	f = Fn15838(m, D, 8983556, 391)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	if f == 0 {
		h = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	if g == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	base.MemoryCopy(m, f, F, g)
d:
	return b
b:
	Fn15016(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn15012(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14757(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, L, 8983556, 348)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15841(m, O, 8983556, 349)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8983556, 350)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
c:
	h = 0
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i + 1
	if base.B2i32(0 < i) == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = s
	goto h
i:
	l = Fn15852(m, k, 8983556, 374)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l == 0 {
		goto c
	}
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	o = w
	goto l
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v + 1
	goto p
m:
	c = Fn15015(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	A = Fn15030(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		h = c
		goto b
	}
	p = c
	goto n
}
func Fn19932(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, p, q, r, s, j, t, u, v, d, w, x, y, z, A, e int32
	var B, C, D, f, E, F, G, H, g, h, b, I int32
	var k, l, n, o, c int64
	_ = C
	i = 0
	if l0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	if r != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[114]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
g:
	if g != 0 {
		b = g
		goto c
	}
	h = 0
d:
	return h
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	return b
e:
	p = Fn19876(m, l0, 40)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto g
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	j = m.T0[s].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(u) <= 39 {
		goto h
	}
i:
	k = *(*int64)(unsafe.Add(a, _consts[116]))
	if k <= 0 {
		goto b
	}
	l = base.I64_extend_i32_s(j)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if k-l <= n {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
b:
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		h = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	e = y + A
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(B) < uint32(e) {
		goto k
	}
l:
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	f = D + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = f
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(E) < uint32(f) {
		goto m
	}
n:
	b = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[115])) = 40
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[123]))
	if o == 0 {
		goto b
	}
	if n < o-l {
		goto b
	}
	h = i
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[120])) = e
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[122])) = f
	goto n
}
func Fn20184(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, p, g, c, h, q, r, s, t, u, v, w, x, y, z, i int32
	var j, b, k, d, l, A, B, C, D, E, F, G, H, I, J, e int32
	var K int32
	var L, n, f int64
	_, _, _, _ = u, w, E, G
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < L {
		goto d
	}
e:
	K = m.G0
	m.G0 = K + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		goto f
	}
	n = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	j = l0 + 12
	f = n
g:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b != 0 {
		goto h
	}
i:
	if b == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto m
	}
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	e = i
	goto b
m:
	c = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if q != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto o
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 25702016
		v = *(*int32)(unsafe.Add(a, _consts[117]))
		*(*int32)(unsafe.Add(a, _consts[117])) = v - s
		w = 25702052
		x = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, _consts[121])) = x - 1
		goto q
	}
a:
	return 0
h:
	if f < l1 {
		j = b
		f = f + n
		goto g
	}
	goto i
j:
	e = 0
	goto b
k:
	d = k
r:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, _consts[112]))
	if A != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto r
	}
	goto l
s:
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = H - 1
	goto t
}
func Fn20198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, E, b, c, w, x, y, z, A, d, F, G, H, B, C, D int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	f = e & 255
	if 0 <= e {
		b = f
		c = l1
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = l1 + 1
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = l1 + 2
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				l = k&127 | j<<7
				if 0 <= k {
					b = l
					c = l1 + 3
				} else {
					n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					o = n&127 | l<<7
					if 0 <= n {
						b = o
						c = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						q = p&127 | o<<7
						if 0 <= p {
							b = q
							c = l1 + 5
						} else {
							r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							s = r&127 | q<<7
							if 0 <= r {
								b = s
								c = l1 + 6
							} else {
								t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								u = 7
								v = t&127 | s<<(uint(u)%32)
								if 0 <= t {
									b = v
									c = l1 + u
								} else {
									E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									b = E&127 | v<<7
									c = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	w = c + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(x) {
		y = 4
		z = b - l1 + w
		if uint32(z) <= uint32(y) {
			A = y
		} else {
			A = z
		}
		D = A
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		G = *(*int32)(unsafe.Add(a, uint32(F)+40))
		H = base.I32_rem_u_s(b-d, G-4)
		B = d + H
		if uint32(x) < uint32(B) {
			C = d
		} else {
			C = B
		}
		D = w - l1 + C + 4
	}
	return D & 65535
}
func Fn20375(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, i, j, k, l, n, o, p, q, r, s, e, t, b int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	var f int64
	_, _, _, _ = n, p, F, H
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if g != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto g
	}
h:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = h - 8
	f = *(*int64)(unsafe.Add(a, uint32(d)))
	if 2 <= uint64(f) {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	if i != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
l:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(d))) = f - 1
	goto l
j:
	j = *(*int32)(unsafe.Add(a, _consts[119]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 25702016
		o = *(*int32)(unsafe.Add(a, _consts[117]))
		*(*int32)(unsafe.Add(a, _consts[117])) = o - k
		p = 25702052
		q = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, _consts[121])) = q - 1
		goto k
	}
a:
	return
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(u) <= uint32(b) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(v) <= uint32(b) {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
c:
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	if B != 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if z == 0 {
		goto c
	}
	Fn19856(m, c, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
n:
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25702016
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = G - D
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = I - 1
	goto o
}
func Fn20439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, g, p, q, r, s, h, t, u, v, c, w, x, y, z, A int32
	var d, B, C, D, e, E, F, G, H, f, b, I int32
	var i, j, k, l, n, J int64
	_ = C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if o == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	if r != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[114]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = G
g:
	if f == 0 {
		goto a
	}
	b = f
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = J
	I = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = b
a:
	return
e:
	p = Fn19876(m, g, 16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = p
		goto g
	}
b:
	return
f:
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	h = m.T0[s].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(u) <= 15 {
		goto h
	}
i:
	i = *(*int64)(unsafe.Add(a, _consts[116]))
	if i <= 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h)
	k = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if i-j <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
c:
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	d = y + A
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(B) < uint32(d) {
		goto k
	}
l:
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	e = D + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = e
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(e) <= uint32(E) {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = e
	b = c
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[115])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	l = *(*int64)(unsafe.Add(a, _consts[123]))
	if l == 0 {
		goto c
	}
	if k < l-j {
		goto c
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	goto l
}
func Fn20478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, j, p, q, r, s, t, u, v, w, k, l, g, x, y int32
	var z, A, c, B, C, n, f, D, o, h, E, F, G, H, I, d int32
	var i, J int32
	_, _ = y, F
	e = l4
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+95)))
	if p != 0 {
		goto b
	}
	if l2 == 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<4)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn20637(m, l0, l2, t, base.B2i32(e == 116), u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if w&128 == 0 {
		goto c
	}
	n = l3 + 8
d:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if D&3 != 2 {
		n = f + 20
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E <= h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = I + h*20
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i)
	Fn20577(m, l0, f)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
c:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+36)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(x <= g) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = g + 1
		A = *(*int32)(unsafe.Add(a, uint32(b)+104))
		c = A + g*20
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
		B = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(B)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
		C = 253
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(C)
		return
	}
	y = Fn20049(m, b, e, l1, l, l2, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	F = Fn20060(m, b, e, l1, o, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn20577(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn20526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, c, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, h, D, i, E, e, F, d, G, j, H, I int32
	var J, K, f int32
	_, _ = x, z
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if g&1 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
c:
	if l3 != 0 {
		goto i
	}
	e = l2
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn19876(m, F, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	if d == 0 {
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	K = J | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = 1
f:
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	k = g & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(k)
	goto c
d:
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if t != 0 {
		goto l
	}
m:
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if r == 0 {
		goto d
	}
	Fn19856(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
a:
	return 0
l:
	u = *(*int32)(unsafe.Add(a, _consts[119]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = A - 1
	goto m
i:
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20512(m, D, l2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		f = h
		goto f
	}
	e = i
	goto j
k:
	j = 0
	if e == j {
		f = j
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20320(m, H, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
}
func Fn20869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, u, v, g, w, c, d, e, l, n, x, o, p, q, y int32
	var h, i, j, r, z, A, s, t, k, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = F, H
	if l1 == 186 {
		goto c
	}
	f = l3 + 1
	b = Fn19863(m, base.I64_extend_i32_s(f))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
	if w < 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	h = b
	i = l4
l:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == r {
		goto m
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[126]))))
	s = z - A
	if s != 0 {
		k = s
		goto b
	}
n:
	t = 1
	h = h + t
	i = i + t
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
a:
	return 0
d:
	Fn19997(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 7
e:
	base.MemoryFill(m, b, int32(0), f)
	goto f
g:
	base.MemoryCopy(m, b, l2, l3)
	goto h
i:
	if g == 91 {
		goto o
	}
	c = g
p:
	d = 1
	e = b
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+b))))
	if c == l {
		goto r
	}
	o = l
	p = d
s:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	q = 1
	d = p + q
	e = e + q
	goto q
o:
	c = 93
	goto p
t:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	goto j
r:
	n = d + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if x != c {
		goto t
	}
	o = c
	p = n
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	if B != 0 {
		goto u
	}
v:
	J = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
k:
	k = 1
	goto b
m:
	if j != 0 {
		goto n
	}
	k = 0
	goto b
u:
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25702016
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = G - D
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = I - 1
	goto v
}
func Fn20920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, ay, n, az, g, aA, E, s, F, G, aB, aC, aD, aE, t, A int32
	var aF, H, x, aG, I, aH, b, y, aI, aJ, h, k, J, u, c, K int32
	var L, N, O, aK, P, Q, aL, aM, R, S, aN, aO, aP, aQ, T, U int32
	var aR, V, aS, W, aT, X, aU, Y, aV, aW, aX, aY, o, p, aZ, Z int32
	var aa, e, B, a0, ab, j, ac, ad, i, l, ae, v, d, af, ag, ah int32
	var ai, a1, aj, ak, a2, a3, al, am, a4, a5, a6, a7, an, ao, a8, ap int32
	var a9, aq, ba, ar, bb, as, bc, bd, be, bf, q, r, bg, at, au, f int32
	var bh, av, z, bi, bj, bk, bl int32
	var C, aw, ax, w int64
	D = 0
	C = 0
	ay = m.G0
	n = ay - 16
	m.G0 = n
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn20914(m, l0, az, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if g != 0 {
		goto j
	}
k:
	m.G0 = n + 16
	return
c:
	return
j:
	E = 1
	if l1 != 2 {
		b = D
		y = E
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if s == 0 {
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	G = 514
	if F&G != G {
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if aB != 1 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = aC
l:
	if t == 0 {
		goto d
	}
	A = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF != 36 {
		goto m
	}
	H = t + 1
n:
	x = Fn20376(m, g, A, H, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if uint32(x) < 4294967291 {
		goto o
	}
	I = 0
	if x == -2 {
		b = A
		y = I
		goto g
	}
	Fn20387(m, l0, t, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	b = A
	y = I
g:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+b))))
	if aJ&15 != 11 {
		w = C
		goto h
	}
	h = n + 12
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(k) <= uint32(b) {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = u + b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = int32(uint32(K) >> 4)
	if uint32(K) <= 191 {
		o = L
		p = 1
		goto e
	}
	switch L - 12 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	T = b + 8
	if uint32(k) <= uint32(T) {
		goto t
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if aR != 0 {
		goto u
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aS != 0 {
		goto v
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if aT != 0 {
		goto w
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if aU != 0 {
		goto x
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(T+u))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	o = aV | (aW<<16 | aX<<24 | aY<<8)
	p = 9
e:
	aw = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(o) + base.I64_extend_i32_u(b))
	if uint64(base.I64_extend_i32_u(k)) < uint64(aw) {
		goto y
	}
z:
	Z = o
	aa = p
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	e = aa
a:
	if e == 0 {
		w = C
		goto h
	}
	B = e + b
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = B + a0
	if uint32(ab) <= uint32(B) {
		w = C
		goto h
	}
	j = B
	ac = 0
B:
	ad = ac + 1
	i = n + 12
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(l) <= uint32(j) {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	d = v + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = int32(uint32(af) >> 4)
	if uint32(af) <= 191 {
		q = ag
		r = 1
		goto f
	}
	switch ag - 12 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	an = j + 8
	if uint32(l) <= uint32(an) {
		goto G
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if a8 != 0 {
		goto H
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if a9 != 0 {
		goto I
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ba != 0 {
		goto J
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if bb != 0 {
		goto K
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an+v))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	q = bc | (bd<<16 | be<<24 | bf<<8)
	r = 9
f:
	ax = base.I64_extend_i32_u(r) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(j))
	if uint64(base.I64_extend_i32_u(l)) < uint64(ax) {
		goto L
	}
M:
	at = q
	au = r
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	f = au
b:
	if f == 0 {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = bh + (f + j)
	if uint32(av) < uint32(ab) {
		j = av
		ac = ad
		goto B
	}
O:
	w = base.I64_extend_i32_u(ad)
h:
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if bi&144 != 0 {
		goto P
	}
	bk = 4
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(z))) = w
d:
	Fn20410(m, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	goto k
i:
	if F&1 != 0 {
		goto d
	}
	aD = Fn19870(m, s, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	t = aD
	goto l
m:
	H = 9136402
	goto n
o:
	b = x
	y = E
	goto g
p:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	e = J
	goto a
s:
	R = b + 4
	if uint32(k) <= uint32(R) {
		goto Q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R+u))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	o = aN | (aO<<16 | aP<<24 | aQ<<8)
	p = 5
	goto e
r:
	P = b + 2
	if uint32(k) <= uint32(P) {
		goto R
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(P+u))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = aL | aM<<8
	p = 3
	goto e
q:
	N = b + 1
	if !(uint32(k) <= uint32(N)) {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(N+u))))
		o = aK
		p = 2
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	e = O
	goto a
R:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	e = Q
	goto a
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	e = S
	goto a
t:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	e = U
	goto a
u:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	e = V
	goto a
v:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	e = W
	goto a
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	e = X
	goto a
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	e = Y
	goto a
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint64(base.I64_extend_i32_u(k-aZ)) < uint64(aw) {
		Z = 0
		aa = 0
		goto A
	}
	goto z
C:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	f = ae
	goto b
F:
	al = j + 4
	if uint32(l) <= uint32(al) {
		goto S
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+v))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	q = a4 | (a5<<16 | a6<<24 | a7<<8)
	r = 5
	goto f
E:
	aj = j + 2
	if uint32(l) <= uint32(aj) {
		goto T
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+v))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	q = a2 | a3<<8
	r = 3
	goto f
D:
	ah = j + 1
	if !(uint32(l) <= uint32(ah)) {
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+v))))
		q = a1
		r = 2
		goto f
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	f = ai
	goto b
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	f = ak
	goto b
S:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	f = am
	goto b
G:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	f = ao
	goto b
H:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	f = ap
	goto b
I:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	f = aq
	goto b
J:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	f = ar
	goto b
K:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	f = as
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint64(base.I64_extend_i32_u(l-bg)) < uint64(ax) {
		at = 0
		au = 0
		goto N
	}
	goto M
P:
	Fn19920(m, z, w)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn21062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, c, j, k, l, n, o, p, q, r, s, t, b, u, d int32
	var f, v, w, g, x, e, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U int32
	_, _, _, _, _, _ = o, q, C, E, N, P
	switch l0 - 17 {
	case 0, 1, 2:
		goto c
	case 3, 4:
		goto d
	case 5, 6:
		goto e
	case 7:
		goto f
	default:
	}
b:
	return
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21058(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < u {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	if I != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	if j != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21000(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
m:
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25702016
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = p - l
	q = 25702052
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = r - 1
	goto n
g:
	d = b + 12
	f = 0
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn21058(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = f + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g < x {
		d = d + 4
		f = g
		goto o
	}
	goto h
i:
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	if y != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
p:
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = F - 1
	goto q
k:
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25702016
	O = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = O - K
	P = 25702052
	Q = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = Q - 1
	goto l
}
func Fn21069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var o, y, z, p, q, A, k, r, e, g, B, C, D, s, E, F int32
	var b, t, u, c, l, v, h, G, H, I, J, d, w, f, K, L int32
	var x, N int32
	var O, n, i, j, P int64
	o = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < o {
		goto f
	}
	p = l1 + 40
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q <= 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	k = p
	r = o
	e = q
h:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B != 0 {
		b = e
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if n == O {
		goto d
	}
	if l2 == 0 {
		b = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto i
	}
	if n <= l3 {
		b = e
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = m.T0[D].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, g, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = F
a:
	t = r + 1
	if t < b {
		k = k + 4
		r = t
		e = b
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b < 2 {
		f = u
		goto e
	}
	c = u
	l = l1 + 44
	v = b - 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G != 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(h)+24))
	j = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto m
	}
	if i < j {
		d = c
		goto b
	}
	if j < i {
		goto c
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J != 0 {
		d = c
		goto b
	}
c:
	d = h
b:
	w = v - 1
	if w != 0 {
		c = d
		l = l + 4
		v = w
		goto l
	}
	f = d
e:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	P = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = P
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	x = 0
o:
	N = m.G0
	m.G0 = N + 32
	return x
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	f = A
	goto e
i:
	if n < l3 {
		goto d
	}
	b = e
	goto a
j:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	x = s
	goto o
m:
	if j < i {
		d = c
		goto b
	}
	if j <= i {
		goto n
	}
	goto c
	goto c
}
func Fn21261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, d, r, s, t, u, h, v, w, x, e, y, z, A, B int32
	var C, f, D, E, F, g, G, H, i, I, b, j, J, c, K int32
	var k, l, n, o int64
	_ = E
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	d = 7
	r = Fn19861(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if t != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[114]))
	i = m.T0[H].(func(*base.Module, int32) int32)(m, 1360)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	b = i
d:
	j = 0
	base.MemoryFill(m, b, j, int32(1360))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	c = j
b:
	K = m.G0
	m.G0 = K + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, _consts[113]))
	h = m.T0[u].(func(*base.Module, int32) int32)(m, 1360)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(w) <= 1359 {
		goto g
	}
h:
	k = *(*int64)(unsafe.Add(a, _consts[116]))
	if k <= 0 {
		goto c
	}
	l = base.I64_extend_i32_s(h)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if k-l <= n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	f = A + C
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(D) < uint32(f) {
		goto j
	}
k:
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	g = F + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = g
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(g) <= uint32(G) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	b = e
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[115])) = 1360
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[123]))
	if o == 0 {
		goto c
	}
	if n < o-l {
		goto c
	}
	c = d
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	goto k
}
func Fn21263(m *base.Module, l0 int32) {
	a := m.M
	var c, h, o, i, d, p, q, r, s, t, u, v, w, x, y, j int32
	var b, e, z, k, A, f, B, C, D, E, F, g, G, H, I, J int32
	var K, L, N, O, P, Q, l int32
	var R, n int64
	_, _, _, _, _ = t, v, E, K, N
	c = 0
c:
	h = l0 + c
	Fn21267(m, h+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = h + 20
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = c + 40
	if j != 1280 {
		c = j
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < R {
		goto f
	}
g:
	k = Fn19915(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(B)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	C = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if k == f {
		goto h
	}
i:
	E = Fn19916(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1296)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	if g != 0 {
		goto j
	}
k:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = l
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	if p != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
l:
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = w - 1
	goto m
f:
	Fn19914(m, e, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if D == 0 {
		goto b
	}
	goto i
j:
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	if G != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
n:
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = O - 1
	goto o
}
func Fn21393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, h, x, i, y, c, j, z, k, A, B, C, D, E, F int32
	var l, n, G, H, I, d, o, e, J, p, K, L, N, q, O, P int32
	var Q, r, s, R, t, S, T, U, u, V, W, X, f, g, Y, v int32
	var Z int32
	var aa int64
	_ = G
	w = m.G0
	b = w - 16
	m.G0 = b
	h = l1 + 224
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	if aa <= 0 {
		goto f
	}
	i = 1
g:
	if i == 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if c&2097152 == 0 {
		goto j
	}
	e = c
k:
	if e&4194304 != 0 {
		goto l
	}
	if e&1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+0)+192))
	if p != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	q = int32(uint32(N&16) >> 4)
n:
	if q == 0 {
		goto b
	}
	O = Fn21296(m, l0, 0, b+15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = base.B2i32(O != 0)
o:
	s = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	if R&1 != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)+192))
	if t != 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	u = int32(uint32(U&16) >> 4)
r:
	if u == 0 {
		f = s
		g = 1
		goto c
	}
	V = Fn21296(m, l0, 1, b+14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	f = base.B2i32(V != 0)
	g = X
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	v = (Y&g | (f | r)) & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(v)
	if v == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = Z | 4194304
d:
	m.G0 = b + 16
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < x)
	goto g
h:
	Fn21382(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto i
	}
a:
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		d = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if k == 0 {
		d = c
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if A&2 != 0 {
		goto s
	}
	l = k
	n = c
t:
	G = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(uint32(n&524288)>>19))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	d = I
e:
	o = d | 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = o
	e = o
	goto k
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = 2000
	Fn21702(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	l = E
	n = F
	goto t
l:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	goto d
b:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Q)
	r = 0
	goto o
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	q = K & 1
	goto n
p:
	f = s
	g = 1
	goto c
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	u = S & 1
	goto r
}
func Fn21676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, b, p, q, i, j, r, s, k, g, t, e, u, v, w int32
	var f, x, y, c, z, l, A, B, C, D, E, h, n, F, G, H int32
	var I int64
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if q != 0 {
		goto a
	}
	i = b + 288
	j = int32(uint32(l1) >> 6)
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(j) < uint32(r) {
		goto f
	}
	k = 0
g:
	if k == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if g == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(v) < 128 {
		c = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[127]))
	f = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 1, 1036)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if f == 0 {
		c = 0
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f
	c = f
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if z&8 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	if C <= 0 {
		goto c
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn21455(m, l0, 8431587, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 3
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	H = G | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(H)
a:
	m.G0 = d + 16
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(s+j<<3)))
	k = base.I32_wrap_i64(int64(uint64(I)>>(uint(base.I64_extend_i32_u(l1))%64))) & 1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 1, 1036)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if e == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	c = e
	goto b
d:
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if A <= 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	if 0 < B {
		goto j
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 127 < uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + 1
	n = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	goto e
}
func Fn21706(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.M
	var q, a, r, s, c, t, u, v, f, w, x, y int32
	var g, h, i, j, k, d, e, l, n, o, p int64
	_, _, _ = r, u, x
	q = m.G0
	a = q - 80
	m.G0 = a
	if 100000 <= l0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a))) = l0
	r = Fn21616(m, l1, 7, 8885400, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.G0 = a + 80
	return l1
d:
	w = int32(*(*int8)(unsafe.Add(b, uint32(f)+uint32(_consts[129]))))
	*(*int32)(unsafe.Add(b, uint32(a+32))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = int64(uint64(p*100) >> 10)
	x = Fn21616(m, l1, 7, 8988970, a+16)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
f:
	o = int64(uint64(l0) >> 60)
	p = k & 1023
	f = 5
	goto d
a:
	l = d & 1023
	if uint64(d) <= 102399 {
		o = e
		p = l
		f = c
		goto d
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[129]))))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	n = 10
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = int64(uint64(l*n) >> (uint(n) % 64))
	u = Fn21616(m, l1, 7, 8988985, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
g:
	h = int64(uint64(l0) >> 20)
	if uint64(l0) < 1048576000 {
		goto h
	}
	i = int64(uint64(l0) >> 30)
	if uint64(l0) < 1073741824000 {
		goto i
	}
	j = int64(uint64(l0) >> 40)
	if uint64(l0) < 1099511627776000 {
		goto j
	}
	k = int64(uint64(l0) >> 50)
	if 1125899906842624000 <= uint64(l0) {
		goto f
	}
	d = j
	e = k
	c = 4
	goto a
e:
	g = int64(uint64(l0) >> 10)
	if 1024000 <= uint64(l0) {
		goto g
	}
	d = l0
	e = g
	c = 0
	goto a
b:
	return 0
h:
	d = g
	e = h
	c = 1
	goto a
i:
	d = h
	e = i
	c = 2
	goto a
j:
	d = i
	e = j
	c = 3
	goto a
}
func Fn21758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, j, k, l, f, u, g, h, n, c, o, v, p, w int32
	var q, x, y, z, A, B, C, r, D, s, E, t, F, G, H, I int32
	var J, K, i int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == e {
		c = e
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(j+k)+192))
	if l == k {
		c = e
		goto c
	}
	f = l
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = base.B2i32(g&10 == 2)
	if g&10 == 2 {
		c = h
		goto c
	}
	if g&1 != 0 {
		c = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n != 0 {
		f = n
		goto f
	}
	c = h
c:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9117965
	r = Fn21717(m, l0, l1, 8580213, d+-16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if r != 0 {
		i = r
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if s == 9 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	if H <= 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9117965
	I = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn21459(m, l0, 9005384, d+-32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
a:
	K = 9
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(K)
j:
	i = 0
e:
	m.G0 = b - -64
	return i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = Fn21717(m, l0, l1, 8958577, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if o != 0 {
		i = o
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if p == 6 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	if z <= 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9006557
	A = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn21459(m, l0, 9005384, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
b:
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(C)
	goto j
d:
	return 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if x <= 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	if 0 < y {
		goto l
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if F <= 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	if 0 < G {
		goto i
	}
	goto a
	goto a
}
func Fn21820(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, s, t, b, u, v, i, w, n, o, x, y, z, c, A int32
	var B, C, f, D, g, h, E, p, q, j, k, F, d, G, H, I int32
	var J, r int32
	l = 0
	e = l0 + 200
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805648
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	i = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	n = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = n
	if i == 0 {
		goto f
	}
	o = i
g:
	x = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return o
f:
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	c = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 1, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 23805844
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1 < uint32(D) {
		goto j
	}
	g = f
k:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		goto l
	}
	j = g + 4
	k = l
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 1, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 23805876
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	return r
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	o = 27
	goto g
d:
	n = 0
	goto e
h:
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[B].(func(*base.Module, int32))(m, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 27
i:
	j = e
	k = l
	goto b
j:
	p = f
	q = e
n:
	j = q
	k = p
	goto b
o:
	p = h
	q = g + 4
	goto n
l:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(E) <= 1 {
		g = h
		goto k
	}
	goto o
m:
	H = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[H].(func(*base.Module, int32))(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 27
}
func Fn21984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, N, c, O, s, g, P, e, f, d, Q, R, t, u, v, w int32
	var x, y, S, T, z, U, V, W, X, b, q, Y, Z, A, aa, ab int32
	var ac, ad, ae, af, ag, ah, B, ai, C, k, l, aj, D, E, F, ak int32
	var r, G, j, al, am, H, n, o, an, I, J, K, p, L, h int32
	i = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(O+l2<<2+192)))
	if s == i {
		h = i
		goto b
	}
	g = s
g:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P != 25519080 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = 0
	if f == l1 {
		goto h
	}
	if f == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		b = d
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if Q != R {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	u = 1
	v = t & u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if v != w&u {
		b = d
		goto a
	}
	if (t^w)&6 != 0 {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v == 0 {
		goto i
	}
	T = Fn27948(m, y, x)
	a = m.M
	if T != 0 {
		b = d
		goto a
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != U {
		b = d
		goto a
	}
	if z != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = Fn21886(m, V, W)
	a = m.M
	b = base.B2i32(X != 0)
a:
	q = b
f:
	if q == 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if Y&3 == 0 {
		goto d
	}
	if l0 == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Z&8 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if A != 0 {
		goto l
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ac <= 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = base.B2i32(af != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	Fn21452(m, l0, g, 8950371, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah != 0 {
		h = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = 0
	G = l0 + 1704
p:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
		p = r
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if al != ak {
		G = j
		goto p
	}
	if l3 != 1 {
		p = r
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+68)))
	if am&3 == 0 {
		p = r
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if H != 0 {
		goto q
	}
r:
	K = 0
s:
	p = K
e:
	h = p
b:
	m.G0 = c + 32
	return h
t:
	h = i
	goto b
d:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != 0 {
		g = L
		goto g
	}
	goto t
h:
	q = 1
	goto f
i:
	S = Fn21886(m, y, x)
	a = m.M
	if S != 0 {
		goto j
	}
	b = d
	goto a
k:
	q = 1
	goto f
l:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aa <= 0 {
		goto c
	}
	goto m
n:
	return 0
o:
	if l3 == 1 {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		goto w
	}
x:
	F = 0
y:
	h = F
	goto b
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ai&1 == 0 {
		h = i
		goto b
	}
	goto v
w:
	k = C
	l = 0
z:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l3 == aj {
		goto A
	}
	D = l
B:
	E = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if E != 0 {
		k = E
		l = D
		goto z
	}
	goto x
A:
	if l4 == l {
		F = k
		goto y
	}
	D = l + 1
	goto B
q:
	n = H
	o = 0
C:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 1 == an {
		goto D
	}
	I = o
E:
	J = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if J != 0 {
		n = J
		o = I
		goto C
	}
	goto r
D:
	if l4 == o {
		K = n
		goto s
	}
	I = o + 1
	goto E
}
func Fn22268(m *base.Module, l0 int32) {
	a := m.M
	var w, i, x, y, j, k, z, e, A, B, c, b, f, C, l, n int32
	var D, g, E, o, F, p, q, d, r, s, G, H, h, t, u, v int32
	var I int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	i = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(i) < uint32(x) {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if y == 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if z&2 == j {
		goto d
	}
	d = k + 1
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+437)) = uint8(d)
	if 6 < uint32(d&255) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+441)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	h = G * H
	if 8 <= uint32(h) {
		goto e
	}
	t = int32(uint32(h*s+7) >> 3)
f:
	u = t + 1
	if u != 0 {
		base.MemoryFill(m, r, int32(0), u)
		return
	}
a:
	return
b:
	v = 0
	Fn22259(m, l0, v, v, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto g
	}
	goto a
h:
	c = e
i:
	b = c & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))))
	l = -1
	n = A + f + (C ^ l)
	D = base.I32_div_u_s(n, f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))))
	o = B + g + (E ^ l)
	F = base.I32_div_u_s(o, g)
	if base.B2i32(uint32(g) <= uint32(o))&base.B2i32(uint32(f) <= uint32(n)) != 0 {
		q = c
		goto j
	}
	p = c + 1
	if uint32(b) <= 5 {
		c = p
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = F
	d = q
	goto c
d:
	e = k + 1
	if 6 < uint32(e&255) {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	goto h
e:
	t = s * int32(uint32(h)>>3)
	goto f
g:
	return
}
func Fn22455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, g, o, p, q, r, c, d, h, b, i, s, t, u int32
	var v, j, w, x, y, z, A, B, C, k, D, E, F, G, e, H int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 121
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 7
	d = 208
	h = 1
	b = g
f:
	if b < 192 {
		goto b
	}
	if uint32(b-216) < 4294967288 {
		goto c
	}
	if b == (l1+h)&c|d {
		goto c
	}
	if b == (l1+2)&c|d {
		goto c
	}
	if b == (l1-h)&c|d {
		goto b
	}
	if b == (l1+6)&c|d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 97
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = 0
	e = 1
d:
	H = m.G0
	m.G0 = H + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 97
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 3
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 1
	goto d
c:
	goto g
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 97
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, l0, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn22456(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = 0
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	b = C
	goto f
}
func Fn22467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, t, f, g, h, G, u, v, i, b, j, w, e, k, x, y int32
	var l, z, n, o, A, p, B, C, q, c, D, r, s, E, F int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	t = d & 3
	f = l2
	g = l3
	h = l4
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 0
	if base.B2i32(uint32(d) < 4) == i {
		goto c
	}
	B = v
	C = i
d:
	q = C + u
	c = B
	D = t
e:
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	E = D - r
	if E != 0 {
		q = q + r
		c = c + 3
		D = E
		goto e
	}
f:
	F = 1
	if 2 <= h {
		f = f + F
		g = g + 4
		h = h - F
		goto b
	}
a:
	return
c:
	b = v
	j = i
g:
	w = 1
	e = j + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(k)
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	y = 4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(l)
	z = 3
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	A = b + 12
	p = j + y
	if d&-4 != p {
		b = A
		j = p
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = p
	goto d
}
func Fn22469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, t, f, g, h, G, u, v, i, b, j, w, e, k, x, l int32
	var y, z, n, o, A, p, B, C, q, c, D, r, s, E, F int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	t = d & 3
	f = l2
	g = l3
	h = l4
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 0
	if base.B2i32(uint32(d) < 4) == i {
		goto c
	}
	B = v
	C = i
d:
	q = C + u
	c = B
	D = t
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(r)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	E = D - s
	if E != 0 {
		q = q + s
		c = c + 3
		D = E
		goto e
	}
f:
	F = 1
	if 2 <= h {
		f = f + F
		g = g + 4
		h = h - F
		goto b
	}
a:
	return
c:
	b = v
	j = i
g:
	w = 2
	e = j + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(k)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(l)
	y = 4
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 3
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	A = b + 12
	p = j + y
	if d&-4 != p {
		b = A
		j = p
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = p
	goto d
}
func Fn22553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, Q, k, c, y, l, R, S, T, U, z, V, W, n int32
	var A, B, C, D, E, F, o, X, Y, Z, aa, G, ab, ac, H, p int32
	var I, q, r, s, t, u, J, K, L, N, v, d, w, x, ad, ae int32
	var O, af, ag, ah, P, e, f, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Q != 0 {
		v = l1
		d = l2
		w = j
		x = i
		goto c
	}
	if 24 < l2 {
		goto d
	}
	k = l1
	c = l2
	y = j
	l = i
e:
	if l == 0 {
		goto f
	}
	n = y
	A = l
g:
	B = 1
	C = n + B
	D = A - B
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E == 255 {
		goto h
	}
	t = C
	u = D
	J = E
i:
	K = 8
	L = J | k<<(uint(K)%32)
	N = c + K
	if c < 17 {
		k = L
		c = N
		y = t
		l = u
		goto e
	}
	e = L
	f = N
	g = t
	h = u
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return 1
c:
	if l3 <= d {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ae == 0 {
		goto k
	}
l:
	P = 25
	e = v << (uint(P-d) % 32)
	f = P
	g = w
	h = x
	goto a
d:
	e = l1
	f = l2
	g = j
	h = i
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	n = W
	A = V
	goto g
b:
	return 0
m:
	return 0
h:
	F = C
	o = D
n:
	if o != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ab
	p = ac
q:
	I = 1
	q = p + I
	r = H - I
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if s == 255 {
		F = q
		o = r
		goto n
	}
	if s != 0 {
		goto r
	}
	t = q
	u = r
	J = 255
	goto i
o:
	H = o
	p = F
	goto q
p:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = s
	v = k
	d = c
	w = q
	x = r
	goto c
j:
	e = v
	f = d
	g = w
	h = x
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 117
	af = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[af].(func(*base.Module, int32, int32))(m, b, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 1
	goto l
}
func Fn22713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, g, v, w, x, h, c, y, z, A, i, j, d, B int32
	var C, D, k, l, n, o, e, p, E, F, G, q, r, f, s, H int32
	var I, J, K int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2 <= uint32(l1) {
		goto e
	}
	if l1 != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
a:
	l = b + l1<<2
	n = l + 60
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if o != 0 {
		goto j
	}
k:
	q = l + 52
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if r != 0 {
		goto l
	}
b:
	K = m.G0
	m.G0 = K + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 14
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
c:
	return
f:
	c = h
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if y != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i != 0 {
		c = i
		goto m
	}
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, c+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto o
h:
	d = j
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if B != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k != 0 {
		d = k
		goto p
	}
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, d+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto r
j:
	e = o
s:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn27978(m, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G - (E + F + 19)
	if p != 0 {
		e = p
		goto s
	}
	goto k
l:
	f = r
t:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn27978(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J - (H + I + 19)
	if s != 0 {
		f = s
		goto t
	}
	goto b
	goto b
}
func Fn22918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, g, u, v, w, x, y, h int32
	var e, z, A, B, C, D, E, i, c, f, j, F, k, G, l, H int32
	var I, J, K int32
	var L float64
	n = m.G0
	b = n - 16
	m.G0 = b
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto c
	}
	Fn22838(m, l0, l1, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+232))
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, b, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn22823(m, l0, 20, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn22823(m, l0, 2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn22823(m, l0, 5, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn22823(m, l0, 22, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < x {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	e = r - g - 2440587
	if y != 0 {
		goto d
	}
	c = d
	f = 12
e:
	j = l2 + c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if base.B2i32(c < 0)^base.B2i32(j < l2) != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = base.I32_rem_s(F, f)
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < G {
		goto b
	}
	l = k>>31&f + k
	if l == c {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+228))
	m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, g, l-c, l3)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
d:
	if v == 1 {
		goto g
	}
	L = *(*float64)(unsafe.Add(a, _consts[139]))
	z = Fn22908(m, h, base.F64_convert_i32_s(e-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(d), float64(-0.5)), L))), 1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto b
	}
	C = Fn22915(m, h, z, e, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto b
	}
	i = d + C
h:
	c = i
	f = 13
	goto e
g:
	i = d + 1
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
}
func Fn23062(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, n, x, y, z, A, i, o, c, B, d, k, j, C, p int32
	var D, E, F, G, q, H, I, J, e, f, r, g, K, s, L, N int32
	var O, P, Q int32
	var t, h int64
	var u, l, v float64
	_, _, _ = B, N, P
	w = m.G0
	b = w - 400
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if y != -1 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[140]))))
	if z&1 == 0 {
		goto a
	}
	t = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 < uint64(t&9223372036854775807) {
		l = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), u) != 0 {
		l = u
		goto d
	}
	if t < 0 {
		goto g
	}
	l = base.F64_floor(l1)
d:
	v = l
h:
	if base.F64_gt(l1, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_le(l1, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_ne(l1, v) != 0 {
		goto a
	}
	Fn23063(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
e:
	m.G0 = b + 400
	return l2
f:
	Fn26629(m, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
b:
	return 0
a:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = i
	o = 8
	c = b + o
	*(*int32)(unsafe.Add(a, uint32(c))) = 23895680
	B = Fn23205(m, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23911364
	d = b + 296
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23908372
	j = b + 360
	C = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(C)
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9355702
	Fn23566(m, d, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, E+752, c, b+380)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if 0 < G {
		goto c
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	I = Fn23231(m, c, l3, b+380)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if q < 0 {
		goto i
	}
	e = q >> 5
j:
	if e == 0 {
		goto c
	}
	if I == 0 {
		goto c
	}
	f = b + 384
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 23895828
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + s
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L + e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24307336
	N = Fn23228(m, c, b+384, b+380)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn23760(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto e
g:
	v = base.F64_ceil(l1)
	goto h
i:
	e = H
	goto j
}
func Fn23064(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, l, w, x, y, z, A, i, c, j, h, B, n, C int32
	var D, E, F, o, G, H, I, d, e, p, f, J, q, K, L, N int32
	var O, P int32
	var r, g int64
	var s, k, t float64
	_, _, _ = A, L, O
	u = m.G0
	b = u - 384
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x != -1 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[140]))))
	if y&1 == 0 {
		goto a
	}
	r = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 < uint64(r&9223372036854775807) {
		k = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), s) != 0 {
		k = s
		goto e
	}
	if r < 0 {
		goto g
	}
	k = base.F64_floor(l1)
e:
	t = k
h:
	if base.F64_gt(l1, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_le(l1, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_ne(l1, t) != 0 {
		goto a
	}
	Fn23063(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	m.G0 = b + 384
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26629(m, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	A = Fn23205(m, b+4)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
	c = b + 288
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	h = b + 352
	B = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(B)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23566(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, D+752, b, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto c
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	H = Fn23231(m, b, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o < 0 {
		goto i
	}
	d = o >> 5
j:
	if d == 0 {
		goto c
	}
	if H == 0 {
		goto c
	}
	e = b + 368
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = 23895828
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K + d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24307336
	L = Fn23228(m, b, b+368, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn23760(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto d
g:
	t = base.F64_ceil(l1)
	goto h
i:
	d = G
	goto j
}
func Fn23217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, x, h, y, z, A, B, k, C, l, D, E, F, d int32
	var i, n, o, e, f, G, p, q, r, H, s, t, I, J, u, K int32
	var v, L, w, j int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < g {
		j = c
		goto a
	}
	if l0 == l2 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if b == 0 {
		j = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	h = x - b
	if h < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = y + b
	d = h
	i = g
c:
	if 0 < i {
		goto d
	}
	if b <= 0 {
		goto d
	}
	n = 84
	o = 4
	e = 0
	f = c
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 0 {
		goto g
	}
	q = l0 + o
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s != 0 {
		goto i
	}
	t = l2 + o
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+t+e))))
	*(*uint16)(unsafe.Add(a, uint32(q+d<<1+e))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p != 0 {
		goto k
	}
	u = l0 + n
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if s != 0 {
		goto m
	}
	v = l2 + n
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r+v+f))))
	*(*uint8)(unsafe.Add(a, uint32(u+d+f))) = uint8(L)
	w = f + 1
	if b != w {
		e = e + 2
		f = w
		goto f
	}
d:
	j = b
a:
	return j
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != z {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto p
	}
	k = 40
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = C + l1
	if !(k-l < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		d = l
		i = g
		goto c
	}
o:
	D = Fn23213(m, l0, l1, b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = D
	i = F
	goto c
p:
	k = A
	goto q
r:
	return 0
g:
	q = G
	goto h
i:
	t = H
	goto j
k:
	u = J
	goto l
m:
	v = K
	goto n
}
func Fn23348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, s, t, u, v, w, g, b, x, y, z, A, h, i, d int32
	var B, C, D, E, F, G, H, I, c, j, J int32
	var e, f, k, K, l, L, n, N, O, o, P, p int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+236))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = l1 - v
	e = base.I64_extend_i32_s(g)
	f = e*30 + 10646
	k = 10631
	if 0 <= f {
		goto d
	}
	l = 1
	L = base.I64_div_s(f+l, k)
	n = L - l
e:
	b = base.I32_wrap_i64(n)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+228))
	N = m.T0[y].(func(*base.Module, int32, int32, int32) int64)(m, l0, b, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto a
	}
	h = 11
	i = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_s(g-29)-N), float64(29.5))))
	if h <= i {
		goto f
	}
	d = i
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+232))
	O = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, b, d, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto a
	}
	o = e - O
	if uint64(o-2147483647) <= 18446744069414584319 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+232))
	P = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, b, 0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	p = e - P
	if uint64(p-2147483647) <= 18446744069414584319 {
		goto i
	}
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	j = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_wrap_i64(o) + c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(p) + c
a:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	K = base.I64_div_s(f, k)
	n = K
	goto e
f:
	d = h
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn23466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aG, aH, s, V, t, aI, p, W, aJ, u, v, b, aK, aL, aM int32
	var w, X, x, aN, y, k, aO, z, A, Y, Z, aa, ab, ac, B, C int32
	var e, ad, ae, aP, D, E, af, ag, f, q, F, c, ah, ai, aj, G int32
	var ak, g, al, h, am, aQ, aR, an, aS, H, I, aT, J, K, aU, l int32
	var ao, L, ap, aV, N, r, aq, ar, O, as, at, au, i, aW, av, P int32
	var aX, n, aY, Q, R, aw, ax, S, ay, T, az, aA, aB, aC, aD, o int32
	var aE, aZ, aF, U, a0, a1, a2, j int32
	_ = aP
	d = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < aG {
		j = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aH == 0 {
		j = d
		goto a
	}
	s = 0
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = base.I32_extend16_s(V)
	if V&17 != 0 {
		p = s
		goto f
	}
	if t&2 != 0 {
		p = l1 + 6
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aI
f:
	W = -2
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto m
	}
	u = t >> 5
n:
	if u <= 0 {
		x = s
		goto g
	}
	v = p
o:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(b) <= 255 {
		goto p
	}
	if uint32(b) < 8206 {
		goto h
	}
	if uint32(b) <= 12336 {
		goto q
	}
	if 264 < uint32((b+706)&65535) {
		goto h
	}
	w = base.B2i32(uint32((b+443)&65535) < 65275)
i:
	if w != 0 {
		x = s
		goto g
	}
h:
	X = v + 2
	if uint32(X) < uint32(p+u<<1) {
		v = X
		goto o
	}
	x = 1
g:
	if x == 0 {
		f = W
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < 0 {
		goto r
	}
	k = y >> 5
s:
	if k <= 0 {
		f = W
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto t
	}
	z = aO
u:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto v
	}
	if 8 < uint32((A-49)&65535) {
		f = -1
		goto b
	}
	aa = A - 48
	if k == 1 {
		f = aa
		goto b
	}
	ab = aa
	ac = 0
w:
	B = k - 1
	C = z + 2
	e = ab
	ad = ac
x:
	if B == 0 {
		goto y
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((ae-48)&65535) {
		goto z
	}
	aP = base.B2i32(214748363 < e)
	if 214748363 < e {
		goto A
	}
	D = e*10 + ae - 48
B:
	if 214748363 < e {
		goto C
	}
	E = ad
D:
	af = B - 1
	if af != 0 {
		B = af
		C = C + 2
		e = D
		ad = E
		goto x
	}
	if E&255 != 0 {
		goto E
	}
	ag = D
F:
	f = ag
b:
	q = f
j:
	if q < -1 {
		goto G
	}
	F = l0 + 120
	c = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto H
	}
	G = 0
I:
	ak = G
	g = ah + G<<4
J:
	al = 1
	h = ak + al
	am = g + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	switch aQ - al {
	case 0:
		goto e
	default:
		ak = h
		g = am
		goto J
	case 4:
		goto K
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
a:
	return j
m:
	u = aJ
	goto n
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))))
	w = aK & 1
	goto i
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[142]))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[143])))
	w = int32(uint32(aM)>>(uint(b)%32)) & 1
	goto i
r:
	k = aN
	goto s
t:
	z = l1 + 6
	goto u
v:
	Y = 1
	Z = 0
	if k != Y {
		ab = Z
		ac = Y
		goto w
	}
	f = Z
	goto b
y:
	q = -1
	goto j
z:
	q = -1
	goto j
A:
	D = e
	goto B
C:
	E = 1
	goto D
E:
	ag = -2
	goto F
e:
	j = 0
	goto a
L:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aF == 0 {
		j = d
		goto a
	}
	U = Fn26376(m, aF, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto k
	}
	if U == 0 {
		goto e
	}
	a1 = Fn12103(m, U, 23895640, 23905748, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto k
	}
	if a1 == 0 {
		j = U
		goto a
	}
	goto e
H:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+c<<4)+12))
	if c < ai {
		goto M
	}
	aj = c
N:
	G = aj
	goto I
M:
	aj = ai
	goto N
K:
	if h-1 < -1 {
		j = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aR == 8 {
		goto O
	}
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if q != aZ {
		c = h
		goto d
	}
l:
	goto L
O:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if an&1 != 0 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+36)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = base.I32_extend16_s(an)
	if J&2 != 0 {
		goto Q
	}
	K = aT
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J < 0 {
		goto S
	}
	l = J >> 5
T:
	ao = 0
	if ao < l {
		goto U
	}
	L = ao
V:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if ap&1 != 0 {
		o = 255
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	N = base.I32_extend16_s(ap)
	if N < 0 {
		goto W
	}
	r = N >> 5
X:
	if H < r {
		goto Y
	}
	aq = r
Z:
	ar = 0
	if ar <= H {
		goto aa
	}
	O = ar
ab:
	as = r - O
	if I < as {
		goto ac
	}
	at = as
ad:
	au = 0
	if au <= I {
		goto ae
	}
	i = au
af:
	if K == 0 {
		goto ag
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)+16))
	av = l & (l >> 31) << 1
	P = K + av
	if L < 0 {
		goto ah
	}
	n = L
ai:
	aY = base.B2i32(i < n)
	Q = base.B2i32(n < i) - aY
	if i < n {
		goto aj
	}
	R = n
ak:
	if R <= 0 {
		o = Q
		goto c
	}
	if N&2 != 0 {
		goto al
	}
	aw = aW
am:
	ax = O<<1 + aw
	if ax == P {
		o = Q
		goto c
	}
	S = ax
	ay = R + 1
	T = P
an:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if az == aA {
		goto ao
	}
	o = int32(uint32(az-aA)>>15) | 1
c:
	aE = base.I32_extend8_s(o)
ap:
	if aE != 0 {
		c = h
		goto d
	}
	goto l
P:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if (aS^-1)&1 != 0 {
		c = h
		goto d
	}
	goto l
Q:
	K = l1 + 6
	goto R
S:
	l = aU
	goto T
U:
	L = l
	goto V
W:
	r = aV
	goto X
Y:
	aq = H
	goto Z
aa:
	O = aq
	goto ab
ac:
	at = I
	goto ad
ae:
	i = at
	goto af
ag:
	aE = base.I32_extend8_s(base.B2i32(i != 0))
	goto ap
ah:
	aX = Fn26892(m, P+av)
	a = m.M
	n = aX
	goto ai
aj:
	R = i
	goto ak
al:
	aw = l0 + 126
	goto am
ao:
	aB = 2
	aC = 1
	aD = ay - aC
	if aC < aD {
		S = S + aB
		ay = aD
		T = T + aB
		goto an
	}
	o = Q
	goto c
k:
	return 0
}
func Fn23815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, d, r, j, k, s, f, g, t, h, l, b, n, o, p int32
	var c, i, u, v, w, x, y, z, A, B, C, D, E, F int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if j < 0 {
		goto e
	}
	k = j >> 5
f:
	if e == k {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if f < 0 {
		goto g
	}
	g = f >> 5
h:
	if uint32(g) <= uint32(e) {
		c = 65535
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto i
	}
	h = t
j:
	l = h + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if e <= 0 {
		c = b
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l-2))))
	if p&64512 != 55296 {
		c = b
		goto a
	}
	c = b + p<<10 - 56613888
a:
	i = c
l:
	switch i + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto b
	case 38:
		goto m
	case 44:
		goto n
	case 46:
		goto o
	case 165:
		goto p
	default:
	}
	if i != 8240 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+129)) = uint8(x)
b:
	Fn23816(m, l0, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto d
	}
q:
	return
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	goto q
c:
	goto r
e:
	k = r
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+133)) = uint8(D)
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+132)) = uint8(B)
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+130)) = uint8(z)
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+128)) = uint8(v)
	goto b
g:
	g = s
	goto h
i:
	h = d + 6
	goto j
k:
	n = e + 1
	if n == g {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<1))))
	if o&64512 != 56320 {
		c = b
		goto a
	}
	i = b<<10 + o - 56613888
	goto l
}
func Fn23878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bS, c, bT, bU, t, bV, bW, bX, bY, bZ, F, b0, G, b1, d, l int32
	var b, i, H, aj, I, J, ak, b2, K, al, am, an, ao, ap, aq, e int32
	var f, ar, b3, as, b4, at, b5, au, b6, av, b7, aw, b8, ax, b9, ay int32
	var ca, u, az, cb, cc, cd, ce, aA, v, w, aB, aC, aD, L, aE, cf int32
	var N, aF, cg, ch, j, aG, aH, ci, aI, aJ, cj, aK, aL, ck, aM, aN int32
	var cl, aO, x, aP, aQ, aR, aS, aT, aU, O, aV, cm, aW, P, aX, aY int32
	var aZ, a0, n, Q, a1, o, p, R, a2, a3, a4, k, a5, a6, a7, S int32
	var a8, T, U, cn, a9, ba, bb, bc, bd, be, y, g, h, bf, co, bg int32
	var cp, bh, cq, bi, cr, bj, cs, bk, ct, bl, cu, z, cv, bm, bn, cw int32
	var V, cx, bo, W, cy, A, bp, bq, br, cz, bs, cA, cB, X, Y, Z int32
	var bt, bu, aa, cC, ab, bv, bw, cD, cE, cF, cG, bx, cH, q, by, bz int32
	var B, cI, cJ, cK, cL, ac, r, ad, C, bA, bB, bC, D, cM, ae, cN int32
	var bD, bE, cO, bF, bG, bH, cP, cQ, E, bI, bJ, bK, bL, cR, bM, af int32
	var bN, bO, ag, s, bP, ah, cS, bQ, cT, cU, cV, cW, cX, ai int32
	var cY, bR, cZ int64
	bS = m.G0
	c = bS - 32
	m.G0 = c
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = bT - bU + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bV != 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW != 1 {
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&112 != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t <= bY {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = bZ | 1024
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
a:
	m.G0 = c + 32
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F | 4096
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = t - b0
	if G <= 0 {
		goto l
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cY
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b1
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = d - G
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(bR) - G
	b = l0 + 9
	i = d - l
	if i <= 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd + i
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ce | 2048
	aA = 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= aA {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if l < 0 {
		goto c
	}
	w = aA
o:
	if i == 1 {
		n = b
		Q = w
		a1 = 0
		goto p
	}
	aB = d + (l ^ -1)
	aC = 3
	aD = aB & aC
	if uint32(aC) <= uint32(i-2) {
		goto q
	}
	aS = b
	aT = w
r:
	aU = aD
	O = aS
	aV = aT
s:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cm != 0 {
		goto t
	}
	P = aV
u:
	aX = 1
	aY = aU - aX
	if aY != 0 {
		aU = aY
		O = O + aX
		aV = P
		goto s
	}
	aZ = P
v:
	a0 = i - 1
	n = b + a0
	Q = aZ
	a1 = a0
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = i - a1
	R = p - 1
	if R == 0 {
		goto w
	}
	bn = R << 2
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[144])))
	V = int32(uint32(cw*int32(uint32(o)>>(uint(R)%32))) >> 17)
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	if V*cx != o {
		goto x
	}
	bo = Q
y:
	W = int32(uint32(V*6554) >> 16)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(W*-10+V)+uint32(_consts[146]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo + cy
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bp = 1 - p
	if A-bp <= 0 {
		goto b
	}
	bq = 1
	br = 2
	cz = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(br)%32))+uint32(_consts[145])))
	bs = p << (uint(br) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145])))
	cB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[144])))
	X = n + bq
	Y = l0 + 9
	Z = A - bq
	bt = W
z:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = int32(uint32(int32(uint32(bu)>>(uint(p)%32))*cB) >> 17)
	cC = (bu-aa*cA)*cz + bt
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cC)
	if Z <= 0 {
		goto b
	}
	ab = 1
	bv = Y + ab
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(aa)
	bw = Z - ab
	if 0 < p+bw {
		X = X + ab
		Y = bv
		Z = bw
		bt = aa
		goto z
	}
b:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE == 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cF | 32
d:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn23879(m, l0, c, cG, l3)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx&32 != 0 {
		goto A
	}
B:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < cH {
		goto C
	}
D:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cV != 1 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cW&112 != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = cX | 1024
	goto g
l:
	if F&32 == 0 {
		goto a
	}
	ai = F | 12288
	goto g
m:
	H = l0 + 9
	if b != H {
		goto E
	}
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cc | 2080
	goto d
E:
	if d <= 0 {
		goto i
	}
	aj = d & 7
	if aj == 0 {
		goto G
	}
	I = b
	J = H
	ak = aj
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(b2)
	K = 1
	al = I + K
	am = J + K
	an = ak - K
	if an != 0 {
		I = al
		J = am
		ak = an
		goto H
	}
	ao = al
	ap = am
	aq = d & -8
I:
	if uint32(d) < 8 {
		goto i
	}
	e = ao
	f = ap
	ar = aq + 8
J:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b3)
	as = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+as))))
	*(*uint8)(unsafe.Add(a, uint32(f+as))) = uint8(b4)
	at = 2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+at))))
	*(*uint8)(unsafe.Add(a, uint32(f+at))) = uint8(b5)
	au = 3
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+au))))
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(b6)
	av = 4
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+av))))
	*(*uint8)(unsafe.Add(a, uint32(f+av))) = uint8(b7)
	aw = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aw))))
	*(*uint8)(unsafe.Add(a, uint32(f+aw))) = uint8(b8)
	ax = 6
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ax))))
	*(*uint8)(unsafe.Add(a, uint32(f+ax))) = uint8(b9)
	ay = 7
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(f+ay))) = uint8(ca)
	u = 8
	az = ar - u
	if u < az {
		e = e + u
		f = f + u
		ar = az
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto F
G:
	ao = b
	ap = H
	aq = d
	goto I
q:
	j = b
	aG = w
	aH = aB & -4
K:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ci != 0 {
		goto L
	}
	aJ = aG
M:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if cj != 0 {
		goto N
	}
	aL = aJ
O:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if ck != 0 {
		goto P
	}
	aN = aL
Q:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if cl != 0 {
		goto R
	}
	x = aN
S:
	aP = 4
	aQ = j + aP
	aR = aH - aP
	if aR != 0 {
		j = aQ
		aG = x
		aH = aR
		goto K
	}
	if aD == 0 {
		aZ = x
		goto v
	}
	aS = aQ
	aT = x
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ch)
	goto d
c:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cg | 32
	goto j
T:
	if v == 1 {
		goto c
	}
	if 0 < d {
		goto U
	}
V:
	if v == 0 {
		goto j
	}
	goto c
n:
	if l < 0 {
		goto T
	}
	w = v
	goto o
U:
	L = b
	aE = d + 1
W:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cf != 0 {
		goto X
	}
	N = 1
	aF = aE - N
	if N < aF {
		L = L + N
		aE = aF
		goto W
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
L:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	aJ = aI
	goto M
N:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = aK
	goto O
P:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM
	aN = aM
	goto Q
R:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	x = aO
	goto S
t:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	P = aW
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(cD)
	goto b
w:
	if 5 <= uint32(o) {
		goto Y
	}
	if o == 0 {
		goto Z
	}
	a4 = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
Z:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	a5 = l0 + 9
	a6 = k & 7
	if a6 == 0 {
		goto ab
	}
	a7 = n
	S = a5
	a8 = a6
ac:
	T = 1
	U = a7 + T
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cn)
	a9 = S + T
	ba = a8 - T
	if ba != 0 {
		a7 = U
		S = a9
		a8 = ba
		goto ac
	}
	bb = U
	bc = a9
	bd = k & -8
ad:
	if uint32(k) < 8 {
		goto b
	}
	be = bd + 8
	y = 0
ae:
	g = bc + y
	h = bb + y
	bf = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(co)
	bg = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bg))))
	*(*uint8)(unsafe.Add(a, uint32(g+bf))) = uint8(cp)
	bh = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h+bh))))
	*(*uint8)(unsafe.Add(a, uint32(g+bg))) = uint8(cq)
	bi = 4
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h+bi))))
	*(*uint8)(unsafe.Add(a, uint32(g+bh))) = uint8(cr)
	bj = 5
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	*(*uint8)(unsafe.Add(a, uint32(g+bi))) = uint8(cs)
	bk = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h+bk))))
	*(*uint8)(unsafe.Add(a, uint32(g+bj))) = uint8(ct)
	bl = 7
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	*(*uint8)(unsafe.Add(a, uint32(g+bk))) = uint8(cu)
	z = 8
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	*(*uint8)(unsafe.Add(a, uint32(g+bl))) = uint8(cv)
	bm = be - z
	if z < bm {
		be = bm
		y = y + z
		goto ae
	}
	goto b
Y:
	a2 = 5
	if o != a2 {
		goto af
	}
	a3 = Q + a2
ag:
	a4 = a3
	goto aa
af:
	a3 = 7
	goto ag
ab:
	bb = n
	bc = a5
	bd = k
	goto ad
x:
	bo = 1
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bx | 8192
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = 1
	bz = 0
	B = q + by
	if B <= 1 {
		goto ah
	}
	if q <= 49 {
		goto ai
	}
	ac = q
aj:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	ad = 1
	C = b + ac - ad
	bA = r + C
	bB = by - r
	bC = bB + ad
	if bC == ad {
		goto ak
	}
	if uint32(B) <= 49 {
		goto al
	}
	bD = B
am:
	if ac == 0 {
		goto an
	}
	bE = 2
	cO = *(*int32)(unsafe.Add(a, uint32(bC<<(uint(bE)%32))+uint32(_consts[145])))
	bF = 0
	bG = bF - bB
	bH = bG << (uint(bE) % 32)
	cP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[145])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[144])))
	E = C
	bI = bF
ao:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(uint32(int32(uint32(bJ)>>(uint(bG)%32))*cQ) >> 17)
	bL = E + r
	if uint32(bL) <= uint32(b+bD-1) {
		goto ap
	}
aq:
	bM = (bJ - bK*cP) * cO
	af = E - 1
	if uint32(b) <= uint32(af) {
		E = af
		bI = bM
		goto ao
	}
	bN = af
	bO = bM
ar:
	ag = bO
	s = bN + r
k:
	if uint32(s) < uint32(b) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
	bP = s - 1
	if uint32(bP) < uint32(b) {
		goto f
	}
	ah = bP
as:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cS)
	bQ = ah - 1
	if uint32(b) <= uint32(bQ) {
		ah = bQ
		goto as
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cT - 1
	goto D
ah:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	cK = cI * cJ
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cK)
	goto f
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[149]))))
	ac = cL
	goto aj
ak:
	if uint32(C) < uint32(b) {
		ag = bz
		s = bA
		goto k
	}
	D = C
at:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(D+r))) = uint8(cM)
	ae = D - 1
	if uint32(b) <= uint32(ae) {
		D = ae
		goto at
	}
	bN = ae
	bO = bz
	goto ar
al:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[147]))))
	bD = cN
	goto am
an:
	ag = 0
	s = bA
	goto k
ap:
	cR = bK + bI
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(cR)
	goto aq
}
func Fn24039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, g, E, ad, F, h, G, u, ae, af, n int32
	var ag, H, v, ah, ai, i, o, I, w, J, aj, K, ak, al, L, N int32
	var d, am, an, p, O, x, ao, y, ap, P, aq, ar, as, at, au, Q int32
	var c, e, q, av, aw, ax, ay, az, f, r, R, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, j, z, aJ, S, k, T, A, aK, aL, s, aM, B int32
	var aN, aO, l, t, U, C, V, aP, W, aQ, aR, X, D int32
	_, _ = aF, aH
	Y = m.G0
	b = Y - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, b+140, l2, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ac {
		goto e
	}
	g = b + 140
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad <= E {
		N = E
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = 0
	v = *(*int32)(unsafe.Add(a, uint32(ag+H)))
	if H <= v {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = n
	o = ai + v&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b+164))) = o
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+0)))
	L = al
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = L
	N = 1
k:
	if N == 0 {
		goto e
	}
	d = 1
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+164))
	an = Fn27948(m, am, 8845702)
	a = m.M
	if an != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	x = base.I32_extend16_s(O)
	if O&17 != 0 {
		y = 0
		goto g
	}
	if x&2 != 0 {
		y = p + 10
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+20))
	y = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if x < 0 {
		goto q
	}
	P = x >> 5
r:
	if P != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+172, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	Q = 8
	c = b + Q
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if q == 0 {
		goto u
	}
	if e < -1 {
		goto c
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto c
	}
	if e == -1 {
		goto v
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	if aw != 0 {
		goto c
	}
	f = e
	r = 8
h:
	if f <= 1023 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	R = r | -32
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24307284
	Fn25954(m, b+72, c, 0, 2147483647, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24695(m, aD, b+72)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn25953(m, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26647(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	j = b + 140
	z = 0
	if d < z {
		D = z
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aJ <= d {
		D = z
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S != 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aM+d<<2)))
	if 0 <= B {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l = s
	t = aO + B&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+164))) = t
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U != 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+d<<2)))
	X = aR
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = X
	D = 1
j:
	if D != 0 {
		d = d + 1
		goto p
	}
e:
	m.G0 = b + 176
	return
a:
	return
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	if !(u < G) {
		af = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		o = af + u - G
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	o = ae + u
	goto b
m:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = n
	o = ah + v
	goto b
n:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(I+0))))
	J = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if J <= w {
		goto C
	}
	K = w
D:
	L = K | 1610612736
	goto o
C:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	K = aj + (w - J)
	goto D
q:
	P = ap
	goto r
s:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aq != 0 {
		goto f
	}
	goto t
u:
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	goto i
v:
	if e != -1 {
		f = e
		r = 8
		goto h
	}
	ay = Fn26892(m, q)
	a = m.M
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = ay
	r = az
	goto h
c:
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
w:
	R = r&31 | f<<5
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(S+d<<1))))
	if !(A < T) {
		aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		t = aL + A - T
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = k
	t = aK + A
	goto d
z:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = s
	t = aN + B
	goto d
A:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(U+d<<1))))
	V = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if V <= C {
		goto E
	}
	W = C
F:
	X = W | 1610612736
	goto B
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+28))
	W = aP + (C - V)
	goto F
}
func Fn24392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, s, d, e, f, g, l, h, n, i, o, t, p, u, v, w int32
	var c int32
	var b, q, r, j int64
	k = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < s {
		c = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = q
	r = q
	i = 0
f:
	o = Fn24393(m, l0, base.I32_wrap_i64(int64(uint64(r)>>32)), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l1 <= 0 {
		c = o
		goto a
	}
	p = Fn24396(m, l0, o, int32(uint32(i)>>16), 1, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l1 == 1 {
		c = p
		goto a
	}
	v = Fn24396(m, l0, p, i&16191, 2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return v
a:
	return c
g:
	j = b - 4629700417037541376
	c = base.I32_wrap_i64(int64(uint64(j)>>43))&1040384 | base.I32_wrap_i64(int64(uint64(j)>>42))&8128 | int32(uint32(base.I32_wrap_i64(j))>>24)&63
	goto a
d:
	e = d<<3 + l0 + 192
	f = d - 1
h:
	b = *(*int64)(unsafe.Add(a, uint32(e)))
	g = base.I32_wrap_i64(b)
	if uint32(g-1174405120) <= 3221225471 {
		goto i
	}
	if int32(uint32(g)>>8)&3 <= l1 {
		goto g
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = f
	n = f - 1
	if n != -1 {
		e = e - 8
		f = n
		goto h
	}
	goto e
i:
	if 72057594037927935 < uint64(b) {
		h = 0
		goto c
	}
	if b&4278190080 != 0 {
		h = 1
		goto c
	}
	if b == 0 {
		goto k
	}
	l = 2
l:
	h = l
c:
	if l1 < h {
		goto j
	}
	if b&-72057594037927936 != -144115188075855872 {
		r = b
		i = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8899043
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	return 0
k:
	l = 15
	goto l
b:
	return 0
}
func Fn24462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, k, A, u, B, C, D, E, F, v, G, H, I, J, K int32
	var d, e, l, L, b, n, N, O, P, i, o, Q, R, S, p, T int32
	var U, w, V, f, g, q, W, c, r, X, Y, Z, j, s, aa, ab int32
	var ac, t, ad, ae, x, af, h, ag int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto j
	}
	k = 1
	if l0 == l1 {
		h = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 4
	B = *(*int32)(unsafe.Add(a, uint32(A-u)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D-u)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if C != F {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if d|e == 0 {
		goto d
	}
	if d == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l != L {
		goto a
	}
	if l <= 0 {
		goto d
	}
	b = 0
k:
	n = 0
	if b < n {
		i = n
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N <= b {
		i = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+b<<2)))
	i = P
e:
	o = 0
	if b < o {
		p = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q <= b {
		p = o
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+b<<2)))
	p = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	w = m.T0[U].(func(*base.Module, int32, int32) int32)(m, i, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
m:
	if w != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if f|g == 0 {
		h = k
		goto b
	}
	if f == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q != W {
		goto a
	}
	if q <= 0 {
		h = k
		goto b
	}
	c = 0
n:
	r = 0
	if c < r {
		j = r
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X <= c {
		j = r
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+c<<2)))
	j = Z
g:
	s = 0
	if c < s {
		t = s
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa <= c {
		t = s
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+c<<2)))
	t = ac
h:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	x = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
i:
	if x == 0 {
		h = 1
		goto b
	}
a:
	h = 0
b:
	ag = m.G0
	m.G0 = ag + 32
	return h
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
l:
	if b != l-1 {
		b = b + 1
		goto k
	}
	goto m
o:
	if c != q-1 {
		c = c + 1
		goto n
	}
	goto i
	goto i
}
func Fn24970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, I, d, J, t, p, u, K, e, c, q, L, j, N, O, P int32
	var Q, R, f, k, v, S, r, T, s, w, U, x, b, V, g, W int32
	var X, Y, l, y, n, Z, aa, z, A, B, C, ab, ac, D, E, F int32
	var G, ad, ae, af, ag, ah, ai, aj, ak, H, al, am, o int32
	var h int64
	_, _, _ = X, ah, al
	i = 0
	I = m.G0
	d = I - 192
	m.G0 = d
	if l4 == i {
		o = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < J {
		o = i
		goto b
	}
	if -2 < l1 {
		goto l
	}
	t = 0
m:
	if t == 0 {
		goto n
	}
	if l1 == -1 {
		goto o
	}
	e = l1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	c = d + 56
	q = base.B2i32(l1 == -1)
	L = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if j == 0 {
		goto q
	}
	if e < -1 {
		goto c
	}
	if base.B2i32(q == 0)&base.B2i32(e == -1) != 0 {
		goto c
	}
	if q == 0 {
		goto d
	}
	if e == -1 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1))))
	if O != 0 {
		goto c
	}
	f = e
	k = 8
e:
	if f <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	v = k | -32
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + base.B2i32(q != 0)
f:
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	r = Fn25405(m, 284)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
	H = 7
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
g:
	al = Fn26647(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = r
b:
	m.G0 = d + 192
	return o
l:
	t = l0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	o = i
	goto b
o:
	p = 0
v:
	u = p + 2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0+p))))
	if K != 0 {
		p = u
		goto v
	}
	e = (u - 2) >> 1
	goto p
q:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(N)
	goto f
d:
	if e != -1 {
		f = e
		k = 8
		goto e
	}
	Q = Fn26892(m, j)
	a = m.M
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = Q
	k = R
	goto e
c:
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
r:
	v = k&31 | f<<5
	goto s
a:
	return 0
t:
	s = 0
	w = Fn25527(m, d+16, l2, s, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l3 != 0 {
		goto w
	}
	x = d + 120
x:
	b = Fn23197(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23905648
	g = Fn25528(m, b+76, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn25598(m, b+112, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+225)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = h
	l = b + 252
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l))) = 23906000
	n = b + 268
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = 23906000
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch Z {
	case 0:
		B = 9355702
		goto h
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	x = l3
	goto x
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch ab {
	case 0:
		F = 9355702
		goto j
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = B
	goto i
y:
	B = g + 19
	goto h
z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+28))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if z != 0 {
		goto C
	}
	A = 9355702
D:
	C = A
	goto i
C:
	A = z
	goto D
k:
	Fn23204(m, b, C, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, b, c, x, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn25523(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aj {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if ak == 0 {
		goto g
	}
	H = 65804
	goto u
j:
	G = F
	goto k
A:
	F = g + 19
	goto j
B:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+28))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if D != 0 {
		goto E
	}
	E = 9355702
F:
	G = E
	goto k
E:
	E = D
	goto F
}
func Fn25314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, d, g, i, j, b, c, k, e, f, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _, _ = r, t, v, x
	h = m.G0
	d = h - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	j = m.G0
	b = j - 272
	m.G0 = b
	c = Fn25405(m, 84)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	f = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	Fn25096(m, l0, b+208, b+144, b+80, b+79)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	Fn25097(m, b+208, b+144, b+80, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn25219(m, i, b+12, b+208, b+144, b+80, c, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26647(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26647(m, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = b + 272
	m.G0 = d + 16
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 7
	goto c
}
func Fn25588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, ai, o, c, F, aj, G, g, f, p, ak, H, q, al int32
	var I, h, J, K, r, L, am, s, N, O, P, t, Q, i, an, R int32
	var S, j, k, u, ao, d, ap, T, v, l, U, V, w, W, X, Y int32
	var x, Z, y, z, aq, ar, as, at, au, av, aw, ax, ay, aa, az, e int32
	var aA, ab, A, n, ac, ad, B, ae, C, af, D, E, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_, _, _, _, _, _, _, _, _ = aq, as, au, aw, aB, aD, aF, aL, aN
	ag = m.G0
	b = ag - 128
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&1 != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 81
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c = 0
g:
	F = 64
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if G < 0 {
		goto h
	}
	g = G >> 5
i:
	if c < g {
		goto j
	}
	f = g
k:
	p = g - f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if H&2 != 0 {
		goto l
	}
	q = ak
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.I32_extend16_s(H)
	if I < 0 {
		goto n
	}
	h = I >> 5
o:
	if f < h {
		goto p
	}
	J = h
q:
	K = 0
	if K <= f {
		goto r
	}
	r = K
s:
	L = 0
	am = m.G0
	s = am - 16
	m.G0 = s
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(F)
	N = h - r
	if p < N {
		goto t
	}
	O = N
u:
	P = 0
	if P <= p {
		goto v
	}
	t = P
w:
	if t <= 0 {
		j = L
		goto b
	}
	Q = t << 1
	i = q + r<<1
x:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if F == an {
		goto y
	}
	R = 2
	S = Q - R
	if S != 0 {
		Q = S
		i = i + R
		goto x
	}
	j = L
b:
	m.G0 = s + 16
	if j != 0 {
		goto z
	}
	k = -1
A:
	if 0 <= k {
		goto B
	}
	aa = 2147483647
	az = m.G0
	e = az - 16
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	A = base.I32_extend16_s(ab)
	if A < 0 {
		goto C
	}
	n = A >> 5
D:
	if c < n {
		goto E
	}
	ac = n
F:
	ad = 0
	if ad <= c {
		goto G
	}
	B = ad
H:
	if ab&17 == 0 {
		goto I
	}
J:
	D = -2
	E = l0 + 6
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E + B<<1
	aB = Fn26636(m, b+4, 0, e+12, D)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	m.G0 = e + 16
	aD = Fn25403(m, b+72, b+4, b+68)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn26647(m, b+4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH <= 0 {
		goto K
	}
L:
	Fn25535(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aP == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25407(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	return l1
f:
	Fn25535(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto d
	}
a:
	return 0
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25538(m, b+4, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25531(m, l1, b+4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25523(m, b+4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto M
h:
	g = aj
	goto i
j:
	f = c
	goto k
l:
	q = l0 + 6
	goto m
n:
	h = al
	goto o
p:
	J = f
	goto q
r:
	r = J
	goto s
t:
	O = p
	goto u
v:
	t = O
	goto w
y:
	j = i
	goto b
z:
	k = (j - q) >> 1
	goto A
B:
	u = k - c
	ao = m.G0
	d = ao - 16
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	v = base.I32_extend16_s(T)
	if v < 0 {
		goto N
	}
	l = v >> 5
O:
	if c < l {
		goto P
	}
	U = l
Q:
	V = 0
	if V <= c {
		goto R
	}
	w = V
S:
	if T&17 == 0 {
		goto T
	}
U:
	y = -2
	z = l0 + 6
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + w<<1
	aq = Fn26636(m, b+4, 0, d+12, y)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	m.G0 = d + 16
	as = Fn25403(m, b+72, b+4, b+68)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26647(m, b+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn25400(m, b+72, 64, b+68)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay <= 0 {
		c = k + 1
		goto g
	}
	goto L
N:
	l = ap
	goto O
P:
	U = c
	goto Q
R:
	w = U
	goto S
T:
	W = l - w
	if u < W {
		goto V
	}
	X = W
W:
	Y = 0
	if Y <= u {
		goto X
	}
	x = Y
Y:
	if v&2 != 0 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z != 0 {
		y = x
		z = Z
		goto e
	}
	goto U
V:
	X = u
	goto W
X:
	x = X
	goto Y
Z:
	y = x
	z = l0 + 6
	goto e
C:
	n = aA
	goto D
E:
	ac = c
	goto F
G:
	B = ac
	goto H
I:
	ae = n - B
	if aa < ae {
		goto aa
	}
	C = ae
ab:
	if A&2 != 0 {
		goto ac
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		D = C
		E = af
		goto c
	}
	goto J
aa:
	C = aa
	goto ab
ac:
	D = C
	E = l0 + 6
	goto c
}
func Fn26183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var p, q, r, f, c, s, g, h, i, j, t, u, v, w, k, l int32
	var d, e, n, x, b, y, z, A, B, o, C int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = l0 + r + l7<<2
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = l0 + s + l7<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if l2 == 0 {
		goto e
	}
	if c&536870912 != 0 {
		goto b
	}
f:
	if uint32(int32(uint32(c)>>24)&31) < uint32(l3) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l4) < 65536 {
		goto g
	}
	j = 2
h:
	if j == l6 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, i, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	if h != 0 {
		goto j
	}
k:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c&-1610612736 == -2147483648 {
		goto f
	}
	goto b
g:
	j = 1
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, i, l4)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
c:
	return
j:
	k = 1
	l = l6 + k
	d = f + 4
	e = g + 2
	n = h
l:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(l5+l6<<(uint(k)%32)))) = uint16(x)
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto a
	}
	if uint32(b) <= 16777215 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	if b&536870912 != 0 {
		goto a
	}
o:
	if uint32(int32(uint32(b)>>24)&31) < uint32(l3) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, z, l5, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
a:
	o = n - 1
	if o != 0 {
		d = d + 4
		e = e + 2
		n = o
		goto l
	}
	goto k
m:
	Fn26183(m, l0, l1, l2, l3, l4, l5, l, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto a
n:
	if b&-1610612736 == -2147483648 {
		goto o
	}
	goto a
	goto a
}
func Fn26326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, C, b, D, r, E, F, d, G, H, I, e, J, s, f, g int32
	var t, h, K, u, i, L, v, o, w, x, N, y, O, z, P, j int32
	var Q, R, S, A, T, U, B, V, W, p, k, X, c, Y, l, Z int32
	var aa, ab, q int32
	var ac int64
	n = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < D {
		q = n
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if l1 == r {
		goto g
	}
	d = l1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	G = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn26441(m, b+20, b, b+76)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < I {
		goto i
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 127 {
		goto j
	}
k:
	s = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(s)
	f = l0 + 2
	g = b + 9
	t = 4
m:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto n
	}
o:
	u = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto q
	}
r:
	v = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(v)
	o = 2
	w = t - o
	if o < w {
		f = f + 4
		g = g + o
		t = w
		goto m
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(x)
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = Fn26784(m, 8581621, N, b+76)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = Fn26792(m, y, 24297488, y, b+76)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = Fn26786(m, z, b+8, z, b+76)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26785(m, j, l2, l3, b+76)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A <= 0 {
		p = A
		k = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	T = Fn26785(m, j, 8606872, l3, b+76)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B <= 0 {
		p = B
		k = T
		goto d
	}
	V = Fn26325(m, l0, d, 1, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
b:
	if j == 0 {
		l = c
		goto e
	}
	Fn26767(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = c
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if Z == 0 {
		q = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25407(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = l
c:
	m.G0 = b + 80
	return q
g:
	E = Fn25518(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto h
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = n
	goto e
j:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[151])))
	if int32(uint32(J)>>(uint(e)%32))&1 != 0 {
		s = e
		goto l
	}
	goto k
n:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[151])))
	if int32(uint32(K)>>(uint(h)%32))&1 != 0 {
		u = h
		goto p
	}
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[151])))
	if int32(uint32(L)>>(uint(i)%32))&1 != 0 {
		v = i
		goto s
	}
	goto r
d:
	switch p + 128 {
	case 0:
		goto t
	case 1:
	default:
		c = k
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	c = k
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X == -127 {
		c = k
		goto b
	}
	goto f
	goto f
}
func Fn26673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, b, u, k, c, e, l, v, w, n, x, o, y, p, z int32
	var f, d, A, g, B, q, C, r, D, h, E, i, s, F, G, H int32
	var I, J, K, L, N int32
	j = 0
	t = m.G0
	b = t - 1040
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < j {
		goto e
	}
	c = k >> 5
f:
	if c == 0 {
		goto a
	}
	e = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e <= c {
		goto g
	}
	l = c
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	n = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, l, c*3, b+16, 1024, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if p&17 != 0 {
		f = j
		goto c
	}
	if p&2 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = z
c:
	Fn26912(m, n, y, b+8, f, c, 65533, b+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 15 {
		goto j
	}
	i = n
	s = d
k:
	if s <= 0 {
		goto l
	}
	if d != 15 {
		goto a
	}
m:
	Fn25407(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 1040
	return
e:
	c = u
	goto f
g:
	l = e
	goto h
b:
	return
i:
	f = l0 + 6
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Fn25405(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if r&17 != 0 {
		h = q
		goto d
	}
	if r&2 != 0 {
		h = l0 + 6
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = D
d:
	Fn26912(m, g, C, b+8, h, c, 65533, b+4)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = g
	s = E
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, l1, i, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.T0[K].(func(*base.Module, int32))(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if d == 15 {
		goto m
	}
	goto a
	goto a
}
func Fn26690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, F, G, H, g, c, q, d, h, i, r, I, j, s, t int32
	var e, f, u, v, k, w, x, y, z, A, l, J, K, L, B, C int32
	var b, D, E, n int32
	if l1 < 2 {
		goto a
	}
	o = -1
	p = 0
	F = Fn26635(m, l0, o, o, 1, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < 0 {
		goto d
	}
	c = g >> 5
e:
	q = 0
	if c <= q {
		goto f
	}
	d = q
g:
	h = c - d
	if h < l1 {
		goto h
	}
	i = l1
i:
	r = l0 + 6
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto j
	}
	j = I
k:
	s = 1
	t = d << (uint(s) % 32)
	e = t + j
	f = j + (t + i<<(uint(s)%32)) - 4
	u = 0
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	k = 2
	w = f + k
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(v)
	y = 64512
	z = 55296
	A = u | base.B2i32(v&y == z) | base.B2i32(x&y == z)
	l = e + k
	if uint32(l) < uint32(f) {
		e = l
		f = f - k
		u = A
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if A|base.B2i32(J&64512 == 55296) == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&2 != 0 {
		goto m
	}
	B = K
n:
	C = d<<1 + B
	b = C
o:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if D&64512 != 56320 {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if E&64512 != 55296 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(E)
	n = b + 4
p:
	if uint32(n) < uint32(C+i<<1-2) {
		b = n
		goto o
	}
a:
	return
c:
	return
d:
	c = H
	goto e
f:
	d = c
	goto g
h:
	if h < 2 {
		goto a
	}
	i = h
	goto i
j:
	j = r
	goto k
m:
	B = r
	goto n
b:
	n = b + 2
	goto p
}
func Fn27120(m *base.Module, l0 int32) int32 {
	a := m.M
	var bl, u, b, an, ao, O, c, P, l, ap, Q, aq, ar, v, w, as int32
	var at, bm, x, au, av, aw, R, d, S, n, ax, T, ay, az, y, z int32
	var aA, aB, bn, aC, aD, U, e, V, o, aE, W, aF, aG, A, B, aH int32
	var aI, bo, aJ, aK, X, f, Y, p, aL, Z, aM, aN, C, D, aO, aP int32
	var bp, aQ, aR, aa, g, ab, q, aS, ac, aT, aU, E, F, aV, aW, bq int32
	var aX, aY, ad, h, ae, r, aZ, af, a0, a1, G, H, a2, a3, br, a4 int32
	var a5, ag, i, ah, s, a6, ai, a7, a8, I, J, a9, ba, bs, bb, bc int32
	var aj, j, ak, t, bd, al, be, bf, K, L, bg, bh, bt, k, bi, bj int32
	var am, bk, bu, N int32
	bl = m.G0
	u = bl - 16
	m.G0 = u
	if l0 == 0 {
		goto n
	}
	b = l0 + 32
	an = 9293700
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao == 0 {
		goto o
	}
	O = l0 + 33
	c = an
	P = 6
	l = ao
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != ap {
		v = c
		w = l
		goto a
	}
	if ap == 0 {
		v = c
		w = l
		goto a
	}
	if P == 0 {
		v = c
		w = l
		goto a
	}
	Q = 1
	aq = c + Q
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ar != 0 {
		O = O + Q
		c = aq
		P = P - Q
		l = ar
		goto p
	}
	v = aq
	w = 0
a:
	as = v
	at = w
q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at-bm == 0 {
		goto r
	}
	av = 9293763
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 0 {
		goto s
	}
	R = l0 + 33
	d = av
	S = 6
	n = aw
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != ax {
		y = d
		z = n
		goto b
	}
	if ax == 0 {
		y = d
		z = n
		goto b
	}
	if S == 0 {
		y = d
		z = n
		goto b
	}
	T = 1
	ay = d + T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if az != 0 {
		R = R + T
		d = ay
		S = S - T
		n = az
		goto t
	}
	y = ay
	z = 0
b:
	aA = y
	aB = z
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB-bn == 0 {
		goto l
	}
	aC = 9294534
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aD == 0 {
		goto v
	}
	U = l0 + 33
	e = aC
	V = 6
	o = aD
w:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != aE {
		A = e
		B = o
		goto c
	}
	if aE == 0 {
		A = e
		B = o
		goto c
	}
	if V == 0 {
		A = e
		B = o
		goto c
	}
	W = 1
	aF = e + W
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != 0 {
		U = U + W
		e = aF
		V = V - W
		o = aG
		goto w
	}
	A = aF
	B = 0
c:
	aH = A
	aI = B
x:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI-bo == 0 {
		goto l
	}
	aJ = 9294550
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK == 0 {
		goto y
	}
	X = l0 + 33
	f = aJ
	Y = 6
	p = aK
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != aL {
		C = f
		D = p
		goto d
	}
	if aL == 0 {
		C = f
		D = p
		goto d
	}
	if Y == 0 {
		C = f
		D = p
		goto d
	}
	Z = 1
	aM = f + Z
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aN != 0 {
		X = X + Z
		f = aM
		Y = Y - Z
		p = aN
		goto z
	}
	C = aM
	D = 0
d:
	aO = C
	aP = D
A:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP-bp != 0 {
		goto B
	}
l:
	k = l0 + 39
e:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bi == 0 {
		goto f
	}
	bj = bi
	am = k + 1
C:
	if 9 < uint32((bj-48)&255) {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bk != 0 {
		bj = bk
		am = am + 1
		goto C
	}
	N = k
g:
	m.G0 = u + 16
	return N
n:
	N = 9355702
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	Fn27078(m, l0+100, 8571707, u)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto D
	}
	N = 9355702
	goto g
o:
	as = an
	at = 0
	goto q
r:
	x = l0 + 40
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if au == 0 {
		goto f
	}
	if au == 32 {
		k = x
		goto e
	}
	x = x + 1
	goto E
B:
	aQ = 9294499
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR == 0 {
		goto F
	}
	aa = l0 + 33
	g = aQ
	ab = 5
	q = aR
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != aS {
		E = g
		F = q
		goto h
	}
	if aS == 0 {
		E = g
		F = q
		goto h
	}
	if ab == 0 {
		E = g
		F = q
		goto h
	}
	ac = 1
	aT = g + ac
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aU != 0 {
		aa = aa + ac
		g = aT
		ab = ab - ac
		q = aU
		goto G
	}
	E = aT
	F = 0
h:
	aV = E
	aW = F
H:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW-bq != 0 {
		goto I
	}
J:
	k = l0 + 38
	goto e
s:
	aA = av
	aB = 0
	goto u
v:
	aH = aC
	aI = 0
	goto x
y:
	aO = aJ
	aP = 0
	goto A
K:
	a4 = 9294528
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a5 == 0 {
		goto L
	}
	ag = l0 + 33
	i = a4
	ah = 4
	s = a5
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != a6 {
		I = i
		J = s
		goto i
	}
	if a6 == 0 {
		I = i
		J = s
		goto i
	}
	if ah == 0 {
		I = i
		J = s
		goto i
	}
	ai = 1
	a7 = i + ai
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a8 != 0 {
		ag = ag + ai
		i = a7
		ah = ah - ai
		s = a8
		goto M
	}
	I = a7
	J = 0
i:
	a9 = I
	ba = J
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba-bs == 0 {
		goto m
	}
	bb = 9293620
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc == 0 {
		goto O
	}
	aj = l0 + 33
	j = bb
	ak = 4
	t = bc
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != bd {
		K = j
		L = t
		goto j
	}
	if bd == 0 {
		K = j
		L = t
		goto j
	}
	if ak == 0 {
		K = j
		L = t
		goto j
	}
	al = 1
	be = j + al
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bf != 0 {
		aj = aj + al
		j = be
		ak = ak - al
		t = bf
		goto P
	}
	K = be
	L = 0
j:
	bg = K
	bh = L
Q:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh-bt == 0 {
		goto m
	}
	N = 9355702
	goto g
F:
	aV = aQ
	aW = 0
	goto H
I:
	aX = 9294903
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aY == 0 {
		goto R
	}
	ad = l0 + 33
	h = aX
	ae = 5
	r = aY
S:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != aZ {
		G = h
		H = r
		goto k
	}
	if aZ == 0 {
		G = h
		H = r
		goto k
	}
	if ae == 0 {
		G = h
		H = r
		goto k
	}
	af = 1
	a0 = h + af
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a1 != 0 {
		ad = ad + af
		h = a0
		ae = ae - af
		r = a1
		goto S
	}
	G = a0
	H = 0
k:
	a2 = G
	a3 = H
T:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3-br != 0 {
		goto K
	}
	goto J
R:
	a2 = aX
	a3 = 0
	goto T
m:
	k = l0 + 37
	goto e
L:
	a9 = a4
	ba = 0
	goto N
O:
	bg = bb
	bh = 0
	goto Q
D:
	return 0
}
func Fn27333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, j, f, L, k, N, O, q, r, P, Q, R, s, t, S int32
	var T, U, u, v, V, W, X, w, x, b, l, g, Y, n, Z, aa int32
	var y, z, ab, ac, ad, A, B, ae, af, ag, C, D, ah, ai, aj, E int32
	var F, ak, h, d, al, o, am, an, ao, G, ap, i, e, aq, p, ar int32
	var as, at, H, au int32
	var I, av, aw, ax, ay, az, aA, aB, aC, J, aD, aE, aF, aG, aH, aI int64
	var aJ, aK int64
	K = m.G0
	c = K - 192
	m.G0 = c
	if l1 != 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(l0+72))) = I
		*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = I
		av = *(*int64)(unsafe.Add(a, _consts[152]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = av
		aw = *(*int64)(unsafe.Add(a, _consts[153]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
		ax = *(*int64)(unsafe.Add(a, _consts[154]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
		ay = *(*int64)(unsafe.Add(a, _consts[155]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
		az = *(*int64)(unsafe.Add(a, _consts[156]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
		aA = *(*int64)(unsafe.Add(a, _consts[157]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aA
		aB = *(*int64)(unsafe.Add(a, _consts[158]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aB
		aC = *(*int64)(unsafe.Add(a, _consts[159]))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aC
		base.MemoryFill(m, c - -64, int32(54), int32(128))
		j = 0
		for {
			f = c - -64 + j
			L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			k = l1 + j
			N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			O = L ^ N
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
			q = 1
			r = f + q
			P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(k+q))))
			R = P ^ Q
			*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(R)
			s = 2
			t = f + s
			S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			T = int32(*(*uint8)(unsafe.Add(a, uint32(k+s))))
			U = S ^ T
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(U)
			u = 3
			v = f + u
			V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
			W = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			X = V ^ W
			*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(X)
			w = j + 4
			if w != 32 {
				j = w
				continue
			}
			break
			break
		}
		x = -64
		Fn27355(m, l0, c-x, 128)
		a = m.M
		b = l0 + 208
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0+280))) = J
		*(*int64)(unsafe.Add(a, uint32(b-x))) = J
		aD = *(*int64)(unsafe.Add(a, _consts[152]))
		*(*int64)(unsafe.Add(a, uint32(b))) = aD
		aE = *(*int64)(unsafe.Add(a, _consts[153]))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
		aF = *(*int64)(unsafe.Add(a, _consts[154]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
		aG = *(*int64)(unsafe.Add(a, _consts[155]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
		aH = *(*int64)(unsafe.Add(a, _consts[156]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
		aI = *(*int64)(unsafe.Add(a, _consts[157]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
		aJ = *(*int64)(unsafe.Add(a, _consts[158]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
		aK = *(*int64)(unsafe.Add(a, _consts[159]))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
		base.MemoryFill(m, c - -64, int32(92), int32(128))
		l = 0
		for {
			g = c - -64 + l
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			n = l1 + l
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			aa = Y ^ Z
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
			y = 1
			z = g + y
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			ad = ab ^ ac
			*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ad)
			A = 2
			B = g + A
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
			ag = ae ^ af
			*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ag)
			C = 3
			D = g + C
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
			aj = ah ^ ai
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
			E = l + 4
			if E != 32 {
				l = E
				continue
			}
			break
			break
		}
		F = c - -64
		Fn27355(m, b, F, 128)
		a = m.M
		ak = m.G0
		h = ak - 16
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
		d = 0
		for {
			al = *(*int32)(unsafe.Add(a, uint32(h)+12))
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(al+d))) = uint8(o)
			am = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(am+d+1))) = uint8(o)
			an = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(an+d+2))) = uint8(o)
			ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(ao+d+3))) = uint8(o)
			G = d + 4
			if 128 != G {
				d = G
				continue
			}
			break
			break
		}
		ap = m.G0
		i = ap - 16
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
		e = 0
		for {
			aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
			p = 0
			*(*uint8)(unsafe.Add(a, uint32(aq+e))) = uint8(p)
			ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(ar+e+1))) = uint8(p)
			as = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(as+e+2))) = uint8(p)
			at = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(at+e+3))) = uint8(p)
			H = e + 4
			if 64 != H {
				e = H
				continue
			}
			break
			break
		}
		m.G0 = c + 192
		return
	}
	Fn27482(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, B, p, q, r, h, i, s, t, u int32
	var v, c, w, j, x, d, y, z, k, A int32
	if l3 != 0 {
		goto d
	}
	b = 25709952
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		k = -2
		goto b
	}
	if e != 0 {
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[62]))
	if l != 0 {
		goto i
	}
	n = 25709480
	*(*int32)(unsafe.Add(a, _consts[62])) = n
	o = n
j:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		goto k
	}
	p = f - 194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[160])))
	r = l2 - 1
	if r == 0 {
		A = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u-16|(i>>26+u)) {
		goto a
	}
	v = 1
	c = s - v
	w = i
	j = h + v
	x = t
m:
	d = x&255 - 128 | w<<6
	if 0 <= d {
		goto n
	}
	if c == 0 {
		A = d
		goto c
	}
	y = 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if z < -64 {
		c = c - y
		w = d
		j = j + y
		x = z
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, _consts[59])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	k = -1
b:
	return k
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	return -2
f:
	if e != 0 {
		goto a
	}
	return 0
g:
	h = l1
	i = e
	s = l2
	goto l
h:
	if l0 != 0 {
		goto o
	}
p:
	return base.B2i32(g != 0)
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto p
i:
	o = l
	goto j
k:
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if l0 != 0 {
		goto q
	}
r:
	return l2 - c
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto r
}
