//go:build !arm64 && !amd64

package p158

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p157"
	"math"
	"unsafe"
)

func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = Fn9547(m, g, t)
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
	Fn9530(m, B, E, 0, D, C)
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
	b = Fn324(m)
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
	J = Fn125(m, h+16, as, b, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn325(m, b)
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
	Fn9529(m, s, 2)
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
	ak = Fn9553(m, i, c+12, x)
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
	ap = Fn27780(m, 0, 1000, d+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	aq = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aq)
	goto u
k:
	au = Fn122(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	Fn347(m, b, f)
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
func Fn158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, e, f, y, i, z, g, A, B, l, n, C, o, D, d int32
	var E, F, G, j, h, H, p, I, q, J, K, r, s, t, L, N int32
	var O, P, k, Q, u, R, v, S, w, T, U, V, b int32
	_ = O
	c = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	f = Fn11258(m, l1, 8794020, 4)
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
	i = Fn11258(m, l1, 8809347, 13)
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
	g = Fn11258(m, l1, 8817630, 8)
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
	s = 9749860
f:
	t = Fn123(m, K+16, s)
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
	O = Fn9574(m, e, N)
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
	T = Fn143(m, R, v+u, S, w, e, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn11805(m, e)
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
	d = Fn11788(m, l+n, C, 9300121, 1, o+n, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = 0
	h = Fn143(m, F, d+16, G, j, j, j)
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
	Fn9443(m, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = h
		goto a
	}
b:
	return 0
g:
	Fn28045(m, d)
	a = m.M
	b = h
	goto a
e:
	s = r
	goto f
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, v, h, i, w, x, c, y, n, o, e, p, z, f, A int32
	var B, j, C, D, k, d, E, F, G, H, I, J, K, L, q, N int32
	var r, l, O, P, Q, R, g, S, s, t int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn15875(m, l0+24, v)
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
	c = Fn9490(m, l2&-8+24)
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
	f = Fn9474(m)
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
	Fn10039(m, k, E, F, b, 2, b+16, d, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11805(m, b+32)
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
	Fn11880(m, 8668420, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = d
c:
	Fn11805(m, b)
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
	L = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	C = 8673838
	if B == C {
		goto l
	}
	i = B
	j = C
	D = 2
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))))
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
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Fn11258(m, ae, 8604255, 14)
	a = m.M
	if H == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(af+20)))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn8929(m, 8704738, 16, 9291592, 0)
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
	ac = Fn11427(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = ac
	goto g
j:
	u = l1 + 16
	v = 8771463
	if u == v {
		goto s
	}
	e = u
	f = v
	w = 3
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))))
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
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	if al != 0 {
		goto y
	}
	K = 0
z:
	am = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ao
	if b == c {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	if ap == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if o == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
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
	r = 8667649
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
	Fn802(m)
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
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aj
	return 0
y:
	K = 16
	goto z
A:
	L = 32
	goto B
C:
	Fn8929(m, 8704738, 2, 8461592, 0)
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
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	f = Fn28022(m, l2)
	a = m.M
	g = Fn9490(m, f&-8+24)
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
	Fn1041(m, l0, l0+100, b, 3, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 0 {
		goto h
	}
	Fn986(m, l0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 4 {
		goto i
	}
	x = Fn11642(m, b, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = x
b:
	Fn11805(m, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11805(m, c+-16)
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
func Fn1072(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9547(m, j, z)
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
	Fn9530(m, D, G, 0, E, F)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9656(m, S, T, 8827883, 4, t)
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
	Fn9529(m, o, 3)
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
	L = Fn28022(m, g+s)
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
	q = Fn9547(m, f, p)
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
	w = Fn9547(m, i, v)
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
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9656(m, V, W, 8821760, 4, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9656(m, Y, Z, 8823312, 8, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, e, k, y, l, z, f, A, B, n, o, C, p, q, r int32
	var s, D, g, t, b, u, E, F, G, v, H, c, h, I, J, K int32
	var L, N, O, P, Q, i, R, S, d, T, U, w, V int32
	_ = O
	j = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != k {
		goto e
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	n = 1
	o = Fn9547(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto c
	}
	p = 9
	q = f
	r = n
	s = 4
g:
	Fn9530(m, p, r, 0, s, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = t - 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if l2 != 0 {
		goto i
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	T = Fn1483(m, v, b, g, 756, d+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
k:
	m.G0 = d + 16
	goto b
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = k
		q = j
		r = j
		s = 0
		goto g
	}
a:
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	g = B
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	Fn11878(m, 0, 9036108, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	H = m.G0
	c = H - 16
	m.G0 = c
	h = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	J = Fn1483(m, v, b, g, 757, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	O = Fn9574(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+42)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 9908128
m:
	m.G0 = c + 16
	goto b
l:
	Fn11322(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	Fn1511(m, w, l1, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn1275(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9547(m, e, i)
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
	Fn9530(m, n, l, 0, o, k)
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
	d = Fn1484(m, b+40, b+16, p, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	Fn3038(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn1661(m, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn3014(m, b+40)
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
	Fn9529(m, h, h)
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
	Fn11878(m, 0, 9036108, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	H = Fn1663(m, b+16, t, d, b+8)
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
	Fn9538(m, 1, 8584925, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3038(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn1661(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn3014(m, b+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
j:
	Fn3038(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn1661(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn3014(m, b+40)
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
func Fn1276(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, g, n)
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
	Fn9530(m, q, r, 0, s, p)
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
	i = Fn1484(m, b+40, b+16, t, h)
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
	K = Fn1663(m, b+16, d, i, b+8)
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
	Fn9538(m, 1, 8584925, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = f
b:
	Fn3038(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn1661(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3014(m, b+40)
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
	Fn9529(m, l, l)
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
	Fn11878(m, 0, 9036108, e)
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
	Fn1511(m, c, l1, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1390(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn12539(m, w, b)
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
	f = Fn28022(m, k)
	a = m.M
	g = Fn9490(m, f&-8+24)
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
	Fn1206(m, 11, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		i = -1
		goto b
	}
a:
	return 0
g:
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	A = *(*int32)(unsafe.Add(a, _consts[16]))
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
	c = Fn9465(m)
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
	G = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = E
	i = r
	goto b
h:
	base.MemoryCopy(m, p, k, f)
	goto i
}
func Fn1445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, g, v, w, K, f, x, L, N, O, h, P, c, l, i, Q int32
	var n, o, e, y, p, z, q, A, r, B, C, D, s, R, E, t int32
	var F, G, j, S, d, T, k, U int32
	var b, H, u, I float64
	J = m.G0
	g = J - 16
	m.G0 = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 10 {
		goto g
	}
	f = l1
	x = v
h:
	switch x&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
b:
	m.G0 = g + 16
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < l {
		k = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l <= 47 {
		goto m
	}
n:
	n = c + 16
	o = g + 12
	e = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(y == 45)
	z = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		d = e
		goto a
	}
	A = i - p
	if 10 < A {
		d = e
		goto a
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= q) != 0 {
		d = e
		goto a
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if y == 45 {
		goto o
	}
	B = 1
p:
	if i != B {
		goto q
	}
	j = r
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S == 45 {
		goto s
	}
	if j < 0 {
		d = e
		goto a
	}
t:
	d = 1
a:
	if d != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	k = T
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	b = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto u
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(h)) != 0 {
		goto d
	}
	Fn11652(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	f = w + 8
	x = K
	goto h
u:
	Fn11653(m, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = 0
		goto e
	}
f:
	return
v:
	Fn11653(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	H = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto w
	}
	I = u
x:
	h = base.I32_trunc_sat_f64_u(I)
	goto e
w:
	I = base.F64_add(base.F64_ceil(u), H)
	goto x
m:
	if l != 45 {
		k = c
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((Q-58)&255) < 246 {
		k = c
		goto c
	}
	goto n
o:
	B = 2
	goto p
q:
	C = p ^ -1 + i
	D = r
	s = z + 1
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	E = (R - 48) & 255
	if 9 < uint32(E) {
		d = e
		goto a
	}
	t = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = t
		s = s + F
		goto y
	}
	j = t
	goto r
s:
	if j-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - j
	goto t
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	n = 2
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b+B<<(uint(n)%32)))) = t
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(n)%32)))) = t
	u = f + n
	if u != 0 {
		f = u
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = Fn9490(m, D&-8+24)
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
	Fn11805(m, l0)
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
func Fn2099(m *base.Module, l0 int32) {
	a := m.M
	var o, d, G, H, p, g, h, e, i, q, I, J, r, b, s, t int32
	var K, L, N, O, u, v, P, j, w, x, Q, R, y, k, f, z int32
	var c, A, l, S, B, T, U, V, W, X, Y, Z, C, D, aa, n int32
	var E, F, ab int32
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if G != 0 {
		if d < 2 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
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
func Fn2112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, u, v, w, x, y, b, z, i, A, B, j, d, f, k int32
	var C, l, n, g, D, E, F, o, p, G, q, H, I, r, h, e int32
	var s int64
	c = 0
	t = Fn2089(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = c
		goto b
	}
	v = Fn2089(m, 4, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		e = c
		goto b
	}
	x = Fn2089(m, 4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = c
		goto b
	}
	b = Fn9502(m, 7300)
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
	i = Fn9502(m, l1<<2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = i
	if i == 0 {
		goto c
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = s
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = s
	if j < l1 {
		goto d
	}
e:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 412316860512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = l1 - h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = l0 - h
	e = b
b:
	return e
a:
	return 0
c:
	Fn9443(m, b)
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
	k = Fn9503(m, l0, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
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
	Fn9443(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9443(m, b)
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	Fn9443(m, E)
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	q = G
	goto i
}
func Fn2724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, x, y, h, z, i, A, f, B, C, j, k, D, l, n int32
	var o, p, E, b, d, g, F, q, G, r, H, c, s, I, J, K int32
	var L, t, N, O, P, Q, R, S, T, u, U, V, W, v, X int32
	var Y int64
	e = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < e {
		goto d
	}
	Fn2376(m, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != h {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, f, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto c
	}
	l = 9
	n = f
	o = j
	p = 4
g:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	X = m.G0
	m.G0 = X + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 40
	Fn2376(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = d - 32
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		goto h
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c = d - 36
	s = Fn26995(m, 0, b+16, Y, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[35])) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < K {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, t, s, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn26994(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[35])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < S {
		goto j
	}
	u = d - 24
	Fn11805(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(d-16))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = h
	n = e
	o = e
	p = 0
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	b = C
	goto c
h:
	r = 0
	Fn11878(m, r, 8586591, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	Fn2384(m, g, 8436424)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn2384(m, g, 9252480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = 6
	goto l
}
func Fn2734(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, e)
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
	H = Fn9553(m, f, b+44, n)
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
	Fn9530(m, q, p, r, r, o)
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
	Fn2376(m, t)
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
	Fn25410(m, b+8, u, P, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[35])) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < S {
		goto m
	}
	w = b + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch U {
	case 0:
		z = 9357320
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
	Fn9529(m, k, k)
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
	Fn9538(m, 1, 9114832, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	v = 0
	Fn11878(m, v, 8586591, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	Y = Fn25590(m, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	Fn2384(m, t, 8924711)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = 2
	goto e
f:
	c = Fn28022(m, i)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	y = 9357320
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
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, j int64
	var k, l, n, o, p, q, b, r, s, t, c, u, v, w, d, x int32
	var y, z, e, A, B, C, f, D, E, F, g, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	_, _, _, _, _, _ = K, O, R, U, X, aa
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 20863720
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	b = Fn2954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
	s = Fn2983(m, b, 32768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	c = Fn2954(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	v = Fn2983(m, c, 49152)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	d = Fn2974(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	y = Fn2975(m, d, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	e = Fn2974(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	B = Fn2975(m, e, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	f = Fn2974(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	E = Fn2975(m, f, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	g = Fn2974(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	H = Fn2975(m, g, 128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l0
	return 0
c:
	return 3
d:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+122)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = p
	return 0
a:
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	K = Fn2985(m, J, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = Fn2985(m, N, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = Fn2977(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	U = Fn2977(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	X = Fn2977(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn2977(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 1
}
func Fn3565(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 0
	if uint32(l0-160) <= 2096991 {
		goto c
	}
	c = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&c)+uint32(_consts[36]))))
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
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn3562(m, 25634244, l0, g, h, f, 12, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 25634240 {
		goto c
	}
	t = 25634252
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	v = Fn2991(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = v
	x = 25634256
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	z = Fn3544(m, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = z
	j = *(*int32)(unsafe.Add(a, _consts[39]))
	if j == 0 {
		goto c
	}
	B = Fn3537(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = B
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
	Fn2997(m, b+24|4, K)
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
	Fn2997(m, l0+16, E)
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
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	F = *(*int64)(unsafe.Add(a, _consts[40]))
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
	f = Fn9490(m, j+17)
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
	if l4 != 22731904 {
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
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	af = Fn3637(m, l0, g, N-(w+g), l5)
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
func Fn3936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	if l3 == 22056576 {
		goto e
	}
	if l3 == 22724176 {
		goto f
	}
	e = 22738148
	if l2 == 22724176 {
		goto g
	}
	k = l3
h:
	if l2 == 22056576 {
		goto i
	}
	l = k
j:
	if l2 == 22738016 {
		goto k
	}
	n = l
l:
	f = l2
	d = n
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = Fn9490(m, l1+17)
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
	if d != 22731904 {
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
	f = 22738148
	d = l3
	goto b
f:
	f = 22738148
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
func Fn3993(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if q == 8 {
		goto d
	}
	g = 0
e:
	s = Fn9566(m, p, g, 9069318, c+-16)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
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
	Fn4099(m, T, Y, ad)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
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
func Fn4021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, t, u, v, d, e, w, x, y, z, A int32
	var B, C, c, h, D, E, i, F, G, j, H, I, J, K, k, L int32
	var N, O, P, l, Q, R, S, T, n, U, V, W, X, Y, f, Z int32
	var aa, o, ab int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if r == 8 {
		goto d
	}
	g = 0
e:
	t = Fn9566(m, q, g, 9069318, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	i = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	f = Fn9498(m, 1, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	o = Fn4122(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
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
g:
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
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if G&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4099(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, t, u, v, d, e, w, x, y, z, A int32
	var B, C, c, h, D, E, i, F, G, j, H, I, J, K, k, L int32
	var N, O, P, l, Q, R, S, T, n, U, V, W, X, Y, f, Z int32
	var aa, o, ab int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if r == 8 {
		goto d
	}
	g = 0
e:
	t = Fn9566(m, q, g, 9069318, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	i = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	f = Fn9498(m, 1, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	o = Fn4122(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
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
g:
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
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if G&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4099(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, p, d, q, r, g, s, h, e, t, u, v, i, w int32
	var j, f, b, k, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	var l, U, V int64
	_, _, _, _, _, _, _, _, _, _, _ = q, x, z, B, D, F, H, J, L, O, Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if o < l0 {
		goto c
	}
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 1000000000
	q = Fn27780(m, 0, l, d+8)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = base.I64_div_u_s(U, l)
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	r = Fn27853(m, c+8, 25712092)
	a = m.M
	g = Fn27847(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(h)
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e == h {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		goto d
	}
	u = Fn28015(m, e, 8582221)
	a = m.M
	if u != 0 {
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	b = v
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = Fn27967(m, b, 9299093, c)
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
	J = Fn28034(m, b, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn27970(m, 10, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn27955(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Q = Fn27952(m, b)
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
	i = Fn27962(m, e, 9005980)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[47]))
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
	H = Fn27978(m, 9293853, 6, 1, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	F = Fn27978(m, 9294584, 8, 1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = Fn27978(m, 9293990, 8, 1, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	B = Fn27978(m, 9292883, 6, 1, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	z = Fn27978(m, 9292877, 12, 1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn27830(m, -2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11862(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, w, j, k, b, c, l, x, y, z, A, B, n, d, o int32
	var C, D, E, F, G, p, e, q, H, I, J, K, L, r, N, f int32
	var s, g, t, O, P, Q, R, S, u, T, v, U int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	j = i - w
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = j
g:
	b = l3 + k
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 0 {
		goto n
	}
o:
	return
f:
	k = 0
	goto g
h:
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	x = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if uint32(c) < uint32(x) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if uint32(y) <= uint32(c) {
		goto b
	}
	z = Fn4181(m, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto i
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	n = c - B
	goto p
a:
	return
j:
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(d) < uint32(C) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(D) <= uint32(d) {
		goto c
	}
	E = Fn4181(m, d, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = E
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto k
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	p = d - G
	goto q
l:
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(e) < uint32(H) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(I) <= uint32(e) {
		goto d
	}
	J = Fn4181(m, e, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	goto m
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	r = e - L
	goto r
n:
	f = b + 32
	s = h
s:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto t
	}
u:
	Fn4192(m, f+8, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(v) < uint32(U) {
		f = f + 24
		s = v
		goto s
	}
	goto o
t:
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	O = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if uint32(g) < uint32(O) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if uint32(P) <= uint32(g) {
		goto e
	}
	Q = Fn4181(m, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = Q
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	goto u
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	u = g - S
	goto v
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9543(m, l2)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = i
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
	g = Fn11639(m, d, f+-1)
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
	s = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	if base.B2i32(r < g)&base.B2i32(g < s) == r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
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
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[51])) = h
	y = *(*int32)(unsafe.Add(a, _consts[52]))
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
	T = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[53]))))
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	V = Fn27883(m, T+24459168, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8929(m, 0, 2, 8580673, f+-48)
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
		q = 8710982
	}
G:
	b = q
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9537(m, l2, 8678956, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	e = 0
	goto b
E:
	q = 8705109
	goto G
s:
	b = 8780740
	goto a
r:
	b = 8800673
	goto a
z:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b = 8493992
	goto a
D:
	b = 8896023
	goto a
C:
	b = 8891287
	goto a
w:
	b = 8414685
	goto a
B:
	b = 8839066
	goto a
A:
	b = 8839331
	goto a
y:
	b = 8869551
	goto a
v:
	b = 8758555
	goto a
u:
	b = 8494133
	goto a
t:
	b = 8459864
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
	Fn9538(m, l2, 8959297, f+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	e = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	w = -1
	goto j
k:
	z = 25711880
	*(*int32)(unsafe.Add(a, _consts[52])) = z
	A = z
	goto l
m:
	B = h
	goto n
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11804(m, R)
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
	Fn4428(m, B, l0, 8977052, 562)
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
	Fn4428(m, G, l0, 8977052, 571)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = h
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = Fn9498(m, K, 16)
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
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, A, o, B, C, d, b, p, q, r, D, s, g, e int32
	var E, F, t, G, h, u, i, v, f, H, w, I, x, J, j, y int32
	var z, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	c = Fn9493(m, 4, n, l)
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
	t = Fn11650(m, g)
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
	Fn9443(m, c)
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
	Fn9443(m, f)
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
	Fn28045(m, f)
	a = m.M
	goto b
}
func Fn4689(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9530(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
d:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	X = Fn28022(m, A)
	a = m.M
	if z == X {
		goto j
	}
	B = 2
	C = y
	D = 9
k:
	Fn9530(m, D, B, 0, C, k)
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
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9530(m, 9, 1, 0, 18, d)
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
	n = Fn27171(m, F, A)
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
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	af = Fn9574(m, l1, ae)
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
	x = Fn9547(m, k, w)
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
	Fn9543(m, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
r:
	G = 0
	Fn11878(m, G, 8916859, G)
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
func Fn4766(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	f = 0
	p = Fn10008(m, o, f, 8490653, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = Fn11261(m)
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
	Fn9583(m, l1, 8741141, 4, u, v)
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
	F = Fn11854(m, 0, 9230374, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9581(m, l1, 8809216, 9, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	Fn9582(m, l1, 8809216, 9, 9194421)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9582(m, l1, 8809216, 9, 9170243)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
j:
	Fn9582(m, l1, 8809216, 9, 9079843)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	Fn9582(m, l1, 8809216, 9, 9194776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	Fn9582(m, l1, 8809216, 9, 9173081)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	Fn9582(m, l1, 8809216, 9, 9206855)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	Fn9582(m, l1, 8809216, 9, 9176621)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4980(m *base.Module, l0 int32) int64 {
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
	Fn7777(m, bU+bV, b+96)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bV)
	cv = *(*int64)(unsafe.Add(a, uint32(bW)+1))
	m.G0 = b + 192
	return cv
a:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	b9 = Fn27780(m, 0, 1000, o+8)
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
	Fn7776(m, d, aN)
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
	Fn7776(m, d, ah+E)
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
	ck = Fn12070(m, b, 64)
	a = m.M
	if ck == br {
		goto N
	}
O:
	cm = Fn4941(m, b, 16, 0)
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
	Fn7776(m, e, aU)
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
	Fn7776(m, e, ak+H)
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
	Fn7776(m, f, a1)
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
	Fn7776(m, f, an+K)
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
	Fn7776(m, g, a8)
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
	Fn7776(m, g, aq+O)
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
	Fn7776(m, c, bf)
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
	Fn7776(m, c, at+R)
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
	ch = Fn27780(m, 0, 1000, u+8)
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
	Fn7776(m, h, bm)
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
	Fn7776(m, h, ax+U)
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
	n = Fn28022(m, b)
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
	Fn7776(m, i, bu)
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
	Fn7776(m, i, b+W)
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
	Fn7776(m, j, bB)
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
	Fn7776(m, j, b+Z)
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
	cq = Fn27780(m, 0, 1000, y+8)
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
	Fn7776(m, k, bI)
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
	Fn7776(m, k, aF+ac)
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
	Fn7776(m, l, bP)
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
	Fn7776(m, l, aI+af)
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
func Fn5002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, x, b, y, h, z, i, c, A, d, B, C, j, D, E, e int32
	var F, k, l, G, H, n, o, p, q, r, s, I, J, f, t, K int32
	var u, L, N, O, P, v, Q, R, S, w, T int32
	var U int64
	g = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-12)))
	A = *(*int32)(unsafe.Add(a, uint32(i-16)))
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 4 {
		goto f
	}
	j = 1
	D = Fn9553(m, d, b+28, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		n = d
		o = j
		goto g
	}
h:
	e = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto i
	}
	l = 2
	G = Fn9553(m, e, b+24, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto j
	}
	n = e
	o = l
g:
	p = n
	q = o
	r = 9
k:
	s = 0
	Fn9530(m, r, q, s, s, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f < t {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(A)+8))
	L = *(*int32)(unsafe.Add(a, _consts[57]))
	if u != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[O].(func(*base.Module, int32, int32))(m, b+8, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = v + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(U)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(v)), float64(1))))
m:
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = J
	goto c
e:
	h = 2
	Fn9529(m, h, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = g
		q = g
		r = 1
		goto k
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	f = k
	goto c
l:
	Fn9538(m, 2, 9236747, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	R = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, t, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = R
	goto m
}
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn5449(m, l2, b+16, 254, b+284)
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
	am = Fn5449(m, l2, b+16, 254, b+284)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		goto b
	}
	ao = Fn11261(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = Fn11308(m, aq, b)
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
	av = Fn5514(m, l2, base.I64_extend_i32_u(u), 0, b)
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
	h = Fn5463(m, l2, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	y = 9123169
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
	Fn9443(m, h)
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
func Fn5361(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, b, v, w, x, j, y, z, f, k, l, n, A, c, o int32
	var h, p, B, g, C, D, E, q, i, F, G, H, I, J, e, K int32
	var L, N, O, P, r, Q, s, R, S, T, t int32
	_, _ = I, L
	u = m.G0
	d = u - 16
	m.G0 = d
	b = Fn9467(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11260(m, b, w, 1104, 0)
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
	e = Fn11655(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11305(m, b, e)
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
	Fn9443(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Fn11305(m, b, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11303(m, b, F)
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
	C = Fn11638(m, h+16, p, d+12, g, g, g, g)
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
	Fn11320(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9487(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	goto h
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, b, E, o, F, h, G, H, p, q, I, r, s, J, i int32
	var j, k, l, K, e, t, u, L, N, v, O, w, c, x, y, f int32
	var P, Q, R, g, z, A, B, S, T, U, V, C, W, X, n int32
	d = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto g
	}
	p = 1
	q = Fn9547(m, h, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto b
	}
	i = h
	j = 4
	k = p
	l = 9
c:
	Fn9530(m, l, k, 0, j, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = b + 16
	return n
h:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == 0 {
		n = -1
		goto d
	}
	u = 1
	Fn5445(m, b, t<<(uint(u)%32)|u, 9029066, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn5486(m, b, r, l1, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	n = 0
	goto d
f:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		i = d
		j = d
		k = d
		l = 1
		goto c
	}
a:
	return 0
b:
	s = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 7 {
		goto h
	}
	i = s
	j = 6
	k = 2
	l = 9
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	r = H
	goto b
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = 0
	c = O
	x = v
	y = w
	f = w
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P&4 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = Q
	z = f
	A = R
	B = c + 24
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 0 {
		goto n
	}
o:
	C = x - 1
	if C != 0 {
		c = B
		x = C
		y = g
		f = z
		goto k
	}
	goto j
l:
	g = y
	z = f + 1
	A = f
	B = c + 16
	goto m
n:
	if g != 0 {
		goto p
	}
	Fn5481(m, b, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	Fn5483(m, b, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
p:
	Fn5484(m, b, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn9547(m, f, x)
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
	A = Fn9547(m, g, z)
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
	Fn9530(m, G, F, 0, E, D)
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
	J = 9024116
	if d == J {
		goto p
	}
	h = d
	i = J
	K = 8
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[4]))))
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
	P = 9111063
	if d == P {
		goto s
	}
	l = d
	n = P
	Q = 8
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))))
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
	U = 9098672
	if d == U {
		goto v
	}
	q = d
	r = U
	V = 8
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[4]))))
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
	Fn8929(m, Z, 2, 9030682, Z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = -1
	goto e
j:
	w = 2
	Fn9529(m, w, w)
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
	Fn5445(m, b, 2, 9030721, 6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn5484(m, b, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn5486(m, b, H, l1, l4)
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
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn5463(m, l2, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, f, r, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9443(m, f)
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
	x = Fn11309(m, w, b+8)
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
	z = Fn5461(m, l2, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto h
	}
	D = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	h = 0
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	F = Fn5514(m, l2, Q, h, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn5521(m, b+8)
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
	N = Fn11309(m, L, b+8)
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
	e = Fn5463(m, l2, b+8)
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
	Fn9593(m, l3, d)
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
	Fn9443(m, e)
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
	Fn9593(m, l3, 0)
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
func Fn5989(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11753(m, l0, l1, 4, 4531, 4532)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 15
	D = Fn11745(m, b+8, g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 15
	k = e + F
	X = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[61]))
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
	H = Fn11745(m, b+8, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = J
	goto f
g:
	N = Fn11745(m, b+8, f, 0)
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
	R = Fn11745(m, b+8, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = T
	goto l
}
func Fn6169(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 8734331, b+32)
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
	x = Fn9574(m, l1, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = 25638380
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+64))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = A
	if e != 0 {
		goto f
	}
	if j != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	S = Fn10008(m, R, 0, 8503603, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn10039(m, e, l, K, d, d, d, L, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[59]))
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
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	H = Fn10008(m, G, 0, 9034710, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn6226(m *base.Module, l0 int32, l1 int32) {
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
	Fn11809(m, l1)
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
	N = Fn10035(m, l1, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	if i != 0 {
		goto p
	}
q:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
p:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	if v == w {
		goto d
	}
	goto q
g:
	Fn11872(m, 8192, 8500988, 0)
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
	Fn11872(m, 8192, 8500988, 0)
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
func Fn6336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, f, p, q, r, s, g, d, e, t, h, i int32
	var u, b, v, w, x, y, z, A, B, j, C int32
	var D, E, F int64
	_ = y
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	n = Fn9565(m, l, 9291181, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if p != 2 {
		goto c
	}
	Fn6322(m, 2, 8777007)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
a:
	return
c:
	if f == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if r&1 == 0 {
		goto d
	}
	Fn6320(m, 8462313)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn9490(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(i)
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == i {
		goto b
	}
	b = Fn9466(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(w)
	D = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = F
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = Fn11415(m, b, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, h, g+16, d)
	goto f
}
func Fn6484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, K, L, N, j, p, q, r, O, c, s, P, Q int32
	var R, h, S, T, d, e, U, t, V, W, u, X, Y, Z, k, f int32
	var aa, ab, ac, v, w, g, i, x, l, ad, y, ae, z, A, B, af int32
	var ag, C, D, E, n, o, F, G, ah, ai, aj int32
	_ = Q
	H = m.G0
	b = H - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	J = Fn9565(m, I, 8496183, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p == 10 {
		goto d
	}
	c = j
	s = p
e:
	if s&255 != 6 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if S != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = Fn9490(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if W != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
m:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != aa {
		goto n
	}
	v = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	if f == g {
		goto b
	}
	if f != 1 {
		goto o
	}
	o = g
	F = g
p:
	G = v + o
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj = ah + (ai + F)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	c = r
	s = O
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[70]))
	Q = Fn9987(m, P, 8918451, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(T) < 2 {
		k = h
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, t, h+16, d)
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X - 1
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9541(m, ab, 1, 8737624, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	i = g
	x = g
q:
	l = v + i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = w + i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = x + ad + ae
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	A = 1
	B = l + A
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 8
	D = af + (ag + int32(uint32(z)>>(uint(C)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(D)
	E = int32(uint32(D) >> (uint(C) % 32))
	n = i + 2
	if f&-2 != n {
		i = n
		x = E
		goto q
	}
	if f&1 == 0 {
		goto b
	}
	o = n
	F = E
	goto p
}
func Fn6488(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9565(m, j, 8509706, b)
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
	c = Fn9490(m, e&-8+24)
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
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9541(m, q, 2, 8749791, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9541(m, t, 3, 8747408, 0)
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
	y = Fn27512(m, c+16, f+16, f, h-16, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto h
i:
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6499(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8509706, b)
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
	c = Fn9490(m, f&-8+24)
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
	A = Fn27403(m, g, y, I, z, e+32, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9541(m, p, 2, 8749743, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9541(m, s, 3, 8749086, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	v = Fn9987(m, u, 8424513, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	E = Fn9987(m, D, 8591181, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6749(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn6726(m, h-4168)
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
	Fn11882(m, 8391864, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 8208
	return
d:
	Fn9528(m)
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
	E = Fn27808(m, k, b+4112, 4095)
	a = m.M
	c = E
f:
	if c == -1 {
		goto g
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b+4112+c))) = uint8(N)
	d = Fn9490(m, c&-8+24)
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
	A = Fn8908(m, k, b+16, g, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		D = Fn27808(m, b+16, b+4112, 4095)
		a = m.M
		c = D
		goto f
	}
	l = 0
	Fn8929(m, l, 2, 8395835, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	o = *(*int32)(unsafe.Add(a, _consts[52]))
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
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[53]))))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = Fn27883(m, H+24459168, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	K = Fn10008(m, F, 0, 8571978, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	p = 25711880
	*(*int32)(unsafe.Add(a, _consts[52])) = p
	q = p
	goto k
l:
	r = n
	goto m
h:
	base.MemoryCopy(m, s, b+4112, c)
	goto i
}
func Fn7007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, w, b, x, i, y, j, z, c, k, A, B, C, e int32
	var D, l, n, E, F, f, G, H, I, J, o, K, L, d, N, g int32
	var O, p, P, h, q, Q, r, R, S, T, U, s, V int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if x == -1 {
		goto f
	}
	j = b - 120
	Fn6976(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = b - 96
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+64))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.T0[B].(func(*base.Module, int32))(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = b - 56
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	l = D + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(b-36)))
	if n != -1 {
		goto g
	}
h:
	Fn6976(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = m.T0[L].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = p
	*(*int32)(unsafe.Add(a, uint32(b-84))) = O
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if p&65280 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
c:
	h = b - 72
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+64))
	r = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if r != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	s = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = s
b:
	V = m.G0
	m.G0 = V + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
f:
	i = 0
	Fn11878(m, i, 8923822, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if n <= l-E {
		goto b
	}
	goto h
i:
	m.T0[r].(func(*base.Module, int32, int32))(m, q, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	if S == 0 {
		goto b
	}
	Fn11805(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	goto j
}
func Fn7076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, d, w, Y, x, Z, y, z, aa, A, B, C, D, ab, ac, c int32
	var ad, ae, af, b, E, ag, ah, l, n, ai, F, o, G, e, f, aj int32
	var H, ak, al, I, p, J, q, g, h, K, am, an, ao, L, ap, N int32
	var aq, O, P, i, ar, as, Q, r, j, at, au, s, av, aw, R, ax int32
	var ay, S, az, aA, t, u, T, U, V, aB, v, W, aC, k, aD int32
	var aE int64
	_, _ = ag, az
	X = m.G0
	d = X - 16
	m.G0 = d
	w = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != w {
		goto m
	}
	z = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto n
	}
	A = 1
	B = z
	C = 9
	D = 18
o:
	Fn9530(m, C, A, 0, D, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = ac + -64
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = Fn7071(m, d+8, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am&4 != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aq|h)<<2)))
	if O == -1 {
		r = K
		goto c
	}
	P = O
s:
	i = P + N
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != h {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if as != 0 {
		goto e
	}
	j = i
f:
	if j == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	t = at
t:
	u = t + 8
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if T&65280 == 0 {
		k = u
		goto h
	}
	if T&255 == 10 {
		goto u
	}
	v = u
v:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	k = v
h:
	aE = *(*int64)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aE
	goto b
m:
	x = 1
	Fn9529(m, x, x)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		y = 0
		A = y
		B = 0
		C = w
		D = y
		goto o
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
g:
	ay = *(*int32)(unsafe.Add(a, _consts[72]))
	S = 0
	az = Fn10008(m, ay, S, 8881101, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	R = aw - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	if s != 0 {
		t = s
		goto t
	}
	goto g
w:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	s = au
	goto i
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto x
	}
	l = E
y:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ai|l)<<2)))
	if F == -1 {
		goto z
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == b {
		q = o
		goto k
	}
	e = o
	f = G
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aj != l {
		goto d
	}
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != ak {
		goto d
	}
	al = Fn28009(m, f+16, b+16, H)
	a = m.M
	if al == 0 {
		q = e
		goto k
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == -1 {
		goto B
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != b {
		e = p
		f = J
		goto A
	}
	q = p
k:
	g = q
l:
	if g != 0 {
		goto w
	}
	s = 0
	goto i
x:
	ag = Fn11774(m, b)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ah
	goto y
z:
	g = 0
	goto l
B:
	g = 0
	goto l
c:
	j = r
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) < uint32(an) {
		goto C
	}
D:
	j = 0
	goto f
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = ao + h<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ap != 0 {
		r = L
		goto c
	}
	goto D
E:
	r = K
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != -1 {
		P = Q
		goto s
	}
	goto E
u:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = U + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+17)))
	if aB == 0 {
		k = V
		goto h
	}
	v = V
	goto v
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, c, C, p, q, D, d, k, l, E, r, F, G, H, I, e int32
	var J, K, s, L, f, t, N, O, P, Q, R, S, T, u, U, V int32
	var g, n, o, W, v, X, Y, Z, aa, h, ab, ac, w, ad, i, x int32
	var ae, af, y, ag, z, ah, b int32
	var A, ai, j float64
	B = m.G0
	c = B - 32
	m.G0 = c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch C - 5 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(p)
	b = 4
a:
	m.G0 = c + 32
	return b
e:
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	if base.F64_eq(j, j) != 0 {
		b = 5
		goto a
	}
	z = 0
	Fn9538(m, l1, 8935885, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = z
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if D == 0 {
		goto k
	}
	P = Fn11703(m, q, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	switch P - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V != 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 6
	goto a
h:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = A
	j = A
	goto e
k:
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[73]))
	if k == d {
		f = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 1 {
		e = l
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if F&252 != 204 {
		e = l
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[74]))
	H = *(*int32)(unsafe.Add(a, uint32(r)+16))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<2)))
	e = I
f:
	if l1 == 0 {
		f = d
		goto c
	}
	if e == 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(J) < uint32(l1) {
		f = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+28))
	s = 20
	L = *(*int32)(unsafe.Add(a, uint32(K+l1*s-s)))
	f = L + 16
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	t = 0
	Fn8929(m, t, 2, 9212705, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[59]))
	if O != 0 {
		b = t
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 4
	goto a
b:
	return 0
m:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = ai
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 1 {
		goto p
	}
	u = 4
q:
	b = u
	goto a
p:
	u = 7
	goto q
n:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	if n == g {
		i = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W == 1 {
		h = o
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if X&252 != 204 {
		h = o
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	h = aa
g:
	if l1 == 0 {
		i = g
		goto d
	}
	if h == 0 {
		i = g
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ab) < uint32(l1) {
		i = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+28))
	w = 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac+l1*w-w)))
	i = ad + 16
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	x = 0
	Fn8929(m, x, 2, 8917687, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	if af != 0 {
		b = x
		goto a
	}
	goto o
j:
	y = 0
	Fn9538(m, l1, 8935923, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = y
	goto a
}
func Fn7315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, h, r, d, s, i, t, u, e, j, k, v, l, w int32
	var x, y, z, A, B, C, D, c, n, E, F, f, g, o, G, H int32
	var I int32
	var J, K int64
	p = m.G0
	b = p - 96
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if q != 2 {
		goto d
	}
	i = l0 + 48
	t = Fn9633(m, i, b+32, b+12, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	l = l0 - -64
	Fn9628(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 7 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	B = Fn10037(m, b+32, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch D {
	case 0:
		goto b
	default:
	case 10:
		goto g
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = K
b:
	m.G0 = b + 96
	return
d:
	h = 2
	Fn9529(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto h
	}
	j = 9
i:
	if e != 0 {
		goto j
	}
	k = 12
k:
	Fn9530(m, j, 1, e, k, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	j = 2
	goto i
j:
	k = 0
	goto k
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9530(m, 9, 2, y, 6, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n - 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if o&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
	goto c
l:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9486(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7390(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn12039(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	K = Fn11261(m)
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
	z = Fn27833(m, 1, c+-4, c+-32, 16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	Fn9597(m, l1, z)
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
	Fn9530(m, h, j, 0, i, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	o = 1
	Fn9529(m, o, o)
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
	G = Fn28022(m, e+s)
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
	q = Fn9547(m, d, p)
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
	Fn8929(m, 0, 2, 8518217, b)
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
	Fn8929(m, 0, 2, 8568889, c+-48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, J, b, q, r, K, j, L, N, s, O, P, t, u, v, w int32
	var x, Q, k, l, n, o, R, g, c, y, S, z, T, U, V, A int32
	var W, B, X, C, D, h, Y, Z, E, p, i, aa, F, ab, G, H int32
	var d, e, ac, I, ad int32
	_ = S
	f = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto i
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto j
	}
	s = 1
	O = Fn9553(m, j, b+12, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	k = 9
	l = j
	n = f
	o = s
e:
	Fn9530(m, k, o, 0, n, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = c - 1
	if 20 <= uint32(y) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[75])))
	G = ab
l:
	H = G + g
	d = Fn28022(m, H)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	I = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ad)
	goto f
o:
	g = base.B2i32(x == 0)
	goto b
p:
	g = 1
	goto b
i:
	r = 1
	Fn9529(m, r, 2)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		k = r
		l = f
		n = f
		o = f
		goto e
	}
a:
	return
d:
	t = 0
	if q == 1 {
		g = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == 3 {
		g = t
		goto b
	}
	v = 2
	if u == v {
		goto p
	}
	w = l0 - -64
	x = Fn9550(m, w, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 2 {
		goto o
	}
	k = 9
	l = w
	n = v
	o = 2
	goto e
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto d
k:
	S = 25563512
	z = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if T&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	C = *(*int32)(unsafe.Add(a, uint32(B+(X|c)<<2)))
	if C == -1 {
		p = z
		goto c
	}
	D = C
r:
	h = D + B
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y != c {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Z != 0 {
		goto g
	}
	i = h
h:
	if i != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
c:
	i = p
	goto h
q:
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(c) < uint32(U) {
		goto u
	}
v:
	i = 0
	goto h
u:
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	A = V + c<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if W != 0 {
		p = A
		goto c
	}
	goto v
w:
	p = z
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != -1 {
		D = E
		goto r
	}
	goto w
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if F != 0 {
		G = F
		goto l
	}
	goto t
m:
	base.MemoryCopy(m, I, H, d)
	goto n
}
func Fn7797(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn11264(m, H)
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
	Fn11805(m, l0)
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
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	A = Fn11512(m, h, 8702188, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	S = Fn9143(m, A, 536870915, e+12, 1)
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
	X = Fn11293(m, i, g, h)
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
	V = Fn11310(m, i, w, h)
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
func Fn7991(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9547(m, i, t)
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
	Fn9530(m, w, v, 0, y, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn9490(m, z&-8+24)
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
	Fn9529(m, r, r)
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
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, d, o, p, q, r, g, s, t, u, h, v, w, x, e int32
	var i, j, y, z, k, l, A, f, B, C, D, E, F, G, H, I int32
	var J, c, K, L, N, O, P, Q, R int32
	var S int64
	_, _ = v, D
	n = m.G0
	b = n - 32
	m.G0 = b
	if l5 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&16 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = u
g:
	v = Fn9574(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = x
h:
	i = *(*int32)(unsafe.Add(a, uint32(e-8)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 != 0 {
		goto i
	}
	k = j
j:
	if l6 != 0 {
		goto k
	}
	l = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+16, y, k, l, l4^1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if I == 0 {
		goto c
	}
	if l6 == 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l6)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if K != 0 {
		goto o
	}
	Fn11806(m, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = S
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
d:
	P = *(*int32)(unsafe.Add(a, _consts[59]))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.T0[Q].(func(*base.Module, int32))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if o == 0 {
		e = d
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 9034616, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
f:
	h = g
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = z
	goto j
k:
	l = b + 16
	goto l
m:
	if l4 != 0 {
		goto p
	}
	F = Fn8083(m, l6, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	Fn11805(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	D = Fn8083(m, l6, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = f
	goto b
n:
	Fn11805(m, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	Fn9637(m, c, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, j, k, l, v, c, n, e, f, w, x, o, y, z int32
	var A, B, C, p, g, D, i, d, E, F, q, r, s, G, t, H int32
	var I, J, K, L, N int32
	var O int64
	h = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23161624
	d = h
f:
	E = *(*int32)(unsafe.Add(a, _consts[82]))
	if E != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if d != 0 {
		goto h
	}
	q = 9357320
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if d != 0 {
		goto j
	}
	r = 9357320
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if d != 0 {
		goto l
	}
	s = 9357320
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	t = Fn10008(m, G, 0, 8558726, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Fn9651(m, I, t, 8515749, 6, b+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l0 != 0 {
		goto n
	}
	Fn11805(m, b+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
o:
	l = Fn11264(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		i = h
		goto c
	}
	e = h
	f = 0
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + x*f
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn8193(m, l, y, z, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto q
	}
	p = C
r:
	if A != 0 {
		goto s
	}
	g = e
t:
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	if D != 0 {
		i = g
		goto c
	}
	if f != n-1 {
		e = g
		f = f + 1
		goto p
	}
	i = g
c:
	if c != 0 {
		goto u
	}
v:
	d = i
	goto f
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k != 0 {
		goto o
	}
	goto e
a:
	return
q:
	p = e
	goto r
s:
	g = p
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto v
g:
	Fn9518(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	q = 9260379
	goto i
j:
	r = d
	goto k
l:
	s = 9260179
	goto m
n:
	Fn11805(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
}
func Fn8810(m *base.Module, l0 int32) {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if k != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[85]))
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if p != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn9278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn9267(m, l0, 8, l2)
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
	B = Fn9240(m, g, f+15, 4097)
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
	i = Fn28022(m, f+15)
	a = m.M
	j = Fn9490(m, i&-8+24)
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
	J = Fn9235(m, g, 3)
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
	Fn9443(m, P)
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
	Fn9443(m, y)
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
	L = Fn9235(m, g, 3)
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
	Fn27998(m, d, b, 4, l3)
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
	F = Fn9495(m, d, o, 4, 0)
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
	D = Fn9235(m, g, 3)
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
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, h, n, o, e, f, p, i, q, b, r, s, t, u, v int32
	var w, x, y, z, j, A, B, C, D, E, F, k, g, G, l int32
	d = m.G0
	c = d + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9302(m, h, l3, d+-48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if o == 0 {
		goto d
	}
	e = Fn28022(m, l1)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	b = Fn9464(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = int32(*(*uint16)(unsafe.Add(a, _consts[87])))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = Fn10041(m, v, b, d+-16, 1, d+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn11805(m, d+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11805(m, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if k&254 != 2 {
		g = 0
		goto c
	}
	g = base.B2i32(k == 3)
c:
	Fn11805(m, d+-16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = g
h:
	m.G0 = c - -64
	return l
a:
	return 0
d:
	l = 0
	goto h
e:
	base.MemoryCopy(m, i, l1, e)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 16
	Fn9220(m, l0, l3, 8, 2, 1, 39, 9290693, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn9705(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aa = Fn11745(m, l0, n, 0)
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
	Fn9694(m, l0, l1, 0, l2)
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
	U = Fn11745(m, l0, h, 0)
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
	X = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(X)
	af = *(*int64)(unsafe.Add(a, _consts[89]))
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
	P = Fn11745(m, l0, e, 0)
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
func Fn9729(m *base.Module, l0 int32) {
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
	Fn9443(m, f)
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
	Fn9443(m, g)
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
	Fn9443(m, c)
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
	Fn9443(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
g:
	Fn28045(m, f)
	a = m.M
	goto d
a:
	return
h:
	Fn28045(m, g)
	a = m.M
	goto e
i:
	Fn28045(m, c)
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
	Fn9443(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if p != 0 {
		goto o
	}
	Fn11805(m, d)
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
	Fn28045(m, e)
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
	Fn28045(m, h)
	a = m.M
f:
	goto p
l:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn9797(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9565(m, s, 8990918, b)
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
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	f = Fn11261(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto i
	}
	p = f
j:
	Fn11299(m, p, 8717750, 8, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, _consts[91]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+140))
	R = Fn11292(m, O, Q, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	Fn11872(m, 8192, 9211753, 0)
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
	Fn9596(m, e, c)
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
func Fn9923(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, c, f, n, o, p, g, C, q, D, E, r, F, h, G int32
	var H, i, s, t, I, J, d, e, j, u, v, w, k, K, x, L int32
	var N, y, O, z, P, Q, l, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(f) <= uint32(c) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = E
c:
	F = *(*int32)(unsafe.Add(a, _consts[94]))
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
	t = Fn11712(m, h, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	j = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(j) <= uint32(e) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+124))
	y = N
g:
	O = *(*int32)(unsafe.Add(a, _consts[94]))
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
	*(*int32)(unsafe.Add(a, _consts[93])) = g
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = Fn9491(m, C, p)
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
	*(*int32)(unsafe.Add(a, _consts[93])) = k
	K = *(*int32)(unsafe.Add(a, uint32(d)+124))
	x = Fn9491(m, K, w)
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
func Fn10234(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn10224(m, l0, l1, c, b)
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
	Fn9443(m, O)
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
	J = Fn11716(m, d, e)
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
func Fn10251(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn10241(m, l0, l1, c, b)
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
	Fn9443(m, O)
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
	J = Fn11716(m, d, e)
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
func Fn10335(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn11650(m, e)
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
	Fn11804(m, S)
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
	Fn9443(m, b)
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
func Fn10647(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11655(m, h)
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
	Fn9443(m, c)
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
	Fn10105(m, l, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
		h = 25638056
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
	J = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn9486(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ae, af, h, u, e, ag, j, k, g, ah, ai, v, aj, ak, w int32
	var o, x, al, y, z, A, B, f, C, D, l, E, F, G, H, p int32
	var I, J, K, L, q, N, O, P, i, Q, R, S, am, an, n, T int32
	var U, r, s, V, W, X, Y, Z, c, aa, d, ab, ac, t, ao, ap int32
	var ad, aq int32
	var ar, as, at int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + af
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ag) < uint32(e) {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if an&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + e*28
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(n) <= uint32(e) {
		goto b
	}
	T = b + e<<4 + 48
	U = n - e
	r = U & 7
	if r != 0 {
		goto e
	}
	Y = T
	Z = U
f:
	if 4294967288 < uint32(e-n) {
		goto b
	}
	c = Y
	aa = Z
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = d
	ac = aa - ab
	if ac != 0 {
		c = c + 128
		aa = ac
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t&1 != 0 {
		goto h
	}
	ad = t
i:
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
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
	v = j << 4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = aj + ak
	if g == w {
		goto l
	}
	z = b + v
	A = (w - g) << 4
	if g+1 == j {
		goto m
	}
	B = j - g
	f = z
	C = 0
	D = B & -2
n:
	l = f + A
	E = 40
	F = f + E
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l+E))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	p = 32
	ar = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int64)(unsafe.Add(a, uint32(l+p))) = ar
	I = 24
	J = f + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l+I))) = K
	L = 16
	as = *(*int64)(unsafe.Add(a, uint32(f+L)))
	*(*int64)(unsafe.Add(a, uint32(l+L))) = as
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	q = K | (C | G)
	N = f - p
	O = D - 2
	if O != 0 {
		f = N
		C = q
		D = O
		goto n
	}
	if B&1 == 0 {
		S = q
		goto o
	}
	P = q
	i = N + 32
p:
	Q = A + i
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = R
	at = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	S = P | R
o:
	if S&65280 == 0 {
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
	o = b + v + 41
	x = g - j
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		goto q
	}
	y = x + 1
	if y != 0 {
		o = o - 16
		x = y
		goto r
	}
	goto c
m:
	P = 0
	i = z + 32
	goto p
e:
	s = T
	V = r
s:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	W = s + 16
	X = V - 1
	if X != 0 {
		s = W
		V = X
		goto s
	}
	Y = W
	Z = n - e - r
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+t)))
	ad = ap
	goto i
}
func Fn10931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, t, u, v, w, x, c, i, y, j, d, k, z int32
	var l, e, A, f, g, B, h, C, D, n, o, E, F, G, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if q&2 != 0 {
		goto d
	}
	Fn11805(m, b+56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11805(m, b+72)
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
	r = Fn10932(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
e:
	Fn11872(m, 8, 8871852, 0)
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
func Fn10986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, B, j, C, D, E, k, F, l, n, o, p, G, b, q int32
	var c, H, r, I, g, J, K, L, N, O, h, s, P, Q, d, R int32
	var S, t, u, v, T, i, w, U, e, V, x, y, z, W int32
	var X int64
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = B & -4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
b:
	o = f + 12
	p = Fn10103(m, o, j, 5, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if p != 0 {
		b = p
		q = o
		goto e
	}
	d = 25638056
a:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R))) = d
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = S
	z = 12
i:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return W + 28
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 == 0 {
		e = b
		goto f
	}
	if t&255 == 10 {
		goto k
	}
	i = b
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
	e = i
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+x))) = X
	y = x
	z = V
	goto i
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if H&28 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[63]))
	if r == 0 {
		goto n
	}
	g = r
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == J {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if K&8 == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = Fn11551(m, N, g)
	a = m.M
	h = O
g:
	if h != 0 {
		goto r
	}
	s = 25638056
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch P {
	case 0:
		d = s
		goto a
	default:
	case 8:
		goto j
	}
	Fn10071(m, c, 8405036)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	d = s
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = F + j
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if n == 0 {
		goto b
	}
	b = n
	q = l + 8
	goto e
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(E&15-k) {
		goto b
	}
	goto c
d:
	return 0
m:
	d = b
	goto a
n:
	I = Fn10033(m)
	a = m.M
	g = I
	goto o
p:
	h = 1
	goto g
q:
	h = 0
	goto g
r:
	d = b
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if T == 0 {
		e = v
		goto f
	}
	i = v
	goto l
}
func Fn11282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, B, b, g, q, C, D, d, r, E, h, s, F, t int32
	var u, v, e, G, i, w, x, H, I, f, j, k, c, J, l, y int32
	var z, A int32
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if p != 255 {
		goto c
	}
d:
	if n != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	t = F*12 + 96
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	v = 25638852
	if u == v {
		goto g
	}
	x = Fn9491(m, u, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = x
	I = *(*int32)(unsafe.Add(a, _consts[97]))
	f = I
	j = x
b:
	*(*int32)(unsafe.Add(a, _consts[97])) = f + 8
	k = 12
	c = j + f*k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	base.MemoryFill(m, c+k, int32(0), int32(84))
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	l = base.I32_div_s(c-J, k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	y = l + 1
	z = l
h:
	*(*int32)(unsafe.Add(a, _consts[99])) = y
	A = z
i:
	return A
c:
	B = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(B)
	goto d
e:
	b = o
	g = 0 - o
	q = n * 12
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto k
	}
	h = 12
	s = q - h
	if s != 0 {
		b = b + h
		g = g - h
		q = s
		goto j
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	d = base.I32_div_s(0-(D+g), int32(12))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	r = d + 1
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(E) < uint32(r) {
		y = r
		z = d
		goto h
	}
	A = d
	goto i
g:
	e = Fn9490(m, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = e
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	w = i * 12
	if w == 0 {
		f = i
		j = e
		goto b
	}
	base.MemoryCopy(m, e, v, w)
	f = i
	j = e
	goto b
a:
	return 0
}
func Fn11877(m *base.Module) {
	a := m.M
	var h, q, g, i, r, b, d, j, s, k, t, e, l, u, n, v int32
	var c, w, x, y, z, A, f, B, o, C, D, p, E, F, G int32
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	if q != 0 {
		goto e
	}
f:
	return
e:
	g = h
	i = h
g:
	r = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn9443(m, d)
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
	Fn9443(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b&-2097152)))
	if c == z {
		goto k
	}
	Fn9440(m, 8904480)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn9443(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	goto f
h:
	Fn28045(m, d)
	a = m.M
	goto b
a:
	return
i:
	Fn28045(m, e)
	a = m.M
	goto c
d:
	p = i + 1
	E = *(*int32)(unsafe.Add(a, _consts[100]))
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
	Fn9440(m, 9239617)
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
func Fn11888(m *base.Module, l0 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[91]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	d = ag
	n = ae
	o = af
l:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = U
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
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
	W = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))))
	if A == B {
		goto q
	}
	h = A - B
c:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[91]))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))))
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
	*(*int32)(unsafe.Add(a, _consts[104])) = O
	p = Fn9497(m, N, (O+n)<<2)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, _consts[106])) = p
		P = *(*int32)(unsafe.Add(a, _consts[103]))
		*(*int32)(unsafe.Add(a, _consts[96])) = p + P<<2 - 1
		ai = *(*int32)(unsafe.Add(a, _consts[104]))
		aj = *(*int32)(unsafe.Add(a, _consts[105]))
		q = aj
		Q = p
		r = P
		R = ai
		goto n
	}
	return
}
func Fn12105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, h, ak, b, al, am, n, an, ao, o, p, q, ap, A, r, B int32
	var aq, ar, C, D, as, s, at, E, au, av, F, G, H, aw, ax, ay int32
	var az, t, aA, aB, aC, aD, aE, I, i, aF, aG, aH, e, J, j, c int32
	var K, k, l, L, N, aI, O, P, Q, aJ, R, u, v, S, w, aK int32
	var d, aL, T, g, U, V, x, W, X, Y, Z, aa, ab, ac, y, z int32
	var f, ad, ae, af, ag, ah, ai, aM int32
	aj = m.G0
	h = aj - 32
	m.G0 = h
	Fn12106(m, h, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = Fn9519(m, 1, 92)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Fn9519(m, am+1, 20)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = 0
	p = ao
	q = n
d:
	Fn9611(m, q, p, base.B2i32(o == 0), 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = o + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(A) <= uint32(r) {
		o = A
		p = p + 16
		q = q + 20
		goto d
	}
	if r == 0 {
		goto e
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = 4
	at = *(*int32)(unsafe.Add(a, uint32(as+r<<(uint(s)%32)-s)))
	E = at & s
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av != 0 {
		goto f
	}
	F = D
g:
	G = E<<12 | F | 256
	H = E << 29 >> 31
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	aw = Fn28022(m, l2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[108]))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l2, aw, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA != 0 {
		goto i
	}
	I = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8742
	i = n + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH + H
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(e)
	if i == e {
		goto b
	}
	J = 12
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(J) <= uint32(j) {
		goto k
	}
	c = j
l:
	if j == 0 {
		d = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 1 {
		goto m
	}
	S = K
	w = e
n:
	aK = *(*int32)(unsafe.Add(a, uint32(i+w*20)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(int64(int32(uint32(aK)>>19)&192<<(uint(w<<1+2)%32)) | int64(S))
	d = c
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aL&64 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+d*20)+8))
	if T&100663296 == 0 {
		goto b
	}
	if 11 < uint32(d) {
		goto b
	}
	g = int32(uint32(T)>>19) & 192
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = (0 - c) & 3
	if V != 0 {
		goto o
	}
	y = d
	z = U
p:
	if 3 <= uint32(c-9) {
		goto q
	}
	ai = z
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
b:
	Fn12109(m, b, l0)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		m.G0 = h + 32
		return b
	}
a:
	return 0
e:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar != 0 {
		goto s
	}
	C = B
t:
	G = C
	H = 0
	goto h
s:
	C = 8193
	goto t
f:
	F = 8193
	goto g
i:
	aB = Fn28022(m, t)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[108]))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, t, aB, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	I = aD
	goto j
k:
	c = J
	goto l
m:
	k = n + 48
	l = 2
	L = K
	N = e
u:
	aI = *(*int32)(unsafe.Add(a, uint32(k-20)))
	O = 19
	P = 192
	Q = int32(int64(int32(uint32(aI)>>(uint(O)%32))&P<<(uint(l)%32)) | int64(L))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	R = 2
	u = int32(int64(int32(uint32(aJ)>>(uint(O)%32))&P<<(uint(l+R)%32)) | int64(Q))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = N + R
	if c&14 != v {
		k = k + 40
		l = l + 4
		L = u
		N = v
		goto u
	}
	if c&1 == 0 {
		d = c
		goto c
	}
	S = u
	w = v
	goto n
o:
	x = d<<1 + 2
	W = d
	X = U
	Y = V
v:
	Z = 1
	aa = W + Z
	ab = int32(int64(X) | int64(g<<(uint(x)%32)))
	ac = Y - Z
	if ac != 0 {
		x = x + 2
		W = aa
		X = ab
		Y = ac
		goto v
	}
	y = aa
	z = ab
	goto p
q:
	f = y<<1 + 8
	ad = z
	ae = y - 12
w:
	af = 4
	ag = int32(int64(int32(int64(int32(int64(int32(int64(ad)|int64(g<<(uint(f-6)%32))))|int64(g<<(uint(f-af)%32))))|int64(g<<(uint(f-2)%32)))) | int64(g<<(uint(f)%32)))
	ah = ae + af
	if ah != 0 {
		f = f + 8
		ad = ag
		ae = ah
		goto w
	}
	ai = ag
	goto r
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = Fn28015(m, d, o)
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
	t = Fn28015(m, d, s)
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
func Fn12263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var s, k, t, D, l, n, a, c, o, g, h, u, E, F, v, w int32
	var G, x, H, y, I, J, z, p, q, A, B, r, i, j, C, d int32
	var e, f int32
	s = 0
	if l3 == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l4)))
	if t <= 0 {
		i = l1
		j = l3
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = l1 + D
	n = l3 + t
	a = l3
	c = s
	o = l1
e:
	g = l1 + c
	h = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= h {
		goto f
	}
	u = h & 255
	if uint32(h) <= 4294967263 {
		goto g
	}
	w = -2
	if 4294967279 < uint32(h) {
		d = a
		e = c
		f = w
		goto a
	}
	if n-a < 3 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u&47))))
	x = 6
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = 63
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+G<<(uint(x)%32)+H&y)+48)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+I<<(uint(x)%32)+J&y)+48)))
	if z == 0 {
		d = a
		e = c
		f = w
		goto a
	}
	if uint32(l) <= uint32(g) {
		goto i
	}
	p = z
	q = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	A = 1
	B = c + A
	r = a + q
	if uint32(r) < uint32(n) {
		a = r
		c = B
		o = o + A
		goto e
	}
	i = l1 + B
	j = r
b:
	C = i - l1
	d = j
	e = C
	f = C
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	return f
d:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
	*(*int32)(unsafe.Add(b, uint32(l4))) = k
	return k
f:
	if uint32(g) < uint32(l) {
		p = h
		q = 1
		goto c
	}
	d = a
	e = c
	f = -3
	goto a
g:
	if n-a < 2 {
		i = g
		j = a
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u&31))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+E<<6+F&63)+48)))
	if v == 0 {
		goto j
	}
	if uint32(l) <= uint32(g) {
		goto k
	}
	p = v
	q = 2
	goto c
j:
	d = a
	e = c
	f = -2
	goto a
k:
	d = a
	e = c
	f = -3
	goto a
h:
	i = o
	j = a
	goto b
i:
	d = a
	e = c
	f = -3
	goto a
}
func Fn12368(m *base.Module, l0 int32) {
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
	O = Fn12398(m, l0)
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
	w = Fn12398(m, l0)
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
	C = Fn12398(m, l0)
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
	Fn12340(m, l0)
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
	Fn12341(m, l0)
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
func Fn12417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, y, d, n, o, p, e, q, i, r, z, A, j, B, s, C int32
	var D, t, u, E, v, k, c, F, w, l, x, a, f, G, H, g int32
	h = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0 == h {
		g = h
		goto c
	}
	if l1 == 0 {
		g = h
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	o = 16
	p = m.G0
	e = p + -64
	m.G0 = e
	q = 115
	i = d + 12
	if i == 0 {
		c = q
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = r
	if l1 == r {
		c = q
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[110]))
	if z != 0 {
		goto i
	}
	s = Fn12665(m, l1, 0, int32(uint32(n)>>7)&o|int32(uint32(n)>>21)&8^o, p+-56)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if s != 0 {
		k = s
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+8))
	t = D
j:
	u = Fn12414(m, t, l1)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = u
	if u != 0 {
		goto k
	}
	v = 2
l:
	k = v
e:
	c = k
d:
	m.G0 = e - -64
	switch c - 1524 {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		l = 2
		goto g
	default:
	}
	if c == 0 {
		goto n
	}
	if c != 1500 {
		goto f
	}
m:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if F != 0 {
		goto o
	}
	w = 1
p:
	l = w
g:
	switch c - 1 {
	case 0:
		goto q
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		x = 8783152
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 35, 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 42:
		goto L
	case 43:
		goto M
	case 45:
		goto N
	case 47:
		goto O
	case 48:
		goto P
	case 49:
		goto Q
	case 50:
		goto R
	case 51:
		goto S
	case 53:
		goto T
	case 54:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 59:
		goto Y
	case 60:
		goto Z
	case 61:
		goto aa
	case 63:
		goto ab
	case 66:
		goto ac
	case 68:
		goto ad
	case 69:
		goto ae
	case 70:
		goto af
	case 72:
		goto ag
	case 73:
		goto ah
	case 74:
		goto ai
	case 77:
		goto aj
	case 78:
		goto ak
	case 79:
		goto al
	case 80:
		goto am
	case 81:
		goto an
	case 82:
		goto ao
	case 83:
		goto ap
	case 84:
		goto aq
	case 85:
		goto ar
	case 87:
		goto as
	case 88:
		goto at
	case 91:
		goto au
	case 94:
		goto av
	case 95:
		goto aw
	case 109:
		goto ax
	case 113:
		goto ay
	case 114:
		goto h
	case 115:
		goto az
	case 116:
		goto aA
	case 117:
		goto aB
	default:
	}
	switch c - 1500 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8:
		goto aK
	case 9:
		goto aL
	case 10:
		goto aM
	case 11:
		goto aN
	case 12:
		goto aO
	case 13:
		goto aP
	case 14:
		goto aQ
	case 15:
		goto h
	case 16:
		goto aR
	case 17:
		goto aS
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 21:
		goto aW
	case 22:
		goto aX
	case 23:
		goto aY
	case 24:
		goto aZ
	case 25:
		goto a0
	case 26:
		goto a1
	case 27:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 30:
		goto a5
	case 31:
		goto a6
	case 32:
		goto a7
	case 33:
		goto a8
	case 34:
		goto a9
	case 35:
		goto ba
	case 36:
		goto bb
	case 37:
		goto bc
	case 38:
		goto bd
	case 39:
		goto be
	case 40:
		goto bf
	case 41:
		goto bg
	case 42:
		goto bh
	case 43:
		goto bi
	case 44:
		goto bj
	case 45:
		goto bk
	case 46:
		goto bl
	case 47:
		goto bm
	case 48:
		goto bn
	case 49:
		goto bo
	case 50:
		goto bp
	case 51:
		goto bq
	case 52:
		goto br
	case 53:
		goto bs
	case 54:
		goto bt
	case 55:
		goto bu
	case 56:
		goto bv
	case 57:
		goto bw
	default:
	}
r:
	x = 8849150
u:
	a = x
a:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	f = 0
	Fn12393(m, l0, 8, c, l, l1, f, f, f, 9314640, d)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = f
c:
	m.G0 = d + 16
	return g
i:
	A = *(*int32)(unsafe.Add(b, _consts[110]))
	j = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = j
	if j != 0 {
		t = j
		goto j
	}
	k = 1524
	goto e
b:
	return 0
k:
	v = 0
	goto l
n:
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = H
	goto c
f:
	l = 3
	goto g
o:
	w = 2
	goto p
bw:
	a = 8705372
	goto a
bv:
	a = 8403390
	goto a
bu:
	a = 8797792
	goto a
bt:
	a = 8797866
	goto a
bs:
	a = 8720747
	goto a
br:
	a = 8914424
	goto a
bq:
	a = 8908609
	goto a
bp:
	a = 8484656
	goto a
bo:
	a = 8591578
	goto a
bn:
	a = 8711045
	goto a
bm:
	a = 8436836
	goto a
bl:
	a = 8591656
	goto a
bk:
	a = 8591383
	goto a
bj:
	a = 8589915
	goto a
bi:
	a = 8392765
	goto a
bh:
	a = 8722360
	goto a
bg:
	a = 8438022
	goto a
bf:
	a = 8511833
	goto a
be:
	a = 8723254
	goto a
bd:
	a = 8698931
	goto a
bc:
	a = 8844622
	goto a
bb:
	a = 8817127
	goto a
ba:
	a = 8899119
	goto a
a9:
	a = 8510796
	goto a
a8:
	a = 8660561
	goto a
a7:
	a = 8903238
	goto a
a6:
	a = 8391061
	goto a
a5:
	a = 8396221
	goto a
a4:
	a = 8905222
	goto a
a3:
	a = 8873814
	goto a
a2:
	a = 8875556
	goto a
a1:
	a = 8839939
	goto a
a0:
	a = 8589450
	goto a
aZ:
	a = 8395835
	goto a
aY:
	a = 8873838
	goto a
aX:
	a = 8698858
	goto a
aW:
	a = 8751694
	goto a
aV:
	a = 8736943
	goto a
aU:
	a = 8533830
	goto a
aT:
	a = 8547924
	goto a
aS:
	a = 8396347
	goto a
aR:
	a = 8589069
	goto a
aQ:
	a = 8712721
	goto a
aP:
	a = 8510709
	goto a
aO:
	a = 8845017
	goto a
aN:
	a = 8510917
	goto a
aM:
	a = 8501176
	goto a
aL:
	a = 8590756
	goto a
aK:
	a = 8935961
	goto a
aJ:
	a = 8543838
	goto a
aI:
	a = 8929153
	goto a
aH:
	a = 8394606
	goto a
aG:
	a = 8849449
	goto a
aF:
	a = 8583321
	goto a
aE:
	a = 8839376
	goto a
aD:
	a = 8931064
	goto a
aC:
	a = 8592838
	goto a
x:
	a = 8602389
	goto a
F:
	a = 8763428
	goto a
aA:
	a = 8392796
	goto a
az:
	a = 8552143
	goto a
h:
	a = 8464349
	goto a
ay:
	a = 8936248
	goto a
am:
	a = 8763089
	goto a
ax:
	a = 8751793
	goto a
aw:
	a = 8670256
	goto a
ar:
	a = 8721832
	goto a
aq:
	a = 8937337
	goto a
t:
	a = 8464831
	goto a
s:
	a = 8391081
	goto a
aj:
	a = 9266922
	goto a
ak:
	a = 8827326
	goto a
G:
	a = 9287843
	goto a
H:
	a = 9272893
	goto a
ai:
	a = 9270200
	goto a
ah:
	a = 8881637
	goto a
Z:
	a = 8908880
	goto a
C:
	a = 9270217
	goto a
an:
	a = 8818044
	goto a
W:
	a = 8908325
	goto a
V:
	a = 8918549
	goto a
X:
	a = 8916617
	goto a
av:
	a = 8907959
	goto a
Y:
	a = 8481290
	goto a
aB:
	a = 8481430
	goto a
ao:
	a = 8908250
	goto a
ag:
	a = 9270187
	goto a
B:
	a = 8481369
	goto a
U:
	a = 8908404
	goto a
T:
	a = 8908442
	goto a
ad:
	a = 8908287
	goto a
S:
	a = 8908364
	goto a
R:
	a = 8661045
	goto a
ac:
	a = 8661005
	goto a
Q:
	a = 8660963
	goto a
au:
	a = 8896529
	goto a
ap:
	a = 8918363
	goto a
P:
	a = 8661506
	goto a
O:
	a = 8807457
	goto a
ab:
	a = 8827872
	goto a
N:
	a = 8826295
	goto a
al:
	a = 9236958
	goto a
af:
	a = 8753954
	goto a
ae:
	a = 8754105
	goto a
aa:
	a = 8460419
	goto a
M:
	a = 8908507
	goto a
L:
	a = 8908477
	goto a
J:
	a = 8539076
	goto a
K:
	a = 8908583
	goto a
as:
	a = 8481327
	goto a
I:
	a = 8908554
	goto a
at:
	a = 8626875
	goto a
E:
	a = 9270242
	goto a
D:
	a = 8826919
	goto a
A:
	a = 8746451
	goto a
z:
	a = 8746413
	goto a
y:
	a = 8464776
	goto a
q:
	a = 8591181
	goto a
w:
	a = 8784159
	goto a
v:
	a = 8783187
	goto a
}
func Fn12513(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn12702(m, S, t, u)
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
	W = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn12477(m, l1)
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
	K = Fn12505(m, e, p)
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
func Fn12542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn12702(m, I, l1, l2)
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
	N = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn12477(m, b)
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
	z = *(*int32)(unsafe.Add(a, _consts[111]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	n = Fn12688(m, l1, l2)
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
	C = *(*int32)(unsafe.Add(a, _consts[112]))
	if C == o {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	G = Fn12514(m, l0, b)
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
func Fn12644(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = Fn12600(m, l0, f, 525, 2, f, f, f, f, 9305706, b)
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
	e = Fn12464(m, Z, H, b+32, 50)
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
	af = *(*int32)(unsafe.Add(a, _consts[16]))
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
	L = 9081882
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
	al = Fn12600(m, l0, c, 531, 2, S, T, p, p, 9347164, b+16)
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
	Fn12597(m, l0)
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
	P = 8709582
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
func Fn12736(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, r, i, j, k, A, s, t, l, u, v, w, c, d int32
	var n, B, C, D, E, F, G, o, H, f, I, g, p, e, x, q int32
	var J, K, L, y int32
	h = 0
	z = m.G0
	b = z - 2000
	m.G0 = b
	r = 9159360
	if l0 == r {
		goto d
	}
	if l0 == 0 {
		goto g
	}
	i = l0
	j = r
	k = 12
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = A - s
	if t != 0 {
		u = t
		goto i
	}
	if k == 0 {
		goto d
	}
	l = 1
	if s != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
d:
	u = 0
i:
	v = u
j:
	if v == 0 {
		goto k
	}
	y = h
l:
	m.G0 = b + 2000
	return y
g:
	v = -1
	goto j
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if w == 0 {
		q = h
		goto e
	}
	c = l0 + 13
	d = h
	n = w
m:
	switch n - 37 {
	case 0:
		goto n
	default:
	case 6:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(n)
	g = c + 1
c:
	p = g
	e = d + 1
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == 0 {
		q = e
		goto e
	}
	if uint32(e) <= 1996 {
		c = p
		d = e
		n = x
		goto m
	}
	q = e
e:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(J)
	K = Fn12689(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto s
	}
	y = K
	goto l
f:
	p = c + 1
	e = d + 2
	goto r
a:
	I = 37
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(I)
	g = c + 1
	goto c
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch E - 50 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
q:
	D = 14906
	*(*uint16)(unsafe.Add(a, uint32(d+b))) = uint16(D)
	goto f
p:
	C = 12079
	*(*uint16)(unsafe.Add(a, uint32(d+b))) = uint16(C)
	goto f
o:
	B = 32
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(B)
	g = c + 1
	goto c
b:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	g = c + 3
	goto c
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	o = (G - 51) & 255
	if 20 <= uint32(o) {
		goto a
	}
	if int32(base.Ui32(int32(557077))>>(uint(o)%32))&1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))))
	f = H
	goto b
u:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch F - 65 {
	case 0:
		f = 58
		goto b
	case 1:
		goto v
	default:
		goto a
	case 5:
	}
	f = 63
	goto b
v:
	f = 59
	goto b
s:
	return 0
}
func Fn12747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, d, x, y, e, n, z, o, A, B, C, f, b, i, D int32
	var j, E, p, F, g, q, G, r, H, k, I, s, J, h, t, K int32
	var u, L, N, O, c int32
	var v int64
	l = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	Fn12743(m, d+8, l1, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	if 4294967296 <= uint64(v) {
		goto c
	}
d:
	m.G0 = d + 16
	return
a:
	return
c:
	Fn12746(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != 61 {
		c = l
		goto b
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n + o
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A + o
	Fn12746(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+362)))
	if C&8 != 0 {
		goto e
	}
	f = 10000000
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch D - 34 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	N = Fn12749(m, l1, 23260104, 0, 1, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto d
e:
	f = 1000000000
	goto f
h:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + k
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + k
	s = Fn12749(m, l1, 23260096, 0, k, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 39 {
		c = s
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t + u
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L + u
	c = s
	goto b
g:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + j
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + j
	p = Fn12749(m, l1, 23260088, 0, j, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 34 {
		c = p
		goto b
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + r
	H = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H + r
	c = p
	goto b
}
func Fn13223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cO, aI, bq, br, av, cP, c, b, F, I, gj, gk, bs, bt, gl, gm int32
	var cQ, aw, gn, cR, cS, bu, gp, bv, cT, gq, gr, cU, cV, aJ, aK, aL int32
	var j, aM, aa, aN, aO, gs, cW, ax, gt, cX, cY, bw, gu, bx, cZ, gv int32
	var ay, J, am, by, c0, c1, aP, gw, c2, c3, bz, c4, bA, x, gx, gy int32
	var bB, bC, gz, gA, o, p, gB, gC, aQ, c5, aR, c6, c7, c8, y, c9 int32
	var da, aS, db, dc, dd, de, ab, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var bD, do, dp, gD, gE, gF, gG, gH, gI, gJ, dq, dr, bE, an, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, bF, dB, dC, gK, gL, gM, gN, gO, gP int32
	var gQ, dD, dE, bG, K, L, bH, bI, gR, gS, gT, gU, bJ, bK, gV, gW int32
	var dF, bL, ac, d, w, h, N, gX, gY, bM, bN, gZ, g0, dG, az, g1 int32
	var dH, dI, bO, g2, bP, dJ, g3, g4, dK, dL, aT, aU, aV, k, aW, ad int32
	var aX, aY, g5, dM, aA, g6, dN, dO, bQ, g7, bR, dP, g8, aB, O, ao int32
	var bS, dQ, dR, aZ, g9, dS, dT, bT, dU, bU, z, ha, hb, bV, bW, hc int32
	var hd, q, r, he, hf, a0, dV, a1, dW, dX, dY, A, dZ, d0, a2, d1 int32
	var d2, d3, d4, ae, d5, d6, d7, d8, d9, ea, eb, ec, ed, bX, ee, ef int32
	var hg, hh, hi, hj, hk, hl, hm, eg, eh, bY, ap, ei, ej, ek, el, em int32
	var en, eo, ep, eq, bZ, er, es, hn, ho, hp, hq, hr, hs, ht, et, eu int32
	var b0, P, Q, b1, b2, hu, hv, hw, hx, b3, b4, hy, hz, ev, b5, af int32
	var e, G, R, hA, hB, b6, b7, hC, hD, ew, aC, hE, ex, ey, b8, hF int32
	var b9, ez, hG, hH, eA, eB, a3, a4, a5, l, a6, ag, a7, a8, hI, eC int32
	var aD, hJ, eD, eE, ca, hK, cb, eF, hL, aE, S, aq, cc, eG, eH, a9 int32
	var hM, eI, eJ, cd, eK, ce, B, hN, hO, cf, cg, hP, hQ, s, t, hR int32
	var hS, ba, eL, bb, eM, eN, eO, C, eP, eQ, bc, eR, eS, eT, eU, ah int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, ch, e4, e5, hT, hU, hV, hW int32
	var hX, hY, hZ, e6, e7, ci, ar, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var cj, fh, fi, h0, h1, h2, h3, h4, h5, h6, fj, fk, ck, T, U, cl int32
	var cm, h7, h8, h9, ia, cn, co, ib, ic, fl, cp, ai, f, cq, V, cr int32
	var i, H, W, id, ie, cs, ct, ig, ih, fm, aF, ii, fn, fo, cu, ij int32
	var cv, fp, ik, il, fq, fr, bd, be, bf, n, bg, aj, bh, bi, im, fs int32
	var aG, in, ft, fu, cw, io, cx, fv, ip, aH, X, as, cy, fw, fx, bj int32
	var iq, fy, fz, cz, fA, cA, D, ir, is, cB, cC, it, iu, u, v, iv int32
	var iw, bk, fB, bl, fC, fD, fE, E, fF, fG, bm, fH, fI, fJ, fK, ak int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, cD, fU, fV, ix, iy, iz, iA int32
	var iB, iC, iD, fW, fX, cE, at, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var cF, f7, f8, iE, iF, iG, iH, iI, iJ, iK, f9, ga, cG, Y, Z, cH int32
	var cI, iL, iM, iN, iO, cJ, cK, iP, iQ, gb, cL, al, g, gc, gd, ge int32
	var cM, gf, gg, bn, au, bo, bp, iR, cN, gh, gi int32
	if uint32(l1) < uint32(l2) {
		goto aj
	}
ak:
	return
aj:
	cO = 2
	aI = l1
	bq = l1 - cO
	br = l1<<(uint(cO)%32) + l0 - 4
al:
	av = aI - 1
	cP = 2
	c = *(*int32)(unsafe.Add(a, uint32(l0+av<<(uint(cP)%32))))
	b = *(*int32)(unsafe.Add(a, uint32(l0+aI<<(uint(cP)%32))))
	F = 0
	if c == F {
		goto am
	}
	if b == 0 {
		goto an
	}
	if c == b {
		goto ao
	}
	I = 1
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch gj - I {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2, 3, 6, 7:
		goto ar
	default:
		j = c
		aM = F
		aa = F
		aN = I
	case 17:
		ac = I
		goto e
	}
C:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 18 < uint32(aO) {
		ay = F
		goto q
	}
	if int32(1)<<(uint(aO)%32)&408 == 0 {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cW != 0 {
		goto at
	}
	cY = b
au:
	bw = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if bw == 0 {
		ay = b
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if gu != 1 {
		ay = b
		goto q
	}
	bx = bw
	cZ = 2
av:
	gv = *(*int32)(unsafe.Add(a, uint32(bx)+40))
	if 0 <= gv {
		ay = b
		goto q
	}
	J = bx
	am = cZ
	by = b
P:
	if J == j {
		goto aw
	}
	if aa < 2 {
		goto D
	}
	if am != 3 {
		goto D
	}
	c3 = j
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if bz == 0 {
		goto D
	}
	if bz != J {
		c3 = bz
		goto ax
	}
	d = 1
a:
	if d == -2 {
		goto Q
	}
	if 0 <= d {
		goto Q
	}
	w = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == w {
		goto ay
	}
	if h == 0 {
		goto az
	}
	if b == h {
		goto aA
	}
	N = 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch gX - N {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2, 3, 6, 7:
		goto aD
	default:
		k = b
		aW = w
		ad = w
		aX = N
	case 17:
		af = N
		goto f
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 18 < uint32(aY) {
		aB = w
		goto r
	}
	if int32(1)<<(uint(aY)%32)&408 == 0 {
		goto aE
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if dM != 0 {
		goto aF
	}
	dO = h
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	if bQ == 0 {
		aB = h
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if g7 != 1 {
		aB = h
		goto r
	}
	bR = bQ
	dP = 2
aH:
	g8 = *(*int32)(unsafe.Add(a, uint32(bR)+40))
	if 0 <= g8 {
		aB = h
		goto r
	}
	O = bR
	ao = dP
	bS = h
R:
	if O == k {
		goto aI
	}
	if ad < 2 {
		goto F
	}
	if ao != 3 {
		goto F
	}
	dT = k
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	if bT == 0 {
		goto F
	}
	if bT != O {
		dT = bT
		goto aJ
	}
	e = 1
b:
	if e == -2 {
		au = w
		goto G
	}
	if 0 < e {
		au = w
		goto G
	}
	G = 0
	if b == G {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	if b == c {
		goto aM
	}
	R = 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch hA - R {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 3, 6, 7:
		goto aP
	default:
		l = b
		a6 = G
		ag = G
		a7 = R
	case 17:
		ai = R
		goto g
	}
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(a8) {
		aE = G
		goto s
	}
	if int32(1)<<(uint(a8)%32)&408 == 0 {
		goto aQ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eC != 0 {
		goto aR
	}
	eE = c
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	if ca == 0 {
		aE = c
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if hK != 1 {
		aE = c
		goto s
	}
	cb = ca
	eF = 2
aT:
	hL = *(*int32)(unsafe.Add(a, uint32(cb)+40))
	if 0 <= hL {
		aE = c
		goto s
	}
	S = cb
	aq = eF
	cc = c
S:
	if S == l {
		goto aU
	}
	if ag < 2 {
		goto I
	}
	if aq != 3 {
		goto I
	}
	eJ = l
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if cd == 0 {
		goto I
	}
	if cd != S {
		eJ = cd
		goto aV
	}
	f = 1
c:
	if f == -2 {
		goto T
	}
	if 0 <= f {
		goto T
	}
	au = av
G:
	bo = br
	bp = bq
aW:
	iR = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = iR
	if bp == -1 {
		cN = au
		goto U
	}
	if uint32(au) <= uint32(bp) {
		bo = bo - 4
		bp = bp - 1
		goto aW
	}
	cN = au
U:
	*(*int32)(unsafe.Add(a, uint32(l0+cN<<2))) = b
Q:
	gh = 1
	gi = aI + gh
	if gi != l2 {
		aI = gi
		bq = bq + gh
		br = br + 4
		goto al
	}
	goto ak
am:
	d = -2
	goto a
an:
	d = -2
	goto a
ao:
	d = 0
	goto a
e:
	d = ac
	goto a
h:
	gB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if gB == p {
		goto aX
	}
	gC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if gC == p {
		goto aY
	}
	aQ = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c5 != 0 {
		goto aZ
	}
	y = aQ
	c9 = o
a0:
	da = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if da != 0 {
		goto a1
	}
	de = p
	ab = aQ
a2:
	if de != c9 {
		goto a3
	}
	if ab <= y {
		bE = p
		an = ab
		goto V
	}
	df = (ab - y) & 7
	if df == 0 {
		goto a4
	}
	dg = ab
	dh = p
	di = df
a5:
	dj = 1
	dk = dg - dj
	dl = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	dm = di - dj
	if dm != 0 {
		dg = dk
		dh = dl
		di = dm
		goto a5
	}
	dn = dk
	bD = dl
a6:
	if 4294967288 < uint32(y-ab) {
		bE = bD
		an = y
		goto V
	}
	do = dn
	dp = bD
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+20))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	dr = do - 8
	if y < dr {
		do = dr
		dp = dq
		goto a7
	}
	bE = dq
	an = y
V:
	if y <= an {
		bG = o
		goto W
	}
	ds = (y - an) & 7
	if ds == 0 {
		goto a8
	}
	dt = y
	du = o
	dv = ds
a9:
	dw = 1
	dx = dt - dw
	dy = *(*int32)(unsafe.Add(a, uint32(du)+20))
	dz = dv - dw
	if dz != 0 {
		dt = dx
		du = dy
		dv = dz
		goto a9
	}
	dA = dx
	bF = dy
ba:
	if 4294967288 < uint32(an-y) {
		bG = bF
		goto W
	}
	dB = dA
	dC = bF
bb:
	gK = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	dE = dB - 8
	if an < dE {
		dB = dE
		dC = dD
		goto bb
	}
	bG = dD
W:
	K = bG
	L = bE
bc:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bH == bI {
		goto bd
	}
	if bH == 0 {
		goto be
	}
	if bI != 0 {
		K = bI
		L = bH
		goto bc
	}
	d = -2
	goto a
J:
	o = b
	p = c
	goto h
u:
	j = aJ
	aM = c
	aa = aK
	aN = aL
	goto C
X:
	aJ = cU
	aK = cV
	aL = 0
	goto u
aq:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cU = gr
	cV = 1
	goto X
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cQ != 0 {
		goto bf
	}
	cS = c
bg:
	bu = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if bu == 0 {
		goto bh
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if gp != 1 {
		goto bi
	}
	bv = bu
	cT = 2
bj:
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	if gq < 0 {
		cU = bv
		cV = cT
		goto X
	}
	aJ = c
	aK = 0
	aL = I
	goto u
ap:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gk != 1 {
		goto bk
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bs {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= bt {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gl != gm {
		goto J
	}
	if bt < bs {
		goto bl
	}
	if bt <= bs {
		goto bm
	}
	d = -1
	goto a
bk:
	j = c
	aM = F
	aa = F
	aN = I
	goto C
bl:
	d = 1
	goto a
bm:
	j = c
	aM = F
	aa = F
	aN = I
	goto C
bf:
	aw = cQ
bn:
	gn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if gn == 1 {
		bv = aw
		cT = 3
		goto bj
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if cR != 0 {
		aw = cR
		goto bn
	}
	cS = aw
	goto bg
bh:
	aJ = c
	aK = F
	aL = I
	goto u
bi:
	aJ = c
	aK = F
	aL = I
	goto u
v:
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gx != 1 {
		o = x
		p = j
		goto h
	}
	gy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gy != 1 {
		o = x
		p = j
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= bB {
		o = x
		p = j
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if 0 <= bC {
		o = x
		p = j
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if gz != gA {
		o = x
		p = j
		goto h
	}
	if bC < bB {
		goto bo
	}
	if bC <= bB {
		o = x
		p = j
		goto h
	}
	d = -1
	goto a
q:
	if aN != 0 {
		x = b
		goto v
	}
	J = b
	am = 0
	by = ay
	goto P
as:
	if aO == 2 {
		gs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		J = gs
		am = 1
		by = b
		goto P
	}
	if aO != 18 {
		ay = F
		goto q
	}
	d = 1
	goto a
at:
	ax = cW
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if gt == 1 {
		bx = ax
		cZ = 3
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if cX != 0 {
		ax = cX
		goto bp
	}
	cY = ax
	goto au
aw:
	if am == aa {
		goto bq
	}
	if aa < am {
		goto br
	}
	c2 = -1
bs:
	d = c2
	goto a
bq:
	c0 = by
bt:
	c1 = -1
	aP = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	if aP == 0 {
		ac = c1
		goto e
	}
	if aP == aM {
		goto bu
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if gw != 1 {
		c0 = aP
		goto bt
	}
	ac = c1
	goto e
bu:
	d = 1
	goto a
br:
	c2 = 1
	goto bs
D:
	if aa != 3 {
		x = J
		goto v
	}
	if am < 2 {
		x = J
		goto v
	}
	c4 = J
bv:
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if bA == 0 {
		x = J
		goto v
	}
	if bA != j {
		c4 = bA
		goto bv
	}
	ac = -1
	goto e
bo:
	d = 1
	goto a
aX:
	d = 1
	goto a
aY:
	d = -1
	goto a
aZ:
	aR = c5
	c6 = aQ
bw:
	if aR == p {
		ac = 1
		goto e
	}
	c7 = c6 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if c8 != 0 {
		aR = c8
		c6 = c7
		goto bw
	}
	y = c7
	c9 = aR
	goto a0
a1:
	aS = da
	db = aQ
bx:
	if o == aS {
		goto by
	}
	dc = db + 1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if dd != 0 {
		aS = dd
		db = dc
		goto bx
	}
	de = aS
	ab = dc
	goto a2
by:
	d = -1
	goto a
a3:
	d = -2
	goto a
a4:
	dn = ab
	bD = p
	goto a6
a8:
	dA = y
	bF = o
	goto ba
bd:
	gR = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if L == gR {
		ac = 1
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if gS == L {
		goto bz
	}
	gT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if gT != 1 {
		goto m
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gU != 1 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if 0 <= bJ {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bK {
		goto m
	}
	gV = *(*int32)(unsafe.Add(a, uint32(L)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if gV != gW {
		goto m
	}
	if bK < bJ {
		goto bA
	}
	if bK <= bJ {
		goto m
	}
	d = -1
	goto a
be:
	d = -2
	goto a
bz:
	d = -1
	goto a
m:
	dF = L
bB:
	bL = *(*int32)(unsafe.Add(a, uint32(dF)+24))
	if bL == 0 {
		goto bC
	}
	if K != bL {
		dF = bL
		goto bB
	}
	ac = 1
	goto e
bA:
	d = 1
	goto a
bC:
	d = -1
	goto a
ay:
	e = -2
	goto b
az:
	e = -2
	goto b
aA:
	e = 0
	goto b
f:
	e = af
	goto b
i:
	he = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if he == r {
		goto bD
	}
	hf = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if hf == r {
		goto bE
	}
	a0 = 0
	dV = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dV != 0 {
		goto bF
	}
	A = a0
	dZ = q
bG:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if d0 != 0 {
		goto bH
	}
	d4 = r
	ae = a0
bI:
	if d4 != dZ {
		goto bJ
	}
	if ae <= A {
		bY = r
		ap = ae
		goto Y
	}
	d5 = (ae - A) & 7
	if d5 == 0 {
		goto bK
	}
	d6 = ae
	d7 = r
	d8 = d5
bL:
	d9 = 1
	ea = d6 - d9
	eb = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	ec = d8 - d9
	if ec != 0 {
		d6 = ea
		d7 = eb
		d8 = ec
		goto bL
	}
	ed = ea
	bX = eb
bM:
	if 4294967288 < uint32(A-ae) {
		bY = bX
		ap = A
		goto Y
	}
	ee = ed
	ef = bX
bN:
	hg = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+20))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(hm)+20))
	eh = ee - 8
	if A < eh {
		ee = eh
		ef = eg
		goto bN
	}
	bY = eg
	ap = A
Y:
	if A <= ap {
		b0 = q
		goto Z
	}
	ei = (A - ap) & 7
	if ei == 0 {
		goto bO
	}
	ej = A
	ek = q
	el = ei
bP:
	em = 1
	en = ej - em
	eo = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	ep = el - em
	if ep != 0 {
		ej = en
		ek = eo
		el = ep
		goto bP
	}
	eq = en
	bZ = eo
bQ:
	if 4294967288 < uint32(ap-A) {
		b0 = bZ
		goto Z
	}
	er = eq
	es = bZ
bR:
	hn = *(*int32)(unsafe.Add(a, uint32(es)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	et = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	eu = er - 8
	if ap < eu {
		er = eu
		es = et
		goto bR
	}
	b0 = et
Z:
	P = b0
	Q = bY
bS:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if b1 == b2 {
		goto bT
	}
	if b1 == 0 {
		goto bU
	}
	if b2 != 0 {
		P = b2
		Q = b1
		goto bS
	}
	e = -2
	goto b
K:
	q = h
	r = b
	goto i
w:
	k = aT
	aW = b
	ad = aU
	aX = aV
	goto E
aa:
	aT = dK
	aU = dL
	aV = 0
	goto w
aC:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = g4
	dL = 1
	goto aa
aD:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dG != 0 {
		goto bV
	}
	dI = b
bW:
	bO = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if bO == 0 {
		goto bX
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if g2 != 1 {
		goto bY
	}
	bP = bO
	dJ = 2
bZ:
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	if g3 < 0 {
		dK = bP
		dL = dJ
		goto aa
	}
	aT = b
	aU = 0
	aV = N
	goto w
aB:
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gY != 1 {
		goto b0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= bM {
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= bN {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if gZ != g0 {
		goto K
	}
	if bN < bM {
		goto b1
	}
	if bN <= bM {
		goto b2
	}
	e = -1
	goto b
b0:
	k = b
	aW = w
	ad = w
	aX = N
	goto E
b1:
	e = 1
	goto b
b2:
	k = b
	aW = w
	ad = w
	aX = N
	goto E
bV:
	az = dG
b3:
	g1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if g1 == 1 {
		bP = az
		dJ = 3
		goto bZ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if dH != 0 {
		az = dH
		goto b3
	}
	dI = az
	goto bW
bX:
	aT = b
	aU = w
	aV = N
	goto w
bY:
	aT = b
	aU = w
	aV = N
	goto w
x:
	ha = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ha != 1 {
		q = z
		r = k
		goto i
	}
	hb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if hb != 1 {
		q = z
		r = k
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= bV {
		q = z
		r = k
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if 0 <= bW {
		q = z
		r = k
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if hc != hd {
		q = z
		r = k
		goto i
	}
	if bW < bV {
		goto b4
	}
	if bW <= bV {
		q = z
		r = k
		goto i
	}
	e = -1
	goto b
r:
	if aX != 0 {
		z = h
		goto x
	}
	O = h
	ao = 0
	bS = aB
	goto R
aE:
	if aY == 2 {
		g5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
		O = g5
		ao = 1
		bS = h
		goto R
	}
	if aY != 18 {
		aB = w
		goto r
	}
	e = 1
	goto b
aF:
	aA = dM
b5:
	g6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if g6 == 1 {
		bR = aA
		dP = 3
		goto aH
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if dN != 0 {
		aA = dN
		goto b5
	}
	dO = aA
	goto aG
aI:
	if ao == ad {
		goto b6
	}
	if ad < ao {
		goto b7
	}
	dS = -1
b8:
	e = dS
	goto b
b6:
	dQ = bS
b9:
	dR = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)+28))
	if aZ == 0 {
		af = dR
		goto f
	}
	if aZ == aW {
		goto ca
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if g9 != 1 {
		dQ = aZ
		goto b9
	}
	af = dR
	goto f
ca:
	e = 1
	goto b
b7:
	dS = 1
	goto b8
F:
	if ad != 3 {
		z = O
		goto x
	}
	if ao < 2 {
		z = O
		goto x
	}
	dU = O
cb:
	bU = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if bU == 0 {
		z = O
		goto x
	}
	if bU != k {
		dU = bU
		goto cb
	}
	af = -1
	goto f
b4:
	e = 1
	goto b
bD:
	e = 1
	goto b
bE:
	e = -1
	goto b
bF:
	a1 = dV
	dW = a0
cc:
	if a1 == r {
		af = 1
		goto f
	}
	dX = dW + 1
	dY = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if dY != 0 {
		a1 = dY
		dW = dX
		goto cc
	}
	A = dX
	dZ = a1
	goto bG
bH:
	a2 = d0
	d1 = a0
cd:
	if q == a2 {
		goto ce
	}
	d2 = d1 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if d3 != 0 {
		a2 = d3
		d1 = d2
		goto cd
	}
	d4 = a2
	ae = d2
	goto bI
ce:
	e = -1
	goto b
bJ:
	e = -2
	goto b
bK:
	ed = ae
	bX = r
	goto bM
bO:
	eq = A
	bZ = q
	goto bQ
bT:
	hu = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if Q == hu {
		af = 1
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if hv == Q {
		goto cf
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hw != 1 {
		goto n
	}
	hx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hx != 1 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if 0 <= b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b4 {
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	hz = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if hy != hz {
		goto n
	}
	if b4 < b3 {
		goto cg
	}
	if b4 <= b3 {
		goto n
	}
	e = -1
	goto b
bU:
	e = -2
	goto b
cf:
	e = -1
	goto b
n:
	ev = Q
ch:
	b5 = *(*int32)(unsafe.Add(a, uint32(ev)+24))
	if b5 == 0 {
		goto ci
	}
	if P != b5 {
		ev = b5
		goto ch
	}
	af = 1
	goto f
cg:
	e = 1
	goto b
ci:
	e = -1
	goto b
T:
	cq = 0
	V = int32(uint32(av) >> 1)
	cr = av
cj:
	i = *(*int32)(unsafe.Add(a, uint32(l0+V<<2)))
	H = 0
	if b == H {
		goto ck
	}
	if i == 0 {
		goto cl
	}
	if b == i {
		goto cm
	}
	W = 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch id - W {
	case 0:
		goto cn
	case 1:
		goto co
	case 2, 3, 6, 7:
		goto cp
	default:
		n = b
		bg = H
		aj = H
		bh = W
	case 17:
		al = W
		goto j
	}
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(bi) {
		aH = H
		goto t
	}
	if int32(1)<<(uint(bi)%32)&408 == 0 {
		goto cq
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if fs != 0 {
		goto cr
	}
	fu = i
cs:
	cw = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if cw == 0 {
		aH = i
		goto t
	}
	io = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if io != 1 {
		aH = i
		goto t
	}
	cx = cw
	fv = 2
ct:
	ip = *(*int32)(unsafe.Add(a, uint32(cx)+40))
	if 0 <= ip {
		aH = i
		goto t
	}
	X = cx
	as = fv
	cy = i
ab:
	if X == n {
		goto cu
	}
	if aj < 2 {
		goto M
	}
	if as != 3 {
		goto M
	}
	fz = n
cv:
	cz = *(*int32)(unsafe.Add(a, uint32(fz)+20))
	if cz == 0 {
		goto M
	}
	if cz != X {
		fz = cz
		goto cv
	}
	g = 1
d:
	gc = 0
	if base.B2i32(g != -2)&base.B2i32(g <= gc) == gc {
		goto cw
	}
	ge = cr - V
	if uint32(ge) <= 1 {
		goto cx
	}
	cM = V
	gf = cr
	gg = ge
cy:
	cq = cM
	V = int32(uint32(gg)>>1) + cM
	cr = gf
	goto cj
aK:
	f = -2
	goto c
aL:
	f = -2
	goto c
aM:
	f = 0
	goto c
g:
	f = ai
	goto c
k:
	hR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if hR == t {
		goto cz
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if hS == t {
		goto cA
	}
	ba = 0
	eL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if eL != 0 {
		goto cB
	}
	C = ba
	eP = s
cC:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if eQ != 0 {
		goto cD
	}
	eU = t
	ah = ba
cE:
	if eU != eP {
		goto cF
	}
	if ah <= C {
		ci = t
		ar = ah
		goto ac
	}
	eV = (ah - C) & 7
	if eV == 0 {
		goto cG
	}
	eW = ah
	eX = t
	eY = eV
cH:
	eZ = 1
	e0 = eW - eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+20))
	e2 = eY - eZ
	if e2 != 0 {
		eW = e0
		eX = e1
		eY = e2
		goto cH
	}
	e3 = e0
	ch = e1
cI:
	if 4294967288 < uint32(C-ah) {
		ci = ch
		ar = C
		goto ac
	}
	e4 = e3
	e5 = ch
cJ:
	hT = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(hZ)+20))
	e7 = e4 - 8
	if C < e7 {
		e4 = e7
		e5 = e6
		goto cJ
	}
	ci = e6
	ar = C
ac:
	if C <= ar {
		ck = s
		goto ad
	}
	e8 = (C - ar) & 7
	if e8 == 0 {
		goto cK
	}
	e9 = C
	fa = s
	fb = e8
cL:
	fc = 1
	fd = e9 - fc
	fe = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	ff = fb - fc
	if ff != 0 {
		e9 = fd
		fa = fe
		fb = ff
		goto cL
	}
	fg = fd
	cj = fe
cM:
	if 4294967288 < uint32(ar-C) {
		ck = cj
		goto ad
	}
	fh = fg
	fi = cj
cN:
	h0 = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(h6)+20))
	fk = fh - 8
	if ar < fk {
		fh = fk
		fi = fj
		goto cN
	}
	ck = fj
ad:
	T = ck
	U = ci
cO:
	cl = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cl == cm {
		goto cP
	}
	if cl == 0 {
		goto cQ
	}
	if cm != 0 {
		T = cm
		U = cl
		goto cO
	}
	f = -2
	goto c
N:
	s = c
	t = b
	goto k
y:
	l = a3
	a6 = b
	ag = a4
	a7 = a5
	goto H
ae:
	a3 = eA
	a4 = eB
	a5 = 0
	goto y
aO:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eA = hH
	eB = 1
	goto ae
aP:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ew != 0 {
		goto cR
	}
	ey = b
cS:
	b8 = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	if b8 == 0 {
		goto cT
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if hF != 1 {
		goto cU
	}
	b9 = b8
	ez = 2
cV:
	hG = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	if hG < 0 {
		eA = b9
		eB = ez
		goto ae
	}
	a3 = b
	a4 = 0
	a5 = R
	goto y
aN:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hB != 1 {
		goto cW
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= b6 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= b7 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hC != hD {
		goto N
	}
	if b7 < b6 {
		goto cX
	}
	if b7 <= b6 {
		goto cY
	}
	f = -1
	goto c
cW:
	l = b
	a6 = G
	ag = G
	a7 = R
	goto H
cX:
	f = 1
	goto c
cY:
	l = b
	a6 = G
	ag = G
	a7 = R
	goto H
cR:
	aC = ew
cZ:
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hE == 1 {
		b9 = aC
		ez = 3
		goto cV
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if ex != 0 {
		aC = ex
		goto cZ
	}
	ey = aC
	goto cS
cT:
	a3 = b
	a4 = G
	a5 = R
	goto y
cU:
	a3 = b
	a4 = G
	a5 = R
	goto y
z:
	hN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hN != 1 {
		s = B
		t = l
		goto k
	}
	hO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hO != 1 {
		s = B
		t = l
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= cf {
		s = B
		t = l
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if 0 <= cg {
		s = B
		t = l
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l)+32))
	hQ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if hP != hQ {
		s = B
		t = l
		goto k
	}
	if cg < cf {
		goto c0
	}
	if cg <= cf {
		s = B
		t = l
		goto k
	}
	f = -1
	goto c
s:
	if a7 != 0 {
		B = c
		goto z
	}
	S = c
	aq = 0
	cc = aE
	goto S
aQ:
	if a8 == 2 {
		hI = *(*int32)(unsafe.Add(a, uint32(c)+20))
		S = hI
		aq = 1
		cc = c
		goto S
	}
	if a8 != 18 {
		aE = G
		goto s
	}
	f = 1
	goto c
aR:
	aD = eC
c1:
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hJ == 1 {
		cb = aD
		eF = 3
		goto aT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if eD != 0 {
		aD = eD
		goto c1
	}
	eE = aD
	goto aS
aU:
	if aq == ag {
		goto c2
	}
	if ag < aq {
		goto c3
	}
	eI = -1
c4:
	f = eI
	goto c
c2:
	eG = cc
c5:
	eH = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if a9 == 0 {
		ai = eH
		goto g
	}
	if a9 == a6 {
		goto c6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if hM != 1 {
		eG = a9
		goto c5
	}
	ai = eH
	goto g
c6:
	f = 1
	goto c
c3:
	eI = 1
	goto c4
I:
	if ag != 3 {
		B = S
		goto z
	}
	if aq < 2 {
		B = S
		goto z
	}
	eK = S
c7:
	ce = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	if ce == 0 {
		B = S
		goto z
	}
	if ce != l {
		eK = ce
		goto c7
	}
	ai = -1
	goto g
c0:
	f = 1
	goto c
cz:
	f = 1
	goto c
cA:
	f = -1
	goto c
cB:
	bb = eL
	eM = ba
c8:
	if bb == t {
		ai = 1
		goto g
	}
	eN = eM + 1
	eO = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if eO != 0 {
		bb = eO
		eM = eN
		goto c8
	}
	C = eN
	eP = bb
	goto cC
cD:
	bc = eQ
	eR = ba
c9:
	if s == bc {
		goto da
	}
	eS = eR + 1
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if eT != 0 {
		bc = eT
		eR = eS
		goto c9
	}
	eU = bc
	ah = eS
	goto cE
da:
	f = -1
	goto c
cF:
	f = -2
	goto c
cG:
	e3 = ah
	ch = t
	goto cI
cK:
	fg = C
	cj = s
	goto cM
cP:
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if U == h7 {
		ai = 1
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if h8 == U {
		goto db
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if h9 != 1 {
		goto o
	}
	ia = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ia != 1 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if 0 <= cn {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if 0 <= co {
		goto o
	}
	ib = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ic = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if ib != ic {
		goto o
	}
	if co < cn {
		goto dc
	}
	if co <= cn {
		goto o
	}
	f = -1
	goto c
cQ:
	f = -2
	goto c
db:
	f = -1
	goto c
o:
	fl = U
dd:
	cp = *(*int32)(unsafe.Add(a, uint32(fl)+24))
	if cp == 0 {
		goto de
	}
	if T != cp {
		fl = cp
		goto dd
	}
	ai = 1
	goto g
dc:
	f = 1
	goto c
de:
	f = -1
	goto c
af:
	if uint32(av) < uint32(bn) {
		cN = bn
		goto U
	}
	au = bn
	goto G
cx:
	bn = V + 1
	goto af
ck:
	g = -2
	goto d
cl:
	g = -2
	goto d
cm:
	g = 0
	goto d
j:
	g = al
	goto d
l:
	iv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if iv == v {
		goto df
	}
	iw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if iw == v {
		goto dg
	}
	bk = 0
	fB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fB != 0 {
		goto dh
	}
	E = bk
	fF = u
di:
	fG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if fG != 0 {
		goto dj
	}
	fK = v
	ak = bk
dk:
	if fK != fF {
		goto dl
	}
	if ak <= E {
		cE = v
		at = ak
		goto ag
	}
	fL = (ak - E) & 7
	if fL == 0 {
		goto dm
	}
	fM = ak
	fN = v
	fO = fL
dn:
	fP = 1
	fQ = fM - fP
	fR = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	fS = fO - fP
	if fS != 0 {
		fM = fQ
		fN = fR
		fO = fS
		goto dn
	}
	fT = fQ
	cD = fR
do:
	if 4294967288 < uint32(E-ak) {
		cE = cD
		at = E
		goto ag
	}
	fU = fT
	fV = cD
dp:
	ix = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+20))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+20))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(iD)+20))
	fX = fU - 8
	if E < fX {
		fU = fX
		fV = fW
		goto dp
	}
	cE = fW
	at = E
ag:
	if E <= at {
		cG = u
		goto ah
	}
	fY = (E - at) & 7
	if fY == 0 {
		goto dq
	}
	fZ = E
	f0 = u
	f1 = fY
dr:
	f2 = 1
	f3 = fZ - f2
	f4 = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	f5 = f1 - f2
	if f5 != 0 {
		fZ = f3
		f0 = f4
		f1 = f5
		goto dr
	}
	f6 = f3
	cF = f4
ds:
	if 4294967288 < uint32(at-E) {
		cG = cF
		goto ah
	}
	f7 = f6
	f8 = cF
dt:
	iE = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	ga = f7 - 8
	if at < ga {
		f7 = ga
		f8 = f9
		goto dt
	}
	cG = f9
ah:
	Y = cG
	Z = cE
du:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if cH == cI {
		goto dv
	}
	if cH == 0 {
		goto dw
	}
	if cI != 0 {
		Y = cI
		Z = cH
		goto du
	}
	g = -2
	goto d
O:
	u = i
	v = b
	goto l
A:
	n = bd
	bg = b
	aj = be
	bh = bf
	goto L
ai:
	bd = fq
	be = fr
	bf = 0
	goto A
co:
	il = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fq = il
	fr = 1
	goto ai
cp:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fm != 0 {
		goto dx
	}
	fo = b
dy:
	cu = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	if cu == 0 {
		goto dz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ij != 1 {
		goto dA
	}
	cv = cu
	fp = 2
dB:
	ik = *(*int32)(unsafe.Add(a, uint32(cv)+40))
	if ik < 0 {
		fq = cv
		fr = fp
		goto ai
	}
	bd = b
	be = 0
	bf = W
	goto A
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ie != 1 {
		goto dC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= cs {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= ct {
		goto O
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ig != ih {
		goto O
	}
	if ct < cs {
		goto dD
	}
	if ct <= cs {
		goto dE
	}
	g = -1
	goto d
dC:
	n = b
	bg = H
	aj = H
	bh = W
	goto L
dD:
	g = 1
	goto d
dE:
	n = b
	bg = H
	aj = H
	bh = W
	goto L
dx:
	aF = fm
dF:
	ii = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ii == 1 {
		cv = aF
		fp = 3
		goto dB
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if fn != 0 {
		aF = fn
		goto dF
	}
	fo = aF
	goto dy
dz:
	bd = b
	be = H
	bf = W
	goto A
dA:
	bd = b
	be = H
	bf = W
	goto A
B:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ir != 1 {
		u = D
		v = n
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if is != 1 {
		u = D
		v = n
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cB {
		u = D
		v = n
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if 0 <= cC {
		u = D
		v = n
		goto l
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iu = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if it != iu {
		u = D
		v = n
		goto l
	}
	if cC < cB {
		goto dG
	}
	if cC <= cB {
		u = D
		v = n
		goto l
	}
	g = -1
	goto d
t:
	if bh != 0 {
		D = i
		goto B
	}
	X = i
	as = 0
	cy = aH
	goto ab
cq:
	if bi == 2 {
		im = *(*int32)(unsafe.Add(a, uint32(i)+20))
		X = im
		as = 1
		cy = i
		goto ab
	}
	if bi != 18 {
		aH = H
		goto t
	}
	g = 1
	goto d
cr:
	aG = fs
dH:
	in = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if in == 1 {
		cx = aG
		fv = 3
		goto ct
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if ft != 0 {
		aG = ft
		goto dH
	}
	fu = aG
	goto cs
cu:
	if as == aj {
		goto dI
	}
	if aj < as {
		goto dJ
	}
	fy = -1
dK:
	g = fy
	goto d
dI:
	fw = cy
dL:
	fx = -1
	bj = *(*int32)(unsafe.Add(a, uint32(fw)+28))
	if bj == 0 {
		al = fx
		goto j
	}
	if bj == bg {
		goto dM
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if iq != 1 {
		fw = bj
		goto dL
	}
	al = fx
	goto j
dM:
	g = 1
	goto d
dJ:
	fy = 1
	goto dK
M:
	if aj != 3 {
		D = X
		goto B
	}
	if as < 2 {
		D = X
		goto B
	}
	fA = X
dN:
	cA = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if cA == 0 {
		D = X
		goto B
	}
	if cA != n {
		fA = cA
		goto dN
	}
	al = -1
	goto j
dG:
	g = 1
	goto d
df:
	g = 1
	goto d
dg:
	g = -1
	goto d
dh:
	bl = fB
	fC = bk
dO:
	if bl == v {
		al = 1
		goto j
	}
	fD = fC + 1
	fE = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if fE != 0 {
		bl = fE
		fC = fD
		goto dO
	}
	E = fD
	fF = bl
	goto di
dj:
	bm = fG
	fH = bk
dP:
	if u == bm {
		goto dQ
	}
	fI = fH + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if fJ != 0 {
		bm = fJ
		fH = fI
		goto dP
	}
	fK = bm
	ak = fI
	goto dk
dQ:
	g = -1
	goto d
dl:
	g = -2
	goto d
dm:
	fT = ak
	cD = v
	goto do
dq:
	f6 = E
	cF = u
	goto ds
dv:
	iL = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if Z == iL {
		al = 1
		goto j
	}
	iM = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if iM == Z {
		goto dR
	}
	iN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if iN != 1 {
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if iO != 1 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if 0 <= cJ {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if 0 <= cK {
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if iP != iQ {
		goto p
	}
	if cK < cJ {
		goto dS
	}
	if cK <= cJ {
		goto p
	}
	g = -1
	goto d
dw:
	g = -2
	goto d
dR:
	g = -1
	goto d
p:
	gb = Z
dT:
	cL = *(*int32)(unsafe.Add(a, uint32(gb)+24))
	if cL == 0 {
		goto dU
	}
	if Y != cL {
		gb = cL
		goto dT
	}
	al = 1
	goto j
dS:
	g = 1
	goto d
dU:
	g = -1
	goto d
cw:
	gd = V - cq
	if 2 <= uint32(gd) {
		cM = cq
		gf = V
		gg = gd
		goto cy
	}
	bn = V
	goto af
}
func Fn13561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2705, 8717578)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 786689, f, f)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2684, 8717578)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 276, h, h)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2691, 8717578)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 207, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = d
	goto b
c:
	A = Fn14002(m, l0, 1)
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
	D = Fn14275(m)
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
	H = Fn13552(m, l0, b+12, 9086)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	k = H
g:
	Fn13557(m, l0)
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
func Fn13735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, i, j, s, t, u, v, w, c, x, b, y, z, A, B int32
	var C, l, e, D, f, g, E, F, G, H, I, n, o, J, k, p int32
	var K, L, q, d int32
	h = 0
	r = m.G0
	i = r + -64
	m.G0 = i
	j = Fn16901(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	t = Fn15679(m, j, 9129200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = Fn15683(m, j, i, 50, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		f = h
		goto e
	}
	c = Fn16145(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		f = h
		goto e
	}
	b = -360
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if c != y {
		goto i
	}
	e = b + 23324072
d:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	f = D
e:
	g = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = Fn13703(m, l0, f, base.B2i32(E == g))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = g
		goto b
	}
	if l2 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if I&3 == 0 {
		goto c
	}
	switch f - 23 {
	case 0:
		n = 794
		goto f
	case 1:
		goto j
	default:
		d = g
	}
b:
	m.G0 = i - -64
	return d
a:
	return 0
g:
	d = h
	goto b
c:
	d = 1
	goto b
k:
	e = b + 23324080
	goto d
l:
	e = b + 23324088
	goto d
m:
	e = b + 23324096
	goto d
n:
	e = b + 23324104
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if z == c {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if A == c {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if B == c {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if C == c {
		goto n
	}
	l = b + 40
	if l != 0 {
		b = l
		goto h
	}
	f = h
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if o == 0 {
		d = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	k = J
	p = o
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if n == L {
		goto c
	}
	q = p - 1
	if q != 0 {
		k = k + 4
		p = q
		goto o
	}
	d = g
	goto b
j:
	n = 795
	goto f
}
func Fn13752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, b, q, r, k, s, f, c, t, u, v, l, w, x, y int32
	var z, A, n, h, B, C, i, D, E, F, d, G, H, I, J, K int32
	var o, L, N, g, O, P, Q, j int32
	e = 0
	p = m.G0
	b = p - 176
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn13449(m, l0)
	a = m.M
	k = r & 255
	if uint32(k) <= 14 {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	c = Fn15178(m, f)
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
	B = Fn13751(m, l0, f, x, y, z, h, 0, 23326272, 11, b+48, b+112, b+44, b+12, b+40, b+36)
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
	I = Fn13767(m, l0, D, base.B2i32(l1 != 0), 3, h, c, b+112, E, i, F, d, d, G, H, d, d, d, f)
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
	o = 9069356
l:
	L = Fn13604(m, l0, o, b+48, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = base.B2i32(L != 0)
b:
	Fn15911(m, b+112, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15911(m, b+48, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == b+16 {
		j = g
		goto c
	}
	Fn15908(m, i, 8987953, 852)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8987953, 808, 8407430)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 786691, l, l)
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
	o = 9069380
	goto l
}
func Fn13909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn13453(m, l0, d)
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
	n = Fn15686(m, c, b+12)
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
	A = Fn15949(m, l1, base.I64_extend_i32_u(d), 2)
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
	D = Fn15952(m, l1, C, n, 2)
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
	Fn15908(m, F, 8976935, 841)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8976935, 800, 8807958)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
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
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8976935, g, 8807958)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, h, i, i)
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
	Fn15908(m, N, 8976935, 846)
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
	Fn15665(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[123]))))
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
	P = Fn14125(m, l3, 9007733, p)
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
	u = Fn14337(m, a+36, 11, 9013936, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 10
	w = Fn14125(m, l3, a+36, f)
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
	y = Fn14337(m, a+36, 11, 9013944, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 6
	A = Fn14125(m, l3, a+36, h)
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
	G = Fn14125(m, l3, 9007777, 1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = -1
		goto b
	}
	I = Fn14125(m, l3, a+47, 1)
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
	E = Fn14125(m, l3, a+47, j)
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
	K = Fn14337(m, a+36, 11, 9016302, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 3
	N = Fn14125(m, l3, a+36, n)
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
	R = Fn14125(m, l3, a+47, r)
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
func Fn14383(m *base.Module, l0 int32) {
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
	Fn15908(m, f, 8974875, 262)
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
	Fn15908(m, l0, 8974875, 182)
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
	Fn15908(m, e, 8974875, 310)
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
	Fn14404(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto i
j:
	Fn14404(m, b+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto k
l:
	Fn14404(m, b+40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto m
n:
	Fn14404(m, b+60)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto o
p:
	Fn14404(m, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
r:
	Fn14404(m, b+100)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto s
t:
	Fn14404(m, b+120)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto u
v:
	Fn14404(m, b+140)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto w
x:
	Fn14404(m, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto y
z:
	Fn14404(m, b+180)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto A
B:
	Fn14404(m, b+200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto C
D:
	Fn14404(m, b+220)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto E
F:
	Fn14404(m, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto G
H:
	Fn14404(m, b+260)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto I
J:
	Fn14404(m, b+280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto K
L:
	Fn14404(m, b+300)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a2 = Fn14412(m, l0, h+1)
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
func Fn14489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, s, d, I, J, e, t, u, v, l, n, w, f, x int32
	var o, g, h, i, y, z, A, B, j, C, p, D, E, F, G, q int32
	var r, K, H int32
	c = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = base.I32_div_s(l2, int32(32))
	if k <= b {
		goto b
	}
	d = k - b
	if l0 != l1 {
		goto c
	}
d:
	e = l2 & 31
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 2
	v = t + b<<(uint(u)%32)
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < u {
		q = l
		r = c
		goto a
	}
	w = 0
	f = (w - l2) & 31
	x = w - f
	o = int32(uint32(x)>>8) | x
	g = d - 1
	if b != k-2 {
		goto e
	}
	D = l
	E = c
f:
	F = E << 2
	G = *(*int32)(unsafe.Add(a, uint32(F+v)+4))
	*(*int32)(unsafe.Add(a, uint32(n+F))) = int32(uint32(D)>>(uint(e)%32)) | G<<(uint(f)%32)&o
	q = G
	r = g
a:
	*(*int32)(unsafe.Add(a, uint32(n+r<<2))) = int32(uint32(q) >> (uint(e) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
g:
	H = 1
h:
	return H
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	goto g
c:
	I = Fn14412(m, l0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	if I == 0 {
		H = c
		goto h
	}
	goto d
i:
	return 0
e:
	h = b<<2 + t + 4
	i = n
	y = l
	z = c
j:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A<<(uint(f)%32)&o | int32(uint32(y)>>(uint(e)%32))
	B = 4
	j = *(*int32)(unsafe.Add(a, uint32(h+B)))
	*(*int32)(unsafe.Add(a, uint32(i+B))) = j<<(uint(f)%32)&o | int32(uint32(A)>>(uint(e)%32))
	C = 8
	p = z + 2
	if g&-2 != p {
		h = h + C
		i = i + C
		y = j
		z = p
		goto j
	}
	if g&1 == 0 {
		q = j
		r = g
		goto a
	}
	D = j
	E = p
	goto f
}
func Fn15031(m *base.Module) int32 {
	a := m.M
	var i, b, w, j, x, k, c, g, l, n, o, y, p, z, h, q int32
	var d, r, A, B, s, C, D, t, u, e, E, v, f int32
	i = 0
	b = Fn15014(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		f = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+576))
	x = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if j == x {
		f = i
		goto b
	}
	k = j
c:
	c = k << 2
	g = b - -64 + c
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l - v
	f = v
b:
	return f
a:
	return 0
d:
	n = c + (b + 192)
	o = c + (b + 320)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y&1 != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(c+(b+256)))) = h
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(c+b))) = d
	*(*int32)(unsafe.Add(a, uint32(c+(b+128)))) = d
	*(*int32)(unsafe.Add(a, uint32(c+(b+448)))) = -1
	r = c + (b + 384)
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn15908(m, A, 8745591, 109)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = c + (b + 512)
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn15908(m, C, 8745591, 111)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if u <= t {
		goto h
	}
	e = u - 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	E = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if E != e {
		k = e
		goto c
	}
	f = d
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto g
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(z)
	q = 1
	goto f
h:
	e = 15
	goto i
}
func Fn15132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8987827, 665, 8793340)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 786690, r, r)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8987827, 658, 8793340)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 221, h, h)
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8987827, 686, 8793340)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 189, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = c
	goto b
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8987827, 671, 8793340)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 148, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = c
	goto b
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8987827, 676, 8793340)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 131, k, k)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987827, 696, 8793340)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 189, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn15135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8987827, 721, 8420107)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 786690, u, u)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987827, 743, 8420107)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 188, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = h
	goto b
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8987827, 727, 8420107)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 148, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = j
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8987827, 732, 8420107)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 131, e, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = e
	goto b
g:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8987827, 736, 8420107)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 131, f, f)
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
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8987827, 752, 8420107)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 188, i, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = i
	goto b
}
func Fn15136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8987827, 832, 8420127)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 6, 786690, t, t)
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
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8987827, 855, 8420127)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 188, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = h
	goto b
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8987827, 838, 8420127)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 148, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = j
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8987827, 843, 8420127)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 131, e, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = e
	goto b
g:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8987827, 848, 8420127)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 131, f, f)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8987827, 864, 8420127)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 188, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = i
	goto b
}
func Fn15338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, u, c, e, k, v, w, x, l, y, f, z, A, B, g, C int32
	var n, D, E, F, o, G, b, h, H, i, I, J, K, p, L, q int32
	var N, O, P, Q, r, R, s, S, T, U, V, d, W, X, Y, t int32
	j = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v == j {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == l {
		b = l
		h = k
		goto d
	}
	f = Fn14150(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	n = Fn15331(m, e, f+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if 0 < n {
		b = f
		h = 16
		goto d
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8983772, 108, 8865585)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 10, 524301, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = f
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, W, 8983772, 138)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14151(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
f:
	m.G0 = c + 16
	return t
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)+64))
	i = Fn14101(m, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	q = Fn14210(m, i, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14151(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q <= 0 {
		goto h
	}
	s = Fn16134(m, 116)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		d = b
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = Fn17077(m, l0, s, h, b, T, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		t = 1
		goto f
	}
	d = b
	goto b
c:
	b = 0
	h = k
	goto d
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8983772, 103, 8865585)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 10, 524301, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = g
	goto b
g:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8983772, 118, 8865585)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 10, 524301, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
h:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8983772, 126, 8865585)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 10, 524301, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn15343(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8983772, 170, 8855748)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 10, 101, j, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
b:
	Fn14151(m, d)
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
	b = Fn14150(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = Fn15331(m, z, b+8)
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
	f = Fn14101(m, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	g = Fn14210(m, f, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14154(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g <= 0 {
		goto j
	}
	Q = Fn16134(m, 116)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = Fn14171(m, l0, Q, 16, b, S, g)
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
	Fn15910(m, V, g, 8983772, 207)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8983772, 177, 8855748)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 10, 524301, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = e
	goto b
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8983772, 183, 8855748)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 10, 524301, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = b
	goto b
i:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8983772, 192, 8855748)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 10, 109, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = b
	goto b
j:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8983772, 201, 8855748)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 10, 109, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn15613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn15676(m, d)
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
	R = Fn15590(m, l0, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, T, 8986034, 1654)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = R
	goto b
i:
	L = Fn15674(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15237(m, L, b+12, 0, 1)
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
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1649, 8407625)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 224, h, h)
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
	f = Fn15588(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+44))
	g = Fn14379(m, A)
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
	E = Fn14893(m, C, D, 2, b+12, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = G
	Fn14383(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	u = Fn15672(m, d)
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
	r = Fn15674(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	goto c
}
func Fn15739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8986183, 983, 8677385)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 151, i, i)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8986183, 977, 8677385)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 786690, g, g)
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
	e = 9357320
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1003, 8677385)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	Fn15028(m, 6, 234, 8561404, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8986183, 988, 8677385)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 150, k, k)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8986183, 995, 8677385)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn15028(m, 6, 237, 8561404, b)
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
func Fn15769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, e, t, u, f, v, w, x, y int32
	var z, A, B, c, g, C, D, E, F, G, h, H, I, i, j, J int32
	var K, L, N, k, O, P, Q, R, S, T, d int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn15259(m, l0, 9159536, n, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = Fn15259(m, l0, 9159582, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x != 0 {
		goto h
	}
i:
	k = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O == -1 {
		d = k
		goto c
	}
	P = Fn14316(m, l0, l2, 128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = Fn14335(m, l0, 9327353, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		d = k
		goto c
	}
b:
	d = 0
c:
	m.G0 = b + 32
	return d
a:
	return 0
d:
	t = Fn15259(m, l0, 9159518, e, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	goto e
f:
	v = Fn15259(m, l0, 9158620, f, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	goto g
h:
	y = Fn14316(m, l0, l2, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn14312(m, l0, 9159389)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	c = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c) < uint32(g) {
		goto k
	}
	L = Fn14309(m, l0, 9356698, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto b
	}
	goto i
k:
	if c&15 == 0 {
		goto l
	}
	h = g
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+c))))
	i = c + 1
	if i == h {
		goto n
	}
	j = 9159778
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = Fn14335(m, l0, 8558377, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		c = i
		goto j
	}
	goto b
l:
	C = Fn14312(m, l0, 9356698)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		goto b
	}
	E = Fn14316(m, l0, l2+4, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = G
	goto m
n:
	j = 9357320
	goto o
}
func Fn15850(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16281(m *base.Module, l0 int32) {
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
	G = Fn16144(m, F)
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
	Q = Fn16144(m, P)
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
	Z = Fn16144(m, Y)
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
	J = Fn16144(m, I)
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
	T = Fn16144(m, S)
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
	ac = Fn16144(m, ab)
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
	ak = Fn17097(m, l, s, r)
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
	as = Fn17097(m, ar, s, r)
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
func Fn16316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, E, b, p, q, F, r, e, c, h, s, t, i, u, d, f int32
	var j, k, G, v, H, I, w, x, y, z, J, A, K, L, N, O int32
	var l, B, n, C, P, D, Q, R, S, T, U, V, o int32
	g = 0
	E = m.G0
	b = E - 144
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q) <= 127 {
		goto d
	}
	r = g
e:
	if r != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8986130, 67, 8825285)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	Fn15028(m, 55, 103, 8560041, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
c:
	m.G0 = b + 144
	return o
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32+d))) = uint8(l)
	if f == l {
		goto i
	}
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8986130, 88, 8825285)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	Fn15028(m, 55, 100, 8560041, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = l
	goto c
d:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[124]))))
	r = base.B2i32(3&F != 0)
	goto e
f:
	e = g
	c = p
	h = g
	s = g
b:
	if 98 < uint32(e) {
		goto j
	}
	t = 32
	i = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if uint32(i-65) < 26 {
		goto k
	}
	u = i
l:
	*(*uint8)(unsafe.Add(a, uint32(b+t+e))) = uint8(u)
	d = e + 1
	f = h
m:
	j = c + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if k == 95 {
		e = d
		c = j
		h = f
		goto b
	}
	if uint32(k) <= 127 {
		goto n
	}
	v = 0
o:
	if v != 0 {
		e = d
		c = j
		h = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if H != 46 {
		goto h
	}
	if 98 < uint32(d) {
		goto p
	}
	I = 46
	*(*uint8)(unsafe.Add(a, uint32(b+32+d))) = uint8(I)
	w = d + 1
	x = f
q:
	y = c + 2
	z = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if uint32(z) <= 127 {
		goto r
	}
	A = 0
s:
	if A != 0 {
		e = w
		c = y
		h = x
		s = 1
		goto b
	}
	goto g
j:
	d = e
	f = 1
	goto m
k:
	u = i ^ t
	goto l
n:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[124]))))
	v = base.B2i32(7&G != 0)
	goto o
p:
	w = d
	x = 1
	goto q
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[124]))))
	A = base.B2i32(3&J != 0)
	goto s
a:
	return 0
i:
	B = c
t:
	n = B + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(C) <= 127 {
		goto u
	}
	D = 0
v:
	if D != 0 {
		B = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Q = Fn16331(m, l0, b+32, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	o = 1
	goto c
u:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[124]))))
	D = base.B2i32(8&P != 0)
	goto v
}
func Fn16318(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn15905(m, o*24+8, 8986130, 321)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	Fn16531(m, l1)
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
	Fn15908(m, b, 8986130, 332)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8986130, 333, 8441460)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn16333(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	Fn15028(m, 55, 108, 9261790, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	goto e
}
func Fn16597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, j, v, w, x, y, z, A, d, B, e, C int32
	var D, k, l, f, E, F, n, G, g, H, I, J, K, o, h, L int32
	var p, N, O, P, Q, c int32
	var q, i int64
	_, _, _ = v, z, B
	r = m.G0
	b = r - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto c
	}
	v = Fn15030(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn14096(m, b+88, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn15031(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	k = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if d == 258 {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	f = -1
	E = Fn14335(m, l0, 8558455, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		c = f
		goto b
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= G {
		goto g
	}
	p = n
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+p))))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = Fn14335(m, l0, 8421946, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		c = f
		goto b
	}
i:
	c = 0
b:
	m.G0 = b + 96
	return c
c:
	t = Fn14312(m, l0, 9227902)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto j
	}
	j = 0
k:
	c = j
	goto b
a:
	return 0
j:
	j = -1
	goto k
d:
	B = base.B2i32(d == 258)
	if d == 258 {
		goto l
	}
	e = 9357320
m:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if d == 258 {
		goto n
	}
	i = q
o:
	*(*int64)(unsafe.Add(a, uint32(b+72))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	C = Fn14335(m, l0, 9228936, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto i
	}
	c = -1
	goto b
l:
	e = 9227324
	goto m
n:
	i = 0 - q
	goto o
e:
	l = 9238251
	goto f
g:
	g = n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+g))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = Fn14335(m, l0, 8990515, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto q
	}
	o = 1
	h = g + o
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < L-o {
		g = h
		goto p
	}
	p = h
	goto h
q:
	c = f
	goto b
}
func Fn16859(m *base.Module, l0 int32) int32 {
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
	j = Fn14407(m)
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
	B = Fn14377(m, b+12, l)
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
	Fn14406(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8982278, 233, 9061395)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 34, 100, i, i)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8982278, 204, 9061395)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 34, 109, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = f
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8982278, 209, 9061395)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 34, 524291, g, g)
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
	e = Fn14101(m, O, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14406(m, Q)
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
	D = Fn14378(m, b+12, c)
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8982278, 243, 9061395)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 101, q, q)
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
func Fn16920(m *base.Module) int32 {
	a := m.M
	var o, c, b, p, q, k, r, f, g, s, h, t, l, u, v, w int32
	var n, x, d, e, y, z, i, A, B, C, D, E, F, G, H, I int32
	var J, K, L, j int32
	var N, O, P int64
	o = m.G0
	c = o - 32
	m.G0 = c
	b = Fn15906(m, 84, 8976329, 202)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	N = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	if b == 0 {
		j = 0
		goto c
	}
	k = Fn15842(m, c)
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
	g = Fn16514(m, 10704)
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
	h = Fn16511(m)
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
	l = Fn17007(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto h
	}
	v = Fn15876(m, 4, b, b+68)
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
	n = Fn16108(m)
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976329, e, 8425407)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 11, d, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn17008(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16515(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16515(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15845(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16110(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15908(m, b, 8976329, 251)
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
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 10705
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10706
	goto g
h:
	d = 524299
	e = 227
	goto b
}
func Fn17150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, r, d, s, t, h, u, v, w, i, x, j, k, y, z int32
	var e, b, A, l, B, f, C, D, E, F, n, G, o, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, c, g int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = Fn14403(m, q)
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
	T = Fn16438(m, l5, l4, l1, j, k)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8987892, 183, 8451822)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 158, h, h)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8987892, 193, 8451822)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 106, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = Fn14403(m, y)
	a = m.M
	e = base.I32_div_s(z+7, int32(8))
	b = Fn15905(m, e, 8987892, 201)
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
	f = Fn15101(m, B, 9206855, 0)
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
	Fn15908(m, b, 8987892, 206)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8987892, 207, 8451822)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 786691, n, n)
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
	L = Fn16472(m, H, b, e, l4, l5, I, J, o, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn16438(m, e, b, l1, P, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15908(m, b, 8987892, 224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = Q
	goto h
j:
	Fn15908(m, b, 8987892, 219)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
}
func Fn17671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, o, p, q, r, E, c, s, h, t, d, u, e, f int32
	var F, i, G, v, H, w, I, j, x, y, k, l, z, J, A, B int32
	var C, K, L int32
	var g int64
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = -1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	o = l1 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = 64 - q
	if r != 0 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	Fn17670(m, l1, o, E)
	a = m.M
	if p&3 != 0 {
		goto e
	}
	c = l0
f:
	s = p + 3
	h = int32(uint32(s) >> 2)
	if h == 0 {
		goto a
	}
	t = h & 3
	if 16 <= uint32(s) {
		goto g
	}
	x = n
h:
	y = x << 2
	k = c + y
	l = l1 + y
	z = t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	A = 4
	B = z - 1
	if B != 0 {
		k = k + A
		l = l + A
		z = B
		goto i
	}
a:
	if l0 != c {
		goto j
	}
k:
	Fn15911(m, l1, 120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.G0 = b + 32
	return 1
c:
	base.MemoryFill(m, o+q, int32(0), r)
	goto d
e:
	c = b
	goto f
g:
	d = 0
	u = n
l:
	e = d + c
	f = l1 + d
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	i = 4
	G = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(e+i))) = G
	v = 8
	H = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = H
	w = 12
	I = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = I
	j = u + i
	if h&1073741820 != j {
		d = d + 16
		u = j
		goto l
	}
	if t == 0 {
		goto a
	}
	x = j
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if C != 0 {
		goto m
	}
n:
	Fn15911(m, c, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, c, C)
	goto n
b:
	return 0
}
func Fn17954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, y, b, h, i, z, n, A, d, q, B, r, o, C, s, D int32
	var t, j, k, e, u, E, v, F, l, p, G, w, H, I, J, K int32
	var L, N, O, P, Q, R, f, S int32
	var c, T, U, x, V, W int64
	g = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+144))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto c
	}
	d = b + 32
	q = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if q != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+156))
	r = B
e:
	o = Fn15176(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	if o == s {
		t = s
		goto f
	}
	D = Fn28022(m, o)
	a = m.M
	t = D
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445663
	j = b + 52
	k = *(*int32)(unsafe.Add(a, uint32(i)+136))
	if k != 0 {
		goto g
	}
	l = j
h:
	p = b + 12
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	w = b + 32
i:
	H = Fn15557(m, h, l1, n, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		f = g
		goto b
	}
	J = Fn15558(m, h, l2, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		f = g
		goto b
	}
	L = Fn15558(m, h, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		f = g
		goto b
	}
	O = Fn15559(m, h, b+96, 0, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 1 {
		f = g
		goto b
	}
	Q = Fn15951(m, l5, b+96, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = base.B2i32(Q != 0)
b:
	Fn15911(m, b+96, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 160
	return f
c:
	w = 0
	goto i
d:
	r = q
	goto e
a:
	return 0
g:
	e = b + 12
	u = 0
	if k == u {
		v = u
		goto j
	}
	E = Fn28022(m, k)
	a = m.M
	v = E
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8549627
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	l = b + 72
	goto h
}
func Fn18540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn14335(m, l0, 9338104, e+-48)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8979164, 419, 8435614)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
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
	J = Fn15200(m, l0, 9159475, k, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = base.B2i32(J != 0)
	goto b
i:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8979164, 429, 8435614)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn15028(m, 57, 128, 8840041, b)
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
	y = Fn14335(m, l0, 9338084, e+-16)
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
	D = Fn15200(m, l0, 9158318, i, C)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8979164, 436, 8435614)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	Fn15028(m, 57, 128, 8840041, e+-32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
l:
	A = Fn15200(m, l0, 9159389, j, 32)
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
func Fn18608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn18609(m, l0, l3)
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
	h = Fn15178(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h <= 0 {
		b = c
		goto b
	}
	H = Fn18610(m, g, d, F, E, f, D, e, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		b = c
		goto b
	}
	J = Fn18611(m, d, e, h, C, B, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15911(m, e, 64)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8985719, 243, 8778831)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 129, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = c
	goto b
f:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8985719, 247, 8778831)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 128, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = c
	goto b
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8985719, 251, 8778831)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 105, l, l)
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
	V = Fn18611(m, d, f, S, T, U, l1, l2)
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
	Q = Fn18610(m, g, d, N, O, f, P, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = Q
	goto b
}
func Fn18611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, t, b, d, u, o, h, c, v, w, x, y, z, A, B, C int32
	var D, E, i, p, j, l, F, n, G, H, I, J, K, L, N, O int32
	var P, Q, q, k, r, s, f, R, S, g int32
	e = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	d = Fn15178(m, l0)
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
	c = Fn15782(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	w = Fn15778(m, c, l1, l2, l0)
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
	z = Fn15779(m, c, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = Fn15779(m, c, b+15, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = Fn15780(m, c, b+16, 0)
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
	G = Fn15778(m, c, n, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	I = Fn15779(m, c, b+16, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = Fn15779(m, c, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = Fn15779(m, c, b+15, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = Fn15780(m, c, b+16, 0)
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
	Fn15911(m, b+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15783(m, c)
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
func Fn18730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, v, c, w, x, j, y, i, z, A, B, C, D, q, k, h int32
	var E, b, F, G, H, I, r, J, s, d, K, L, N, O, n, P int32
	var Q, R, S, T, o, t, p, u, e, f, g, U, V, W int32
	l = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	w = Fn15557(m, l0, l1, l2, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		p = l
		goto c
	}
	j = Fn15556(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	i = Fn15555(m, l0)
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
	C = Fn15559(m, i, c+16, c+12, 64)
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
	Fn15554(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = Fn15555(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = Fn15558(m, b, c+16, G)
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
	r = Fn15555(m, b)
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
	Fn15554(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15554(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15911(m, c+16, 64)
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
	A = Fn15558(m, i, l3, l4)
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
	K = Fn15558(m, b, l3, l4)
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
	P = Fn15559(m, b, k, n, h)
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
	Fn15554(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn15559(m, d, c+16, c+12, 64)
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
	N = Fn15559(m, b, c+16, c+12, 64)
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
func Fn18814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, h, d, t, u, i, v, w, x, f, y, e, z, A, l int32
	var B, n, j, C, c, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, o, b, S, k, T, U, p, V, q, W, X, r, Y int32
	var Z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C != 4 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		goto c
	}
	D = Fn15931(m, 9163866, c)
	a = m.M
	if D == 0 {
		goto k
	}
	E = Fn15931(m, 9192416, c)
	a = m.M
	if E == 0 {
		goto l
	}
	F = Fn15931(m, 9168193, c)
	a = m.M
	if F == 0 {
		goto m
	}
	G = Fn15931(m, 9182591, c)
	a = m.M
	if G == 0 {
		goto n
	}
	H = Fn15931(m, 9192192, c)
	a = m.M
	if H == 0 {
		goto o
	}
	I = Fn15931(m, 9173840, c)
	a = m.M
	if I == 0 {
		goto p
	}
	J = Fn15931(m, 9163876, c)
	a = m.M
	if J == 0 {
		goto q
	}
	K = Fn15931(m, 9192426, c)
	a = m.M
	if K == 0 {
		goto r
	}
	L = Fn15931(m, 9168203, c)
	a = m.M
	if L == 0 {
		goto s
	}
	N = Fn15931(m, 9182601, c)
	a = m.M
	if N == 0 {
		goto t
	}
	O = Fn15931(m, 9192202, c)
	a = m.M
	if O == 0 {
		goto u
	}
	P = Fn15931(m, 9209130, c)
	a = m.M
	if P == 0 {
		goto v
	}
	Q = Fn15931(m, 9182908, c)
	a = m.M
	if Q == 0 {
		goto w
	}
	R = Fn15931(m, 9169144, c)
	a = m.M
	if R != 0 {
		goto x
	}
	o = 23447724
y:
	b = o
a:
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = S
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	if k != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn15027(m, 8977421, 642, 8530908)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	Fn15028(m, 57, 524550, p, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 4 {
		goto B
	}
C:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15027(m, 8977421, 628, 8530908)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = 0
	Fn15028(m, 57, 524550, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto j
B:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = Fn28015(m, d, 8472840)
	a = m.M
	if t == 0 {
		goto D
	}
	u = Fn28015(m, 8624902, d)
	a = m.M
	if u == 0 {
		f = 23441872
		goto d
	}
	i = -1
	if h != 4096 {
		goto E
	}
	w = Fn28015(m, 9179023, d)
	a = m.M
	if w == 0 {
		f = 23441896
		goto d
	}
	x = Fn28015(m, 9191281, d)
	a = m.M
	if x != 0 {
		e = i
		goto e
	}
	f = 23441908
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = y
e:
	if e != -1 {
		n = e
		goto g
	}
	goto C
D:
	n = base.B2i32(h == 4096)
	goto g
E:
	if h != 0 {
		e = i
		goto e
	}
	v = Fn28015(m, 8587616, d)
	a = m.M
	if v != 0 {
		e = i
		goto e
	}
	f = 23441884
	goto d
b:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto h
	}
	W = Fn15979(m, q, l0+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto h
	}
	return 0
k:
	b = 23447360
	goto a
l:
	b = 23447388
	goto a
m:
	b = 23447416
	goto a
n:
	b = 23447444
	goto a
o:
	b = 23447472
	goto a
p:
	b = 23447500
	goto a
q:
	b = 23447528
	goto a
r:
	b = 23447556
	goto a
s:
	b = 23447584
	goto a
t:
	b = 23447612
	goto a
u:
	b = 23447640
	goto a
v:
	b = 23447668
	goto a
w:
	b = 23447696
	goto a
x:
	o = 0
	goto y
z:
	k = 0
	goto A
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto F
	}
	Y = Fn15974(m, r, l0+52)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		return 0
	}
F:
	return 1
}
func Fn18973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn15810(m, c<<1, 1024, 8974479, 402)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if f == 0 {
		n = b
		goto e
	}
	p = Fn15082(m)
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
	V = Fn17744(m, l0, p, d+8, d)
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
	Fn15083(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	Fn15910(m, f, c<<11, 8974479, 417)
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
func Fn19040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, e, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, g, h, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, c int32
	i = m.G0
	b = i - 48
	m.G0 = b
	j = Fn19029(m, l0, b+40)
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
	o = Fn15993(m, f, b+32, n, b+36)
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
	B = Fn15993(m, h, b+32, A, b+36)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8977280, 205, 8994658)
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
	Fn15028(m, 57, 786691, 8428485, b)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8977280, 191, 8994658)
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
	Fn15028(m, 57, 786691, 8429476, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn15089(m, d, x)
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
	A = Fn15090(m, d, b+10, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	C = Fn15090(m, d, l3, l4)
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
	E = Fn15090(m, d, l5, l6)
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
	G = Fn15090(m, d, l7, l8)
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
	O = Fn15091(m, d, h, o)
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
	T = Fn15089(m, d, S)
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
	J = Fn15091(m, d, i, n)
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
	Fn15911(m, i, L)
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
func Fn19483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, Q, b, z, R, S, A, T, B, U, V, W, C, X, Y, j int32
	var Z, aa, k, e, l, ab, n, ac, D, E, ad, F, f, o, ae, p int32
	var af, G, H, ag, I, g, q, ah, r, ai, J, K, aj, L, s, ak int32
	var al, am, an, ao, ap, h, aq, ar, as, t, at, d, u, N, O, P int32
	var v, au, av, aw, ax, w, x, ay, y, az, aA, i int32
	c = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if l0 == c {
		i = c
		goto c
	}
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = l1
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	V = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if U != W {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	C = l0 + 316
	X = Fn15942(m, b+4, C, 256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	j = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = k
	l = 9182750
j:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15868(m, ab)
	a = m.M
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = Fn15868(m, ac)
	a = m.M
	if n != D {
		F = D
		goto k
	}
	E = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		e = e + E
		l = l + E
		goto j
	}
	F = n
k:
	if n-F == 0 {
		s = 23761837
		goto f
	}
	f = k
	o = 9176886
l:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15868(m, ae)
	a = m.M
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	G = Fn15868(m, af)
	a = m.M
	if p != G {
		I = G
		goto m
	}
	H = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ag != 0 {
		f = f + H
		o = o + H
		goto l
	}
	I = p
m:
	if p-I == 0 {
		s = 23761848
		goto f
	}
	g = k
	q = 9166652
n:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15868(m, ah)
	a = m.M
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	J = Fn15868(m, ai)
	a = m.M
	if r != J {
		L = J
		goto o
	}
	K = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj != 0 {
		g = g + K
		q = q + K
		goto n
	}
	L = r
o:
	if r-L != 0 {
		h = c
		goto d
	}
	s = 23761859
f:
	ak = Fn18739(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		h = c
		goto d
	}
	am = Fn18734(m, j, -1, s, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		h = c
		goto d
	}
	ao = Fn18740(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = base.B2i32(ao != 0)
d:
	if h == 0 {
		goto e
	}
	aq = Fn15947(m, b+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto p
	}
e:
	Fn15955(m, b+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	az = Fn19491(m, l0, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = az
c:
	m.G0 = b + 32
	return i
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		B = z
		goto i
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8984963, 187, 8474445)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 114, A, A)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = c
		goto c
	}
a:
	return 0
p:
	t = l0 + 572
	if t == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = at
q:
	d = b + 4
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == u {
		goto r
	}
	v = N
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if au&1 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = v + ax
g:
	x = w
u:
	Fn15955(m, b+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if y == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	base.MemoryCopy(m, C, x, y)
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		w = u
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		w = u
		goto g
	}
	v = P
	goto s
t:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = v + av - aw
	goto u
}
func Fn19619(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, c, s, g, h, i, t, u, d, b, v, w, j, x int32
	var y, z, A, k, l, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, e, n, o, P, Q, R, S, T, p, U int32
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto e
	}
	c = Fn15922(m, l0, 584, 8985012, 122)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	n = f
g:
	p = n
h:
	U = m.G0
	m.G0 = U + 32
	return p
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn17962(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+316))
	Fn15908(m, Q, 8985012, 83)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15911(m, c+268, 32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15908(m, c, 8985012, 85)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		goto h
	}
a:
	return 0
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if h == g {
		goto i
	}
	i = Fn15919(m, h, 8985012, 127)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = i
	if i == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+4))
		o = u
		goto b
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn15906(m, 32, 8974894, 59)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
c:
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		o = f
		goto b
	}
	n = c
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	x = *(*int32)(unsafe.Add(a, uint32(j)+152))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		e = b
		goto d
	}
	l = Fn15555(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l != 0 {
		e = b
		goto d
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, C, D, 8974894, 101)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, F, G, 8974894, 102)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, I, J, 8974894, 103)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15554(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15908(m, b, 8974894, 105)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19648(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, e, i, s, j, k, l, t, n, d, u, v, w, o, x int32
	var c, y, z, A, B, p, C, D, f, E, g, F, h, G, H, I int32
	var J, K, L, N, O, P, Q int32
	var q int64
	b = Fn15906(m, 344, 8985108, 358)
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
	f = Fn15905(m, D, 8985108, 391)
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
	Fn15083(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn15079(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14824(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, L, 8985108, 348)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15908(m, O, 8985108, 349)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8985108, 350)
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
	l = Fn15919(m, k, 8985108, 374)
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
	c = Fn15082(m)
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
	A = Fn15097(m, c, z)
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
func Fn20251(m *base.Module, l0 int32, l1 int64) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	if q != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, _consts[130]))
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
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 25704416
		v = *(*int32)(unsafe.Add(a, _consts[132]))
		*(*int32)(unsafe.Add(a, _consts[132])) = v - s
		w = 25704452
		x = *(*int32)(unsafe.Add(a, _consts[133]))
		*(*int32)(unsafe.Add(a, _consts[133])) = x - 1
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
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	if A != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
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
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = H - 1
	goto t
}
func Fn20265(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20442(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, _consts[130]))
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
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 25704416
		o = *(*int32)(unsafe.Add(a, _consts[132]))
		*(*int32)(unsafe.Add(a, _consts[132])) = o - k
		p = 25704452
		q = *(*int32)(unsafe.Add(a, _consts[133]))
		*(*int32)(unsafe.Add(a, _consts[133])) = q - 1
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
	B = *(*int32)(unsafe.Add(a, _consts[129]))
	if B != 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn19923(m, c, b)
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
	C = *(*int32)(unsafe.Add(a, _consts[131]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25704416
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = G - D
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = I - 1
	goto o
}
func Fn20506(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	if r != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[134]))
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
	p = Fn19943(m, g, 16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = p
		goto g
	}
b:
	return
f:
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	h = m.T0[s].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(u) <= 15 {
		goto h
	}
i:
	i = *(*int64)(unsafe.Add(a, _consts[137]))
	if i <= 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h)
	k = int64(*(*uint32)(unsafe.Add(a, _consts[132])))
	if i-j <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 0
c:
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[132]))
	d = y + A
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	B = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(B) < uint32(d) {
		goto k
	}
l:
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	e = D + 1
	*(*int32)(unsafe.Add(a, _consts[133])) = e
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(e) <= uint32(E) {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = e
	b = c
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[136])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[138])) = 1
	l = *(*int64)(unsafe.Add(a, _consts[141]))
	if l == 0 {
		goto c
	}
	if k < l-j {
		goto c
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[139])) = d
	goto l
}
func Fn20545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn20704(m, l0, l2, t, base.B2i32(e == 116), u)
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
	Fn20644(m, l0, f)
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
	y = Fn20116(m, b, e, l1, l, l2, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	F = Fn20127(m, b, e, l1, o, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn20644(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn20555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, H, b, p, j, q, r, s, t, u, c, v, f, k, w, d int32
	var I, J, x, K, y, L, N, O, g, P, Q, h, z, A, R, B int32
	var C, S, T, l, D, n, o, E, F, G, i int32
	_ = N
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	if l1 == e {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = p & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14131
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = p & 134254608
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < t {
		goto c
	}
	F = j
	G = s
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F | G
	i = e
a:
	m.G0 = b + 32
	return i
b:
	i = e
	goto a
c:
	u = t
	c = r
	v = j
	f = s
	k = l1 + 8
	w = e
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto f
	}
	l = u
	D = c
	n = v
	o = f
g:
	E = w + 1
	if E < l {
		u = l
		c = D
		v = n
		f = o
		k = k + 16
		w = E
		goto e
	}
	F = n
	G = o
	goto d
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)+228))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = I + J
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = x
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(K)+132))
	if y < x {
		goto h
	}
	N = Fn20528(m, b+4, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+228))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = P - Q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = h & 134254608
	if z == 0 {
		goto j
	}
	A = h & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R | h&32784
	B = A
	C = f | z
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 < S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = T
	D = g
	n = B
	o = C
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn19984(m, c, 9244169, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		i = 1
		goto a
	}
i:
	return 0
j:
	B = h
	C = f
	goto k
l:
	i = 1
	goto a
}
func Fn20562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, h, i, b, j, c, k, l, n, o, p, e, f, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _ = r, E, G
	g = m.G0
	d = g - 80
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if i != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l2
	c = Fn20000(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	p = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(p)
	e = l0 + 208
	f = 76
	base.MemoryCopy(m, d, e, f)
	base.MemoryFill(m, e, int32(0), f)
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q | 2
	r = Fn20148(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(t) <= uint32(c) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(u) <= uint32(c) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(w) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
c:
	base.MemoryCopy(m, e, d, int32(76))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	L = K - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(L)
b:
	m.G0 = d + 80
	return
a:
	return
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if l == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 18
	goto h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if y != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto c
i:
	Fn19923(m, b, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
j:
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = H - 1
	goto k
}
func Fn20819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, h, k, z, l, n, c, A, B, d, C, D, o, E, p int32
	var e, f, F, q, i, g, G, r, j, H, I, J, s, t, K, L int32
	var N, O, u, P, v, w, Q, x int32
	_ = L
	y = m.G0
	b = y - 32
	m.G0 = b
	h = l3
f:
	k = l0 + 8 + h*48
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if l != 0 {
		goto g
	}
h:
	w = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w < Q {
		h = w
		goto f
	}
	x = 0
i:
	m.G0 = b + 32
	return x
g:
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if A == 0 {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if B == 0 {
		goto b
	}
	d = 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+d<<1))))
	if D != 65534 {
		goto a
	}
	o = d << 4
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o+E)+8))
	e = 0
	if l2 == e {
		i = e
		goto c
	}
	f = l2
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if F&32 == 0 {
		i = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		f = q
		goto l
	}
	i = 0
c:
	if p == 0 {
		j = e
		goto d
	}
	g = p
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if G&32 == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r != 0 {
		g = r
		goto m
	}
	j = e
d:
	H = Fn20718(m, 0, i, j, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = *(*int32)(unsafe.Add(a, uint32(J+o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14068
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(K)
	if s == t {
		goto a
	}
	L = Fn20528(m, b+4, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	x = 1
	goto i
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		c = v
		goto j
	}
	goto h
a:
	u = d + 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(u) < uint32(P) {
		d = u
		goto k
	}
	goto b
n:
	j = g
	goto d
e:
	return 0
}
func Fn20987(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn20981(m, l0, az, D)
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
	x = Fn20443(m, g, A, H, 0)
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
	Fn20454(m, l0, t, x)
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
	Fn20477(m, g)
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
	aD = Fn19937(m, s, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	t = aD
	goto l
m:
	H = 9137954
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
	Fn19987(m, z, w)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn21053(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, h, d, u, i, v, c, w, b, j, k, l, n, e int32
	var o, f, x, y, z, A, B, C, D, E, F, G, H, g, p, I int32
	var J, K, L, N, O, P, Q, R, S, T, q, U int32
	var V, W int64
	_, _, _, _ = B, D, N, P
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if h == 0 {
		goto b
	}
	d = h
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 != u {
		goto f
	}
	q = 0
g:
	U = m.G0
	m.G0 = U + 32
	return q
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v)+4))
	V = Fn21124(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+96))
	if V == W {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j - k
	if j <= k {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	q = T
	goto g
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		d = i
		goto e
	}
	goto b
a:
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < l {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
j:
	n = 0
	e = b + 40
	o = l
n:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto o
	}
	g = o
p:
	p = n + 1
	if p < g {
		n = p
		e = e + 12
		o = g
		goto n
	}
	goto k
o:
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[F].(func(*base.Module, int32))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = H
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = E - 1
	goto r
l:
	J = *(*int32)(unsafe.Add(a, _consts[131]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25704416
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = O - K
	P = 25704452
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = Q - 1
	goto m
}
func Fn21129(m *base.Module, l0 int32, l1 int32) {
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
	Fn21125(m, T)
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
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, _consts[130]))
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
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if j != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21067(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
m:
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25704416
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = p - l
	q = 25704452
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = r - 1
	goto n
g:
	d = b + 12
	f = 0
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn21125(m, v)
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
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if y != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
p:
	z = *(*int32)(unsafe.Add(a, _consts[131]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = F - 1
	goto q
k:
	J = *(*int32)(unsafe.Add(a, _consts[131]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25704416
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = O - K
	P = 25704452
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = Q - 1
	goto l
}
func Fn21330(m *base.Module, l0 int32) {
	a := m.M
	var c, h, o, i, d, p, q, r, s, t, u, v, w, x, y, j int32
	var b, e, z, k, A, f, B, C, D, E, F, g, G, H, I, J int32
	var K, L, N, O, P, Q, l int32
	var R, n int64
	_, _, _, _, _ = t, v, E, K, N
	c = 0
c:
	h = l0 + c
	Fn21334(m, h+16)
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
	k = Fn19982(m, b)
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
	E = Fn19983(m, e, k)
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
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	if p != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
l:
	q = *(*int32)(unsafe.Add(a, _consts[131]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = w - 1
	goto m
f:
	Fn19981(m, e, b)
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
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	if G != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
n:
	H = *(*int32)(unsafe.Add(a, _consts[131]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = O - 1
	goto o
}
func Fn21743(m *base.Module, l0 int32, l1 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[142]))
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
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	if C <= 0 {
		goto c
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn21522(m, l0, 8431695, d)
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
	t = *(*int32)(unsafe.Add(a, _consts[142]))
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
	B = *(*int32)(unsafe.Add(a, _consts[143]))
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
func Fn21773(m *base.Module, l0 int64, l1 int32) int32 {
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
	r = Fn21683(m, l1, 7, 8886628, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.G0 = a + 80
	return l1
d:
	w = int32(*(*int8)(unsafe.Add(b, uint32(f)+uint32(_consts[144]))))
	*(*int32)(unsafe.Add(b, uint32(a+32))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = int64(uint64(p*100) >> 10)
	x = Fn21683(m, l1, 7, 8990522, a+16)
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
	t = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[144]))))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	n = 10
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = int64(uint64(l*n) >> (uint(n) % 64))
	u = Fn21683(m, l1, 7, 8990537, a+48)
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
func Fn21887(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, s, t, b, u, v, i, w, n, o, x, y, z, c, A int32
	var B, C, f, D, g, h, E, p, q, j, k, F, d, G, H, I int32
	var J, r int32
	l = 0
	e = l0 + 200
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	t = *(*int32)(unsafe.Add(a, _consts[142]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23807680
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	v = *(*int32)(unsafe.Add(a, _consts[146]))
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
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return o
f:
	z = *(*int32)(unsafe.Add(a, _consts[142]))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23807876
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
	F = *(*int32)(unsafe.Add(a, _consts[142]))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23807908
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
	B = *(*int32)(unsafe.Add(a, _consts[147]))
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
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	m.T0[H].(func(*base.Module, int32))(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 27
}
func Fn22032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, o, x, y, z, A, B, g, C, D, E, p, F, G int32
	var h, H, c, i, I, J, q, K, L, f, N, O, r, P, e, j int32
	var s, k, t, l, Q, R, u, n, S, T, U, V, W, d int32
	v = m.G0
	b = v - 32
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	if z <= 0 {
		goto b
	}
f:
	Fn21524(m, l0, 8740073, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if B&16 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn22008(m, G, 8673841)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	c = C + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = base.B2i32(uint32(J) <= uint32(I))
j:
	if q != 0 {
		goto d
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if K&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	f = Fn22023(m, h+8, l0, c, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = base.B2i32(uint32(R) <= uint32(Q))
n:
	if u == 0 {
		goto k
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
c:
	m.G0 = b + 32
	return d
e:
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if x <= 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[148]))
	if 0 < y {
		goto f
	}
	goto b
a:
	return 0
h:
	Fn21514(m, l0, 8609256, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = 2
	goto c
g:
	d = 23
	goto c
i:
	q = 1
	goto j
l:
	if f == 81 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21514(m, l0, 8956279, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	d = f
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = r
	k = P
	e = j
	s = k
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if t != 0 {
		j = t
		k = e
		e = j
		s = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto q
m:
	u = 1
	goto n
o:
	d = 23
	goto c
}
func Fn22051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if P != 25521112 {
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
	T = Fn28015(m, y, x)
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
	X = Fn21953(m, V, W)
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
	Fn21519(m, l0, g, 8951897, c)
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
	S = Fn21953(m, y, x)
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
func Fn22335(m *base.Module, l0 int32) {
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
	Fn22326(m, l0, v, v, 4)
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
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))))
	l = -1
	n = A + f + (C ^ l)
	D = base.I32_div_u_s(n, f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))))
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
func Fn22522(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn22523(m, l0)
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
func Fn22534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn22780(m *base.Module, l0 int32, l1 int32) {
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
	Fn28045(m, e)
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
	Fn28045(m, f)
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
func Fn22985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn22905(m, l0, l1, l2, l3)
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
	r = Fn22890(m, l0, 20, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn22890(m, l0, 2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn22890(m, l0, 5, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn22890(m, l0, 22, l3)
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
	L = *(*float64)(unsafe.Add(a, _consts[153]))
	z = Fn22975(m, h, base.F64_convert_i32_s(e-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(d), float64(-0.5)), L))), 1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto b
	}
	C = Fn22982(m, h, z, e, l3)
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
func Fn23129(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[154]))))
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
	Fn23130(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
e:
	m.G0 = b + 400
	return l2
f:
	Fn26696(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897712
	B = Fn23272(m, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23913396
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	j = b + 360
	C = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(C)
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9357320
	Fn23633(m, d, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, E+752, c, b+380)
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
	I = Fn23298(m, c, l3, b+380)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23897860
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
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24309368
	N = Fn23295(m, c, b+384, b+380)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn23827(m, c)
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
func Fn23415(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))))
	w = aK & 1
	goto i
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[156]))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[157])))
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
	U = Fn26443(m, aF, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto k
	}
	if U == 0 {
		goto e
	}
	a1 = Fn12170(m, U, 23897672, 23907780, 0)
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
	aX = Fn26959(m, P+av)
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
func Fn23882(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23883(m, l0, l2)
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
func Fn24106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	an = Fn28015(m, am, 8846868)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
	Fn26021(m, b+72, c, 0, 2147483647, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24762(m, aD, b+72)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn26020(m, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26714(m, c)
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
	ay = Fn26959(m, q)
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
func Fn24459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn24460(m, l0, base.I32_wrap_i64(int64(uint64(r)>>32)), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l1 <= 0 {
		c = o
		goto a
	}
	p = Fn24463(m, l0, o, int32(uint32(i)>>16), 1, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l1 == 1 {
		c = p
		goto a
	}
	v = Fn24463(m, l0, p, i&16191, 2, l3)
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8900277
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	return 0
k:
	l = 15
	goto l
b:
	return 0
}
func Fn24517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, l, K, y, L, N, O, P, Q, n, R, z, S, T, U int32
	var V, W, A, X, B, Y, C, o, Z, p, D, aa, E, ab, d, F int32
	var ac, ad, ae, af, ag, e, f, q, ah, b, r, ai, aj, ak, j, s int32
	var al, am, an, t, ao, ap, G, aq, g, h, u, ar, c, v, as, at int32
	var au, k, w, av, aw, ax, x, ay, az, H, aA, i, aB int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto k
	}
	l = 1
	if l0 == l1 {
		i = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 4
	L = *(*int32)(unsafe.Add(a, uint32(K-y)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O-y)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if N != Q {
		goto a
	}
	n = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 4
	S = *(*int32)(unsafe.Add(a, uint32(R-z)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U-z)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T != W {
		d = n
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if A&1 != 0 {
		goto l
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if B&1 != 0 {
		d = n
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = base.I32_extend16_s(A)
	if C < 0 {
		goto m
	}
	o = C >> 5
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = base.I32_extend16_s(B)
	if p < 0 {
		goto o
	}
	D = p >> 5
p:
	if o != D {
		d = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p&2 != 0 {
		goto q
	}
	E = aa
r:
	ab = Fn26726(m, l0+4, E, o)
	a = m.M
	d = base.B2i32(ab != 0)
c:
	if d&1 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, F, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e|f == 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != ah {
		goto a
	}
	if q <= 0 {
		goto e
	}
	b = 0
s:
	r = 0
	if b < r {
		j = r
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai <= b {
		j = r
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+b<<2)))
	j = ak
f:
	s = 0
	if b < s {
		t = s
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al <= b {
		t = s
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+b<<2)))
	t = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	G = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if G == 0 {
		goto t
	}
u:
	if G != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		i = l
		goto b
	}
	if g == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u != ar {
		goto a
	}
	if u <= 0 {
		i = l
		goto b
	}
	c = 0
v:
	v = 0
	if c < v {
		k = v
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if as <= c {
		k = v
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+c<<2)))
	k = au
h:
	w = 0
	if c < w {
		x = w
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av <= c {
		x = w
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	x = ax
i:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	H = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if H == 0 {
		goto w
	}
j:
	if H == 0 {
		i = 1
		goto b
	}
a:
	i = 0
b:
	aB = m.G0
	m.G0 = aB + 32
	return i
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	d = X
	goto c
m:
	o = Y
	goto n
o:
	D = Z
	goto p
q:
	E = l1 + 10
	goto r
d:
	return 0
t:
	if b != q-1 {
		b = b + 1
		goto s
	}
	goto u
w:
	if c != u-1 {
		c = c + 1
		goto v
	}
	goto j
	goto j
}
func Fn24581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, k, l, n, A, B, C, D, o, E, p, d, j, e, q, F int32
	var r, G, f, H, I, J, b, g, K, c, h, s, L, N, t, u int32
	var v, O, w, P, i, Q, R, S, x, T, U, V, y, W int32
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		goto d
	}
	k = -1
	if l1 != k {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if o == p {
		goto f
	}
	d = o
	j = p
	e = k
	q = l0 + 8
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F < 2 {
		goto h
	}
	r = Fn25472(m, 824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	f = Fn24348(m, r, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn26018(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J + 1
	b = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == -1 {
		goto k
	}
	c = l1
l:
	h = 0
	if c < h {
		i = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if c < s {
		goto m
	}
	if c&2147483640 != 4096 {
		i = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+64))
	t = 1
	u = N + s<<(uint(t)%32) + c<<(uint(t)%32) + -8192
n:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 0 {
		i = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+68))
	w = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+v<<(uint(w)%32))+2)))
	i = P<<16 - w
b:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R <= 0 {
		goto o
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn24366(m, U, b, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y | 256
d:
	return l0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = W & -257
	return l0
e:
	if l1&-4 != 4096 {
		goto q
	}
	l = l1 - 4096
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l != int32(uint32(A)>>4)&7 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D | 256
	return l0
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	d = n
	j = C
	e = l
	q = l0 + 8
	goto g
h:
	b = d
	goto j
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = int32(uint32(K)>>4)&7 | 4096
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(g)+64))
	u = L + c<<1
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | e<<4
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = S & -113
	if uint32(e) < 4 {
		goto s
	}
	if e != -1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | Q&112
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y & -257
	return l0
}
func Fn24640(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, s, b, t, u, v, w, x, y, z, A, g, h, i, j, B int32
	var C, D, E, F, G, k, l, H, I, J, K, n, L, o, p, N int32
	var O, P, Q, c int32
	var q, e, f, R, r float64
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if t == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26561(m, 25706724)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if v != 0 {
		goto f
	}
	Fn24639(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn27846(m, z)
	a = m.M
	if 0 < y {
		c = d
		goto a
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_lt(l1, q) != 0 {
		c = d
		goto a
	}
	if base.B2i32(l2 == 0)&base.F64_eq(l1, q) != 0 {
		c = d
		goto a
	}
	g = l0 + 132
	h = l0 + 128
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	B = *(*int32)(unsafe.Add(a, uint32(j)+68))
	C = *(*int32)(unsafe.Add(a, uint32(j)+72))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	F = m.T0[E].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, i, l1, B, C, l2, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = *(*int32)(unsafe.Add(a, uint32(l)+68))
	I = *(*int32)(unsafe.Add(a, uint32(l)+72))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	n = m.T0[K].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, l1, H, I, l2, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if F != 0 {
		goto h
	}
	if n != 0 {
		goto i
	}
	c = 0
a:
	m.G0 = b + 32
	return c
b:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn27846(m, w)
	a = m.M
	goto g
c:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24985(m, l3, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn24986(m, l3, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = 1
	goto a
d:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = r
	o = h
	p = g
	goto c
i:
	R = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = R
	goto d
j:
	if base.F64_lt(e, f) != 0 {
		r = f
		goto d
	}
	c = 0
	goto a
h:
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto k
	}
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = e
	o = g
	p = h
	goto c
k:
	f = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(e, f) == 0 {
		goto j
	}
	goto e
	goto e
}
func Fn24801(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, c, q, r, s, d, t, u, v, e, w int32
	var x, y, f, z, A, B, g, C, D, E, h, F, G, H, i, I int32
	var J, K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _ = P, R, T, V, X, Z, ab, ad, af, ah, aj
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940764
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if i != 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	if j != 0 {
		goto t
	}
b:
	P = Fn26714(m, l0+744)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26714(m, l0+680)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26714(m, l0+612)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, l0+508)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26714(m, l0+444)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, l0+380)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, l0+316)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, l0+252)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, l0+188)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, l0+124)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn25590(m, l0+76)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn23265(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = m.G0
	m.G0 = an + 32
	return al
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, A, aa, B, f, C, q, ab, ac, k, ad int32
	var D, r, ae, af, g, l, E, s, F, ag, G, ah, ai, H, I, J int32
	var c, aj, ak, al, am, h, t, u, n, an, K, ao, L, ap, d, e int32
	var N, aq, O, ar, as, at, au, av, v, aw, P, i, Q, w, ax, ay int32
	var o, az, x, aA, aB, j, p, R, y, S, aC, T, aD, aE, U, z int32
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+44))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, b, l2, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto f
	}
	A = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa <= A {
		I = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 0
	r = *(*int32)(unsafe.Add(a, uint32(ad+D)))
	if D <= r {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = k
	l = af + r&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+0)))
	H = ai
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = H
	I = 1
i:
	if I == 0 {
		goto f
	}
	J = l0 + 4
	c = 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	h = -1
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		d = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if n == 0 {
		d = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if an != 0 {
		d = h
		goto a
	}
	switch u - 108 {
	case 0:
		goto o
	default:
	case 7:
		goto p
	}
	e = 0 - (base.B2i32(u != 101) | base.B2i32(n != 99))
g:
	if al != 0 {
		goto q
	}
	if e == -1 {
		goto b
	}
	O = J + e<<2
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+28, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au
b:
	v = 0
	if c < v {
		z = v
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw <= c {
		z = v
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(az+c<<2)))
	if 0 <= x {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = o
	p = aB + x&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+c<<2)))
	U = aE
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = U
	z = 1
h:
	if z != 0 {
		c = c + 1
		goto n
	}
f:
	m.G0 = b + 32
	return
c:
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B+0))))
	if !(q < C) {
		ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		l = ac + q - C
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	l = ab + q
	goto d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = k
	l = ae + r
	goto d
l:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(E+0))))
	F = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if F <= s {
		goto v
	}
	G = s
w:
	H = G | 1610612736
	goto m
v:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+28))
	G = ag + (s - F)
	goto w
a:
	e = d
	goto g
p:
	L = (n - 100) & 255
	if 16 <= uint32(L) {
		d = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[159])))
	d = ap
	goto a
o:
	K = (n - 100) & 255
	if 16 <= uint32(K) {
		d = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[160])))
	e = ao
	goto g
q:
	if e == -1 {
		goto b
	}
	N = J + e<<2
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 23942698
	goto b
r:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P+c<<1))))
	if !(w < Q) {
		ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		p = ay + w - Q
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	p = ax + w
	goto e
s:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = o
	p = aA + x
	goto e
t:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R+c<<1))))
	S = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if S <= y {
		goto x
	}
	T = y
y:
	U = T | 1610612736
	goto u
x:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	T = aC + (y - S)
	goto y
}
func Fn25037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	r = Fn25472(m, 284)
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
	al = Fn26714(m, c)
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
	Q = Fn26959(m, j)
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
	w = Fn25594(m, d+16, l2, s, s, s)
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
	b = Fn23264(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23907680
	g = Fn25595(m, b+76, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn25665(m, b+112, l4)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 23908032
	n = b + 268
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = 23908032
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch Z {
	case 0:
		B = 9357320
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
		F = 9357320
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
	A = 9357320
D:
	C = A
	goto i
C:
	A = z
	goto D
k:
	Fn23271(m, b, C, G)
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
	ah = Fn25590(m, w)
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
	E = 9357320
F:
	G = E
	goto k
E:
	E = D
	goto F
}
func Fn25381(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[161]))
	j = m.G0
	b = j - 272
	m.G0 = b
	c = Fn25472(m, 84)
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
	f = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	Fn25163(m, l0, b+208, b+144, b+80, b+79)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	Fn25164(m, b+208, b+144, b+80, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn25286(m, i, b+12, b+208, b+144, b+80, c, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26714(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26714(m, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, b+208)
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
func Fn25816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, c, l, n, o, p, q, r, s, t, f, u, v, g, w int32
	var x, d, y, z, A, B, h, C, D, E, F, G, H, I, J, K int32
	var i, e, L, N, O, P, j, Q, R, S int32
	var T int64
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l3 - l2
	if 0 <= c {
		goto d
	}
e:
	n = Fn27095(m, l4, c, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
f:
	if 0 <= c {
		goto g
	}
h:
	q = Fn27095(m, l5, c, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < s {
		goto b
	}
	Fn26986(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	if f < u {
		goto b
	}
j:
	T = Fn26985(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = base.I32_wrap_i64(T)
	if l3 <= g {
		goto b
	}
	w = Fn26982(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(w)
	d = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= d {
		goto k
	}
l:
	z = Fn27095(m, l4, d+1, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = B
n:
	C = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(C+h<<2))) = g
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D + 1
m:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn26444(m, F, b+8, b+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if I == 0 {
		goto o
	}
	i = G
p:
	e = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if -1 <= e {
		goto q
	}
c:
	N = Fn27095(m, l5, e+1, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	j = P
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+j<<2))) = i
	R = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = R + 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	if S <= 0 {
		goto j
	}
b:
	m.G0 = b + 16
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c <= l {
		goto f
	}
	goto e
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c <= p {
		goto i
	}
	goto h
k:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d < y {
		h = d
		goto n
	}
	goto l
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i = K
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if e < L {
		j = e
		goto s
	}
	goto c
	goto c
}
func Fn25893(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, j, k, l, n, o, p, b, q, r, s, c int32
	var t, u, v, d, w, x, y, z, A, B int32
	_ = z
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch k {
	case 0, 2:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25894(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25894(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d != 0 {
		goto k
	}
b:
	z = Fn26714(m, l0+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = m.G0
	m.G0 = B + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = Fn26607(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25894(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, i, j, d, k, l, n, o, p, q, f, r, g, c int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l0 == h {
		goto b
	}
	b = l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch j {
	case 0, 2:
		goto d
	default:
	}
	if e != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != 0 {
		c = f
		goto a
	}
	g = f
k:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	c = g
a:
	if c == h {
		goto b
	}
	if c != 0 {
		b = c
		goto f
	}
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == k {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
c:
	n = Fn25893(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	Fn24939(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	c = d
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto d
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto c
e:
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		g = e
		goto k
	}
	c = e
	goto a
j:
	c = b
	goto a
}
func Fn26229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, c, p, q, r, g, s, t, u, v, h int32
	var d, w, x, e, y, i, z, A, B, C, D, E, j int32
	var F, G, H int64
	f = 0
	k = m.G0
	b = k - 512
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	F = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= f {
		goto c
	}
	j = f
d:
	m.G0 = b + 512
	return j
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	c = Fn26226(m, l0, b+28, b, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto e
	}
	g = 0
	base.MemoryFill(m, b+252, g, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == g {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if i == 0 {
		goto b
	}
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b+252, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A <= 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto b
	}
	Fn26195(m, b+252)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Fn26224(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = base.B2i32(E <= 0)
		goto d
	}
a:
	return 0
e:
	Fn26224(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 17890
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 17891
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	h = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(x)
	e = int32(*(*int8)(unsafe.Add(a, uint32(d)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(e)
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 1
	goto g
h:
	base.MemoryCopy(m, h, d+72, e)
	goto i
}
func Fn26250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn26250(m, l0, l1, l2, l3, l4, l5, l, b)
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
func Fn26697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, f, z, j, g, k, A, l, n, o, p, B, C, D, h int32
	var d, E, q, r, s, F, G, b, t, H, u, v, w, I, J, K int32
	var L, N, e, O, P, Q, R int32
	var i, x int64
	_, _, _ = B, O, Q
	y = m.G0
	c = y - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= f {
		goto d
	}
e:
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
f:
	m.G0 = c + 80
	return
g:
	l = 2147483647
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l {
		goto h
	}
	p = l
i:
	B = Fn26698(m, c+12, p, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if h < 0 {
		goto j
	}
	d = h >> 5
k:
	if d != 0 {
		goto l
	}
	b = c + 12
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if t&17 != 0 {
		e = b
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = int64(uint64(i) >> 32)
	if x == 0 {
		e = b
		goto b
	}
	if i < 0 {
		goto n
	}
	L = Fn26695(m, b, base.I32_wrap_i64(i), 0, base.I32_wrap_i64(x))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
b:
	O = Fn26707(m, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26714(m, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto o
	}
	g = j >> 5
p:
	k = g + f
	*(*int32)(unsafe.Add(a, uint32(c+76))) = k
	if base.B2i32(f < 0)^base.B2i32(k < g) == 0 {
		goto g
	}
	goto e
o:
	g = z
	goto p
h:
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	p = o
	goto i
a:
	return
j:
	d = D
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&2 != 0 {
		goto q
	}
	q = E
r:
	r = 0
	if r < d {
		goto s
	}
	s = r
t:
	F = Fn26695(m, c+12, q, d&(d>>31), s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto m
q:
	q = l1 + 6
	goto r
s:
	s = d
	goto t
n:
	if t&4 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = H - 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v - w
	if v != w {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, I-4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	e = b
	goto b
}
func Fn26740(m *base.Module, l0 int32, l1 int32) {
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
	Fn26979(m, n, y, b+8, f, c, 65533, b+4)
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
	Fn25474(m, i)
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
	g = Fn25472(m, A)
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
	Fn26979(m, g, C, b+8, h, c, 65533, b+4)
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
func Fn27060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, w, d, x, q, y, i, z, e, r, s, f, j, t, k, A int32
	var g, l, B, n, C, u, b, c, v, D, o, E, F, G, H, h int32
	_, _ = B, E
	p = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < x {
		h = p
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17 != 0 {
		i = 0
		goto d
	}
	if q&2 != 0 {
		i = l1 + 6
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y
d:
	if 5 <= l3 {
		goto e
	}
f:
	D = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(D)
	o = 0
	E = Fn26711(m, l1, l2+l3, o, d+14, o, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto h
	}
	h = l3 + 1
a:
	m.G0 = d + 16
	return h
i:
	if l3 < 64 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if c&255 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = H | 2
b:
	h = l3
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	r = i + l2<<(uint(e)%32)
	s = e
	f = r + 8
	j = e
j:
	t = 0
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 127 < uint32(k) {
		b = t
		c = t
		goto c
	}
	if k == 46 {
		goto k
	}
	g = 0
	l = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))))
	B = base.B2i32(g <= l)
	if g <= l {
		goto l
	}
	n = g
m:
	if g <= l {
		b = n
		c = j
		goto c
	}
	if z&2 == 0 {
		b = n
		c = j
		goto c
	}
n:
	C = 65533
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	u = 0
	b = u
	c = u
c:
	v = f + 2
	if uint32(v) < uint32(r+l3<<(uint(e)%32)) {
		s = b
		f = v
		j = c
		goto j
	}
	if b&255 == 0 {
		goto i
	}
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = A | 512
	goto n
l:
	n = s
	goto m
g:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	h = o
	goto a
}
func Fn27170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, v, e, h, w, x, b, y, i, j, z, A, B, k, C int32
	var D, E, F, G, l, f, H, I, d, J, K, L, N, n, O, P int32
	var Q, R, o, p, S, T, U, q, V, W, X, Y, Z, aa, ab, ac int32
	var g, ad, ae, r, af, ag, s, ah, c int32
	t = l1
	u = Fn27152(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = x
	b = e
e:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	y = 67
	i = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	j = i + 5
	z = Fn27214(m, j, l0)
	a = m.M
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = i + 1
	k = 0
g:
	if k < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	D = Fn27214(m, C+1, l0)
	a = m.M
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(t)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = G + 1
	l = 0
i:
	if l < 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	f = 9357320
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	I = Fn28022(m, f)
	a = m.M
	d = I + 1
	J = Fn27214(m, H+d, l0)
	a = m.M
	if J != 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = N + d
	n = 0
o:
	if n < 0 {
		goto a
	}
	O = Fn27224(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O < 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if Q == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	X = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if X == 1 {
		goto r
	}
s:
	Z = Fn27229(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z < 0 {
		goto a
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if ab == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = b
	g = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	switch ad {
	case 0, 1:
		goto w
	case 2:
		goto x
	default:
		c = g
	}
c:
	return c
b:
	return 0
d:
	h = Fn28044(m, 12)
	a = m.M
	if h != 0 {
		b = h
		goto e
	}
	Fn27228(m, l0, 8397351, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
	goto c
f:
	k = -1
	goto g
h:
	l = -1
	goto i
j:
	f = l2
	goto k
l:
	n = -1
	goto o
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, K+L, f, d)
	goto n
p:
	R = 83
	o = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	p = o + 5
	S = Fn27214(m, p, l0)
	a = m.M
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = o + 1
	q = 0
B:
	if q < 0 {
		goto a
	}
	V = Fn27224(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		goto a
	}
	goto q
A:
	q = -1
	goto B
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if Y < 65536 {
		goto t
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = b
	goto v
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	switch af {
	case 0, 7:
		goto C
	default:
		c = g
		goto c
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ae != 0 {
		c = g
		goto c
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = r
	return r
C:
	Fn27158(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return 1
y:
	Fn28045(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto z
}
func Fn27385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var j, k, a, e, l, n, f, g, o, p, q, c, r, s, d, t int32
	var u, h, b, v, i, w int32
	j = 0
	k = m.G0
	a = (k - 192) & -32
	m.G0 = a
	Fn27386(m, l8, l7, a - -64)
	if 64 <= uint32(l6) {
		e = j
		for {
			l = -64
			Fn27387(m, l5+e, a-l)
			n = e - l
			if uint32(e+128) <= uint32(l6) {
				e = n
				continue
			}
			break
			break
		}
		f = n
	} else {
		f = j
	}
	if uint32(f|32) <= uint32(l6) {
		g = f
		for {
			o = -64
			Fn27388(m, l5+g, a-o)
			p = g + 32
			if uint32(g-o) <= uint32(l6) {
				g = p
				continue
			}
			break
			break
		}
		q = p
	} else {
		q = f
	}
	c = l6 & 31
	if c != 0 {
		r = 32 - c
		if r != 0 {
			base.MemoryFill(m, a+32|c, int32(0), r)
		} else {
		}
		if c != 0 {
			base.MemoryCopy(m, a+32, l5+q, c)
		} else {
		}
		Fn27388(m, a+32, a - -64)
	} else {
	}
	s = 0
	if 32 <= uint32(l4) {
		d = s
		for {
			t = -64
			Fn27389(m, l0+d, l3+d, a-t)
			u = d + 32
			if uint32(d-t) <= uint32(l4) {
				d = u
				continue
			}
			break
			break
		}
		h = u
	} else {
		h = s
	}
	b = l4 & 31
	if b == 0 {
	} else {
		v = 32 - b
		if v != 0 {
			base.MemoryFill(m, a+32|b, int32(0), v)
		} else {
		}
		i = 0
		w = base.B2i32(b == i)
		if w == i {
			base.MemoryCopy(m, a+32, l3+h, b)
		} else {
		}
		Fn27389(m, a, a+32, a - -64)
		if b == i {
		} else {
			base.MemoryCopy(m, l0+h, a, b)
		}
	}
	Fn27390(m, l1, l2, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l4), a - -64)
	m.G0 = k
	return 0
}
func Fn28008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var u, N, v, g, w, x, h, O, y, i, z, A, j, P, q, k int32
	var B, C, l, Q, D, E, a, b, c, R, n, r, S, F, G, H int32
	var I, s, t, o, e, f, p, J, T, K, L int32
	u = 0
	if l0&3 == u {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if N == l1&255 {
		goto f
	}
	v = 1
	g = l2 - v
	w = 0
	x = base.B2i32(g != w)
	h = l0 + v
	if h&3 == w {
		a = h
		b = g
		c = x
		goto a
	}
	if g == 0 {
		a = h
		b = g
		c = x
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if O == l1&255 {
		e = h
		f = g
		goto b
	}
	y = 2
	i = l2 - y
	z = 0
	A = base.B2i32(i != z)
	j = l0 + y
	if j&3 == z {
		a = j
		b = i
		c = A
		goto a
	}
	if i == 0 {
		a = j
		b = i
		c = A
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if P == l1&255 {
		e = j
		f = i
		goto b
	}
	q = 3
	k = l2 - q
	B = 0
	C = base.B2i32(k != B)
	l = l0 + q
	if l&q == B {
		a = l
		b = k
		c = C
		goto a
	}
	if k == 0 {
		a = l
		b = k
		c = C
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if Q == l1&255 {
		e = l
		f = k
		goto b
	}
	D = 4
	E = l2 - D
	a = l0 + D
	b = E
	c = base.B2i32(E != 0)
a:
	if c == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if R == l1&255 {
		t = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		t = a
		o = b
		goto e
	}
	n = a
	r = b
g:
	S = *(*int32)(unsafe.Add(d, uint32(n)))
	F = S ^ l1&255*16843009
	G = -2139062144
	if (16843008-F|F)&G != G {
		e = n
		f = r
		goto b
	}
	H = 4
	I = n + H
	s = r - H
	if 3 < uint32(s) {
		n = I
		r = s
		goto g
	}
	t = I
	o = s
e:
	if o == 0 {
		goto d
	}
	e = t
	f = o
b:
	p = e
	J = f
h:
	T = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if l1&255 == T {
		goto i
	}
	K = 1
	L = J - K
	if L != 0 {
		p = p + K
		J = L
		goto h
	}
d:
	return 0
c:
	a = l0
	b = l2
	c = base.B2i32(l2 != u)
	goto a
f:
	e = l0
	f = l2
	goto b
i:
	return p
}
func Fn28034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, T, b, U, V, W, X, Y, Z, n, c, o, w, x, i, y int32
	var z, e, A, p, B, d, aa, f, C, ab, ac, ad, ae, D, af, ag int32
	var ah, j, E, k, F, G, ai, aj, ak, q, H, I, r, al, J, K int32
	var am, an, s, t, L, ao, ap, aq, N, ar, O, P, Q, u, R, g int32
	var S, v int32
	var h int64
	_, _ = ag, ap
	l = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	U = Fn28035(m, l, l1, b+200, b+80, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if W < 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = 25711912
	Z = *(*int32)(unsafe.Add(a, _consts[167]))
	if Z != Y {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	if X&-1073741825 == n {
		k = 0
		goto c
	}
	c = l0 + 68
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto i
	}
	w = n
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if o == 0 {
		k = x
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = n | 1073741824
	if i != 0 {
		goto k
	}
	z = y
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if i == 0 {
		k = x
		goto c
	}
	e = i
m:
	if e&1073741824 == 0 {
		goto n
	}
	d = e
o:
	aa = m.G0
	f = aa - 16
	m.G0 = f
	C = -100
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	D = C + 4
	if D != 0 {
		C = D
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != d {
		goto a
	}
q:
	ag = Fn28033(m, c, d, 0)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == d {
		goto q
	}
a:
	m.G0 = f + 16
r:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto s
	}
	E = y
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if j != 0 {
		e = j
		goto m
	}
	k = 1
c:
	F = base.B2i32(k == 0)
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G & -33
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		K = l
		goto w
	}
	q = l
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = H - 1 | H
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I&8 != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + al
	J = 0
z:
	if J != 0 {
		s = -1
		t = q
		goto A
	}
	K = q
w:
	am = Fn28035(m, l0, l1, b+200, b+80, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	s = am
	t = K
A:
	if t != 0 {
		goto B
	}
	P = s
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q | G&32
	if Q&32 != 0 {
		goto D
	}
	u = P
E:
	if F != 0 {
		v = u
		goto d
	}
	R = l0 + 68
F:
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if g != g {
		goto G
	}
	S = 0
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if g != g {
		goto F
	}
	v = u
d:
	m.G0 = b + 208
	return v
b:
	return 0
e:
	v = -1
	goto d
f:
	F = 1
	goto u
g:
	Fn27835(m)
	a = m.M
	goto h
i:
	w = o
	goto j
k:
	z = i
	goto l
n:
	A = e | 1073741824
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == p {
		goto I
	}
	B = p
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if e != p {
		goto r
	}
	d = A
	goto o
I:
	B = A
	goto J
s:
	E = j
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	q = aj
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I | 32
	J = -1
	goto z
B:
	L = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, L, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ar != 0 {
		goto K
	}
	O = -1
L:
	P = O
	goto C
K:
	O = s
	goto L
D:
	u = -1
	goto E
G:
	S = g
	goto H
}
